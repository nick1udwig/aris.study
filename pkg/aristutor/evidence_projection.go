package aristutor

import (
	"fmt"
	"math"
	"sort"
	"time"
)

const evidencePolicyVersion = "capability-evidence-v1"

func applyEvidenceObservations(profile *LearnerProfile, event Event, observations []EvidenceObservationPayload) error {
	if len(observations) == 0 {
		return nil
	}
	if err := validateEvidenceObservations(observations); err != nil {
		return err
	}
	nodeRecord := profile.Mastery[event.NodeID]
	nodeRecord.ProjectionVersion = evidencePolicyVersion
	for index, observation := range observations {
		key := observation.Capability.QualifiedID()
		record := profile.CapabilityMastery[key]
		if record.Criteria == nil {
			record.Criteria = map[string]CriterionMastery{}
		}
		record.Capability = observation.Capability
		record.RollupNode = observation.RollupNode
		evidenceID := ID("obs_" + string(event.ID) + "_" + itoa(index))
		record.EvidenceIDs = appendUniqueEvidenceID(record.EvidenceIDs, evidenceID)
		record.EvidenceCount++
		record.LastObservedAt = event.At

		criterion := record.Criteria[observation.Criterion]
		criterion.Criterion = observation.Criterion
		criterion.EvidenceCount++
		if observation.Eligible {
			priorCriterionEvidence := criterion.EligibleEvidenceCount
			criterion.EligibleEvidenceCount++
			criterion.LastOutcome = observation.Outcome
			criterion.LastObservedAt = event.At
			if observation.Independent {
				criterion.IndependentEstimate = updateEvidenceEstimate(
					criterion.IndependentEstimate, criterion.IndependentEvidenceCount, observation.Score,
				)
				criterion.IndependentEvidenceCount++
			} else {
				criterion.CoachedEstimate = updateEvidenceEstimate(
					criterion.CoachedEstimate, criterion.CoachedEvidenceCount, observation.Score,
				)
				criterion.CoachedEvidenceCount++
			}
			criterion.Confidence = updateEvidenceEstimate(criterion.Confidence, priorCriterionEvidence, observation.AssessorConfidence)
		}
		record.Criteria[observation.Criterion] = criterion

		if observation.Eligible {
			record.EligibleEvidenceCount++
			applyEvidenceDimensions(&record, observation, event.At)
			record.Confidence = capabilityConfidence(record.Criteria)
			record.Certified = capabilityCriteriaCertified(record.Criteria) &&
				record.Acquisition >= 0.7 && !record.NeedsCleanConfirmation
			record.Durable = record.Certified && (record.Retention >= 0.65 || record.Transfer >= 0.75)
			record.NextReviewAt = nextCapabilityReview(record, observation, event.At)
		}
		profile.CapabilityMastery[key] = record

		nodeRecord.EvidenceIDs = appendUniqueEvidenceID(nodeRecord.EvidenceIDs, evidenceID)
		nodeRecord.CapabilityIDs = appendUniqueString(nodeRecord.CapabilityIDs, key)
	}
	sort.Slice(nodeRecord.EvidenceIDs, func(i, j int) bool { return nodeRecord.EvidenceIDs[i] < nodeRecord.EvidenceIDs[j] })
	sort.Strings(nodeRecord.CapabilityIDs)
	profile.Mastery[event.NodeID] = nodeRecord
	return nil
}

func validateEvidenceObservations(observations []EvidenceObservationPayload) error {
	seen := map[string]bool{}
	for _, observation := range observations {
		if err := validateEvidenceObservation(observation); err != nil {
			return err
		}
		key := observation.Capability.QualifiedID() + "::" + observation.Criterion
		if seen[key] {
			return fmt.Errorf("duplicate criterion %q for capability %q", observation.Criterion, observation.Capability.QualifiedID())
		}
		seen[key] = true
	}
	return nil
}

