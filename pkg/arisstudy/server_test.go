package arisstudy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHTTPHandlerServesLearnerFrontendAndAPI(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/index.html", []byte("<h1>aris.study learner app</h1>"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "src"), 0o755); err != nil {
		t.Fatalf("Mkdir(src) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "styles.css"), []byte("body { color: black; }"), 0o644); err != nil {
		t.Fatalf("WriteFile(styles) error = %v", err)
	}
	service := NewService(newTestStore(t), stubPlanner{})
	handler := NewHTTPHandlerWithFrontend(service, dir)

	frontend := httptest.NewRecorder()
	handler.ServeHTTP(frontend, httptest.NewRequest(http.MethodGet, "/", nil))
	if frontend.Code != http.StatusOK || !bytes.Contains(frontend.Body.Bytes(), []byte("aris.study learner app")) {
		t.Fatalf("frontend response = %d %q", frontend.Code, frontend.Body.String())
	}
	if got := frontend.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("frontend Cache-Control = %q, want no-cache", got)
	}
	if got := frontend.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("frontend X-Content-Type-Options = %q", got)
	}
	if got := frontend.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Fatalf("frontend X-Frame-Options = %q", got)
	}
	if got := frontend.Header().Get("Content-Security-Policy"); !strings.Contains(got, "frame-ancestors 'self'") {
		t.Fatalf("frontend Content-Security-Policy = %q", got)
	}
	if got := frontend.Header().Get("Referrer-Policy"); got != "same-origin" {
		t.Fatalf("frontend Referrer-Policy = %q", got)
	}

	stylesheet := httptest.NewRecorder()
	handler.ServeHTTP(stylesheet, httptest.NewRequest(http.MethodGet, "/src/styles.css?v=current", nil))
	if stylesheet.Code != http.StatusOK || !strings.Contains(stylesheet.Body.String(), "color: black") {
		t.Fatalf("stylesheet response = %d %q", stylesheet.Code, stylesheet.Body.String())
	}
	if got := stylesheet.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("stylesheet Cache-Control = %q, want no-cache", got)
	}

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK || !bytes.Contains(health.Body.Bytes(), []byte(`"status":"ok"`)) {
		t.Fatalf("health response = %d %q", health.Code, health.Body.String())
	}
}

func TestHTTPHandlerServesOnlyRegisteredFrontendVendorPackages(t *testing.T) {
	root := t.TempDir()
	frontendDir := filepath.Join(root, "frontends", "learn")
	if err := os.MkdirAll(frontendDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(frontend) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(frontendDir, "index.html"), []byte("learner"), 0o644); err != nil {
		t.Fatalf("WriteFile(index) error = %v", err)
	}
	markedDir := filepath.Join(root, "node_modules", "marked", "lib")
	if err := os.MkdirAll(markedDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(marked) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(markedDir, "marked.esm.js"), []byte("export const marked = {};"), 0o644); err != nil {
		t.Fatalf("WriteFile(marked) error = %v", err)
	}
	nobleDir := filepath.Join(root, "node_modules", "@noble", "hashes")
	if err := os.MkdirAll(nobleDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(noble) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(nobleDir, "sha2.js"), []byte("export const sha256 = {};"), 0o644); err != nil {
		t.Fatalf("WriteFile(noble) error = %v", err)
	}

	handler := NewHTTPHandlerWithFrontend(NewService(newTestStore(t), stubPlanner{}), frontendDir)
	allowed := httptest.NewRecorder()
	handler.ServeHTTP(allowed, httptest.NewRequest(http.MethodGet, "/vendor/marked/lib/marked.esm.js", nil))
	if allowed.Code != http.StatusOK || !strings.Contains(allowed.Body.String(), "export const marked") {
		t.Fatalf("registered vendor response = %d %q", allowed.Code, allowed.Body.String())
	}
	noble := httptest.NewRecorder()
	handler.ServeHTTP(noble, httptest.NewRequest(http.MethodGet, "/vendor/@noble/hashes/sha2.js", nil))
	if noble.Code != http.StatusOK || !strings.Contains(noble.Body.String(), "export const sha256") {
		t.Fatalf("scoped vendor response = %d %q", noble.Code, noble.Body.String())
	}

	unregistered := httptest.NewRecorder()
	handler.ServeHTTP(unregistered, httptest.NewRequest(http.MethodGet, "/vendor/unregistered/package.js", nil))
	if unregistered.Code != http.StatusNotFound {
		t.Fatalf("unregistered vendor status = %d, want 404", unregistered.Code)
	}
}

