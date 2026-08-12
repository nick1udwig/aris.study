package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aris.study/pkg/arisstudy"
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

func TestMigratePostgresRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	err := migratePostgres([]string{"--source-data", t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("migratePostgres() error = %v, want DATABASE_URL requirement", err)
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

func TestValidateServeSecurity(t *testing.T) {
	for _, test := range []struct {
		name          string
		addr          string
		secureCookies bool
		debugUI       bool
		wantError     bool
	}{
		{name: "loopback HTTP", addr: "127.0.0.1:8080"},
		{name: "loopback hostname", addr: "localhost.:8080"},
		{name: "zoned IPv6 loopback", addr: "[::1%lo]:8080"},
		{name: "public HTTPS deployment", addr: "0.0.0.0:8080", secureCookies: true},
		{name: "public insecure cookie", addr: "0.0.0.0:8080", wantError: true},
		{name: "implicit all interfaces insecure", addr: ":8080", wantError: true},
		{name: "public debug UI", addr: "0.0.0.0:8080", secureCookies: true, debugUI: true, wantError: true},
		{name: "invalid address", addr: "not-an-address", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := validateServeSecurity(test.addr, test.secureCookies, test.debugUI)
			if (err != nil) != test.wantError {
				t.Fatalf("validateServeSecurity(%q, %t, %t) error = %v, wantError=%t", test.addr, test.secureCookies, test.debugUI, err, test.wantError)
			}
		})
	}
}

func TestResolvedBillingPublicURL(t *testing.T) {
	if got := resolvedBillingPublicURL("development", "", "127.0.0.1:9090"); got != "http://127.0.0.1:9090" {
		t.Fatalf("development public URL = %q", got)
	}
	if got := resolvedBillingPublicURL("staging", "", "127.0.0.1:9090"); got != "" {
		t.Fatalf("staging public URL = %q, want empty so Stripe validation requires it", got)
	}
	if got := resolvedBillingPublicURL("production", " https://learn.example.com/path/ ", "127.0.0.1:9090"); got != "https://learn.example.com/path/" {
		t.Fatalf("configured public URL = %q", got)
	}
}

func TestCreateLearnerRegistersPasswordAccountThroughAdminRoute(t *testing.T) {
	original := http.DefaultClient
	defer func() { http.DefaultClient = original }()
	t.Setenv("ARIS_STUDY_TOKEN", "system-admin-token")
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

func TestCreateLearnerHashesRawPasswordBeforeSending(t *testing.T) {
	original := http.DefaultClient
	defer func() { http.DefaultClient = original }()
	rawPassword := "correct horse battery staple"
	digest := sha256.Sum256([]byte(rawPassword))
	wantHash := hex.EncodeToString(digest[:])
	var gotBody map[string]string
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if err := json.NewDecoder(request.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(strings.NewReader(`{"username":"learner","learner_id":"learner"}`)),
			Header:     make(http.Header),
		}, nil
	})}
	if err := createLearner([]string{"learner", rawPassword, "--raw-password", "--api", "http://example.test"}); err != nil {
		t.Fatal(err)
	}
	if gotBody["password_hash"] != wantHash {
		t.Fatalf("password_hash = %q, want SHA-256 %q", gotBody["password_hash"], wantHash)
	}
	if gotBody["password_hash"] == rawPassword {
		t.Fatal("raw password was sent to the server")
	}
}

func TestBuildWorkScreensMatchesFrontendRetrievalMode(t *testing.T) {
	node := arisstudy.LessonNode{KnowledgePoints: []arisstudy.KnowledgePoint{{
		ID: "kp", Exposition: "lesson", Example: "example one", Examples: []string{"example two"},
		Problems: []arisstudy.Problem{{ID: "one"}, {ID: "two"}},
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
	if _, _, err := finishWorkItemWithLookup("http://example.test", "learner", "course", "session", arisstudy.QueueItem{Type: arisstudy.QueueReview, NodeID: "node"}, 1, 1, true); err != nil {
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
	course := arisstudy.Course{
		SchemaVersion: arisstudy.CourseSchemaVersion,
		ID:            "tiny", ReleaseID: "tiny@test", Title: "Tiny course",
		Capabilities: []arisstudy.Capability{{
			Ref:  arisstudy.CapabilityRef{CourseID: "tiny", ReleaseID: "tiny@test", CapabilityID: "root-kp"},
			Type: arisstudy.CapabilityKnowledgePoint, Title: "Root concept",
			RollupNode: arisstudy.NodeRef{CourseID: "tiny", NodeID: "root"},
			Criteria: []arisstudy.CapabilityCriterion{{
				ID: "correctness", Title: "Correctness", Description: "Demonstrates the authored capability.", MinimumScore: 0.7,
			}},
			EvidencePolicy: arisstudy.CapabilityEvidencePolicy{
				MinimumReadyObservations: 1, MinimumIndependentConfirmations: 1,
				MinimumAcquisition: 0.7, MinimumConfidence: 0.5, MinimumRetention: 0.65,
				MinimumTransfer: 0.75, MinimumFluency: 0.7,
			},
		}},
		Activities: []arisstudy.ActivityDefinition{{
			ID: "lesson:tiny:root", Version: "tiny@test", Kind: arisstudy.ActivityLesson,
			Title: "Root", CourseID: "tiny", ReleaseID: "tiny@test", NodeID: "root",
			CapabilityTargets: []arisstudy.CapabilityRef{{CourseID: "tiny", ReleaseID: "tiny@test", CapabilityID: "root-kp"}},
			Stages: []arisstudy.ActivityStage{{
				ID: "practice", Kind: arisstudy.StageAttempt, Title: "Root", EstimatedMinutes: 8,
				Novelty: arisstudy.NoveltyAcquisition, Required: true,
			}},
			Support: arisstudy.SupportPolicy{
				MaxAssistanceLevel: 3, AllowedKinds: []string{"hint", "explanation", "example"},
			},
			EstimatedMinutes: 8,
		}},
		Nodes: []arisstudy.LessonNode{{
			ID: "root", Title: "Root", KnowledgePoints: []arisstudy.KnowledgePoint{{
				ID: "root-kp", Title: "Root concept", Exposition: "Read", Example: "Example",
				Problems: []arisstudy.Problem{
					{
						ID: "root-mc", Type: arisstudy.ProblemMultipleChoice, Prompt: "Choose B",
						Choices: []arisstudy.Choice{{ID: "A", Text: "No"}, {ID: "B", Text: "Yes"}}, CorrectAnswer: "B", ReservedForReview: &acquisition,
					},
					{
						ID: "root-review", Type: arisstudy.ProblemMultipleChoice, Prompt: "Choose B after a delay",
						Choices: []arisstudy.Choice{{ID: "A", Text: "No"}, {ID: "B", Text: "Yes"}}, CorrectAnswer: "B", ReservedForReview: &review,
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
	work := arisstudy.WorkItem{
		Queue: arisstudy.LessonQueue{ID: "queue", SessionID: "session"},
		Item:  arisstudy.QueueItem{Type: arisstudy.QueueLesson, NodeID: "node"},
		Node: arisstudy.LessonNode{ID: "node", KnowledgePoints: []arisstudy.KnowledgePoint{{
			ID: "kp", Exposition: "lesson", Example: "example",
			Problems: []arisstudy.Problem{{ID: "problem", Type: arisstudy.ProblemWritten}},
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
