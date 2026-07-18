package aristutor

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestAssistanceIsAttemptScopedAndQueryable(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 12, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.NextWorkItem("learner", "tmaw"); err != nil {
		t.Fatal(err)
	}
	recorded, err := service.RecordAssistance(AssistanceRequest{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID,
		QueueID: queue.ID, NodeID: "active-learning",
		KnowledgePointID: "active-learning-core",
		Kind:             AssistanceReferenceOpened, Level: 3,
		Target: "lesson reference", ContentRevealed: true,
	}, "learner:test")
	if err != nil {
		t.Fatalf("RecordAssistance() error = %v", err)
	}
	if recorded.ID == "" || recorded.ContentVersion == "" || recorded.Actor != "learner:test" {
		t.Fatalf("recorded assistance = %+v", recorded)
	}
	events, err := store.AssistanceForAttempt("learner", "tmaw", queue.SessionID, queue.ID, "active-learning")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Kind != AssistanceReferenceOpened {
		t.Fatalf("assistance events = %+v, want one reference event", events)
	}

	_, err = service.RecordAssistance(AssistanceRequest{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID,
		QueueID: "stale-queue", NodeID: "active-learning",
		Kind: AssistanceReferenceOpened, Level: 3,
	}, "learner:test")
	if err == nil || !strings.Contains(err.Error(), "active queue") {
		t.Fatalf("stale assistance error = %v", err)
	}
}

func TestStoredReferenceEventOverridesClientClaimAtReviewFinish(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.DebugUI = true
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	lessonQueue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 21, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	lesson, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	completeWorkWithDebugSkips(t, service, lesson)
	profile, err := service.FinishQueueItemWithEvidence(
		"learner", "tmaw", lessonQueue.SessionID, lessonQueue.Items[0],
		FinishEvidence{RequireStoredEvidence: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	due := profile.Reviews["active-learning"].DueAt
	appendTestCapabilityEvidence(
		t, store, "learner", "tmaw", "tmaw@test", lessonQueue.SessionID,
		"active-learning", "active-learning-core", due.Add(-25*time.Hour),
	)
	service.Clock = fixedTestClock{at: due.Add(time.Minute)}
	service.Planner = stubPlanner{items: []QueueItem{{Type: QueueReview, NodeID: "active-learning", ReviewOf: []ID{"active-learning"}}}}
	reviewQueue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 22, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	review, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.RecordAssistance(AssistanceRequest{
		LearnerID: "learner", CourseID: "tmaw", SessionID: reviewQueue.SessionID,
		QueueID: reviewQueue.ID, NodeID: "active-learning",
		Kind: AssistanceReferenceOpened, Level: 3, Target: "review reference", ContentRevealed: true,
	}, "learner:test"); err != nil {
		t.Fatal(err)
	}
	completeWorkWithDebugSkips(t, service, review)
	profile, err = service.FinishQueueItemWithEvidence(
		"learner", "tmaw", reviewQueue.SessionID, reviewQueue.Items[0],
		FinishEvidence{LookedUp: false, RequireStoredEvidence: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !profile.Reviews["active-learning"].LastLookedUp {
		t.Fatalf("review = %+v, want server-recorded lookup", profile.Reviews["active-learning"])
	}
}

func completeWorkWithDebugSkips(t *testing.T, service Service, work WorkItem) {
	t.Helper()
	for _, knowledgePoint := range work.Node.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			result, err := service.DebugSkipProblem(AnswerSubmission{
				LearnerID: "learner", CourseID: "tmaw", SessionID: work.Queue.SessionID,
				QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
				KnowledgePointID: knowledgePoint.ID, ProblemID: problem.ID,
			})
			if err != nil || !result.Satisfactory {
				t.Fatalf("DebugSkipProblem(%s) result=%+v error=%v", problem.ID, result, err)
			}
		}
	}
}
