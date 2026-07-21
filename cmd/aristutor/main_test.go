package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aristutor/pkg/aristutor"
)

func TestGenerateItemsAcceptsExplicitModelAndSkillFlags(t *testing.T) {
	err := generateItems([]string{
		"--model", "author-model",
		"--review-model", "review-model",
		"--evaluator-model", "evaluator-model",
		"--skill", "item-author",
	})
	if err == nil || !strings.Contains(err.Error(), "--course ID --release ID --capability ID --model MODEL --skill SKILL") {
		t.Fatalf("generateItems() error = %v, want exact-target usage after accepting model and skill flags", err)
	}
}

func TestServeAcceptsRuntimeFreshItemModelAndSkillFlags(t *testing.T) {
	err := serve([]string{
		"--great-works", "great-works/test",
		"--fresh-item-runtime",
		"--fresh-item-model", "author-model",
		"--fresh-item-review-model", "review-model",
		"--fresh-item-evaluator-model", "evaluator-model",
		"--fresh-item-skill", "item-author",
	})
	if err == nil || !strings.Contains(err.Error(), "--auth-config is required") {
		t.Fatalf("serve() error = %v, want auth requirement after accepting runtime model and skill flags", err)
	}
}

func TestCreateLearnerRegistersPasswordAccountThroughAdminRoute(t *testing.T) {
	original := http.DefaultClient
	defer func() { http.DefaultClient = original }()
	t.Setenv("ARISTUTOR_TOKEN", "system-admin-token")
	passwordHash := strings.Repeat("a", 64)
	var gotPath, gotAuthorization, gotIdempotency string
	var gotBody map[string]string
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		gotPath = request.URL.Path
		gotAuthorization = request.Header.Get("Authorization")
		gotIdempotency = request.Header.Get("Idempotency-Key")
		if err := json.NewDecoder(request.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(strings.NewReader(`{"username":"learner","learner_id":"learner"}`)),
			Header:     make(http.Header),
		}, nil
	})}
	if err := createLearner([]string{"learner", passwordHash, "--api", "http://example.test"}); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/admin/learners" || gotAuthorization != "Bearer system-admin-token" || gotIdempotency == "" {
		t.Fatalf("create learner request path=%q authorization=%q idempotency=%q", gotPath, gotAuthorization, gotIdempotency)
	}
	if gotBody["username"] != "learner" || gotBody["password_hash"] != passwordHash {
		t.Fatalf("create learner body = %#v", gotBody)
	}
}

func TestBuildWorkScreensMatchesFrontendRetrievalMode(t *testing.T) {
	node := aristutor.LessonNode{KnowledgePoints: []aristutor.KnowledgePoint{{
		ID: "kp", Exposition: "lesson", Example: "example one", Examples: []string{"example two"},
		Problems: []aristutor.Problem{{ID: "one"}, {ID: "two"}},
	}}}
	lesson := buildWorkScreens(node, false)
	if len(lesson) != 5 || lesson[0].kind != workScreenLesson || lesson[1].kind != workScreenExample || lesson[2].kind != workScreenExample {
		t.Fatalf("lesson screens = %+v", lesson)
	}
	retrieval := buildWorkScreens(node, true)
	if len(retrieval) != 2 {
		t.Fatalf("retrieval screens = %+v, want two problems", retrieval)
	}
	for _, screen := range retrieval {
		if screen.kind != workScreenProblem {
			t.Fatalf("retrieval exposed %s screen", screen.kind)
		}
	}
}

func TestFinishWorkItemReportsReferenceUse(t *testing.T) {
	original := http.DefaultClient
	defer func() { http.DefaultClient = original }()
	var payload map[string]any
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		data, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &payload); err != nil {
			t.Fatal(err)
		}
		profile := []byte(`{"learner_id":"learner","capability_state":{},"placement_hypotheses":{},"activity_progress":{},"queues":{},"rewards":{}}`)
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: io.NopCloser(strings.NewReader(string(profile))), Header: make(http.Header)}, nil
	})}
	if _, _, err := finishWorkItemWithLookup("http://example.test", "learner", "course", "session", aristutor.QueueItem{Type: aristutor.QueueReview, NodeID: "node"}, 1, 1, true); err != nil {
		t.Fatal(err)
	}
	if lookedUp, ok := payload["looked_up"].(bool); !ok || !lookedUp {
		t.Fatalf("finish payload = %+v, want looked_up=true", payload)
	}
}

