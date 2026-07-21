package arisstudy

import (
	"testing"
	"time"
)

func TestAssessmentEvaluationRequiresDistinctCaseCoverage(t *testing.T) {
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	cases := make([]AssessmentCalibrationCase, 20)
	runs := make([]AssessmentCalibrationRun, 0, 21)
	for index := range cases {
		caseID := ID("case-" + string(rune('a'+index)))
		cases[index].ID = caseID
		runs = append(runs, AssessmentCalibrationRun{
			ID: ID("run-" + string(rune('a'+index))), CaseID: caseID,
			Assessor: "assessor-v1", Passed: true, MeanAbsoluteError: .02,
		})
	}
	// Repeating a favorable case must not make coverage exceed the number of
	// immutable cases or alter the denominator.
	runs = append(runs, AssessmentCalibrationRun{ID: "duplicate", CaseID: cases[0].ID, Assessor: "assessor-v1", Passed: true})
	report := evaluateAssessmentCalibration(cases, runs, "assessor-v1", now)
	if report.Status != GatePass || report.CoveredCases != 20 || report.PassedCases != 20 || report.PassRate != 1 {
		t.Fatalf("evaluation report = %+v", report)
	}
	runs[0].Passed = false
	runs[0].MeanAbsoluteError = .4
	runs[1].Passed = false
	report = evaluateAssessmentCalibration(cases, runs, "assessor-v1", now)
	if report.Status != GateFail || len(report.FailedCaseIDs) != 2 {
		t.Fatalf("failed evaluation report = %+v", report)
	}
}

func TestLaunchReadinessSeparatesPilotAndBroadEvidence(t *testing.T) {
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	evaluation := AssessmentEvaluationReport{
		PolicyVersion: assessmentEvaluationPolicyVersion, Assessor: "assessor-v1",
		PublishedCases: 20, CoveredCases: 20, PassedCases: 20, PassRate: 1,
		MeanAbsoluteError: .02, Status: GatePass,
	}
	verification := VerificationAttestation{
		CommitSHA: "abcdef123456", UnitTestsPassed: true, VetPassed: true,
		GraphSchemaVerified: true, CatalogVerified: true,
		TrajectoryScenarios: 9, TrajectoryPassed: 9, BrowserScenarios: 5, BrowserPassed: 5,
	}
	operations := AssessmentOperationsSummary{Total: 500, Completed: 490, Failed: 5, NeedsReview: 5, Terminal: 500, FailureRate: .01, NeedsReviewRate: .01}
	pilot := evaluateLaunchReadiness(LaunchReadinessRequest{Tier: LaunchPilot, Verification: verification}, evaluation, AssessmentOperationsSummary{}, nil, now)
	if pilot.Status != GatePass || len(pilot.Checks) != 4 {
		t.Fatalf("pilot readiness = %+v", pilot)
	}
	noninferior, effect := true, -.01
	study := &LearningStudyResult{
		StudyID: "retention", StudyVersion: "v1", Status: StudyAnalysisReady,
		SampleSize: 200, MinimumSampleSize: 200, TreatmentEffect: &effect, Noninferior: &noninferior,
	}
	broad := evaluateLaunchReadiness(LaunchReadinessRequest{Tier: LaunchBroad, Verification: verification}, evaluation, operations, study, now)
	if broad.Status != GatePass || len(broad.Checks) != 7 {
		t.Fatalf("broad readiness = %+v", broad)
	}
	operations.Terminal = 40
	broad = evaluateLaunchReadiness(LaunchReadinessRequest{Tier: LaunchBroad, Verification: verification}, evaluation, operations, nil, now)
	if broad.Status != GateInsufficient {
		t.Fatalf("underpowered broad readiness = %+v", broad)
	}
	verification.GraphSchemaVerified = false
	pilot = evaluateLaunchReadiness(LaunchReadinessRequest{Tier: LaunchPilot, Verification: verification}, evaluation, AssessmentOperationsSummary{}, nil, now)
	if pilot.Status != GateFail {
		t.Fatalf("missing graph-schema verification did not block pilot: %+v", pilot)
	}
	verification.GraphSchemaVerified = true
	verification.BrowserPassed = 4
	pilot = evaluateLaunchReadiness(LaunchReadinessRequest{Tier: LaunchPilot, Verification: verification}, evaluation, AssessmentOperationsSummary{}, nil, now)
	if pilot.Status != GateFail {
		t.Fatalf("failing browser suite did not block pilot: %+v", pilot)
	}
}
