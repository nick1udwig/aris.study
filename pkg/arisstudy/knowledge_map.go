package arisstudy

import (
	"fmt"
	"sort"
	"time"
)

func (s Service) LearnerKnowledgeMap(learnerID ID) (KnowledgeMap, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return KnowledgeMap{}, err
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return KnowledgeMap{}, err
	}
	return learnerKnowledgeMapFrom(learnerID, learner, courses, curriculum, s.now())
}

func learnerKnowledgeMapFrom(learnerID ID, learner LearnerProfile, courses map[ID]Course, curriculum *CurriculumGraph, now time.Time) (KnowledgeMap, error) {
	contract := effectiveLearningContract(learner.LearningContract)
	result := KnowledgeMap{
		LearnerID: learnerID, GeneratedAt: now, PolicyVersion: KnowledgeMapPolicyVersion,
		Courses: []KnowledgeMapCourse{},
	}
	courseIDs := make([]ID, 0, len(courses))
	for courseID := range courses {
		courseIDs = append(courseIDs, courseID)
	}
	sortIDs(courseIDs)
	for _, courseID := range courseIDs {
		course := courses[courseID]
		frontier := setFromIDs(curriculum.KnowledgeFrontier(learner, courseID))
		due := setFromIDs(curriculum.DueReviewIDs(learner, courseID, now))
		mappedCourse := KnowledgeMapCourse{CourseID: courseID, Title: course.Title, Nodes: []KnowledgeMapNode{}}
		for _, node := range course.Nodes {
			mapped := KnowledgeMapNode{
				Ref: NodeRef{CourseID: courseID, NodeID: node.ID}, Title: node.Title,
				Prerequisites: sortedNodeRefs(curriculum.Prerequisites[NodeRef{CourseID: courseID, NodeID: node.ID}]),
				Capabilities:  []KnowledgeMapCapability{},
			}
			definition, definitionErr := lessonActivityForNode(course, node.ID)
			if definitionErr != nil {
				return KnowledgeMap{}, definitionErr
			}
			refs := append([]CapabilityRef(nil), definition.CapabilityTargets...)
			for _, reference := range refs {
				capability := curriculum.Capabilities[reference]
				record := learner.CapabilityState[reference.QualifiedID()]
				hypothesis, conditionallyPlaced := activePlacementHypothesis(learner, reference)
				status := capabilityMapStatus(record, conditionallyPlaced, now)
				mapped.Capabilities = append(mapped.Capabilities, KnowledgeMapCapability{
					Ref: reference, Title: capability.Title, Status: status,
					Acquisition: record.Acquisition, Retention: record.Retention, Transfer: record.Transfer,
					Fluency: record.Fluency, Independence: record.Independence, Confidence: record.Confidence,
					NeedsCleanConfirmation: record.NeedsCleanConfirmation,
					ConditionalPlacement:   conditionallyPlaced, PlacementBasis: hypothesis.Basis,
					NextReviewAt:  capabilityNextReviewAt(learner, reference),
					EvidenceCount: record.EvidenceCount,
				})
			}
			mapped.GoalIDs, _, _ = matchingGoalsForNode(contract, course, curriculum, node.ID, refs, now)
			mapped.Status, mapped.Why = knowledgeMapNodeStatus(learner, course, mapped.Ref, frontier[node.ID], due[node.ID])
			mappedCourse.Nodes = append(mappedCourse.Nodes, mapped)
		}
		result.Courses = append(result.Courses, mappedCourse)
	}
	return result, nil
}

func capabilityMapStatus(record CapabilityState, conditionallyPlaced bool, now time.Time) string {
	switch {
	case record.RecoveryRequired:
		return "recovery"
	case record.NeedsCleanConfirmation:
		return "confirmation_due"
	case record.Automatic:
		return "automatic"
	case record.Durable:
		return "durable"
	case record.ReadyToLayer && !record.NextReviewAt.IsZero() && !record.NextReviewAt.After(now):
		return "review_due"
	case record.IndependentlyConfirmed:
		return "independently_confirmed"
	case record.ReadyToLayer:
		return "ready_to_layer"
	case conditionallyPlaced:
		return "conditional_ready"
	case record.EligibleEvidenceCount > 0:
		return "learning"
	default:
		return "unseen"
	}
}

