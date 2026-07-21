package aristutor

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProtectedLearnerRoutesRequireIdentityAndIsolateLearners(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateLearnerInTenant("grace", "school-two"); err != nil {
		t.Fatal(err)
	}
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	unauthenticated := httptest.NewRecorder()
	handler.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/learners/ada", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want %d", unauthenticated.Code, http.StatusUnauthorized)
	}

	owned := httptest.NewRecorder()
	handler.ServeHTTP(owned, authenticatedRequest(http.MethodGet, "/learners/ada", nil, "ada-token", ""))
	if owned.Code != http.StatusOK {
		t.Fatalf("owned learner status = %d body=%s", owned.Code, owned.Body.String())
	}

	crossLearner := httptest.NewRecorder()
	handler.ServeHTTP(crossLearner, authenticatedRequest(http.MethodGet, "/learners/grace", nil, "ada-token", ""))
	if crossLearner.Code != http.StatusForbidden {
		t.Fatalf("cross learner status = %d, want %d", crossLearner.Code, http.StatusForbidden)
	}

	crossTenantEducator := httptest.NewRecorder()
	handler.ServeHTTP(crossTenantEducator, authenticatedRequest(http.MethodGet, "/learners/grace", nil, "educator-one-token", ""))
	if crossTenantEducator.Code != http.StatusForbidden {
		t.Fatalf("cross tenant educator status = %d, want %d", crossTenantEducator.Code, http.StatusForbidden)
	}
}

func TestLearnerCourseRepresentationsNeverExposeAnswers(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	learnerResponse := httptest.NewRecorder()
	handler.ServeHTTP(learnerResponse, httptest.NewRequest(http.MethodGet, "/courses/tmaw", nil))
	if learnerResponse.Code != http.StatusOK {
		t.Fatalf("learner course status = %d body=%s", learnerResponse.Code, learnerResponse.Body.String())
	}
	var safe Course
	if err := json.Unmarshal(learnerResponse.Body.Bytes(), &safe); err != nil {
		t.Fatal(err)
	}
	assertCourseAnswersHidden(t, safe)

	adminResponse := httptest.NewRecorder()
	handler.ServeHTTP(adminResponse, authenticatedRequest(http.MethodGet, "/admin/courses/tmaw", nil, "system-token", ""))
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("admin course status = %d body=%s", adminResponse.Code, adminResponse.Body.String())
	}
	var raw Course
	if err := json.Unmarshal(adminResponse.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if !courseContainsAnswer(raw) {
		t.Fatal("admin course omitted every answer key")
	}

	learnerAdminAttempt := httptest.NewRecorder()
	handler.ServeHTTP(learnerAdminAttempt, authenticatedRequest(http.MethodGet, "/admin/courses/tmaw", nil, "ada-token", ""))
	if learnerAdminAttempt.Code != http.StatusForbidden {
		t.Fatalf("learner admin status = %d, want %d", learnerAdminAttempt.Code, http.StatusForbidden)
	}
}

func TestDebugUIAllowsLearnerOwnedDebugRoutes(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root"}}})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateLearnerInTenant("grace", "school-one"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "ada", CourseID: "tmaw", Seed: 4, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(AnswerSubmission{
		SessionID: queue.SessionID, QueueID: queue.ID, NodeID: "active-learning",
		KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1",
	})
	if err != nil {
		t.Fatal(err)
	}
	service.Authenticator = testAuthenticator(t)

	disabled := httptest.NewRecorder()
	NewHTTPHandler(service).ServeHTTP(disabled, authenticatedRequest(
		http.MethodPost,
		"/learners/ada/courses/tmaw/debug-skip-problem",
		bytes.NewBuffer(payload), "ada-token", "debug-skip-disabled",
	))
	if disabled.Code != http.StatusForbidden {
		t.Fatalf("disabled learner debug skip status = %d, want %d", disabled.Code, http.StatusForbidden)
	}

	service.DebugUI = true
	handler := NewHTTPHandler(service)
	accepted := httptest.NewRecorder()
	handler.ServeHTTP(accepted, authenticatedRequest(
		http.MethodPost,
		"/learners/ada/courses/tmaw/debug-skip-problem",
		bytes.NewBuffer(payload), "ada-token", "debug-skip-enabled",
	))
	if accepted.Code != http.StatusOK || !bytes.Contains(accepted.Body.Bytes(), []byte(`"evaluator":"debug-skip"`)) {
		t.Fatalf("enabled learner debug skip = %d %q", accepted.Code, accepted.Body.String())
	}

	crossLearner := httptest.NewRecorder()
	handler.ServeHTTP(crossLearner, authenticatedRequest(
		http.MethodPost,
		"/learners/grace/courses/tmaw/debug-skip-problem",
		bytes.NewBuffer(payload), "ada-token", "debug-skip-cross-learner",
	))
	if crossLearner.Code != http.StatusForbidden {
		t.Fatalf("cross-learner debug skip status = %d, want %d", crossLearner.Code, http.StatusForbidden)
	}

	rawNode := httptest.NewRecorder()
	handler.ServeHTTP(rawNode, authenticatedRequest(
		http.MethodGet, "/debug/node?course=tmaw&node=active-learning", nil, "ada-token", "",
	))
	if rawNode.Code != http.StatusOK || !bytes.Contains(rawNode.Body.Bytes(), []byte("correct_answer")) {
		t.Fatalf("learner raw debug node = %d %q", rawNode.Code, rawNode.Body.String())
	}

	educatorDebug := httptest.NewRecorder()
	handler.ServeHTTP(educatorDebug, authenticatedRequest(
		http.MethodGet, "/debug/node?course=tmaw&node=active-learning", nil, "educator-one-token", "",
	))
	if educatorDebug.Code != http.StatusForbidden {
		t.Fatalf("educator debug node status = %d, want %d", educatorDebug.Code, http.StatusForbidden)
	}
}

