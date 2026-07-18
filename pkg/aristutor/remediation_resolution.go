package aristutor

import (
	"errors"
	"fmt"
	"strings"
)

func (s Service) ResolveRemediation(caseID ID, request RemediationResolutionRequest, resolvedBy ID) (RemediationCase, error) {
	if caseID == "" || request.LearnerID == "" || resolvedBy == "" {
		return RemediationCase{}, errors.New("case id, learner_id, and resolving principal are required")
	}
	if strings.TrimSpace(request.Rationale) == "" {
		return RemediationCase{}, errors.New("resolution rationale is required")
	}
	if strings.TrimSpace(request.NextAction) == "" {
		return RemediationCase{}, errors.New("resolution next_action is required")
	}
	if request.OwnerID == "" {
		request.OwnerID = resolvedBy
	}
	if !validRemediationResolutionKind(request.Kind) {
		return RemediationCase{}, fmt.Errorf("unsupported remediation resolution kind %q", request.Kind)
	}
	profile, err := s.Learner(request.LearnerID)
	if err != nil {
		return RemediationCase{}, err
	}
	remediation, ok := profile.Remediations[caseID]
	if !ok {
		return RemediationCase{}, fmt.Errorf("remediation case %q not found", caseID)
	}
	if !remediationIsUnresolved(remediation.Status) {
		return RemediationCase{}, fmt.Errorf("remediation case %q is already closed", caseID)
	}
	if request.Kind == ResolutionTemporaryBypass && !request.BypassUntil.IsZero() && !request.BypassUntil.After(s.now()) {
		return RemediationCase{}, errors.New("temporary bypass must expire in the future")
	}
	if request.Replacement != nil {
		courses, curriculum, err := s.curriculum()
		if err != nil {
			return RemediationCase{}, err
		}
		course, ok := courses[request.Replacement.CourseID]
		if !ok {
			return RemediationCase{}, fmt.Errorf("replacement course %q not found", request.Replacement.CourseID)
		}
		if _, ok := curriculum.Nodes[*request.Replacement]; !ok {
			return RemediationCase{}, fmt.Errorf("replacement node %q not found in course %q", request.Replacement.NodeID, course.ID)
		}
	}
	event, err := NewEvent(EventRemediationResolved, request.LearnerID, remediation.Target.CourseID, "", remediation.Target.NodeID, RemediationResolvedPayload{
		CaseID: caseID, Kind: request.Kind, OwnerID: request.OwnerID,
		NextAction: strings.TrimSpace(request.NextAction), Rationale: strings.TrimSpace(request.Rationale),
		ResolvedBy: resolvedBy, Replacement: request.Replacement, BypassUntil: request.BypassUntil,
	})
	if err != nil {
		return RemediationCase{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return RemediationCase{}, err
	}
	updated, err := s.Learner(request.LearnerID)
	if err != nil {
		return RemediationCase{}, err
	}
	return updated.Remediations[caseID], nil
}

func validRemediationResolutionKind(kind RemediationResolutionKind) bool {
	switch kind {
	case ResolutionAlternateRepresentation, ResolutionPrerequisiteSplit,
		ResolutionContentDefect, ResolutionEvaluatorDispute, ResolutionHumanReview,
		ResolutionTemporaryBypass, ResolutionRecovered, ResolutionCurriculumMigration:
		return true
	default:
		return false
	}
}
