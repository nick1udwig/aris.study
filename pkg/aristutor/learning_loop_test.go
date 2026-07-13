package aristutor

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestQueueItemProblemBanksKeepReviewCasesFresh(t *testing.T) {
	node := LessonNode{
		ID: "topic",
		KnowledgePoints: []KnowledgePoint{
			{
				ID: "topic-core",
				Problems: []Problem{
					{ID: "learn-one", ReservedForReview: testProblemReservation(false)},
					{ID: "learn-two", ReservedForReview: testProblemReservation(false)},
					{ID: "review-one", ReservedForReview: testProblemReservation(true)},
					{ID: "review-two", ReservedForReview: testProblemReservation(true)},
				},
			},
		},
	}

	problemIDs := func(projected LessonNode) []ID {
		var ids []ID
		for _, knowledgePoint := range projected.KnowledgePoints {
			for _, problem := range knowledgePoint.Problems {
				ids = append(ids, problem.ID)
			}
		}
		return ids
	}

	if got := problemIDs(problemsForQueueItem(node, QueueItem{Type: QueueLesson})); !equalIDs(got, []ID{"learn-one", "learn-two"}) {
		t.Fatalf("lesson problems = %v, want acquisition bank", got)
	}
	for _, itemType := range []QueueItemType{QueueReview, QueueRemedy, QueueRetest} {
		got := problemIDs(problemsForQueueItem(node, QueueItem{Type: itemType}))
		if !equalIDs(got, []ID{"review-one", "review-two"}) {
			t.Fatalf("%s problems = %v, want reserved review bank", itemType, got)
		}
	}
	diagnostic := diagnosticNode(problemsForQueueItem(node, QueueItem{Type: QueueDiagnostic}))
	if got := problemIDs(diagnostic); !equalIDs(got, []ID{"learn-two"}) {
		t.Fatalf("diagnostic problems = %v, want one non-reserved problem", got)
	}

}

func TestGraphRequiresExplicitAcquisitionAndReviewPartitions(t *testing.T) {
	course := Course{ID: "strict", Nodes: []LessonNode{{
		ID: "node", KnowledgePoints: []KnowledgePoint{{
			ID: "point", Problems: []Problem{{ID: "one"}, {ID: "two"}},
		}},
	}}}
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "explicitly set reserved_for_review") {
		t.Fatalf("NewGraph() error = %v, want explicit partition requirement", err)
	}

	course.Nodes[0].KnowledgePoints[0].Problems[0].ReservedForReview = testProblemReservation(false)
	course.Nodes[0].KnowledgePoints[0].Problems[1].ReservedForReview = testProblemReservation(false)
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "both acquisition and review") {
		t.Fatalf("NewGraph() error = %v, want both partition requirement", err)
	}
}

func TestLessonAnswerCannotUseReservedReviewProblem(t *testing.T) {
	course := MathAcademyWayCourse()
	for nodeIndex := range course.Nodes {
		if course.Nodes[nodeIndex].ID != "active-learning" {
			continue
		}
		course.Nodes[nodeIndex].KnowledgePoints[0].Problems = append(
			course.Nodes[nodeIndex].KnowledgePoints[0].Problems,
			Problem{
				ID:                "active-learning-core-review",
				Type:              ProblemMultipleChoice,
				Prompt:            "Which fresh case uses retrieval?",
				Choices:           []Choice{{ID: "A", Text: "Recall"}, {ID: "B", Text: "Reread"}},
				CorrectAnswer:     "A",
				Rubric:            "Choose the retrieval case.",
				ReservedForReview: testProblemReservation(true),
			},
		)
	}
	dataRoot := t.TempDir()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw.json"), course)
	service := NewService(NewStoreWithCourseRoot(dataRoot, courseRoot), stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	for _, knowledgePoint := range work.Node.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			if problem.ID == "active-learning-core-review" {
				t.Fatal("lesson work exposed a problem reserved for review")
			}
		}
	}
	_, err = service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
		ProblemID: "active-learning-core-review", Answer: "A",
	})
	if err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("reserved lesson answer error = %v, want queue-item availability error", err)
	}
}

func equalIDs(left, right []ID) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func TestFinishUsesStoredAttemptsInsteadOfClientMasteryClaim(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 3, MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
		ProblemID: "active-learning-core-mc1", Answer: "B", DurationMS: 12_000,
	}); err != nil {
		t.Fatal(err)
	}
	profile, err := service.FinishQueueItem("learner", "tmaw", queue.SessionID, queue.Items[0], 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Mastery["active-learning"].IsMastered {
		t.Fatal("client-reported 2/2 mastered a lesson with only one evidenced problem")
	}
	if profile.Rewards.ExperiencePoints != 0 {
		t.Fatalf("unmastered work awarded %d XP", profile.Rewards.ExperiencePoints)
	}
}

