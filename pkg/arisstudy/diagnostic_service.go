package arisstudy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

func (s Service) StartDebugReviewNow(learnerID, courseID, nodeID ID) (LessonQueue, error) {
	if !s.DebugUI {
		return LessonQueue{}, errors.New("debug UI is not enabled")
	}
	if learnerID == "" || courseID == "" || nodeID == "" {
		return LessonQueue{}, errors.New("learner_id, course_id, and node_id are required")
	}
	// Debug review creation and the local queue floor both replace the active
	// queue. Serialize them so an in-flight floor cannot overwrite the review
	// the learner just requested.
	if s.queues != nil {
		s.queues.mu.Lock()
		defer s.queues.mu.Unlock()
	}
	course, err := s.Course(courseID)
	if err != nil {
		return LessonQueue{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	if _, ok := graph.Nodes[nodeID]; !ok {
		return LessonQueue{}, fmt.Errorf("node %q not found", nodeID)
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	definition, err := lessonActivityForNode(course, nodeID)
	if err != nil {
		return LessonQueue{}, err
	}
	var scheduled []CapabilityRef
	for _, reference := range definition.CapabilityTargets {
		if capabilityHasReviewSchedule(learner, reference) {
			scheduled = append(scheduled, reference)
		}
	}
	if len(scheduled) == 0 {
		return LessonQueue{}, fmt.Errorf("review %q is not scheduled", nodeID)
	}
	session, err := s.StartSession(learnerID, courseID, time.Now().UnixNano())
	if err != nil {
		return LessonQueue{}, err
	}
	if session.ReleaseID != course.ReleaseID {
		return LessonQueue{}, fmt.Errorf("%w: session %q started on %q while selecting %q",
			ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
	}
	now := s.now()
	queue := LessonQueue{
		ID:        ID(fmt.Sprintf("queue_debug_review_%d", time.Now().UnixNano())),
		CourseID:  courseID,
		ReleaseID: course.ReleaseID,
		SessionID: session.ID,
		Seed:      session.Seed,
		CreatedAt: now,
		Items: []QueueItem{{
			Type:       QueueReview,
			NodeID:     nodeID,
			Reason:     "Debug UI: review requested immediately",
			ReviewOf:   scheduled,
			AgentRank:  1,
			DebugForce: true,
		}},
		AgentTrace: AgentTrace{Provider: "debug-ui", At: now},
	}
	event, err := NewEvent(EventQueuePlanned, learnerID, courseID, session.ID, "", queue)
	if err != nil {
		return LessonQueue{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LessonQueue{}, err
	}
	s.Logger.Debugf("debug review queued learner=%s course=%s node=%s due_at=%s queue=%s", learnerID, courseID, nodeID, todayNodeDueAt(learner, courseID, nodeID).Format(time.RFC3339), queue.ID)
	return queue, nil
}

// StartDiagnostic begins a short, adaptive placement check. Diagnostic items
// sample beyond the normal frontier and create expiring placement hypotheses,
// never capability evidence. Confirmation is deliberately scheduled later.
func (s Service) StartDiagnostic(learnerID, courseID ID, maxQuestions int) (LessonQueue, error) {
	if learnerID == "" || courseID == "" {
		return LessonQueue{}, errors.New("learner_id and course_id are required")
	}
	if maxQuestions <= 0 {
		maxQuestions = 6
	}
	if maxQuestions > 12 {
		maxQuestions = 12
	}
	course, err := s.Course(courseID)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	if learner.Diagnostics[courseID].Status == "active" {
		return LessonQueue{}, errors.New("diagnostic is already active")
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	prospective := DiagnosticRecord{
		CourseID: courseID, Status: "active", MaxQuestions: maxQuestions,
		Tested: map[ID]bool{}, Passed: map[ID]bool{},
	}
	if _, err := selectDiagnosticQueueItem(graph, learner, prospective); err != nil {
		return LessonQueue{}, err
	}
	event, err := NewEvent(EventDiagnosticStarted, learnerID, courseID, "", "", DiagnosticStartedPayload{MaxQuestions: maxQuestions})
	if err != nil {
		return LessonQueue{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LessonQueue{}, err
	}
	return s.EnsureQueueFloor(learnerID, courseID)
}

// CancelDiagnostic abandons an active placement check without changing the
// evidence already recorded. Its diagnostic queue and saved page position are
// removed so the next ordinary course request can schedule normal work.
func (s Service) CancelDiagnostic(learnerID, courseID ID) (LearnerProfile, error) {
	if learnerID == "" || courseID == "" {
		return LearnerProfile{}, errors.New("learner_id and course_id are required")
	}
	if _, err := s.Course(courseID); err != nil {
		return LearnerProfile{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	if learner.Diagnostics[courseID].Status != "active" {
		return learner, nil
	}
	event, err := NewEvent(EventDiagnosticCancelled, learnerID, courseID, "", "", nil)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("diagnostic cancelled learner=%s course=%s", learnerID, courseID)
	return s.Learner(learnerID)
}

func selectDiagnosticQueueItem(graph *Graph, learner LearnerProfile, diagnostic DiagnosticRecord) (QueueItem, error) {
	depthMemo := map[ID]int{}
	var depth func(ID) int
	depth = func(id ID) int {
		if value, ok := depthMemo[id]; ok {
			return value
		}
		best := 0
		for prerequisite := range graph.Prerequisites[id] {
			if candidate := depth(prerequisite) + 1; candidate > best {
				best = candidate
			}
		}
		depthMemo[id] = best
		return best
	}
	maxDepth, lower, upper := 0, -1, int(^uint(0)>>1)
	for id, node := range graph.Nodes {
		if isNonAssessableCourseOrientation(node) {
			continue
		}
		d := depth(id)
		if d > maxDepth {
			maxDepth = d
		}
		if diagnostic.Tested[id] {
			if diagnostic.Passed[id] && d > lower {
				lower = d
			}
			if !diagnostic.Passed[id] && d < upper {
				upper = d
			}
		}
	}
	if upper == int(^uint(0)>>1) {
		upper = maxDepth + 1
	}
	target := (lower + upper) / 2
	if lower < 0 && upper == maxDepth+1 {
		target = maxDepth / 2
	}
	ids := make([]ID, 0, len(graph.Nodes))
	for id, node := range graph.Nodes {
		if isNonAssessableCourseOrientation(node) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	bestDistance := int(^uint(0) >> 1)
	var selected ID
	for _, id := range ids {
		if !diagnosticNodeEligible(graph, learner, diagnostic, id) {
			continue
		}
		d := depth(id)
		if d <= lower || d >= upper {
			continue
		}
		distance := d - target
		if distance < 0 {
			distance = -distance
		}
		if selected == "" || distance < bestDistance {
			selected, bestDistance = id, distance
		}
	}
	if selected == "" {
		for _, id := range ids {
			if diagnosticNodeEligible(graph, learner, diagnostic, id) {
				selected = id
				break
			}
		}
	}
	if selected == "" {
		return QueueItem{}, errors.New("diagnostic has no useful untested course nodes")
	}
	return QueueItem{Type: QueueDiagnostic, NodeID: selected, Reason: "Adaptive placement check near the current knowledge boundary"}, nil
}

func diagnosticNodeEligible(graph *Graph, learner LearnerProfile, diagnostic DiagnosticRecord, nodeID ID) bool {
	if diagnostic.Tested[nodeID] || isNonAssessableCourseOrientation(graph.Nodes[nodeID]) {
		return false
	}
	state := nodeLearningState(graph.Course, nodeID, learner)
	return !state.RecoveryRequired && (!state.ReadyToLayer || state.ConditionalReady)
}

func (s Service) RecordWorkProgress(update WorkProgressUpdate) error {
	if update.ScreenIndex < 0 {
		return errors.New("screen index cannot be negative")
	}
	if update.LearnerID == "" || update.CourseID == "" || update.QueueID == "" || update.NodeID == "" {
		return errors.New("learner_id, course_id, queue_id, and node_id are required")
	}
	learner, err := s.Learner(update.LearnerID)
	if err != nil {
		return err
	}
	course, err := s.Course(update.CourseID)
	if err != nil {
		return err
	}
	queue, ok := learner.Queues[update.CourseID]
	if !ok || queue.ID != update.QueueID || (update.SessionID != "" && queue.SessionID != update.SessionID) {
		return errors.New("work progress does not belong to the active queue")
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return err
	}
	if len(queueItemsForNode(queue, update.NodeID)) == 0 {
		return errors.New("work progress node is not in the active queue")
	}
	update.SessionID = queue.SessionID
	if _, ok := activeLessonBet(learner, update.CourseID, update.QueueID, update.NodeID); ok {
		return errors.New("lesson bet navigation cannot replace the saved lesson position")
	}
	event, err := NewEvent(EventWorkProgressed, update.LearnerID, update.CourseID, update.SessionID, update.NodeID, WorkProgressPayload{
		QueueID:     update.QueueID,
		ScreenIndex: update.ScreenIndex,
	})
	if err != nil {
		return err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return err
	}
	s.Logger.Debugf("event appended type=%s learner=%s course=%s queue=%s node=%s screen=%d", event.Type, update.LearnerID, update.CourseID, update.QueueID, update.NodeID, update.ScreenIndex)
	return nil
}

// StartLessonBet opens a one- or two-problem acceleration check without
// replacing ordinary lesson progress. The learner may start it only before
// attempting lesson problems, which keeps its evidence isolated and lets a
// failed check return to the exact reading or example screen.
func (s Service) StartLessonBet(request StartLessonBetRequest) (WorkItem, error) {
	if request.LearnerID == "" || request.CourseID == "" || request.QueueID == "" || request.NodeID == "" {
		return WorkItem{}, errors.New("learner_id, course_id, queue_id, and node_id are required")
	}
	if request.ScreenIndex < 0 {
		return WorkItem{}, errors.New("screen index cannot be negative")
	}
	learner, err := s.Learner(request.LearnerID)
	if err != nil {
		return WorkItem{}, err
	}
	queue, ok := learner.Queues[request.CourseID]
	if !ok || queue.ID != request.QueueID || (request.SessionID != "" && queue.SessionID != request.SessionID) {
		return WorkItem{}, errors.New("lesson bet does not belong to the active queue")
	}
	if _, ok := activeLessonBet(learner, request.CourseID, request.QueueID, request.NodeID); ok {
		return s.NextWorkItem(request.LearnerID, request.CourseID)
	}

	work, err := s.nextWorkItemFromQueue(request.LearnerID, request.CourseID)
	if err != nil {
		return WorkItem{}, err
	}
	if work.Queue.ID != request.QueueID || work.Item.NodeID != request.NodeID || work.Item.Type != QueueLesson {
		return WorkItem{}, errors.New("only the active new lesson can be bet on")
	}
	if isNonAssessableCourseOrientation(work.Node) {
		return WorkItem{}, errors.New("this reading-only lesson does not need an acceleration check")
	}
	if work.Position.ScreenIndex != request.ScreenIndex {
		return WorkItem{}, errors.New("lesson bet must save the learner's current screen")
	}
	if _, frozen := workSelectionFromProfile(learner, request.CourseID, request.QueueID, request.NodeID); !frozen {
		work, err = s.recordContentServed(request.LearnerID, work)
		if err != nil {
			return WorkItem{}, err
		}
	}
	validScreen, readingScreen := lessonScreenLocation(work.Node, request.ScreenIndex)
	if !validScreen {
		return WorkItem{}, errors.New("lesson bet return screen is outside the lesson")
	}
	if !readingScreen {
		return WorkItem{}, errors.New("start a lesson bet from a lesson or worked-example page")
	}
	stats, err := s.Store.ProblemAttemptStats(
		request.LearnerID,
		request.CourseID,
		queue.SessionID,
		queue.ID,
		request.NodeID,
	)
	if err != nil {
		return WorkItem{}, err
	}
	if stats.Attempts > 0 {
		return WorkItem{}, errors.New("a lesson bet must be placed before attempting lesson problems")
	}
	selected := selectLessonBetProblems(work.Node)
	if len(selected) == 0 {
		return WorkItem{}, errors.New("lesson has no problems available for an acceleration check")
	}
	event, err := NewEvent(EventLessonBetStarted, request.LearnerID, request.CourseID, queue.SessionID, request.NodeID, LessonBetStartedPayload{
		QueueID:           queue.ID,
		ReturnScreenIndex: request.ScreenIndex,
		SelectedProblems:  selected,
	})
	if err != nil {
		return WorkItem{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return WorkItem{}, err
	}
	s.Logger.Debugf("lesson bet started learner=%s course=%s queue=%s node=%s return_screen=%d problems=%d", request.LearnerID, request.CourseID, queue.ID, request.NodeID, request.ScreenIndex, len(selected))
	return s.NextWorkItem(request.LearnerID, request.CourseID)
}

func lessonScreenLocation(node LessonNode, target int) (valid, reading bool) {
	index := 0
	for _, knowledgePoint := range node.KnowledgePoints {
		if index == target {
			return true, true
		}
		index++
		seenExamples := map[string]bool{}
		for _, example := range append([]string{knowledgePoint.Example}, knowledgePoint.Examples...) {
			example = strings.TrimSpace(example)
			if example == "" || seenExamples[example] {
				continue
			}
			seenExamples[example] = true
			if index == target {
				return true, true
			}
			index++
		}
		for range knowledgePoint.Problems {
			if index == target {
				return true, false
			}
			index++
		}
	}
	return false, false
}

func selectLessonBetProblems(node LessonNode) []CompletedProblem {
	selected := make([]CompletedProblem, 0, maxLessonBetProblems)
	for _, knowledgePoint := range node.KnowledgePoints {
		if len(knowledgePoint.Problems) == 0 {
			continue
		}
		problem := knowledgePoint.Problems[len(knowledgePoint.Problems)-1]
		selected = append(selected, CompletedProblem{KnowledgePointID: knowledgePoint.ID, ProblemID: problem.ID})
		if len(selected) == maxLessonBetProblems {
			return selected
		}
	}
	for _, knowledgePoint := range node.KnowledgePoints {
		for problemIndex := len(knowledgePoint.Problems) - 2; problemIndex >= 0; problemIndex-- {
			problem := knowledgePoint.Problems[problemIndex]
			selected = append(selected, CompletedProblem{KnowledgePointID: knowledgePoint.ID, ProblemID: problem.ID})
			if len(selected) == maxLessonBetProblems {
				return selected
			}
		}
	}
	return selected
}