func TestCourseCatalogOmitsAssessmentAndLessonContent(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	recorder := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/catalog", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("catalog status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	body := recorder.Body.String()
	for _, forbidden := range []string{"correct_answer", "sample_answer", "problems", "exposition", "questions"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("catalog should omit learner content, found %q", forbidden)
		}
	}
	for _, required := range []string{"The Math Academy Way", "Active Learning", "Learning must require the learner"} {
		if !strings.Contains(body, required) {
			t.Fatalf("catalog should retain browsing metadata, missing %q", required)
		}
	}
}

func TestDebugRuntimeAndRawNodeAreGated(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	handler := newAuthorizedTestHandler(t, service)

	config := httptest.NewRecorder()
	handler.ServeHTTP(config, httptest.NewRequest(http.MethodGet, "/runtime-config", nil))
	if config.Code != http.StatusOK || !strings.Contains(config.Body.String(), `"debug_ui":false`) {
		t.Fatalf("runtime config = %d %q", config.Code, config.Body.String())
	}
	if strings.Contains(config.Body.String(), "graph_viewer_url") {
		t.Fatalf("runtime config unexpectedly exposes graph viewer = %q", config.Body.String())
	}
	blocked := httptest.NewRecorder()
	handler.ServeHTTP(blocked, httptest.NewRequest(http.MethodGet, "/debug/node?course=tmaw&node=active-learning", nil))
	if blocked.Code != http.StatusNotFound {
		t.Fatalf("debug endpoint status = %d, want 404 while disabled", blocked.Code)
	}

	service.DebugUI = true
	service.GraphViewerURL = "http://127.0.0.1:5174"
	handler = newAuthorizedTestHandler(t, service)
	debugConfig := httptest.NewRecorder()
	handler.ServeHTTP(debugConfig, httptest.NewRequest(http.MethodGet, "/runtime-config", nil))
	if debugConfig.Code != http.StatusOK || !strings.Contains(debugConfig.Body.String(), `"graph_viewer_url":"http://127.0.0.1:5174"`) {
		t.Fatalf("debug runtime config = %d %q", debugConfig.Code, debugConfig.Body.String())
	}
	raw := httptest.NewRecorder()
	handler.ServeHTTP(raw, httptest.NewRequest(http.MethodGet, "/debug/node?course=tmaw&node=active-learning", nil))
	if raw.Code != http.StatusOK || !strings.Contains(raw.Body.String(), "correct_answer") || !strings.Contains(raw.Body.String(), "rubric") {
		t.Fatalf("debug node = %d %q, want unredacted assessment data", raw.Code, raw.Body.String())
	}
}

