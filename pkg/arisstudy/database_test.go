package arisstudy

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPostgresParameterBinding(t *testing.T) {
	query := "SELECT * FROM records WHERE first = ? AND second IN (?, ?)"
	want := "SELECT * FROM records WHERE first = $1 AND second IN ($2, $3)"
	if got := rebindSQL(dialectPostgres, query); got != want {
		t.Fatalf("rebindSQL() = %q, want %q", got, want)
	}
	if got := rebindSQL(dialectSQLite, query); got != query {
		t.Fatalf("SQLite query changed to %q", got)
	}
}

func TestPostgresBaselineCoversEveryCurrentSQLiteTable(t *testing.T) {
	store := NewStoreWithCourseRoot(t.TempDir(), t.TempDir())
	if err := store.Ensure(); err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name <> 'schema_migrations' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var sqliteTables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		sqliteTables = append(sqliteTables, table)
	}
	want := append([]string(nil), sqlitePostgresCopyOrder...)
	sort.Strings(want)
	if !reflect.DeepEqual(sqliteTables, want) {
		t.Fatalf("PostgreSQL copy coverage differs from SQLite\nSQLite: %v\nPostgreSQL: %v", sqliteTables, want)
	}
	for _, forbidden := range []string{"INSERT OR", " BLOB ", "X''", "json_extract(", "json_array_length("} {
		if strings.Contains(postgresSchemaSQL, forbidden) {
			t.Fatalf("PostgreSQL schema contains SQLite syntax %q", forbidden)
		}
	}
	postgresColumns := postgresBaselineColumns(t)
	for _, table := range sqlitePostgresCopyOrder {
		columnRows, err := db.Query(`PRAGMA table_info(` + table + `)`)
		if err != nil {
			t.Fatal(err)
		}
		var sqliteColumns []string
		for columnRows.Next() {
			var ordinal, notNull, primaryKey int
			var name, dataType string
			var defaultValue any
			if err := columnRows.Scan(&ordinal, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
				columnRows.Close()
				t.Fatal(err)
			}
			sqliteColumns = append(sqliteColumns, name)
		}
		columnRows.Close()
		sort.Strings(sqliteColumns)
		columns := append([]string(nil), postgresColumns[table]...)
		sort.Strings(columns)
		if !reflect.DeepEqual(sqliteColumns, columns) {
			t.Fatalf("PostgreSQL columns for %s differ from SQLite\nSQLite: %v\nPostgreSQL: %v", table, sqliteColumns, columns)
		}
	}
}

func postgresBaselineColumns(t *testing.T) map[string][]string {
	t.Helper()
	result := map[string][]string{}
	current := ""
	for _, raw := range strings.Split(postgresSchemaSQL, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "CREATE TABLE ") {
			current = strings.Fields(line)[2]
			continue
		}
		if current == "" {
			continue
		}
		if line == ");" {
			current = ""
			continue
		}
		if line == "" {
			continue
		}
		upper := strings.ToUpper(line)
		if strings.HasPrefix(upper, "PRIMARY ") || strings.HasPrefix(upper, "FOREIGN ") ||
			strings.HasPrefix(upper, "UNIQUE ") || strings.HasPrefix(upper, "CHECK ") ||
			strings.HasPrefix(upper, "REFERENCES ") {
			continue
		}
		name := strings.Trim(strings.Fields(line)[0], `",`)
		result[current] = append(result[current], name)
	}
	return result
}

func TestPostgresStoreRequiresDatabaseURL(t *testing.T) {
	store := NewPostgresStore("", t.TempDir(), t.TempDir())
	if err := store.Ensure(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("Ensure() error = %v, want DATABASE_URL requirement", err)
	}
}

func TestPostgresDatabaseURLValidation(t *testing.T) {
	for _, test := range []struct {
		name       string
		value      string
		requireTLS bool
		wantError  bool
	}{
		{name: "local development", value: "postgres://aris:dev@127.0.0.1:5432/aris?sslmode=disable"},
		{name: "production TLS", value: "postgresql://aris:secret@db.example.com/aris?sslmode=verify-full", requireTLS: true},
		{name: "production require", value: "postgres://aris:secret@db.example.com/aris?sslmode=require", requireTLS: true},
		{name: "missing", wantError: true},
		{name: "wrong scheme", value: "sqlite:///tmp/aris.db", wantError: true},
		{name: "malformed credentials", value: "postgres://aris:do-not-leak%zz@db.example.com/aris", wantError: true},
		{name: "missing database", value: "postgres://db.example.com", wantError: true},
		{name: "production plaintext", value: "postgres://aris:secret@db.example.com/aris?sslmode=disable", requireTLS: true, wantError: true},
		{name: "production implicit fallback", value: "postgres://aris:secret@db.example.com/aris", requireTLS: true, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := ValidatePostgresDatabaseURL(test.value, test.requireTLS)
			if (err != nil) != test.wantError {
				t.Fatalf("ValidatePostgresDatabaseURL() error = %v, wantError=%t", err, test.wantError)
			}
			if err != nil && strings.Contains(err.Error(), "do-not-leak") {
				t.Fatalf("ValidatePostgresDatabaseURL() leaked credentials: %v", err)
			}
		})
	}
}

