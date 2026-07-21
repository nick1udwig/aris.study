package arisstudy

import (
	"context"
	"testing"
	"time"
)

func TestAssessorCalibrationDisagreementAndAdjudicationAreDurable(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	assessor := &stubActivityAssessor{score: .9}
	service.ActivityAssessor = assessor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	rubric := StructuredRubric{
		ID: "calibration-rubric", Version: "v1", Title: "Calibration rubric",
		Criteria: []RubricCriterion{{
			ID: "analysis", Title: "Analysis", Description: "Makes a warranted claim", Weight: 1,
			Capability: reference, CapabilityCriterionID: "correctness",
			Levels: []RubricLevel{{Score: 0, Description: "No warrant"}, {Score: 1, Description: "Warranted"}},
		}},
	}
	calibration, err := service.PublishCalibrationCase(AssessmentCalibrationCase{
		ID: "calibration-1", Title: "Known strong response", ActivityID: "source-analysis",
		ActivityVersion: "v1", ActivityKind: ActivitySourceResponse,
		Artifact: ArtifactRevision{Body: "The claim is connected to a specific reason."}, Rubric: rubric,
		Expectations: []CalibrationExpectation{{CriterionID: "analysis", Minimum: .85, Maximum: .95}},
	})
	if err != nil {
		t.Fatalf("PublishCalibrationCase() error = %v", err)
	}
	run, err := service.RunCalibrationCase(context.Background(), calibration.ID)
	if err != nil || !run.Passed || run.MeanAbsoluteError != 0 {
		t.Fatalf("RunCalibrationCase() = %+v, %v", run, err)
	}
	summary, err := service.CalibrationSummary("stub-blind-assessor")
	if err != nil || summary.Runs != 1 || summary.Passed != 1 || summary.PassRate != 1 {
		t.Fatalf("CalibrationSummary() = %+v, %v", summary, err)
	}

	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "adjudication-activity", Version: "v1", Kind: ActivitySourceResponse,
		Title: "Adjudication activity", CourseID: "tmaw", ReleaseID: "tmaw@test",
		NodeID: "active-learning", CapabilityTargets: []CapabilityRef{reference}, EstimatedMinutes: 5,
		Stages: []ActivityStage{{
			ID: "response", Kind: StageAttempt, Title: "Response", RequiresArtifact: true,
			Independent: true, Novelty: NoveltyAcquisition, EvidenceContext: EvidenceContextAuthentic, Required: true,
		}},
		Support: SupportPolicy{MaxAssistanceLevel: 1}, Rubric: &rubric,
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: definition.ID, ActivityVersion: definition.Version})
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := service.CreateArtifact("learner", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "response", Title: "Response", StageID: "response",
		Body: "The response gives a reason for its claim.",
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
		StageID: "response", ArtifactRevisionID: artifact.Artifact.CurrentRevisionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.QueueAssessment("learner", QueueAssessmentRequest{
		AttemptID: attempt.ID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID, Kind: "blind_primary",
	})
	if err != nil {
		t.Fatal(err)
	}
	first, _, err = service.RunNextAssessment(context.Background(), "worker-a")
	if err != nil || first.Status != AssessmentCompleted {
		t.Fatalf("first assessment = %+v, %v", first, err)
	}
	assessor.score = .5
	second, err := service.QueueAssessment("learner", QueueAssessmentRequest{
		AttemptID: attempt.ID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID, Kind: "blind_secondary",
	})
	if err != nil {
		t.Fatal(err)
	}
	second, _, err = service.RunNextAssessment(context.Background(), "worker-b")
	if err != nil || second.Status != AssessmentReview || second.Result == nil || !second.Result.Ambiguous {
		t.Fatalf("disagreement assessment = %+v, %v", second, err)
	}
	adjudicated, err := service.AdjudicateAssessment(second.ID, AssessmentAdjudicationRequest{
		Rationale: "Two independent scores diverged; the artifact meets the anchored upper level.",
		Result: AssessmentResult{
			OverallScore: .9, Confidence: .98, Summary: "Adjudicated against the anchor.",
			Criteria: []CriterionAssessment{{CriterionID: "analysis", Outcome: EvidenceSatisfactory,
				Score: .9, Confidence: .98, Feedback: "The reason warrants the claim."}},
		},
	}, "educator-1")
	if err != nil || adjudicated.Status != AssessmentCompleted || adjudicated.Result == nil ||
		adjudicated.Result.Assessor != "adjudicator:educator-1" {
		t.Fatalf("AdjudicateAssessment() = %+v, %v", adjudicated, err)
	}
	observations, err := service.Evidence("learner", EvidenceFilter{ActivityID: definition.ID})
	if err != nil || len(observations) != 3 {
		t.Fatalf("adjudicated evidence = %+v, %v", observations, err)
	}
	eligible := 0
	for _, observation := range observations {
		if observation.Eligible {
			eligible++
		}
	}
	if eligible != 2 {
		t.Fatalf("eligible observations = %d, want primary plus adjudication; all=%+v", eligible, observations)
	}
}
