package arisstudy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SQLitePostgresMigrationReport records the row-level reconciliation performed
// by MigrateSQLiteToPostgres.
type SQLitePostgresMigrationReport struct {
	Tables  int              `json:"tables"`
	Rows    int64            `json:"rows"`
	ByTable map[string]int64 `json:"by_table"`
}

// Tables are ordered by their foreign-key dependencies. schema_migrations is
// deliberately excluded because PostgreSQL has its own migration history.
var sqlitePostgresCopyOrder = []string{
	"learners",
	"events",
	"sessions",
	"lesson_queues",
	"queue_items",
	"learner_notes",
	"problem_attempts",
	"tutor_chats",
	"content_reports",
	"idempotency_records",
	"assistance_events",
	"capability_observations",
	"works",
	"editions",
	"segments",
	"source_packets",
	"source_packet_segments",
	"activity_definitions",
	"activity_attempts",
	"activity_stage_submissions",
	"artifacts",
	"artifact_revisions",
	"dialogue_sessions",
	"dialogue_turns",
	"assessment_jobs",
	"assessment_calibration_cases",
	"assessment_calibration_runs",
	"assessment_adjudications",
	"reading_guides",
	"reading_annotations",
	"learning_studies",
	"study_assignments",
	"generated_items",
	"fresh_item_jobs",
	"user_accounts",
	"auth_sessions",
	"learner_course_activity",
	"learner_problem_history",
	"billing_accounts",
	"stripe_webhook_events",
}

// MigrateSQLiteToPostgres copies a fully migrated SQLite store to a fresh
// PostgreSQL schema in one PostgreSQL transaction. The target must be empty so
// a partial or repeated import can never merge two histories accidentally.
func MigrateSQLiteToPostgres(ctx context.Context, sqliteRoot, courseRoot, databaseURL string) (SQLitePostgresMigrationReport, error) {
	report := SQLitePostgresMigrationReport{ByTable: map[string]int64{}}
	if strings.TrimSpace(databaseURL) == "" {
		return report, errors.New("DATABASE_URL is required for PostgreSQL migration")
	}
	sqlitePath := filepath.Join(sqliteRoot, "aris.study.db")
	legacyPath := filepath.Join(sqliteRoot, "events.jsonl")
	if _, err := os.Stat(sqlitePath); errors.Is(err, os.ErrNotExist) {
		if _, legacyErr := os.Stat(legacyPath); errors.Is(legacyErr, os.ErrNotExist) {
			return report, fmt.Errorf("no SQLite database or legacy event log found beneath %s", sqliteRoot)
		} else if legacyErr != nil {
			return report, fmt.Errorf("inspect legacy event log: %w", legacyErr)
		}
	} else if err != nil {
		return report, fmt.Errorf("inspect SQLite database: %w", err)
	}

	source := NewStoreWithCourseRoot(sqliteRoot, courseRoot)
	if err := source.Ensure(); err != nil {
		return report, fmt.Errorf("open and migrate SQLite source: %w", err)
	}
	defer source.Close()
	target := NewPostgresStore(databaseURL, sqliteRoot, courseRoot)
	if err := target.Ensure(); err != nil {
		return report, fmt.Errorf("open PostgreSQL target: %w", err)
	}
	defer target.Close()

	sourceDB, err := source.database()
	if err != nil {
		return report, err
	}
	targetDB, err := target.database()
	if err != nil {
		return report, err
	}
	sourceTx, err := sourceDB.raw.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return report, fmt.Errorf("begin consistent SQLite snapshot: %w", err)
	}
	defer sourceTx.Rollback()
	tx, err := targetDB.raw.BeginTx(ctx, nil)
	if err != nil {
		return report, fmt.Errorf("begin PostgreSQL import: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(0x41524953494d5054)); err != nil {
		return report, fmt.Errorf("lock PostgreSQL import: %w", err)
	}
	// Keep a mistakenly started application instance from racing the import.
	// Writes that arrive after these locks wait for the all-or-nothing import.
	if _, err := tx.ExecContext(ctx, `LOCK TABLE `+strings.Join(sqlitePostgresCopyOrder, ", ")+` IN ACCESS EXCLUSIVE MODE`); err != nil {
		return report, fmt.Errorf("lock PostgreSQL target tables: %w", err)
	}

	for _, table := range sqlitePostgresCopyOrder {
		var count int64
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&count); err != nil {
			return report, fmt.Errorf("inspect PostgreSQL table %s: %w", table, err)
		}
		if count != 0 {
			return report, fmt.Errorf("PostgreSQL target is not empty: table %s has %d row(s)", table, count)
		}
	}

	for _, table := range sqlitePostgresCopyOrder {
		copied, err := copySQLiteTable(ctx, sourceTx, tx, table)
		if err != nil {
			return report, err
		}
		report.ByTable[table] = copied
		report.Rows += copied
	}
	report.Tables = len(sqlitePostgresCopyOrder)

	for _, table := range sqlitePostgresCopyOrder {
		var count int64
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&count); err != nil {
			return report, fmt.Errorf("verify PostgreSQL table %s: %w", table, err)
		}
		if count != report.ByTable[table] {
			return report, fmt.Errorf("PostgreSQL table %s has %d rows after copy, want %d", table, count, report.ByTable[table])
		}
	}
	if err := sourceTx.Commit(); err != nil {
		return report, fmt.Errorf("close SQLite migration snapshot: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return report, fmt.Errorf("commit PostgreSQL import: %w", err)
	}
	return report, nil
}

func copySQLiteTable(ctx context.Context, source *sql.Tx, target *sql.Tx, table string) (int64, error) {
	rows, err := source.QueryContext(ctx, `SELECT * FROM `+table)
	if err != nil {
		return 0, fmt.Errorf("read SQLite table %s: %w", table, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("read SQLite columns for %s: %w", table, err)
	}
	quotedColumns := make([]string, len(columns))
	placeholders := make([]string, len(columns))
	for index, column := range columns {
		quotedColumns[index] = `"` + strings.ReplaceAll(column, `"`, `""`) + `"`
		placeholders[index] = fmt.Sprintf("$%d", index+1)
	}
	insert := `INSERT INTO ` + table + ` (` + strings.Join(quotedColumns, ", ") + `) VALUES (` + strings.Join(placeholders, ", ") + `)`
	var copied int64
	for rows.Next() {
		values := make([]any, len(columns))
		destinations := make([]any, len(columns))
		for index := range values {
			destinations[index] = &values[index]
		}
		if err := rows.Scan(destinations...); err != nil {
			return 0, fmt.Errorf("scan SQLite table %s: %w", table, err)
		}
		if _, err := target.ExecContext(ctx, insert, values...); err != nil {
			return 0, fmt.Errorf("copy SQLite table %s row %d: %w", table, copied+1, err)
		}
		copied++
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate SQLite table %s: %w", table, err)
	}
	return copied, nil
}
