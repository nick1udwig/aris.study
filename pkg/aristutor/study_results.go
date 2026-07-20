package aristutor

import (
	"errors"
	"time"
)

// LearningOutcomeWindow is the smallest aggregate needed by the study
// analyzer. It contains no artifact text, dialogue, answer, or learner-facing
// content and therefore keeps the reporting surface aggregate-only.
type LearningOutcomeWindow struct {
	EvidenceObservations     int   `json:"evidence_observations"`
	EligibleEvidence         int   `json:"eligible_evidence"`
	DelayedTransferAttempts  int   `json:"delayed_transfer_attempts"`
	DelayedTransferSuccesses int   `json:"delayed_transfer_successes"`
	LearningDurationMS       int64 `json:"learning_duration_ms"`
}

type StudyVariantResult struct {
	VariantID          ID      `json:"variant_id"`
	AssignedLearners   int     `json:"assigned_learners"`
	WithdrawnLearners  int     `json:"withdrawn_learners"`
	OutcomeNumerator   float64 `json:"outcome_numerator,omitempty"`
	OutcomeDenominator float64 `json:"outcome_denominator,omitempty"`
	MetricValue        float64 `json:"metric_value,omitempty"`
}

type StudyResultStatus string

const (
	StudyCollecting             StudyResultStatus = "collecting"
	StudyAwaitingAnalysisWindow StudyResultStatus = "awaiting_analysis_window"
	StudyInsufficientSample     StudyResultStatus = "insufficient_sample"
	StudyAnalysisReady          StudyResultStatus = "analysis_ready"
)

type LearningStudyResult struct {
	StudyID              ID                   `json:"study_id"`
	StudyVersion         string               `json:"study_version"`
	PrimaryMetric        StudyMetric          `json:"primary_metric"`
	Status               StudyResultStatus    `json:"status"`
	SampleSize           int                  `json:"sample_size"`
	MinimumSampleSize    int                  `json:"minimum_sample_size"`
	MaximumSampleSize    int                  `json:"maximum_sample_size"`
	MetricWithheld       bool                 `json:"metric_withheld"`
	Variants             []StudyVariantResult `json:"variants"`
	TreatmentEffect      *float64             `json:"treatment_effect,omitempty"`
	Noninferior          *bool                `json:"noninferior,omitempty"`
	NoninferiorityMargin float64              `json:"noninferiority_margin"`
	AnalyzedAt           time.Time            `json:"analyzed_at"`
}

type studyVariantAccumulator struct {
	result StudyVariantResult
	window LearningOutcomeWindow
}

func (s Service) LearningStudyResult(studyID ID, version string) (LearningStudyResult, error) {
	study, err := s.Store.LearningStudy(studyID, version)
	if err != nil {
		return LearningStudyResult{}, err
	}
	assignments, err := s.Store.AssignmentsForStudy(studyID, version)
	if err != nil {
		return LearningStudyResult{}, err
	}
	now := s.now()
	accumulators := make(map[ID]*studyVariantAccumulator, len(study.Variants))
	for _, variant := range study.Variants {
		accumulators[variant.ID] = &studyVariantAccumulator{result: StudyVariantResult{VariantID: variant.ID}}
	}
	for _, assignment := range assignments {
		accumulator := accumulators[assignment.VariantID]
		if accumulator == nil {
			return LearningStudyResult{}, errors.New("study assignment references an unknown variant")
		}
		accumulator.result.AssignedLearners++
		to := now
		if study.EndsAt.Before(to) {
			to = study.EndsAt
		}
		if !assignment.WithdrawnAt.IsZero() {
			accumulator.result.WithdrawnLearners++
			if assignment.WithdrawnAt.Before(to) {
				to = assignment.WithdrawnAt
			}
		}
		if !to.After(assignment.AssignedAt) {
			continue
		}
		window, err := s.Store.LearningOutcomeWindow(assignment.LearnerID, assignment.AssignedAt, to)
		if err != nil {
			return LearningStudyResult{}, err
		}
		accumulator.window.add(window)
	}
	result := LearningStudyResult{
		StudyID: study.ID, StudyVersion: study.Version, PrimaryMetric: study.PrimaryMetric,
		SampleSize: len(assignments), MinimumSampleSize: study.MinimumSampleSize,
		MaximumSampleSize: study.MaximumSampleSize, NoninferiorityMargin: study.NoninferiorityMargin,
		AnalyzedAt: now, MetricWithheld: true,
	}
	analysisWindowClosed := !now.Before(study.EndsAt) || len(assignments) >= study.MaximumSampleSize
	switch {
	case !analysisWindowClosed:
		result.Status = StudyCollecting
		if len(assignments) >= study.MinimumSampleSize {
			result.Status = StudyAwaitingAnalysisWindow
		}
	case len(assignments) < study.MinimumSampleSize:
		result.Status = StudyInsufficientSample
	default:
		result.Status = StudyAnalysisReady
		result.MetricWithheld = false
	}
	for _, variant := range study.Variants {
		accumulator := accumulators[variant.ID]
		if !result.MetricWithheld {
			accumulator.result.OutcomeNumerator, accumulator.result.OutcomeDenominator =
				studyMetricComponents(study.PrimaryMetric, accumulator.window)
			if accumulator.result.OutcomeDenominator > 0 {
				accumulator.result.MetricValue = accumulator.result.OutcomeNumerator / accumulator.result.OutcomeDenominator
			}
		}
		result.Variants = append(result.Variants, accumulator.result)
	}
	if !result.MetricWithheld {
		control := accumulators[study.ControlVariantID].result
		treatment := accumulators[study.TreatmentVariantID].result
		if control.OutcomeDenominator == 0 || treatment.OutcomeDenominator == 0 {
			result.Status = StudyInsufficientSample
			result.MetricWithheld = true
			for index := range result.Variants {
				result.Variants[index].OutcomeNumerator = 0
				result.Variants[index].OutcomeDenominator = 0
				result.Variants[index].MetricValue = 0
			}
		} else {
			effect := treatment.MetricValue - control.MetricValue
			noninferior := effect >= -study.NoninferiorityMargin
			result.TreatmentEffect = &effect
			result.Noninferior = &noninferior
		}
	}
	return result, nil
}

func (window *LearningOutcomeWindow) add(other LearningOutcomeWindow) {
	window.EvidenceObservations += other.EvidenceObservations
	window.EligibleEvidence += other.EligibleEvidence
	window.DelayedTransferAttempts += other.DelayedTransferAttempts
	window.DelayedTransferSuccesses += other.DelayedTransferSuccesses
	window.LearningDurationMS += other.LearningDurationMS
}

func studyMetricComponents(metric StudyMetric, window LearningOutcomeWindow) (float64, float64) {
	switch metric {
	case StudyEligibleEvidenceRate:
		return float64(window.EligibleEvidence), float64(window.EvidenceObservations)
	case StudyDelayedTransferSuccessRate:
		return float64(window.DelayedTransferSuccesses), float64(window.DelayedTransferAttempts)
	case StudyEligibleEvidencePerHour:
		return float64(window.EligibleEvidence), float64(window.LearningDurationMS) / float64(time.Hour/time.Millisecond)
	default:
		return 0, 0
	}
}
