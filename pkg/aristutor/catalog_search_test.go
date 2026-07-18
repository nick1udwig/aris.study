package aristutor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCatalogSearchUnifiesCoursesWorkspacesAndRightsClearedWorks(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@development", CapabilityID: "active-learning-core"}
	_, _, guide := publishReadingTestFixture(t, service, "odyssey", reference, "literature", 2, nil)
	result, err := service.SearchLearningCatalog("learner", "odyssey")
	if err != nil {
		t.Fatal(err)
	}
	foundWorkspace, foundWork := false, false
	for _, item := range result.Results {
		switch {
		case item.Kind == "workspace" && item.ActivityID == guide.ActivityID:
			foundWorkspace = item.Action == "activity" && item.Readiness == "ready now"
		case item.Kind == "work" && item.WorkID == "odyssey-work":
			foundWork = true
		}
	}
	if result.PolicyVersion != CatalogSearchPolicyVersion || !foundWorkspace || !foundWork {
		t.Fatalf("unified search = %+v", result)
	}
	encoded, _ := json.Marshal(result)
	if strings.Contains(string(encoded), "Reconstruction, not repetition") {
		t.Fatalf("search leaked source bodies: %s", encoded)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: guide.ActivityID, ActivityVersion: guide.ActivityVersion})
	if err != nil {
		t.Fatal(err)
	}
	result, err = service.SearchLearningCatalog("learner", "Read odyssey")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Results) == 0 || result.Results[0].AttemptID != attempt.ID || !strings.Contains(result.Results[0].Readiness, "progress") {
		t.Fatalf("active search result = %+v", result.Results)
	}
	courseResult, err := service.SearchLearningCatalog("learner", "Active Learning")
	if err != nil || len(courseResult.Results) == 0 {
		t.Fatalf("course search = %+v, %v", courseResult, err)
	}
	if _, err := service.SearchLearningCatalog("learner", "x"); err == nil {
		t.Fatal("one-character query unexpectedly succeeded")
	}

	handler := newAuthorizedTestHandler(t, service)
	request := httptest.NewRequest(http.MethodGet, "/learners/learner/search?q=odyssey", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), CatalogSearchPolicyVersion) {
		t.Fatalf("search HTTP = %d %s", response.Code, response.Body.String())
	}
}
