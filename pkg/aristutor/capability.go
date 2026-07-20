package aristutor

import (
	"errors"
	"sort"
	"time"
)

func (s Service) Capabilities(courseID ID) ([]Capability, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return nil, err
	}
	capabilities := append([]Capability(nil), course.Capabilities...)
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
	// Placement probes answer a navigation question, not a knowledge question.
	// Keep their problem attempts for audit and boundary search, but never turn
	// them into capability observations. Diagnostic completion writes a separate
	// PlacementHypothesis that ordinary evidence must later confirm.
	for _, item := range items {
		if item.Type == QueueDiagnostic {
			return nil, nil
		}
	}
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
	course, err := s.Course(submission.CourseID)
	if err != nil {
		return nil, err
	}
	capability, ok := courseCapability(course, reference)
	if !ok {
		return nil, errors.New("submission does not target an authored capability in the current release")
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
	context := evidenceContext(items, learner, submission)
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
	criteria := normalizedCriterionJudgments(result, capability.Criteria)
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
			RetrievalDelayHours: delay, Novelty: novelty, Context: context, Fresh: attemptCount == 0,
			LatencyMS: submission.DurationMS, Assessor: result.Evaluator,
			AssessorConfidence: criterion.Confidence, CoverageWeight: 1, Ambiguous: criterion.Ambiguous || result.Ambiguous,
			Abstained:        result.Abstained || criterion.Outcome == EvidenceAbstained,
			PolicyVersion:    evidencePolicyVersion,
			RequiredCriteria: append([]CapabilityCriterion(nil), capability.Criteria...),
			EvidencePolicy:   capability.EvidencePolicy,
			Eligible:         eligible,
		})
	}
	derived, err := s.encompassingEvidence(learner, items, observations, observedAt)
	if err != nil {
		return nil, err
	}
	return append(observations, derived...), nil
}

func (s Service) encompassingEvidence(
	learner LearnerProfile,
	items []QueueItem,
	source []EvidenceObservationPayload,
	observedAt time.Time,
) ([]EvidenceObservationPayload, error) {
	if len(source) == 0 {
		return nil, nil
	}
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return nil, err
	}
	curriculum, err := NewCurriculumGraph(courses)
	if err != nil {
		return nil, err
	}
	sourceReference := source[0].Capability
	targets := map[CapabilityRef]bool{}
	explicit := map[CapabilityRef]QueueItemType{}
	for _, item := range items {
		for _, reference := range item.ReviewOf {
			if reference != sourceReference {
				targets[reference] = true
				explicit[reference] = item.Type
			}
		}
	}
	for reference := range curriculum.EncompassedClosure(sourceReference) {
		state := learner.CapabilityState[reference.QualifiedID()]
		if state.ReadyToLayer && !state.NextReviewAt.IsZero() && !state.RecoveryRequired {
			targets[reference] = true
		}
	}
	if len(targets) == 0 {
		return nil, nil
	}
	sourceByCriterion := make(map[ID]EvidenceObservationPayload, len(source))
	for _, observation := range source {
		sourceByCriterion[ID(observation.Criterion)] = observation
	}
	targetReferences := make([]CapabilityRef, 0, len(targets))
	for reference := range targets {
		targetReferences = append(targetReferences, reference)
	}
	sort.Slice(targetReferences, func(i, j int) bool {
		return targetReferences[i].QualifiedID() < targetReferences[j].QualifiedID()
	})
	var derived []EvidenceObservationPayload
	for _, targetReference := range targetReferences {
		route, ok := curriculum.evidenceRoute(sourceReference, targetReference)
		if !ok {
			continue
		}
		target := curriculum.Capabilities[targetReference]
		novelty, context := NoveltyTransfer, EvidenceContextAuthentic
		if itemType, ok := explicit[targetReference]; ok && itemType != QueueLesson {
			novelty, context = NoveltyRetrieval, EvidenceContextUnprimed
		}
		delay, err := s.priorIndependentEvidenceDelay(learner.LearnerID, targetReference, observedAt)
		if err != nil {
			return nil, err
		}
		for _, targetCriterion := range target.Criteria {
			sourceCriterion, mapped := route.TargetToSource[targetCriterion.ID]
			sourceObservation, present := sourceByCriterion[sourceCriterion]
			if !mapped || !present {
				return nil, errors.New("encompassing evidence route is missing a mapped source judgment")
			}
			observation := sourceObservation
			observation.Capability = targetReference
			observation.RollupNode = target.RollupNode
			observation.Criterion = string(targetCriterion.ID)
			observation.CriterionFeedback = "Encompassing evidence from " + sourceReference.QualifiedID() +
				" criterion " + string(sourceCriterion) + ". " + sourceObservation.CriterionFeedback
			observation.RetrievalDelayHours = delay
			observation.Novelty = novelty
			observation.Context = context
			observation.Assessor = "encompassing:" + sourceObservation.Assessor
			observation.CoverageWeight = route.Weight
			observation.RequiredCriteria = append([]CapabilityCriterion(nil), target.Criteria...)
			observation.EvidencePolicy = target.EvidencePolicy
			derived = append(derived, observation)
		}
	}
	return derived, nil
}

func (s Service) priorIndependentEvidenceDelay(
	learnerID ID,
	reference CapabilityRef,
	observedAt time.Time,
) (float64, error) {
	independent := true
	prior, err := s.Store.EvidenceObservations(EvidenceFilter{
		LearnerID: learnerID, CourseID: reference.CourseID, ReleaseID: reference.ReleaseID,
		CapabilityID: reference.CapabilityID, Independent: &independent, Limit: 20,
	})
	if err != nil {
		return 0, err
	}
	for _, observation := range prior {
		if observation.Eligible && observation.Outcome == EvidenceSatisfactory &&
			reviewCoverageComplete(normalizedCoverageWeight(observation.CoverageWeight)) {
			delay := observedAt.Sub(observation.ObservedAt).Hours()
			if delay < 0 {
				delay = 0
			}
			return delay, nil
		}
	}
	return 0, nil
}

func courseCapability(course Course, reference CapabilityRef) (Capability, bool) {
	for _, capability := range course.Capabilities {
		if capability.Ref == reference {
			return capability, true
		}
	}
	return Capability{}, false
}

func evidenceNovelty(items []QueueItem, learner LearnerProfile, submission AnswerSubmission) NoveltyClass {
	if _, ok := activeLessonBet(learner, submission.CourseID, submission.QueueID, submission.NodeID); ok {
		return NoveltyTransfer
	}
	for _, item := range items {
		switch item.Type {
		case QueueReview, QueueRemedy, QueueRetest:
			return NoveltyRetrieval
		}
	}
	return NoveltyAcquisition
}

func evidenceContext(items []QueueItem, learner LearnerProfile, submission AnswerSubmission) EvidenceContext {
	if _, ok := activeLessonBet(learner, submission.CourseID, submission.QueueID, submission.NodeID); ok {
		return EvidenceContextAuthentic
	}
	for _, item := range items {
		switch item.Type {
		case QueueReview, QueueRemedy, QueueRetest, QueueDiagnostic:
			return EvidenceContextUnprimed
		}
	}
	return EvidenceContextScaffolded
}
