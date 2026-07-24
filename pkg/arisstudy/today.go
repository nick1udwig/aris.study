package arisstudy

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type rankedTodayCandidate struct {
	candidate TodayCandidate
	class     int
	dueAt     time.Time
}

func (s Service) Today(learnerID ID, requestedMinutes int) (TodayPlan, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return TodayPlan{}, err
	}
	contract := effectiveLearningContract(learner.LearningContract)
	if requestedMinutes == 0 {
		requestedMinutes = contract.DefaultSessionMinutes
	}
	if requestedMinutes < 5 || requestedMinutes > 240 {
		return TodayPlan{}, errors.New("minutes must be between 5 and 240")
	}
	now := s.now()
	usedMinutes, err := s.studyMinutesSince(learnerID, now.Add(-7*24*time.Hour))
	if err != nil {
		return TodayPlan{}, err
	}
	remainingWeek := maxInt(0, contract.WeeklyMinutes-usedMinutes)
	available := minInt(requestedMinutes, remainingWeek)
	plan := TodayPlan{
		LearnerID: learnerID, GeneratedAt: now, PolicyVersion: TodayPolicyVersion,
		RequestedMinutes: requestedMinutes, AvailableMinutes: available,
		RollingWeekUsedMinutes: usedMinutes, RollingWeekLimitMinutes: contract.WeeklyMinutes,
		Items: []TodayCandidate{}, Alternatives: []TodayCandidate{},
	}
	if available < 5 {
		plan.Explanation = "Your rolling weekly learning budget is used. Rest now, or raise the budget in your learning contract before starting more scheduled work."
		return plan, nil
	}
	ranked, err := s.buildTodayCandidates(learner, contract, now)
	if err != nil {
		return TodayPlan{}, err
	}
	remaining := available
	selected := map[ID]bool{}
	unfitHardConstraint := false
	for _, rankedCandidate := range ranked {
		candidate := rankedCandidate.candidate
		if len(plan.Items) >= 8 {
			break
		}
		if candidate.HardConstraint && candidate.EstimatedMinutes > remaining {
			unfitHardConstraint = true
			continue
		}
		if !candidate.HardConstraint && unfitHardConstraint {
			continue
		}
		if candidate.EstimatedMinutes > remaining {
			continue
		}
		plan.Items = append(plan.Items, candidate)
		selected[candidate.ID] = true
		plan.PlannedMinutes += candidate.EstimatedMinutes
		remaining -= candidate.EstimatedMinutes
		if remaining < 5 {
			break
		}
	}
	for _, rankedCandidate := range ranked {
		if selected[rankedCandidate.candidate.ID] || len(plan.Alternatives) >= 5 {
			continue
		}
		candidate := rankedCandidate.candidate
		if candidate.EstimatedMinutes > remaining {
			candidate.AlternativeReason = "Valid work, but it does not fit the remaining session time."
		} else if candidate.HardConstraint {
			candidate.AlternativeReason = "Required work ranked just behind the selected recovery or retrieval task."
		} else {
			candidate.AlternativeReason = "Eligible now, with lower expected durable gain per minute for this contract."
		}
		plan.Alternatives = append(plan.Alternatives, candidate)
	}
	switch {
	case len(plan.Items) == 0 && len(ranked) == 0:
		plan.Explanation = "No eligible work is available in your enrolled courses. Enroll in a course or update your learning contract."
	case len(plan.Items) == 0:
		plan.Explanation = "Eligible work exists, but the remaining time budget is too small for a valid attempt."
	default:
		plan.Explanation = fmt.Sprintf(
			"This %d-minute plan protects recovery and due retrieval first, then chooses goal-aligned work by expected durable gain per minute. You may choose any listed alternative.",
			plan.PlannedMinutes,
		)
	}
	return plan, nil
}

