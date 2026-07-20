package aristutor

import "time"

// NodeLearningState is a derived presentation rollup. It is never persisted:
// capability observations and activity progress are the underlying facts.
type NodeLearningState struct {
	Ref                    NodeRef         `json:"ref"`
	Capabilities           []CapabilityRef `json:"capabilities"`
	Activity               ActivityRef     `json:"activity"`
	ActivityCompleted      bool            `json:"activity_completed"`
	ReadyToLayer           bool            `json:"ready_to_layer"`
	IndependentlyConfirmed bool            `json:"independently_confirmed"`
	Durable                bool            `json:"durable"`
	Automatic              bool            `json:"automatic"`
	ConditionalReady       bool            `json:"conditional_ready"`
	NeedsCleanConfirmation bool            `json:"needs_clean_confirmation"`
	RecoveryRequired       bool            `json:"recovery_required"`
}

func newCapabilityStateFromDefinition(capability Capability) CapabilityState {
	state := CapabilityState{
		Capability: capability.Ref, RollupNode: capability.RollupNode,
		PolicyVersion:    evidencePolicyVersion,
		RequiredCriteria: append([]CapabilityCriterion(nil), capability.Criteria...),
		EvidencePolicy:   capability.EvidencePolicy,
		Criteria:         map[string]CriterionState{}, ReviewEase: 2.5,
	}
	for _, criterion := range capability.Criteria {
		state.Criteria[string(criterion.ID)] = CriterionState{Criterion: string(criterion.ID)}
	}
	return state
}

func capabilityStateSatisfies(state CapabilityState, level CapabilityLevel) bool {
	if state.RecoveryRequired {
		return false
	}
	switch level {
	case "", CapabilityReadyToLayer:
		return state.ReadyToLayer
	case CapabilityIndependentlyConfirmed:
		return state.IndependentlyConfirmed
	case CapabilityDurable:
		return state.Durable
	case CapabilityAutomatic:
		return state.Automatic
	default:
		return false
	}
}

func capabilitySatisfied(profile LearnerProfile, reference CapabilityRef, level CapabilityLevel) bool {
	state := profile.CapabilityState[reference.QualifiedID()]
	if capabilityStateSatisfies(state, level) {
		return true
	}
	if level != "" && level != CapabilityReadyToLayer {
		return false
	}
	_, placed := activePlacementHypothesis(profile, reference)
	return placed && !state.RecoveryRequired
}

func activePlacementHypothesis(profile LearnerProfile, reference CapabilityRef) (PlacementHypothesis, bool) {
	hypothesis, ok := profile.PlacementHypotheses[reference.QualifiedID()]
	return hypothesis, ok && hypothesis.Capability == reference
}

func activityCompleted(profile LearnerProfile, reference ActivityRef) bool {
	return profile.ActivityProgress[reference.QualifiedID()].Completions > 0
}

func nodeActivityProgress(profile LearnerProfile, courseID, nodeID ID) ActivityProgress {
	var latest ActivityProgress
	for _, progress := range profile.ActivityProgress {
		if progress.CourseID != courseID || progress.NodeID != nodeID {
			continue
		}
		if progress.LastAttemptAt.After(latest.LastAttemptAt) {
			latest = progress
		}
	}
	return latest
}

func nodeLearningState(course Course, nodeID ID, profile LearnerProfile) NodeLearningState {
	state := NodeLearningState{Ref: NodeRef{CourseID: course.ID, NodeID: nodeID}}
	definition, err := lessonActivityForNode(course, nodeID)
	if err == nil {
		state.Activity = ActivityRef{ID: definition.ID, Version: definition.Version}
		state.ActivityCompleted = activityCompleted(profile, state.Activity)
		state.Capabilities = append(state.Capabilities, definition.CapabilityTargets...)
	}
	if len(state.Capabilities) == 0 {
		// Non-assessable orientation and navigation activities are complete by
		// doing them. Capability flags stay false: progression and knowledge are
		// separate even in this derived presentation rollup.
		return state
	}
	state.ReadyToLayer = true
	state.IndependentlyConfirmed = true
	state.Durable = true
	state.Automatic = true
	usedPlacement := false
	for _, reference := range state.Capabilities {
		capability := profile.CapabilityState[reference.QualifiedID()]
		directReady := capabilityStateSatisfies(capability, CapabilityReadyToLayer)
		_, placed := activePlacementHypothesis(profile, reference)
		placed = placed && !capability.RecoveryRequired
		state.ReadyToLayer = state.ReadyToLayer && (directReady || placed)
		usedPlacement = usedPlacement || (!directReady && placed)
		state.IndependentlyConfirmed = state.IndependentlyConfirmed && capabilityStateSatisfies(capability, CapabilityIndependentlyConfirmed)
		state.Durable = state.Durable && capabilityStateSatisfies(capability, CapabilityDurable)
		state.Automatic = state.Automatic && capabilityStateSatisfies(capability, CapabilityAutomatic)
		state.NeedsCleanConfirmation = state.NeedsCleanConfirmation || capability.NeedsCleanConfirmation
		state.RecoveryRequired = state.RecoveryRequired || capability.RecoveryRequired
	}
	state.ConditionalReady = state.ReadyToLayer && usedPlacement
	return state
}

