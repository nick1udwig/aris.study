package aristutor

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestMathAcademyWayCourseIsValid(t *testing.T) {
	course := MathAcademyWayCourse()
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	if len(graph.Nodes) < 10 {
		t.Fatalf("expected a useful seed graph, got %d nodes", len(graph.Nodes))
	}
	if len(graph.Roots()) == 0 {
		t.Fatal("expected at least one root/frontier lesson")
	}
}

func TestKnowledgeFrontierProgressesFromRoots(t *testing.T) {
	course := MathAcademyWayCourse()
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	learner := NewLearnerProfile("learner")
	initial := graph.KnowledgeFrontier(learner)
	if !containsID(initial, "active-learning") || !containsID(initial, "direct-instruction") {
		t.Fatalf("initial frontier = %v, want roots active-learning and direct-instruction", initial)
	}
	learner.Mastery["active-learning"] = MasteryRecord{IsMastered: true, UpdatedAt: time.Now()}
	next := graph.KnowledgeFrontier(learner)
	if !containsID(next, "spaced-repetition") {
		t.Fatalf("frontier after active-learning = %v, want spaced-repetition", next)
	}
}

func TestReplaySchedulesReviewsAndImplicitCredit(t *testing.T) {
	course := MathAcademyWayCourse()
	courses := map[ID]Course{course.ID: course}
	first, err := NewEvent(EventLessonCompleted, "learner", course.ID, "session", "active-learning", LessonCompletedPayload{Correct: 3, Total: 3})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	second, err := NewEvent(EventLessonCompleted, "learner", course.ID, "session", "testing-effect", LessonCompletedPayload{Correct: 3, Total: 3})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	learner, err := ReplayLearner("learner", courses, []Event{first, second})
	if err != nil {
		t.Fatalf("ReplayLearner() error = %v", err)
	}
	if !learner.Mastery["testing-effect"].IsMastered {
		t.Fatal("testing-effect should be mastered after successful completion")
	}
	if learner.Reviews["testing-effect"].DueAt.IsZero() {
		t.Fatal("completion should schedule an explicit future review")
	}
	if learner.Reviews["active-learning"].ImplicitReps == 0 {
		t.Fatal("testing-effect should give implicit review credit to active-learning")
	}
}

func TestRepeatedFailureSchedulesKeyPrerequisiteRemediation(t *testing.T) {
	course := MathAcademyWayCourse()
	courses := map[ID]Course{course.ID: course}
	first, err := NewEvent(EventLessonFailed, "learner", course.ID, "session", "lesson-queue", LessonFailedPayload{KnowledgePointID: "lesson-queue-core"})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	second, err := NewEvent(EventLessonFailed, "learner", course.ID, "session", "lesson-queue", LessonFailedPayload{KnowledgePointID: "lesson-queue-core"})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	learner, err := ReplayLearner("learner", courses, []Event{first, second})
	if err != nil {
		t.Fatalf("ReplayLearner() error = %v", err)
	}
	for _, id := range []ID{"knowledge-frontier", "repetition-compression", "non-interference"} {
		review := learner.Reviews[id]
		if review.NodeID == "" || review.DueAt.IsZero() {
			t.Fatalf("expected remedial review for %s, got %+v", id, review)
		}
	}
}

func TestFailedLessonDoesNotCreateSpacedReviewForUnmasteredNode(t *testing.T) {
	course := MathAcademyWayCourse()
	courses := map[ID]Course{course.ID: course}
	event, err := NewEvent(EventLessonCompleted, "learner", course.ID, "session", "direct-instruction", LessonCompletedPayload{Correct: 1, Total: 2})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	learner, err := ReplayLearner("learner", courses, []Event{event})
	if err != nil {
		t.Fatalf("ReplayLearner() error = %v", err)
	}
	if learner.Mastery["direct-instruction"].IsMastered {
		t.Fatal("low-score completion should not mark mastery")
	}
	if _, ok := learner.Reviews["direct-instruction"]; ok {
		t.Fatal("unmastered failed lesson should not be scheduled as spaced review")
	}
}

func TestServicePlanQueueLogsSessionSeedAndQueue(t *testing.T) {
	store := NewStore(t.TempDir())
	planner := stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root frontier"}}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 99, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if queue.Seed != 99 {
		t.Fatalf("queue seed = %d, want 99", queue.Seed)
	}
	recent, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		t.Fatalf("RecentQueue() error = %v", err)
	}
	if recent.ID != queue.ID {
		t.Fatalf("recent queue id = %q, want %q", recent.ID, queue.ID)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	if len(events) < 3 {
		t.Fatalf("events = %d, want learner_created, session_started, queue_planned", len(events))
	}
	if events[1].Type != EventSessionStarted {
		t.Fatalf("event[1] = %s, want %s", events[1].Type, EventSessionStarted)
	}
}

func TestLearnerForPlannerStripsRecursiveTrace(t *testing.T) {
	profile := NewLearnerProfile("learner")
	profile.Queues["tmaw"] = LessonQueue{
		ID:       "queue",
		CourseID: "tmaw",
		AgentTrace: AgentTrace{
			Provider: "codex-app-server",
			Prompt:   "do not include this previous prompt",
			Raw:      "do not include this previous raw response",
		},
	}
	req := PlanRequest{
		Course:      MathAcademyWayCourse(),
		Learner:     LearnerForPlanner(profile),
		SessionID:   "session",
		Seed:        1,
		Frontier:    []ID{"active-learning"},
		DueReviews:  []ID{},
		MaxItems:    1,
		TutorRules:  DefaultTutorRules(),
		RequestedAt: time.Now(),
	}
	prompt, err := BuildPlannerPrompt(req)
	if err != nil {
		t.Fatalf("BuildPlannerPrompt() error = %v", err)
	}
	for _, forbidden := range []string{"do not include this previous prompt", "do not include this previous raw response"} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("planner prompt includes recursive trace %q", forbidden)
		}
	}
}

func TestPlannerPromptUsesSlimCourseContext(t *testing.T) {
	req := PlanRequest{
		Course:      MathAcademyWayCourse(),
		Learner:     NewLearnerProfile("learner"),
		SessionID:   "session",
		Seed:        1,
		Frontier:    []ID{"active-learning"},
		DueReviews:  []ID{},
		MaxItems:    1,
		TutorRules:  DefaultTutorRules(),
		RequestedAt: time.Now(),
	}
	prompt, err := BuildPlannerPrompt(req)
	if err != nil {
		t.Fatalf("BuildPlannerPrompt() error = %v", err)
	}
	if !strings.Contains(prompt, "Learning must require the learner") {
		t.Fatal("planner prompt should include lesson summaries")
	}
	for _, forbidden := range []string{"Passive fluency can feel productive", "Why can following along"} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("planner prompt should omit full lesson content, found %q", forbidden)
		}
	}
}

type stubPlanner struct {
	items []QueueItem
}

func (p stubPlanner) PlanQueue(_ context.Context, req PlanRequest) (LessonQueue, error) {
	return LessonQueue{
		ID:        "queue_stub",
		CourseID:  req.Course.ID,
		SessionID: req.SessionID,
		Seed:      req.Seed,
		CreatedAt: req.RequestedAt,
		Items:     p.items,
		AgentTrace: AgentTrace{
			Provider: "test-stub",
			At:       req.RequestedAt,
		},
	}, nil
}

func containsID(ids []ID, target ID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