func TestPostgresRepositoryIntegration(t *testing.T) {
	databaseURL := strings.TrimSpace(os.Getenv("ARIS_STUDY_TEST_DATABASE_URL"))
	if databaseURL == "" {
		t.Skip("set ARIS_STUDY_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	testURL, cleanup := postgresTestSchema(t, databaseURL)
	defer cleanup()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw.json"), MathAcademyWayCourse())
	store := NewPostgresStore(testURL, t.TempDir(), courseRoot)
	if err := store.Ensure(); err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	digest := sha256.Sum256([]byte("a sufficiently long test password"))
	if _, err := sessions.RegisterLearner(service, "learner", hex.EncodeToString(digest[:])); err != nil {
		t.Fatalf("RegisterLearner() error = %v", err)
	}
	if _, err := sessions.Login("learner", hex.EncodeToString(digest[:]), "127.0.0.1:1", time.Now().UTC()); err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	second := NewPostgresStore(testURL, t.TempDir(), courseRoot)
	if err := second.Ensure(); err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	start := make(chan struct{})
	errorsByWriter := make(chan error, 2)
	var writers sync.WaitGroup
	for index, candidate := range []Store{store, second} {
		writers.Add(1)
		go func(index int, candidate Store) {
			defer writers.Done()
			<-start
			event, err := NewEvent(EventNoteAdded, "learner", "", "", "notes", NoteAddedPayload{Content: fmt.Sprintf("note-%d", index)})
			if err == nil {
				event.ID = ID(fmt.Sprintf("evt_postgres_concurrent_%d", index))
				err = candidate.AppendEvent(event)
			}
			errorsByWriter <- err
		}(index, candidate)
	}
	close(start)
	writers.Wait()
	close(errorsByWriter)
	for err := range errorsByWriter {
		if err != nil {
			t.Fatalf("concurrent PostgreSQL AppendEvent() error = %v", err)
		}
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	for index, event := range events {
		if event.Sequence != int64(index+1) {
			t.Fatalf("event sequence %d = %d", index, event.Sequence)
		}
	}
	processed, err := store.applyBillingWebhookEvent("evt_stripe_postgres", "customer.subscription.updated", time.Now().UTC(), &billingWebhookUpdate{
		Username: "learner", CustomerID: "cus_postgres", SubscriptionID: "sub_postgres",
		PriceID: "price_postgres", Status: BillingStatusActive, EventCreatedAt: time.Now().UTC(),
	}, time.Now().UTC())
	if err != nil || !processed {
		t.Fatalf("applyBillingWebhookEvent() processed=%t error=%v", processed, err)
	}
	billing, found, err := store.billingAccountForLearner("learner")
	if err != nil || !found || billing.Status != BillingStatusActive {
		t.Fatalf("billing = %+v found=%t error=%v", billing, found, err)
	}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "postgres-workspace", Version: "v1", Kind: ActivityDialogue, Title: "PostgreSQL workspace",
		EstimatedMinutes: 5, Support: SupportPolicy{MaxAssistanceLevel: 1},
		Stages: []ActivityStage{{ID: "work", Kind: StageAttempt, Title: "Work", Required: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: definition.ID, ActivityVersion: definition.Version})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{StageID: "work", Response: "PostgreSQL stage response"})
	if err != nil || attempt.CurrentStageIndex != 1 {
		t.Fatalf("SubmitActivityStage() = %+v error=%v", attempt, err)
	}
	attempt, err = service.CompleteActivityAttempt("learner", attempt.ID)
	if err != nil || attempt.Status != AttemptCompleted {
		t.Fatalf("CompleteActivityAttempt() = %+v error=%v", attempt, err)
	}
	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO assessment_jobs(
		id, learner_id, attempt_id, artifact_revision_id, stage_id, kind,
		rubric_json, status, created_at
	) VALUES (?, ?, ?, ?, ?, ?, '{}', 'queued', ?)`,
		"job_postgres_claim", "learner", attempt.ID, "revision-postgres", "work", "blind", formatSQLTime(time.Now().UTC())); err != nil {
		t.Fatal(err)
	}
	assessment, handled, err := store.ClaimNextAssessmentJob("assessment-worker", time.Now().UTC())
	if err != nil || !handled || assessment.ID != "job_postgres_claim" || assessment.AttemptCount != 1 {
		t.Fatalf("ClaimNextAssessmentJob() = %+v handled=%t error=%v", assessment, handled, err)
	}
	agent := &stubFreshItemAgent{drafts: []GeneratedItemDraft{generatedItemDraftFixture()}, review: generatedItemReviewFixture()}
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	request := generatedItemRequestFixture()
	job, created, err := service.RequestFreshItems(RequestFreshItemJob{
		Target: request.Target, Partition: GeneratedPartitionReview, Count: 1,
		Trigger: FreshItemTriggerAdmin, RequestedBy: "postgres-integration",
	})
	if err != nil || !created {
		t.Fatalf("RequestFreshItems() = %+v created=%t error=%v", job, created, err)
	}
	claimed, handled, err := store.ClaimNextFreshItemJob("postgres-worker", time.Now().UTC(), time.Minute)
	if err != nil || !handled || claimed.ID != job.ID || claimed.AttemptCount != 1 {
		t.Fatalf("ClaimNextFreshItemJob() = %+v handled=%t error=%v", claimed, handled, err)
	}
}

func TestSQLiteToPostgresMigrationIntegration(t *testing.T) {
	databaseURL := strings.TrimSpace(os.Getenv("ARIS_STUDY_TEST_DATABASE_URL"))
	if databaseURL == "" {
		t.Skip("set ARIS_STUDY_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	testURL, cleanup := postgresTestSchema(t, databaseURL)
	defer cleanup()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw.json"), MathAcademyWayCourse())
	sourceRoot := t.TempDir()
	source := NewStoreWithCourseRoot(sourceRoot, courseRoot)
	service := NewService(source, stubPlanner{})
	sessions := NewSessionAuthenticator(source, false)
	digest := sha256.Sum256([]byte("another sufficiently long password"))
	if _, err := sessions.RegisterLearner(service, "migrated", hex.EncodeToString(digest[:])); err != nil {
		t.Fatal(err)
	}
	if _, err := source.applyBillingWebhookEvent("evt_stripe_sqlite", "customer.subscription.updated", time.Now().UTC(), &billingWebhookUpdate{
		Username: "migrated", CustomerID: "cus_migrated", SubscriptionID: "sub_migrated",
		PriceID: "price_migrated", Status: BillingStatusActive, EventCreatedAt: time.Now().UTC(),
	}, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	idempotencyAt := time.Now().UTC()
	requestHash := strings.Repeat("a", 64)
	if _, claimed, err := source.ClaimIdempotency("migration-test", "request", requestHash, "sqlite-claim", idempotencyAt); err != nil || !claimed {
		t.Fatalf("ClaimIdempotency() claimed=%t error=%v", claimed, err)
	}
	if err := source.CompleteIdempotency("migration-test", "request", requestHash, "sqlite-claim", IdempotencyResult{
		StatusCode: 201, Header: map[string][]string{"Content-Type": {"application/json"}}, Body: []byte(`{"migrated":true}`),
	}, idempotencyAt.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := source.Close(); err != nil {
		t.Fatal(err)
	}

	report, err := MigrateSQLiteToPostgres(t.Context(), sourceRoot, courseRoot, testURL)
	if err != nil {
		t.Fatal(err)
	}
	if report.Tables != len(sqlitePostgresCopyOrder) || report.Rows == 0 || report.ByTable["user_accounts"] != 1 {
		t.Fatalf("migration report = %+v", report)
	}
	target := NewPostgresStore(testURL, t.TempDir(), courseRoot)
	if err := target.Ensure(); err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	account, err := target.userAccount("migrated")
	if err != nil || account.LearnerID != "migrated" {
		t.Fatalf("migrated account = %+v error=%v", account, err)
	}
	billing, found, err := target.billingAccountForLearner("migrated")
	if err != nil || !found || billing.Status != BillingStatusActive || billing.SubscriptionID != "sub_migrated" {
		t.Fatalf("migrated billing = %+v found=%t error=%v", billing, found, err)
	}
	replayed, claimed, err := target.ClaimIdempotency("migration-test", "request", requestHash, "postgres-claim", idempotencyAt.Add(time.Minute))
	if err != nil || claimed || !replayed.Completed || string(replayed.Body) != `{"migrated":true}` {
		t.Fatalf("migrated idempotency = %+v claimed=%t error=%v", replayed, claimed, err)
	}
	if _, err := MigrateSQLiteToPostgres(t.Context(), sourceRoot, courseRoot, testURL); err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Fatalf("second migration error = %v, want non-empty target refusal", err)
	}
}

func postgresTestSchema(t *testing.T, databaseURL string) (string, func()) {
	t.Helper()
	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Scheme == "" {
		t.Fatalf("ARIS_STUDY_TEST_DATABASE_URL must be a PostgreSQL URL: %v", err)
	}
	schema := fmt.Sprintf("aris_study_test_%d", time.Now().UnixNano())
	admin, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(`CREATE SCHEMA "` + schema + `"`); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	return parsed.String(), func() {
		_, _ = admin.Exec(`DROP SCHEMA "` + schema + `" CASCADE`)
		_ = admin.Close()
	}
}
