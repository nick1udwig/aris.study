package aristutor

import (
	"fmt"
	"math"
	"sort"
	"time"
)

const evidencePolicyVersion = "capability-evidence-v3"

// applyEvidenceObservations is the sole knowledge-state projection. Activity
// completion, queue state, and node traversal never grant capability status.
// Every decision is reconstructed from release-qualified observations and the
// authored evidence contract captured on those observations.
func applyEvidenceObservations(profile *LearnerProfile, event Event, observations []EvidenceObservationPayload) error {
	if len(observations) == 0 {
		return nil
	}
	bundles, err := buildEvidenceBundles(observations)
	if err != nil {
		return err
	}
	if profile.CapabilityState == nil {
		profile.CapabilityState = map[string]CapabilityState{}
	}
	if profile.PlacementHypotheses == nil {
		profile.PlacementHypotheses = map[string]PlacementHypothesis{}
	}

	// Preflight every immutable capability contract before mutating the
	// projection. A malformed multi-capability event must fail atomically.
	for _, bundle := range bundles {
		record := profile.CapabilityState[bundle.CapabilityKey]
		if err := initializeCapabilityState(&record, bundle.Aggregate); err != nil {
			return err
		}
	}

	for _, bundle := range bundles {
		observation := bundle.Aggregate
		completeCoverage := reviewCoverageComplete(normalizedCoverageWeight(observation.CoverageWeight))
		record := profile.CapabilityState[bundle.CapabilityKey]
		_, wasConditionallyPlaced := profile.PlacementHypotheses[bundle.CapabilityKey]
		if err := initializeCapabilityState(&record, observation); err != nil {
			return err
		}

		for _, item := range bundle.Items {
			evidenceID := ID("obs_" + string(event.ID) + "_" + itoa(item.Index))
			record.EvidenceIDs = appendUniqueEvidenceID(record.EvidenceIDs, evidenceID)
		}
		// A capability attempt is one evidence bundle even when its authored
		// contract contains several separately judged criteria.
		record.EvidenceCount++
		record.LastObservedAt = event.At

		for _, item := range bundle.Items {
			judgment := item.Observation
			criterion := record.Criteria[judgment.Criterion]
			criterion.Criterion = judgment.Criterion
			criterion.EvidenceCount++
			if judgment.Eligible {
				priorComplete := criterion.IndependentEvidenceCount + criterion.CoachedEvidenceCount
				criterion.EligibleEvidenceCount++
				criterion.LastOutcome = judgment.Outcome
				criterion.LastObservedAt = event.At
				if completeCoverage && judgment.Independent && judgment.AssistanceCost == 0 {
					criterion.IndependentEstimate = updateEvidenceEstimate(
						criterion.IndependentEstimate, criterion.IndependentEvidenceCount, judgment.Score,
					)
					criterion.IndependentEvidenceCount++
				} else if completeCoverage {
					criterion.CoachedEstimate = updateEvidenceEstimate(
						criterion.CoachedEstimate, criterion.CoachedEvidenceCount, judgment.Score,
					)
					criterion.CoachedEvidenceCount++
				}
				if completeCoverage {
					criterion.Confidence = updateEvidenceEstimate(
						criterion.Confidence, priorComplete, judgment.AssessorConfidence,
					)
				}
				minimumScore := authoredCriterionMinimum(record.RequiredCriteria, judgment.Criterion)
				if completeCoverage && readyEvidence(judgment, minimumScore) {
					criterion.ReadyEvidenceCount++
				}
				if completeCoverage && confirmationEvidence(judgment, minimumScore) {
					criterion.ConfirmationEvidenceCount++
				}
			}
			record.Criteria[judgment.Criterion] = criterion
		}

		if observation.Eligible {
			record.EligibleEvidenceCount++
			if completeCoverage {
				applyEvidenceDimensions(&record, observation, event.At)
				if wasConditionallyPlaced && observation.Outcome == EvidenceUnsatisfactory &&
					observation.AssessorConfidence >= 0.7 &&
					(observation.Context == EvidenceContextUnprimed || observation.Context == EvidenceContextAuthentic) {
					record.RecoveryRequired = true
					record.NeedsCleanConfirmation = true
				}
				recomputeCapabilityLevels(&record)
				applyCapabilityReviewSchedule(&record, observation, event.At)
			} else {
				applyPartialCapabilityPractice(&record, observation, event.At)
			}
		}
		recomputeCapabilityLevels(&record)
		if record.ReadyToLayer || record.RecoveryRequired {
			delete(profile.PlacementHypotheses, bundle.CapabilityKey)
		} else if hypothesis, ok := profile.PlacementHypotheses[bundle.CapabilityKey]; ok && !record.NextReviewAt.IsZero() {
			hypothesis.ConfirmBy = record.NextReviewAt
			profile.PlacementHypotheses[bundle.CapabilityKey] = hypothesis
		}
		sort.Slice(record.EvidenceIDs, func(i, j int) bool { return record.EvidenceIDs[i] < record.EvidenceIDs[j] })
		profile.CapabilityState[bundle.CapabilityKey] = record
	}
	return nil
}

