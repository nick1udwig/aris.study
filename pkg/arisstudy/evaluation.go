package arisstudy

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
)

const (
	assessmentEvaluationPolicyVersion = "assessor-evaluation-v1"
	minimumAssessorCalibrationCases   = 20
	minimumAssessorPassRate           = .95
	maximumAssessorMeanAbsoluteError  = .07
)

type GateStatus string

const (
	GatePass         GateStatus = "pass"
	GateFail         GateStatus = "fail"
	GateInsufficient GateStatus = "insufficient_evidence"
)

type AssessmentEvaluationReport struct {
	PolicyVersion     string     `json:"policy_version"`
	Assessor          string     `json:"assessor"`
	PublishedCases    int        `json:"published_cases"`
	CoveredCases      int        `json:"covered_cases"`
	PassedCases       int        `json:"passed_cases"`
	PassRate          float64    `json:"pass_rate"`
	MeanAbsoluteError float64    `json:"mean_absolute_error"`
	FailedCaseIDs     []ID       `json:"failed_case_ids,omitempty"`
	Status            GateStatus `json:"status"`
	EvaluatedAt       time.Time  `json:"evaluated_at"`
}

type AssessmentEvaluationCaseResult struct {
	CaseID ID                        `json:"case_id"`
	Run    *AssessmentCalibrationRun `json:"run,omitempty"`
	Error  string                    `json:"error,omitempty"`
}

type AssessmentEvaluationSuite struct {
	PolicyVersion   string                           `json:"policy_version"`
	Cases           []AssessmentEvaluationCaseResult `json:"cases"`
	ExecutionErrors int                              `json:"execution_errors"`
	Report          AssessmentEvaluationReport       `json:"report"`
	StartedAt       time.Time                        `json:"started_at"`
	CompletedAt     time.Time                        `json:"completed_at"`
}

// RunAssessmentEvaluationSuite evaluates each immutable case exactly once in
// this suite. Persisted historical runs remain useful for audits, but cannot
// be repeated to inflate case coverage.
func (s Service) RunAssessmentEvaluationSuite(ctx context.Context) (AssessmentEvaluationSuite, error) {
	if s.ActivityAssessor == nil {
		return AssessmentEvaluationSuite{}, errors.New("activity assessor is not configured")
	}
	cases, err := s.Store.CalibrationCases()
	if err != nil {
		return AssessmentEvaluationSuite{}, err
	}
	suite := AssessmentEvaluationSuite{PolicyVersion: assessmentEvaluationPolicyVersion, StartedAt: s.now()}
	var runs []AssessmentCalibrationRun
	assessor := ""
	for _, calibration := range cases {
		if err := ctx.Err(); err != nil {
			return AssessmentEvaluationSuite{}, err
		}
		run, runErr := s.RunCalibrationCase(ctx, calibration.ID)
		caseResult := AssessmentEvaluationCaseResult{CaseID: calibration.ID}
		if runErr != nil {
			caseResult.Error = runErr.Error()
			suite.ExecutionErrors++
		} else {
			caseResult.Run = &run
			runs = append(runs, run)
			if assessor == "" {
				assessor = run.Assessor
			}
		}
		suite.Cases = append(suite.Cases, caseResult)
	}
	suite.CompletedAt = s.now()
	suite.Report = evaluateAssessmentCalibration(cases, runs, assessor, suite.CompletedAt)
	if suite.ExecutionErrors > 0 {
		suite.Report.Status = GateFail
	}
	return suite, nil
}

// AssessmentEvaluation uses only the latest run for each published case, so
// repeatedly running a favorable case cannot manufacture coverage.
func (s Service) AssessmentEvaluation(assessor string) (AssessmentEvaluationReport, error) {
	assessor = strings.TrimSpace(assessor)
	if assessor == "" {
		return AssessmentEvaluationReport{}, errors.New("assessor is required")
	}
	cases, err := s.Store.CalibrationCases()
	if err != nil {
		return AssessmentEvaluationReport{}, err
	}
	runs, err := s.Store.CalibrationRuns(assessor)
	if err != nil {
		return AssessmentEvaluationReport{}, err
	}
	caseIDs := make(map[ID]bool, len(cases))
	for _, calibration := range cases {
		caseIDs[calibration.ID] = true
	}
	latest := map[ID]AssessmentCalibrationRun{}
	for _, run := range runs {
		if !caseIDs[run.CaseID] {
			continue
		}
		current, ok := latest[run.CaseID]
		if !ok || run.CreatedAt.After(current.CreatedAt) ||
			(run.CreatedAt.Equal(current.CreatedAt) && run.ID > current.ID) {
			latest[run.CaseID] = run
		}
	}
	selected := make([]AssessmentCalibrationRun, 0, len(latest))
	for _, run := range latest {
		selected = append(selected, run)
	}
	return evaluateAssessmentCalibration(cases, selected, assessor, s.now()), nil
}

func evaluateAssessmentCalibration(cases []AssessmentCalibrationCase, runs []AssessmentCalibrationRun, assessor string, at time.Time) AssessmentEvaluationReport {
	report := AssessmentEvaluationReport{
		PolicyVersion: assessmentEvaluationPolicyVersion, Assessor: assessor,
		PublishedCases: len(cases), EvaluatedAt: at, Status: GateInsufficient,
	}
	caseIDs := make(map[ID]bool, len(cases))
	for _, calibration := range cases {
		caseIDs[calibration.ID] = true
	}
	seen := map[ID]bool{}
	for _, run := range runs {
		if !caseIDs[run.CaseID] || seen[run.CaseID] {
			continue
		}
		seen[run.CaseID] = true
		report.CoveredCases++
		report.MeanAbsoluteError += run.MeanAbsoluteError
		if run.Assessor != assessor {
			report.FailedCaseIDs = append(report.FailedCaseIDs, run.CaseID)
			continue
		}
		if run.Passed {
			report.PassedCases++
		} else {
			report.FailedCaseIDs = append(report.FailedCaseIDs, run.CaseID)
		}
	}
	if report.CoveredCases > 0 {
		report.PassRate = float64(report.PassedCases) / float64(report.CoveredCases)
		report.MeanAbsoluteError /= float64(report.CoveredCases)
	}
	sort.Slice(report.FailedCaseIDs, func(i, j int) bool { return report.FailedCaseIDs[i] < report.FailedCaseIDs[j] })
	if report.PublishedCases >= minimumAssessorCalibrationCases && report.CoveredCases == report.PublishedCases {
		report.Status = GatePass
		if report.PassRate < minimumAssessorPassRate || report.MeanAbsoluteError > maximumAssessorMeanAbsoluteError {
			report.Status = GateFail
		}
	}
	return report
}
