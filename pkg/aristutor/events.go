package aristutor

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

func NewEvent(eventType EventType, learnerID, courseID, sessionID, nodeID ID, payload any) (Event, error) {
	data := jsonMap{}
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return Event{}, err
		}
		if err := json.Unmarshal(b, &data); err != nil {
			return Event{}, err
		}
	}
	now := time.Now().UTC()
	return Event{
		ID:        ID(fmt.Sprintf("evt_%d", now.UnixNano())),
		Type:      eventType,
		At:        now,
		LearnerID: learnerID,
		CourseID:  courseID,
		SessionID: sessionID,
		NodeID:    nodeID,
		Payload:   data,
	}, nil
}

func ReplayLearner(learnerID ID, courses map[ID]Course, events []Event) (LearnerProfile, error) {
	profile := NewLearnerProfile(learnerID)
	for _, event := range events {
		if event.LearnerID != "" && event.LearnerID != learnerID {
			continue
		}
		if err := ApplyEvent(&profile, courses, event); err != nil {
			return profile, err
		}
	}
	return profile, nil
}

func ApplyEvent(profile *LearnerProfile, courses map[ID]Course, event Event) error {
	if profile.Mastery == nil {
		profile.Mastery = map[ID]MasteryRecord{}
	}
	if profile.CapabilityMastery == nil {
		profile.CapabilityMastery = map[string]CapabilityMasteryRecord{}
	}
	if profile.Reviews == nil {
		profile.Reviews = map[ID]ReviewRecord{}
	}
	if profile.Queues == nil {
		profile.Queues = map[ID]LessonQueue{}
	}
	if profile.Notes == nil {
		profile.Notes = map[ID][]LearnerNote{}
	}
	if profile.Diagnostics == nil {
		profile.Diagnostics = map[ID]DiagnosticRecord{}
	}
	if profile.Remediations == nil {
		profile.Remediations = map[ID]RemediationCase{}
	}
	if profile.LessonBets == nil {
		profile.LessonBets = map[ID]LessonBet{}
	}
	if profile.Metadata == nil {
		profile.Metadata = map[string]any{}
	}
	switch event.Type {
	case EventLearnerCreated:
		if event.LearnerID != "" {
			profile.LearnerID = event.LearnerID
		}
		var payload LearnerCreatedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if payload.TenantID != "" {
			profile.TenantID = payload.TenantID
		}
	case EventLearningContractUpdated:
		var payload LearningContractUpdatedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		profile.LearningContract = payload.Contract
		profile.Constraints = append([]string(nil), payload.Contract.Constraints...)
	case EventTodayPlanOverridden:
		var payload TodayPlanOverriddenPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		profile.Metadata["last_today_override"] = map[string]any{
			"policy_version": payload.PolicyVersion,
			"recommended_id": payload.RecommendedID,
			"selected_id":    payload.SelectedID,
			"reason":         payload.Reason,
			"at":             event.At.Format(time.RFC3339Nano),
		}
	case EventSessionStarted:
		profile.Metadata["last_session_id"] = string(event.SessionID)
		profile.Metadata["last_course_id"] = string(event.CourseID)
		profile.Metadata["last_seed"] = event.Payload["seed"]
	case EventQueuePlanned:
		var queue LessonQueue
		if err := decodePayload(event.Payload, &queue); err != nil {
			return err
		}
		if queue.CourseID == "" {
			queue.CourseID = event.CourseID
		}
		delete(profile.LessonBets, queue.CourseID)
		clearServedContent(profile, queue.CourseID, queue.ID, false)
		profile.Queues[queue.CourseID] = queue
	case EventContentServed:
		var payload ContentServedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		clearServedContent(profile, event.CourseID, payload.QueueID, true)
		for contextKey, version := range payload.Versions {
			profile.Metadata[servedContentMetadataKey(event.CourseID, payload.QueueID, event.NodeID, contextKey)] = version
		}
		profile.Metadata[servedContentMetadataKey(event.CourseID, payload.QueueID, event.NodeID, "served_at")] = event.At.Format(time.RFC3339Nano)
	case EventWorkProgressed:
		var payload WorkProgressPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		setWorkProgress(profile, event.CourseID, payload.QueueID, event.NodeID, payload.ScreenIndex)
	case EventLessonBetStarted:
		var payload LessonBetStartedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if payload.QueueID == "" || event.NodeID == "" || len(payload.SelectedProblems) == 0 {
			return errors.New("lesson bet requires a queue, node, and selected problems")
		}
		profile.LessonBets[event.CourseID] = LessonBet{
			QueueID:           payload.QueueID,
			NodeID:            event.NodeID,
			ReturnScreenIndex: payload.ReturnScreenIndex,
			SelectedProblems:  append([]CompletedProblem(nil), payload.SelectedProblems...),
			StartedAt:         event.At,
		}
		profile.Metadata[lessonBetAttemptKey(event.CourseID, payload.QueueID, event.NodeID)] = true
		setWorkProgress(profile, event.CourseID, payload.QueueID, event.NodeID, payload.ReturnScreenIndex)
	case EventProblemAnswered:
		var payload ProblemAnsweredPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if err := validateEvidenceObservations(payload.Evidence); err != nil {
			return fmt.Errorf("validate problem evidence: %w", err)
		}
		keyPrefix := fmt.Sprintf("problem:%s:%s:%s", event.NodeID, payload.KnowledgePointID, payload.ProblemID)
		attemptsKey := keyPrefix + ":attempts"
		profile.Metadata[attemptsKey] = intFromAny(profile.Metadata[attemptsKey]) + 1
		profile.Metadata[keyPrefix+":last_satisfactory"] = payload.Satisfactory
		profile.Metadata[keyPrefix+":last_feedback"] = payload.Feedback
		if payload.Satisfactory {
			queueID := payload.QueueID
			if queueID == "" {
				if queue, ok := profile.Queues[event.CourseID]; ok && queue.SessionID == event.SessionID {
					queueID = queue.ID
				}
			}
			setCompletedProblem(profile, event.CourseID, queueID, event.NodeID, payload.KnowledgePointID, payload.ProblemID)
			recordProblemCompletion(profile, event, payload)
		}
		if payload.PracticeMode == PracticeModeLessonBet && !payload.Satisfactory {
			if bet, ok := activeLessonBet(*profile, event.CourseID, payload.QueueID, event.NodeID); ok &&
				containsCompletedProblem(bet.SelectedProblems, payload.KnowledgePointID, payload.ProblemID) {
				clearCompletedProblems(profile, event.CourseID, bet.QueueID, bet.NodeID, bet.SelectedProblems)
				setWorkProgress(profile, event.CourseID, bet.QueueID, bet.NodeID, bet.ReturnScreenIndex)
				delete(profile.LessonBets, event.CourseID)
			}
		}
		if err := applyEvidenceObservations(profile, event, payload.Evidence); err != nil {
			return fmt.Errorf("apply problem evidence: %w", err)
		}
	case EventActivityAssessed:
		var payload ActivityAssessedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if err := validateEvidenceObservations(payload.Evidence); err != nil {
			return fmt.Errorf("validate activity evidence: %w", err)
		}
		if err := applyEvidenceObservations(profile, event, payload.Evidence); err != nil {
			return fmt.Errorf("apply activity evidence: %w", err)
		}
	case EventAssessmentAdjudicated:
		var payload AssessmentAdjudicatedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if err := validateEvidenceObservations(payload.Evidence); err != nil {
			return fmt.Errorf("validate adjudicated evidence: %w", err)
		}
		if err := applyEvidenceObservations(profile, event, payload.Evidence); err != nil {
			return fmt.Errorf("apply adjudicated evidence: %w", err)
		}
	case EventLessonCompleted:
		var payload LessonCompletedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		applyCompletion(profile, courses, event.CourseID, event.NodeID, event.At, payload)
		delete(profile.LessonBets, event.CourseID)
		clearWorkProgress(profile, event.CourseID, event.NodeID)
	case EventLessonFailed:
		var payload LessonFailedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		applyFailure(profile, courses, event.CourseID, event.NodeID, event.At, payload)
		delete(profile.LessonBets, event.CourseID)
		clearWorkProgress(profile, event.CourseID, event.NodeID)
	case EventReviewCompleted:
		var payload ReviewCompletedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		applyReview(profile, courses, event.CourseID, event.NodeID, event.At, payload)
		delete(profile.LessonBets, event.CourseID)
		clearWorkProgress(profile, event.CourseID, event.NodeID)
	case EventDiagnosticStarted:
		var payload DiagnosticStartedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if payload.MaxQuestions <= 0 {
			payload.MaxQuestions = 6
		}
		profile.Diagnostics[event.CourseID] = DiagnosticRecord{
			CourseID: event.CourseID, Status: "active", StartedAt: event.At,
			MaxQuestions: payload.MaxQuestions, Tested: map[ID]bool{}, Passed: map[ID]bool{},
		}
	case EventDiagnosticAnswered:
		var payload DiagnosticAnsweredPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		applyDiagnosticAnswer(profile, courses, event.CourseID, event.NodeID, event.At, payload)
		clearWorkProgress(profile, event.CourseID, event.NodeID)
	case EventDiagnosticCancelled:
		record := profile.Diagnostics[event.CourseID]
		if record.Status == "active" {
			record.Status = "cancelled"
			record.CompletedAt = event.At
			profile.Diagnostics[event.CourseID] = record
		}
		delete(profile.Queues, event.CourseID)
		delete(profile.LessonBets, event.CourseID)
		clearCourseWork(profile, event.CourseID)
	case EventRemediationStarted:
		var payload RemediationStartedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if payload.CaseID == "" {
			return errors.New("remediation case id is required")
		}
		for _, existing := range profile.Remediations {
			if remediationIsUnresolved(existing.Status) && existing.Target == payload.Target {
				// Concurrent failure handlers may both try to open the same case.
				// Keep the projection idempotent while retaining both audit events.
				return nil
			}
		}
		completed := make(map[string]bool, len(payload.Prerequisites))
		for _, prerequisite := range payload.Prerequisites {
			completed[nodeRefKey(prerequisite)] = false
		}
		profile.Remediations[payload.CaseID] = RemediationCase{
			ID:                     payload.CaseID,
			Target:                 payload.Target,
			KnowledgePointID:       payload.KnowledgePointID,
			Status:                 RemediationOpen,
			TriggerReason:          payload.TriggerReason,
			TriggerFailureCount:    payload.TriggerFailureCount,
			Prerequisites:          append([]NodeRef(nil), payload.Prerequisites...),
			CompletedPrerequisites: completed,
			LastOutcome:            "remediation opened",
			OwnerID:                "system-remediation-triage",
			NextAction:             "complete prerequisite intervention and retest",
			TriggeredAt:            event.At,
			UpdatedAt:              event.At,
		}
	case EventRemediationResolved:
		var payload RemediationResolvedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		remediation, ok := profile.Remediations[payload.CaseID]
		if !ok {
			return fmt.Errorf("remediation case %q not found", payload.CaseID)
		}
		remediation.OwnerID = payload.OwnerID
		remediation.NextAction = strings.TrimSpace(payload.NextAction)
		remediation.ResolutionKind = payload.Kind
		remediation.ResolutionRationale = strings.TrimSpace(payload.Rationale)
		remediation.ResolvedBy = payload.ResolvedBy
		remediation.ResolvedAt = event.At
		remediation.Replacement = payload.Replacement
		remediation.BypassUntil = payload.BypassUntil
		remediation.UpdatedAt = event.At
		remediation.LastOutcome = "adjudicated: " + string(payload.Kind)
		switch payload.Kind {
		case ResolutionAlternateRepresentation, ResolutionPrerequisiteSplit:
			remediation.Status = RemediationOpen
			remediation.RetestAttempts = 0
			remediation.CompletedAt = time.Time{}
		case ResolutionContentDefect, ResolutionEvaluatorDispute, ResolutionHumanReview:
			remediation.Status = RemediationEscalated
			remediation.CompletedAt = time.Time{}
		case ResolutionRecovered:
			remediation.Status = RemediationRecovered
			remediation.CompletedAt = event.At
		case ResolutionTemporaryBypass, ResolutionCurriculumMigration:
			remediation.Status = RemediationResolved
			remediation.CompletedAt = event.At
		default:
			return fmt.Errorf("unsupported remediation resolution kind %q", payload.Kind)
		}
		profile.Remediations[payload.CaseID] = remediation
	case EventNoteAdded:
		var payload NoteAddedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		profile.Notes[event.NodeID] = append(profile.Notes[event.NodeID], LearnerNote{
			At:      event.At,
			Source:  payload.Source,
			Content: payload.Content,
		})
	}
	return nil
}