type indexedEvidenceObservation struct {
	Index       int
	Observation EvidenceObservationPayload
}

type evidenceBundle struct {
	CapabilityKey string
	Items         []indexedEvidenceObservation
	Aggregate     EvidenceObservationPayload
}

func initializeCapabilityState(record *CapabilityState, observation EvidenceObservationPayload) error {
	if record.Criteria == nil {
		record.Capability = observation.Capability
		record.RollupNode = observation.RollupNode
		record.PolicyVersion = observation.PolicyVersion
		record.RequiredCriteria = append([]CapabilityCriterion(nil), observation.RequiredCriteria...)
		record.EvidencePolicy = normalizedEvidencePolicy(observation.EvidencePolicy)
		record.Criteria = map[string]CriterionState{}
		record.ReviewEase = 2.5
		for _, required := range record.RequiredCriteria {
			record.Criteria[string(required.ID)] = CriterionState{Criterion: string(required.ID)}
		}
		return nil
	}
	if record.Capability != observation.Capability {
		return fmt.Errorf("capability state key collision for %q", observation.Capability.QualifiedID())
	}
	if !sameCapabilityContract(record.RequiredCriteria, record.EvidencePolicy, observation.RequiredCriteria, normalizedEvidencePolicy(observation.EvidencePolicy)) {
		return fmt.Errorf("evidence contract changed within immutable capability release %q", observation.Capability.QualifiedID())
	}
	return nil
}

func validateEvidenceObservations(observations []EvidenceObservationPayload) error {
	_, err := buildEvidenceBundles(observations)
	return err
}

func buildEvidenceBundles(observations []EvidenceObservationPayload) ([]evidenceBundle, error) {
	grouped := map[string]*evidenceBundle{}
	for index, observation := range observations {
		observation.CoverageWeight = normalizedCoverageWeight(observation.CoverageWeight)
		if err := validateEvidenceObservation(observation); err != nil {
			return nil, err
		}
		if observation.RollupNode.CourseID != observation.Capability.CourseID {
			return nil, fmt.Errorf("capability %q and its rollup node must belong to the same course", observation.Capability.QualifiedID())
		}
		if len(observation.RequiredCriteria) == 0 {
			return nil, fmt.Errorf("capability %q has no authored criteria", observation.Capability.QualifiedID())
		}
		criterionFound := false
		criterionIDs := map[ID]bool{}
		for _, criterion := range observation.RequiredCriteria {
			if criterion.ID == "" || criterion.MinimumScore <= 0 || criterion.MinimumScore > 1 {
				return nil, fmt.Errorf("capability %q has an invalid authored criterion", observation.Capability.QualifiedID())
			}
			if criterionIDs[criterion.ID] {
				return nil, fmt.Errorf("capability %q repeats criterion %q", observation.Capability.QualifiedID(), criterion.ID)
			}
			criterionIDs[criterion.ID] = true
			criterionFound = criterionFound || string(criterion.ID) == observation.Criterion
		}
		if !criterionFound {
			return nil, fmt.Errorf("criterion %q is not authored for capability %q", observation.Criterion, observation.Capability.QualifiedID())
		}
		policy := normalizedEvidencePolicy(observation.EvidencePolicy)
		if policy.MinimumReadyObservations < 1 || policy.MinimumIndependentConfirmations < 1 {
			return nil, fmt.Errorf("capability %q has an invalid evidence policy", observation.Capability.QualifiedID())
		}

		key := observation.Capability.QualifiedID()
		bundle := grouped[key]
		if bundle == nil {
			bundle = &evidenceBundle{CapabilityKey: key, Aggregate: observation}
			grouped[key] = bundle
		} else if err := validateSameEvidenceBundle(bundle.Aggregate, observation); err != nil {
			return nil, err
		}
		for _, item := range bundle.Items {
			if item.Observation.Criterion == observation.Criterion {
				return nil, fmt.Errorf("duplicate criterion %q for capability %q", observation.Criterion, observation.Capability.QualifiedID())
			}
		}
		bundle.Items = append(bundle.Items, indexedEvidenceObservation{Index: index, Observation: observation})
	}

	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	bundles := make([]evidenceBundle, 0, len(keys))
	for _, key := range keys {
		bundle := grouped[key]
		present := make(map[string]bool, len(bundle.Items))
		for _, item := range bundle.Items {
			present[item.Observation.Criterion] = true
		}
		for _, criterion := range bundle.Aggregate.RequiredCriteria {
			if !present[string(criterion.ID)] {
				return nil, fmt.Errorf("incomplete evidence bundle for capability %q: missing criterion %q", key, criterion.ID)
			}
		}
		bundle.Aggregate = aggregateEvidenceBundle(bundle.Items)
		bundles = append(bundles, *bundle)
	}
	return bundles, nil
}

