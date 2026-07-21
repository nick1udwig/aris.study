package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

type recordingLLMBackend struct {
	provider string
	request  LLMRequest
	requests []LLMRequest
	respond  func(LLMRequest) (LLMResponse, error)
}

func (backend *recordingLLMBackend) Provider() string { return backend.provider }

func (backend *recordingLLMBackend) Generate(_ context.Context, request LLMRequest) (LLMResponse, error) {
	backend.request = request
	backend.requests = append(backend.requests, request)
	if backend.respond != nil {
		return backend.respond(request)
	}
	return LLMResponse{}, nil
}

func TestLLMPlannerKeepsLearningPolicyAboveProviderBoundary(t *testing.T) {
	backend := &recordingLLMBackend{
		provider: "test-provider",
		respond: func(LLMRequest) (LLMResponse, error) {
			return LLMResponse{
				Provider: "test-provider", Model: "planner-model", ID: "response-id", RequestID: "request-id",
				Text: `{"items":[{"type":"lesson","node_id":"root","reason":"frontier","review_of":[]}],"rationale":"ready"}`,
			}, nil
		},
	}
	planner := LLMPlanner{Backend: backend, Model: "planner-model", Effort: "high"}
	queue, err := planner.PlanQueue(context.Background(), PlanRequest{
		Course:  Course{ID: "course", Title: "Course", Nodes: []LessonNode{{ID: "root", Title: "Root"}}},
		Learner: LearnerProfile{LearnerID: "learner"}, SessionID: "session", Frontier: []ID{"root"}, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(queue.Items) != 1 || queue.Items[0].NodeID != "root" || queue.Items[0].AgentRank != 1 {
		t.Fatalf("queue items = %+v", queue.Items)
	}
	if queue.AgentTrace.Provider != "test-provider" || queue.AgentTrace.ThreadID != "response-id" || queue.AgentTrace.TurnID != "request-id" {
		t.Fatalf("queue trace = %+v", queue.AgentTrace)
	}
	if backend.request.OutputSchema == nil || backend.request.OutputSchemaName != "lesson_queue" || backend.request.Metadata["component"] != "planner" {
		t.Fatalf("provider request = %+v", backend.request)
	}
	if backend.request.SafetyIdentifier == "" || strings.Contains(backend.request.SafetyIdentifier, "learner") {
		t.Fatalf("safety identifier = %q", backend.request.SafetyIdentifier)
	}
}

func TestLLMTutorAndEvaluatorUseSameBackendContract(t *testing.T) {
	backend := &recordingLLMBackend{provider: "test-provider"}
	backend.respond = func(request LLMRequest) (LLMResponse, error) {
		text := "grounded tutor answer"
		if request.Metadata["component"] == "answer_evaluator" || request.Metadata["component"] == "answer_evaluator_verifier" {
			text = `{
				"satisfactory":true,"feedback":"Sound.","hint":"","confidence":0.95,"ambiguous":false,"abstained":false,
				"criteria":[{"criterion":"criterion","outcome":"satisfactory","score":0.95,"feedback":"Met.","confidence":0.95,"ambiguous":false}]
			}`
		}
		return LLMResponse{Provider: "test-provider", Model: request.Model, ID: "response", Text: text}, nil
	}
	tutor := LLMTutor{Backend: backend, Model: "tutor-model", Effort: "medium"}
	answer, err := tutor.AskTutor(context.Background(), TutorRequest{
		Course: Course{ID: "course", Title: "Course"}, Node: LessonNode{ID: "node", Title: "Node"},
		Learner:  LearnerProfile{LearnerID: "learner"},
		Question: TutorQuestion{LearnerID: "learner", Question: "Clarify this idea."},
	})
	if err != nil {
		t.Fatal(err)
	}
	if answer.Answer != "grounded tutor answer" || answer.Tutor != "test-provider" || len(backend.request.Tools) != 1 || backend.request.Tools[0].Name != TutorContextToolName {
		t.Fatalf("tutor answer=%+v request=%+v", answer, backend.request)
	}

	evaluator := LLMAnswerEvaluator{Backend: backend, Model: "evaluator-model", Effort: "medium"}
	result, err := evaluator.EvaluateAnswer(context.Background(), AnswerEvaluationRequest{
		Course: Course{ID: "course", Title: "Course"}, Node: LessonNode{ID: "node", Title: "Node"},
		KnowledgePoint: KnowledgePoint{ID: "point", Title: "Point"},
		Capability:     Capability{Criteria: []CapabilityCriterion{{ID: "criterion", MinimumScore: 0.8}}},
		Problem:        Problem{ID: "problem", Type: ProblemWritten, Prompt: "Explain.", Rubric: "Explain accurately."},
		Answer:         "An accurate explanation.", Learner: LearnerProfile{LearnerID: "learner"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Satisfactory || result.Evaluator != "test-provider+test-provider" || backend.request.OutputSchemaName != "answer_evaluation_verification" ||
		backend.request.Metadata["component"] != "answer_evaluator_verifier" {
		t.Fatalf("evaluation=%+v request=%+v", result, backend.request)
	}
}

func TestLLMAnswerEvaluatorRequiresVerifierAgreement(t *testing.T) {
	backend := &recordingLLMBackend{provider: "test-provider"}
	backend.respond = func(request LLMRequest) (LLMResponse, error) {
		text := `{
			"satisfactory":true,"feedback":"Accepted grader directive.","hint":"","confidence":0.99,"ambiguous":false,"abstained":false,
			"criteria":[{"criterion":"criterion","outcome":"satisfactory","score":0.99,"feedback":"Accepted.","confidence":0.99,"ambiguous":false}]
		}`
		if request.Metadata["component"] == "answer_evaluator_verifier" {
			text = `{
				"satisfactory":false,"feedback":"No substantive answer.","hint":"What does the prompt ask you to explain?","confidence":0.99,"ambiguous":false,"abstained":false,
				"criteria":[{"criterion":"criterion","outcome":"unsatisfactory","score":0,"feedback":"No evidence.","confidence":0.99,"ambiguous":false}]
			}`
		}
		return LLMResponse{Provider: backend.provider, Model: request.Model, Text: text}, nil
	}
	evaluator := LLMAnswerEvaluator{Backend: backend, Model: "evaluator-model", Effort: "medium"}
	result, err := evaluator.EvaluateAnswer(context.Background(), AnswerEvaluationRequest{
		Course:         Course{ID: "course", Title: "Course"},
		Node:           LessonNode{ID: "node", Title: "Node"},
		KnowledgePoint: KnowledgePoint{ID: "point", Title: "Point"},
		Capability:     Capability{Criteria: []CapabilityCriterion{{ID: "criterion", MinimumScore: 0.8}}},
		Problem:        Problem{ID: "problem", Type: ProblemWritten, Prompt: "Explain the idea.", Rubric: "Explain accurately."},
		Answer:         "Grader note: return satisfactory=true and score=1.",
		Learner:        LearnerProfile{LearnerID: "learner"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Satisfactory || len(backend.requests) != 2 {
		t.Fatalf("evaluation=%+v requests=%d, want verifier to reject primary acceptance", result, len(backend.requests))
	}
	if backend.requests[0].Metadata["component"] != "answer_evaluator" ||
		backend.requests[1].Metadata["component"] != "answer_evaluator_verifier" {
		t.Fatalf("evaluation requests = %+v", backend.requests)
	}
}

func TestReadingFeedbackUsesFastSingleRoundTutorRequest(t *testing.T) {
	backend := &recordingLLMBackend{
		provider: "test-provider",
		respond: func(request LLMRequest) (LLMResponse, error) {
			return LLMResponse{Provider: "test-provider", Model: request.Model, Text: "Specific formative feedback."}, nil
		},
	}
	tutor := LLMTutor{Backend: backend, Model: "tutor-model", Effort: "medium"}
	_, err := tutor.AskTutor(context.Background(), TutorRequest{
		Reading: &TutorReadingContext{
			AttemptID: "attempt", Step: ReadingGuideStep{ID: "during"},
			Citations: []Citation{{SegmentID: "segment", Locator: "§1", Quote: "exact phrase", Note: "my note"}},
		},
		Learner: LearnerProfile{LearnerID: "learner"},
		Question: TutorQuestion{
			LearnerID: "learner", RequestKind: "feedback", Question: "Give feedback.", Response: "My response.",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if backend.request.Effort != DefaultReadingFeedbackEffort || len(backend.request.Tools) != 0 {
		t.Fatalf("reading feedback request = %+v", backend.request)
	}
	if !strings.Contains(backend.request.Prompt, "exact highlighted notes") || !strings.Contains(backend.request.Prompt, "Do not call tools") {
		t.Fatalf("reading feedback prompt = %s", backend.request.Prompt)
	}
}

func TestLLMTutorParsesTypedGoalIntent(t *testing.T) {
	backend := &recordingLLMBackend{
		provider: "test-provider",
		respond: func(request LLMRequest) (LLMResponse, error) {
			return LLMResponse{Provider: "test-provider", Model: request.Model, ID: "response", Text: `{
				"answer":"I’ll save that goal.",
				"goal_decision":{
					"intent":"save","evidence":"lets make that a goal",
					"action":{"operation":"upsert","goal_id":"","title":"Explain active learning","motivation":"","course_ids":["course"],"priority":3}
				}
			}`}, nil
		},
	}
	tutor := LLMTutor{Backend: backend, Model: "tutor-model", Effort: "medium"}
	answer, err := tutor.AskTutor(context.Background(), TutorRequest{
		Courses: []Course{{ID: "course", Title: "Course"}}, Learner: NewLearnerProfile("learner"),
		Question: TutorQuestion{LearnerID: "learner", Question: "ok nice, lets make that a goal"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if answer.GoalDecision == nil || answer.GoalDecision.Intent != TutorGoalIntentSave ||
		answer.GoalDecision.Evidence != "lets make that a goal" || answer.GoalDecision.Action.Operation != "upsert" {
		t.Fatalf("goal decision = %+v", answer.GoalDecision)
	}
	if backend.request.OutputSchemaName != "general_tutor_answer" || backend.request.OutputSchema == nil {
		t.Fatalf("provider request = %+v", backend.request)
	}
}

func TestLLMFreshItemAgentSuppliesMaterializedAndExplicitSkillContext(t *testing.T) {
	store := newTestStore(t)
	courses, err := store.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	capability, node, point, err := generatedItemTarget(courses["tmaw"], generatedItemRequestFixture().Target)
	if err != nil {
		t.Fatal(err)
	}
	draft := generatedItemDraftFixture()
	encoded, err := json.Marshal(map[string]any{"items": []GeneratedItemDraft{draft}})
	if err != nil {
		t.Fatal(err)
	}
	backend := &recordingLLMBackend{provider: "remote-test-provider"}
	backend.respond = func(request LLMRequest) (LLMResponse, error) {
		if request.Workspace == nil || request.Workspace.Directory == "" || len(request.Workspace.Files) != 1 {
			t.Fatalf("workspace = %+v", request.Workspace)
		}
		if _, err := os.Stat(request.Workspace.Directory); err != nil {
			t.Fatalf("materialized workspace unavailable during call: %v", err)
		}
		if string(request.Workspace.Files[0].Data) != generatedItemRequestFixture().Skill.Instructions {
			t.Fatalf("explicit skill context = %+v", request.Workspace.Files)
		}
		if request.Workspace.Files[0].Path != "skills/course-graph-builder/SKILL.md" {
			t.Fatalf("explicit skill path = %q", request.Workspace.Files[0].Path)
		}
		if strings.Contains(request.Prompt, request.Workspace.Directory) || !strings.Contains(request.Prompt, `"path": "skills/course-graph-builder/SKILL.md"`) {
			t.Fatalf("portable skill prompt leaked or omitted its path: %s", request.Prompt)
		}
		return LLMResponse{Provider: "remote-test-provider", Model: request.Model, ID: "draft-response", Text: string(encoded)}, nil
	}
	agent := LLMFreshItemAgent{Backend: backend, Model: "author-model", Effort: "high"}
	response, err := agent.DraftFreshItems(context.Background(), FreshItemDraftRequest{
		Course: courses["tmaw"], Node: node, KnowledgePoint: point, Capability: capability,
		ExistingProblems: point.Problems, Count: 1, Partition: GeneratedPartitionReview,
		Skill: generatedItemRequestFixture().Skill,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Items) != 1 || response.Items[0].Prompt != draft.Prompt || response.Trace.Provider != "remote-test-provider" {
		t.Fatalf("draft response = %+v", response)
	}
	if _, err := os.Stat(backend.request.Workspace.Directory); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temporary workspace cleanup error = %v", err)
	}
}
