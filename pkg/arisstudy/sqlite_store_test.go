package arisstudy

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSQLiteSchemaMigratesIncrementally(t *testing.T) {
	dataRoot := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dataRoot, "aris.study.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}
	for _, statement := range sqliteSchemaV1 {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("apply v1 fixture: %v", err)
		}
	}
	if _, err := db.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (1, 'fixture')`); err != nil {
		t.Fatalf("record v1 fixture: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	store := NewStoreWithCourseRoot(dataRoot, t.TempDir())
	if err := store.Ensure(); err != nil {
		t.Fatalf("Ensure() migration error = %v", err)
	}
	migrated, err := store.database()
	if err != nil {
		t.Fatalf("database() error = %v", err)
	}
	var version int
	if err := migrated.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&version); err != nil {
		t.Fatalf("read migrated version: %v", err)
	}
	if version != sqliteSchemaVersion {
		t.Fatalf("schema version = %d, want %d", version, sqliteSchemaVersion)
	}
	if _, err := migrated.Exec(`INSERT INTO learners(id, created_at, planning_revision) VALUES ('migration-check', '', 3)`); err != nil {
		t.Fatalf("planning_revision column was not added: %v", err)
	}
	var generatedItemsTable string
	if err := migrated.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'generated_items'`).Scan(&generatedItemsTable); err != nil {
		t.Fatalf("generated_items table was not added: %v", err)
	}
	var freshItemJobsTable string
	if err := migrated.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'fresh_item_jobs'`).Scan(&freshItemJobsTable); err != nil {
		t.Fatalf("fresh_item_jobs table was not added: %v", err)
	}
	for _, table := range []string{"user_accounts", "auth_sessions"} {
		var migratedTable string
		if err := migrated.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&migratedTable); err != nil {
			t.Fatalf("%s table was not added: %v", table, err)
		}
	}
}

func TestSQLiteStorePersistsLearnerProjectionAcrossStoreInstances(t *testing.T) {
	dataRoot := t.TempDir()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw.json"), MathAcademyWayCourse())
	store := NewStoreWithCourseRoot(dataRoot, courseRoot)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	if _, err := service.RecordLessonCompleted("learner", "tmaw", "session", "active-learning", 2, 2); err != nil {
		t.Fatalf("RecordLessonCompleted() error = %v", err)
	}
	appendTestCapabilityEvidence(t, store, "learner", "tmaw", "tmaw@test", "session", "active-learning", "active-learning-core", service.now())

	reopened := NewStoreWithCourseRoot(dataRoot, courseRoot)
	profile, err := reopened.Learner("learner")
	if err != nil {
		t.Fatalf("reopened Learner() error = %v", err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	activity := ActivityRef{ID: lessonActivityID("tmaw", "active-learning"), Version: "tmaw@test"}
	if !profile.CapabilityState[reference.QualifiedID()].ReadyToLayer || profile.CapabilityState[reference.QualifiedID()].NextReviewAt.IsZero() ||
		profile.ActivityProgress[activity.QualifiedID()].Completions != 1 {
		t.Fatalf("reopened profile = %+v, want persisted capability state, review clock, and activity completion", profile)
	}
	if _, err := os.Stat(filepath.Join(dataRoot, "aris.study.db")); err != nil {
		t.Fatalf("SQLite database missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dataRoot, "events.jsonl")); !os.IsNotExist(err) {
		t.Fatalf("new writes should not create legacy events.jsonl; stat error = %v", err)
	}
}

func TestSQLiteStoreRestrictsAuthenticationDataPermissions(t *testing.T) {
	dataRoot := filepath.Join(t.TempDir(), "private-data")
	store := NewStoreWithCourseRoot(dataRoot, t.TempDir())
	if err := store.Ensure(); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{
		dataRoot:                                 0o700,
		filepath.Join(dataRoot, "aris.study.db"): 0o600,
	} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Fatalf("%s permissions = %o, want %o", path, got, want)
		}
	}
}

func TestSQLiteStoreImportsLegacyJSONLEvents(t *testing.T) {
	dataRoot := t.TempDir()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw.json"), MathAcademyWayCourse())
	event, err := NewEvent(EventLessonCompleted, "legacy", "tmaw", "session", "active-learning", LessonCompletedPayload{Correct: 1, Total: 1})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dataRoot, "events.jsonl"), append(data, '\n'), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	store := NewStoreWithCourseRoot(dataRoot, courseRoot)
	profile, err := store.Learner("legacy")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	activity := ActivityRef{ID: lessonActivityID("tmaw", "active-learning"), Version: "tmaw@test"}
	if profile.ActivityProgress[activity.QualifiedID()].Completions != 1 {
		t.Fatalf("legacy profile = %+v, want imported activity completion", profile)
	}
	if len(profile.CapabilityState) != 0 {
		t.Fatalf("legacy completion manufactured capability knowledge: %+v", profile.CapabilityState)
	}
	events, err := store.EventsForLearner("legacy")
	if err != nil || len(events) != 1 || events[0].ID != event.ID {
		t.Fatalf("imported events = %+v error=%v", events, err)
	}
}

func TestContentSignalsAreQueryableByProblem(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{answer: "Compare the definition with the worked example."}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	_, err := service.AskTutor(context.Background(), TutorQuestion{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		SessionID:        "session",
		QueueID:          "queue",
		NodeID:           "active-learning",
		KnowledgePointID: "active-learning-core",
		ProblemID:        "active-learning-core-mc1",
		ScreenIndex:      0,
		Question:         "The wording here is confusing; what distinction matters?",
	})
	if err != nil {
		t.Fatalf("AskTutor() error = %v", err)
	}
	if err := service.ReportPage(PageReport{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		SessionID:        "session",
		QueueID:          "queue",
		NodeID:           "active-learning",
		KnowledgePointID: "active-learning-core",
		ProblemID:        "active-learning-core-mc1",
		ScreenIndex:      2,
		PageKind:         "problem",
		Message:          "Two choices appear defensible.",
	}); err != nil {
		t.Fatalf("ReportPage() error = %v", err)
	}
	signals, err := store.ContentSignals(ContentSignalFilter{
		CourseID:  "tmaw",
		ProblemID: "active-learning-core-mc1",
	})
	if err != nil {
		t.Fatalf("ContentSignals() error = %v", err)
	}
	if len(signals) != 2 {
		t.Fatalf("signals = %+v, want chat and report", signals)
	}
	kinds := map[ContentSignalKind]bool{}
	for _, signal := range signals {
		kinds[signal.Kind] = true
	}
	if !kinds[ContentSignalTutorChat] || !kinds[ContentSignalProblemError] {
		t.Fatalf("signal kinds = %+v, want tutor_chat and reported_error", kinds)
	}
}

func TestProblemAttemptsHaveIndexedRelationalProjection(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	if _, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		NodeID:           "active-learning",
		KnowledgePointID: "active-learning-core",
		ProblemID:        "active-learning-core-mc1",
		Answer:           "B",
	}); err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	db, err := store.database()
	if err != nil {
		t.Fatalf("database() error = %v", err)
	}
	var attempts int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM problem_attempts
		WHERE course_id = ? AND problem_id = ? AND satisfactory = 1`,
		"tmaw", "active-learning-core-mc1",
	).Scan(&attempts); err != nil {
		t.Fatalf("query problem attempts: %v", err)
	}
	if attempts != 1 {
		t.Fatalf("problem attempts = %d, want 1", attempts)
	}
}

func TestProblemAttemptStatsPreserveOutcomeOrder(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 2, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	for _, answer := range []string{"A", "B"} {
		if _, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
			LearnerID:        "learner",
			CourseID:         "tmaw",
			SessionID:        queue.SessionID,
			QueueID:          queue.ID,
			NodeID:           "active-learning",
			KnowledgePointID: "active-learning-core",
			ProblemID:        "active-learning-core-mc1",
			Answer:           answer,
			DurationMS:       15_000,
		}); err != nil {
			t.Fatalf("SubmitAnswer(%q) error = %v", answer, err)
		}
	}
	stats, err := store.ProblemAttemptStats("learner", "tmaw", queue.SessionID, queue.ID, "active-learning")
	if err != nil {
		t.Fatalf("ProblemAttemptStats() error = %v", err)
	}
	if stats.Attempts != 2 || stats.Satisfactory != 1 || stats.Mistakes != 1 || stats.TrailingSatisfactory != 1 || stats.CompletedProblems != 1 || stats.AverageDurationMS() != 15_000 {
		t.Fatalf("attempt stats = %+v", stats)
	}
}