func validateSameEvidenceBundle(first, next EvidenceObservationPayload) error {
	if first.Capability != next.Capability || first.RollupNode != next.RollupNode ||
		first.ActivityID != next.ActivityID || first.ActivityVersion != next.ActivityVersion ||
		first.ContentVersion != next.ContentVersion || first.Independent != next.Independent ||
		first.AssistanceCost != next.AssistanceCost || first.RetrievalDelayHours != next.RetrievalDelayHours ||
		first.Novelty != next.Novelty || first.Context != next.Context || first.Fresh != next.Fresh ||
		first.Assessor != next.Assessor || first.PolicyVersion != next.PolicyVersion || first.Eligible != next.Eligible ||
		normalizedCoverageWeight(first.CoverageWeight) != normalizedCoverageWeight(next.CoverageWeight) {
		return fmt.Errorf("criterion judgments for capability %q do not describe one evidence bundle", first.Capability.QualifiedID())
	}
	if !sameCapabilityContract(
		first.RequiredCriteria, normalizedEvidencePolicy(first.EvidencePolicy),
		next.RequiredCriteria, normalizedEvidencePolicy(next.EvidencePolicy),
	) {
		return fmt.Errorf("criterion judgments for capability %q carry different evidence contracts", first.Capability.QualifiedID())
	}
	return nil
}

func aggregateEvidenceBundle(items []indexedEvidenceObservation) EvidenceObservationPayload {
	aggregate := items[0].Observation
	aggregate.Score = 1
	aggregate.AssessorConfidence = 1
	aggregate.LatencyMS = 0
	anyUnsatisfactory := false
	anyAmbiguous := false
	anyAbstained := false
	for _, item := range items {
		observation := item.Observation
		minimumScore := authoredCriterionMinimum(observation.RequiredCriteria, observation.Criterion)
		aggregate.Score = math.Min(aggregate.Score, observation.Score)
		aggregate.AssessorConfidence = math.Min(aggregate.AssessorConfidence, observation.AssessorConfidence)
		if observation.LatencyMS > aggregate.LatencyMS {
			aggregate.LatencyMS = observation.LatencyMS
		}
		anyUnsatisfactory = anyUnsatisfactory || observation.Outcome == EvidenceUnsatisfactory ||
			(observation.Outcome == EvidenceSatisfactory && observation.Score < minimumScore)
		anyAmbiguous = anyAmbiguous || observation.Ambiguous || observation.Outcome == EvidenceAmbiguous
		anyAbstained = anyAbstained || observation.Abstained || observation.Outcome == EvidenceAbstained
	}
	switch {
	case anyUnsatisfactory:
		aggregate.Outcome = EvidenceUnsatisfactory
		aggregate.Ambiguous = false
		aggregate.Abstained = false
	case anyAmbiguous:
		aggregate.Outcome = EvidenceAmbiguous
		aggregate.Ambiguous = true
		aggregate.Abstained = false
	case anyAbstained:
		aggregate.Outcome = EvidenceAbstained
		aggregate.Ambiguous = false
		aggregate.Abstained = true
	default:
		aggregate.Outcome = EvidenceSatisfactory
		aggregate.Ambiguous = false
		aggregate.Abstained = false
	}
	return aggregate
}