func (s Service) buildTodayCandidates(learner LearnerProfile, contract LearningContract, now time.Time) ([]rankedTodayCandidate, error) {
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return nil, err
	}
	enrolled := todayEnrolledCourseIDs(learner, contract)
	courseIDs := make([]ID, 0, len(enrolled))
	for courseID := range enrolled {
		if _, exists := courses[courseID]; exists {
			courseIDs = append(courseIDs, courseID)
		}
	}
	sortIDs(courseIDs)
	var ranked []rankedTodayCandidate
	activityCandidates, err := s.todayActivityCandidates(learner, contract, courses, enrolled, now)
	if err != nil {
		return nil, err
	}
	ranked = append(ranked, activityCandidates...)
	for _, courseID := range courseIDs {
		course := courses[courseID]
		graph, graphErr := NewGraph(course)
		if graphErr != nil {
			return nil, graphErr
		}
		seenNodes := map[ID]bool{}
		if queue, ok := learner.Queues[courseID]; ok && queue.ReleaseID == course.ReleaseID {
			actionable := actionableQueueItems(queue, learner, graph, now, s.DebugUI)
			if len(actionable) > 0 && queueHasStartedActionableItem(learner, queue, actionable) {
				candidate, candidateErr := s.todayCandidate(course, curriculum, learner, contract, actionable[0], now)
				if candidateErr != nil {
					return nil, candidateErr
				}
				candidate.Resume = true
				candidate.QueueID = queue.ID
				candidate.SessionID = queue.SessionID
				candidate.HardConstraint = true
				candidate.WhyNow = "Resume the active attempt before changing context; your place, assistance history, and fresh-item boundary are preserved."
				ranked = append(ranked, rankedTodayCandidate{candidate: candidate, class: 0})
				seenNodes[candidate.NodeID] = true
			}
		}

		remediation := appendRemediationItems(course, curriculum, learner, nil, 5)
		for _, item := range remediation {
			if seenNodes[item.NodeID] {
				continue
			}
			candidate, candidateErr := s.todayCandidate(course, curriculum, learner, contract, item, now)
			if candidateErr != nil {
				return nil, candidateErr
			}
			candidate.HardConstraint = true
			ranked = append(ranked, rankedTodayCandidate{candidate: candidate, class: 0})
			seenNodes[item.NodeID] = true
		}

		if diagnostic := learner.Diagnostics[courseID]; diagnostic.Status == "active" {
			item, selectErr := selectDiagnosticQueueItem(graph, learner, diagnostic)
			if selectErr == nil && !seenNodes[item.NodeID] {
				candidate, candidateErr := s.todayCandidate(course, curriculum, learner, contract, item, now)
				if candidateErr != nil {
					return nil, candidateErr
				}
				candidate.HardConstraint = true
				ranked = append(ranked, rankedTodayCandidate{candidate: candidate, class: 0})
				seenNodes[item.NodeID] = true
			}
		}

		for _, nodeID := range curriculum.DueReviewIDs(learner, courseID, now) {
			if seenNodes[nodeID] {
				continue
			}
			candidate, candidateErr := s.todayCandidate(course, curriculum, learner, contract, QueueItem{
				Type: QueueReview, NodeID: nodeID, ReviewOf: dueCapabilitiesForNode(curriculum, learner, courseID, nodeID, now),
			}, now)
			if candidateErr != nil {
				return nil, candidateErr
			}
			candidate.HardConstraint = true
			class := 1
			if candidate.NeedsCleanConfirmation {
				class = 0
			}
			ranked = append(ranked, rankedTodayCandidate{candidate: candidate, class: class, dueAt: todayNodeDueAt(learner, courseID, nodeID)})
			seenNodes[nodeID] = true
		}

		frontier := actionableLearningFrontier(course, curriculum.KnowledgeFrontier(learner, courseID), learner)
		if orientationID, ok := newCourseOrientationOnFrontier(course, learner, frontier); ok {
			// A new course exposes only its authored orientation as acquisition
			// work. This prevents Today from bypassing the same opening invariant
			// enforced by direct course queues.
			frontier = []ID{orientationID}
		}
		for _, nodeID := range frontier {
			if seenNodes[nodeID] {
				continue
			}
			candidate, candidateErr := s.todayCandidate(course, curriculum, learner, contract, QueueItem{Type: QueueLesson, NodeID: nodeID}, now)
			if candidateErr != nil {
				return nil, candidateErr
			}
			ranked = append(ranked, rankedTodayCandidate{candidate: candidate, class: 3})
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		left, right := ranked[i], ranked[j]
		if left.class != right.class {
			return left.class < right.class
		}
		if left.candidate.ValuePerMinute != right.candidate.ValuePerMinute {
			return left.candidate.ValuePerMinute > right.candidate.ValuePerMinute
		}
		if !left.dueAt.Equal(right.dueAt) {
			if left.dueAt.IsZero() {
				return false
			}
			if right.dueAt.IsZero() {
				return true
			}
			return left.dueAt.Before(right.dueAt)
		}
		return left.candidate.ID < right.candidate.ID
	})
	return ranked, nil
}

