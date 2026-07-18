package aristutor

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

const adjudicationPolicyVersion = "assessment-adjudication-v1"

type CalibrationExpectation struct {
	CriterionID ID      `json:"criterion_id"`
	Minimum     float64 `json:"minimum"`
	Maximum     float64 `json:"maximum"`
}

type AssessmentCalibrationCase struct {
	ID              ID                       `json:"id"`
	Title           string                   `json:"title"`
	ActivityID      ID                       `json:"activity_id"`
	ActivityVersion string                   `json:"activity_version"`
	ActivityKind    ActivityKind             `json:"activity_kind"`
	Artifact        ArtifactRevision         `json:"artifact"`
	SourcePacketID  ID                       `json:"source_packet_id,omitempty"`
	Rubric          StructuredRubric         `json:"rubric"`
	Expectations    []CalibrationExpectation `json:"expectations"`
	CreatedAt       time.Time                `json:"created_at"`
}

type AssessmentCalibrationRun struct {
	ID                ID               `json:"id"`
	CaseID            ID               `json:"case_id"`
	Assessor          string           `json:"assessor"`
	Result            AssessmentResult `json:"result"`
	MeanAbsoluteError float64          `json:"mean_absolute_error"`
	Passed            bool             `json:"passed"`
	CreatedAt         time.Time        `json:"created_at"`
}

type AssessorCalibrationSummary struct {
	Assessor          string    `json:"assessor"`
	Runs              int       `json:"runs"`
	Passed            int       `json:"passed"`
	PassRate          float64   `json:"pass_rate"`
	MeanAbsoluteError float64   `json:"mean_absolute_error"`
	LastRunAt         time.Time `json:"last_run_at,omitempty"`
}

type AssessmentAdjudicationRequest struct {
	Result    AssessmentResult `json:"result"`
	Rationale string           `json:"rationale"`
}

type AssessmentAdjudication struct {
	ID             ID                `json:"id"`
	JobID          ID                `json:"job_id"`
	LearnerID      ID                `json:"learner_id"`
	AdjudicatorID  ID                `json:"adjudicator_id"`
	Rationale      string            `json:"rationale"`
	OriginalResult *AssessmentResult `json:"original_result,omitempty"`
	FinalResult    AssessmentResult  `json:"final_result"`
	CreatedAt      time.Time         `json:"created_at"`
}

func (calibration *AssessmentCalibrationCase) Prepare(at time.Time) error {
	if calibration.ID == "" || strings.TrimSpace(calibration.Title) == "" ||
		calibration.ActivityID == "" || strings.TrimSpace(calibration.ActivityVersion) == "" {
		return errors.New("calibration id, title, activity_id, and activity_version are required")
	}
	if strings.TrimSpace(calibration.Artifact.Body) == "" {
		return errors.New("calibration artifact body is required")
	}
	if calibration.Artifact.ID == "" {
		calibration.Artifact.ID = ID("calibration-artifact:" + string(calibration.ID))
	}
	calibration.Artifact.ContentHash = textDigest(calibration.Artifact.Body)
	calibration.Artifact.CreatedAt = at
	if err := calibration.Rubric.Validate(); err != nil {
		return err
	}
	if len(calibration.Expectations) != len(calibration.Rubric.Criteria) {
		return errors.New("calibration requires one expectation per rubric criterion")
	}
	wanted := map[ID]bool{}
	for _, criterion := range calibration.Rubric.Criteria {
		wanted[criterion.ID] = true
	}
	seen := map[ID]bool{}
	for _, expectation := range calibration.Expectations {
		if !wanted[expectation.CriterionID] || seen[expectation.CriterionID] ||
			expectation.Minimum < 0 || expectation.Maximum > 1 || expectation.Minimum > expectation.Maximum {
			return fmt.Errorf("invalid calibration expectation for criterion %q", expectation.CriterionID)
		}
		seen[expectation.CriterionID] = true
	}
	calibration.CreatedAt = at
	return nil
}

func (s Service) PublishCalibrationCase(calibration AssessmentCalibrationCase) (AssessmentCalibrationCase, error) {
	if err := calibration.Prepare(s.now()); err != nil {
		return AssessmentCalibrationCase{}, err
	}
	if calibration.SourcePacketID != "" {
		if _, err := s.LearnerSourcePacket(calibration.SourcePacketID); err != nil {
			return AssessmentCalibrationCase{}, err
		}
	}
	if err := s.Store.PublishCalibrationCase(calibration); err != nil {
		return AssessmentCalibrationCase{}, err
	}
	return calibration, nil
}

