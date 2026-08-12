package arisstudy

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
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
	if _, err := db.Exec(`INSERT INTO learners(id, created_at) VALUES ('ordered-learner', 'fixture')`); err != nil {
		t.Fatalf("insert migration learner fixture: %v", err)
	}
	for _, fixture := range []struct {
		id string
		at string
	}{{"inserted-first", "2026-07-21T13:00:00Z"}, {"inserted-second", "2026-07-21T12:00:00Z"}} {
		if _, err := db.Exec(`
			INSERT INTO events(id, event_type, occurred_at, learner_id, payload_json)
			VALUES (?, 'note_added', ?, 'ordered-learner', '{}')`, fixture.id, fixture.at); err != nil {
			t.Fatalf("insert migration event fixture: %v", err)
		}
	}
	if _, err := db.Exec(`
		INSERT INTO events(id, event_type, occurred_at, learner_id, course_id, session_id, node_id, payload_json)
		VALUES ('course-answer', 'problem_answered', '2026-07-21T14:00:00Z',
			'ordered-learner', 'course', 'session', 'node', '{"satisfactory":true}')`); err != nil {
		t.Fatalf("insert course activity migration fixture: %v", err)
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
	rows, err := migrated.Query(`
		SELECT id, learner_sequence FROM events
		WHERE learner_id = 'ordered-learner' ORDER BY learner_sequence`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ordered []string
	for rows.Next() {
		var id string
		var sequence int64
		if err := rows.Scan(&id, &sequence); err != nil {
			t.Fatal(err)
		}
		ordered = append(ordered, id)
		if sequence != int64(len(ordered)) {
			t.Fatalf("backfilled sequence = %d, want %d", sequence, len(ordered))
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ordered, []string{"inserted-first", "inserted-second", "course-answer"}) {
		t.Fatalf("backfilled event order = %v", ordered)
	}
	var aggregateVersion int64
	if err := migrated.QueryRow(`SELECT aggregate_version FROM learners WHERE id = 'ordered-learner'`).Scan(&aggregateVersion); err != nil {
		t.Fatal(err)
	}
	if aggregateVersion != 3 {
		t.Fatalf("backfilled aggregate version = %d, want 3", aggregateVersion)
	}
	var eventCount, problemAttempts, satisfactoryProblems int
	if err := migrated.QueryRow(`
		SELECT event_count, problem_attempts, satisfactory_problems
		FROM learner_course_activity WHERE learner_id = 'ordered-learner' AND course_id = 'course'`,
	).Scan(&eventCount, &problemAttempts, &satisfactoryProblems); err != nil {
		t.Fatalf("read backfilled course activity: %v", err)
	}
	if eventCount != 1 || problemAttempts != 1 || satisfactoryProblems != 1 {
		t.Fatalf("backfilled course activity = events %d attempts %d satisfactory %d", eventCount, problemAttempts, satisfactoryProblems)
	}
	var generatedItemsTable string
	if err := migrated.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'generated_items'`).Scan(&generatedItemsTable); err != nil {
		t.Fatalf("generated_items table was not added: %v", err)
	}
	var freshItemJobsTable string
	if err := migrated.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'fresh_item_jobs'`).Scan(&freshItemJobsTable); err != nil {
		t.Fatalf("fresh_item_jobs table was not added: %v", err)
	}
	for _, table := range []string{"user_accounts", "auth_sessions", "billing_accounts", "stripe_webhook_events"} {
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

func TestLearnerReplayUsesDatabaseCommitSequenceInsteadOfEventTimestamp(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 7, 21, 12, 0, 0, 0, time.UTC)
	contracts := []LearningContract{
		{Version: 2, PolicyVersion: LearningContractPolicyVersion, WeeklyMinutes: 120, DefaultSessionMinutes: 20, Constraints: []string{"first"}},
		{Version: 3, PolicyVersion: LearningContractPolicyVersion, WeeklyMinutes: 180, DefaultSessionMinutes: 30, Constraints: []string{"second"}},
	}
	for index, contract := range contracts {
		event, err := NewEvent(EventLearningContractUpdated, "learner", "", "", "", LearningContractUpdatedPayload{Contract: contract})
		if err != nil {
			t.Fatal(err)
		}
		event.At = base.Add(time.Duration(1-index) * time.Hour)
		if err := store.AppendEvent(event); err != nil {
			t.Fatal(err)
		}
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	for index, event := range events {
		if event.Sequence != int64(index+1) {
			t.Fatalf("event %d sequence = %d, want %d", index, event.Sequence, index+1)
		}
	}
	if events[len(events)-2].At.Before(events[len(events)-1].At) {
		t.Fatalf("fixture timestamps are not reversed: %+v", events)
	}
	live, err := store.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := ReplayLearner("learner", nil, events)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.LearningContract, live.LearningContract) || live.LearningContract.Version != 3 {
		t.Fatalf("live contract = %+v, replayed = %+v", live.LearningContract, replayed.LearningContract)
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
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 37, MaxItems: 1,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	_, err = service.AskTutor(context.Background(), TutorQuestion{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		SessionID:        queue.SessionID,
		QueueID:          queue.ID,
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
		SessionID:        queue.SessionID,
		QueueID:          queue.ID,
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

func TestConcurrentProblemAnswersCannotBothBecomeFreshEvidence(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	concurrentStore := NewStoreWithCourseRoot(store.Root, store.CourseRoot)
	if err := concurrentStore.Ensure(); err != nil {
		t.Fatal(err)
	}

	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	policy := testEvidencePolicy()
	policy.MinimumReadyObservations = 2
	makeAnswer := func(id ID) Event {
		observation := validTestEvidence(reference)
		observation.RollupNode = NodeRef{CourseID: "course", NodeID: "node"}
		observation.ActivityID = "problem"
		observation.EvidencePolicy = policy
		event, err := NewEvent(EventProblemAnswered, "learner", "course", "session", "node", ProblemAnsweredPayload{
			KnowledgePointID: "capability", ProblemID: "problem", Answer: "same answer",
			Satisfactory: true, Evidence: []EvidenceObservationPayload{observation},
		})
		if err != nil {
			t.Fatal(err)
		}
		event.ID = id
		event.At = time.Date(2026, 7, 21, 14, 0, 0, 0, time.UTC)
		return event
	}

	start := make(chan struct{})
	errorsByWriter := make(chan error, 2)
	var writers sync.WaitGroup
	for _, candidate := range []struct {
		store Store
		event Event
	}{
		{store: store, event: makeAnswer("evt_concurrent_answer_1")},
		{store: concurrentStore, event: makeAnswer("evt_concurrent_answer_2")},
	} {
		writers.Add(1)
		go func(candidate struct {
			store Store
			event Event
		}) {
			defer writers.Done()
			<-start
			errorsByWriter <- candidate.store.AppendEvent(candidate.event)
		}(candidate)
	}
	close(start)
	writers.Wait()
	close(errorsByWriter)
	for err := range errorsByWriter {
		if err != nil {
			t.Fatalf("concurrent AppendEvent() error = %v", err)
		}
	}

	observations, err := store.EvidenceObservations(EvidenceFilter{
		LearnerID: "learner", CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability",
	})
	if err != nil {
		t.Fatal(err)
	}
	fresh := 0
	for _, observation := range observations {
		if observation.Fresh {
			fresh++
		}
	}
	if len(observations) != 2 || fresh != 1 {
		t.Fatalf("observations = %+v, want exactly one of two attempts classified fresh", observations)
	}
	profile, err := store.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	state := profile.CapabilityState[reference.QualifiedID()]
	if state.ReadyToLayer || state.Criteria["correctness"].ReadyEvidenceCount != 1 {
		t.Fatalf("duplicate problem certified capability evidence: %+v", state)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := ReplayLearner("learner", nil, events)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.CapabilityState, profile.CapabilityState) {
		t.Fatalf("replayed capability state differs from live state\nlive: %+v\nreplayed: %+v", profile.CapabilityState, replayed.CapabilityState)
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
