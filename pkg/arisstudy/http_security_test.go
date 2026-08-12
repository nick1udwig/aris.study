package arisstudy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testAdaToken          = "test-token-ada-000000000000000000000001"
	testEducatorOneToken  = "test-token-educator-0000000000000000001"
	testContentAdminToken = "test-token-content-admin-000000000000001"
	testSystemToken       = "test-token-system-admin-0000000000000001"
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
	handler.ServeHTTP(owned, authenticatedRequest(http.MethodGet, "/learners/ada", nil, testAdaToken, ""))
	if owned.Code != http.StatusOK {
		t.Fatalf("owned learner status = %d body=%s", owned.Code, owned.Body.String())
	}

	crossLearner := httptest.NewRecorder()
	handler.ServeHTTP(crossLearner, authenticatedRequest(http.MethodGet, "/learners/grace", nil, testAdaToken, ""))
	if crossLearner.Code != http.StatusForbidden {
		t.Fatalf("cross learner status = %d, want %d", crossLearner.Code, http.StatusForbidden)
	}

	crossTenantEducator := httptest.NewRecorder()
	handler.ServeHTTP(crossTenantEducator, authenticatedRequest(http.MethodGet, "/learners/grace", nil, testEducatorOneToken, ""))
	if crossTenantEducator.Code != http.StatusForbidden {
		t.Fatalf("cross tenant educator status = %d, want %d", crossTenantEducator.Code, http.StatusForbidden)
	}
}

func TestRawEventStreamRequiresSystemAdmin(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	contentAdmin := httptest.NewRecorder()
	handler.ServeHTTP(contentAdmin, authenticatedRequest(http.MethodGet, "/events", nil, testContentAdminToken, ""))
	if contentAdmin.Code != http.StatusForbidden {
		t.Fatalf("content-admin event stream = %d, want %d", contentAdmin.Code, http.StatusForbidden)
	}

	systemAdmin := httptest.NewRecorder()
	handler.ServeHTTP(systemAdmin, authenticatedRequest(http.MethodGet, "/events", nil, testSystemToken, ""))
	if systemAdmin.Code != http.StatusOK {
		t.Fatalf("system-admin event stream = %d body=%s", systemAdmin.Code, systemAdmin.Body.String())
	}
}

