package arisstudy

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type stubStudioGuide struct {
	requests []StudioGuideRequest
}

func (guide *stubStudioGuide) Guide(_ context.Context, request StudioGuideRequest) (StudioGuideResponse, error) {
	guide.requests = append(guide.requests, request)
	return StudioGuideResponse{
		Mode: request.Mode, Questions: []string{"Which claim does your evidence warrant?"},
		Observations: []string{"The draft names evidence but does not yet connect it to the claim."},
		NextMove:     "Add one sentence that states the warrant in your own words.", Confidence: .9,
	}, nil
}

type stubActivityAssessor struct {
	requests []BlindAssessmentRequest
	score    float64
}

func (assessor *stubActivityAssessor) Assess(_ context.Context, request BlindAssessmentRequest) (AssessmentResult, error) {
	assessor.requests = append(assessor.requests, request)
	score := assessor.score
	if score == 0 {
		score = .85
	}
	return AssessmentResult{
		OverallScore: score, Confidence: .92, Summary: "The artifact makes and warrants a specific claim.",
		Criteria: []CriterionAssessment{{
			CriterionID: "analysis", Outcome: EvidenceSatisfactory, Score: score,
			Confidence: .92, Feedback: "The warrant connects the cited detail to the claim.",
		}},
		Assessor: "stub-blind-assessor", PolicyVersion: blindAssessmentPolicyVersion,
	}, nil
}