func TestFailedLessonRetryUsesFreshQueueAttemptScope(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Evaluator = &recordingAnswerEvaluator{evaluation: AnswerEvaluation{Satisfactory: true, Evaluator: "test"}}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 7, MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	base := AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
	}
	for attempt := 0; attempt < 4; attempt++ {
		wrong := base
		wrong.ProblemID = "active-learning-core-mc1"
		wrong.Answer = "A"
		if _, err := service.SubmitAnswer(context.Background(), wrong); err != nil {
			t.Fatalf("wrong attempt %d: %v", attempt, err)
		}
	}
	correct := base
	correct.ProblemID = "active-learning-core-mc1"
	correct.Answer = "B"
	if _, err := service.SubmitAnswer(context.Background(), correct); err != nil {
		t.Fatal(err)
	}
	written := base
	written.ProblemID = "active-learning-core-written1"
	written.Answer = "Ask the learner to close the text and explain the claim from memory."
	if _, err := service.SubmitAnswer(context.Background(), written); err != nil {
		t.Fatal(err)
	}
	profile, err := service.FinishQueueItemWithEvidence("learner", "tmaw", queue.SessionID, queue.Items[0], FinishEvidence{RequireStoredEvidence: true})
	if err != nil {
		t.Fatal(err)
	}
	if profile.Mastery["active-learning"].LastFailure == nil {
		t.Fatal("weak attempt should record a lesson failure")
	}

	retry, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if retry.Queue.ID == queue.ID {
		t.Fatalf("retry reused failed queue %q", queue.ID)
	}
	if len(retry.Position.CompletedProblems) != 0 {
		t.Fatalf("fresh retry inherited completed problems: %+v", retry.Position.CompletedProblems)
	}
}

func TestReviewFluencyAndRewardsRequireVerifiedClosedBookSuccess(t *testing.T) {
	at := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	profile := NewLearnerProfile("learner")
	profile.Mastery["topic"] = MasteryRecord{IsMastered: true, Confidence: 1}
	applyReview(&profile, nil, "course", "topic", at, ReviewCompletedPayload{
		Correct: 1, Total: 1, Attempts: 1, TrailingSatisfactory: 1,
		AverageDurationMS: 30_000, TimedAttempts: 1, AutomaticityThresholdMS: 45_000,
	})
	if !profile.Mastery["topic"].Fluent || profile.Rewards.ExperiencePoints == 0 || profile.Rewards.CurrentStreak != 1 {
		t.Fatalf("verified review state = %+v rewards=%+v", profile.Mastery["topic"], profile.Rewards)
	}
	before := profile.Rewards
	applyReview(&profile, nil, "course", "topic", at.Add(time.Hour), ReviewCompletedPayload{
		Correct: 1, Total: 1, Attempts: 1, TrailingSatisfactory: 1, LookedUp: true,
		AverageDurationMS: 20_000, TimedAttempts: 1, AutomaticityThresholdMS: 45_000,
	})
	if profile.Rewards.ExperiencePoints != before.ExperiencePoints {
		t.Fatal("looked-up review awarded XP")
	}
}

func TestDiagnosticCreatesProvisionalPlacementEvidence(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.StartDiagnostic("learner", "tmaw", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(queue.Items) != 1 || queue.Items[0].Type != QueueDiagnostic {
		t.Fatalf("diagnostic queue = %+v", queue)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if problemCount(work.Node) != 1 {
		t.Fatalf("diagnostic exposed %d problems, want one", problemCount(work.Node))
	}
	profile, err := service.FinishQueueItem("learner", "tmaw", queue.SessionID, queue.Items[0], 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	mastery := profile.Mastery[queue.Items[0].NodeID]
	if !mastery.IsMastered || !mastery.Provisional || mastery.Confidence >= 1 {
		t.Fatalf("diagnostic mastery = %+v, want provisional inference", mastery)
	}
	if profile.Rewards.ExperiencePoints != 0 {
		t.Fatal("diagnostic awarded gamification points")
	}
}

func TestDiagnosticCanBeCancelledWithoutBlockingCourseWork(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDiagnostic("learner", "tmaw", 3); err != nil {
		t.Fatal(err)
	}
	profile, err := service.CancelDiagnostic("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if got := profile.Diagnostics["tmaw"].Status; got != "cancelled" {
		t.Fatalf("diagnostic status = %q, want cancelled", got)
	}
	if _, ok := profile.Queues["tmaw"]; ok {
		t.Fatal("cancelled diagnostic left its queue active")
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if work.Item.Type != QueueLesson {
		t.Fatalf("next work type = %q, want ordinary lesson", work.Item.Type)
	}
}
