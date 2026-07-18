package aristutor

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
	now := s.now()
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
		releaseID, releaseErr := s.Store.CourseReleaseID(courseID)
		if releaseErr != nil {
			return KnowledgeMap{}, releaseErr
		}
		frontier := setFromIDs(curriculum.KnowledgeFrontier(learner, courseID))
		due := setFromIDs(curriculum.DueReviewIDs(learner, courseID, now))
		mappedCourse := KnowledgeMapCourse{CourseID: courseID, Title: course.Title, Nodes: []KnowledgeMapNode{}}
		for _, node := range course.Nodes {
			mapped := KnowledgeMapNode{
				Ref: NodeRef{CourseID: courseID, NodeID: node.ID}, Title: node.Title,
				Prerequisites: sortedNodeRefs(curriculum.Prerequisites[NodeRef{CourseID: courseID, NodeID: node.ID}]),
				Capabilities:  []KnowledgeMapCapability{},
			}
			refs := make([]CapabilityRef, 0, len(node.KnowledgePoints))
			allCertified := len(node.KnowledgePoints) > 0
			allDurable := len(node.KnowledgePoints) > 0
			anyLearning := false
			anyConfirmation := false
			for _, knowledgePoint := range node.KnowledgePoints {
				reference := CapabilityRef{CourseID: courseID, ReleaseID: releaseID, CapabilityID: knowledgePoint.ID}
				refs = append(refs, reference)
				record := learner.CapabilityMastery[reference.QualifiedID()]
				status := capabilityMapStatus(record, now)
				mapped.Capabilities = append(mapped.Capabilities, KnowledgeMapCapability{
					Ref: reference, Title: knowledgePoint.Title, Status: status,
					Acquisition: record.Acquisition, Retention: record.Retention, Transfer: record.Transfer,
					Fluency: record.Fluency, Independence: record.Independence, Confidence: record.Confidence,
					NeedsCleanConfirmation: record.NeedsCleanConfirmation, NextReviewAt: record.NextReviewAt,
					EvidenceCount: record.EvidenceCount,
				})
				allCertified = allCertified && record.Certified
				allDurable = allDurable && record.Durable
				anyLearning = anyLearning || record.EligibleEvidenceCount > 0
				anyConfirmation = anyConfirmation || record.NeedsCleanConfirmation
			}
			mapped.GoalIDs, _, _ = matchingGoalsForNode(contract, course, curriculum, node.ID, refs, now)
			mapped.Status, mapped.Why = knowledgeMapNodeStatus(learner, mapped.Ref, frontier[node.ID], due[node.ID], allCertified, allDurable, anyLearning, anyConfirmation)
			mappedCourse.Nodes = append(mappedCourse.Nodes, mapped)
		}
		result.Courses = append(result.Courses, mappedCourse)
	}
	return result, nil
}

func capabilityMapStatus(record CapabilityMasteryRecord, now time.Time) string {
	switch {
	case record.NeedsCleanConfirmation:
		return "confirmation_due"
	case record.Durable:
		return "durable"
	case record.Certified && !record.NextReviewAt.IsZero() && !record.NextReviewAt.After(now):
		return "review_due"
	case record.Certified:
		return "certified"
	case record.EligibleEvidenceCount > 0:
		return "learning"
	default:
		return "unseen"
	}
}

func knowledgeMapNodeStatus(learner LearnerProfile, ref NodeRef, frontier, due, allCertified, allDurable, anyLearning, anyConfirmation bool) (string, string) {
	for _, remediation := range learner.Remediations {
		if remediationIsUnresolved(remediation.Status) && remediation.Target == ref {
			return "recovery", "A targeted recovery plan must be resolved before ordinary advancement."
		}
	}
	switch {
	case anyConfirmation:
		return "confirmation_due", "Assisted performance is recorded; a fresh no-help task is required."
	case due:
		return "review_due", "At least one capability has reached its calibrated retrieval window."
	case allDurable:
		return "durable", "Independent delayed retrieval or transfer supports durable capability claims."
	case allCertified:
		return "certified", "Fresh independent evidence supports every current capability in this lesson."
	case anyLearning:
		return "learning", "The lesson has evidence, but one or more capability claims still need confirmation."
	case learner.Mastery[ref.NodeID].Provisional:
		return "provisional", "Placement inferred this node; later closed-book evidence must confirm it."
	case learner.Mastery[ref.NodeID].IsMastered:
		return "completed", "The lesson roll-up is complete; capability evidence determines certification and review timing."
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
		Status: "not_started", GeneratedAt: s.now(), TestedNodes: []ID{},
		DemonstratedNodes: []ID{}, UncertainNodes: []ID{},
		RecommendedStart: curriculum.KnowledgeFrontier(learner, courseID),
	}
	if !hasDiagnostic {
		report.Explanation = "No placement evidence exists yet. Begin the adaptive check or start at an eligible root."
		return report, nil
	}
	report.Status = diagnostic.Status
	report.QuestionsAnswered = diagnostic.QuestionsAnswered
	for nodeID, tested := range diagnostic.Tested {
		if tested {
			report.TestedNodes = append(report.TestedNodes, nodeID)
			if diagnostic.Passed[nodeID] {
				report.DemonstratedNodes = append(report.DemonstratedNodes, nodeID)
			} else {
				report.UncertainNodes = append(report.UncertainNodes, nodeID)
			}
		}
	}
	sortIDs(report.TestedNodes)
	sortIDs(report.DemonstratedNodes)
	sortIDs(report.UncertainNodes)
	if diagnostic.MaxQuestions > 0 {
		coverage := float64(diagnostic.QuestionsAnswered) / float64(diagnostic.MaxQuestions)
		report.EstimatedPlacement = clamp01(0.35 + 0.55*coverage)
	}
	report.Explanation = fmt.Sprintf(
		"Placement sampled %d node(s), inferred prerequisite closure only provisionally, and recommends the current frontier %v. Uncertain nodes are taught normally rather than guessed mastered.",
		len(report.TestedNodes), report.RecommendedStart,
	)
	return report, nil
}
