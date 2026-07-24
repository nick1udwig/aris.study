package arisstudy

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestLearningContractIsValidatedPersistedAndReplayable(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	contract, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 180, DefaultSessionMinutes: 20,
		Goals:               []LearningGoal{{ID: "write", Title: "Build a durable writing practice", CourseIDs: []ID{"course-b"}, Priority: 5}},
		PreferredModalities: []string{"writing", "writing"}, Constraints: []string{"weekdays only"},
	})
	if err != nil {
		t.Fatalf("UpdateLearningContract() error = %v", err)
	}
	if contract.Version != 2 || contract.PolicyVersion != LearningContractPolicyVersion || len(contract.PreferredModalities) != 1 {
		t.Fatalf("contract = %+v", contract)
	}
	loaded, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.LearningContract, contract) || !reflect.DeepEqual(loaded.Constraints, []string{"weekdays only"}) {
		t.Fatalf("loaded contract/profile = %+v / %+v", loaded.LearningContract, loaded.Constraints)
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
	if !reflect.DeepEqual(replayed.LearningContract, contract) {
		t.Fatalf("replayed contract = %+v, want %+v", replayed.LearningContract, contract)
	}
	_, err = service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 180, DefaultSessionMinutes: 20,
		Goals: []LearningGoal{{Title: "Bad target", TargetCapabilities: []CapabilityRef{{CourseID: "course-b", ReleaseID: "old", CapabilityID: "b-cap"}}, Priority: 3}},
	})
	if err == nil || !strings.Contains(err.Error(), "unavailable capability") {
		t.Fatalf("invalid release error = %v", err)
	}
}

func TestConcurrentLearningContractUpdatesRejectTheStaleWriter(t *testing.T) {
	store := newLearningProductStore(t)
	base := Repository(store)
	ready := make(chan struct{}, 2)
	release := make(chan struct{})
	repository := &aggregateReadBarrierRepository{Repository: base, ready: ready, release: release}
	service := NewService(repository, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}

	errorsByUpdate := make(chan error, 2)
	for _, title := range []string{"First concurrent goal", "Second concurrent goal"} {
		title := title
		go func() {
			_, err := service.UpdateLearningContract("learner", LearningContractUpdate{
				WeeklyMinutes: 120, DefaultSessionMinutes: 20,
				Goals: []LearningGoal{{Title: title, CourseIDs: []ID{"course-a"}, Priority: 3}},
			})
			errorsByUpdate <- err
		}()
	}
	<-ready
	<-ready
	close(release)

	succeeded := 0
	conflicted := 0
	for range 2 {
		err := <-errorsByUpdate
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrAggregateVersionConflict):
			conflicted++
		default:
			t.Fatalf("concurrent update error = %v", err)
		}
	}
	if succeeded != 1 || conflicted != 1 {
		t.Fatalf("concurrent results: succeeded=%d conflicted=%d", succeeded, conflicted)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[1].Type != EventLearningContractUpdated {
		t.Fatalf("events = %+v, want one committed contract update", events)
	}
}

type aggregateReadBarrierRepository struct {
	Repository
	ready   chan<- struct{}
	release <-chan struct{}
}

func (repository *aggregateReadBarrierRepository) LearnerWithAggregateVersion(learnerID ID) (LearnerProfile, int64, error) {
	profile, version, err := repository.Repository.LearnerWithAggregateVersion(learnerID)
	if err != nil {
		return profile, version, err
	}
	repository.ready <- struct{}{}
	<-repository.release
	return profile, version, nil
}