func TestMutationsRequireAndReplayIdempotencyKeys(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, authenticatedRequest(http.MethodPost, "/learners/ada", nil, "ada-token", ""))
	if missing.Code != http.StatusPreconditionRequired {
		t.Fatalf("missing key status = %d, want %d", missing.Code, http.StatusPreconditionRequired)
	}

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, authenticatedRequest(http.MethodPost, "/learners/ada", nil, "ada-token", "create-ada"))
	if first.Code != http.StatusCreated {
		t.Fatalf("first status = %d body=%s", first.Code, first.Body.String())
	}
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, authenticatedRequest(http.MethodPost, "/learners/ada", nil, "ada-token", "create-ada"))
	if second.Code != http.StatusCreated || second.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay status=%d replay=%q body=%s", second.Code, second.Header().Get("Idempotent-Replayed"), second.Body.String())
	}
	if first.Body.String() != second.Body.String() {
		t.Fatalf("replayed body differs\nfirst=%s\nsecond=%s", first.Body.String(), second.Body.String())
	}
	events, err := store.EventsForLearner("ada")
	if err != nil {
		t.Fatal(err)
	}
	created := 0
	for _, event := range events {
		if event.Type == EventLearnerCreated {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("learner-created events = %d, want 1", created)
	}

	conflict := httptest.NewRecorder()
	handler.ServeHTTP(conflict, authenticatedRequest(http.MethodPost, "/learners/ada", bytes.NewBufferString("{}"), "ada-token", "create-ada"))
	if conflict.Code != http.StatusConflict {
		t.Fatalf("changed request status = %d, want %d", conflict.Code, http.StatusConflict)
	}
}

func testAuthenticator(t *testing.T) StaticTokenAuthenticator {
	t.Helper()
	authenticator, err := NewStaticTokenAuthenticator([]StaticTokenEntry{
		{Token: "ada-token", Principal: Principal{ID: "ada-principal", Role: RoleLearner, TenantID: "school-one", LearnerID: "ada"}},
		{Token: "educator-one-token", Principal: Principal{ID: "educator-one", Role: RoleEducator, TenantID: "school-one"}},
		{Token: "content-admin-token", Principal: Principal{ID: "content-admin", Role: RoleContentAdmin, TenantID: "school-one"}},
		{Token: "system-token", Principal: Principal{ID: "system", Role: RoleSystemAdmin, TenantID: "system"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return authenticator
}

func authenticatedRequest(method, path string, body *bytes.Buffer, token, idempotencyKey string) *http.Request {
	var request *http.Request
	if body == nil {
		request = httptest.NewRequest(method, path, nil)
	} else {
		request = httptest.NewRequest(method, path, body)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	if idempotencyKey != "" {
		request.Header.Set("Idempotency-Key", idempotencyKey)
	}
	return request
}

func assertCourseAnswersHidden(t *testing.T, course Course) {
	t.Helper()
	for _, node := range course.Nodes {
		for _, knowledgePoint := range node.KnowledgePoints {
			for _, problem := range knowledgePoint.Problems {
				if problem.CorrectAnswer != "" || problem.Rubric != "" || problem.SampleAnswer != "" {
					t.Fatalf("learner course exposed assessment secret in problem %q", problem.ID)
				}
			}
		}
	}
}

func courseContainsAnswer(course Course) bool {
	for _, node := range course.Nodes {
		for _, knowledgePoint := range node.KnowledgePoints {
			for _, problem := range knowledgePoint.Problems {
				if problem.CorrectAnswer != "" || problem.Rubric != "" || problem.SampleAnswer != "" {
					return true
				}
			}
		}
	}
	return false
}
