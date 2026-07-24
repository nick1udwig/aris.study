package arisstudy

import (
	"context"
	"testing"
	"time"
)

func TestBoundedLearnerQueriesDoNotDecodeUnrelatedHistory(t *testing.T) {
	store := NewStoreWithCourseRoot(t.TempDir(), t.TempDir())
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2030, 7, 21, 12, 0, 0, 0, time.UTC)
	appendProjectionTestEvent(t, store, "old-session", "evt_old_session", base, EventSessionStarted, map[string]any{"started_at": base.Format(time.RFC3339Nano)})
	appendProjectionTestEvent(t, store, "old-session", "evt_old_answer", base.Add(time.Minute), EventProblemAnswered, ProblemAnsweredPayload{
		ReleaseID: "course@0", QueueID: "old-queue", KnowledgePointID: "cap", ProblemID: "old",
		Answer: "old", Satisfactory: false, DurationMS: 30_000,
	})
	appendProjectionTestEvent(t, store, "current-session", "evt_current_session", base.Add(2*time.Minute), EventSessionStarted, map[string]any{"started_at": base.Add(2 * time.Minute).Format(time.RFC3339Nano)})
	appendProjectionTestEvent(t, store, "current-session", "evt_current_answer", base.Add(3*time.Minute), EventProblemAnswered, ProblemAnsweredPayload{
		ReleaseID: "course@0", QueueID: "current-queue", KnowledgePointID: "cap", ProblemID: "current",
		Answer: "current", Satisfactory: true, DurationMS: 60_000,
	})
	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE events SET payload_json = 'not-json' WHERE id = 'evt_old_answer'`); err != nil {
		t.Fatal(err)
	}

	debrief, err := service.SessionDebrief("learner", "current-session")
	if err != nil {
		t.Fatalf("SessionDebrief() decoded another session: %v", err)
	}
	if debrief.Attempts != 1 || debrief.ActiveMinutes != 1 {
		t.Fatalf("SessionDebrief() = %+v, want one current-session minute", debrief)
	}
	minutes, err := service.studyMinutesSince("learner", base.Add(-time.Minute))
	if err != nil || minutes != 2 {
		t.Fatalf("studyMinutesSince() = %d, %v, want two rounded aggregate minutes", minutes, err)
	}
	reader := newServiceTutorContextReader(service, "learner")
	recent, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{View: TutorContextRecentEvents, Limit: 1})
	if err != nil {
		t.Fatalf("recent events decoded outside its page: %v", err)
	}
	data := recent.Data.(tutorRecentEventsData)
	if recent.Page.Total != 5 || len(data.Events) != 1 || data.Events[0].ID != "evt_current_answer" {
		t.Fatalf("recent events = %+v page=%+v", data, recent.Page)
	}
	history, err := reader.ReadTutorContext(context.Background(), TutorContextQuery{View: TutorContextCourseHistory, CourseID: "course"})
	if err == nil {
		t.Fatalf("course history unexpectedly found an absent catalog course: %+v", history)
	}
	activities, err := store.LearnerCourseActivities("learner")
	if err != nil {
		t.Fatalf("LearnerCourseActivities() decoded raw history: %v", err)
	}
	if got := activities["course"]; got.EventCount != 4 || got.ProblemAttempts != 2 || got.SatisfactoryProblems != 1 {
		t.Fatalf("LearnerCourseActivities() = %+v", got)
	}
}

func TestEventAppendDoesNotReloadHistoryOrRewriteUnchangedCollections(t *testing.T) {
	store := NewStoreWithCourseRoot(t.TempDir(), t.TempDir())
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 7, 21, 12, 0, 0, 0, time.UTC)
	queueEvent, err := NewEvent(EventQueuePlanned, "learner", "course", "session", "", LessonQueue{
		ID: "queue", CourseID: "course", SessionID: "session", CreatedAt: base,
		Items: []QueueItem{{Type: QueueLesson, NodeID: "node"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	queueEvent.ID, queueEvent.At = "evt_queue", base
	if err := store.AppendEvent(queueEvent); err != nil {
		t.Fatal(err)
	}
	appendProjectionTestEvent(t, store, "session", "evt_answer", base.Add(time.Minute), EventProblemAnswered, ProblemAnsweredPayload{
		ReleaseID: "course@0", QueueID: "queue", KnowledgePointID: "cap", ProblemID: "problem",
		Answer: "answer", Satisfactory: true, DurationMS: 1_000,
	})
	note, err := NewEvent(EventNoteAdded, "learner", "course", "session", "node", NoteAddedPayload{Source: "learner", Content: "keep me"})
	if err != nil {
		t.Fatal(err)
	}
	note.ID, note.At = "evt_note", base.Add(2*time.Minute)
	if err := store.AppendEvent(note); err != nil {
		t.Fatal(err)
	}
	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE problem_attempts SET created_at = 'invalid-time' WHERE event_id = 'evt_answer'`); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE TRIGGER reject_queue_rewrite BEFORE DELETE ON lesson_queues BEGIN SELECT RAISE(FAIL, 'queue rewritten'); END`,
		`CREATE TRIGGER reject_note_rewrite BEFORE DELETE ON learner_notes BEGIN SELECT RAISE(FAIL, 'note rewritten'); END`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	override, err := NewEvent(EventTodayPlanOverridden, "learner", "", "", "", TodayPlanOverriddenPayload{
		PolicyVersion: TodayPolicyVersion, RecommendedID: "a", SelectedID: "b", Reason: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	override.ID, override.At = "evt_override", base.Add(3*time.Minute)
	if err := store.AppendEvent(override); err != nil {
		t.Fatalf("AppendEvent() touched historical attempts or unchanged collections: %v", err)
	}
	var queues, notes int
	if err := db.QueryRow(`SELECT COUNT(*) FROM lesson_queues WHERE learner_id = 'learner'`).Scan(&queues); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM learner_notes WHERE learner_id = 'learner'`).Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if queues != 1 || notes != 1 {
		t.Fatalf("collections after append: queues=%d notes=%d", queues, notes)
	}
}

func appendProjectionTestEvent(t *testing.T, store Store, sessionID, eventID ID, at time.Time, eventType EventType, payload any) {
	t.Helper()
	event, err := NewEvent(eventType, "learner", "course", sessionID, "node", payload)
	if err != nil {
		t.Fatal(err)
	}
	event.ID, event.At = eventID, at
	if err := store.AppendEvent(event); err != nil {
		t.Fatalf("AppendEvent(%s): %v", eventID, err)
	}
}