func TestContentAnalyticsAreTenantScopedAndRawSignalsRequireSystemAdmin(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	for _, learner := range []struct {
		id, tenant, message string
	}{
		{id: "ada", tenant: "school-one", message: "school-one-private-report"},
		{id: "grace", tenant: "school-two", message: "school-two-private-report"},
	} {
		if _, err := service.CreateLearnerInTenant(ID(learner.id), ID(learner.tenant)); err != nil {
			t.Fatal(err)
		}
		if _, err := service.ReportPageWithID(PageReport{
			LearnerID: ID(learner.id), CourseID: "tmaw", NodeID: "active-learning",
			KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1",
			PageKind: "problem", Message: learner.message,
		}); err != nil {
			t.Fatal(err)
		}
	}
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	aggregate := httptest.NewRecorder()
	handler.ServeHTTP(aggregate, authenticatedRequest(
		http.MethodGet, "/analytics/content?course=tmaw", nil, testContentAdminToken, "",
	))
	if aggregate.Code != http.StatusOK {
		t.Fatalf("content-admin aggregate = %d %s", aggregate.Code, aggregate.Body.String())
	}
	var aggregatePayload struct {
		Metrics []ContentMetric `json:"metrics"`
	}
	if err := json.Unmarshal(aggregate.Body.Bytes(), &aggregatePayload); err != nil {
		t.Fatal(err)
	}
	if len(aggregatePayload.Metrics) != 1 || aggregatePayload.Metrics[0].Learners != 1 || aggregatePayload.Metrics[0].Reports != 1 {
		t.Fatalf("tenant-scoped aggregate = %+v", aggregatePayload.Metrics)
	}

	rawDenied := httptest.NewRecorder()
	handler.ServeHTTP(rawDenied, authenticatedRequest(
		http.MethodGet, "/analytics/signals", nil, testContentAdminToken, "",
	))
	if rawDenied.Code != http.StatusForbidden || strings.Contains(rawDenied.Body.String(), "private-report") {
		t.Fatalf("content-admin raw signals = %d %s", rawDenied.Code, rawDenied.Body.String())
	}

	rawGlobal := httptest.NewRecorder()
	handler.ServeHTTP(rawGlobal, authenticatedRequest(
		http.MethodGet, "/analytics/signals", nil, testSystemToken, "",
	))
	if rawGlobal.Code != http.StatusOK || !strings.Contains(rawGlobal.Body.String(), "school-one-private-report") ||
		!strings.Contains(rawGlobal.Body.String(), "school-two-private-report") {
		t.Fatalf("system-admin global signals = %d %s", rawGlobal.Code, rawGlobal.Body.String())
	}

	rawTenant := httptest.NewRecorder()
	handler.ServeHTTP(rawTenant, authenticatedRequest(
		http.MethodGet, "/analytics/signals?tenant=school-one", nil, testSystemToken, "",
	))
	if rawTenant.Code != http.StatusOK || !strings.Contains(rawTenant.Body.String(), "school-one-private-report") ||
		strings.Contains(rawTenant.Body.String(), "school-two-private-report") {
		t.Fatalf("system-admin tenant signals = %d %s", rawTenant.Code, rawTenant.Body.String())
	}

	signals, err := service.ContentSignals(ContentSignalFilter{Kind: ContentSignalProblemError})
	if err != nil || len(signals) != 2 {
		t.Fatalf("report fixtures = %+v, %v", signals, err)
	}
	var ownReport, foreignReport ID
	for _, signal := range signals {
		switch signal.LearnerID {
		case "ada":
			ownReport = signal.ID
		case "grace":
			foreignReport = signal.ID
		}
	}
	foreignUpdate := httptest.NewRecorder()
	handler.ServeHTTP(foreignUpdate, authenticatedRequest(
		http.MethodPatch, "/content-reports/"+string(foreignReport),
		bytes.NewBufferString(`{"status":"investigating"}`), testContentAdminToken, "foreign-report-update",
	))
	if foreignUpdate.Code != http.StatusForbidden {
		t.Fatalf("cross-tenant report update = %d %s", foreignUpdate.Code, foreignUpdate.Body.String())
	}
	ownUpdate := httptest.NewRecorder()
	handler.ServeHTTP(ownUpdate, authenticatedRequest(
		http.MethodPatch, "/content-reports/"+string(ownReport),
		bytes.NewBufferString(`{"status":"investigating"}`), testContentAdminToken, "own-report-update",
	))
	if ownUpdate.Code != http.StatusOK {
		t.Fatalf("same-tenant report update = %d %s", ownUpdate.Code, ownUpdate.Body.String())
	}
}

func TestLearnerCannotFetchRawEditionSegments(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	bundle := checkedInIliadBundle(t)
	if err := service.EnsureReadingBundle(bundle); err != nil {
		t.Fatal(err)
	}
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)
	workID := bundle.WorkPublication.Work.ID
	editionID := bundle.WorkPublication.Edition.ID
	path := "/works/" + string(workID) + "/editions/" + string(editionID) + "/segments"

	learner := httptest.NewRecorder()
	handler.ServeHTTP(learner, authenticatedRequest(http.MethodGet, path, nil, testAdaToken, ""))
	if learner.Code != http.StatusForbidden || strings.Contains(learner.Body.String(), "Sing the wrath") {
		t.Fatalf("learner raw-edition response = %d %q, want forbidden without text", learner.Code, learner.Body.String())
	}

	catalog := httptest.NewRecorder()
	handler.ServeHTTP(catalog, authenticatedRequest(http.MethodGet, "/works/"+string(workID), nil, testAdaToken, ""))
	if catalog.Code != http.StatusOK || strings.Contains(catalog.Body.String(), "Sing the wrath") {
		t.Fatalf("learner work catalog response = %d %q", catalog.Code, catalog.Body.String())
	}

	educator := httptest.NewRecorder()
	handler.ServeHTTP(educator, authenticatedRequest(http.MethodGet, path, nil, testEducatorOneToken, ""))
	if educator.Code != http.StatusOK || !strings.Contains(educator.Body.String(), "Sing the wrath") {
		t.Fatalf("educator raw-edition response = %d %q", educator.Code, educator.Body.String())
	}
}