// todayEnrolledCourseIDs mirrors the learner product's enrollment boundary:
// course-scoped goals enroll new work, while already-active course state stays
// eligible so Today never strands an in-progress queue, placement, or recovery.
func todayEnrolledCourseIDs(learner LearnerProfile, contract LearningContract) map[ID]bool {
	enrolled := map[ID]bool{}
	for _, goal := range contract.Goals {
		for _, courseID := range goal.CourseIDs {
			if courseID != "" {
				enrolled[courseID] = true
			}
		}
		for _, target := range goal.TargetCapabilities {
			if target.CourseID != "" {
				enrolled[target.CourseID] = true
			}
		}
	}
	for courseID := range learner.Queues {
		enrolled[courseID] = true
	}
	for courseID, diagnostic := range learner.Diagnostics {
		if diagnostic.Status == "active" {
			enrolled[courseID] = true
		}
	}
	for _, remediation := range learner.Remediations {
		if !remediationIsUnresolved(remediation.Status) {
			continue
		}
		enrolled[remediation.Target.CourseID] = true
		for _, prerequisite := range remediation.Prerequisites {
			enrolled[prerequisite.CourseID] = true
		}
	}
	delete(enrolled, "")
	return enrolled
}

func (s Service) todayCandidate(course Course, curriculum *CurriculumGraph, learner LearnerProfile, contract LearningContract, item QueueItem, now time.Time) (TodayCandidate, error) {
	node := LessonNode{}
	for _, candidate := range course.Nodes {
		if candidate.ID == item.NodeID {
			node = candidate
			break
		}
	}
	if node.ID == "" {
		return TodayCandidate{}, fmt.Errorf("course %q has no node %q", course.ID, item.NodeID)
	}
	definition, err := lessonActivityForNode(course, node.ID)
	if err != nil {
		return TodayCandidate{}, err
	}
	targets := append([]CapabilityRef(nil), definition.CapabilityTargets...)
	goalIDs, goalTitle, goalWeight := matchingGoalsForNode(contract, course, curriculum, node.ID, targets, now)
	minutes := estimateTodayMinutes(node, item)
	cleanConfirmation := nodeNeedsCleanConfirmation(learner, course.ID, node.ID)
	recall := estimatedNodeRecall(learner, course.ID, node.ID, now)
	gain := 0.8 + goalWeight
	prerequisiteStatus := "All prerequisite gates are satisfied."
	why := "This lesson is on the knowledge frontier and offers the strongest goal-aligned durable gain among currently eligible new work."
	reviewAvoided := 0
	hard := false
	switch item.Type {
	case QueueRemedy, QueueRetest:
		gain = 1.65 + goalWeight
		hard = true
		prerequisiteStatus = "Part of an active recovery case; ordinary advancement remains gated."
		why = "An unresolved failure has a targeted next action. Repairing it now avoids repeating the same unsuccessful path."
	case QueueReview:
		gain = 1.2 + (1-recall)*1.4 + goalWeight
		hard = true
		prerequisiteStatus = "Previously acquired; retrieval is now due."
		reviewAvoided = maxInt(2, minutes/2)
		if cleanConfirmation {
			gain += 0.7
			why = "Earlier success used assistance. A fresh no-help task is due before this capability can be independently confirmed."
		} else {
			why = fmt.Sprintf("Recall is estimated near %.0f%%. Retrieving now protects retention before the expected review cost grows.", recall*100)
		}
	case QueueDiagnostic:
		gain = 1.35 + goalWeight
		hard = true
		prerequisiteStatus = "Placement may sample beyond the current frontier without awarding capability evidence or durable status."
		why = "Finish the active placement check so the tutor can avoid reteaching demonstrated knowledge and expose uncertainty."
	case QueueLesson:
		if lessonNodeHasTag(node, courseOrientationTag) && !hasLearningHistory(learner, course) {
			why = courseOrientationReason
			prerequisiteStatus = "This course orientation comes before the rest of the eligible lesson frontier."
		}
		if item.RemediationID != "" {
			gain = 1.55 + goalWeight
			hard = true
			why = "This frontier lesson is the next prerequisite intervention in an active recovery case."
		}
		for _, due := range curriculum.ComponentDueCapabilityRefs(learner, course.ID, now) {
			if reviewCoverageComplete(curriculum.nodeCapabilityCoverageWeight(course.ID, node.ID, due)) {
				reviewAvoided += 2
			}
		}
	}
	value := gain / float64(minutes)
	item.Reason = why
	id := ID(fmt.Sprintf("today|%s|%s|%s|%s", course.ID, item.Type, item.NodeID, item.RemediationID))
	return TodayCandidate{
		Surface: "course", ID: id, CourseID: course.ID, CourseTitle: course.Title, NodeID: node.ID, NodeTitle: node.Title,
		Item: item, TargetCapabilities: targets, GoalIDs: goalIDs, GoalServed: goalTitle,
		EstimatedMinutes: minutes, ExpectedDurableGain: roundPolicyScore(gain), ValuePerMinute: roundPolicyScore(value),
		EstimatedRecall: roundPolicyScore(recall), ReviewCostAvoidedMinutes: reviewAvoided,
		PrerequisiteStatus: prerequisiteStatus, WhyNow: why, HardConstraint: hard,
		NeedsCleanConfirmation: cleanConfirmation,
	}, nil
}