func TestTodayChoosesAcrossCoursesExplainsAndAllowsOverride(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 180, DefaultSessionMinutes: 20,
		Goals: []LearningGoal{
			{ID: "goal-b", Title: "Reach course B", CourseIDs: []ID{"course-b"}, Priority: 5},
			{ID: "goal-a", Title: "Keep course A moving", CourseIDs: []ID{"course-a"}, Priority: 1},
		},
	}); err != nil {
		t.Fatal(err)
	}
	plan, err := service.Today("learner", 20)
	if err != nil {
		t.Fatalf("Today() error = %v", err)
	}
	if len(plan.Items) == 0 || plan.Items[0].CourseID != "course-b" || plan.PlannedMinutes > 20 {
		t.Fatalf("Today plan = %+v, want goal-aligned course B first", plan)
	}
	first := plan.Items[0]
	if first.WhyNow == "" || first.PrerequisiteStatus == "" || first.EstimatedMinutes == 0 || first.ValuePerMinute == 0 || first.GoalServed == "" {
		t.Fatalf("recommendation is not inspectable: %+v", first)
	}
	var alternative TodayCandidate
	for _, candidate := range append(append([]TodayCandidate(nil), plan.Items...), plan.Alternatives...) {
		if candidate.CourseID == "course-a" {
			alternative = candidate
			break
		}
	}
	if alternative.ID == "" {
		t.Fatalf("plan alternatives = %+v, want course A", plan.Alternatives)
	}
	started, err := service.StartTodayItem("learner", TodayStartRequest{
		CandidateID: alternative.ID, PlanMinutes: 20, OverrideReason: "I want variety today.",
	})
	if err != nil {
		t.Fatalf("StartTodayItem() error = %v", err)
	}
	if !started.Overrode || started.Queue.CourseID != "course-a" || len(started.Queue.Items) != 1 || started.Queue.Items[0].NodeID != "a-root" {
		t.Fatalf("started = %+v", started)
	}
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	override, ok := profile.Metadata["last_today_override"].(map[string]any)
	if !ok || override["selected_id"] != string(alternative.ID) {
		t.Fatalf("override audit = %#v", profile.Metadata["last_today_override"])
	}
}

func TestTodayOnlyOffersWorkFromEnrolledCourses(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 180, DefaultSessionMinutes: 20,
		Goals: []LearningGoal{{ID: "goal-b", Title: "Reach course B", CourseIDs: []ID{"course-b"}, Priority: 5}},
	}); err != nil {
		t.Fatal(err)
	}

	plan, err := service.Today("learner", 20)
	if err != nil {
		t.Fatalf("Today() error = %v", err)
	}
	candidates := append(append([]TodayCandidate(nil), plan.Items...), plan.Alternatives...)
	if len(candidates) == 0 {
		t.Fatalf("Today plan = %+v, want work from enrolled course B", plan)
	}
	for _, candidate := range candidates {
		if candidate.CourseID != "course-b" {
			t.Fatalf("Today offered unenrolled course %q: %+v", candidate.CourseID, candidate)
		}
	}
}

func TestTodayOnlyOffersCourseOrientationAsNewCourseAcquisition(t *testing.T) {
	course := finalizeTestCourse(Course{
		ID: "orientation-course",
		Nodes: []LessonNode{
			{ID: "welcome", Title: "Welcome", Tags: []string{courseOrientationTag}, KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("welcome-kp")}},
			{ID: "other-frontier", Title: "Other frontier", KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("other-kp")}},
		},
	}, "orientation-course@test")
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "orientation-course.json"), course)
	service := NewService(NewStoreWithCourseRoot(t.TempDir(), courseRoot), stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 180, DefaultSessionMinutes: 20,
		Goals: []LearningGoal{{ID: "goal", Title: "Learn the course", CourseIDs: []ID{course.ID}, Priority: 5}},
	}); err != nil {
		t.Fatal(err)
	}

	plan, err := service.Today("learner", 20)
	if err != nil {
		t.Fatalf("Today() error = %v", err)
	}
	candidates := append(append([]TodayCandidate(nil), plan.Items...), plan.Alternatives...)
	if len(candidates) == 0 {
		t.Fatalf("Today plan = %+v, want course orientation", plan)
	}
	for _, candidate := range candidates {
		if candidate.CourseID == course.ID && candidate.NodeID != "welcome" {
			t.Fatalf("Today offered %q before course orientation: %+v", candidate.NodeID, candidate)
		}
	}
	if plan.Items[0].NodeID != "welcome" || plan.Items[0].WhyNow != courseOrientationReason {
		t.Fatalf("Today first item = %+v, want authored orientation", plan.Items[0])
	}
}