func authoredCriterionMinimum(criteria []CapabilityCriterion, criterionID string) float64 {
	for _, criterion := range criteria {
		if string(criterion.ID) == criterionID {
			return criterion.MinimumScore
		}
	}
	return 1
}

func normalizedEvidencePolicy(policy CapabilityEvidencePolicy) CapabilityEvidencePolicy {
	if policy.MinimumReadyObservations == 0 {
		policy.MinimumReadyObservations = 1
	}
	if policy.MinimumIndependentConfirmations == 0 {
		policy.MinimumIndependentConfirmations = 1
	}
	if policy.MinimumAcquisition == 0 {
		policy.MinimumAcquisition = 0.7
	}
	if policy.MinimumConfidence == 0 {
		policy.MinimumConfidence = 0.5
	}
	if policy.MinimumRetention == 0 {
		policy.MinimumRetention = 0.65
	}
	if policy.MinimumTransfer == 0 {
		policy.MinimumTransfer = 0.75
	}
	if policy.MinimumFluency == 0 {
		policy.MinimumFluency = 0.7
	}
	return policy
}

func sameCapabilityContract(leftCriteria []CapabilityCriterion, leftPolicy CapabilityEvidencePolicy, rightCriteria []CapabilityCriterion, rightPolicy CapabilityEvidencePolicy) bool {
	if leftPolicy != rightPolicy || len(leftCriteria) != len(rightCriteria) {
		return false
	}
	for index := range leftCriteria {
		if leftCriteria[index] != rightCriteria[index] {
			return false
		}
	}
	return true
}

func readyEvidence(observation EvidenceObservationPayload, minimumScore float64) bool {
	return observation.Eligible && observation.Independent && observation.AssistanceCost == 0 && observation.Fresh &&
		observation.Outcome == EvidenceSatisfactory && observation.Score >= minimumScore &&
		!observation.Ambiguous && !observation.Abstained
}

func confirmationEvidence(observation EvidenceObservationPayload, minimumScore float64) bool {
	return readyEvidence(observation, minimumScore) &&
		(observation.Context == EvidenceContextUnprimed || observation.Context == EvidenceContextAuthentic)
}

func applyEvidenceDimensions(record *CapabilityState, observation EvidenceObservationPayload, at time.Time) {
	score := clamp01(observation.Score)
	if observation.Abstained || observation.Ambiguous || observation.Outcome == EvidenceAbstained || observation.Outcome == EvidenceAmbiguous {
		record.NeedsCleanConfirmation = true
		return
	}
	independent := observation.Independent && observation.AssistanceCost == 0
	if !independent {
		record.LastAssistedAt = at
		record.NeedsCleanConfirmation = true
		return
	}

	record.LastIndependentAt = at
	record.Independence = updateEvidenceEstimate(record.Independence, record.IndependenceEvidenceCount, score)
	record.IndependenceEvidenceCount++
	if observation.Fresh && observation.Outcome == EvidenceSatisfactory {
		record.NeedsCleanConfirmation = false
		if observation.Context == EvidenceContextUnprimed || observation.Context == EvidenceContextAuthentic {
			record.RecoveryRequired = false
		}
	}
	if observation.Outcome == EvidenceUnsatisfactory && observation.AssessorConfidence >= 0.7 &&
		(observation.Context == EvidenceContextUnprimed || observation.Context == EvidenceContextAuthentic) {
		record.RecoveryRequired = record.ReadyToLayer
		record.NeedsCleanConfirmation = true
	}

	switch observation.Novelty {
	case NoveltyRetrieval:
		delayWeight := clamp01(observation.RetrievalDelayHours / 24)
		if delayWeight < 0.25 {
			delayWeight = 0.25
		}
		record.Retention = updateEvidenceEstimate(record.Retention, record.RetentionEvidenceCount, score*delayWeight)
		record.RetentionEvidenceCount++
		record.Acquisition = updateEvidenceEstimate(record.Acquisition, record.AcquisitionEvidenceCount, score)
		record.AcquisitionEvidenceCount++
	case NoveltyTransfer:
		record.Transfer = updateEvidenceEstimate(record.Transfer, record.TransferEvidenceCount, score)
		record.TransferEvidenceCount++
		record.Acquisition = updateEvidenceEstimate(record.Acquisition, record.AcquisitionEvidenceCount, score)
		record.AcquisitionEvidenceCount++
	default:
		record.Acquisition = updateEvidenceEstimate(record.Acquisition, record.AcquisitionEvidenceCount, score)
		record.AcquisitionEvidenceCount++
	}
	if observation.LatencyMS > 0 && observation.Outcome == EvidenceSatisfactory {
		fluency := 1 / (1 + float64(observation.LatencyMS)/120_000)
		record.Fluency = updateEvidenceEstimate(record.Fluency, record.FluencyEvidenceCount, fluency)
		record.FluencyEvidenceCount++
	}
}