func nodeProgressionSatisfied(state NodeLearningState) bool {
	if len(state.Capabilities) == 0 {
		return state.ActivityCompleted
	}
	return state.ReadyToLayer
}

func activityPrerequisitesSatisfied(profile LearnerProfile, definition ActivityDefinition, incoming map[CapabilityRef][]CapabilityRequirement) bool {
	for _, prerequisite := range definition.CompletionPrerequisites {
		if !activityCompleted(profile, prerequisite) {
			return false
		}
	}
	for _, requirement := range definition.PrerequisiteCapabilities {
		if !capabilitySatisfied(profile, requirement.Capability, requirement.MinimumLevel) {
			return false
		}
	}
	for _, target := range definition.CapabilityTargets {
		for _, requirement := range incoming[target] {
			if !capabilitySatisfied(profile, requirement.Capability, requirement.MinimumLevel) {
				return false
			}
		}
	}
	return true
}

func recordActivityAttempt(profile *LearnerProfile, definition ActivityDefinition, at time.Time, completed bool, durationMS int64) {
	if profile.ActivityProgress == nil {
		profile.ActivityProgress = map[string]ActivityProgress{}
	}
	reference := ActivityRef{ID: definition.ID, Version: definition.Version}
	key := reference.QualifiedID()
	progress := profile.ActivityProgress[key]
	progress.Activity = reference
	progress.CourseID = definition.CourseID
	progress.NodeID = definition.NodeID
	progress.Attempts++
	progress.LastAttemptAt = at
	if completed {
		progress.Completions++
		progress.LastCompletedAt = at
	} else {
		progress.Failures++
		progress.LastFailureAt = at
	}
	if durationMS > 0 {
		progress.AverageDurationMS = averagedDuration(progress.AverageDurationMS, progress.TimedAttempts, durationMS)
		progress.TimedAttempts++
	}
	profile.ActivityProgress[key] = progress
}

func averagedDuration(previous int64, count int, current int64) int64 {
	if count <= 0 {
		return current
	}
	return (previous*int64(count) + current) / int64(count+1)
}

func capabilityReviewUrgency(state CapabilityState, now time.Time) float64 {
	if state.NextReviewAt.IsZero() {
		return 0
	}
	overdueHours := now.Sub(state.NextReviewAt).Hours()
	if overdueHours < 0 {
		overdueHours = 0
	}
	interval := state.ReviewIntervalHours
	if interval < 1 {
		interval = 1
	}
	return 1 + overdueHours/interval + 0.15*float64(state.ReviewLapses)
}

func capabilityReviewUrgencyForProfile(profile LearnerProfile, reference CapabilityRef, now time.Time) float64 {
	state := profile.CapabilityState[reference.QualifiedID()]
	urgency := capabilityReviewUrgency(state, now)
	if hypothesis, ok := activePlacementHypothesis(profile, reference); ok && !hypothesis.ConfirmBy.IsZero() {
		overdueHours := now.Sub(hypothesis.ConfirmBy).Hours()
		if overdueHours < 0 {
			overdueHours = 0
		}
		placementUrgency := 1 + overdueHours/24
		if placementUrgency > urgency {
			urgency = placementUrgency
		}
	}
	return urgency
}

func capabilityReviewDue(profile LearnerProfile, reference CapabilityRef, now time.Time) bool {
	state := profile.CapabilityState[reference.QualifiedID()]
	if state.EligibleEvidenceCount > 0 && !state.NextReviewAt.IsZero() && !state.NextReviewAt.After(now) &&
		(state.ReadyToLayer || state.NeedsCleanConfirmation || state.RecoveryRequired) {
		return true
	}
	hypothesis, ok := activePlacementHypothesis(profile, reference)
	return ok && !state.RecoveryRequired && !hypothesis.ConfirmBy.IsZero() && !hypothesis.ConfirmBy.After(now)
}

func capabilityHasReviewSchedule(profile LearnerProfile, reference CapabilityRef) bool {
	if !profile.CapabilityState[reference.QualifiedID()].NextReviewAt.IsZero() {
		return true
	}
	hypothesis, ok := activePlacementHypothesis(profile, reference)
	return ok && !hypothesis.ConfirmBy.IsZero()
}

func capabilityNextReviewAt(profile LearnerProfile, reference CapabilityRef) time.Time {
	due := profile.CapabilityState[reference.QualifiedID()].NextReviewAt
	if hypothesis, ok := activePlacementHypothesis(profile, reference); ok &&
		(due.IsZero() || (!hypothesis.ConfirmBy.IsZero() && hypothesis.ConfirmBy.Before(due))) {
		due = hypothesis.ConfirmBy
	}
	return due
}

func nodeLastStudiedAt(course Course, nodeID ID, profile LearnerProfile) time.Time {
	state := nodeLearningState(course, nodeID, profile)
	latest := profile.ActivityProgress[state.Activity.QualifiedID()].LastAttemptAt
	for _, reference := range state.Capabilities {
		observed := profile.CapabilityState[reference.QualifiedID()].LastObservedAt
		if observed.After(latest) {
			latest = observed
		}
	}
	return latest
}