func TestTodayDefersAssistedCleanConfirmationUntilNextDayThenPrioritizesIt(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 180, DefaultSessionMinutes: 20,
		Goals: []LearningGoal{
			{ID: "goal-b", Title: "Reach course B", CourseIDs: []ID{"course-b"}, Priority: 5},
			{ID: "goal-a", Title: "Keep course A moving", CourseIDs: []ID{"course-a"}, Priority: 1},
		},
	}); err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "course-a", ReleaseID: "course-a@test", CapabilityID: "a-cap"}
	observation := validTestEvidence(reference)
	observation.RollupNode = NodeRef{CourseID: "course-a", NodeID: "a-root"}
	observation.ActivityID = "a-acquire"
	observation.Independent = false
	observation.AssistanceCost = 2
	event, err := NewEvent(EventProblemAnswered, "learner", "course-a", "prior-session", "a-root", ProblemAnsweredPayload{
		KnowledgePointID: "a-cap", ProblemID: "a-acquire", Satisfactory: true, DurationMS: 60_000,
		Evidence: []EvidenceObservationPayload{observation},
	})
	if err != nil {
		t.Fatal(err)
	}
	event.ID = "evt_assisted_prior"
	event.At = now.Add(-2 * time.Hour)
	if err := store.AppendEvent(event); err != nil {
		t.Fatal(err)
	}

	plan, err := service.Today("learner", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) == 0 || plan.Items[0].CourseID != "course-b" || plan.Items[0].Item.Type != QueueLesson {
		t.Fatalf("same-day plan = %+v, want other eligible work during confirmation cooldown", plan)
	}
	for _, item := range plan.Items {
		if item.CourseID == "course-a" && item.Item.Type == QueueLesson {
			t.Fatalf("same-day plan replayed assisted acquisition as a lesson: %+v", item)
		}
	}
	mapped, err := service.LearnerKnowledgeMap("learner")
	if err != nil {
		t.Fatal(err)
	}
	if got := mapNodeStatus(mapped, "course-a", "a-root"); got != "confirmation_due" {
		t.Fatalf("map status = %q, want confirmation_due", got)
	}

	service.Clock = fixedTestClock{at: now.Add(22*time.Hour + time.Second)}
	plan, err = service.Today("learner", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) == 0 || plan.Items[0].CourseID != "course-a" || plan.Items[0].Item.Type != QueueReview || !plan.Items[0].NeedsCleanConfirmation {
		t.Fatalf("next-day plan = %+v, want clean confirmation before goal acquisition", plan)
	}
	if !strings.Contains(plan.Items[0].WhyNow, "fresh no-help") {
		t.Fatalf("next-day why_now = %q", plan.Items[0].WhyNow)
	}
	started, err := service.StartTodayItem("learner", TodayStartRequest{CandidateID: plan.Items[0].ID, PlanMinutes: 20})
	if err != nil {
		t.Fatalf("StartTodayItem(clean confirmation) error = %v", err)
	}
	if started.Queue.Items[0].Type != QueueReview {
		t.Fatalf("clean confirmation queue = %+v", started.Queue)
	}
	work, err := service.NextWorkItem("learner", "course-a")
	if err != nil {
		t.Fatalf("NextWorkItem(clean confirmation) error = %v", err)
	}
	if work.Item.Type != QueueReview || work.Node.ID != "a-root" {
		t.Fatalf("clean confirmation work = %+v", work)
	}
}

