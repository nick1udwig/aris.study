package arisstudy

import (
	"context"
	"strings"
	"testing"
)

type stubProblemScaffolder struct {
	response ProblemScaffoldResponse
	last     ProblemScaffoldAgentRequest
	calls    int
}

func (stub *stubProblemScaffolder) GenerateProblemScaffold(_ context.Context, request ProblemScaffoldAgentRequest) (ProblemScaffoldResponse, error) {
	stub.calls++
	stub.last = request
	return stub.response, nil
}

func TestGenerateProblemScaffoldUsesLessonContextWithoutAnswerMaterial(t *testing.T) {
	store := newTestStore(t)
	agent := &stubProblemScaffolder{response: ProblemScaffoldResponse{
		Scaffold:   "First distinguish recognition from retrieval, then describe what evidence each activity would produce.",
		AgentTrace: AgentTrace{Provider: "stub-fresh-item-model"},
	}}
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Scaffolder = agent
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 41, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.NextWorkItem("learner", "tmaw"); err != nil {
		t.Fatal(err)
	}

	result, err := service.GenerateProblemScaffold(context.Background(), "learner", "tmaw", ProblemScaffoldRequest{
		SessionID: queue.SessionID, QueueID: queue.ID, NodeID: "active-learning",
		KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1",
	}, "learner:test")
	if err != nil {
		t.Fatal(err)
	}
	if result.Scaffold != agent.response.Scaffold || agent.calls != 1 {
		t.Fatalf("scaffold result = %+v calls=%d", result, agent.calls)
	}
	if !strings.Contains(agent.last.Exposition, "Passive fluency") || len(agent.last.Examples) != 1 ||
		!strings.Contains(agent.last.Examples[0], "closes the reference") {
		t.Fatalf("scaffold lesson context = %+v", agent.last)
	}
	if agent.last.Problem.Prompt == "" || len(agent.last.Problem.Choices) == 0 ||
		agent.last.Problem.CorrectAnswer != "" || agent.last.Problem.Rubric != "" || agent.last.Problem.SampleAnswer != "" {
		t.Fatalf("scaffold problem context leaked answer material: %+v", agent.last.Problem)
	}
	events, err := store.AssistanceForAttempt("learner", "tmaw", queue.SessionID, queue.ID, "active-learning")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Kind != AssistanceRepresentation || events[0].Level != 2 ||
		events[0].ContentRevealed || events[0].Actor != "learner:test" {
		t.Fatalf("scaffold assistance events = %+v", events)
	}
}

func TestBuildProblemScaffoldPromptAttachesVisibleContextAndHidesAnswers(t *testing.T) {
	reserved := false
	prompt, err := BuildProblemScaffoldPrompt(ProblemScaffoldAgentRequest{
		Exposition: "EXPOSITION_SENTINEL explains the transferable idea.",
		Examples:   []string{"EXAMPLE_SENTINEL uses different surface details."},
		Problem: Problem{
			ID: "problem", Type: ProblemMultipleChoice, Prompt: "PROBLEM_SENTINEL asks for a decision.",
			Choices:       []Choice{{ID: "A", Text: "First visible choice"}, {ID: "B", Text: "Second visible choice"}},
			CorrectAnswer: "SECRET_CORRECT", Rubric: "SECRET_RUBRIC", SampleAnswer: "SECRET_SAMPLE",
			ReservedForReview: &reserved,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, visible := range []string{"EXPOSITION_SENTINEL", "EXAMPLE_SENTINEL", "PROBLEM_SENTINEL", "First visible choice"} {
		if !strings.Contains(prompt, visible) {
			t.Fatalf("scaffold prompt omitted %q: %s", visible, prompt)
		}
	}
	for _, hidden := range []string{"SECRET_CORRECT", "SECRET_RUBRIC", "SECRET_SAMPLE", "correct_answer", "sample_answer"} {
		if strings.Contains(prompt, hidden) {
			t.Fatalf("scaffold prompt leaked %q: %s", hidden, prompt)
		}
	}
	if !strings.Contains(prompt, "do not answer the attached problem") || !strings.Contains(prompt, "do not name, endorse, eliminate, or rank any choice") {
		t.Fatalf("scaffold prompt omitted answer-safety boundary: %s", prompt)
	}
}