func TestDiagnosticDeleteCancelsPlacement(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearner("reader"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDiagnostic("reader", "tmaw", 3); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodDelete, "/learners/reader/courses/tmaw/diagnostic", nil)
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"status":"cancelled"`) {
		t.Fatalf("cancel diagnostic response = %d %q", recorder.Code, recorder.Body.String())
	}
	work, err := service.NextWorkItem("reader", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if work.Item.Type != QueueLesson {
		t.Fatalf("next work type = %q, want lesson", work.Item.Type)
	}
}

func TestDebugReviewCanRunBeforeDueDate(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	service.DebugUI = true
	if _, err := service.CreateLearner("reader"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	_, err := service.RecordLessonCompleted("reader", "tmaw", "session", "active-learning", 2, 2)
	if err != nil {
		t.Fatalf("RecordLessonCompleted() error = %v", err)
	}
	observedAt := time.Now().UTC()
	appendTestCapabilityEvidence(t, store, "reader", "tmaw", "tmaw@test", "session", "active-learning", "active-learning-core", observedAt)
	profile, err := service.Learner("reader")
	if err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	if state := profile.CapabilityState[reference.QualifiedID()]; state.NextReviewAt.IsZero() || !state.NextReviewAt.After(observedAt) {
		t.Fatalf("scheduled capability review = %+v, want future due date", state)
	}

	body := bytes.NewBufferString(`{"node_id":"active-learning"}`)
	recorder := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/learners/reader/courses/tmaw/debug-review", body))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("debug review status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	work, err := service.NextWorkItem("reader", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem() forced review error = %v", err)
	}
	if work.Item.Type != QueueReview || work.Item.NodeID != "active-learning" || !work.Item.DebugForce {
		t.Fatalf("forced review item = %+v", work.Item)
	}
}

func TestDebugReviewSerializesWithLocalQueueCreation(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	service.DebugUI = true
	if _, err := service.CreateLearner("reader"); err != nil {
		t.Fatal(err)
	}
	appendTestCapabilityEvidence(
		t, store, "reader", "tmaw", "tmaw@test", "session",
		"active-learning", "active-learning-core", time.Now().UTC(),
	)

	type debugReviewResult struct {
		queue LessonQueue
		err   error
	}
	started := make(chan struct{})
	result := make(chan debugReviewResult, 1)
	service.queues.mu.Lock()
	go func() {
		close(started)
		queue, err := service.StartDebugReviewNow("reader", "tmaw", "active-learning")
		result <- debugReviewResult{queue: queue, err: err}
	}()
	<-started
	select {
	case outcome := <-result:
		service.queues.mu.Unlock()
		t.Fatalf("debug review bypassed queue coordinator: queue=%+v error=%v", outcome.queue, outcome.err)
	case <-time.After(50 * time.Millisecond):
		service.queues.mu.Unlock()
	}

	outcome := <-result
	if outcome.err != nil {
		t.Fatalf("StartDebugReviewNow() error = %v", outcome.err)
	}
	floor, err := service.EnsureQueueFloor("reader", "tmaw")
	if err != nil {
		t.Fatalf("EnsureQueueFloor() error = %v", err)
	}
	if floor.ID != outcome.queue.ID || len(floor.Items) != 1 || !floor.Items[0].DebugForce {
		t.Fatalf("queue floor replaced forced review: debug=%+v floor=%+v", outcome.queue, floor)
	}
}

func TestDebugProblemSkipIsGatedAndNeverCallsEvaluator(t *testing.T) {
	store := newTestStore(t)
	planner := stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root"}}}
	evaluator := &recordingAnswerEvaluator{}
	service := NewService(store, planner)
	service.Evaluator = evaluator
	if _, err := service.CreateLearner("reader"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "reader", CourseID: "tmaw", Seed: 4, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	payload := []byte(fmt.Sprintf(`{
		"session_id":%q,
		"queue_id":%q,
		"node_id":"active-learning",
		"knowledge_point_id":"active-learning-core",
		"problem_id":"active-learning-core-mc1"
	}`, queue.SessionID, queue.ID))

	blocked := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(blocked, httptest.NewRequest(http.MethodPost, "/learners/reader/courses/tmaw/debug-skip-problem", bytes.NewReader(payload)))
	if blocked.Code != http.StatusNotFound {
		t.Fatalf("disabled debug skip status = %d, want 404", blocked.Code)
	}

	service.DebugUI = true
	accepted := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(accepted, httptest.NewRequest(http.MethodPost, "/learners/reader/courses/tmaw/debug-skip-problem", bytes.NewReader(payload)))
	if accepted.Code != http.StatusOK || !strings.Contains(accepted.Body.String(), `"evaluator":"debug-skip"`) {
		t.Fatalf("debug skip response = %d %q", accepted.Code, accepted.Body.String())
	}
	if evaluator.calls != 0 {
		t.Fatalf("evaluator calls = %d, want zero", evaluator.calls)
	}
	profile, err := service.Learner("reader")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	position := workPositionFrom(profile, "tmaw", queue.ID, "active-learning")
	if !hasCompletedProblem(position.CompletedProblems, "active-learning-core", "active-learning-core-mc1") {
		t.Fatalf("completed problems = %+v, want skipped problem", position.CompletedProblems)
	}
}

func TestCourseMediaEndpointServesDeclaredAssociatedFile(t *testing.T) {
	courseRoot := t.TempDir()
	topicDir := filepath.Join(courseRoot, "media")
	assetPath := filepath.Join(topicDir, "assets", "diagram.svg")
	if err := os.MkdirAll(filepath.Dir(assetPath), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(assetPath, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><text>rate</text></svg>`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	interactivePath := filepath.Join(topicDir, "assets", "plot.html")
	if err := os.WriteFile(interactivePath, []byte(`<button>move point</button><script>document.body.dataset.ready="yes"</script>`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	course := reidentifyTestCourse(MathAcademyWayCourse(), "media-course")
	course.MediaAssets = []MediaAsset{
		{ID: "diagram", Kind: MediaImage, Src: "assets/diagram.svg", MIMEType: "image/svg+xml"},
		{ID: "interactive-plot", Kind: MediaInteractive, Src: "assets/plot.html", MIMEType: "text/html", FallbackAssetID: "diagram"},
	}
	writeTestCourse(t, filepath.Join(topicDir, "media-sol-u-v0.json"), course)
	service := NewService(NewStoreWithCourseRoot(t.TempDir(), courseRoot), stubPlanner{})

	recorder := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/courses/media-course/media/diagram", nil))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(recorder.Body.String(), "rate") {
		t.Fatalf("media response = %d type=%q body=%q", recorder.Code, recorder.Header().Get("Content-Type"), recorder.Body.String())
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("media response missing nosniff header")
	}

	interactive := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(interactive, httptest.NewRequest(http.MethodGet, "/courses/media-course/media/interactive-plot", nil))
	if interactive.Code != http.StatusOK || !strings.Contains(interactive.Header().Get("Content-Security-Policy"), "sandbox allow-scripts") || !strings.Contains(interactive.Header().Get("Content-Security-Policy"), "connect-src 'none'") || !strings.Contains(interactive.Header().Get("Content-Security-Policy"), "frame-ancestors 'self'") {
		t.Fatalf("interactive response = %d csp=%q", interactive.Code, interactive.Header().Get("Content-Security-Policy"))
	}
}

func TestLearnerFacingNodeRedactsAssessmentAnswersWithoutMutatingCourse(t *testing.T) {
	original := LessonNode{KnowledgePoints: []KnowledgePoint{{Problems: []Problem{{
		Prompt:        "What is x?",
		CorrectAnswer: "B",
		Rubric:        "Must say x is 4.",
		SampleAnswer:  "x = 4",
	}}}}}
	visible := learnerFacingNode(original)
	problem := visible.KnowledgePoints[0].Problems[0]
	if problem.Prompt != "What is x?" || problem.CorrectAnswer != "" || problem.Rubric != "" || problem.SampleAnswer != "" {
		t.Fatalf("learner-facing problem = %+v, want prompt without assessment answers", problem)
	}
	stored := original.KnowledgePoints[0].Problems[0]
	if stored.CorrectAnswer != "B" || stored.Rubric == "" || stored.SampleAnswer == "" {
		t.Fatalf("source problem was mutated: %+v", stored)
	}
}

func TestGeneralTutorEndpoint(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{answer: "Choose a course that matches what you want to understand."}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	body := bytes.NewBufferString(`{"question":"What can I learn here?"}`)
	req := httptest.NewRequest(http.MethodPost, "/learners/reader/ask", body)
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("ask status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if !bytes.Contains(recorder.Body.Bytes(), []byte(tutor.answer)) {
		t.Fatalf("ask body = %q, want tutor answer", recorder.Body.String())
	}
	if tutor.last.Question.LearnerID != "reader" || tutor.last.Question.NodeID != "" {
		t.Fatalf("tutor request = %+v, want reader general context", tutor.last.Question)
	}
}

func TestReportEndpointLogsLearnerMessageAsError(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	var logs bytes.Buffer
	service.Logger = NewLogger(LogDebug, &logs)
	body := bytes.NewBufferString(`{
		"session_id":"session-1",
		"queue_id":"queue-1",
		"node_id":"active-learning",
		"knowledge_point_id":"active-learning-core",
		"problem_id":"active-learning-core-mc1",
		"screen_index":2,
		"page_kind":"problem",
		"message":"This question has two reasonable readings."
	}`)
	req := httptest.NewRequest(http.MethodPost, "/learners/reader/courses/tmaw/report", body)
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, req)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("report status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"id":"report_evt_`) {
		t.Fatalf("report response should return a triage id: %s", recorder.Body.String())
	}
	logOutput := logs.String()
	for _, required := range []string{"ERROR", "learner page report", "learner=reader", "course=tmaw", "page_kind=problem", `message="This question has two reasonable readings."`} {
		if !strings.Contains(logOutput, required) {
			t.Fatalf("report log missing %q: %s", required, logOutput)
		}
	}
}

func TestFinishEndpointGeneratesNextQueueInBackground(t *testing.T) {
	store := newTestStore(t)
	planner := &sequencePlanner{items: [][]QueueItem{
		{{Type: QueueLesson, NodeID: "active-learning", Reason: "initial root"}},
		{{Type: QueueLesson, NodeID: "direct-instruction", Reason: "next root"}},
	}}
	service := NewService(store, planner)
	service.Evaluator = &recordingAnswerEvaluator{evaluation: satisfactoryTestAnswerEvaluation()}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 3, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	for _, attempt := range []AnswerSubmission{
		{LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID, NodeID: "active-learning", KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1", Answer: "B", DurationMS: 10_000},
		{LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID, NodeID: "active-learning", KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-written1", Answer: "Close the text and explain it", DurationMS: 20_000},
	} {
		if _, err := service.SubmitAnswer(context.Background(), attempt); err != nil {
			t.Fatalf("SubmitAnswer() error = %v", err)
		}
	}
	body, err := json.Marshal(map[string]any{
		"session_id": queue.SessionID,
		"item":       queue.Items[0],
		"correct":    2,
		"total":      2,
	})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/learners/learner/courses/tmaw/finish", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("finish status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		recent, err := service.RecentQueue("learner", "tmaw")
		if err == nil && recent.ID != queue.ID && len(recent.Items) == 1 && recent.Items[0].NodeID == "direct-instruction" {
			service.WaitForQueueReplenishments()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	recent, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		t.Fatalf("RecentQueue() error = %v", err)
	}
	t.Fatalf("recent queue = %+v, want regenerated direct-instruction queue", recent)
}

func TestLessonBetEndpointReturnsChallengeWork(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 47, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"session_id":   queue.SessionID,
		"queue_id":     queue.ID,
		"node_id":      "active-learning",
		"screen_index": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/learners/learner/courses/tmaw/bet", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("lesson bet status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var work WorkItem
	if err := json.Unmarshal(recorder.Body.Bytes(), &work); err != nil {
		t.Fatal(err)
	}
	if work.LessonBet == nil || len(work.LessonBet.SelectedProblems) != 2 || problemCount(work.Node) != 2 {
		t.Fatalf("lesson bet work = %+v problems=%d, want two-problem challenge", work.LessonBet, problemCount(work.Node))
	}
}

func TestNextEndpointReturnsLocalItemThenAppendsPlannerItemsAsync(t *testing.T) {
	store := newTestStore(t)
	planner := &blockingComplementPlanner{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	recorder := httptest.NewRecorder()
	newAuthorizedTestHandler(t, service).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/learners/learner/courses/tmaw/next", nil))
	if recorder.Code != http.StatusOK {
		close(planner.release)
		t.Fatalf("next status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var work WorkItem
	if err := json.Unmarshal(recorder.Body.Bytes(), &work); err != nil {
		close(planner.release)
		t.Fatalf("decode next response: %v", err)
	}
	if len(work.Queue.Items) != 1 {
		close(planner.release)
		t.Fatalf("synchronous queue items = %+v, want one local item", work.Queue.Items)
	}
	select {
	case <-planner.started:
	case <-time.After(time.Second):
		close(planner.release)
		t.Fatal("planner did not start asynchronously")
	}
	before, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		close(planner.release)
		t.Fatalf("RecentQueue() before release error = %v", err)
	}
	if before.ID != work.Queue.ID || len(before.Items) != 1 {
		close(planner.release)
		t.Fatalf("queue while planner blocked = %+v", before)
	}
	close(planner.release)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		after, err := service.RecentQueue("learner", "tmaw")
		if err == nil && after.ID == work.Queue.ID && len(after.Items) == 2 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	after, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		t.Fatalf("RecentQueue() after release error = %v", err)
	}
	t.Fatalf("async replenished queue = %+v, want same id and two items", after)
}

func TestBackgroundReplenishmentRetriesInvalidPlannerQueue(t *testing.T) {
	store := newTestStore(t)
	planner := &sequencePlanner{items: [][]QueueItem{
		{{Type: QueueLesson, Reason: "missing node id"}},
		{{Type: QueueLesson, NodeID: "direct-instruction", Reason: "valid retry"}},
	}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	initial, err := service.EnsureQueueFloor("learner", "tmaw")
	if err != nil {
		t.Fatalf("EnsureQueueFloor() error = %v", err)
	}
	validNode := ID("active-learning")
	if initial.Items[0].NodeID == validNode {
		validNode = "direct-instruction"
	}
	planner.items[1][0].NodeID = validNode

	api := httpAPI{service: service}
	api.replenishQueueIfLowAsync("learner", "tmaw")
	service.WaitForQueueReplenishments()

	planner.mu.Lock()
	calls := planner.calls
	planner.mu.Unlock()
	if calls != 2 {
		t.Fatalf("planner calls = %d, want one validation retry", calls)
	}
	recent, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		t.Fatalf("RecentQueue() error = %v", err)
	}
	if recent.ID != initial.ID || len(recent.Items) != 2 || recent.Items[1].NodeID != validNode {
		t.Fatalf("retried queue = %+v, want valid planner complement on original local queue", recent)
	}
}

type sequencePlanner struct {
	mu    sync.Mutex
	calls int
	items [][]QueueItem
}

type blockingComplementPlanner struct {
	started chan struct{}
	release chan struct{}
}

func (p *blockingComplementPlanner) PlanQueue(ctx context.Context, req PlanRequest) (LessonQueue, error) {
	select {
	case p.started <- struct{}{}:
	default:
	}
	select {
	case <-p.release:
	case <-ctx.Done():
		return LessonQueue{}, ctx.Err()
	}
	existing := ID("")
	if queue, ok := req.Learner.Queues[req.Course.ID]; ok && len(queue.Items) > 0 {
		existing = queue.Items[0].NodeID
	}
	nodeID := ID("active-learning")
	if existing == nodeID {
		nodeID = "direct-instruction"
	}
	return LessonQueue{
		CourseID:  req.Course.ID,
		SessionID: req.SessionID,
		Seed:      req.Seed,
		CreatedAt: req.RequestedAt,
		Items: []QueueItem{{
			Type:   QueueLesson,
			NodeID: nodeID,
			Reason: "dissimilar frontier complement",
		}},
		AgentTrace: AgentTrace{Provider: "blocking-complement", At: req.RequestedAt},
	}, nil
}

func (p *sequencePlanner) PlanQueue(_ context.Context, req PlanRequest) (LessonQueue, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	index := p.calls
	p.calls++
	if index >= len(p.items) {
		index = len(p.items) - 1
	}
	return LessonQueue{
		ID:        ID(fmt.Sprintf("queue_sequence_%d", index)),
		CourseID:  req.Course.ID,
		SessionID: req.SessionID,
		Seed:      req.Seed,
		CreatedAt: req.RequestedAt,
		Items:     p.items[index],
		AgentTrace: AgentTrace{
			Provider: "sequence-stub",
			At:       req.RequestedAt,
		},
	}, nil
}
