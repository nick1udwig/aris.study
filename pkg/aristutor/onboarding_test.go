package aristutor

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCompleteOnboardingPersistsInterviewAndInitialGoal(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	completedAt := time.Date(2026, 7, 20, 16, 30, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: completedAt}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}

	result, err := service.CompleteOnboarding("learner", CompleteOnboardingRequest{
		Goal:             "Build enough confidence to explain the fundamentals",
		CourseIDs:        []ID{"course-b", "course-a", "course-b"},
		RequestedCourses: []string{"Ancient Greek", " ancient greek ", "Statistics"},
	})
	if err != nil {
		t.Fatalf("CompleteOnboarding() error = %v", err)
	}
	if result.Onboarding.Version != LearnerOnboardingVersion || !result.Onboarding.Completed || !result.Onboarding.CompletedAt.Equal(completedAt) {
		t.Fatalf("onboarding = %+v", result.Onboarding)
	}
	if !reflect.DeepEqual(result.Onboarding.CourseIDs, []ID{"course-a", "course-b"}) ||
		!reflect.DeepEqual(result.Onboarding.RequestedCourses, []string{"Ancient Greek", "Statistics"}) {
		t.Fatalf("normalized interview = %+v", result.Onboarding)
	}
	if len(result.LearningContract.Goals) != 1 {
		t.Fatalf("learning contract goals = %+v", result.LearningContract.Goals)
	}
	goal := result.LearningContract.Goals[0]
	if goal.ID != onboardingGoalID || goal.Title != result.Onboarding.Goal || !reflect.DeepEqual(goal.CourseIDs, result.Onboarding.CourseIDs) {
		t.Fatalf("initial learning goal = %+v", goal)
	}

	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(profile.Onboarding, result.Onboarding) ||
		profile.LearningContract.Version != result.LearningContract.Version ||
		len(profile.LearningContract.Goals) != 1 || profile.LearningContract.Goals[0].Title != goal.Title {
		t.Fatalf("persisted profile = %+v", profile)
	}
	if !containsString(profile.Interests, "Course A") || !containsString(profile.Interests, "Ancient Greek") {
		t.Fatalf("learner interests = %+v", profile.Interests)
	}

	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	courses, err := store.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := ReplayLearner("learner", courses, events)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.Onboarding, result.Onboarding) ||
		replayed.LearningContract.Version != result.LearningContract.Version ||
		len(replayed.LearningContract.Goals) != 1 || replayed.LearningContract.Goals[0].Title != goal.Title {
		t.Fatalf("replayed onboarding/profile = %+v / %+v", replayed.Onboarding, replayed.LearningContract)
	}

	second, err := service.CompleteOnboarding("learner", CompleteOnboardingRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(second.Onboarding, result.Onboarding) {
		t.Fatalf("second completion changed the durable interview: %+v", second.Onboarding)
	}
	secondEvents, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	if len(secondEvents) != len(events) {
		t.Fatalf("repeated completion appended another event: %d -> %d", len(events), len(secondEvents))
	}
}

func TestCompleteOnboardingRejectsUnknownCourse(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	_, err := service.CompleteOnboarding("learner", CompleteOnboardingRequest{
		Goal: "Learn something", CourseIDs: []ID{"not-in-the-catalog"},
	})
	if err == nil || !strings.Contains(err.Error(), "unknown course") {
		t.Fatalf("unknown-course error = %v", err)
	}
}

func TestOnboardingHTTPRouteCompletesInterview(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	handler := newAuthorizedTestHandler(t, service)
	body := bytes.NewBufferString(`{"goal":"Understand Course A","course_ids":["course-a"],"requested_courses":["Geometry"]}`)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, "/learners/learner/onboarding", body))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"goal":"Understand Course A"`) || !strings.Contains(recorder.Body.String(), `"learning_contract"`) {
		t.Fatalf("PUT onboarding = %d %s", recorder.Code, recorder.Body.String())
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
