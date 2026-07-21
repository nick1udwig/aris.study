package arisstudy

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
)

// StudyMetric deliberately contains learning outcomes rather than engagement
// proxies. All three metrics can be computed from durable learning evidence.
type StudyMetric string

const (
	StudyEligibleEvidenceRate       StudyMetric = "eligible_evidence_rate"
	StudyDelayedTransferSuccessRate StudyMetric = "delayed_transfer_success_rate"
	StudyEligibleEvidencePerHour    StudyMetric = "eligible_evidence_per_hour"
	maximumLearningStudyDuration                = 365 * 24 * time.Hour
)

// PresentationTreatment is intentionally narrow. An experiment can change
// presentation, but has no field with which to weaken prerequisites, alter an
// authored capability-evidence threshold, manufacture evidence, or shorten a retrieval delay.
type PresentationTreatment struct {
	ExplanationStyle      string `json:"explanation_style,omitempty"`
	RecommendationFraming string `json:"recommendation_framing,omitempty"`
	WorkspaceLayout       string `json:"workspace_layout,omitempty"`
	FeedbackPresentation  string `json:"feedback_presentation,omitempty"`
}

type StudyVariant struct {
	ID        ID                    `json:"id"`
	Label     string                `json:"label"`
	Weight    int                   `json:"weight"`
	Treatment PresentationTreatment `json:"treatment"`
}

// LearningStudy is an immutable, preregistered experiment definition. A new
// analysis plan or treatment is a new version rather than an in-place edit.
type LearningStudy struct {
	ID                   ID             `json:"id"`
	Version              string         `json:"version"`
	Title                string         `json:"title"`
	Hypothesis           string         `json:"hypothesis"`
	AnalysisPlan         string         `json:"analysis_plan"`
	PrimaryMetric        StudyMetric    `json:"primary_metric"`
	Variants             []StudyVariant `json:"variants"`
	ControlVariantID     ID             `json:"control_variant_id"`
	TreatmentVariantID   ID             `json:"treatment_variant_id"`
	AllocationSalt       string         `json:"allocation_salt"`
	MinimumSampleSize    int            `json:"minimum_sample_size"`
	MaximumSampleSize    int            `json:"maximum_sample_size"`
	NoninferiorityMargin float64        `json:"noninferiority_margin"`
	ConsentRequired      bool           `json:"consent_required"`
	StartsAt             time.Time      `json:"starts_at"`
	EndsAt               time.Time      `json:"ends_at"`
	CreatedAt            time.Time      `json:"created_at"`
}

type StudyAssignment struct {
	StudyID      ID        `json:"study_id"`
	StudyVersion string    `json:"study_version"`
	LearnerID    ID        `json:"learner_id"`
	VariantID    ID        `json:"variant_id"`
	AssignedAt   time.Time `json:"assigned_at"`
	WithdrawnAt  time.Time `json:"withdrawn_at,omitempty"`
}

type StudyAssignedPayload struct {
	Assignment        StudyAssignment `json:"assignment"`
	MaximumSampleSize int             `json:"maximum_sample_size"`
}

type StudyWithdrawnPayload struct {
	StudyID      ID     `json:"study_id"`
	StudyVersion string `json:"study_version"`
}

type StudyAssignmentRequest struct {
	Version string `json:"version"`
	Consent bool   `json:"consent"`
}

// StudyParticipation is the learner-safe view. It reveals the assigned
// presentation but not the hypothesis, analysis plan, or allocation salt.
type StudyParticipation struct {
	Assignment StudyAssignment       `json:"assignment"`
	Treatment  PresentationTreatment `json:"treatment"`
}