func TestAuthorizationClassifiesOnlyExactDebugRoutes(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearnerInTenant("debug-learner", "school-one"); err != nil {
		t.Fatal(err)
	}
	token := "debug-named-learner-token-000000000000001"
	authenticator, err := NewStaticTokenAuthenticator([]StaticTokenEntry{{
		Token: token,
		Principal: Principal{
			ID: "debug-named-principal", Role: RoleLearner, TenantID: "school-one", LearnerID: "debug-learner",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	service.Authenticator = authenticator

	response := httptest.NewRecorder()
	NewHTTPHandler(service).ServeHTTP(response, authenticatedRequest(http.MethodGet, "/learners/debug-learner", nil, token, ""))
	if response.Code != http.StatusOK {
		t.Fatalf("ordinary debug-named learner route = %d body=%s", response.Code, response.Body.String())
	}
}

func TestLearnerCannotReassignExistingProfileTenant(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	token := "wrong-tenant-learner-token-000000000000001"
	authenticator, err := NewStaticTokenAuthenticator([]StaticTokenEntry{{
		Token: token,
		Principal: Principal{
			ID: "wrong-tenant-principal", Role: RoleLearner, TenantID: "school-two", LearnerID: "ada",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	service.Authenticator = authenticator

	response := httptest.NewRecorder()
	NewHTTPHandler(service).ServeHTTP(response, authenticatedRequest(http.MethodPost, "/learners/ada", nil, token, "create-self"))
	if response.Code != http.StatusForbidden {
		t.Fatalf("wrong-tenant learner creation = %d, want %d", response.Code, http.StatusForbidden)
	}
	profile, err := service.Learner("ada")
	if err != nil {
		t.Fatal(err)
	}
	if profile.TenantID != "school-one" {
		t.Fatalf("profile tenant = %q, want school-one", profile.TenantID)
	}
}

func TestLearnerCourseRepresentationsNeverExposeAnswers(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	learnerResponse := httptest.NewRecorder()
	handler.ServeHTTP(learnerResponse, authenticatedRequest(http.MethodGet, "/courses/tmaw", nil, testAdaToken, ""))
	if learnerResponse.Code != http.StatusOK {
		t.Fatalf("learner course status = %d body=%s", learnerResponse.Code, learnerResponse.Body.String())
	}
	var safe Course
	if err := json.Unmarshal(learnerResponse.Body.Bytes(), &safe); err != nil {
		t.Fatal(err)
	}
	assertCourseAnswersHidden(t, safe)

	adminResponse := httptest.NewRecorder()
	handler.ServeHTTP(adminResponse, authenticatedRequest(http.MethodGet, "/admin/courses/tmaw", nil, testSystemToken, ""))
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
	handler.ServeHTTP(learnerAdminAttempt, authenticatedRequest(http.MethodGet, "/admin/courses/tmaw", nil, testAdaToken, ""))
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
		bytes.NewBuffer(payload), testAdaToken, "debug-skip-disabled",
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
		bytes.NewBuffer(payload), testAdaToken, "debug-skip-enabled",
	))
	if accepted.Code != http.StatusOK || !bytes.Contains(accepted.Body.Bytes(), []byte(`"evaluator":"debug-skip"`)) {
		t.Fatalf("enabled learner debug skip = %d %q", accepted.Code, accepted.Body.String())
	}

	crossLearner := httptest.NewRecorder()
	handler.ServeHTTP(crossLearner, authenticatedRequest(
		http.MethodPost,
		"/learners/grace/courses/tmaw/debug-skip-problem",
		bytes.NewBuffer(payload), testAdaToken, "debug-skip-cross-learner",
	))
	if crossLearner.Code != http.StatusForbidden {
		t.Fatalf("cross-learner debug skip status = %d, want %d", crossLearner.Code, http.StatusForbidden)
	}

	if _, err := service.CreateLearnerInTenant("foreign", "school-two"); err != nil {
		t.Fatal(err)
	}
	crossTenantAdmin := httptest.NewRecorder()
	handler.ServeHTTP(crossTenantAdmin, authenticatedRequest(
		http.MethodPost,
		"/learners/foreign/courses/tmaw/debug-skip-problem",
		bytes.NewBuffer(payload), testContentAdminToken, "debug-skip-cross-tenant-admin",
	))
	if crossTenantAdmin.Code != http.StatusForbidden {
		t.Fatalf("cross-tenant content-admin debug skip = %d, want %d", crossTenantAdmin.Code, http.StatusForbidden)
	}

	rawNode := httptest.NewRecorder()
	handler.ServeHTTP(rawNode, authenticatedRequest(
		http.MethodGet, "/debug/node?course=tmaw&node=active-learning", nil, testAdaToken, "",
	))
	if rawNode.Code != http.StatusOK || !bytes.Contains(rawNode.Body.Bytes(), []byte("correct_answer")) {
		t.Fatalf("learner raw debug node = %d %q", rawNode.Code, rawNode.Body.String())
	}

	educatorDebug := httptest.NewRecorder()
	handler.ServeHTTP(educatorDebug, authenticatedRequest(
		http.MethodGet, "/debug/node?course=tmaw&node=active-learning", nil, testEducatorOneToken, "",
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
	handler.ServeHTTP(missing, authenticatedRequest(http.MethodPost, "/learners/ada", nil, testSystemToken, ""))
	if missing.Code != http.StatusPreconditionRequired {
		t.Fatalf("missing key status = %d, want %d", missing.Code, http.StatusPreconditionRequired)
	}

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, authenticatedRequest(http.MethodPost, "/learners/ada", nil, testSystemToken, "create-ada"))
	if first.Code != http.StatusCreated {
		t.Fatalf("first status = %d body=%s", first.Code, first.Body.String())
	}
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, authenticatedRequest(http.MethodPost, "/learners/ada", nil, testSystemToken, "create-ada"))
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
	handler.ServeHTTP(conflict, authenticatedRequest(http.MethodPost, "/learners/ada", bytes.NewBufferString("{}"), testSystemToken, "create-ada"))
	if conflict.Code != http.StatusConflict {
		t.Fatalf("changed request status = %d, want %d", conflict.Code, http.StatusConflict)
	}
}

func TestCommittedMutationSurvivesIdempotencyResponseFailure(t *testing.T) {
	store := newTestStore(t)
	repository := completionFailingRepository{Repository: store}
	service := NewService(repository, stubPlanner{})
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, authenticatedRequest(http.MethodPost, "/learners/ada", nil, testSystemToken, "durable-create-ada"))
	if first.Code != http.StatusInternalServerError {
		t.Fatalf("completion failure status = %d body=%s", first.Code, first.Body.String())
	}

	retry := httptest.NewRecorder()
	handler.ServeHTTP(retry, authenticatedRequest(http.MethodPost, "/learners/ada", nil, testSystemToken, "durable-create-ada"))
	if retry.Code != http.StatusConflict || retry.Header().Get("Idempotent-Replayed") != "true" ||
		retry.Header().Get("Idempotency-Status") != "committed" {
		t.Fatalf("committed retry status=%d replay=%q operation=%q body=%s",
			retry.Code, retry.Header().Get("Idempotent-Replayed"), retry.Header().Get("Idempotency-Status"), retry.Body.String())
	}
	if !bytes.Contains(retry.Body.Bytes(), []byte(`"operation_committed":true`)) {
		t.Fatalf("committed retry body = %s", retry.Body.String())
	}
	events, err := store.EventsForLearner("ada")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Type != EventLearnerCreated || events[0].OperationID == "" {
		t.Fatalf("durable operation events = %+v, want one operation-linked learner creation", events)
	}
}

type completionFailingRepository struct {
	Repository
}

func (repository completionFailingRepository) CompleteIdempotency(
	scope, key, requestHash, claimToken string,
	result IdempotencyResult,
	at time.Time,
) error {
	return errors.New("injected idempotency completion failure")
}

func TestNextWorkItemIsAnIdempotentMutation(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	readAttempt := httptest.NewRecorder()
	handler.ServeHTTP(readAttempt, authenticatedRequest(http.MethodGet, "/learners/ada/courses/tmaw/next", nil, testAdaToken, ""))
	if readAttempt.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET next = %d, want %d", readAttempt.Code, http.StatusMethodNotAllowed)
	}

	missingKey := httptest.NewRecorder()
	handler.ServeHTTP(missingKey, authenticatedRequest(http.MethodPost, "/learners/ada/courses/tmaw/next", nil, testAdaToken, ""))
	if missingKey.Code != http.StatusPreconditionRequired {
		t.Fatalf("POST next without idempotency = %d, want %d", missingKey.Code, http.StatusPreconditionRequired)
	}
}

func TestProtectedRequestsRejectCrossSiteFetchMetadata(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	service.Authenticator = testAuthenticator(t)
	request := authenticatedRequest(http.MethodGet, "/learners/ada", nil, testAdaToken, "")
	request.Header.Set("Sec-Fetch-Site", "same-site")
	response := httptest.NewRecorder()
	NewHTTPHandler(service).ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("same-site protected request = %d, want %d", response.Code, http.StatusForbidden)
	}

	ambiguousRequest := authenticatedRequest(http.MethodGet, "/learners/ada", nil, testAdaToken, "")
	ambiguousRequest.Header["Sec-Fetch-Site"] = []string{"same-origin", "cross-site"}
	ambiguous := httptest.NewRecorder()
	NewHTTPHandler(service).ServeHTTP(ambiguous, ambiguousRequest)
	if ambiguous.Code != http.StatusForbidden {
		t.Fatalf("ambiguous Fetch Metadata = %d, want %d", ambiguous.Code, http.StatusForbidden)
	}
}

func TestMutationRequestLimitsRejectAmbiguityAndOversizeBodies(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	service.Authenticator = testAuthenticator(t)
	handler := NewHTTPHandler(service)

	duplicateKeyRequest := authenticatedRequest(http.MethodPost, "/learners/ada", nil, testSystemToken, "first")
	duplicateKeyRequest.Header.Add("Idempotency-Key", "second")
	duplicateKey := httptest.NewRecorder()
	handler.ServeHTTP(duplicateKey, duplicateKeyRequest)
	if duplicateKey.Code != http.StatusPreconditionRequired {
		t.Fatalf("duplicate idempotency keys = %d, want %d", duplicateKey.Code, http.StatusPreconditionRequired)
	}

	oversizeRequest := httptest.NewRequest(
		http.MethodPost, "/learners/ada", strings.NewReader(strings.Repeat("x", maximumIdempotentRequestBody+1)),
	)
	oversizeRequest.Header.Set("Authorization", "Bearer "+testSystemToken)
	oversizeRequest.Header.Set("Idempotency-Key", "oversize")
	oversize := httptest.NewRecorder()
	handler.ServeHTTP(oversize, oversizeRequest)
	if oversize.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize mutation = %d, want %d", oversize.Code, http.StatusRequestEntityTooLarge)
	}
}

func testAuthenticator(t *testing.T) StaticTokenAuthenticator {
	t.Helper()
	authenticator, err := NewStaticTokenAuthenticator([]StaticTokenEntry{
		{Token: testAdaToken, Principal: Principal{ID: "ada-principal", Role: RoleLearner, TenantID: "school-one", LearnerID: "ada"}},
		{Token: testEducatorOneToken, Principal: Principal{ID: "educator-one", Role: RoleEducator, TenantID: "school-one"}},
		{Token: testContentAdminToken, Principal: Principal{ID: "content-admin", Role: RoleContentAdmin, TenantID: "school-one"}},
		{Token: testSystemToken, Principal: Principal{ID: "system", Role: RoleSystemAdmin, TenantID: "system"}},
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
