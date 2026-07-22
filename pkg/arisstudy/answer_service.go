package arisstudy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (s Service) SubmitAnswer(ctx context.Context, submission AnswerSubmission) (AnswerEvaluation, error) {
	if strings.TrimSpace(submission.Answer) == "" && !submission.Deferred {
		return AnswerEvaluation{}, errors.New("answer is required")
	}
	if submission.DurationMS < 0 || submission.DurationMS > int64(4*time.Hour/time.Millisecond) {
		return AnswerEvaluation{}, errors.New("duration_ms must be between 0 and four hours")
	}
	course, err := s.Course(submission.CourseID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	learner, err := s.Learner(submission.LearnerID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	var activeItems []QueueItem
	var activeQueue LessonQueue
	if submission.QueueID != "" {
		queue, ok := learner.Queues[submission.CourseID]
		if !ok || queue.ID != submission.QueueID || (submission.SessionID != "" && queue.SessionID != submission.SessionID) {
			return AnswerEvaluation{}, errors.New("answer does not belong to the active queue")
		}
		activeItems = queueItemsForNode(queue, submission.NodeID)
		if len(activeItems) == 0 {
			return AnswerEvaluation{}, errors.New("answer node is not in the active queue")
		}
		activeQueue = queue
		submission.SessionID = queue.SessionID
	}
	node, kp, problem, err := findProblem(course, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	capability, ok := courseCapability(course, CapabilityRef{CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: kp.ID})
	if !ok {
		return AnswerEvaluation{}, fmt.Errorf("knowledge point %q has no authored capability", kp.ID)
	}
	if submission.QueueID != "" && !problemAvailableForQueueItems(node, submission.KnowledgePointID, submission.ProblemID, activeItems, learner, submission.CourseID, activeQueue) {
		return AnswerEvaluation{}, errors.New("problem is not available for this queue item")
	}
	version, err := s.actionContentVersion(learner, course, submission.QueueID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	var result AnswerEvaluation
	s.Logger.Debugf("answer evaluation start learner=%s course=%s node=%s kp=%s problem=%s type=%s", submission.LearnerID, submission.CourseID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID, problem.Type)
	if submission.Deferred {
		result = deferredAnswerEvaluation(capability)
	} else {
		switch problem.Type {
		case ProblemMultipleChoice:
			result = EvaluateMultipleChoice(problem, capability, submission.Answer)
			if !result.Satisfactory && s.Evaluator != nil {
				generated, generationErr := s.Evaluator.EvaluateAnswer(ctx, AnswerEvaluationRequest{
					Course:         course,
					Node:           node,
					KnowledgePoint: kp,
					Capability:     capability,
					Problem:        problem,
					Answer:         submission.Answer,
					Learner:        LearnerForPlanner(learner),
				})
				if generationErr != nil {
					s.Logger.Warnf("Socratic hint generation failed learner=%s problem=%s error=%v", submission.LearnerID, submission.ProblemID, generationErr)
				} else {
					generated.Satisfactory = false
					generated = finalizeAnswerEvaluation(generated, problem, capability)
					result.Hint = generated.Hint
					result.Feedback = generated.Feedback
					result.AgentTrace = generated.AgentTrace
					result.Evaluator = "code+" + strings.TrimSpace(generated.Evaluator)
					if result.Evaluator == "code+" {
						result.Evaluator = "code+model"
					}
				}
			}
		case ProblemWritten, "":
			if s.Evaluator == nil {
				return AnswerEvaluation{}, errors.New("written answer evaluator is not configured")
			}
			result, err = s.Evaluator.EvaluateAnswer(ctx, AnswerEvaluationRequest{
				Course:         course,
				Node:           node,
				KnowledgePoint: kp,
				Capability:     capability,
				Problem:        problem,
				Answer:         submission.Answer,
				Learner:        LearnerForPlanner(learner),
			})
			if err != nil {
				return AnswerEvaluation{}, err
			}
		default:
			return AnswerEvaluation{}, fmt.Errorf("unknown problem type %q", problem.Type)
		}
	}
	result = finalizeAnswerEvaluation(result, problem, capability)
	if strings.TrimSpace(result.Evaluator) == "" {
		result.Evaluator = "model"
	}
	practiceMode := ""
	if _, ok := activeLessonBet(learner, submission.CourseID, submission.QueueID, submission.NodeID); ok {
		practiceMode = PracticeModeLessonBet
		result.LessonBetFailed = !result.Satisfactory
	}
	observedAt := s.now()
	evidence, err := s.answerEvidence(
		learner, course, submission, activeItems, result, version, observedAt,
		submission.QueueID != "",
	)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event, err := NewEvent(EventProblemAnswered, submission.LearnerID, submission.CourseID, submission.SessionID, submission.NodeID, ProblemAnsweredPayload{
		QueueID:          submission.QueueID,
		ReleaseID:        course.ReleaseID,
		KnowledgePointID: submission.KnowledgePointID,
		ProblemID:        submission.ProblemID,
		Answer:           submission.Answer,
		Deferred:         submission.Deferred,
		Satisfactory:     result.Satisfactory,
		Feedback:         result.Feedback,
		Hint:             result.Hint,
		Evaluator:        result.Evaluator,
		DurationMS:       submission.DurationMS,
		ContentVersion:   version,
		PracticeMode:     practiceMode,
		Evidence:         evidence,
	})
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event.At = observedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return AnswerEvaluation{}, err
	}
	if submission.QueueID != "" && strings.TrimSpace(result.Hint) != "" {
		if _, assistanceErr := s.RecordAssistance(AssistanceRequest{
			LearnerID: submission.LearnerID, CourseID: submission.CourseID,
			SessionID: submission.SessionID, QueueID: submission.QueueID, NodeID: submission.NodeID,
			KnowledgePointID: submission.KnowledgePointID, ProblemID: submission.ProblemID,
			Kind: AssistanceEvaluatorHint, Level: 2, Target: "retry reasoning",
			ContentRevealed: false,
		}, "evaluator:"+result.Evaluator); assistanceErr != nil {
			s.Logger.Errorf("record evaluator assistance learner=%s queue=%s problem=%s error=%v", submission.LearnerID, submission.QueueID, submission.ProblemID, assistanceErr)
		}
	}
	for _, item := range activeItems {
		if _, supplyErr := s.EnsureFreshItemSupply(submission.LearnerID, submission.CourseID, item, FreshItemTriggerRuntime); supplyErr != nil {
			s.Logger.Errorf("answer fresh-item supply scheduling failed learner=%s node=%s error=%v", submission.LearnerID, submission.NodeID, supplyErr)
		}
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s kp=%s problem=%s satisfactory=%t evaluator=%s", event.Type, submission.LearnerID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID, result.Satisfactory, result.Evaluator)
	return result, nil
}

// DebugSkipProblem records a satisfactory attempt without invoking an answer
// evaluator. The service-level gate prevents a crafted request from enabling
// this behavior when debug mode is off.
func (s Service) DebugSkipProblem(submission AnswerSubmission) (AnswerEvaluation, error) {
	if !s.DebugUI {
		return AnswerEvaluation{}, errors.New("debug UI is not enabled")
	}
	if submission.LearnerID == "" || submission.CourseID == "" || submission.NodeID == "" || submission.KnowledgePointID == "" || submission.ProblemID == "" {
		return AnswerEvaluation{}, errors.New("learner_id, course_id, node_id, knowledge_point_id, and problem_id are required")
	}
	course, err := s.Course(submission.CourseID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	node, knowledgePoint, problem, err := findProblem(course, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	capability, ok := courseCapability(course, CapabilityRef{CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: knowledgePoint.ID})
	if !ok {
		return AnswerEvaluation{}, fmt.Errorf("knowledge point %q has no authored capability", knowledgePoint.ID)
	}
	learner, err := s.Learner(submission.LearnerID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	queue, ok := learner.Queues[submission.CourseID]
	if !ok || submission.QueueID == "" || queue.ID != submission.QueueID {
		return AnswerEvaluation{}, errors.New("debug skip requires the active queue")
	}
	submission.SessionID = queue.SessionID
	version, err := s.actionContentVersion(learner, course, submission.QueueID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	activeItems := queueItemsForNode(queue, submission.NodeID)
	if len(activeItems) == 0 {
		return AnswerEvaluation{}, errors.New("debug skip problem is not part of the active queue")
	}
	if !problemAvailableForQueueItems(node, submission.KnowledgePointID, submission.ProblemID, activeItems, learner, submission.CourseID, queue) {
		return AnswerEvaluation{}, errors.New("debug skip problem is not available for this queue item")
	}
	result := AnswerEvaluation{
		Satisfactory: true,
		Feedback:     "Marked correct by the debug problem skip.",
		Evaluator:    "debug-skip",
		Confidence:   1,
	}
	for _, criterion := range capability.Criteria {
		result.Criteria = append(result.Criteria, CriterionJudgment{
			Criterion: string(criterion.ID), Outcome: EvidenceSatisfactory, Score: 1, Confidence: 1,
		})
	}
	result = finalizeAnswerEvaluation(result, problem, capability)
	practiceMode := ""
	if _, ok := activeLessonBet(learner, submission.CourseID, submission.QueueID, submission.NodeID); ok {
		practiceMode = PracticeModeLessonBet
	}
	observedAt := s.now()
	evidence, err := s.answerEvidence(learner, course, submission, activeItems, result, version, observedAt, false)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event, err := NewEvent(EventProblemAnswered, submission.LearnerID, submission.CourseID, submission.SessionID, submission.NodeID, ProblemAnsweredPayload{
		QueueID:          submission.QueueID,
		ReleaseID:        course.ReleaseID,
		KnowledgePointID: submission.KnowledgePointID,
		ProblemID:        submission.ProblemID,
		Answer:           "[debug skip]",
		Satisfactory:     true,
		Feedback:         result.Feedback,
		Evaluator:        result.Evaluator,
		ContentVersion:   version,
		PracticeMode:     practiceMode,
		Evidence:         evidence,
	})
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event.At = observedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return AnswerEvaluation{}, err
	}
	s.Logger.Debugf("debug problem skipped learner=%s course=%s queue=%s node=%s kp=%s problem=%s", submission.LearnerID, submission.CourseID, submission.QueueID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	return result, nil
}