func setWorkProgress(profile *LearnerProfile, courseID, queueID, nodeID ID, screenIndex int) {
	prefix := workProgressKey(courseID)
	profile.Metadata[prefix+":queue_id"] = string(queueID)
	profile.Metadata[prefix+":node_id"] = string(nodeID)
	profile.Metadata[prefix+":screen_index"] = screenIndex
}

func clearWorkProgress(profile *LearnerProfile, courseID, nodeID ID) {
	prefix := workProgressKey(courseID)
	if stringFromAny(profile.Metadata[prefix+":node_id"]) != string(nodeID) {
		return
	}
	delete(profile.Metadata, prefix+":queue_id")
	delete(profile.Metadata, prefix+":node_id")
	delete(profile.Metadata, prefix+":screen_index")
}

func clearCourseWork(profile *LearnerProfile, courseID ID) {
	prefix := workProgressKey(courseID) + ":"
	for key := range profile.Metadata {
		if strings.HasPrefix(key, prefix) {
			delete(profile.Metadata, key)
		}
	}
}

func activeLessonBet(profile LearnerProfile, courseID, queueID, nodeID ID) (LessonBet, bool) {
	bet, ok := profile.LessonBets[courseID]
	if !ok || bet.QueueID == "" || bet.NodeID == "" {
		return LessonBet{}, false
	}
	if queueID != "" && bet.QueueID != queueID {
		return LessonBet{}, false
	}
	if nodeID != "" && bet.NodeID != nodeID {
		return LessonBet{}, false
	}
	return bet, true
}