func (s Service) RunCalibrationCase(ctx context.Context, caseID ID) (AssessmentCalibrationRun, error) {
	if s.ActivityAssessor == nil {
		return AssessmentCalibrationRun{}, errors.New("activity assessor is not configured")
	}
	calibration, err := s.Store.CalibrationCase(caseID)
	if err != nil {
		return AssessmentCalibrationRun{}, err
	}
	definition := ActivityDefinition{ID: calibration.ActivityID, Version: calibration.ActivityVersion, Kind: calibration.ActivityKind, Title: calibration.Title}
	request := newBlindAssessmentRequest(definition, calibration.Artifact, calibration.Rubric)
	if calibration.SourcePacketID != "" {
		packet, packetErr := s.LearnerSourcePacket(calibration.SourcePacketID)
		if packetErr != nil {
			return AssessmentCalibrationRun{}, packetErr
		}
		request.SourcePacket = &packet
	}
	result, err := s.ActivityAssessor.Assess(ctx, request)
	if err != nil {
		return AssessmentCalibrationRun{}, err
	}
	if strings.TrimSpace(result.PolicyVersion) == "" {
		result.PolicyVersion = blindAssessmentPolicyVersion
	}
	if err := validateAssessmentResult(calibration.Rubric, result); err != nil {
		return AssessmentCalibrationRun{}, err
	}
	if err := s.validateAssessmentCitations(result, request.SourcePacket); err != nil {
		return AssessmentCalibrationRun{}, err
	}
	errorByCriterion := map[ID]float64{}
	for _, expectation := range calibration.Expectations {
		errorByCriterion[expectation.CriterionID] = 1
		for _, judgment := range result.Criteria {
			if judgment.CriterionID != expectation.CriterionID {
				continue
			}
			distance := 0.0
			if judgment.Score < expectation.Minimum {
				distance = expectation.Minimum - judgment.Score
			} else if judgment.Score > expectation.Maximum {
				distance = judgment.Score - expectation.Maximum
			}
			errorByCriterion[expectation.CriterionID] = distance
		}
	}
	total := 0.0
	for _, value := range errorByCriterion {
		total += value
	}
	meanError := total / float64(len(errorByCriterion))
	run := AssessmentCalibrationRun{
		ID: nextWorkspaceID("calibration"), CaseID: calibration.ID, Assessor: result.Assessor,
		Result: result, MeanAbsoluteError: meanError,
		Passed:    !result.Abstained && !result.Ambiguous && result.Confidence >= .7 && meanError <= .1,
		CreatedAt: s.now(),
	}
	if err := s.Store.RecordCalibrationRun(run); err != nil {
		return AssessmentCalibrationRun{}, err
	}
	return run, nil
}

func (s Service) CalibrationSummary(assessor string) (AssessorCalibrationSummary, error) {
	runs, err := s.Store.CalibrationRuns(strings.TrimSpace(assessor))
	if err != nil {
		return AssessorCalibrationSummary{}, err
	}
	summary := AssessorCalibrationSummary{Assessor: strings.TrimSpace(assessor), Runs: len(runs)}
	for _, run := range runs {
		if summary.Assessor == "" {
			summary.Assessor = run.Assessor
		}
		if run.Passed {
			summary.Passed++
		}
		summary.MeanAbsoluteError += run.MeanAbsoluteError
		if run.CreatedAt.After(summary.LastRunAt) {
			summary.LastRunAt = run.CreatedAt
		}
	}
	if summary.Runs > 0 {
		summary.PassRate = float64(summary.Passed) / float64(summary.Runs)
		summary.MeanAbsoluteError /= float64(summary.Runs)
	}
	return summary, nil
}

func (s Service) AdjudicateAssessment(jobID ID, request AssessmentAdjudicationRequest, actor ID) (AssessmentJob, error) {
	if actor == "" || strings.TrimSpace(request.Rationale) == "" {
		return AssessmentJob{}, errors.New("adjudicator and rationale are required")
	}
	job, err := s.Store.AssessmentJob(jobID)
	if err != nil {
		return AssessmentJob{}, err
	}
	if job.Status != AssessmentReview && job.Status != AssessmentFailed {
		return AssessmentJob{}, errors.New("only needs-review or failed assessments can be adjudicated")
	}
	result := request.Result
	result.Assessor = "adjudicator:" + string(actor)
	result.PolicyVersion = adjudicationPolicyVersion
	result.Ambiguous = false
	result.Abstained = false
	if err := validateAssessmentResult(job.Rubric, result); err != nil {
		return AssessmentJob{}, err
	}
	attempt, err := s.Store.ActivityAttempt(job.AttemptID)
	if err != nil {
		return AssessmentJob{}, err
	}
	revision, err := s.Store.ArtifactRevision(job.ArtifactRevisionID)
	if err != nil {
		return AssessmentJob{}, err
	}
	var packet *SourcePacketView
	if attempt.SourcePacketID != "" {
		view, packetErr := s.LearnerSourcePacket(attempt.SourcePacketID)
		if packetErr != nil {
			return AssessmentJob{}, packetErr
		}
		packet = &view
	}
	if err := s.validateAssessmentCitations(result, packet); err != nil {
		return AssessmentJob{}, err
	}
	evidence, err := s.assessmentEvidence(attempt, job, revision, result)
	if err != nil {
		return AssessmentJob{}, err
	}
	adjudication := AssessmentAdjudication{
		ID: nextWorkspaceID("adjudication"), JobID: job.ID, LearnerID: job.LearnerID,
		AdjudicatorID: actor, Rationale: strings.TrimSpace(request.Rationale),
		OriginalResult: job.Result, FinalResult: result, CreatedAt: s.now(),
	}
	event, err := NewEvent(EventAssessmentAdjudicated, job.LearnerID, attempt.CourseID,
		attempt.SessionID, attempt.Definition.NodeID,
		AssessmentAdjudicatedPayload{Adjudication: adjudication, Evidence: evidence})
	if err != nil {
		return AssessmentJob{}, err
	}
	event.At = adjudication.CreatedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return AssessmentJob{}, err
	}
	return s.Store.AssessmentJob(job.ID)
}