func (s Service) StartTodayItem(learnerID ID, request TodayStartRequest) (TodayStartResult, error) {
	if request.CandidateID == "" {
		return TodayStartResult{}, errors.New("candidate_id is required")
	}
	plan, err := s.Today(learnerID, request.PlanMinutes)
	if err != nil {
		return TodayStartResult{}, err
	}
	var selected TodayCandidate
	for _, candidate := range append(append([]TodayCandidate(nil), plan.Items...), plan.Alternatives...) {
		if candidate.ID == request.CandidateID {
			selected = candidate
			break
		}
	}
	if selected.ID == "" {
		return TodayStartResult{}, errors.New("candidate is no longer eligible in the current Today plan")
	}
	recommendedID := ID("")
	if len(plan.Items) > 0 {
		recommendedID = plan.Items[0].ID
	}
	overrode := recommendedID != "" && selected.ID != recommendedID
	if selected.Surface == "activity" {
		var attempt ActivityAttempt
		if selected.Resume {
			attempt, _, err = s.ActivityAttempt(learnerID, selected.AttemptID)
			if err != nil {
				return TodayStartResult{}, err
			}
			if attempt.Status != AttemptActive || attempt.ActivityID != selected.ActivityID || attempt.ActivityVersion != selected.ActivityVersion {
				return TodayStartResult{}, errors.New("the resumable activity changed; refresh Today")
			}
			if !attempt.StageAvailableAt.IsZero() && attempt.StageAvailableAt.After(s.now()) {
				return TodayStartResult{}, errors.New("the delayed activity stage is not available yet")
			}
		} else {
			attempt, err = s.StartActivityAttempt(learnerID, StartActivityAttemptRequest{
				ActivityID: selected.ActivityID, ActivityVersion: selected.ActivityVersion,
			})
			if err != nil {
				return TodayStartResult{}, err
			}
		}
		if overrode {
			s.recordTodayOverride(learnerID, recommendedID, selected.ID, request.OverrideReason)
		}
		return TodayStartResult{Candidate: selected, ActivityAttempt: &attempt, Overrode: overrode}, nil
	}
	if selected.Resume {
		learner, learnerErr := s.Learner(learnerID)
		if learnerErr != nil {
			return TodayStartResult{}, learnerErr
		}
		queue, ok := learner.Queues[selected.CourseID]
		if !ok || queue.ID != selected.QueueID {
			return TodayStartResult{}, errors.New("the resumable queue changed; refresh Today")
		}
		course, courseErr := s.Course(selected.CourseID)
		if courseErr != nil {
			return TodayStartResult{}, courseErr
		}
		if err := validateQueueRelease(queue, course); err != nil {
			return TodayStartResult{}, err
		}
		if overrode {
			s.recordTodayOverride(learnerID, recommendedID, selected.ID, request.OverrideReason)
		}
		return TodayStartResult{Candidate: selected, Queue: queue, Overrode: overrode}, nil
	}

	courses, curriculum, err := s.curriculum()
	if err != nil {
		return TodayStartResult{}, err
	}
	learner, planningRevision, err := s.Store.LearnerWithPlanningVersion(learnerID)
	if err != nil {
		return TodayStartResult{}, err
	}
	session, err := s.StartSession(learnerID, selected.CourseID, s.now().UnixNano())
	if err != nil {
		return TodayStartResult{}, err
	}
	selectedCourse := courses[selected.CourseID]
	if session.ReleaseID != selectedCourse.ReleaseID {
		return TodayStartResult{}, fmt.Errorf("%w: session %q started on %q while selecting %q",
			ErrCourseReleaseChanged, session.ID, session.ReleaseID, selectedCourse.ReleaseID)
	}
	selected.Item.AgentRank = 1
	queue := LessonQueue{
		ID: ID(fmt.Sprintf("queue_today_%d", time.Now().UnixNano())), CourseID: selected.CourseID,
		ReleaseID: selectedCourse.ReleaseID,
		SessionID: session.ID, Seed: session.Seed, CreatedAt: s.now(), Items: []QueueItem{selected.Item},
		AgentTrace: AgentTrace{Provider: "local-today-policy", At: s.now()},
	}
	if err := curriculum.ValidateQueue(queue, learner, s.Clock); err != nil {
		return TodayStartResult{}, err
	}
	event, err := NewEvent(EventQueuePlanned, learnerID, selected.CourseID, session.ID, "", queue)
	if err != nil {
		return TodayStartResult{}, err
	}
	event.At = s.now()
	stored, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
	if err != nil {
		return TodayStartResult{}, err
	}
	if !stored {
		return TodayStartResult{}, errors.New("learner state changed while Today was starting; refresh the plan")
	}
	if overrode {
		s.recordTodayOverride(learnerID, recommendedID, selected.ID, request.OverrideReason)
	}
	return TodayStartResult{Candidate: selected, Queue: queue, Overrode: overrode}, nil
}