func lessonBetAttemptKey(courseID, queueID, nodeID ID) string {
	return fmt.Sprintf("lesson_bet_attempted:%s:%s:%s", courseID, queueID, nodeID)
}

func containsCompletedProblem(problems []CompletedProblem, knowledgePointID, problemID ID) bool {
	for _, problem := range problems {
		if problem.KnowledgePointID == knowledgePointID && problem.ProblemID == problemID {
			return true
		}
	}
	return false
}

func clearCompletedProblems(profile *LearnerProfile, courseID, queueID, nodeID ID, problems []CompletedProblem) {
	for _, problem := range problems {
		delete(profile.Metadata, completedProblemKey(courseID, queueID, nodeID, problem.KnowledgePointID, problem.ProblemID))
	}
}

func recordProblemCompletion(profile *LearnerProfile, event Event, payload ProblemAnsweredPayload) {
	if event.CourseID == "" || event.NodeID == "" || payload.KnowledgePointID == "" || payload.ProblemID == "" {
		return
	}
	for index := range profile.ProblemCompletions {
		record := &profile.ProblemCompletions[index]
		if record.CourseID != event.CourseID || record.NodeID != event.NodeID ||
			record.KnowledgePointID != payload.KnowledgePointID || record.ProblemID != payload.ProblemID {
			continue
		}
		if record.FirstCompletedAt.IsZero() || event.At.Before(record.FirstCompletedAt) {
			record.FirstCompletedAt = event.At
		}
		if record.LastCompletedAt.IsZero() || event.At.After(record.LastCompletedAt) {
			record.LastCompletedAt = event.At
		}
		record.CompletionCount++
		return
	}
	profile.ProblemCompletions = append(profile.ProblemCompletions, ProblemCompletion{
		CourseID:         event.CourseID,
		NodeID:           event.NodeID,
		KnowledgePointID: payload.KnowledgePointID,
		ProblemID:        payload.ProblemID,
		FirstCompletedAt: event.At,
		LastCompletedAt:  event.At,
		CompletionCount:  1,
	})
}