func TestFrontendParityCommandsReachTheirLearnerRoutes(t *testing.T) {
	original := http.DefaultClient
	defer func() { http.DefaultClient = original }()
	seen := map[string]bool{}
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		key := request.Method + " " + request.URL.RequestURI()
		seen[key] = true
		body := `{}`
		switch {
		case request.URL.Path == "/catalog":
			body = `[]`
		case strings.HasSuffix(request.URL.Path, "/diagnostic"), strings.HasSuffix(request.URL.Path, "/debug-review"):
			body = `{"id":"queue","course_id":"course","session_id":"session","items":[],"agent_trace":{}}`
		case strings.HasSuffix(request.URL.Path, "/debug-skip-problem"):
			body = `{"satisfactory":true,"evaluator":"debug-skip"}`
		case request.URL.Path == "/learners/learner/ask":
			body = `{"answer":"grounded","tutor":"test"}`
		case strings.HasSuffix(request.URL.Path, "/report"):
			body = `{"id":"report_1","status":"reported"}`
		case request.URL.Path == "/debug/node":
			body = `{"course_id":"course","node":{"id":"node","title":"Node","knowledge_points":[]}}`
		case strings.Contains(request.URL.Path, "/media/"):
			body = "media bytes"
		}
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	api := "http://cli.test"
	out := filepath.Join(t.TempDir(), "asset.bin")
	commands := []func() error{
		func() error { return runtimeConfig([]string{"--api", api}) },
		func() error { return catalog([]string{"--api", api}) },
		func() error { return startDiagnostic([]string{"learner", "course", "--max", "3", "--api", api}) },
		func() error {
			return updateProgress([]string{"learner", "course", "--queue", "queue", "--node", "node", "--screen", "2", "--api", api})
		},
		func() error {
			return debugSkipProblem([]string{"learner", "course", "--queue", "queue", "--node", "node", "--kp", "kp", "--problem", "problem", "--api", api})
		},
		func() error { return askGeneral([]string{"learner", "--question", "Where next?", "--api", api}) },
		func() error {
			return reportPage([]string{"learner", "course", "--node", "node", "--kind", "lesson", "--message", "A report", "--api", api})
		},
		func() error { return debugNode([]string{"course", "node", "--api", api}) },
		func() error { return startDebugReview([]string{"learner", "course", "node", "--api", api}) },
		func() error { return fetchMedia([]string{"course", "asset", "--out", out, "--api", api}) },
	}
	for index, command := range commands {
		if err := command(); err != nil {
			t.Fatalf("command %d: %v", index, err)
		}
	}
	for _, route := range []string{
		"GET /runtime-config", "GET /catalog",
		"POST /learners/learner/courses/course/diagnostic",
		"POST /learners/learner/courses/course/progress",
		"POST /learners/learner/courses/course/debug-skip-problem",
		"POST /learners/learner/ask",
		"POST /learners/learner/courses/course/report",
		"GET /debug/node?course=course&node=node",
		"POST /learners/learner/courses/course/debug-review",
		"GET /courses/course/media/asset",
	} {
		if !seen[route] {
			t.Errorf("route %q was not called; saw %+v", route, seen)
		}
	}
}