func (s Service) recordTodayOverride(learnerID, recommendedID, selectedID ID, reason string) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "learner selected a valid alternative"
	}
	event, err := NewEvent(EventTodayPlanOverridden, learnerID, "", "", "", TodayPlanOverriddenPayload{
		PolicyVersion: TodayPolicyVersion, RecommendedID: recommendedID, SelectedID: selectedID, Reason: reason,
	})
	if err != nil {
		s.Logger.Errorf("create Today override event learner=%s error=%v", learnerID, err)
		return
	}
	event.At = s.now()
	if err := s.Store.AppendEvent(event); err != nil {
		s.Logger.Errorf("record Today override learner=%s selected=%s error=%v", learnerID, selectedID, err)
	}
}

func (s Service) studyMinutesSince(learnerID ID, since time.Time) (int, error) {
	if projected, ok := learnerProjectionFor(s.Store); ok {
		milliseconds, err := projected.StudyMillisecondsSince(learnerID, since)
		if err != nil {
			return 0, err
		}
		if milliseconds <= 0 {
			return 0, nil
		}
		return int(math.Ceil(float64(milliseconds) / float64(time.Minute/time.Millisecond))), nil
	}
	events, err := s.Store.EventsForLearner(learnerID)
	if err != nil {
		return 0, err
	}
	var milliseconds int64
	for _, event := range events {
		if event.At.Before(since) {
			continue
		}
		switch event.Type {
		case EventProblemAnswered:
			var payload ProblemAnsweredPayload
			if err := decodePayload(event.Payload, &payload); err != nil {
				return 0, err
			}
			milliseconds += payload.DurationMS
		case EventActivityStageSubmitted:
			var payload ActivityStageSubmittedPayload
			if err := decodePayload(event.Payload, &payload); err != nil {
				return 0, err
			}
			milliseconds += payload.Submission.DurationMS
		}
	}
	if milliseconds <= 0 {
		return 0, nil
	}
	return int(math.Ceil(float64(milliseconds) / float64(time.Minute/time.Millisecond))), nil
}