func workProgressKey(courseID ID) string {
	return fmt.Sprintf("work:%s", courseID)
}

func setCompletedProblem(profile *LearnerProfile, courseID, queueID, nodeID, kpID, problemID ID) {
	if queueID == "" || nodeID == "" || kpID == "" || problemID == "" {
		return
	}
	profile.Metadata[completedProblemKey(courseID, queueID, nodeID, kpID, problemID)] = true
}

func completedProblemKey(courseID, queueID, nodeID, kpID, problemID ID) string {
	return completedProblemPrefix(courseID, queueID, nodeID) + fmt.Sprintf("%s:%s", kpID, problemID)
}

func completedProblemPrefix(courseID, queueID, nodeID ID) string {
	return fmt.Sprintf("%s:completed_problem:%s:%s:", workProgressKey(courseID), queueID, nodeID)
}

func applyCompletion(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time, payload LessonCompletedPayload) {
	record := profile.Mastery[nodeID]
	record.Attempts++
	record.Correct += payload.Correct
	record.UpdatedAt = at
	updateTimingEvidence(&record, payload.AverageDurationMS, payload.TimedAttempts)
	if payload.Total <= 0 || payload.Correct*5 >= payload.Total*4 {
		record.IsMastered = true
		record.Confidence = 1
		record.Provisional = false
		record.LastFailure = nil
		profile.Mastery[nodeID] = record
		clearFailureCounters(profile, nodeID)
		markRemediationSuccess(profile, courseID, nodeID, at, payload.RemediationID)
		if catalogNodeIsNonAssessableOrientation(courses, courseID, nodeID) {
			// Reading the motivation page completes it, but it is not verified
			// practice and should never enter the spaced-review schedule.
			delete(profile.Reviews, nodeID)
			return
		}
		scheduleInitialReview(profile, nodeID, at, reviewPerformanceScore(payload.Correct, payload.Total, payload.Attempts))
		applyImplicitReview(profile, courses, courseID, nodeID, at)
		awardVerifiedPractice(profile, at, 10+qualityBonus(reviewPerformanceScore(payload.Correct, payload.Total, payload.Attempts)))
		return
	}
	record.IsMastered = false
	record.Fluent = false
	record.LastFailure = &at
	profile.Mastery[nodeID] = record
}

