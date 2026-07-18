package aristutor

import (
	"testing"
	"time"
)

func TestTodayStartsAndResumesActivitiesOnlyWhenDelayedStageIsAvailable(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 240, DefaultSessionMinutes: 30,
		Goals: []LearningGoal{{ID: "goal", Title: "Practice transfer", CourseIDs: []ID{"tmaw"}, Priority: 5}},
	}); err != nil {
		t.Fatal(err)
	}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "transfer-workspace", Version: "v1", Kind: ActivityTransfer,
		Title: "Delayed transfer workspace", CourseID: "tmaw", ReleaseID: "tmaw@development",
		NodeID: "active-learning", EstimatedMinutes: 10,
		Stages: []ActivityStage{
			{ID: "orient", Kind: StageOrient, Title: "Orient", EstimatedMinutes: 5, Required: true},
			{ID: "retrieve", Kind: StageTransfer, Title: "Retrieve", EstimatedMinutes: 5, Independent: true, DelayedHours: 24, Novelty: NoveltyTransfer, Required: true},
		},
		Support: SupportPolicy{MaxAssistanceLevel: 0, RequireClosedBook: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.Today("learner", 30)
	if err != nil {
		t.Fatal(err)
	}
	newCandidate, found := findTodayActivity(plan, definition.ID)
	if !found || newCandidate.Surface != "activity" || newCandidate.Resume || newCandidate.GoalServed == "" {
		t.Fatalf("new activity candidate = %+v, plan=%+v", newCandidate, plan)
	}
	started, err := service.StartTodayItem("learner", TodayStartRequest{CandidateID: newCandidate.ID, PlanMinutes: 30})
	if err != nil || started.ActivityAttempt == nil || started.ActivityAttempt.ActivityID != definition.ID {
		t.Fatalf("start Today activity = %+v, %v", started, err)
	}
	attempt, err := service.SubmitActivityStage("learner", started.ActivityAttempt.ID, SubmitActivityStageRequest{
		StageID: "orient", Response: "I will reconstruct the idea after spacing.",
	})
	if err != nil || attempt.StageAvailableAt.Sub(now) != 24*time.Hour {
		t.Fatalf("delayed activity stage = %+v, %v", attempt, err)
	}
	plan, err = service.Today("learner", 30)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := findTodayActivity(plan, definition.ID); found {
		t.Fatalf("Today offered a delayed activity before it opened: %+v", plan)
	}

	service.Clock = fixedTestClock{at: now.Add(25 * time.Hour)}
	plan, err = service.Today("learner", 30)
	if err != nil {
		t.Fatal(err)
	}
	resume, found := findTodayActivity(plan, definition.ID)
	if !found || !resume.Resume || resume.AttemptID != attempt.ID || resume.StageAvailableAt.IsZero() ||
		resume.WhyNow != "The spacing interval has elapsed. Retrieve now while the delayed evidence window is useful, without reopening withheld sources." {
		t.Fatalf("due activity resume = %+v, plan=%+v", resume, plan)
	}
	resumed, err := service.StartTodayItem("learner", TodayStartRequest{CandidateID: resume.ID, PlanMinutes: 30})
	if err != nil || resumed.ActivityAttempt == nil || resumed.ActivityAttempt.ID != attempt.ID {
		t.Fatalf("resume Today activity = %+v, %v", resumed, err)
	}
}

func findTodayActivity(plan TodayPlan, activityID ID) (TodayCandidate, bool) {
	for _, candidate := range append(append([]TodayCandidate(nil), plan.Items...), plan.Alternatives...) {
		if candidate.ActivityID == activityID {
			return candidate, true
		}
	}
	return TodayCandidate{}, false
}