func matchingGoalsForNode(contract LearningContract, course Course, curriculum *CurriculumGraph, nodeID ID, capabilities []CapabilityRef, now time.Time) ([]ID, string, float64) {
	capabilitySet := map[string]bool{}
	for _, capability := range capabilities {
		capabilitySet[capability.QualifiedID()] = true
	}
	var ids []ID
	var titles []string
	weight := 0.0
	for _, goal := range contract.Goals {
		matches := idInSlice(goal.CourseIDs, course.ID)
		for _, target := range goal.TargetCapabilities {
			if capabilitySet[target.QualifiedID()] {
				matches = true
				continue
			}
			if target.CourseID != course.ID {
				continue
			}
			targetNodeID := capabilityNodeID(course, target.CapabilityID)
			if targetNodeID != "" && nodeIsPrerequisiteOf(curriculum, NodeRef{CourseID: course.ID, NodeID: nodeID}, NodeRef{CourseID: course.ID, NodeID: targetNodeID}) {
				matches = true
			}
		}
		if !matches {
			continue
		}
		ids = append(ids, goal.ID)
		titles = append(titles, goal.Title)
		weight += 0.12 * float64(goal.Priority)
		if !goal.Deadline.IsZero() {
			days := goal.Deadline.Sub(now).Hours() / 24
			if days <= 7 {
				weight += 0.35
			} else if days <= 30 {
				weight += 0.15
			}
		}
	}
	return ids, strings.Join(titles, "; "), weight
}

func capabilityNodeID(course Course, capabilityID ID) ID {
	for _, node := range course.Nodes {
		for _, capability := range node.KnowledgePoints {
			if capability.ID == capabilityID {
				return node.ID
			}
		}
	}
	return ""
}

func nodeIsPrerequisiteOf(curriculum *CurriculumGraph, candidate, target NodeRef) bool {
	if candidate == target {
		return true
	}
	seen := map[NodeRef]bool{}
	queue := []NodeRef{target}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for prerequisite := range curriculum.Prerequisites[current] {
			if prerequisite == candidate {
				return true
			}
			if !seen[prerequisite] {
				seen[prerequisite] = true
				queue = append(queue, prerequisite)
			}
		}
	}
	return false
}