func applyFailure(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time, payload LessonFailedPayload) {
	record := profile.Mastery[nodeID]
	record.Attempts++
	record.UpdatedAt = at
	record.IsMastered = false
	record.Fluent = false
	record.LastFailure = &at
	profile.Mastery[nodeID] = record
	key := fmt.Sprintf("failure_count:%s:%s", nodeID, payload.KnowledgePointID)
	count := intFromAny(profile.Metadata[key]) + 1
	profile.Metadata[key] = count
	if payload.RemediationID != "" {
		remediation, ok := profile.Remediations[payload.RemediationID]
		if ok && remediation.Status == RemediationOpen {
			remediation.UpdatedAt = at
			if remediation.Target.CourseID == courseID && remediation.Target.NodeID == nodeID {
				remediation.RetestAttempts++
				remediation.LastOutcome = "target retest failed"
				if remediation.RetestAttempts >= 2 {
					remediation.Status = RemediationEscalated
					remediation.CompletedAt = at
					remediation.LastOutcome = "escalated after two failed target retests"
					remediation.OwnerID = "system-remediation-triage"
					remediation.NextAction = "human adjudication required before another target retest"
				}
			} else {
				remediation.LastOutcome = "prerequisite practice failed"
			}
			profile.Remediations[payload.RemediationID] = remediation
		}
		// The active case already owns the intervention. Do not also reopen the
		// legacy key-prerequisite review path for a failed remedy or retest.
		return
	}
	if count < 2 {
		return
	}
	graph := graphFor(courses, courseID)
	if graph == nil {
		return
	}
	for _, prereq := range graph.KeyPrerequisites(nodeID, payload.KnowledgePointID) {
		scheduleReviewAt(profile, prereq, at, at)
	}
}

func applyReview(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time, payload ReviewCompletedPayload) {
	score := reviewPerformanceScore(payload.Correct, payload.Total, payload.Attempts)
	success := (payload.Total <= 0 || payload.Correct*5 >= payload.Total*4) && !payload.LookedUp
	if payload.Attempts > 0 {
		minimumTrailing := payload.Total
		if minimumTrailing > 2 {
			minimumTrailing = 2
		}
		if minimumTrailing < 1 {
			minimumTrailing = 1
		}
		success = success && score >= 0.6 && payload.TrailingSatisfactory >= minimumTrailing
	}
	scheduleExplicitReview(profile, nodeID, at, score, payload.LookedUp, success)
	record := profile.Mastery[nodeID]
	updateTimingEvidence(&record, payload.AverageDurationMS, payload.TimedAttempts)
	if !success {
		record.Fluent = false
		if payload.RemediationID != "" {
			record.IsMastered = false
			record.Provisional = false
			record.UpdatedAt = at
			record.LastFailure = &at
			markRemediationPrerequisiteFailure(profile, courseID, nodeID, at, payload.RemediationID)
		}
	} else if payload.AutomaticityThresholdMS > 0 && payload.AverageDurationMS > 0 {
		record.Fluent = payload.AverageDurationMS <= payload.AutomaticityThresholdMS
	}
	profile.Mastery[nodeID] = record
	if success {
		clearFailureCounters(profile, nodeID)
		markRemediationSuccess(profile, courseID, nodeID, at, payload.RemediationID)
		applyImplicitReview(profile, courses, courseID, nodeID, at)
		awardVerifiedPractice(profile, at, 6+qualityBonus(score))
	}
}