func TestEmbeddedLearnerTrajectoryRunsThroughProductionHandler(t *testing.T) {
	courseRoot := t.TempDir()
	acquisition, review := false, true
	course := aristutor.Course{
		SchemaVersion: aristutor.CourseSchemaVersion,
		ID:            "tiny", ReleaseID: "tiny@test", Title: "Tiny course",
		Capabilities: []aristutor.Capability{{
			Ref:  aristutor.CapabilityRef{CourseID: "tiny", ReleaseID: "tiny@test", CapabilityID: "root-kp"},
			Type: aristutor.CapabilityKnowledgePoint, Title: "Root concept",
			RollupNode: aristutor.NodeRef{CourseID: "tiny", NodeID: "root"},
			Criteria: []aristutor.CapabilityCriterion{{
				ID: "correctness", Title: "Correctness", Description: "Demonstrates the authored capability.", MinimumScore: 0.7,
			}},
			EvidencePolicy: aristutor.CapabilityEvidencePolicy{
				MinimumReadyObservations: 1, MinimumIndependentConfirmations: 1,
				MinimumAcquisition: 0.7, MinimumConfidence: 0.5, MinimumRetention: 0.65,
				MinimumTransfer: 0.75, MinimumFluency: 0.7,
			},
		}},
		Activities: []aristutor.ActivityDefinition{{
			ID: "lesson:tiny:root", Version: "tiny@test", Kind: aristutor.ActivityLesson,
			Title: "Root", CourseID: "tiny", ReleaseID: "tiny@test", NodeID: "root",
			CapabilityTargets: []aristutor.CapabilityRef{{CourseID: "tiny", ReleaseID: "tiny@test", CapabilityID: "root-kp"}},
			Stages: []aristutor.ActivityStage{{
				ID: "practice", Kind: aristutor.StageAttempt, Title: "Root", EstimatedMinutes: 8,
				Novelty: aristutor.NoveltyAcquisition, Required: true,
			}},
			Support: aristutor.SupportPolicy{
				MaxAssistanceLevel: 3, AllowedKinds: []string{"hint", "explanation", "example"},
			},
			EstimatedMinutes: 8,
		}},
		Nodes: []aristutor.LessonNode{{
			ID: "root", Title: "Root", KnowledgePoints: []aristutor.KnowledgePoint{{
				ID: "root-kp", Title: "Root concept", Exposition: "Read", Example: "Example",
				Problems: []aristutor.Problem{
					{
						ID: "root-mc", Type: aristutor.ProblemMultipleChoice, Prompt: "Choose B",
						Choices: []aristutor.Choice{{ID: "A", Text: "No"}, {ID: "B", Text: "Yes"}}, CorrectAnswer: "B", ReservedForReview: &acquisition,
					},
					{
						ID: "root-review", Type: aristutor.ProblemMultipleChoice, Prompt: "Choose B after a delay",
						Choices: []aristutor.Choice{{ID: "A", Text: "No"}, {ID: "B", Text: "Yes"}}, CorrectAnswer: "B", ReservedForReview: &review,
					},
				},
			}},
		}},
	}
	data, err := json.Marshal(course)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(courseRoot, "tiny.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	handler, err := startTrajectoryHandler(t.TempDir(), courseRoot)
	if err != nil {
		t.Fatal(err)
	}
	trajectory := learnerTrajectory{
		Version: 1, Name: "tiny run", LearnerID: "learner", CourseID: "tiny",
		Steps: []learnerTrajectoryStep{
			{Action: "runtime_config"}, {Action: "catalog"}, {Action: "create_learner"},
			{Action: "generate_queue", MaxItems: 1}, {Action: "complete_next"},
			{Action: "assert_profile", MinReadyCapabilities: 1},
		},
	}
	runner := learnerTrajectoryRunner{api: "embedded://test", handler: handler, trajectory: trajectory}
	report, err := runner.run(false)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Passed || len(report.Steps) != len(trajectory.Steps) || report.Profile == nil {
		t.Fatalf("trajectory report = %+v", report)
	}
}

func TestCurrentTrajectoryReportSelectsTheReportedProblemScreen(t *testing.T) {
	work := aristutor.WorkItem{
		Queue: aristutor.LessonQueue{ID: "queue", SessionID: "session"},
		Item:  aristutor.QueueItem{Type: aristutor.QueueLesson, NodeID: "node"},
		Node: aristutor.LessonNode{ID: "node", KnowledgePoints: []aristutor.KnowledgePoint{{
			ID: "kp", Exposition: "lesson", Example: "example",
			Problems: []aristutor.Problem{{ID: "problem", Type: aristutor.ProblemWritten}},
		}}},
	}
	report := currentTrajectoryReport(work, learnerTrajectoryStep{PageKind: "problem", Message: "broken"})
	if report.ScreenIndex != 2 || report.KnowledgePointID != "kp" || report.ProblemID != "problem" || report.PageKind != "problem" {
		t.Fatalf("problem report = %+v", report)
	}
}

func TestCheckedInLearnerTrajectoriesValidate(t *testing.T) {
	directory := filepath.Join("..", "..", "trajectories", "learners")
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		trajectory, err := loadLearnerTrajectory(filepath.Join(directory, entry.Name()))
		if err != nil {
			t.Errorf("%s: %v", entry.Name(), err)
			continue
		}
		if err := trajectory.validate(); err != nil {
			t.Errorf("%s: %v", entry.Name(), err)
		}
		count++
	}
	if count < 9 {
		t.Fatalf("validated %d trajectories, want at least nine", count)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}