func TestStudioRunsBoundedCoachRevisionCriticBlindAssessmentAndDelayedTransfer(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	guide := &stubStudioGuide{}
	assessor := &stubActivityAssessor{}
	service.StudioGuide = guide
	service.ActivityAssessor = assessor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	rubric := StructuredRubric{
		ID: "studio-rubric", Version: "v1", Title: "Argument rubric",
		Criteria: []RubricCriterion{{
			ID: "analysis", Title: "Analysis", Description: "Makes a warranted claim", Weight: 1,
			Capability: reference, CapabilityCriterionID: "correctness",
			Levels: []RubricLevel{{Score: 0, Description: "No warrant"}, {Score: 1, Description: "Specific warrant"}},
		}},
	}
	definition := NewStudioActivity("argument-studio", "v1", "Argument studio", "Develop and test a warranted claim.", []CapabilityRef{reference}, "", rubric)
	definition.CourseID = "tmaw"
	definition.ReleaseID = "tmaw@test"
	definition.NodeID = "active-learning"
	for index, id := range []ID{"initial-attempt", "guided-coach", "authored-revision", "criterion-critic", "sealed-assessment", "delayed-transfer"} {
		definition.Stages[index].ID = id
	}
	initialStageID := definition.Stages[0].ID
	revisionStageID := definition.Stages[2].ID
	assessmentStageID := definition.Stages[4].ID
	transferStageID := definition.Stages[5].ID
	definition, err := service.PublishActivityDefinition(definition)
	if err != nil {
		t.Fatalf("PublishActivityDefinition() error = %v", err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: definition.ID, ActivityVersion: definition.Version})
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := service.CreateArtifact("learner", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "argument", Title: "Argument", StageID: initialStageID,
		Body: "Close-book retrieval creates effort, and effort can strengthen memory.",
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
		StageID: initialStageID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID,
	})
	if err != nil || attempt.CurrentStageIndex != 1 {
		t.Fatalf("initial stage = %+v, %v", attempt, err)
	}
	coached, err := service.RunStudioIntervention(context.Background(), "learner", attempt.ID, StudioInterventionRequest{})
	if err != nil || coached.Attempt.CurrentStageIndex != 2 || len(coached.Dialogue.Turns) != 2 {
		t.Fatalf("coach intervention = %+v, %v", coached, err)
	}
	artifact, err = service.ReviseArtifact("learner", artifact.Artifact.ID, ReviseArtifactRequest{
		ParentRevisionID: artifact.Artifact.CurrentRevisionID, StageID: revisionStageID,
		Body: "Close-book retrieval strengthens memory when effortful recall successfully reconstructs the idea.",
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
		StageID: revisionStageID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	critic, err := service.RunStudioIntervention(context.Background(), "learner", attempt.ID, StudioInterventionRequest{})
	if err != nil || critic.Attempt.CurrentStageIndex != 4 || len(guide.requests) != 2 || guide.requests[1].Mode != "critic" {
		t.Fatalf("critic intervention = %+v, guide=%+v, error=%v", critic, guide.requests, err)
	}
	if _, err := service.QueueAssessment("learner", QueueAssessmentRequest{
		AttemptID: attempt.ID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID, Kind: "formative",
	}); err == nil || !strings.Contains(err.Error(), `requires assessment kind "blind"`) {
		t.Fatalf("learner-selected formative assessment bypass error = %v", err)
	}
	blindJob, err := service.QueueAssessment("learner", QueueAssessmentRequest{
		AttemptID: attempt.ID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if blindJob.Kind != assessmentKindStudioBlind || blindJob.StageID != assessmentStageID {
		t.Fatalf("server-derived blind assessment target = %+v", blindJob)
	}
	blindJob, handled, err := service.RunNextAssessment(context.Background(), "worker")
	if err != nil || !handled || blindJob.Status != AssessmentCompleted {
		t.Fatalf("blind assessment = %+v, %t, %v", blindJob, handled, err)
	}
	if learnerJob := (httpAPI{service: service}).learnerFacingAssessment(blindJob); learnerJob.Result != nil || !learnerJob.FeedbackWithheld {
		t.Fatalf("blind feedback was not sealed before transfer: %+v", learnerJob)
	}
	if len(assessor.requests) != 1 {
		t.Fatalf("assessor requests = %+v", assessor.requests)
	}
	blindJSON, _ := json.Marshal(assessor.requests[0])
	for _, forbidden := range []string{"learner_id", "dialogue", "coaching", "mastery", "prior_score"} {
		if strings.Contains(string(blindJSON), forbidden) {
			t.Fatalf("blind request leaked %q: %s", forbidden, blindJSON)
		}
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
		StageID: assessmentStageID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID,
	})
	if err != nil || attempt.CurrentStageIndex != 5 {
		t.Fatalf("blind stage = %+v, %v", attempt, err)
	}
	if attempt.StageAvailableAt.Sub(now) != 72*time.Hour {
		t.Fatalf("transfer available_at = %s, want %s", attempt.StageAvailableAt, now.Add(72*time.Hour))
	}
	_, err = service.ReviseArtifact("learner", artifact.Artifact.ID, ReviseArtifactRequest{
		ParentRevisionID: artifact.Artifact.CurrentRevisionID, StageID: transferStageID, Body: "An early transfer answer.",
	})
	if err == nil || !strings.Contains(err.Error(), "delayed interval") {
		t.Fatalf("early transfer error = %v", err)
	}

	service.Clock = fixedTestClock{at: now.Add(73 * time.Hour)}
	artifact, err = service.ReviseArtifact("learner", artifact.Artifact.ID, ReviseArtifactRequest{
		ParentRevisionID: artifact.Artifact.CurrentRevisionID, StageID: transferStageID,
		Body: "A novel case benefits when effortful reconstruction succeeds without reopening the source.",
	})
	if err != nil {
		t.Fatalf("delayed transfer revision error = %v", err)
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
		StageID: transferStageID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID,
	})
	if err != nil || attempt.CurrentStageIndex != len(definition.Stages) {
		t.Fatalf("transfer stage = %+v, %v", attempt, err)
	}
	storedBlind, err := store.AssessmentJob(blindJob.ID)
	if err != nil {
		t.Fatal(err)
	}
	if learnerJob := (httpAPI{service: service}).learnerFacingAssessment(storedBlind); learnerJob.Result == nil || learnerJob.FeedbackWithheld {
		t.Fatalf("blind feedback did not release after transfer: %+v", learnerJob)
	}
	attempt, err = service.CompleteActivityAttempt("learner", attempt.ID)
	if err != nil || attempt.Status != AttemptCompleted {
		t.Fatalf("complete studio = %+v, %v", attempt, err)
	}
	jobs, err := service.AssessmentJobs("learner")
	if err != nil {
		t.Fatal(err)
	}
	var transferJob AssessmentJob
	for _, job := range jobs {
		if job.AttemptID == attempt.ID && job.StageID == transferStageID {
			transferJob = job
			break
		}
	}
	if transferJob.Status != AssessmentQueued || transferJob.Kind != assessmentKindStudioTransfer ||
		transferJob.ArtifactRevisionID != artifact.Artifact.CurrentRevisionID {
		t.Fatalf("atomically queued transfer assessment = %+v", transferJob)
	}
	transferJob, handled, err = service.RunNextAssessment(context.Background(), "worker")
	if err != nil || !handled || transferJob.Status != AssessmentCompleted {
		t.Fatalf("transfer assessment = %+v, %t, %v", transferJob, handled, err)
	}
	observations, err := service.Evidence("learner", EvidenceFilter{ActivityID: definition.ID})
	if err != nil || len(observations) != 2 {
		t.Fatalf("studio evidence = %+v, %v", observations, err)
	}
	var transfer EvidenceObservation
	for _, observation := range observations {
		if observation.Novelty == NoveltyTransfer {
			transfer = observation
		}
	}
	if !transfer.Independent || !transfer.Fresh || transfer.RetrievalDelayHours < 72 || !transfer.Eligible {
		t.Fatalf("transfer evidence = %+v", transfer)
	}
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	capability := profile.CapabilityState[reference.QualifiedID()]
	if !capability.IndependentlyConfirmed || !capability.Durable {
		t.Fatalf("delayed fresh Studio transfer did not project durable capability: %+v", capability)
	}
}

func TestStudioRejectsUnboundedGuidanceAndMalformedStageSequence(t *testing.T) {
	guidance := StudioGuideResponse{
		Questions: []string{"What is your claim?"}, NextMove: "Rewrite the whole answer as follows.",
		Confidence: .9, DirectAnswer: true,
	}
	if err := validateStudioGuidance(guidance); err == nil || !strings.Contains(err.Error(), "direct answer") {
		t.Fatalf("direct-answer guidance error = %v", err)
	}
	rubric := StructuredRubric{ID: "r", Version: "v1", Title: "R", Criteria: []RubricCriterion{{
		ID: "c", Title: "C", Description: "C", Weight: 1,
		Levels: []RubricLevel{{Score: 0, Description: "No"}, {Score: 1, Description: "Yes"}},
	}}}
	definition := NewStudioActivity("studio", "v1", "Studio", "", nil, "", rubric)
	definition.Stages[1].RequiresDialogue = false
	if err := definition.Validate(); err == nil || !strings.Contains(err.Error(), "coach and critic") {
		t.Fatalf("malformed studio error = %v", err)
	}
	unsealed := NewStudioActivity("unsealed", "v1", "Unsealed", "", nil, "", rubric)
	unsealed.Stages[4].WithholdFeedback = false
	if err := unsealed.Validate(); err == nil || !strings.Contains(err.Error(), "remain sealed") {
		t.Fatalf("unsealed studio error = %v", err)
	}
}