func markRemediationPrerequisiteFailure(profile *LearnerProfile, courseID, nodeID ID, at time.Time, caseID ID) {
	remediation, ok := profile.Remediations[caseID]
	if !ok || remediation.Status != RemediationOpen {
		return
	}
	for _, prerequisite := range remediation.Prerequisites {
		if prerequisite.CourseID == courseID && prerequisite.NodeID == nodeID {
			remediation.UpdatedAt = at
			remediation.LastOutcome = "prerequisite retrieval failed; relearning required"
			profile.Remediations[caseID] = remediation
			return
		}
	}
}

func markRemediationSuccess(profile *LearnerProfile, courseID, nodeID ID, at time.Time, preferredCaseID ID) {
	for caseID, remediation := range profile.Remediations {
		if !remediationIsUnresolved(remediation.Status) {
			continue
		}
		matchedPrerequisite := false
		if remediation.Status == RemediationOpen {
			for _, prerequisite := range remediation.Prerequisites {
				if prerequisite.CourseID == courseID && prerequisite.NodeID == nodeID {
					if remediation.CompletedPrerequisites == nil {
						remediation.CompletedPrerequisites = map[string]bool{}
					}
					remediation.CompletedPrerequisites[nodeRefKey(prerequisite)] = true
					matchedPrerequisite = true
				}
			}
		}
		if matchedPrerequisite {
			remediation.UpdatedAt = at
			remediation.LastOutcome = "prerequisite practice succeeded"
		}
		isTarget := remediation.Target.CourseID == courseID && remediation.Target.NodeID == nodeID
		if isTarget && remediationPrerequisitesComplete(remediation) && (preferredCaseID == "" || preferredCaseID == caseID) {
			remediation.Status = RemediationRecovered
			remediation.UpdatedAt = at
			remediation.CompletedAt = at
			remediation.LastOutcome = "target retest succeeded"
		}
		profile.Remediations[caseID] = remediation
	}
}

func remediationIsUnresolved(status RemediationStatus) bool {
	return status == RemediationOpen || status == RemediationEscalated
}

func remediationPrerequisitesComplete(remediation RemediationCase) bool {
	for _, prerequisite := range remediation.Prerequisites {
		if !remediation.CompletedPrerequisites[nodeRefKey(prerequisite)] {
			return false
		}
	}
	return true
}

func nodeRefKey(reference NodeRef) string {
	return string(reference.CourseID) + "\x00" + string(reference.NodeID)
}

func clearFailureCounters(profile *LearnerProfile, nodeID ID) {
	prefix := fmt.Sprintf("failure_count:%s:", nodeID)
	for key := range profile.Metadata {
		if strings.HasPrefix(key, prefix) {
			delete(profile.Metadata, key)
		}
	}
}

func applyDiagnosticAnswer(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time, payload DiagnosticAnsweredPayload) {
	record := profile.Diagnostics[courseID]
	if record.Tested == nil {
		record.Tested = map[ID]bool{}
	}
	if record.Passed == nil {
		record.Passed = map[ID]bool{}
	}
	if !record.Tested[nodeID] {
		record.QuestionsAnswered++
	}
	record.Tested[nodeID] = true
	record.Passed[nodeID] = payload.Passed
	graph := graphFor(courses, courseID)
	if payload.Passed && graph != nil {
		for _, inferred := range append([]ID{nodeID}, prerequisiteClosure(graph, nodeID)...) {
			mastery := profile.Mastery[inferred]
			if !mastery.IsMastered || mastery.Provisional {
				mastery.IsMastered = true
				mastery.UpdatedAt = at
				mastery.Confidence = 0.65
				mastery.Provisional = true
				if inferred == nodeID {
					updateTimingEvidence(&mastery, payload.AverageDurationMS, payload.TimedAttempts)
				}
				profile.Mastery[inferred] = mastery
				scheduleReviewAt(profile, inferred, at.Add(24*time.Hour), at)
			}
		}
	} else if !payload.Passed {
		mastery := profile.Mastery[nodeID]
		mastery.IsMastered = false
		mastery.UpdatedAt = at
		mastery.LastFailure = &at
		mastery.Provisional = false
		profile.Mastery[nodeID] = mastery
	}
	if payload.Complete || record.QuestionsAnswered >= record.MaxQuestions {
		record.Status = "completed"
		record.CompletedAt = at
	}
	profile.Diagnostics[courseID] = record
}