func estimateTodayMinutes(node LessonNode, item QueueItem) int {
	work := problemsForQueueItem(node, item)
	minutes := 0
	if item.Type == QueueLesson {
		minutes += 4
	}
	for _, knowledgePoint := range work.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			if problem.Type == ProblemMultipleChoice {
				minutes += 2
			} else {
				minutes += 5
			}
		}
	}
	if minutes == 0 {
		minutes = 5
	}
	return maxInt(5, minInt(20, minutes))
}

func nodeNeedsCleanConfirmation(learner LearnerProfile, courseID, nodeID ID) bool {
	for _, record := range learner.CapabilityState {
		if record.RollupNode.CourseID == courseID && record.RollupNode.NodeID == nodeID && record.NeedsCleanConfirmation {
			return true
		}
	}
	return false
}

func todayNodeDueAt(learner LearnerProfile, courseID, nodeID ID) time.Time {
	var earliest time.Time
	for _, record := range learner.CapabilityState {
		if record.RollupNode.CourseID != courseID || record.RollupNode.NodeID != nodeID || record.EligibleEvidenceCount == 0 {
			continue
		}
		if earliest.IsZero() || (!record.NextReviewAt.IsZero() && record.NextReviewAt.Before(earliest)) {
			earliest = record.NextReviewAt
		}
	}
	for _, hypothesis := range learner.PlacementHypotheses {
		if hypothesis.RollupNode.CourseID != courseID || hypothesis.RollupNode.NodeID != nodeID || hypothesis.ConfirmBy.IsZero() {
			continue
		}
		if earliest.IsZero() || hypothesis.ConfirmBy.Before(earliest) {
			earliest = hypothesis.ConfirmBy
		}
	}
	return earliest
}

func estimatedNodeRecall(learner LearnerProfile, courseID, nodeID ID, now time.Time) float64 {
	probability := 1.0
	found := false
	for _, record := range learner.CapabilityState {
		if record.RollupNode.CourseID != courseID || record.RollupNode.NodeID != nodeID || record.EligibleEvidenceCount == 0 {
			continue
		}
		found = true
		last := record.LastIndependentAt
		if last.IsZero() {
			last = record.LastObservedAt
		}
		interval := record.NextReviewAt.Sub(last)
		if interval <= 0 {
			interval = 24 * time.Hour
		}
		strengthHours := interval.Hours() / -math.Log(0.85)
		elapsedHours := math.Max(0, now.Sub(last).Hours())
		candidate := math.Exp(-elapsedHours / strengthHours)
		candidate *= 0.75 + 0.25*record.Confidence
		if candidate < probability {
			probability = candidate
		}
	}
	for _, hypothesis := range learner.PlacementHypotheses {
		if hypothesis.RollupNode.CourseID != courseID || hypothesis.RollupNode.NodeID != nodeID {
			continue
		}
		found = true
		interval := hypothesis.ConfirmBy.Sub(hypothesis.GrantedAt)
		if interval <= 0 {
			interval = 24 * time.Hour
		}
		strengthHours := interval.Hours() / -math.Log(0.85)
		elapsedHours := math.Max(0, now.Sub(hypothesis.GrantedAt).Hours())
		candidate := math.Exp(-elapsedHours/strengthHours) * hypothesis.Confidence
		if candidate < probability {
			probability = candidate
		}
	}
	if found {
		return clamp01(probability)
	}
	return 0.5
}

func dueCapabilitiesForNode(curriculum *CurriculumGraph, learner LearnerProfile, courseID, nodeID ID, now time.Time) []CapabilityRef {
	var references []CapabilityRef
	for _, reference := range curriculum.DueCapabilityRefs(learner, courseID, now) {
		if capability := curriculum.Capabilities[reference]; capability.RollupNode.NodeID == nodeID {
			references = append(references, reference)
		}
	}
	return references
}

func roundPolicyScore(value float64) float64 {
	return math.Round(value*1000) / 1000
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func idInSlice(values []ID, target ID) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