func recomputeCapabilityLevels(record *CapabilityState) {
	policy := normalizedEvidencePolicy(record.EvidencePolicy)
	record.Confidence = capabilityConfidence(record.Criteria)
	ready := len(record.RequiredCriteria) > 0 && record.Acquisition >= policy.MinimumAcquisition && record.Confidence >= policy.MinimumConfidence
	confirmed := len(record.RequiredCriteria) > 0 && record.Confidence >= policy.MinimumConfidence
	for _, required := range record.RequiredCriteria {
		criterion := record.Criteria[string(required.ID)]
		ready = ready && criterion.ReadyEvidenceCount >= policy.MinimumReadyObservations &&
			criterion.IndependentEstimate >= required.MinimumScore
		confirmed = confirmed && criterion.ConfirmationEvidenceCount >= policy.MinimumIndependentConfirmations &&
			criterion.IndependentEstimate >= required.MinimumScore
	}
	if !record.RecoveryRequired && (!record.NeedsCleanConfirmation || record.ReadyToLayer) {
		record.ReadyToLayer = record.ReadyToLayer || ready
	} else if record.RecoveryRequired {
		record.ReadyToLayer = false
	}
	record.IndependentlyConfirmed = !record.RecoveryRequired && (record.IndependentlyConfirmed || confirmed)
	record.Durable = !record.RecoveryRequired && record.IndependentlyConfirmed &&
		(record.Durable || record.Retention >= policy.MinimumRetention || record.Transfer >= policy.MinimumTransfer)
	record.Automatic = !record.RecoveryRequired && record.IndependentlyConfirmed &&
		(record.Automatic || record.Fluency >= policy.MinimumFluency)
}

func applyCapabilityReviewSchedule(record *CapabilityState, observation EvidenceObservationPayload, at time.Time) {
	if !observation.Eligible || observation.Abstained || observation.Ambiguous {
		record.ReviewIntervalHours = 24
		record.NextReviewAt = at.Add(24 * time.Hour)
		return
	}
	if record.ReviewEase == 0 {
		record.ReviewEase = 2.5
	}
	independentSuccess := observation.Independent && observation.AssistanceCost == 0 && observation.Outcome == EvidenceSatisfactory
	if !independentSuccess {
		if observation.Outcome == EvidenceUnsatisfactory {
			record.ReviewLapses++
			record.ReviewEase = math.Max(1.3, record.ReviewEase-0.2)
			// The active item may continue with another problem or more
			// scaffolding, but once that attempt ends a capability awaiting clean
			// evidence needs a genuinely fresh next-day check.
			if record.RecoveryRequired || record.NeedsCleanConfirmation {
				record.ReviewIntervalHours = 24
			} else {
				record.ReviewIntervalHours = 0.75
			}
		} else {
			if record.NeedsCleanConfirmation {
				record.ReviewIntervalHours = 24
			} else {
				record.ReviewIntervalHours = 1
			}
		}
		record.NextReviewAt = at.Add(time.Duration(record.ReviewIntervalHours * float64(time.Hour)))
		return
	}

	if observation.Novelty == NoveltyRetrieval || observation.Novelty == NoveltyTransfer {
		// A repetition is a successful retrieval at its scheduled spacing.
		// Transfer and retrieval evidence seen before that point can still
		// update the capability dimensions above, but must not repeatedly
		// exponentiate the review interval within one lesson or session.
		if !record.NextReviewAt.IsZero() && at.Before(record.NextReviewAt) {
			return
		}
		record.SuccessfulReviews++
		record.LastReviewedAt = at
		if record.ReviewIntervalHours < 24 {
			record.ReviewIntervalHours = 24
		}
		if observation.Novelty == NoveltyTransfer && record.ReviewIntervalHours < 72 {
			record.ReviewIntervalHours = 72
		} else {
			record.ReviewIntervalHours *= record.ReviewEase
		}
		record.ReviewEase = math.Min(3, record.ReviewEase+0.05)
	} else {
		record.ReviewIntervalHours = 24
	}
	confidenceFactor := 0.5 + 0.5*clamp01(record.Confidence)
	record.NextReviewAt = at.Add(time.Duration(record.ReviewIntervalHours * confidenceFactor * float64(time.Hour)))
}

