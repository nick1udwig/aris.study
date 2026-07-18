package aristutor

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

func (s Service) Capabilities(courseID ID) ([]Capability, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return nil, err
	}
	releaseID, err := s.Store.CourseReleaseID(courseID)
	if err != nil {
		return nil, err
	}
	seen := map[ID]bool{}
	var capabilities []Capability
	for _, node := range course.Nodes {
		for _, knowledgePoint := range node.KnowledgePoints {
			if seen[knowledgePoint.ID] {
				return nil, fmt.Errorf("knowledge point id %q is duplicated in course %q", knowledgePoint.ID, courseID)
			}
			seen[knowledgePoint.ID] = true
			capabilities = append(capabilities, Capability{
				Ref: CapabilityRef{
					CourseID: courseID, ReleaseID: releaseID, CapabilityID: knowledgePoint.ID,
				},
				Type: CapabilityKnowledgePoint, Title: knowledgePoint.Title,
				RollupNode: NodeRef{CourseID: courseID, NodeID: node.ID},
			})
		}
	}
	sort.Slice(capabilities, func(i, j int) bool {
		return capabilities[i].Ref.CapabilityID < capabilities[j].Ref.CapabilityID
	})
	return capabilities, nil
}

func (s Service) answerEvidence(
	learner LearnerProfile,
	submission AnswerSubmission,
	items []QueueItem,
	result AnswerEvaluation,
	contentVersion string,
	observedAt time.Time,
	eligible bool,
) ([]EvidenceObservationPayload, error) {
	releaseID, err := s.Store.CourseReleaseID(submission.CourseID)
	if err != nil {
		return nil, err
	}
	reference := CapabilityRef{
		CourseID: submission.CourseID, ReleaseID: releaseID, CapabilityID: submission.KnowledgePointID,
	}
	if err := validateCapabilityRef(reference); err != nil {
		return nil, err
	}
	assistanceCost := 0
	if submission.QueueID != "" {
		assistance, err := s.Store.AssistanceForAttempt(
			submission.LearnerID, submission.CourseID, submission.SessionID, submission.QueueID, submission.NodeID,
		)
		if err != nil {
			return nil, err
		}
		_, assistanceCost = assistanceSummary(assistance)
	}
	attemptCount, err := s.Store.ProblemAttemptCount(
		submission.LearnerID, submission.CourseID, "", submission.NodeID,
		submission.KnowledgePointID, submission.ProblemID,
	)
	if err != nil {
		return nil, err
	}
	novelty := evidenceNovelty(items, learner, submission)
	delay := 0.0
	independent := true
	prior, err := s.Store.EvidenceObservations(EvidenceFilter{
		LearnerID: submission.LearnerID, CourseID: submission.CourseID,
		ReleaseID: releaseID, CapabilityID: submission.KnowledgePointID,
		Independent: &independent, Limit: 20,
	})
	if err != nil {
		return nil, err
	}
	for _, observation := range prior {
		if observation.Eligible && observation.Outcome == EvidenceSatisfactory {
			delay = observedAt.Sub(observation.ObservedAt).Hours()
			if delay < 0 {
				delay = 0
			}
			break
		}
	}
	criteria := normalizedCriterionJudgments(result)
	if len(criteria) == 0 {
		return nil, errors.New("answer evaluation produced no criterion judgments")
	}
	observations := make([]EvidenceObservationPayload, 0, len(criteria))
	for _, criterion := range criteria {
		observations = append(observations, EvidenceObservationPayload{
			Capability: reference, RollupNode: NodeRef{CourseID: submission.CourseID, NodeID: submission.NodeID},
			Criterion: criterion.Criterion, Outcome: criterion.Outcome, Score: criterion.Score,
			CriterionFeedback: criterion.Feedback, ActivityID: submission.ProblemID,
			ActivityVersion: contentVersion, ContentVersion: contentVersion,
			Independent: assistanceCost == 0, AssistanceCost: assistanceCost,
			RetrievalDelayHours: delay, Novelty: novelty, Fresh: attemptCount == 0,
			LatencyMS: submission.DurationMS, Assessor: result.Evaluator,
			AssessorConfidence: criterion.Confidence, Ambiguous: criterion.Ambiguous || result.Ambiguous,
			Abstained:     result.Abstained || criterion.Outcome == EvidenceAbstained,
			PolicyVersion: evidencePolicyVersion, Eligible: eligible,
		})
	}
	return observations, nil
}

func evidenceNovelty(items []QueueItem, learner LearnerProfile, submission AnswerSubmission) NoveltyClass {
	if _, ok := activeLessonBet(learner, submission.CourseID, submission.QueueID, submission.NodeID); ok {
		return NoveltyTransfer
	}
	for _, item := range items {
		switch item.Type {
		case QueueReview, QueueRemedy, QueueRetest:
			return NoveltyRetrieval
		case QueueDiagnostic:
			return NoveltyDiagnostic
		}
	}
	return NoveltyAcquisition
}
