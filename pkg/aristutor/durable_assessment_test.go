package aristutor

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestAssessmentLeaseIsReclaimedFencedRetriedAndEventuallyTerminal(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	job := queueDurableAssessmentFixture(t, service)
	first, ok, err := store.ClaimNextAssessmentJob("worker-one", now)
	if err != nil || !ok || first.ID != job.ID || first.AttemptCount != 1 ||
		first.LeaseExpiresAt.Sub(now) != assessmentJobLease {
		t.Fatalf("first claim = %+v, %t, %v", first, ok, err)
	}
	if _, ok, err := store.ClaimNextAssessmentJob("worker-two", now.Add(time.Minute)); err != nil || ok {
		t.Fatalf("live lease was double-claimed: ok=%t error=%v", ok, err)
	}
	secondAt := now.Add(assessmentJobLease + time.Second)
	second, ok, err := store.ClaimNextAssessmentJob("worker-two", secondAt)
	if err != nil || !ok || second.AttemptCount != 2 || second.WorkerID != "worker-two" {
		t.Fatalf("reclaimed claim = %+v, %t, %v", second, ok, err)
	}
	result := durableAssessmentResult()
	if _, err := service.completeClaimedAssessment(first, result, nil); err == nil || !strings.Contains(err.Error(), "was not updated") {
		t.Fatalf("stale worker was not fenced: %v", err)
	}
	stored, err := store.AssessmentJob(job.ID)
	if err != nil || stored.WorkerID != "worker-two" || stored.AttemptCount != 2 || stored.Status != AssessmentRunning {
		t.Fatalf("fenced job state = %+v, %v", stored, err)
	}

	service.Clock = fixedTestClock{at: secondAt}
	retried, err := service.retryClaimedAssessment(second, errors.New("temporary model outage"))
	if err != nil || retried.Status != AssessmentQueued || retried.AvailableAt.Sub(secondAt) != time.Minute {
		t.Fatalf("scheduled retry = %+v, %v", retried, err)
	}
	if _, ok, err := store.ClaimNextAssessmentJob("worker-three", secondAt.Add(59*time.Second)); err != nil || ok {
		t.Fatalf("retry claimed before available_at: ok=%t error=%v", ok, err)
	}
	thirdAt := secondAt.Add(time.Minute)
	third, ok, err := store.ClaimNextAssessmentJob("worker-three", thirdAt)
	if err != nil || !ok || third.AttemptCount != 3 {
		t.Fatalf("third claim = %+v, %t, %v", third, ok, err)
	}
	service.Clock = fixedTestClock{at: thirdAt}
	failed, err := service.retryClaimedAssessment(third, errors.New("persistent malformed output"))
	if err != nil || failed.Status != AssessmentFailed || !strings.Contains(failed.Error, "persistent") {
		t.Fatalf("terminal assessment failure = %+v, %v", failed, err)
	}
}

func TestWorkspaceDurationConsumesTheSharedWeeklyBudget(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 60, DefaultSessionMinutes: 20,
	}); err != nil {
		t.Fatal(err)
	}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "timed-workspace", Version: "v1", Kind: ActivityDialogue, Title: "Timed workspace",
		EstimatedMinutes: 10, Support: SupportPolicy{MaxAssistanceLevel: 0},
		Stages: []ActivityStage{{ID: "work", Kind: StageAttempt, Title: "Work", Required: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: definition.ID, ActivityVersion: definition.Version})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
		StageID: "work", Response: "A sustained learning session.", DurationMS: int64(61 * time.Minute / time.Millisecond),
	}); err != nil {
		t.Fatal(err)
	}
	plan, err := service.Today("learner", 20)
	if err != nil {
		t.Fatal(err)
	}
	if plan.RollingWeekUsedMinutes != 61 || plan.AvailableMinutes != 0 || !strings.Contains(plan.Explanation, "budget is used") {
		t.Fatalf("shared learning budget = %+v", plan)
	}
}

func queueDurableAssessmentFixture(t *testing.T, service Service) AssessmentJob {
	t.Helper()
	rubric := StructuredRubric{ID: "durable-rubric", Version: "v1", Title: "Durable rubric", Criteria: []RubricCriterion{{
		ID: "analysis", Title: "Analysis", Description: "Analyzes the artifact", Weight: 1,
		Levels: []RubricLevel{{Score: 0, Description: "Missing"}, {Score: 1, Description: "Present"}},
	}}}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "durable-assessment", Version: "v1", Kind: ActivitySourceResponse, Title: "Durable assessment",
		EstimatedMinutes: 5, Support: SupportPolicy{MaxAssistanceLevel: 0}, Rubric: &rubric,
		Stages: []ActivityStage{{ID: "response", Kind: StageAttempt, Title: "Response", RequiresArtifact: true, Required: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: definition.ID, ActivityVersion: definition.Version})
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := service.CreateArtifact("learner", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "response", Title: "Response", StageID: "response", Body: "A claim with a reason.",
	})
	if err != nil {
		t.Fatal(err)
	}
	job, err := service.QueueAssessment("learner", QueueAssessmentRequest{
		AttemptID: attempt.ID, ArtifactRevisionID: artifact.Artifact.CurrentRevisionID, Kind: "blind",
	})
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func durableAssessmentResult() AssessmentResult {
	return AssessmentResult{
		OverallScore: .8, Confidence: .9, Summary: "The claim is supported.",
		Criteria: []CriterionAssessment{{CriterionID: "analysis", Outcome: EvidenceSatisfactory, Score: .8, Confidence: .9, Feedback: "Supported."}},
		Assessor: "test-assessor", PolicyVersion: "test-v1",
	}
}
