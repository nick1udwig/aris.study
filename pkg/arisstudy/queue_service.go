package arisstudy

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func (s Service) PlanQueue(ctx context.Context, opts PlanQueueOptions) (LessonQueue, error) {
	if s.Planner == nil {
		return LessonQueue{}, errors.New("planner is required")
	}
	if opts.MaxItems <= 0 {
		opts.MaxItems = 5
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return LessonQueue{}, err
	}
	course, ok := courses[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("course %q not found", opts.CourseID)
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	sessionID := opts.SessionID
	seed := opts.Seed
	if sessionID == "" {
		session, err := s.StartSession(opts.LearnerID, opts.CourseID, seed)
		if err != nil {
			return LessonQueue{}, err
		}
		if session.ReleaseID != course.ReleaseID {
			return LessonQueue{}, fmt.Errorf("%w: session %q started on %q while planning %q",
				ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
		}
		sessionID = session.ID
		seed = session.Seed
	} else {
		session, err := s.Store.Session(sessionID)
		if err != nil {
			return LessonQueue{}, err
		}
		if session.LearnerID != opts.LearnerID || session.CourseID != opts.CourseID {
			return LessonQueue{}, errors.New("session does not belong to this learner and course")
		}
		if session.ReleaseID != course.ReleaseID {
			return LessonQueue{}, fmt.Errorf("%w: session %q is pinned to %q, current release is %q",
				ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
		}
		if seed != 0 && seed != session.Seed {
			return LessonQueue{}, errors.New("session seed does not match the durable session")
		}
		seed = session.Seed
	}
	learner, planningRevision, err := s.Store.LearnerWithPlanningVersion(opts.LearnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	now := s.now()
	frontier := actionableLearningFrontier(course, curriculum.KnowledgeFrontier(learner, opts.CourseID), learner)
	var fixedItems []QueueItem
	if nodeID, ok := newCourseOrientationOnFrontier(course, learner, frontier); ok {
		fixedItems = append(fixedItems, courseOrientationQueueItem(nodeID))
	}
	fixedItems = appendRemediationItems(course, curriculum, learner, fixedItems, opts.MaxItems)
	fixedItems = appendEfficientReviewItems(course, graph, curriculum, learner, now, seed, fixedItems, opts.MaxItems)
	dueCapabilities := curriculum.DueCapabilityRefs(learner, opts.CourseID, now)
	remainingDue := uncoveredReviewIDs(opts.CourseID, curriculum, dueCapabilities, fixedItems)
	req := PlanRequest{
		Course:          course,
		Learner:         LearnerForPlanner(learner),
		SessionID:       sessionID,
		Seed:            seed,
		Frontier:        frontier,
		DueCapabilities: remainingDue,
		RecentlyStudied: recentlyStudiedNodes(learner, course, 5),
		ExcludeNodes:    queueItemNodeIDs(fixedItems),
		MaxItems:        opts.MaxItems - len(fixedItems),
		TutorRules:      DefaultTutorRules(),
		RequestedAt:     now,
	}
	s.Logger.Debugf("plan queue start learner=%s course=%s session=%s seed=%d frontier=%v due_capabilities=%v", opts.LearnerID, opts.CourseID, sessionID, seed, req.Frontier, req.DueCapabilities)
	queue := LessonQueue{}
	if req.MaxItems > 0 {
		queue, err = s.Planner.PlanQueue(ctx, req)
		if err != nil {
			s.Logger.Errorf("plan queue failed learner=%s course=%s error=%v", opts.LearnerID, opts.CourseID, err)
			return LessonQueue{}, err
		}
	} else {
		queue.AgentTrace = AgentTrace{Provider: "local-review-optimizer", At: now}
	}
	queue.Items = mergeQueueItems(opts.CourseID, fixedItems, queue.Items, opts.MaxItems, curriculum, dueCapabilities)
	if queue.SessionID == "" {
		queue.SessionID = sessionID
	}
	if queue.Seed == 0 {
		queue.Seed = seed
	}
	if queue.CourseID == "" {
		queue.CourseID = opts.CourseID
	}
	if queue.ReleaseID == "" {
		queue.ReleaseID = course.ReleaseID
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return LessonQueue{}, &plannerQueueValidationError{err: err}
	}
	if queue.CreatedAt.IsZero() {
		queue.CreatedAt = s.now()
	}
	if queue.ID == "" {
		queue.ID = ID(fmt.Sprintf("queue_%d", time.Now().UnixNano()))
	}
	if err := curriculum.ValidateQueue(queue, learner, s.Clock); err != nil {
		return LessonQueue{}, &plannerQueueValidationError{err: err}
	}
	event, err := NewEvent(EventQueuePlanned, opts.LearnerID, opts.CourseID, queue.SessionID, "", queue)
	if err != nil {
		return LessonQueue{}, err
	}
	stored, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
	if err != nil {
		return LessonQueue{}, err
	}
	if !stored {
		return LessonQueue{}, errors.New("learner state changed while the queue was being planned; retry")
	}
	s.Logger.Debugf("event appended type=%s learner=%s course=%s session=%s queue=%s items=%d", event.Type, opts.LearnerID, opts.CourseID, queue.SessionID, queue.ID, len(queue.Items))
	return queue, nil
}

// reconcileDueQueue promotes reviews that became due after the active queue
// was planned. An item with recorded progress remains stable until it is
// finished; otherwise due work moves ahead of untouched frontier lessons in a
// fresh queue attempt so earlier acquisition evidence cannot leak into review.
// The returned boolean reports that reconciliation is intentionally deferred
// behind an active item or higher-priority intervention.
func (s Service) reconcileDueQueue(learnerID, courseID ID) (bool, error) {
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return false, err
	}
	course, ok := courses[courseID]
	if !ok {
		return false, fmt.Errorf("course %q not found", courseID)
	}
	learner, planningRevision, err := s.Store.LearnerWithPlanningVersion(learnerID)
	if err != nil {
		return false, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return false, nil
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return false, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return false, err
	}
	now := s.now()
	due := curriculum.DueCapabilityRefs(learner, courseID, now)
	if len(due) == 0 {
		return false, nil
	}
	active := actionableQueueItems(queue, learner, graph, now, s.DebugUI)
	if len(active) == 0 {
		return false, nil
	}
	if learner.Diagnostics[courseID].Status == "active" || queueHasPriorityIntervention(active) || queueHasStartedActionableItem(learner, queue, active) {
		return true, nil
	}
	if remediation := appendRemediationItems(course, curriculum, learner, nil, 1); len(remediation) > 0 {
		return true, nil
	}

	target := 5
	if len(active) > target {
		target = len(active)
	}
	selected := selectEfficientReviewSubset(
		course,
		graph,
		curriculum,
		learner,
		actionableLearningFrontier(course, curriculum.KnowledgeFrontier(learner, courseID), learner),
		due,
		now,
		queue.Seed,
		target,
	)
	if len(selected) == 0 {
		return false, nil
	}
	remaining := append([]QueueItem(nil), active...)
	for index := range remaining {
		// Review claims are time-sensitive. The selected priority prefix below
		// reconstructs the claims that are valid for this exact due set.
		remaining[index].ReviewOf = nil
	}
	desired := mergeQueueItems(courseID, selected, remaining, target, curriculum, due)
	for index := range desired {
		desired[index].AgentRank = index + 1
	}
	if sameQueueWorkOrder(desired, active) && queueReviewAttemptsFresh(queue, desired, learner) {
		return false, nil
	}

	fresh := queue
	fresh.ID = ID(fmt.Sprintf("queue_review_%d", time.Now().UnixNano()))
	fresh.CreatedAt = now
	fresh.Items = desired
	fresh.AgentTrace = AgentTrace{Provider: "local-review-reconciler", At: now}
	if err := curriculum.ValidateQueue(fresh, learner, s.Clock); err != nil {
		return false, err
	}
	event, err := NewEvent(EventQueuePlanned, learnerID, courseID, fresh.SessionID, "", fresh)
	if err != nil {
		return false, err
	}
	stored, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
	if err != nil {
		return false, err
	}
	if stored {
		s.Logger.Debugf("due reviews promoted learner=%s course=%s old_queue=%s new_queue=%s due=%v items=%d", learnerID, courseID, queue.ID, fresh.ID, due, len(fresh.Items))
	}
	return false, nil
}

func queueHasPriorityIntervention(items []QueueItem) bool {
	for _, item := range items {
		if item.Type == QueueRemedy || item.Type == QueueRetest || item.Type == QueueDiagnostic || item.RemediationID != "" || item.DebugForce {
			return true
		}
	}
	return false
}

func queueHasStartedActionableItem(learner LearnerProfile, queue LessonQueue, items []QueueItem) bool {
	if bet, ok := activeLessonBet(learner, queue.CourseID, queue.ID, ""); ok {
		for _, item := range items {
			if item.NodeID == bet.NodeID {
				return true
			}
		}
	}
	for _, item := range items {
		if _, ok := storedWorkScreen(learner, queue.CourseID, queue.ID, item.NodeID); ok {
			return true
		}
	}
	return false
}

func queueReviewAttemptsFresh(queue LessonQueue, items []QueueItem, learner LearnerProfile) bool {
	for _, item := range items {
		if item.Type == QueueReview && !reviewAttemptFreshByNode(learner, queue.CourseID, item, queue.CreatedAt) {
			return false
		}
	}
	return true
}

func sameQueueWorkOrder(left, right []QueueItem) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].Type != right[index].Type || left[index].NodeID != right[index].NodeID ||
			left[index].RemediationID != right[index].RemediationID || left[index].DebugForce != right[index].DebugForce ||
			!sameCapabilityRefs(left[index].ReviewOf, right[index].ReviewOf) {
			return false
		}
	}
	return true
}