func (study *LearningStudy) Prepare(at time.Time) error {
	study.Version = strings.TrimSpace(study.Version)
	study.Title = strings.TrimSpace(study.Title)
	study.Hypothesis = strings.TrimSpace(study.Hypothesis)
	study.AnalysisPlan = strings.TrimSpace(study.AnalysisPlan)
	study.AllocationSalt = strings.TrimSpace(study.AllocationSalt)
	if study.ID == "" || study.Version == "" || study.Title == "" {
		return errors.New("study id, version, and title are required")
	}
	if study.Hypothesis == "" || study.AnalysisPlan == "" {
		return errors.New("study hypothesis and preregistered analysis_plan are required")
	}
	switch study.PrimaryMetric {
	case StudyEligibleEvidenceRate, StudyDelayedTransferSuccessRate, StudyEligibleEvidencePerHour:
	default:
		return fmt.Errorf("unsupported learning study metric %q", study.PrimaryMetric)
	}
	if len(study.Variants) < 2 || len(study.Variants) > 4 {
		return errors.New("study requires between two and four variants")
	}
	seen := map[ID]bool{}
	totalWeight := 0
	for index := range study.Variants {
		variant := &study.Variants[index]
		variant.Label = strings.TrimSpace(variant.Label)
		if variant.ID == "" || variant.Label == "" || variant.Weight < 1 || seen[variant.ID] {
			return fmt.Errorf("study variant %q requires a unique id, label, and positive weight", variant.ID)
		}
		if err := variant.Treatment.validate(); err != nil {
			return fmt.Errorf("study variant %q: %w", variant.ID, err)
		}
		seen[variant.ID] = true
		totalWeight += variant.Weight
	}
	if totalWeight > 1_000_000 {
		return errors.New("study allocation weight total is too large")
	}
	if !seen[study.ControlVariantID] || !seen[study.TreatmentVariantID] || study.ControlVariantID == study.TreatmentVariantID {
		return errors.New("study requires distinct control_variant_id and treatment_variant_id values")
	}
	if len(study.AllocationSalt) < 16 {
		return errors.New("study allocation_salt must contain at least 16 characters")
	}
	if study.MinimumSampleSize < 20 || study.MaximumSampleSize < study.MinimumSampleSize || study.MaximumSampleSize > 1_000_000 {
		return errors.New("study sample sizes must satisfy 20 <= minimum <= maximum <= 1000000")
	}
	if study.NoninferiorityMargin < 0 || study.NoninferiorityMargin > .25 {
		return errors.New("study noninferiority_margin must be between 0 and 0.25")
	}
	if !study.ConsentRequired {
		return errors.New("learning-outcome studies require explicit learner consent")
	}
	if study.StartsAt.IsZero() {
		study.StartsAt = at
	}
	if study.EndsAt.IsZero() || !study.EndsAt.After(study.StartsAt) || study.EndsAt.Sub(study.StartsAt) > maximumLearningStudyDuration {
		return errors.New("study ends_at must be after starts_at and within 365 days")
	}
	study.CreatedAt = at
	return nil
}

func (treatment PresentationTreatment) validate() error {
	values := []string{
		treatment.ExplanationStyle,
		treatment.RecommendationFraming,
		treatment.WorkspaceLayout,
		treatment.FeedbackPresentation,
	}
	for _, value := range values {
		if len(strings.TrimSpace(value)) > 200 {
			return errors.New("presentation treatment values cannot exceed 200 characters")
		}
	}
	return nil
}

func (s Service) PublishLearningStudy(study LearningStudy) (LearningStudy, error) {
	if err := study.Prepare(s.now()); err != nil {
		return LearningStudy{}, err
	}
	if err := s.Store.PublishLearningStudy(study); err != nil {
		return LearningStudy{}, err
	}
	return study, nil
}