func knowledgeMapNodeStatus(learner LearnerProfile, course Course, ref NodeRef, frontier, due bool) (string, string) {
	for _, remediation := range learner.Remediations {
		if remediationIsUnresolved(remediation.Status) && remediation.Target == ref {
			return "recovery", "A targeted recovery plan must be resolved before ordinary advancement."
		}
	}
	state := nodeLearningState(course, ref.NodeID, learner)
	if len(state.Capabilities) == 0 && state.ActivityCompleted {
		return "activity_completed", "Orientation activity complete; no knowledge or retention claim is attached."
	}
	anyLearning := false
	anyConfirmation := false
	for _, reference := range state.Capabilities {
		record := learner.CapabilityState[reference.QualifiedID()]
		anyLearning = anyLearning || record.EligibleEvidenceCount > 0
		anyConfirmation = anyConfirmation || record.NeedsCleanConfirmation
	}
	switch {
	case state.RecoveryRequired:
		return "recovery", "A current capability failure requires targeted recovery before advancement."
	case anyConfirmation:
		return "confirmation_due", "Assisted performance is recorded; a fresh no-help task is required."
	case due:
		return "review_due", "At least one capability has reached its calibrated retrieval window."
	case state.Automatic:
		return "automatic", "Every capability is independently confirmed and meets its fluency threshold."
	case state.Durable:
		return "durable", "Independent delayed retrieval or transfer supports durable capability claims."
	case state.IndependentlyConfirmed:
		return "independently_confirmed", "Unprimed evidence independently confirms every capability."
	case state.ConditionalReady:
		return "conditional_ready", "Placement evidence tentatively opens this material; later unprimed work must confirm it."
	case state.ReadyToLayer:
		return "ready_to_layer", "Acquisition evidence is sufficient to build on this lesson's capabilities."
	case anyLearning:
		return "learning", "The lesson has evidence, but one or more capability claims still need confirmation."
	case state.ActivityCompleted:
		return "activity_completed", "The lesson workflow is complete, but its knowledge targets are not yet ready to layer."
	case frontier:
		return "ready", "All prerequisite gates are satisfied, so this lesson is eligible now."
	default:
		return "locked", "One or more prerequisite capabilities must be established first."
	}
}

func sortedNodeRefs(values map[NodeRef]curriculumEdge) []NodeRef {
	out := make([]NodeRef, 0, len(values))
	for reference := range values {
		out = append(out, reference)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CourseID == out[j].CourseID {
			return out[i].NodeID < out[j].NodeID
		}
		return out[i].CourseID < out[j].CourseID
	})
	return out
}

func (s Service) PlacementReport(learnerID, courseID ID) (PlacementReport, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return PlacementReport{}, err
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return PlacementReport{}, err
	}
	course, ok := courses[courseID]
	if !ok {
		return PlacementReport{}, fmt.Errorf("course %q not found", courseID)
	}
	diagnostic, hasDiagnostic := learner.Diagnostics[courseID]
	report := PlacementReport{
		LearnerID: learnerID, CourseID: courseID, CourseTitle: course.Title,
		Status: "not_started", GeneratedAt: s.now(), TestedActivities: []ID{},
		PassedProbes: []ID{}, FailedProbes: []ID{},
		DirectHypotheses: []PlacementHypothesis{}, InferredHypotheses: []PlacementHypothesis{},
		RecommendedActivities: curriculum.KnowledgeFrontier(learner, courseID),
	}
	if !hasDiagnostic {
		report.Explanation = "No placement evidence exists yet. Begin the adaptive check or start at an eligible root."
		return report, nil
	}
	report.Status = diagnostic.Status
	report.QuestionsAnswered = diagnostic.QuestionsAnswered
	report.MaxQuestions = diagnostic.MaxQuestions
	for nodeID, tested := range diagnostic.Tested {
		if tested {
			report.TestedActivities = append(report.TestedActivities, nodeID)
			if diagnostic.Passed[nodeID] {
				report.PassedProbes = append(report.PassedProbes, nodeID)
			} else {
				report.FailedProbes = append(report.FailedProbes, nodeID)
			}
		}
	}
	for _, hypothesis := range learner.PlacementHypotheses {
		if hypothesis.SourceNode.CourseID != courseID {
			continue
		}
		switch hypothesis.Basis {
		case PlacementDiagnosticDirect:
			report.DirectHypotheses = append(report.DirectHypotheses, hypothesis)
		case PlacementPrerequisiteInference:
			report.InferredHypotheses = append(report.InferredHypotheses, hypothesis)
		}
	}
	sortIDs(report.TestedActivities)
	sortIDs(report.PassedProbes)
	sortIDs(report.FailedProbes)
	sort.Slice(report.DirectHypotheses, func(i, j int) bool {
		return report.DirectHypotheses[i].Capability.QualifiedID() < report.DirectHypotheses[j].Capability.QualifiedID()
	})
	sort.Slice(report.InferredHypotheses, func(i, j int) bool {
		return report.InferredHypotheses[i].Capability.QualifiedID() < report.InferredHypotheses[j].Capability.QualifiedID()
	})
	if diagnostic.MaxQuestions > 0 {
		report.SamplingCoverage = clamp01(float64(diagnostic.QuestionsAnswered) / float64(diagnostic.MaxQuestions))
	}
	report.Explanation = fmt.Sprintf(
		"Placement sampled %d activity presentation(s): %d passed and %d missed. It currently holds %d direct and %d inferred navigation hypotheses; neither is a knowledge claim. The recommended activity frontier is %v.",
		len(report.TestedActivities), len(report.PassedProbes), len(report.FailedProbes),
		len(report.DirectHypotheses), len(report.InferredHypotheses), report.RecommendedActivities,
	)
	return report, nil
}
