package arisstudy

import (
	"errors"
	"fmt"
	"time"
)

func (s Service) FinishQueueItem(learnerID, courseID, sessionID ID, item QueueItem, correct, total int) (LearnerProfile, error) {
	return s.FinishQueueItemWithEvidence(learnerID, courseID, sessionID, item, FinishEvidence{Correct: correct, Total: total})
}

func (s Service) FinishQueueItemWithEvidence(learnerID, courseID, sessionID ID, item QueueItem, evidence FinishEvidence) (LearnerProfile, error) {
	correct, total := evidence.Correct, evidence.Total
	s.Logger.Debugf("finish queue item learner=%s course=%s session=%s type=%s node=%s correct=%d total=%d", learnerID, courseID, sessionID, item.Type, item.NodeID, correct, total)
	queueID := ID("")
	var activeQueue LessonQueue
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	course, err := s.Course(courseID)
	if err != nil {
		return LearnerProfile{}, err
	}
	if queue, ok := learner.Queues[courseID]; ok && (sessionID == "" || queue.SessionID == sessionID) {
		if err := validateQueueRelease(queue, course); err != nil {
			return LearnerProfile{}, err
		}
		queueID = queue.ID
		activeQueue = queue
		if sessionID == "" {
			sessionID = queue.SessionID
		}
		if evidence.RequireStoredEvidence {
			matched := false
			var activeItem QueueItem
			for _, queuedItem := range queue.Items {
				if queuedItem.NodeID == item.NodeID && queuedItem.Type == item.Type {
					matched = true
					activeItem = queuedItem
					break
				}
			}
			if !matched {
				return LearnerProfile{}, errors.New("finished item does not belong to the active queue")
			}
			item = activeItem
			started := queueItemStarted(learner, courseID, queue.ID, activeItem.NodeID)
			switch activeItem.Type {
			case QueueLesson:
				failureRetry := activeItem.RemediationID == "" && lessonRetryAfterFirstFailure(learner, course, activeItem.NodeID)
				if activeItem.RemediationID == "" && nodeLearningState(course, activeItem.NodeID, learner).RecoveryRequired && !failureRetry {
					return LearnerProfile{}, errors.New("lesson is awaiting its scheduled fresh recovery review")
				}
				if isUnresolvedRemediationTarget(learner, courseID, activeItem.NodeID) {
					return LearnerProfile{}, errors.New("lesson is blocked by an unresolved remediation case")
				}
				if nodeProgressionSatisfied(nodeLearningState(course, activeItem.NodeID, learner)) && !started {
					return LearnerProfile{}, errors.New("lesson activity is already progression-satisfied")
				}
				if !lessonAttemptFresh(nodeActivityProgress(learner, courseID, activeItem.NodeID), queue.CreatedAt) {
					return LearnerProfile{}, errors.New("lesson attempt is already finished; load a fresh queue before retrying")
				}
				if activeItem.RemediationID != "" && !remediationQueueItemActionable(learner, courseID, activeItem) {
					return LearnerProfile{}, errors.New("remediation lesson is no longer actionable")
				}
			case QueueReview:
				if queueItemFinished(learner, courseID, queue.ID, activeItem.NodeID) {
					return LearnerProfile{}, errors.New("review attempt is already finished")
				}
				forced := s.DebugUI && activeItem.DebugForce && reviewAttemptFresh(learner, course, activeItem, queue.CreatedAt)
				if !forced && !started {
					if !reviewAttemptFresh(learner, course, activeItem, queue.CreatedAt) {
						return LearnerProfile{}, errors.New("review requires a fresh queue attempt")
					}
					if !nodeCapabilityReviewDue(learner, courseID, course.ReleaseID, activeItem.NodeID, s.now()) {
						return LearnerProfile{}, errors.New("review is not currently due")
					}
				}
			case QueueRemedy:
				if queueItemFinished(learner, courseID, queue.ID, activeItem.NodeID) {
					return LearnerProfile{}, errors.New("remedy attempt is already finished")
				}
				if !remediationAttemptFresh(learner, activeItem, queue.CreatedAt) {
					return LearnerProfile{}, errors.New("remedy attempt is already finished")
				}
				if !started && !remediationQueueItemActionable(learner, courseID, activeItem) {
					return LearnerProfile{}, errors.New("remedy is no longer actionable")
				}
			case QueueRetest:
				if !started && !remediationQueueItemActionable(learner, courseID, activeItem) {
					return LearnerProfile{}, errors.New("remediation retest is not actionable")
				}
				if !remediationAttemptFresh(learner, activeItem, queue.CreatedAt) {
					return LearnerProfile{}, errors.New("remediation retest attempt is already finished; load a fresh queue before retrying")
				}
			case QueueDiagnostic:
				if learner.Diagnostics[courseID].Tested[activeItem.NodeID] {
					return LearnerProfile{}, errors.New("diagnostic item is already complete")
				}
			}
		}
	}
	if evidence.RequireStoredEvidence && queueID == "" {
		return LearnerProfile{}, errors.New("cannot finish work outside the active queue")
	}
	lessonBet, lessonBetActive := activeLessonBet(learner, courseID, queueID, item.NodeID)
	stats := ProblemAttemptStats{}
	if queueID != "" {
		if lessonBetActive {
			stats, err = s.Store.ProblemAttemptStatsForMode(learnerID, courseID, sessionID, queueID, item.NodeID, PracticeModeLessonBet)
		} else {
			stats, err = s.Store.ProblemAttemptStatsExcludingMode(learnerID, courseID, sessionID, queueID, item.NodeID, PracticeModeLessonBet)
		}
		if err != nil {
			return LearnerProfile{}, err
		}
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LearnerProfile{}, err
	}
	node, ok := graph.Nodes[item.NodeID]
	if !ok {
		return LearnerProfile{}, fmt.Errorf("node %q not found", item.NodeID)
	}
	workNode := problemsForActiveQueueItem(node, item, learner, courseID, activeQueue)
	if lessonBetActive {
		if item.Type != QueueLesson {
			return LearnerProfile{}, errors.New("lesson bet does not match the active queue item")
		}
		workNode = problemsForSelectedProblems(workNode, lessonBet.SelectedProblems)
	}
	expected := problemCount(workNode)
	if evidence.RequireStoredEvidence && stats.Attempts == 0 && !isNonAssessableCourseOrientation(node) {
		return LearnerProfile{}, errors.New("cannot finish work without stored problem attempts")
	}
	if stats.Attempts > 0 {
		correct, total = stats.CompletedProblems, expected
	}
	averageDuration := stats.AverageDurationMS()
	lookedUp := evidence.LookedUp
	if evidence.RequireStoredEvidence {
		assistance, assistanceErr := s.Store.AssistanceForAttempt(learnerID, courseID, sessionID, queueID, item.NodeID)
		if assistanceErr != nil {
			return LearnerProfile{}, assistanceErr
		}
		lookedUp, _ = assistanceSummary(assistance)
	}
	passed := completionEvidencePasses(correct, total, stats)
	if lessonBetActive && !passed {
		return LearnerProfile{}, errors.New("complete every lesson bet problem before finishing")
	}
	switch item.Type {
	case QueueReview, QueueRemedy:
		return s.recordReviewCompleted(learnerID, courseID, sessionID, item.NodeID, ReviewCompletedPayload{
			QueueID:                 queueID,
			ReleaseID:               course.ReleaseID,
			Correct:                 correct,
			Total:                   total,
			Attempts:                stats.Attempts,
			Mistakes:                stats.Mistakes,
			TrailingSatisfactory:    stats.TrailingSatisfactory,
			LookedUp:                lookedUp,
			AverageDurationMS:       averageDuration,
			TimedAttempts:           stats.TimedAttempts,
			AutomaticityThresholdMS: automaticityThresholdMS(workNode),
			RemediationID:           item.RemediationID,
		})
	case QueueLesson, QueueRetest:
		if stats.Attempts > 0 && !passed {
			return s.recordLessonFailed(learnerID, courseID, sessionID, item.NodeID, LessonFailedPayload{
				ReleaseID: course.ReleaseID, KnowledgePointID: weakestKnowledgePoint(workNode, stats),
				Reason: "verified attempts did not meet the activity-completion threshold", RemediationID: item.RemediationID,
			})
		}
		return s.recordLessonCompleted(learnerID, courseID, sessionID, item.NodeID, LessonCompletedPayload{
			ReleaseID:            course.ReleaseID,
			Correct:              correct,
			Total:                total,
			Attempts:             stats.Attempts,
			Mistakes:             stats.Mistakes,
			TrailingSatisfactory: stats.TrailingSatisfactory,
			AverageDurationMS:    averageDuration,
			TimedAttempts:        stats.TimedAttempts,
			RemediationID:        item.RemediationID,
		})
	case QueueDiagnostic:
		diagnostic := learner.Diagnostics[courseID]
		complete := diagnostic.QuestionsAnswered+1 >= diagnostic.MaxQuestions
		event, eventErr := NewEvent(EventDiagnosticAnswered, learnerID, courseID, sessionID, item.NodeID, DiagnosticAnsweredPayload{
			ReleaseID: course.ReleaseID, Passed: passed && !lookedUp, AverageDurationMS: averageDuration,
			TimedAttempts: stats.TimedAttempts, Complete: complete,
		})
		if eventErr != nil {
			return LearnerProfile{}, eventErr
		}
		if err := s.Store.AppendEvent(event); err != nil {
			return LearnerProfile{}, err
		}
		return s.Learner(learnerID)
	default:
		return LearnerProfile{}, fmt.Errorf("unknown queue item type %q", item.Type)
	}
}

