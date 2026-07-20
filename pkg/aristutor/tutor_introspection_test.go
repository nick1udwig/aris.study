package aristutor

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestServiceTutorContextReaderExposesScopedGranularViews(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateLearner("other-learner"); err != nil {
		t.Fatal(err)
	}
	session, err := service.StartSession("learner", "course-a", 17)
	if err != nil {
		t.Fatal(err)
	}
	answered, err := NewEvent(EventProblemAnswered, "learner", "course-a", session.ID, "a-root", ProblemAnsweredPayload{
		KnowledgePointID: "a-cap", ProblemID: "a-acquire", Answer: "private learner answer",
		Satisfactory: true, Evaluator: "test", DurationMS: 42_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	answered.ID = "evt_learner_answer"
	answered.At = now.Add(-time.Minute)
	if err := store.AppendEvent(answered); err != nil {
		t.Fatal(err)
	}
	other, err := NewEvent(EventTutorAsked, "other-learner", "course-b", "", "b-root", TutorAskedPayload{
		Question: "other learner secret", Answer: "other learner response",
	})
	if err != nil {
		t.Fatal(err)
	}
	other.ID = "evt_other_secret"
	other.At = now
	if err := store.AppendEvent(other); err != nil {
		t.Fatal(err)
	}

	reader := newServiceTutorContextReader(service, "learner")
	historyResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{View: TutorContextCourseHistory})
	if err != nil {
		t.Fatalf("course history error = %v", err)
	}
	history := historyResult.Data.(tutorCourseHistoryData)
	if history.CatalogCourseCount != 2 || history.StudiedCourseCount != 1 || len(history.Courses) != 1 {
		t.Fatalf("course history = %+v, want one studied course in a two-course catalog", history)
	}
	entry := history.Courses[0]
	if entry.Course.ID != "course-a" || entry.ProblemAttempts != 1 || entry.SatisfactoryProblems != 1 || entry.SatisfactoryRate != 1 {
		t.Fatalf("course A history = %+v, want one satisfactory attempt", entry)
	}

	frontierResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{View: TutorContextFrontier, CourseID: "course-b"})
	if err != nil {
		t.Fatalf("frontier error = %v", err)
	}
	frontier := frontierResult.Data.(tutorFrontierData)
	if len(frontier.Frontier) != 1 || frontier.Frontier[0].Ref.NodeID != "b-root" {
		t.Fatalf("course B frontier = %+v, want b-root", frontier)
	}

	progressResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{
		View: TutorContextCourseProgress, CourseID: "course-a", Limit: 1,
	})
	if err != nil {
		t.Fatalf("course progress error = %v", err)
	}
	progress := progressResult.Data.(tutorCourseProgressData)
	if len(progress.Nodes) != 1 || progress.Nodes[0].Ref.NodeID != "a-root" || progressResult.Page.Total != 1 {
		t.Fatalf("course progress = %+v page=%+v", progress, progressResult.Page)
	}

	catalogResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{View: TutorContextCatalog, Limit: 1})
	if err != nil {
		t.Fatalf("catalog error = %v", err)
	}
	catalog := catalogResult.Data.(tutorCatalogData)
	if len(catalog.Courses) != 1 || catalogResult.Page.Total != 2 || catalogResult.Page.NextOffset == nil {
		t.Fatalf("catalog = %+v page=%+v, want a bounded first page", catalog, catalogResult.Page)
	}

	contentResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{
		View: TutorContextCourseContent, CourseID: "course-a", NodeIDs: []ID{"a-root"},
	})
	if err != nil {
		t.Fatalf("course content error = %v", err)
	}
	contentJSON, err := json.Marshal(contentResult)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{`"problems"`, `"correct_answer"`, "Choose A."} {
		if strings.Contains(string(contentJSON), forbidden) {
			t.Fatalf("problem-free course content contains %q: %s", forbidden, contentJSON)
		}
	}

	eventsResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{
		View: TutorContextRecentEvents, Limit: 50,
	})
	if err != nil {
		t.Fatalf("recent events error = %v", err)
	}
	eventsJSON, err := json.Marshal(eventsResult)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(eventsJSON), "private learner answer") || strings.Contains(string(eventsJSON), "other learner secret") ||
		strings.Contains(string(eventsJSON), "evt_other_secret") {
		t.Fatalf("default/scoped event view leaked payload or another learner: %s", eventsJSON)
	}
	if !strings.Contains(string(eventsJSON), "evt_learner_answer") || !strings.Contains(string(eventsJSON), `"satisfactory":true`) {
		t.Fatalf("recent event summary omitted the learner outcome: %s", eventsJSON)
	}

	payloadResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{
		View: TutorContextRecentEvents, EventTypes: []EventType{EventProblemAnswered}, IncludePayload: true, Limit: 50,
	})
	if err != nil {
		t.Fatalf("payload event error = %v", err)
	}
	payloadJSON, err := json.Marshal(payloadResult)
	if err != nil {
		t.Fatal(err)
	}
	if payloadResult.Page.Limit != 10 || !strings.Contains(string(payloadJSON), "private learner answer") || strings.Contains(string(payloadJSON), "other learner secret") {
		t.Fatalf("explicit payload event view = %s page=%+v", payloadJSON, payloadResult.Page)
	}

	planningResult, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{View: TutorContextPlanning, RequestedMinutes: 20})
	if err != nil {
		t.Fatalf("planning error = %v", err)
	}
	planning := planningResult.Data.(tutorPlanningData)
	if planning.Today == nil || planning.WeeklyOutlook == nil || planning.Today.RequestedMinutes != 20 {
		t.Fatalf("planning view = %+v, want Today and weekly projections", planning)
	}
}

func TestTutorServiceBindsIntrospectionToRequestLearner(t *testing.T) {
	store := newLearningProductStore(t)
	tutor := &stubTutor{answer: "A grounded answer."}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AskGeneralTutor(context.Background(), TutorQuestion{LearnerID: "learner", Question: "What have I studied?"}); err != nil {
		t.Fatal(err)
	}
	if tutor.last.Introspection == nil {
		t.Fatal("general tutor request has no learner-scoped introspection reader")
	}
	result, err := tutor.last.Introspection.ReadTutorContext(context.Background(), TutorContextQuery{
		View: TutorContextProfile, ProfileSection: TutorProfileIdentity,
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(result.Data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"learner_id":"learner"`) || strings.Contains(string(data), "other") {
		t.Fatalf("bound profile = %s", data)
	}
}

func TestTutorContextToolHasNoLearnerSelectorAndValidatesViews(t *testing.T) {
	profile := NewLearnerProfile("learner")
	tool := tutorContextDynamicTool(TutorRequest{Learner: profile, Courses: []Course{MathAcademyWayCourse()}})
	schema, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(schema), "learner_id") || !strings.Contains(string(schema), "course_history") || !strings.Contains(string(schema), "recent_events") {
		t.Fatalf("tool schema is not scoped/granular: %s", schema)
	}
	if _, err := tool.Handler(context.Background(), json.RawMessage(`{"view":"frontier"}`)); err == nil || !strings.Contains(err.Error(), "course_id is required") {
		t.Fatalf("frontier without course error = %v", err)
	}
	if _, err := tool.Handler(context.Background(), json.RawMessage(`{"view":"profile","profile_section":"unknown"}`)); err == nil || !strings.Contains(err.Error(), "profile_section") {
		t.Fatalf("unknown profile section error = %v", err)
	}
}