func sameIDs(left, right []ID) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// EnsureQueueFloor synchronously places locally selected work on an empty
// queue. A normal frontier bootstrap remains one item, while due reviews are
// compressed into an efficient subset of at most five tasks. It never calls
// the planner, so a learner is not blocked on an LLM.
func (s Service) EnsureQueueFloor(learnerID, courseID ID) (LessonQueue, error) {
	if s.queues != nil {
		s.queues.mu.Lock()
		defer s.queues.mu.Unlock()
	}
	if work, err := s.nextWorkItemFromQueue(learnerID, courseID); err == nil {
		learner, learnerErr := s.Learner(learnerID)
		if learnerErr != nil {
			return LessonQueue{}, learnerErr
		}
		remediationPending, remediationErr := s.remediationWorkPending(learner, courseID)
		if remediationErr != nil {
			return LessonQueue{}, remediationErr
		}
		if (work.Item.RemediationID != "" || !remediationPending) && !queueNeedsFreshAttemptScope(learner, work.Queue) {
			return work.Queue, nil
		}
	} else if !isQueueUnavailableError(err) {
		return LessonQueue{}, err
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return LessonQueue{}, err
	}
	course, ok := courses[courseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("course %q not found", courseID)
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	seed := s.now().UnixNano()
	var items []QueueItem
	if diagnostic := learner.Diagnostics[courseID]; diagnostic.Status == "active" {
		item, selectErr := selectDiagnosticQueueItem(graph, learner, diagnostic)
		err = selectErr
		if err == nil {
			items = []QueueItem{item}
		}
	} else {
		items, err = selectLocalQueueItems(course, graph, curriculum, learner, s.now(), seed, 5)
	}
	if err != nil {
		return LessonQueue{}, err
	}
	session, err := s.StartSession(learnerID, courseID, seed)
	if err != nil {
		return LessonQueue{}, err
	}
	if session.ReleaseID != course.ReleaseID {
		return LessonQueue{}, fmt.Errorf("%w: session %q started on %q while selecting %q",
			ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
	}
	now := s.now()
	queue := LessonQueue{
		ID:        ID(fmt.Sprintf("queue_local_%d", time.Now().UnixNano())),
		CourseID:  courseID,
		ReleaseID: course.ReleaseID,
		SessionID: session.ID,
		Seed:      session.Seed,
		CreatedAt: now,
		Items:     items,
		AgentTrace: AgentTrace{
			Provider: "local-queue-selector",
			At:       now,
		},
	}
	if err := curriculum.ValidateQueue(queue, learner, s.Clock); err != nil {
		return LessonQueue{}, err
	}
	event, err := NewEvent(EventQueuePlanned, learnerID, courseID, queue.SessionID, "", queue)
	if err != nil {
		return LessonQueue{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LessonQueue{}, err
	}
	s.Logger.Debugf("local queue floor created learner=%s course=%s queue=%s items=%d", learnerID, courseID, queue.ID, len(items))
	return queue, nil
}

// ReplenishQueue asks the planner for additions and appends them to the active
// queue while preserving the locally available head item.
func (s Service) ReplenishQueue(ctx context.Context, opts PlanQueueOptions) (LessonQueue, error) {
	if s.Planner == nil {
		return LessonQueue{}, errors.New("planner is required")
	}
	targetItems := opts.MaxItems
	if targetItems <= 0 {
		targetItems = 5
	}
	if _, err := s.EnsureQueueFloor(opts.LearnerID, opts.CourseID); err != nil {
		return LessonQueue{}, err
	}
	deferred, err := s.reconcileDueQueue(opts.LearnerID, opts.CourseID)
	if err != nil {
		return LessonQueue{}, err
	}
	if deferred {
		return s.RecentQueue(opts.LearnerID, opts.CourseID)
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return LessonQueue{}, err
	}
	course, ok := courses[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("course %q not found", opts.CourseID)
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, planningRevision, err := s.Store.LearnerWithPlanningVersion(opts.LearnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	queue, ok := learner.Queues[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("%w: no queue for learner %q course %q", ErrQueueUnavailable, opts.LearnerID, opts.CourseID)
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return LessonQueue{}, err
	}
	remaining := actionableQueueItems(queue, learner, graph, s.now(), s.DebugUI)
	remaining = appendRemediationItems(course, curriculum, learner, remaining, targetItems)
	remaining = appendEfficientReviewItems(course, graph, curriculum, learner, s.now(), queue.Seed, remaining, targetItems)
	if len(remaining) >= targetItems {
		queue.Items = remaining
		if !sameQueueItems(queue.Items, learner.Queues[opts.CourseID].Items) {
			event, eventErr := NewEvent(EventQueuePlanned, opts.LearnerID, opts.CourseID, queue.SessionID, "", queue)
			if eventErr != nil {
				return LessonQueue{}, eventErr
			}
			stored, storeErr := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
			if storeErr != nil {
				return LessonQueue{}, storeErr
			}
			if !stored {
				return s.RecentQueue(opts.LearnerID, opts.CourseID)
			}
		}
		return queue, nil
	}
	wanted := targetItems - len(remaining)
	plannerLearner := LearnerForPlanner(learner)
	queueForPrompt := queue
	queueForPrompt.Items = remaining
	plannerLearner.Queues[opts.CourseID] = queueForPrompt
	dueCapabilities := curriculum.DueCapabilityRefs(learner, opts.CourseID, s.now())
	req := PlanRequest{
		Course:          course,
		Learner:         plannerLearner,
		SessionID:       queue.SessionID,
		Seed:            queue.Seed,
		Frontier:        actionableLearningFrontier(course, curriculum.KnowledgeFrontier(learner, opts.CourseID), learner),
		DueCapabilities: uncoveredReviewIDs(opts.CourseID, curriculum, dueCapabilities, remaining),
		RecentlyStudied: recentlyStudiedNodes(learner, course, 5),
		// A failed item is intentionally absent from remaining, but must not be
		// planned back into the same queue: attempts and completed-problem state
		// are scoped to the queue ID. Retrying requires a fresh queue.
		ExcludeNodes: queueItemNodeIDs(queue.Items),
		MaxItems:     wanted,
		TutorRules:   DefaultTutorRules(),
		RequestedAt:  s.now(),
	}
	s.Logger.Debugf("queue replenishment start learner=%s course=%s queue=%s remaining=%d requested=%d", opts.LearnerID, opts.CourseID, queue.ID, len(remaining), wanted)
	planned, err := s.Planner.PlanQueue(ctx, req)
	if err != nil {
		return LessonQueue{}, err
	}
	deferred, err = s.reconcileDueQueue(opts.LearnerID, opts.CourseID)
	if err != nil {
		return LessonQueue{}, err
	}
	if deferred {
		return s.RecentQueue(opts.LearnerID, opts.CourseID)
	}
	currentLearner, currentRevision, err := s.Store.LearnerWithPlanningVersion(opts.LearnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	currentQueue, ok := currentLearner.Queues[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("active queue disappeared for learner %q course %q", opts.LearnerID, opts.CourseID)
	}
	if err := validateQueueRelease(currentQueue, course); err != nil {
		return LessonQueue{}, err
	}
	if currentRevision != planningRevision || currentQueue.ID != queue.ID {
		s.Logger.Debugf("discarded stale queue replenishment learner=%s course=%s expected_revision=%d actual_revision=%d", opts.LearnerID, opts.CourseID, planningRevision, currentRevision)
		return currentQueue, nil
	}
	remaining = actionableQueueItems(currentQueue, currentLearner, graph, s.now(), s.DebugUI)
	remaining = appendRemediationItems(course, curriculum, currentLearner, remaining, targetItems)
	remaining = appendEfficientReviewItems(course, graph, curriculum, currentLearner, s.now(), currentQueue.Seed, remaining, targetItems)
	if len(remaining) >= targetItems {
		planned.Items = nil
	}
	wanted = targetItems - len(remaining)
	if wanted < 0 {
		wanted = 0
	}
	if planned.CourseID == "" {
		planned.CourseID = opts.CourseID
	}
	if planned.ReleaseID == "" {
		planned.ReleaseID = course.ReleaseID
	}
	if err := curriculum.ValidateQueue(planned, currentLearner, s.Clock); err != nil {
		return LessonQueue{}, &plannerQueueValidationError{err: err}
	}
	dueCapabilities = curriculum.DueCapabilityRefs(currentLearner, opts.CourseID, s.now())
	merged := mergeQueueItems(opts.CourseID, remaining, planned.Items, targetItems, curriculum, dueCapabilities)
	if sameQueueItems(merged, currentQueue.Items) {
		currentQueue.Items = remaining
		return currentQueue, nil
	}
	added := len(merged) - len(remaining)
	if added < 0 {
		added = 0
	}
	currentQueue.Items = merged
	currentQueue.AgentTrace = planned.AgentTrace
	event, err := NewEvent(EventQueuePlanned, opts.LearnerID, opts.CourseID, currentQueue.SessionID, "", currentQueue)
	if err != nil {
		return LessonQueue{}, err
	}
	stored, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
	if err != nil {
		return LessonQueue{}, err
	}
	if !stored {
		latest, latestErr := s.RecentQueue(opts.LearnerID, opts.CourseID)
		if latestErr != nil {
			return LessonQueue{}, latestErr
		}
		s.Logger.Debugf("discarded queue replenishment changed during commit learner=%s course=%s", opts.LearnerID, opts.CourseID)
		return latest, nil
	}
	s.Logger.Debugf("queue replenishment completed learner=%s course=%s queue=%s planner_added=%d total=%d", opts.LearnerID, opts.CourseID, currentQueue.ID, added, len(currentQueue.Items))
	return currentQueue, nil
}

// Once a case has an actionable prerequisite or retest in this course, it
// interrupts unrelated queue work. Asking the same materializer used by the
// local selector avoids blocking a course while its next remediation step
// actually belongs to another course or is not yet on the frontier.
func (s Service) remediationWorkPending(learner LearnerProfile, courseID ID) (bool, error) {
	hasOpenCase := false
	for _, remediation := range learner.Remediations {
		if remediation.Status == RemediationOpen {
			hasOpenCase = true
			break
		}
	}
	if !hasOpenCase {
		return false, nil
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return false, err
	}
	course, ok := courses[courseID]
	if !ok {
		return false, fmt.Errorf("course %q not found", courseID)
	}
	return len(appendRemediationItems(course, curriculum, learner, nil, 1)) > 0, nil
}

func (s Service) QueueRemaining(learnerID, courseID ID) (int, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return 0, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return 0, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return 0, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return 0, nil
	}
	return len(actionableQueueItems(queue, learner, graph, s.now(), s.DebugUI)), nil
}

func (s Service) QueueNeedsReplenishment(learnerID, courseID ID) (bool, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return false, err
	}
	if learner.Diagnostics[courseID].Status == "active" {
		return false, nil
	}
	remaining, err := s.QueueRemaining(learnerID, courseID)
	return remaining <= 1, err
}

func (s Service) BeginQueueReplenishment(learnerID, courseID ID) bool {
	if s.queues == nil {
		return true
	}
	key := string(learnerID) + "\x00" + string(courseID)
	s.queues.mu.Lock()
	defer s.queues.mu.Unlock()
	if s.queues.filling[key] {
		return false
	}
	s.queues.filling[key] = true
	s.queues.wg.Add(1)
	return true
}

func (s Service) EndQueueReplenishment(learnerID, courseID ID) {
	if s.queues == nil {
		return
	}
	key := string(learnerID) + "\x00" + string(courseID)
	s.queues.mu.Lock()
	delete(s.queues.filling, key)
	s.queues.mu.Unlock()
	s.queues.wg.Done()
}

// WaitForQueueReplenishments gives tests and graceful shutdown a precise
// boundary around background planning work.
func (s Service) WaitForQueueReplenishments() {
	if s.queues != nil {
		s.queues.wg.Wait()
	}
}

func (s Service) NextWorkItem(learnerID, courseID ID) (WorkItem, error) {
	if _, err := s.reconcileDueQueue(learnerID, courseID); err != nil && !errors.Is(err, ErrCourseReleaseChanged) {
		return WorkItem{}, err
	}
	work, err := s.nextWorkItemFromQueue(learnerID, courseID)
	if err == nil {
		learner, learnerErr := s.Learner(learnerID)
		if learnerErr != nil {
			return WorkItem{}, learnerErr
		}
		remediationPending, remediationErr := s.remediationWorkPending(learner, courseID)
		if remediationErr != nil {
			return WorkItem{}, remediationErr
		}
		if (work.Item.RemediationID != "" || !remediationPending) && !queueNeedsFreshAttemptScope(learner, work.Queue) {
			return s.recordContentServed(learnerID, work)
		}
		err = fmt.Errorf("%w: queue %q has no actionable remaining items after its attempt scope closed", ErrQueueUnavailable, work.Queue.ID)
	}
	if !isQueueUnavailableError(err) {
		return WorkItem{}, err
	}
	if _, bootstrapErr := s.EnsureQueueFloor(learnerID, courseID); bootstrapErr != nil {
		return WorkItem{}, bootstrapErr
	}
	work, err = s.nextWorkItemFromQueue(learnerID, courseID)
	if err != nil {
		return WorkItem{}, err
	}
	return s.recordContentServed(learnerID, work)
}

func (s Service) nextWorkItemFromQueue(learnerID, courseID ID) (WorkItem, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return WorkItem{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return WorkItem{}, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return WorkItem{}, fmt.Errorf("%w: no queue for learner %q course %q", ErrQueueUnavailable, learnerID, courseID)
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return WorkItem{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return WorkItem{}, err
	}
	s.Logger.Debugf("next work item scan learner=%s course=%s queue=%s items=%d", learnerID, courseID, queue.ID, len(queue.Items))
	for _, item := range actionableQueueItems(queue, learner, graph, s.now(), s.DebugUI) {
		node, ok := graph.Nodes[item.NodeID]
		if !ok {
			continue
		}
		s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s reason=%q remediation=%s",
			learnerID, courseID, queue.ID, item.Type, item.NodeID, item.Reason, item.RemediationID)
		if item.Type == QueueDiagnostic {
			return learnerWorkItem(course, queue, item, node, workPositionFrom(learner, courseID, queue.ID, item.NodeID), learner)
		}
		return s.learnerWorkItemWithSupply(course, queue, item, node, learner, FreshItemTriggerRuntime)
	}
	return WorkItem{}, fmt.Errorf("%w: queue %q has no actionable remaining items", ErrQueueUnavailable, queue.ID)
}

func (s Service) learnerWorkItemWithSupply(course Course, queue LessonQueue, item QueueItem, node LessonNode, learner LearnerProfile, trigger FreshItemJobTrigger) (WorkItem, error) {
	if _, err := s.EnsureFreshItemSupply(learner.LearnerID, course.ID, item, trigger); err != nil {
		s.Logger.Errorf("fresh-item supply scheduling failed learner=%s capability_node=%s error=%v", learner.LearnerID, item.NodeID, err)
	}
	return learnerWorkItem(course, queue, item, node, workPositionFrom(learner, course.ID, queue.ID, item.NodeID), learner)
}

func learnerWorkItem(course Course, queue LessonQueue, item QueueItem, node LessonNode, position WorkPosition, learner LearnerProfile) (WorkItem, error) {
	activity, err := lessonActivityForNode(course, node.ID)
	if err != nil {
		return WorkItem{}, err
	}
	node = problemsForActiveQueueItem(node, item, learner, course.ID, queue)
	var lessonBet *LessonBet
	if bet, ok := activeLessonBet(learner, course.ID, queue.ID, item.NodeID); ok && item.Type == QueueLesson {
		node = problemsForSelectedProblems(node, bet.SelectedProblems)
		position.ScreenIndex = firstIncompleteProblemIndex(node, position.CompletedProblems)
		betCopy := bet
		lessonBet = &betCopy
	}
	return WorkItem{
		Queue:       queue,
		Item:        item,
		Node:        sanitizeNodeForWork(node),
		Activities:  []ActivityDefinition{activity},
		MediaAssets: mediaAssetsForNode(course, node),
		Position:    position,
		LessonBet:   lessonBet,
		CanBet: item.Type == QueueLesson && lessonBet == nil && !isNonAssessableCourseOrientation(node) &&
			len(position.CompletedProblems) == 0 && !lessonBetWasAttempted(learner, course.ID, queue.ID, item.NodeID),
	}, nil
}

func lessonBetWasAttempted(learner LearnerProfile, courseID, queueID, nodeID ID) bool {
	attempted, _ := learner.Metadata[lessonBetAttemptKey(courseID, queueID, nodeID)].(bool)
	return attempted
}

// problemsForQueueItem caps each knowledge point at three visible problems.
// Initial work uses the first acquisition cases; later retrieval draws from
// unused acquisition cases plus the authored review reserve.
func problemsForQueueItem(node LessonNode, item QueueItem) LessonNode {
	return problemsForQueueItemForLearner(node, item, LearnerProfile{}, "", time.Time{})
}

func problemsForQueueItemForLearner(node LessonNode, item QueueItem, learner LearnerProfile, courseID ID, queueCreatedAt time.Time) LessonNode {
	return problemsForQueueItemForLearnerAtRelease(node, item, learner, courseID, "", queueCreatedAt)
}

func problemsForQueueItemForLearnerAtRelease(node LessonNode, item QueueItem, learner LearnerProfile, courseID, releaseID ID, queueCreatedAt time.Time) LessonNode {
	node.KnowledgePoints = append([]KnowledgePoint(nil), node.KnowledgePoints...)
	useReviewReserve := item.Type == QueueReview || item.Type == QueueRemedy || item.Type == QueueRetest
	for kpIndex := range node.KnowledgePoints {
		point := node.KnowledgePoints[kpIndex]
		if !useReviewReserve {
			acquisition := orderedProblemsByExposure(problemPartitionCandidates(point, GeneratedPartitionAcquisition), learner, courseID, releaseID, node.ID, point.ID, queueCreatedAt)
			if len(acquisition) > maxProblemsPerKnowledgePoint {
				acquisition = acquisition[:maxProblemsPerKnowledgePoint]
			}
			node.KnowledgePoints[kpIndex].Problems = acquisition
			continue
		}
		preferred := orderedProblemsByExposure(problemPartitionCandidates(point, GeneratedPartitionReview), learner, courseID, releaseID, node.ID, point.ID, queueCreatedAt)
		if len(preferred) > maxProblemsPerKnowledgePoint {
			preferred = preferred[:maxProblemsPerKnowledgePoint]
		}
		node.KnowledgePoints[kpIndex].Problems = preferred
	}
	return node
}

func problemCompletedBefore(learner LearnerProfile, courseID, releaseID, nodeID, knowledgePointID, problemID ID, before time.Time) bool {
	for _, completion := range learner.ProblemCompletions {
		if completion.CourseID != courseID || completion.ReleaseID != releaseID || completion.NodeID != nodeID ||
			completion.KnowledgePointID != knowledgePointID || completion.ProblemID != problemID {
			continue
		}
		return before.IsZero() || !completion.FirstCompletedAt.After(before)
	}
	return false
}

func problemsForSelectedProblems(node LessonNode, selected []CompletedProblem) LessonNode {
	node.KnowledgePoints = append([]KnowledgePoint(nil), node.KnowledgePoints...)
	for kpIndex := range node.KnowledgePoints {
		problems := node.KnowledgePoints[kpIndex].Problems
		filtered := make([]Problem, 0, len(problems))
		for _, problem := range problems {
			if containsCompletedProblem(selected, node.KnowledgePoints[kpIndex].ID, problem.ID) {
				filtered = append(filtered, problem)
			}
		}
		node.KnowledgePoints[kpIndex].Problems = filtered
	}
	return node
}

func firstIncompleteProblemIndex(node LessonNode, completed []CompletedProblem) int {
	index := 0
	for _, knowledgePoint := range node.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			if !containsCompletedProblem(completed, knowledgePoint.ID, problem.ID) {
				return index
			}
			index++
		}
	}
	if index > 0 {
		return index - 1
	}
	return 0
}

func queueItemsForNode(queue LessonQueue, nodeID ID) []QueueItem {
	items := make([]QueueItem, 0, 1)
	for _, item := range queue.Items {
		if item.NodeID == nodeID {
			items = append(items, item)
		}
	}
	return items
}

func problemsForActiveQueueItem(node LessonNode, item QueueItem, learner LearnerProfile, courseID ID, queue LessonQueue) LessonNode {
	if selected, frozen := workSelectionFromProfile(learner, courseID, queue.ID, item.NodeID); frozen {
		return problemsForSelectedProblems(node, selected)
	}
	projected := problemsForQueueItemForLearnerAtRelease(node, item, learner, courseID, queue.ReleaseID, queue.CreatedAt)
	if item.Type == QueueDiagnostic {
		projected = diagnosticNode(projected)
	}
	return projected
}

func problemAvailableForQueueItems(node LessonNode, knowledgePointID, problemID ID, items []QueueItem, learner LearnerProfile, courseID ID, queue LessonQueue) bool {
	for _, item := range items {
		projected := problemsForActiveQueueItem(node, item, learner, courseID, queue)
		if bet, ok := activeLessonBet(learner, courseID, queue.ID, item.NodeID); ok && item.Type == QueueLesson {
			projected = problemsForSelectedProblems(projected, bet.SelectedProblems)
		}
		for _, knowledgePoint := range projected.KnowledgePoints {
			if knowledgePoint.ID != knowledgePointID {
				continue
			}
			for _, problem := range knowledgePoint.Problems {
				if problem.ID == problemID {
					return true
				}
			}
		}
	}
	return false
}

func diagnosticNode(node LessonNode) LessonNode {
	for kpIndex := len(node.KnowledgePoints) - 1; kpIndex >= 0; kpIndex-- {
		kp := node.KnowledgePoints[kpIndex]
		if len(kp.Problems) == 0 {
			continue
		}
		kp.Problems = []Problem{kp.Problems[len(kp.Problems)-1]}
		node.KnowledgePoints = []KnowledgePoint{kp}
		return node
	}
	return node
}

func mediaAssetsForNode(course Course, node LessonNode) []MediaAsset {
	referenced := map[ID]bool{}
	addReferences := func(references []MediaReference) {
		for _, reference := range references {
			referenced[reference.AssetID] = true
		}
	}
	addReferences(node.Media)
	for _, knowledgePoint := range node.KnowledgePoints {
		addReferences(knowledgePoint.Media)
		for _, attachment := range knowledgePoint.ExampleMedia {
			addReferences(attachment.Media)
		}
		for _, problem := range knowledgePoint.Problems {
			addReferences(problem.Media)
		}
	}
	assetsByID := make(map[ID]MediaAsset, len(course.MediaAssets))
	for _, asset := range course.MediaAssets {
		assetsByID[asset.ID] = asset
	}
	for changed := true; changed; {
		changed = false
		for id := range referenced {
			asset, ok := assetsByID[id]
			if !ok {
				continue
			}
			for _, related := range []ID{asset.PosterAssetID, asset.FallbackAssetID} {
				if related != "" && !referenced[related] {
					referenced[related] = true
					changed = true
				}
			}
		}
	}
	assets := make([]MediaAsset, 0, len(referenced))
	for _, asset := range course.MediaAssets {
		if referenced[asset.ID] {
			assets = append(assets, asset)
		}
	}
	return assets
}