func TestTodayHonorsRollingWeeklyTimeBudget(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{WeeklyMinutes: 30, DefaultSessionMinutes: 20}); err != nil {
		t.Fatal(err)
	}
	event, err := NewEvent(EventProblemAnswered, "learner", "course-a", "session", "a-root", ProblemAnsweredPayload{
		KnowledgePointID: "a-cap", ProblemID: "a-acquire", Answer: "A", DurationMS: 29 * 60 * 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	event.ID = "evt_budget"
	event.At = now.Add(-time.Hour)
	if err := store.AppendEvent(event); err != nil {
		t.Fatal(err)
	}
	plan, err := service.Today("learner", 20)
	if err != nil {
		t.Fatal(err)
	}
	if plan.AvailableMinutes != 1 || len(plan.Items) != 0 || !strings.Contains(plan.Explanation, "weekly learning budget") {
		t.Fatalf("budgeted plan = %+v", plan)
	}
}

func TestCapabilityReviewIntervalRespondsToAssessmentConfidence(t *testing.T) {
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course-a", ReleaseID: "course-a@test", CapabilityID: "a-cap"}
	highProfile := NewLearnerProfile("high")
	high := validTestEvidence(reference)
	high.RollupNode = NodeRef{CourseID: "course-a", NodeID: "a-root"}
	applyTestEvidenceEvent(t, &highProfile, "high-confidence", base, high)

	lowProfile := NewLearnerProfile("low")
	low := high
	low.AssessorConfidence = 0.5
	applyTestEvidenceEvent(t, &lowProfile, "low-confidence", base, low)

	highDue := highProfile.CapabilityState[reference.QualifiedID()].NextReviewAt
	lowDue := lowProfile.CapabilityState[reference.QualifiedID()].NextReviewAt
	if !lowDue.Before(highDue) || lowDue.Sub(base) >= 20*time.Hour {
		t.Fatalf("confidence-aware review dates: low=%s high=%s", lowDue, highDue)
	}
}

func TestPlacementDebriefWeeklyOutlookAndHTTPProductRoutes(t *testing.T) {
	store := newLearningProductStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	startedDiagnostic, err := NewEvent(EventDiagnosticStarted, "learner", "course-a", "", "", DiagnosticStartedPayload{MaxQuestions: 2})
	if err != nil {
		t.Fatal(err)
	}
	startedDiagnostic.ID = "evt_diagnostic_start"
	startedDiagnostic.At = now.Add(-2 * time.Hour)
	if err := store.AppendEvent(startedDiagnostic); err != nil {
		t.Fatal(err)
	}
	answeredDiagnostic, err := NewEvent(EventDiagnosticAnswered, "learner", "course-a", "", "a-root", DiagnosticAnsweredPayload{Passed: false})
	if err != nil {
		t.Fatal(err)
	}
	answeredDiagnostic.ID = "evt_diagnostic_answer"
	answeredDiagnostic.At = now.Add(-time.Hour)
	if err := store.AppendEvent(answeredDiagnostic); err != nil {
		t.Fatal(err)
	}
	report, err := service.PlacementReport("learner", "course-a")
	if err != nil {
		t.Fatal(err)
	}
	if report.QuestionsAnswered != 1 || report.MaxQuestions != 2 || report.SamplingCoverage != 0.5 ||
		len(report.FailedProbes) != 1 || report.FailedProbes[0] != "a-root" || report.Explanation == "" {
		t.Fatalf("placement report = %+v", report)
	}

	// Start a fresh ordinary learner session to produce a debrief with real
	// criterion evidence and canonical attempt timing.
	if _, err := service.CancelDiagnostic("learner", "course-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateLearningContract("learner", LearningContractUpdate{
		WeeklyMinutes: 120, DefaultSessionMinutes: 20,
		Goals: []LearningGoal{{ID: "goal-a", Title: "Continue course A", CourseIDs: []ID{"course-a"}, Priority: 3}},
	}); err != nil {
		t.Fatal(err)
	}
	plan, err := service.Today("learner", 20)
	if err != nil || len(plan.Items) == 0 {
		t.Fatalf("Today() = %+v, %v", plan, err)
	}
	start, err := service.StartTodayItem("learner", TodayStartRequest{CandidateID: plan.Items[0].ID, PlanMinutes: 20})
	if err != nil {
		t.Fatal(err)
	}
	work, err := service.NextWorkItem("learner", start.Queue.CourseID)
	if err != nil {
		t.Fatal(err)
	}
	kp := work.Node.KnowledgePoints[0]
	problem := kp.Problems[0]
	result, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: start.Queue.CourseID, QueueID: start.Queue.ID,
		NodeID: work.Node.ID, KnowledgePointID: kp.ID, ProblemID: problem.ID,
		Answer: "A", DurationMS: 120_000,
	})
	if err != nil || !result.Satisfactory {
		t.Fatalf("SubmitAnswer() = %+v, %v", result, err)
	}
	debrief, err := service.SessionDebrief("learner", start.Queue.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if debrief.Attempts != 1 || debrief.IndependentEvidence != 1 || debrief.ActiveMinutes != 2 || len(debrief.Capabilities) != 1 {
		t.Fatalf("debrief = %+v", debrief)
	}
	outlook, err := service.WeeklyOutlook("learner")
	if err != nil {
		t.Fatal(err)
	}
	if outlook.WeeklyMinutes != 120 || outlook.RemainingMinutes >= outlook.WeeklyMinutes || outlook.Explanation == "" {
		t.Fatalf("outlook = %+v", outlook)
	}

	handler := newAuthorizedTestHandler(t, service)
	for _, path := range []string{
		"/learners/learner/today?minutes=20", "/learners/learner/knowledge-map",
		"/learners/learner/debrief?session=" + string(start.Queue.SessionID),
		"/learners/learner/weekly-outlook", "/learners/learner/courses/course-a/placement-report",
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %s", path, recorder.Code, recorder.Body.String())
		}
	}
	contractBody := bytes.NewBufferString(`{"weekly_minutes":150,"default_session_minutes":25,"goals":[]}`)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, "/learners/learner/learning-contract", contractBody))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"weekly_minutes":150`) {
		t.Fatalf("PUT learning contract = %d %s", recorder.Code, recorder.Body.String())
	}
}

func newLearningProductStore(t *testing.T) Store {
	t.Helper()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "a", "course.json"), learningProductCourse("course-a", "Course A", "a-root", "a-cap", "a"))
	writeTestCourse(t, filepath.Join(courseRoot, "b", "course.json"), learningProductCourse("course-b", "Course B", "b-root", "b-cap", "b"))
	return NewStoreWithCourseRoot(t.TempDir(), courseRoot)
}

func learningProductCourse(courseID, title, nodeID, capabilityID, prefix string) Course {
	acquisition := false
	review := true
	return Course{
		ID: ID(courseID), Title: title,
		Nodes: []LessonNode{{
			ID: ID(nodeID), Title: title + " foundation", Summary: "A small eligible foundation.",
			KnowledgePoints: []KnowledgePoint{{
				ID: ID(capabilityID), Title: title + " capability", Exposition: "Learn the distinction.", Example: "A worked example.",
				Problems: []Problem{
					{ID: ID(prefix + "-acquire"), Type: ProblemMultipleChoice, Prompt: "Choose A.", Choices: []Choice{{ID: "A", Text: "A"}, {ID: "B", Text: "B"}}, CorrectAnswer: "A", ReservedForReview: &acquisition},
					{ID: ID(prefix + "-review"), Type: ProblemMultipleChoice, Prompt: "Choose A again.", Choices: []Choice{{ID: "A", Text: "A"}, {ID: "B", Text: "B"}}, CorrectAnswer: "A", ReservedForReview: &review},
				},
			}},
		}},
	}
}

func mapNodeStatus(knowledgeMap KnowledgeMap, courseID, nodeID ID) string {
	for _, course := range knowledgeMap.Courses {
		if course.CourseID != courseID {
			continue
		}
		for _, node := range course.Nodes {
			if node.Ref.NodeID == nodeID {
				return node.Status
			}
		}
	}
	return ""
}