func (s Service) AssignLearningStudy(learnerID, studyID ID, request StudyAssignmentRequest) (StudyParticipation, error) {
	version := strings.TrimSpace(request.Version)
	if learnerID == "" || studyID == "" || version == "" {
		return StudyParticipation{}, errors.New("learner, study, and version are required")
	}
	study, err := s.Store.LearningStudy(studyID, version)
	if err != nil {
		return StudyParticipation{}, err
	}
	if existing, existingErr := s.Store.StudyAssignment(learnerID, studyID, version); existingErr == nil {
		if !existing.WithdrawnAt.IsZero() {
			return StudyParticipation{}, errors.New("learner previously withdrew from this immutable study version")
		}
		return participationFor(study, existing)
	}
	if !request.Consent {
		return StudyParticipation{}, errors.New("explicit learner consent is required")
	}
	assignments, err := s.Store.AssignmentsForStudy(study.ID, study.Version)
	if err != nil {
		return StudyParticipation{}, err
	}
	if len(assignments) >= study.MaximumSampleSize {
		return StudyParticipation{}, errors.New("study reached its preregistered maximum sample size")
	}
	if _, err := s.Store.Learner(learnerID); err != nil {
		return StudyParticipation{}, err
	}
	now := s.now()
	if now.Before(study.StartsAt) || !now.Before(study.EndsAt) {
		return StudyParticipation{}, errors.New("study is outside its preregistered assignment window")
	}
	variant := deterministicStudyVariant(study, learnerID)
	assignment := StudyAssignment{
		StudyID: study.ID, StudyVersion: study.Version, LearnerID: learnerID,
		VariantID: variant.ID, AssignedAt: now,
	}
	event, err := NewEvent(EventStudyAssigned, learnerID, "", "", "", StudyAssignedPayload{
		Assignment: assignment, MaximumSampleSize: study.MaximumSampleSize,
	})
	if err != nil {
		return StudyParticipation{}, err
	}
	event.At = now
	if err := s.Store.AppendEvent(event); err != nil {
		return StudyParticipation{}, err
	}
	return StudyParticipation{Assignment: assignment, Treatment: variant.Treatment}, nil
}

func (s Service) WithdrawLearningStudy(learnerID, studyID ID, version string) (StudyAssignment, error) {
	version = strings.TrimSpace(version)
	assignment, err := s.Store.StudyAssignment(learnerID, studyID, version)
	if err != nil {
		return StudyAssignment{}, err
	}
	if !assignment.WithdrawnAt.IsZero() {
		return assignment, nil
	}
	now := s.now()
	event, err := NewEvent(EventStudyWithdrawn, learnerID, "", "", "", StudyWithdrawnPayload{
		StudyID: studyID, StudyVersion: version,
	})
	if err != nil {
		return StudyAssignment{}, err
	}
	event.At = now
	if err := s.Store.AppendEvent(event); err != nil {
		return StudyAssignment{}, err
	}
	return s.Store.StudyAssignment(learnerID, studyID, version)
}

func (s Service) LearningStudyParticipations(learnerID ID) ([]StudyParticipation, error) {
	assignments, err := s.Store.StudyAssignments(learnerID)
	if err != nil {
		return nil, err
	}
	result := make([]StudyParticipation, 0, len(assignments))
	for _, assignment := range assignments {
		study, err := s.Store.LearningStudy(assignment.StudyID, assignment.StudyVersion)
		if err != nil {
			return nil, err
		}
		participation, err := participationFor(study, assignment)
		if err != nil {
			return nil, err
		}
		result = append(result, participation)
	}
	return result, nil
}

func deterministicStudyVariant(study LearningStudy, learnerID ID) StudyVariant {
	digest := sha256.Sum256([]byte(study.AllocationSalt + "\x00" + string(study.ID) + "\x00" + study.Version + "\x00" + string(learnerID)))
	totalWeight := 0
	for _, variant := range study.Variants {
		totalWeight += variant.Weight
	}
	bucket := int(binary.BigEndian.Uint64(digest[:8]) % uint64(totalWeight))
	for _, variant := range study.Variants {
		if bucket < variant.Weight {
			return variant
		}
		bucket -= variant.Weight
	}
	return study.Variants[len(study.Variants)-1]
}

func participationFor(study LearningStudy, assignment StudyAssignment) (StudyParticipation, error) {
	for _, variant := range study.Variants {
		if variant.ID == assignment.VariantID {
			return StudyParticipation{Assignment: assignment, Treatment: variant.Treatment}, nil
		}
	}
	return StudyParticipation{}, fmt.Errorf("study assignment names unknown variant %q", assignment.VariantID)
}