// Partial encompassing practice can postpone an existing review in proportion
// to coverage and spacing, but it cannot create readiness, confirmation, or a
// review clock from scratch. Failure on a richer task is not automatically a
// failure of every component, so partial negative evidence leaves the target
// clock unchanged.
func applyPartialCapabilityPractice(record *CapabilityState, observation EvidenceObservationPayload, at time.Time) {
	coverage := normalizedCoverageWeight(observation.CoverageWeight)
	if coverage >= completeReviewCoverageWeight || !record.ReadyToLayer || record.RecoveryRequired ||
		record.NextReviewAt.IsZero() || !observation.Independent || observation.AssistanceCost != 0 ||
		observation.Outcome != EvidenceSatisfactory || observation.Ambiguous || observation.Abstained {
		return
	}
	interval := record.ReviewIntervalHours
	if interval < 1 {
		interval = 1
	}
	anchor := record.LastReviewedAt
	if anchor.IsZero() {
		anchor = record.LastIndependentAt
	}
	spacing := 1.0
	if !anchor.IsZero() {
		spacing = clamp01(at.Sub(anchor).Hours() / interval)
	}
	extension := interval * coverage * spacing
	if extension <= 0 {
		return
	}
	base := record.NextReviewAt
	if base.Before(at) {
		base = at
	}
	record.NextReviewAt = base.Add(time.Duration(extension * float64(time.Hour)))
}

func capabilityConfidence(criteria map[string]CriterionState) float64 {
	if len(criteria) == 0 {
		return 0
	}
	total := 0.0
	for _, criterion := range criteria {
		total += criterion.Confidence
	}
	return clamp01(total / float64(len(criteria)))
}

func updateEvidenceEstimate(previous float64, previousCount int, score float64) float64 {
	score = clamp01(score)
	if previousCount <= 0 {
		return score
	}
	// Capability estimates describe current demonstrated strength, so recent
	// independent evidence must outweigh an older miss. Authored observation
	// counts and criterion thresholds still prevent one lucky response from
	// certifying readiness.
	return clamp01(previous*0.35 + score*0.65)
}

// nodeCapabilityReviewDue consults the single review clock on current-release
// capabilities. A node is merely a presentation rollup over those clocks.
func nodeCapabilityReviewDue(profile LearnerProfile, courseID, releaseID, nodeID ID, now time.Time) bool {
	for _, record := range profile.CapabilityState {
		if record.Capability.CourseID != courseID || record.Capability.ReleaseID != releaseID || record.RollupNode.NodeID != nodeID {
			continue
		}
		if record.EligibleEvidenceCount == 0 || record.NextReviewAt.IsZero() || record.NextReviewAt.After(now) {
			continue
		}
		if record.ReadyToLayer || record.NeedsCleanConfirmation || record.RecoveryRequired {
			return true
		}
	}
	for _, hypothesis := range profile.PlacementHypotheses {
		if hypothesis.Capability.CourseID == courseID && hypothesis.Capability.ReleaseID == releaseID &&
			hypothesis.RollupNode.NodeID == nodeID && !hypothesis.ConfirmBy.IsZero() && !hypothesis.ConfirmBy.After(now) &&
			!profile.CapabilityState[hypothesis.Capability.QualifiedID()].RecoveryRequired {
			return true
		}
	}
	return false
}

func clamp01(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func appendUniqueEvidenceID(values []ID, value ID) []ID {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	index := len(digits)
	for value > 0 {
		index--
		digits[index] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[index:])
}