func applyEvidenceDimensions(record *CapabilityMasteryRecord, observation EvidenceObservationPayload, at time.Time) {
	score := clamp01(observation.Score)
	if observation.Abstained || observation.Ambiguous || observation.Outcome == EvidenceAbstained || observation.Outcome == EvidenceAmbiguous {
		record.NeedsCleanConfirmation = true
		return
	}
	if !observation.Independent || observation.AssistanceCost > 0 {
		record.LastAssistedAt = at
		record.NeedsCleanConfirmation = true
	} else {
		record.LastIndependentAt = at
		record.Independence = updateEvidenceEstimate(record.Independence, record.IndependenceEvidenceCount, score)
		record.IndependenceEvidenceCount++
		if observation.Fresh && observation.Outcome == EvidenceSatisfactory {
			record.NeedsCleanConfirmation = false
		}
	}
	switch observation.Novelty {
	case NoveltyRetrieval:
		delayWeight := clamp01(observation.RetrievalDelayHours / 24)
		if delayWeight < 0.25 {
			delayWeight = 0.25
		}
		record.Retention = updateEvidenceEstimate(record.Retention, record.RetentionEvidenceCount, score*delayWeight)
		record.RetentionEvidenceCount++
	case NoveltyTransfer:
		record.Transfer = updateEvidenceEstimate(record.Transfer, record.TransferEvidenceCount, score)
		record.TransferEvidenceCount++
	case NoveltyDiagnostic:
		// Diagnostic evidence informs acquisition at a reduced weight until
		// ordinary fresh work confirms it.
		record.Acquisition = updateEvidenceEstimate(record.Acquisition, record.AcquisitionEvidenceCount, score*0.65)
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

func nextCapabilityReview(record CapabilityMasteryRecord, observation EvidenceObservationPayload, at time.Time) time.Time {
	if !observation.Eligible || observation.Abstained {
		return at.Add(24 * time.Hour)
	}
	// Low assessor confidence shortens the interval; high-confidence delayed
	// retrieval earns more spacing. This keeps uncertainty in the workload
	// policy instead of collapsing it into a binary mastery bit.
	confidenceFactor := 0.5 + 0.5*clamp01(record.Confidence)
	if observation.Outcome != EvidenceSatisfactory {
		return at.Add(time.Duration(confidenceFactor * float64(20*time.Minute)))
	}
	if !observation.Independent || observation.AssistanceCost > 0 || record.NeedsCleanConfirmation {
		return at.Add(time.Duration(confidenceFactor * float64(time.Hour)))
	}
	if observation.Novelty == NoveltyRetrieval {
		days := 3.0 * math.Pow(1.8, math.Min(4, float64(record.EvidenceCount-1)))
		retentionFactor := 0.75 + 0.5*clamp01(record.Retention)
		return at.Add(time.Duration(days * confidenceFactor * retentionFactor * float64(24*time.Hour)))
	}
	if observation.Novelty == NoveltyTransfer {
		return at.Add(time.Duration(3 * confidenceFactor * float64(24*time.Hour)))
	}
	return at.Add(time.Duration(confidenceFactor * float64(24*time.Hour)))
}

func capabilityCriteriaCertified(criteria map[string]CriterionMastery) bool {
	if len(criteria) == 0 {
		return false
	}
	for _, criterion := range criteria {
		if criterion.EligibleEvidenceCount == 0 || criterion.LastOutcome != EvidenceSatisfactory ||
			criterion.IndependentEstimate < 0.7 || criterion.Confidence < 0.5 {
			return false
		}
	}
	return true
}

func capabilityConfidence(criteria map[string]CriterionMastery) float64 {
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
	return clamp01(previous*0.65 + score*0.35)
}

// capabilityReviewDueForNode is the migration boundary between the legacy
// node review clock and capability evidence. Once a node has any qualified
// capability projection, only eligible capability states can make it due.
// Assisted success intentionally returns as a clean-confirmation task even
// though it cannot certify mastery on its own.
func capabilityReviewDueForNode(profile LearnerProfile, courseID, nodeID ID, now time.Time) (due, projected bool) {
	for _, record := range profile.CapabilityMastery {
		if record.RollupNode.CourseID != courseID || record.RollupNode.NodeID != nodeID {
			continue
		}
		if record.EligibleEvidenceCount == 0 {
			continue
		}
		projected = true
		if (record.Certified || record.NeedsCleanConfirmation) &&
			!record.NextReviewAt.IsZero() && !record.NextReviewAt.After(now) {
			due = true
		}
	}
	return due, projected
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

func appendUniqueString(values []string, value string) []string {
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