func prerequisiteClosure(graph *Graph, nodeID ID) []ID {
	seen := map[ID]bool{}
	stack := []ID{nodeID}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for prerequisite := range graph.Prerequisites[current] {
			if !seen[prerequisite] {
				seen[prerequisite] = true
				stack = append(stack, prerequisite)
			}
		}
	}
	result := make([]ID, 0, len(seen))
	for id := range seen {
		result = append(result, id)
	}
	return result
}

func updateTimingEvidence(record *MasteryRecord, averageMS int64, attempts int) {
	if averageMS <= 0 || attempts <= 0 {
		return
	}
	total := record.AverageDurationMS*int64(record.TimedAttempts) + averageMS*int64(attempts)
	record.TimedAttempts += attempts
	record.AverageDurationMS = total / int64(record.TimedAttempts)
}

func qualityBonus(score float64) int {
	if score >= 0.99 {
		return 5
	}
	if score >= 0.8 {
		return 3
	}
	return 1
}

func awardVerifiedPractice(profile *LearnerProfile, at time.Time, points int) {
	if points <= 0 {
		return
	}
	profile.Rewards.ExperiencePoints += points
	today := at.UTC().Format("2006-01-02")
	if profile.Rewards.LastPracticeDate == today {
		return
	}
	previous, err := time.Parse("2006-01-02", profile.Rewards.LastPracticeDate)
	if err == nil && today == previous.AddDate(0, 0, 1).Format("2006-01-02") {
		profile.Rewards.CurrentStreak++
	} else {
		profile.Rewards.CurrentStreak = 1
	}
	if profile.Rewards.CurrentStreak > profile.Rewards.LongestStreak {
		profile.Rewards.LongestStreak = profile.Rewards.CurrentStreak
	}
	profile.Rewards.LastPracticeDate = today
}

func applyImplicitReview(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time) {
	graph, err := NewCurriculumGraph(courses)
	if err != nil {
		return
	}
	for encompassed, weight := range graph.EncompassedClosure(nodeID) {
		if catalogNodeIsNonAssessableOrientation(courses, courseID, encompassed) {
			continue
		}
		record, ok := profile.Mastery[encompassed]
		if !ok || !record.IsMastered {
			continue
		}
		review := profile.Reviews[encompassed]
		applyImplicitReviewCredit(&review, encompassed, at, weight)
		profile.Reviews[encompassed] = review
	}
}

func catalogNodeIsNonAssessableOrientation(courses map[ID]Course, courseID, nodeID ID) bool {
	course, ok := courses[courseID]
	if !ok {
		return false
	}
	for _, node := range course.Nodes {
		if node.ID == nodeID {
			return isNonAssessableCourseOrientation(node)
		}
	}
	return false
}

func scheduleReviewAt(profile *LearnerProfile, nodeID ID, dueAt, scheduledAt time.Time) {
	review := profile.Reviews[nodeID]
	review.NodeID = nodeID
	review.DueAt = dueAt
	if review.EaseFactor == 0 {
		review.EaseFactor = defaultReviewEase
	}
	if review.IntervalHours == 0 && dueAt.After(scheduledAt) {
		review.IntervalHours = dueAt.Sub(scheduledAt).Hours()
	}
	review.LastScheduledAt = scheduledAt
	profile.Reviews[nodeID] = review
}

func graphFor(courses map[ID]Course, courseID ID) *Graph {
	course, ok := courses[courseID]
	if !ok {
		return nil
	}
	graph, err := NewGraph(course)
	if err != nil {
		return nil
	}
	return graph
}

func decodePayload(payload jsonMap, out any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func intFromAny(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		i, _ := v.Int64()
		return int(i)
	default:
		return 0
	}
}

func stringFromAny(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case ID:
		return string(v)
	default:
		return ""
	}
}