func completionEvidencePasses(correct, total int, stats ProblemAttemptStats) bool {
	if total <= 0 || correct < total {
		return false
	}
	if stats.Attempts == 0 {
		return correct*5 >= total*4
	}
	minimumTrailing := total
	if minimumTrailing > 2 {
		minimumTrailing = 2
	}
	if minimumTrailing < 1 {
		minimumTrailing = 1
	}
	return reviewPerformanceScore(correct, total, stats.Attempts) >= 0.6 && stats.TrailingSatisfactory >= minimumTrailing
}

func problemCount(node LessonNode) int {
	total := 0
	for _, kp := range node.KnowledgePoints {
		total += len(kp.Problems)
	}
	return total
}

func weakestKnowledgePoint(node LessonNode, stats ProblemAttemptStats) ID {
	var weakest ID
	worstScore := 2.0
	for _, kp := range node.KnowledgePoints {
		kpStats := stats.ByKnowledgePoint[kp.ID]
		score := 0.0
		if kpStats.Attempts > 0 {
			score = float64(kpStats.Satisfactory) / float64(kpStats.Attempts)
		}
		if weakest == "" || score < worstScore {
			weakest, worstScore = kp.ID, score
		}
	}
	return weakest
}

func automaticityThresholdMS(node LessonNode) int64 {
	var total int64
	count := 0
	for _, kp := range node.KnowledgePoints {
		for _, problem := range kp.Problems {
			if problem.Type == ProblemMultipleChoice {
				total += 45_000
			} else {
				total += 120_000
			}
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return total / int64(count)
}

func (s Service) QueueNeedsGeneration(learnerID, courseID ID) (bool, error) {
	_, err := s.nextWorkItemFromQueue(learnerID, courseID)
	if err == nil {
		return false, nil
	}
	if isQueueUnavailableError(err) {
		return true, nil
	}
	return false, err
}

func (s Service) RecordLessonCompleted(learnerID, courseID, sessionID, nodeID ID, correct, total int) (LearnerProfile, error) {
	return s.recordLessonCompleted(learnerID, courseID, sessionID, nodeID, LessonCompletedPayload{Correct: correct, Total: total})
}

func (s Service) recordLessonCompleted(learnerID, courseID, sessionID, nodeID ID, payload LessonCompletedPayload) (LearnerProfile, error) {
	if payload.ReleaseID == "" {
		course, err := s.Course(courseID)
		if err != nil {
			return LearnerProfile{}, err
		}
		payload.ReleaseID = course.ReleaseID
	}
	event, err := NewEvent(EventLessonCompleted, learnerID, courseID, sessionID, nodeID, payload)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s correct=%d total=%d attempts=%d mistakes=%d", event.Type, learnerID, nodeID, payload.Correct, payload.Total, payload.Attempts, payload.Mistakes)
	return s.Learner(learnerID)
}

func (s Service) RecordLessonFailed(learnerID, courseID, sessionID, nodeID, kpID ID, reason string) (LearnerProfile, error) {
	return s.recordLessonFailed(learnerID, courseID, sessionID, nodeID, LessonFailedPayload{
		KnowledgePointID: kpID, Reason: reason,
	})
}

func (s Service) recordLessonFailed(learnerID, courseID, sessionID, nodeID ID, payload LessonFailedPayload) (LearnerProfile, error) {
	if payload.ReleaseID == "" {
		course, err := s.Course(courseID)
		if err != nil {
			return LearnerProfile{}, err
		}
		payload.ReleaseID = course.ReleaseID
	}
	event, err := NewEvent(EventLessonFailed, learnerID, courseID, sessionID, nodeID, payload)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s kp=%s reason=%q", event.Type, learnerID, nodeID, payload.KnowledgePointID, payload.Reason)
	if payload.RemediationID == "" {
		if err := s.maybeStartRemediation(learnerID, courseID, sessionID, nodeID, payload.KnowledgePointID, payload.Reason); err != nil {
			return LearnerProfile{}, err
		}
	}
	return s.Learner(learnerID)
}

func (s Service) maybeStartRemediation(learnerID, courseID, sessionID, nodeID, kpID ID, reason string) error {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return err
	}
	course, err := s.Course(courseID)
	if err != nil {
		return err
	}
	targetCapability := CapabilityRef{CourseID: courseID, ReleaseID: course.ReleaseID, CapabilityID: kpID}
	failureCount := intFromAny(learner.Metadata["failure_count:"+targetCapability.QualifiedID()])
	if failureCount < 2 {
		return nil
	}
	for _, remediation := range learner.Remediations {
		if remediation.Target.CourseID == courseID && remediation.Target.NodeID == nodeID && remediationIsUnresolved(remediation.Status) {
			return nil
		}
	}
	_, curriculum, err := s.curriculum()
	if err != nil {
		return err
	}
	prerequisites := curriculum.KeyPrerequisites(courseID, nodeID, kpID)
	sortCapabilityRefs(prerequisites)
	caseID := ID(fmt.Sprintf("rem_%d", time.Now().UnixNano()))
	event, err := NewEvent(EventRemediationStarted, learnerID, courseID, sessionID, nodeID, RemediationStartedPayload{
		CaseID: caseID, Target: NodeRef{CourseID: courseID, NodeID: nodeID}, TargetCapability: targetCapability,
		TriggerReason: reason, TriggerFailureCount: failureCount,
		Prerequisites: prerequisites,
	})
	if err != nil {
		return err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return err
	}
	s.Logger.Infof("remediation opened learner=%s case=%s target=%s prerequisites=%d failures=%d", learnerID, caseID, nodeID, len(prerequisites), failureCount)
	return nil
}

func (s Service) RecordReviewCompleted(learnerID, courseID, sessionID, nodeID ID, correct, total int, lookedUp bool) (LearnerProfile, error) {
	return s.recordReviewCompleted(learnerID, courseID, sessionID, nodeID, ReviewCompletedPayload{Correct: correct, Total: total, LookedUp: lookedUp})
}

func (s Service) recordReviewCompleted(learnerID, courseID, sessionID, nodeID ID, payload ReviewCompletedPayload) (LearnerProfile, error) {
	if payload.ReleaseID == "" {
		course, err := s.Course(courseID)
		if err != nil {
			return LearnerProfile{}, err
		}
		payload.ReleaseID = course.ReleaseID
	}
	event, err := NewEvent(EventReviewCompleted, learnerID, courseID, sessionID, nodeID, payload)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s correct=%d total=%d attempts=%d mistakes=%d trailing_satisfactory=%d looked_up=%t", event.Type, learnerID, nodeID, payload.Correct, payload.Total, payload.Attempts, payload.Mistakes, payload.TrailingSatisfactory, payload.LookedUp)
	return s.Learner(learnerID)
}

func (s Service) AddNote(learnerID, courseID, sessionID, nodeID ID, source, content string) (LearnerProfile, error) {
	event, err := NewEvent(EventNoteAdded, learnerID, courseID, sessionID, nodeID, NoteAddedPayload{Source: source, Content: content})
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s source=%q", event.Type, learnerID, nodeID, source)
	return s.Learner(learnerID)
}
