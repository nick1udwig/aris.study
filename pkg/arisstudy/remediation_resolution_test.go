package arisstudy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRemediationResolutionClosesSchedulingDeadEnd(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	start, err := NewEvent(EventRemediationStarted, "ada", "tmaw", "session", "active-learning", RemediationStartedPayload{
		CaseID: "case-one", Target: NodeRef{CourseID: "tmaw", NodeID: "active-learning"},
		TargetCapability: CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}, TriggerFailureCount: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AppendEvent(start); err != nil {
		t.Fatal(err)
	}
	before, err := service.Learner("ada")
	if err != nil {
		t.Fatal(err)
	}
	if before.Remediations["case-one"].OwnerID == "" || before.Remediations["case-one"].NextAction == "" {
		t.Fatalf("new remediation lacks owner/action: %+v", before.Remediations["case-one"])
	}

	resolved, err := service.ResolveRemediation("case-one", RemediationResolutionRequest{
		LearnerID: "ada", Kind: ResolutionTemporaryBypass,
		OwnerID: "content-owner", NextAction: "resume the frontier with weekly educator review",
		Rationale: "The assessment item is disputed and the learner should not be blocked.",
	}, "admin-one")
	if err != nil {
		t.Fatalf("ResolveRemediation() error = %v", err)
	}
	if resolved.Status != RemediationResolved || resolved.ResolvedBy != "admin-one" ||
		resolved.ResolutionKind != ResolutionTemporaryBypass || resolved.CompletedAt.IsZero() {
		t.Fatalf("resolved remediation = %+v", resolved)
	}
	profile, err := service.Learner("ada")
	if err != nil {
		t.Fatal(err)
	}
	if isUnresolvedRemediationTarget(profile, "tmaw", "active-learning") {
		t.Fatal("resolved remediation still blocks the target")
	}
}

func TestRemediationResolutionEndpointRequiresTenantAuthority(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearnerInTenant("ada", "school-one"); err != nil {
		t.Fatal(err)
	}
	start, _ := NewEvent(EventRemediationStarted, "ada", "tmaw", "session", "active-learning", RemediationStartedPayload{
		CaseID: "case-one", Target: NodeRef{CourseID: "tmaw", NodeID: "active-learning"},
		TargetCapability: CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}, TriggerFailureCount: 2,
	})
	if err := store.AppendEvent(start); err != nil {
		t.Fatal(err)
	}
	authenticator, err := NewStaticTokenAuthenticator([]StaticTokenEntry{
		{Token: "school-one-admin-token-000000000000001", Principal: Principal{ID: "admin-one", Role: RoleContentAdmin, TenantID: "school-one"}},
		{Token: "school-two-admin-token-000000000000001", Principal: Principal{ID: "admin-two", Role: RoleContentAdmin, TenantID: "school-two"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	service.Authenticator = authenticator
	handler := NewHTTPHandler(service)
	body := `{"learner_id":"ada","kind":"human_review","owner_id":"admin-one","next_action":"review the disputed response","rationale":"The evaluator confidence was too low."}`

	denied := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/remediations/case-one/resolution", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer school-two-admin-token-000000000000001")
	request.Header.Set("Idempotency-Key", "resolution-other-tenant")
	handler.ServeHTTP(denied, request)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("other tenant status = %d body=%s", denied.Code, denied.Body.String())
	}

	accepted := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/remediations/case-one/resolution", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer school-one-admin-token-000000000000001")
	request.Header.Set("Idempotency-Key", "resolution-own-tenant")
	handler.ServeHTTP(accepted, request)
	if accepted.Code != http.StatusOK {
		t.Fatalf("own tenant status = %d body=%s", accepted.Code, accepted.Body.String())
	}
}
