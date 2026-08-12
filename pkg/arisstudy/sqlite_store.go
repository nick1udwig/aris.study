package arisstudy

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const sqliteSchemaVersion = 29
const sqlTimeLayout = "2006-01-02T15:04:05.000000000Z07:00"

func (s Store) ensureDatabase() error {
	if s.state == nil {
		return errors.New("store must be created with NewStore or NewStoreWithCourseRoot")
	}
	s.state.once.Do(func() {
		if s.state.dialect == dialectPostgres {
			s.state.db, s.state.err = openPostgresDatabase(s.state.databaseURL)
			return
		}
		path := filepath.Join(s.Root, "aris.study.db")
		raw, err := sql.Open("sqlite", path)
		if err != nil {
			s.state.err = err
			return
		}
		// A single writer is ample for the local prototype and prevents SQLite
		// lock churn while background queue generation is active.
		raw.SetMaxOpenConns(1)
		raw.SetMaxIdleConns(1)
		for _, pragma := range []string{
			"PRAGMA foreign_keys = ON",
			"PRAGMA busy_timeout = 5000",
			"PRAGMA journal_mode = WAL",
		} {
			if _, err := raw.Exec(pragma); err != nil {
				raw.Close()
				s.state.err = fmt.Errorf("configure SQLite: %w", err)
				return
			}
		}
		if err := os.Chmod(path, 0o600); err != nil {
			raw.Close()
			s.state.err = fmt.Errorf("restrict SQLite database permissions: %w", err)
			return
		}
		if err := migrateSQLite(raw); err != nil {
			raw.Close()
			s.state.err = err
			return
		}
		db := &storeDB{raw: raw, dialect: dialectSQLite}
		if err := s.importLegacyEventLog(db); err != nil {
			raw.Close()
			s.state.err = err
			return
		}
		s.state.db = db
	})
	return s.state.err
}

func (s Store) database() (*storeDB, error) {
	if err := s.Ensure(); err != nil {
		return nil, err
	}
	return s.state.db, nil
}

func migrateSQLite(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at TEXT NOT NULL
		)`); err != nil {
		return fmt.Errorf("create schema migrations table: %w", err)
	}
	var version int
	if err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version > sqliteSchemaVersion {
		return fmt.Errorf("database schema version %d is newer than supported version %d", version, sqliteSchemaVersion)
	}
	for version < sqliteSchemaVersion {
		nextVersion := version + 1
		statements, ok := sqliteMigrations[nextVersion]
		if !ok {
			return fmt.Errorf("missing SQLite migration %d", nextVersion)
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		for _, statement := range statements {
			if _, err := tx.Exec(statement); err != nil {
				tx.Rollback()
				return fmt.Errorf("apply SQLite schema v%d: %w", nextVersion, err)
			}
		}
		if _, err := tx.Exec(
			"INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)",
			nextVersion,
			formatSQLTime(time.Now().UTC()),
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("record SQLite schema v%d: %w", nextVersion, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		version = nextVersion
	}
	return nil
}

var sqliteMigrations = map[int][]string{
	1: sqliteSchemaV1,
	2: {
		`ALTER TABLE learners ADD COLUMN planning_revision INTEGER NOT NULL DEFAULT 0`,
	},
	3: {
		`ALTER TABLE learners ADD COLUMN learning_state_json TEXT NOT NULL DEFAULT '{}'`,
		`ALTER TABLE mastery_records ADD COLUMN average_duration_ms INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE mastery_records ADD COLUMN timed_attempts INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE mastery_records ADD COLUMN fluent INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE mastery_records ADD COLUMN confidence REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE mastery_records ADD COLUMN provisional INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE problem_attempts ADD COLUMN duration_ms INTEGER NOT NULL DEFAULT 0`,
	},
	4: {
		`ALTER TABLE queue_items ADD COLUMN remediation_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE problem_attempts ADD COLUMN content_version TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE tutor_chats ADD COLUMN content_version TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE content_reports ADD COLUMN content_version TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE content_reports ADD COLUMN resolution TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE content_reports ADD COLUMN resolved_at TEXT NOT NULL DEFAULT ''`,
		`CREATE INDEX problem_attempts_version_idx ON problem_attempts(course_id, node_id, knowledge_point_id, problem_id, content_version, created_at)`,
		`CREATE INDEX content_reports_status_idx ON content_reports(status, created_at)`,
		`DROP VIEW content_quality_signals`,
		`CREATE VIEW content_quality_signals AS
			SELECT id, 'tutor_chat' AS kind, learner_id, course_id, session_id, queue_id,
				node_id, knowledge_point_id, problem_id, screen_index, '' AS page_kind,
				learner_message AS message, tutor_message AS response, provider,
				'' AS status, content_version, '' AS resolution, '' AS resolved_at, created_at
			FROM tutor_chats
			UNION ALL
			SELECT id, 'reported_error' AS kind, learner_id, course_id, session_id, queue_id,
				node_id, knowledge_point_id, problem_id, screen_index, page_kind,
				message, '' AS response, '' AS provider, status, content_version,
				resolution, resolved_at, created_at
			FROM content_reports`,
	},
	5: {
		`ALTER TABLE problem_attempts ADD COLUMN practice_mode TEXT NOT NULL DEFAULT ''`,
		`CREATE INDEX problem_attempts_practice_idx ON problem_attempts(learner_id, course_id, queue_id, node_id, practice_mode, created_at)`,
	},
	6: {
		`ALTER TABLE learners ADD COLUMN tenant_id TEXT NOT NULL DEFAULT 'default'`,
		`CREATE INDEX learners_tenant_idx ON learners(tenant_id, id)`,
		`CREATE TABLE idempotency_records (
			scope TEXT NOT NULL,
			idempotency_key TEXT NOT NULL,
			request_hash TEXT NOT NULL,
			state TEXT NOT NULL,
			status_code INTEGER NOT NULL DEFAULT 0,
			response_headers_json TEXT NOT NULL DEFAULT '{}',
			response_body BLOB NOT NULL DEFAULT X'',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			PRIMARY KEY (scope, idempotency_key),
			CHECK (state IN ('pending', 'completed'))
		)`,
		`CREATE INDEX idempotency_updated_idx ON idempotency_records(updated_at)`,
	},
	7: {
		`CREATE TABLE assistance_events (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL UNIQUE,
			learner_id TEXT NOT NULL,
			course_id TEXT NOT NULL,
			session_id TEXT NOT NULL DEFAULT '',
			queue_id TEXT NOT NULL,
			node_id TEXT NOT NULL,
			knowledge_point_id TEXT NOT NULL DEFAULT '',
			problem_id TEXT NOT NULL DEFAULT '',
			kind TEXT NOT NULL,
			level INTEGER NOT NULL,
			target TEXT NOT NULL DEFAULT '',
			content_revealed INTEGER NOT NULL DEFAULT 0,
			actor TEXT NOT NULL,
			content_version TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
			FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE,
			CHECK (level BETWEEN 1 AND 5)
		)`,
		`CREATE INDEX assistance_attempt_idx ON assistance_events(
			learner_id, course_id, session_id, queue_id, node_id, created_at
		)`,
	},
	8: {
		`ALTER TABLE mastery_records ADD COLUMN evidence_ids_json TEXT NOT NULL DEFAULT '[]'`,
		`ALTER TABLE mastery_records ADD COLUMN capability_ids_json TEXT NOT NULL DEFAULT '[]'`,
		`ALTER TABLE mastery_records ADD COLUMN projection_version TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE capability_observations (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			observation_index INTEGER NOT NULL,
			learner_id TEXT NOT NULL,
			course_id TEXT NOT NULL,
			release_id TEXT NOT NULL,
			capability_id TEXT NOT NULL,
			rollup_course_id TEXT NOT NULL,
			rollup_node_id TEXT NOT NULL,
			criterion TEXT NOT NULL,
			outcome TEXT NOT NULL,
			score REAL NOT NULL,
			criterion_feedback TEXT NOT NULL DEFAULT '',
			activity_id TEXT NOT NULL,
			activity_version TEXT NOT NULL,
			content_version TEXT NOT NULL,
			independent INTEGER NOT NULL,
			assistance_cost INTEGER NOT NULL,
			retrieval_delay_hours REAL NOT NULL,
			novelty TEXT NOT NULL,
			fresh INTEGER NOT NULL,
			latency_ms INTEGER NOT NULL,
			assessor TEXT NOT NULL,
			assessor_confidence REAL NOT NULL,
			ambiguous INTEGER NOT NULL,
			abstained INTEGER NOT NULL,
			policy_version TEXT NOT NULL,
			eligible INTEGER NOT NULL,
			observed_at TEXT NOT NULL,
			UNIQUE (event_id, observation_index),
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
			FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX capability_observations_capability_idx ON capability_observations(
			learner_id, course_id, release_id, capability_id, observed_at
		)`,
		`CREATE INDEX capability_observations_activity_idx ON capability_observations(
			learner_id, course_id, activity_id, observed_at
		)`,
	},
	9:  sqliteSchemaV9,
	10: sqliteSchemaV10,
	11: sqliteSchemaV11,
	12: sqliteSchemaV12,
	13: sqliteSchemaV13,
	14: {
		`ALTER TABLE activity_stage_submissions ADD COLUMN citations_json TEXT NOT NULL DEFAULT '[]'`,
	},
	15: {
		`ALTER TABLE capability_observations ADD COLUMN context TEXT NOT NULL DEFAULT 'scaffolded_practice'`,
		`ALTER TABLE capability_observations ADD COLUMN required_criteria_json TEXT NOT NULL DEFAULT '[]'`,
		`ALTER TABLE capability_observations ADD COLUMN evidence_policy_json TEXT NOT NULL DEFAULT '{}'`,
		`DROP TABLE mastery_records`,
		`DROP TABLE review_records`,
	},
	16: {
		`ALTER TABLE capability_observations ADD COLUMN coverage_weight REAL NOT NULL DEFAULT 1`,
	},
	17: {
		`CREATE TABLE generated_items (
			id TEXT PRIMARY KEY,
			course_id TEXT NOT NULL,
			release_id TEXT NOT NULL,
			node_id TEXT NOT NULL,
			knowledge_point_id TEXT NOT NULL,
			capability_id TEXT NOT NULL,
			partition TEXT NOT NULL,
			problem_json TEXT NOT NULL,
			content_hash TEXT NOT NULL,
			content_version TEXT NOT NULL,
			status TEXT NOT NULL,
			provenance_json TEXT NOT NULL,
			validation_json TEXT NOT NULL,
			generation_trace_json TEXT NOT NULL,
			review_trace_json TEXT NOT NULL,
			rejection_reasons_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			approved_at TEXT NOT NULL DEFAULT '',
			UNIQUE(course_id, release_id, knowledge_point_id, content_hash),
			UNIQUE(course_id, release_id, knowledge_point_id, content_version),
			CHECK (partition IN ('acquisition', 'review')),
			CHECK (status IN ('approved', 'rejected'))
		)`,
		`CREATE INDEX generated_items_target_idx ON generated_items(
			course_id, release_id, capability_id, status, created_at
		)`,
	},
	18: {
		`CREATE TABLE fresh_item_jobs (
			id TEXT PRIMARY KEY,
			course_id TEXT NOT NULL,
			release_id TEXT NOT NULL,
			capability_id TEXT NOT NULL,
			partition TEXT NOT NULL,
			requested_count INTEGER NOT NULL,
			approved_count INTEGER NOT NULL DEFAULT 0,
			model TEXT NOT NULL,
			effort TEXT NOT NULL,
			review_model TEXT NOT NULL,
			review_effort TEXT NOT NULL,
			evaluator_model TEXT NOT NULL,
			evaluator_effort TEXT NOT NULL,
			skill_json TEXT NOT NULL,
			max_rounds INTEGER NOT NULL,
			max_attempts INTEGER NOT NULL,
			trigger TEXT NOT NULL,
			requested_by TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			worker_id TEXT NOT NULL DEFAULT '',
			attempt_count INTEGER NOT NULL DEFAULT 0,
			report_json TEXT NOT NULL DEFAULT 'null',
			error TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			started_at TEXT NOT NULL DEFAULT '',
			completed_at TEXT NOT NULL DEFAULT '',
			available_at TEXT NOT NULL DEFAULT '',
			lease_expires_at TEXT NOT NULL DEFAULT '',
			CHECK (partition IN ('acquisition', 'review')),
			CHECK (requested_count BETWEEN 1 AND 20),
			CHECK (approved_count BETWEEN 0 AND requested_count),
			CHECK (max_rounds BETWEEN 1 AND 10),
			CHECK (max_attempts BETWEEN 1 AND 10),
			CHECK (trigger IN ('runtime', 'tutor', 'admin')),
			CHECK (status IN ('queued', 'running', 'completed', 'failed'))
		)`,
		`CREATE UNIQUE INDEX fresh_item_jobs_active_target_idx ON fresh_item_jobs(
			course_id, release_id, capability_id, partition
		) WHERE status IN ('queued', 'running')`,
		`CREATE INDEX fresh_item_jobs_claim_idx ON fresh_item_jobs(
			status, available_at, lease_expires_at, created_at
		)`,
		`CREATE INDEX fresh_item_jobs_target_idx ON fresh_item_jobs(
			course_id, release_id, capability_id, partition, created_at
		)`,
	},
	19: {
		`CREATE TABLE user_accounts (
			username TEXT PRIMARY KEY,
			learner_id TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TEXT NOT NULL,
			password_changed_at TEXT NOT NULL,
			FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE auth_sessions (
			token_sha256 TEXT PRIMARY KEY,
			username TEXT NOT NULL,
			created_at TEXT NOT NULL,
			expires_at TEXT NOT NULL,
			FOREIGN KEY (username) REFERENCES user_accounts(username) ON DELETE CASCADE
		)`,
		`CREATE INDEX auth_sessions_expiry_idx ON auth_sessions(expires_at)`,
	},
	20: {
		`ALTER TABLE user_accounts ADD COLUMN onboarding_required INTEGER NOT NULL DEFAULT 0`,
	},
	21: {
		`ALTER TABLE idempotency_records RENAME TO idempotency_records_v20`,
		`CREATE TABLE idempotency_records (
			scope TEXT NOT NULL,
			idempotency_key TEXT NOT NULL,
			request_hash TEXT NOT NULL,
			claim_token TEXT NOT NULL DEFAULT '',
			state TEXT NOT NULL,
			status_code INTEGER NOT NULL DEFAULT 0,
			response_headers_json TEXT NOT NULL DEFAULT '{}',
			response_body BLOB NOT NULL DEFAULT X'',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			PRIMARY KEY (scope, idempotency_key),
			CHECK (state IN ('pending', 'committed', 'completed'))
		)`,
		`INSERT INTO idempotency_records(
			scope, idempotency_key, request_hash, state, status_code,
			response_headers_json, response_body, created_at, updated_at
		) SELECT scope, idempotency_key, request_hash, state, status_code,
			response_headers_json, response_body, created_at, updated_at
		FROM idempotency_records_v20`,
		`DROP TABLE idempotency_records_v20`,
		`CREATE INDEX idempotency_updated_idx ON idempotency_records(updated_at)`,
		`ALTER TABLE events ADD COLUMN operation_id TEXT NOT NULL DEFAULT ''`,
		`CREATE INDEX events_operation_idx ON events(operation_id) WHERE operation_id <> ''`,
	},
	22: {
		`ALTER TABLE learners ADD COLUMN aggregate_version INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE events ADD COLUMN learner_sequence INTEGER NOT NULL DEFAULT 0`,
		`WITH sequenced AS (
			SELECT rowid AS event_rowid,
				ROW_NUMBER() OVER (PARTITION BY learner_id ORDER BY rowid) AS sequence
			FROM events WHERE learner_id <> ''
		)
		UPDATE events
		SET learner_sequence = (
			SELECT sequence FROM sequenced WHERE event_rowid = events.rowid
		)
		WHERE learner_id <> ''`,
		`UPDATE learners
		SET aggregate_version = COALESCE((
			SELECT MAX(learner_sequence) FROM events WHERE events.learner_id = learners.id
		), 0)`,
		`CREATE UNIQUE INDEX events_learner_sequence_idx
		ON events(learner_id, learner_sequence) WHERE learner_id <> ''`,
	},
	23: {
		`ALTER TABLE problem_attempts ADD COLUMN operation_id TEXT NOT NULL DEFAULT ''`,
		`UPDATE problem_attempts
		SET operation_id = COALESCE((
			SELECT operation_id FROM events WHERE events.id = problem_attempts.event_id
		), '')`,
		`CREATE UNIQUE INDEX problem_attempts_operation_idx
		ON problem_attempts(operation_id) WHERE operation_id <> ''`,
	},
	24: {
		`ALTER TABLE assessment_jobs ADD COLUMN stage_id TEXT NOT NULL DEFAULT ''`,
		`UPDATE assessment_jobs
		SET stage_id = CASE
			WHEN kind = 'blind' THEN COALESCE((
				SELECT json_extract(stage.value, '$.id')
				FROM activity_attempts AS attempt,
					json_each(attempt.definition_json, '$.stages') AS stage
				WHERE attempt.id = assessment_jobs.attempt_id
					AND json_extract(attempt.definition_json, '$.kind') = 'studio'
					AND json_extract(stage.value, '$.kind') = 'assess'
				LIMIT 1
			), (SELECT stage_id FROM artifact_revisions
				WHERE id = assessment_jobs.artifact_revision_id), '')
			ELSE COALESCE((SELECT stage_id FROM artifact_revisions
				WHERE id = assessment_jobs.artifact_revision_id), '')
		END`,
		`CREATE INDEX assessment_jobs_stage_idx ON assessment_jobs(attempt_id, stage_id, created_at)`,
	},
	25: {
		`CREATE UNIQUE INDEX activity_stage_submissions_stage_idx
		ON activity_stage_submissions(attempt_id, stage_id)`,
		`CREATE UNIQUE INDEX artifact_revisions_parent_idx
		ON artifact_revisions(artifact_id, parent_revision_id) WHERE parent_revision_id <> ''`,
	},
	26: {
		`ALTER TABLE sessions ADD COLUMN release_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE lesson_queues ADD COLUMN release_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE problem_attempts ADD COLUMN release_id TEXT NOT NULL DEFAULT ''`,
		`UPDATE sessions SET release_id = COALESCE((
			SELECT json_extract(events.payload_json, '$.release_id')
			FROM events WHERE events.event_type = 'session_started'
				AND events.session_id = sessions.id LIMIT 1
		), '')`,
		`UPDATE lesson_queues SET release_id = COALESCE((
			SELECT json_extract(events.payload_json, '$.release_id')
			FROM events WHERE events.event_type = 'queue_planned'
				AND json_extract(events.payload_json, '$.id') = lesson_queues.queue_id
			ORDER BY events.learner_sequence DESC LIMIT 1
		), '')`,
		`UPDATE problem_attempts SET release_id = COALESCE((
			SELECT json_extract(events.payload_json, '$.release_id')
			FROM events WHERE events.id = problem_attempts.event_id
		), '')`,
		`CREATE INDEX problem_attempts_release_idx ON problem_attempts(
			learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id, created_at
		)`,
	},
	27: {
		`CREATE INDEX events_learner_session_sequence_idx
		ON events(learner_id, session_id, learner_sequence)`,
		`CREATE INDEX problem_attempts_learner_created_idx
		ON problem_attempts(learner_id, created_at)`,
		`CREATE TABLE learner_course_activity (
			learner_id TEXT NOT NULL,
			course_id TEXT NOT NULL,
			first_studied_at TEXT NOT NULL DEFAULT '',
			last_studied_at TEXT NOT NULL DEFAULT '',
			last_action_at TEXT NOT NULL DEFAULT '',
			event_count INTEGER NOT NULL DEFAULT 0,
			sessions INTEGER NOT NULL DEFAULT 0,
			problem_attempts INTEGER NOT NULL DEFAULT 0,
			satisfactory_problems INTEGER NOT NULL DEFAULT 0,
			lesson_completions INTEGER NOT NULL DEFAULT 0,
			lesson_failures INTEGER NOT NULL DEFAULT 0,
			review_completions INTEGER NOT NULL DEFAULT 0,
			review_correct INTEGER NOT NULL DEFAULT 0,
			review_total INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (learner_id, course_id),
			FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
		)`,
		`INSERT INTO learner_course_activity(
			learner_id, course_id, first_studied_at, last_studied_at, last_action_at,
			event_count, sessions, problem_attempts, satisfactory_problems,
			lesson_completions, lesson_failures, review_completions, review_correct, review_total
		)
		SELECT learner_id, course_id,
			COALESCE(MIN(CASE WHEN event_type IN (
				'session_started', 'content_served', 'work_progressed', 'lesson_bet_started',
				'problem_answered', 'lesson_completed', 'lesson_failed', 'review_completed',
				'diagnostic_started', 'diagnostic_answered', 'diagnostic_cancelled',
				'remediation_started', 'remediation_resolved', 'activity_attempt_started',
				'activity_stage_submitted', 'activity_attempt_completed', 'activity_assessed'
			) THEN occurred_at END), ''),
			COALESCE(MAX(CASE WHEN event_type IN (
				'session_started', 'content_served', 'work_progressed', 'lesson_bet_started',
				'problem_answered', 'lesson_completed', 'lesson_failed', 'review_completed',
				'diagnostic_started', 'diagnostic_answered', 'diagnostic_cancelled',
				'remediation_started', 'remediation_resolved', 'activity_attempt_started',
				'activity_stage_submitted', 'activity_attempt_completed', 'activity_assessed'
			) THEN occurred_at END), ''),
			MAX(occurred_at), COUNT(*),
			SUM(CASE WHEN event_type = 'session_started' THEN 1 ELSE 0 END),
			SUM(CASE WHEN event_type = 'problem_answered' THEN 1 ELSE 0 END),
			SUM(CASE WHEN event_type = 'problem_answered'
				AND json_extract(payload_json, '$.satisfactory') = 1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN event_type = 'lesson_completed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN event_type = 'lesson_failed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN event_type = 'review_completed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN event_type = 'review_completed'
				THEN COALESCE(json_extract(payload_json, '$.correct'), 0) ELSE 0 END),
			SUM(CASE WHEN event_type = 'review_completed'
				THEN COALESCE(json_extract(payload_json, '$.total'), 0) ELSE 0 END)
		FROM events
		WHERE learner_id <> '' AND course_id <> ''
		GROUP BY learner_id, course_id`,
		`CREATE TABLE learner_problem_history (
			learner_id TEXT NOT NULL,
			course_id TEXT NOT NULL,
			release_id TEXT NOT NULL,
			node_id TEXT NOT NULL,
			knowledge_point_id TEXT NOT NULL,
			problem_id TEXT NOT NULL,
			first_attempt_at TEXT NOT NULL,
			first_completed_at TEXT NOT NULL DEFAULT '',
			last_completed_at TEXT NOT NULL DEFAULT '',
			completion_count INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id),
			FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
		)`,
		`INSERT INTO learner_problem_history(
			learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id,
			first_attempt_at, first_completed_at, last_completed_at, completion_count
		)
		SELECT learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id,
			MIN(created_at),
			COALESCE(MIN(CASE WHEN satisfactory = 1 THEN created_at END), ''),
			COALESCE(MAX(CASE WHEN satisfactory = 1 THEN created_at END), ''),
			SUM(CASE WHEN satisfactory = 1 THEN 1 ELSE 0 END)
		FROM problem_attempts
		GROUP BY learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id`,
	},
	28: {
		`ALTER TABLE fresh_item_jobs ADD COLUMN skill_name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE fresh_item_jobs ADD COLUMN skill_path TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE fresh_item_jobs ADD COLUMN skill_sha256 TEXT NOT NULL DEFAULT ''`,
		`UPDATE fresh_item_jobs SET
			skill_name = CASE WHEN json_valid(skill_json) THEN COALESCE(json_extract(skill_json, '$.name'), '') ELSE '' END,
			skill_path = CASE WHEN json_valid(skill_json) THEN COALESCE(json_extract(skill_json, '$.path'), '') ELSE '' END,
			skill_sha256 = CASE WHEN json_valid(skill_json) THEN COALESCE(json_extract(skill_json, '$.sha256'), '') ELSE '' END`,
	},
	29: {
		`CREATE TABLE billing_accounts (
			username TEXT PRIMARY KEY,
			stripe_customer_id TEXT NOT NULL DEFAULT '',
			stripe_subscription_id TEXT NOT NULL DEFAULT '',
			stripe_price_id TEXT NOT NULL DEFAULT '',
			subscription_status TEXT NOT NULL DEFAULT 'unpaid',
			current_period_end TEXT NOT NULL DEFAULT '',
			cancel_at_period_end INTEGER NOT NULL DEFAULT 0,
			last_event_created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL,
			FOREIGN KEY (username) REFERENCES user_accounts(username) ON DELETE CASCADE,
			CHECK (subscription_status IN (
				'unpaid', 'incomplete', 'incomplete_expired', 'trialing', 'active',
				'past_due', 'canceled', 'paused'
			))
		)`,
		`CREATE UNIQUE INDEX billing_customer_idx
		ON billing_accounts(stripe_customer_id) WHERE stripe_customer_id <> ''`,
		`CREATE UNIQUE INDEX billing_subscription_idx
		ON billing_accounts(stripe_subscription_id) WHERE stripe_subscription_id <> ''`,
		`CREATE TABLE stripe_webhook_events (
			id TEXT PRIMARY KEY,
			event_type TEXT NOT NULL,
			event_created_at TEXT NOT NULL,
			processed_at TEXT NOT NULL
		)`,
		`CREATE INDEX stripe_webhook_processed_idx ON stripe_webhook_events(processed_at)`,
	},
}

var sqliteSchemaV13 = []string{
	`CREATE TABLE learning_studies (
		id TEXT NOT NULL,
		version TEXT NOT NULL,
		title TEXT NOT NULL,
		hypothesis TEXT NOT NULL,
		analysis_plan TEXT NOT NULL,
		primary_metric TEXT NOT NULL,
		variants_json TEXT NOT NULL,
		control_variant_id TEXT NOT NULL,
		treatment_variant_id TEXT NOT NULL,
		allocation_salt TEXT NOT NULL,
		minimum_sample_size INTEGER NOT NULL,
		maximum_sample_size INTEGER NOT NULL,
		noninferiority_margin REAL NOT NULL,
		consent_required INTEGER NOT NULL,
		starts_at TEXT NOT NULL,
		ends_at TEXT NOT NULL,
		created_at TEXT NOT NULL,
		PRIMARY KEY (id, version),
		CHECK (primary_metric IN ('eligible_evidence_rate', 'delayed_transfer_success_rate', 'eligible_evidence_per_hour')),
		CHECK (minimum_sample_size >= 20),
		CHECK (maximum_sample_size >= minimum_sample_size)
	)`,
	`CREATE INDEX learning_studies_window_idx ON learning_studies(starts_at, ends_at, id, version)`,
	`CREATE TABLE study_assignments (
		study_id TEXT NOT NULL,
		study_version TEXT NOT NULL,
		learner_id TEXT NOT NULL,
		variant_id TEXT NOT NULL,
		event_id TEXT NOT NULL UNIQUE,
		assigned_at TEXT NOT NULL,
		withdrawn_at TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (study_id, study_version, learner_id),
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX study_assignments_learner_idx ON study_assignments(learner_id, assigned_at, study_id)`,
	`CREATE INDEX study_assignments_study_idx ON study_assignments(study_id, study_version, variant_id, assigned_at)`,
}

var sqliteSchemaV12 = []string{
	`ALTER TABLE activity_stage_submissions ADD COLUMN duration_ms INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE assessment_jobs ADD COLUMN attempt_count INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE assessment_jobs ADD COLUMN available_at TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE assessment_jobs ADD COLUMN lease_expires_at TEXT NOT NULL DEFAULT ''`,
	`CREATE INDEX assessment_jobs_claim_idx ON assessment_jobs(status, available_at, lease_expires_at, created_at)`,
}

var sqliteSchemaV11 = []string{
	`CREATE TABLE reading_guides (
		id TEXT NOT NULL,
		version TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		work_id TEXT NOT NULL,
		edition_id TEXT NOT NULL,
		activity_id TEXT NOT NULL,
		activity_version TEXT NOT NULL,
		source_packet_id TEXT NOT NULL,
		course_id TEXT NOT NULL DEFAULT '',
		release_id TEXT NOT NULL DEFAULT '',
		node_id TEXT NOT NULL DEFAULT '',
		capability_targets_json TEXT NOT NULL DEFAULT '[]',
		prerequisite_capabilities_json TEXT NOT NULL DEFAULT '[]',
		themes_json TEXT NOT NULL DEFAULT '[]',
		difficulty INTEGER NOT NULL,
		steps_json TEXT NOT NULL,
		rubric_json TEXT NOT NULL,
		created_at TEXT NOT NULL,
		PRIMARY KEY (id, version),
		UNIQUE (activity_id, activity_version),
		FOREIGN KEY (work_id) REFERENCES works(id) ON DELETE RESTRICT,
		FOREIGN KEY (edition_id) REFERENCES editions(id) ON DELETE RESTRICT,
		FOREIGN KEY (source_packet_id) REFERENCES source_packets(id) ON DELETE RESTRICT,
		CHECK (difficulty BETWEEN 1 AND 5)
	)`,
	`CREATE INDEX reading_guides_work_idx ON reading_guides(work_id, created_at)`,
	`CREATE TABLE reading_annotations (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		learner_id TEXT NOT NULL,
		attempt_id TEXT NOT NULL,
		step_id TEXT NOT NULL,
		edition_id TEXT NOT NULL,
		segment_id TEXT NOT NULL,
		locator TEXT NOT NULL,
		start_offset INTEGER NOT NULL,
		end_offset INTEGER NOT NULL,
		quote_hash TEXT NOT NULL,
		kind TEXT NOT NULL,
		body TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE,
		FOREIGN KEY (attempt_id) REFERENCES activity_attempts(id) ON DELETE CASCADE,
		FOREIGN KEY (edition_id) REFERENCES editions(id) ON DELETE RESTRICT,
		FOREIGN KEY (segment_id) REFERENCES segments(id) ON DELETE RESTRICT,
		CHECK (start_offset >= 0 AND end_offset > start_offset),
		CHECK (kind IN ('marginalia', 'question', 'claim', 'evidence', 'vocabulary'))
	)`,
	`CREATE INDEX reading_annotations_attempt_idx ON reading_annotations(learner_id, attempt_id, created_at, id)`,
	`CREATE INDEX reading_annotations_segment_idx ON reading_annotations(edition_id, segment_id, created_at)`,
}

var sqliteSchemaV10 = []string{
	`CREATE TABLE assessment_calibration_cases (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		activity_id TEXT NOT NULL,
		activity_version TEXT NOT NULL,
		activity_kind TEXT NOT NULL,
		artifact_json TEXT NOT NULL,
		source_packet_id TEXT NOT NULL DEFAULT '',
		rubric_json TEXT NOT NULL,
		expectations_json TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE assessment_calibration_runs (
		id TEXT PRIMARY KEY,
		case_id TEXT NOT NULL,
		assessor TEXT NOT NULL,
		result_json TEXT NOT NULL,
		mean_absolute_error REAL NOT NULL,
		passed INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (case_id) REFERENCES assessment_calibration_cases(id) ON DELETE RESTRICT
	)`,
	`CREATE INDEX assessment_calibration_assessor_idx ON assessment_calibration_runs(assessor, created_at)`,
	`CREATE TABLE assessment_adjudications (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		job_id TEXT NOT NULL,
		learner_id TEXT NOT NULL,
		adjudicator_id TEXT NOT NULL,
		rationale TEXT NOT NULL,
		original_result_json TEXT NOT NULL DEFAULT 'null',
		final_result_json TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (job_id) REFERENCES assessment_jobs(id) ON DELETE RESTRICT,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX assessment_adjudications_job_idx ON assessment_adjudications(job_id, created_at)`,
}

var sqliteSchemaV9 = []string{
	`CREATE TABLE works (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		creator TEXT NOT NULL DEFAULT '',
		kind TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL DEFAULT '',
		subjects_json TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE editions (
		id TEXT PRIMARY KEY,
		work_id TEXT NOT NULL,
		title TEXT NOT NULL,
		language TEXT NOT NULL DEFAULT '',
		publication_label TEXT NOT NULL DEFAULT '',
		rights_status TEXT NOT NULL,
		rights_note TEXT NOT NULL DEFAULT '',
		source_url TEXT NOT NULL DEFAULT '',
		content_hash TEXT NOT NULL,
		version TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (work_id) REFERENCES works(id) ON DELETE RESTRICT,
		CHECK (rights_status IN ('public_domain', 'licensed', 'rights_cleared', 'restricted'))
	)`,
	`CREATE INDEX editions_work_idx ON editions(work_id, created_at)`,
	`CREATE TABLE segments (
		id TEXT PRIMARY KEY,
		edition_id TEXT NOT NULL,
		parent_id TEXT NOT NULL DEFAULT '',
		ordinal INTEGER NOT NULL,
		title TEXT NOT NULL DEFAULT '',
		stable_locator TEXT NOT NULL,
		body TEXT NOT NULL,
		spoiler_level INTEGER NOT NULL DEFAULT 0,
		content_hash TEXT NOT NULL,
		created_at TEXT NOT NULL,
		UNIQUE (edition_id, stable_locator),
		FOREIGN KEY (edition_id) REFERENCES editions(id) ON DELETE RESTRICT
	)`,
	`CREATE INDEX segments_edition_order_idx ON segments(edition_id, ordinal, id)`,
	`CREATE TABLE source_packets (
		id TEXT PRIMARY KEY,
		edition_id TEXT NOT NULL,
		title TEXT NOT NULL,
		version TEXT NOT NULL,
		instructions TEXT NOT NULL DEFAULT '',
		citation_style TEXT NOT NULL DEFAULT '',
		closed_book INTEGER NOT NULL DEFAULT 0,
		fingerprint TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (edition_id) REFERENCES editions(id) ON DELETE RESTRICT
	)`,
	`CREATE TABLE source_packet_segments (
		packet_id TEXT NOT NULL,
		segment_id TEXT NOT NULL,
		visibility TEXT NOT NULL,
		position INTEGER NOT NULL,
		PRIMARY KEY (packet_id, segment_id),
		FOREIGN KEY (packet_id) REFERENCES source_packets(id) ON DELETE RESTRICT,
		FOREIGN KEY (segment_id) REFERENCES segments(id) ON DELETE RESTRICT,
		CHECK (visibility IN ('allowed', 'withheld'))
	)`,
	`CREATE INDEX source_packet_order_idx ON source_packet_segments(packet_id, visibility, position)`,
	`CREATE TABLE activity_definitions (
		id TEXT NOT NULL,
		version TEXT NOT NULL,
		kind TEXT NOT NULL,
		title TEXT NOT NULL,
		instructions TEXT NOT NULL DEFAULT '',
		course_id TEXT NOT NULL DEFAULT '',
		release_id TEXT NOT NULL DEFAULT '',
		node_id TEXT NOT NULL DEFAULT '',
		capability_targets_json TEXT NOT NULL DEFAULT '[]',
		stages_json TEXT NOT NULL,
		source_packet_id TEXT NOT NULL DEFAULT '',
		support_policy_json TEXT NOT NULL,
		rubric_json TEXT NOT NULL DEFAULT 'null',
		estimated_minutes INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		PRIMARY KEY (id, version)
	)`,
	`CREATE INDEX activity_definitions_kind_idx ON activity_definitions(kind, created_at)`,
	`CREATE TABLE activity_attempts (
		id TEXT PRIMARY KEY,
		learner_id TEXT NOT NULL,
		activity_id TEXT NOT NULL,
		activity_version TEXT NOT NULL,
		definition_json TEXT NOT NULL,
		course_id TEXT NOT NULL DEFAULT '',
		session_id TEXT NOT NULL DEFAULT '',
		source_packet_id TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		current_stage_index INTEGER NOT NULL DEFAULT 0,
		assistance_cost INTEGER NOT NULL DEFAULT 0,
		started_at TEXT NOT NULL,
		completed_at TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE,
		CHECK (status IN ('active', 'completed', 'abandoned'))
	)`,
	`CREATE INDEX activity_attempts_learner_idx ON activity_attempts(learner_id, status, started_at)`,
	`CREATE TABLE activity_stage_submissions (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		attempt_id TEXT NOT NULL,
		stage_id TEXT NOT NULL,
		response TEXT NOT NULL DEFAULT '',
		artifact_revision_id TEXT NOT NULL DEFAULT '',
		dialogue_id TEXT NOT NULL DEFAULT '',
		assistance_cost INTEGER NOT NULL DEFAULT 0,
		submitted_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (attempt_id) REFERENCES activity_attempts(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX stage_submissions_attempt_idx ON activity_stage_submissions(attempt_id, submitted_at)`,
	`CREATE TABLE artifacts (
		id TEXT PRIMARY KEY,
		learner_id TEXT NOT NULL,
		attempt_id TEXT NOT NULL,
		kind TEXT NOT NULL,
		title TEXT NOT NULL,
		current_revision_id TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE,
		FOREIGN KEY (attempt_id) REFERENCES activity_attempts(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX artifacts_learner_idx ON artifacts(learner_id, created_at)`,
	`CREATE TABLE artifact_revisions (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		artifact_id TEXT NOT NULL,
		parent_revision_id TEXT NOT NULL DEFAULT '',
		stage_id TEXT NOT NULL DEFAULT '',
		body TEXT NOT NULL,
		citations_json TEXT NOT NULL DEFAULT '[]',
		content_hash TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (artifact_id) REFERENCES artifacts(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX artifact_revisions_lineage_idx ON artifact_revisions(artifact_id, created_at)`,
	`CREATE TABLE dialogue_sessions (
		id TEXT PRIMARY KEY,
		learner_id TEXT NOT NULL,
		attempt_id TEXT NOT NULL DEFAULT '',
		source_packet_id TEXT NOT NULL DEFAULT '',
		mode TEXT NOT NULL,
		status TEXT NOT NULL,
		created_at TEXT NOT NULL,
		closed_at TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE,
		CHECK (status IN ('active', 'closed'))
	)`,
	`CREATE INDEX dialogue_sessions_learner_idx ON dialogue_sessions(learner_id, created_at)`,
	`CREATE TABLE dialogue_turns (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		dialogue_id TEXT NOT NULL,
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		citations_json TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (dialogue_id) REFERENCES dialogue_sessions(id) ON DELETE CASCADE,
		CHECK (role IN ('learner', 'tutor', 'system'))
	)`,
	`CREATE INDEX dialogue_turns_session_idx ON dialogue_turns(dialogue_id, created_at)`,
	`CREATE TABLE assessment_jobs (
		id TEXT PRIMARY KEY,
		learner_id TEXT NOT NULL,
		attempt_id TEXT NOT NULL,
		artifact_revision_id TEXT NOT NULL,
		kind TEXT NOT NULL,
		rubric_json TEXT NOT NULL,
		status TEXT NOT NULL,
		worker_id TEXT NOT NULL DEFAULT '',
		result_json TEXT NOT NULL DEFAULT 'null',
		error TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		started_at TEXT NOT NULL DEFAULT '',
		completed_at TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE,
		FOREIGN KEY (attempt_id) REFERENCES activity_attempts(id) ON DELETE CASCADE,
		CHECK (status IN ('queued', 'running', 'completed', 'failed', 'needs_review'))
	)`,
	`CREATE INDEX assessment_jobs_queue_idx ON assessment_jobs(status, created_at)`,
	`CREATE INDEX assessment_jobs_learner_idx ON assessment_jobs(learner_id, created_at)`,
}

var sqliteSchemaV1 = []string{
	`CREATE TABLE learners (
		id TEXT PRIMARY KEY,
		created_at TEXT NOT NULL,
		interests_json TEXT NOT NULL DEFAULT '[]',
		constraints_json TEXT NOT NULL DEFAULT '[]',
		metadata_json TEXT NOT NULL DEFAULT '{}'
	)`,
	`CREATE TABLE events (
		id TEXT PRIMARY KEY,
		event_type TEXT NOT NULL,
		occurred_at TEXT NOT NULL,
		learner_id TEXT NOT NULL DEFAULT '',
		course_id TEXT NOT NULL DEFAULT '',
		session_id TEXT NOT NULL DEFAULT '',
		node_id TEXT NOT NULL DEFAULT '',
		payload_json TEXT NOT NULL DEFAULT '{}'
	)`,
	`CREATE INDEX events_learner_time_idx ON events(learner_id, occurred_at, id)`,
	`CREATE INDEX events_course_node_time_idx ON events(course_id, node_id, occurred_at)`,
	`CREATE TABLE sessions (
		id TEXT PRIMARY KEY,
		learner_id TEXT NOT NULL,
		course_id TEXT NOT NULL,
		seed INTEGER NOT NULL,
		started_at TEXT NOT NULL,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX sessions_learner_course_time_idx ON sessions(learner_id, course_id, started_at)`,
	`CREATE TABLE mastery_records (
		learner_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		is_mastered INTEGER NOT NULL,
		updated_at TEXT NOT NULL DEFAULT '',
		attempts INTEGER NOT NULL DEFAULT 0,
		correct INTEGER NOT NULL DEFAULT 0,
		last_failure_at TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (learner_id, node_id),
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX mastery_updated_idx ON mastery_records(learner_id, updated_at)`,
	`CREATE TABLE review_records (
		learner_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		due_at TEXT NOT NULL DEFAULT '',
		successful_reps INTEGER NOT NULL DEFAULT 0,
		effective_reps REAL NOT NULL DEFAULT 0,
		implicit_reps REAL NOT NULL DEFAULT 0,
		interval_hours REAL NOT NULL DEFAULT 0,
		ease_factor REAL NOT NULL DEFAULT 0,
		lapses INTEGER NOT NULL DEFAULT 0,
		last_score REAL NOT NULL DEFAULT 0,
		last_looked_up INTEGER NOT NULL DEFAULT 0,
		last_reviewed_at TEXT NOT NULL DEFAULT '',
		last_scheduled_at TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (learner_id, node_id),
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX reviews_due_idx ON review_records(learner_id, due_at)`,
	`CREATE TABLE lesson_queues (
		learner_id TEXT NOT NULL,
		course_id TEXT NOT NULL,
		queue_id TEXT NOT NULL,
		session_id TEXT NOT NULL,
		seed INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		trace_provider TEXT NOT NULL DEFAULT '',
		trace_thread_id TEXT NOT NULL DEFAULT '',
		trace_turn_id TEXT NOT NULL DEFAULT '',
		trace_prompt TEXT NOT NULL DEFAULT '',
		trace_raw TEXT NOT NULL DEFAULT '',
		trace_at TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (learner_id, course_id),
		UNIQUE (queue_id),
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE TABLE queue_items (
		learner_id TEXT NOT NULL,
		course_id TEXT NOT NULL,
		position INTEGER NOT NULL,
		item_type TEXT NOT NULL,
		node_id TEXT NOT NULL,
		reason TEXT NOT NULL,
		review_of_json TEXT NOT NULL DEFAULT '[]',
		agent_rank INTEGER NOT NULL DEFAULT 0,
		debug_force INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (learner_id, course_id, position),
		FOREIGN KEY (learner_id, course_id) REFERENCES lesson_queues(learner_id, course_id) ON DELETE CASCADE
	)`,
	`CREATE INDEX queue_items_node_idx ON queue_items(learner_id, course_id, node_id)`,
	`CREATE TABLE learner_notes (
		learner_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		note_order INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		source TEXT NOT NULL DEFAULT '',
		content TEXT NOT NULL,
		PRIMARY KEY (learner_id, node_id, note_order),
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE TABLE problem_attempts (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		learner_id TEXT NOT NULL,
		course_id TEXT NOT NULL,
		session_id TEXT NOT NULL DEFAULT '',
		queue_id TEXT NOT NULL DEFAULT '',
		node_id TEXT NOT NULL,
		knowledge_point_id TEXT NOT NULL,
		problem_id TEXT NOT NULL,
		answer TEXT NOT NULL,
		satisfactory INTEGER NOT NULL,
		feedback TEXT NOT NULL DEFAULT '',
		hint TEXT NOT NULL DEFAULT '',
		evaluator TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX problem_attempts_content_idx ON problem_attempts(course_id, problem_id, created_at)`,
	`CREATE INDEX problem_attempts_outcome_idx ON problem_attempts(course_id, problem_id, satisfactory, created_at)`,
	`CREATE TABLE tutor_chats (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		learner_id TEXT NOT NULL,
		course_id TEXT NOT NULL DEFAULT '',
		session_id TEXT NOT NULL DEFAULT '',
		queue_id TEXT NOT NULL DEFAULT '',
		node_id TEXT NOT NULL DEFAULT '',
		knowledge_point_id TEXT NOT NULL DEFAULT '',
		problem_id TEXT NOT NULL DEFAULT '',
		screen_index INTEGER NOT NULL DEFAULT 0,
		learner_message TEXT NOT NULL,
		tutor_message TEXT NOT NULL,
		provider TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX tutor_chats_problem_idx ON tutor_chats(course_id, problem_id, created_at)`,
	`CREATE INDEX tutor_chats_node_idx ON tutor_chats(course_id, node_id, created_at)`,
	`CREATE TABLE content_reports (
		id TEXT PRIMARY KEY,
		event_id TEXT NOT NULL UNIQUE,
		learner_id TEXT NOT NULL,
		course_id TEXT NOT NULL,
		session_id TEXT NOT NULL DEFAULT '',
		queue_id TEXT NOT NULL DEFAULT '',
		node_id TEXT NOT NULL,
		knowledge_point_id TEXT NOT NULL DEFAULT '',
		problem_id TEXT NOT NULL DEFAULT '',
		screen_index INTEGER NOT NULL DEFAULT 0,
		page_kind TEXT NOT NULL,
		message TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'open',
		created_at TEXT NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
		FOREIGN KEY (learner_id) REFERENCES learners(id) ON DELETE CASCADE
	)`,
	`CREATE INDEX content_reports_problem_idx ON content_reports(course_id, problem_id, status, created_at)`,
	`CREATE INDEX content_reports_node_idx ON content_reports(course_id, node_id, status, created_at)`,
	`CREATE VIEW content_quality_signals AS
		SELECT id, 'tutor_chat' AS kind, learner_id, course_id, session_id, queue_id,
			node_id, knowledge_point_id, problem_id, screen_index, '' AS page_kind,
			learner_message AS message, tutor_message AS response, provider,
			'' AS status, created_at
		FROM tutor_chats
		UNION ALL
		SELECT id, 'reported_error' AS kind, learner_id, course_id, session_id, queue_id,
			node_id, knowledge_point_id, problem_id, screen_index, page_kind,
			message, '' AS response, '' AS provider, status, created_at
		FROM content_reports`,
}

func (s Store) AppendEvent(event Event) error {
	_, err := s.appendEvent(event, nil, nil, nil)
	return err
}

// AppendEventIfPlanningVersion atomically rejects a stale queue-planning
// result when capability knowledge, review clocks, or the active queue changed
// during generation.
func (s Store) AppendEventIfPlanningVersion(event Event, expected int64) (bool, error) {
	return s.appendEvent(event, &expected, nil, nil)
}

func (s Store) AppendEventIfAggregateVersion(event Event, expected int64) (bool, error) {
	return s.appendEvent(event, nil, &expected, nil)
}

func (s Store) AppendEventForIdempotency(event Event, operation IdempotencyOperation) error {
	_, err := s.appendEvent(event, nil, nil, &operation)
	return err
}

func (s Store) AppendEventIfPlanningVersionForIdempotency(event Event, expected int64, operation IdempotencyOperation) (bool, error) {
	return s.appendEvent(event, &expected, nil, &operation)
}

func (s Store) AppendEventIfAggregateVersionForIdempotency(event Event, expected int64, operation IdempotencyOperation) (bool, error) {
	return s.appendEvent(event, nil, &expected, &operation)
}

func (s Store) appendEvent(event Event, expectedPlanningRevision, expectedAggregateVersion *int64, operation *IdempotencyOperation) (bool, error) {
	return s.appendEventWithAccount(event, expectedPlanningRevision, expectedAggregateVersion, operation, nil)
}

type eventAccountCreation struct {
	Username           string
	PasswordHash       string
	OnboardingRequired bool
	CreatedAt          time.Time
}

func (s Store) createPublicLearnerAccount(event Event, username, passwordHash string, onboardingRequired bool, at time.Time) error {
	if event.Type != EventLearnerCreated || event.LearnerID == "" || string(event.LearnerID) != username {
		return errors.New("public learner registration requires a matching learner-created event")
	}
	_, err := s.appendEventWithAccount(event, nil, nil, nil, &eventAccountCreation{
		Username: username, PasswordHash: passwordHash,
		OnboardingRequired: onboardingRequired, CreatedAt: at,
	})
	return err
}

func (s Store) appendEventWithAccount(event Event, expectedPlanningRevision, expectedAggregateVersion *int64, operation *IdempotencyOperation, account *eventAccountCreation) (bool, error) {
	if event.ID == "" {
		return false, errors.New("event id is required")
	}
	if event.Type == "" {
		return false, errors.New("event type is required")
	}
	if event.At.IsZero() {
		event.At = time.Now().UTC()
	}
	if event.Sequence != 0 {
		return false, errors.New("event sequence is assigned by the store")
	}
	if operation == nil && event.OperationID != "" {
		return false, errors.New("event operation id requires an idempotency claim")
	}
	if operation != nil {
		if err := operation.Validate(); err != nil {
			return false, err
		}
		event.OperationID = operation.ID
	}
	courses := map[ID]Course{}
	var err error
	if eventUsesCourseGraph(event.Type) {
		courses, err = loadCoursesFromRoot(s.CourseRoot)
		if err != nil {
			return false, err
		}
		if releaseID := eventCourseReleaseID(event); releaseID != "" {
			course, ok := courses[event.CourseID]
			if !ok {
				return false, fmt.Errorf("course %q not found while appending %s", event.CourseID, event.Type)
			}
			if course.ReleaseID != releaseID {
				return false, fmt.Errorf("%w: event %s is pinned to %q, current release is %q",
					ErrCourseReleaseChanged, event.Type, releaseID, course.ReleaseID)
			}
		}
	}
	db, err := s.database()
	if err != nil {
		return false, err
	}
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if account != nil {
		var exists int
		if err := tx.QueryRow(`
			SELECT CASE WHEN EXISTS(
				SELECT 1 FROM learners WHERE id = ?
				UNION ALL
				SELECT 1 FROM user_accounts WHERE username = ?
			) THEN 1 ELSE 0 END`, event.LearnerID, account.Username,
		).Scan(&exists); err != nil {
			return false, fmt.Errorf("inspect public learner registration: %w", err)
		}
		if exists != 0 {
			return false, ErrAccountExists
		}
	}
	var aggregateVersion int64
	if event.LearnerID != "" {
		if err := ensureLearnerRow(tx, event.LearnerID, event.At); err != nil {
			return false, err
		}
		var planningRevision int64
		learnerQuery := "SELECT planning_revision, aggregate_version FROM learners WHERE id = ?"
		if tx.dialect == dialectPostgres {
			learnerQuery += " FOR UPDATE"
		}
		if err := tx.QueryRow(
			learnerQuery, event.LearnerID,
		).Scan(&planningRevision, &aggregateVersion); err != nil {
			return false, err
		}
		if expectedPlanningRevision != nil && planningRevision != *expectedPlanningRevision {
			return false, nil
		}
		if expectedAggregateVersion != nil && aggregateVersion != *expectedAggregateVersion {
			return false, nil
		}
		event.Sequence = aggregateVersion + 1
	}
	if err := classifyProblemAnswerEvidence(tx, &event); err != nil {
		return false, err
	}
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(`
		INSERT INTO events(
			id, event_type, occurred_at, learner_id, course_id, session_id, node_id,
			learner_sequence, operation_id, payload_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		event.ID,
		event.Type,
		formatSQLTime(event.At),
		event.LearnerID,
		event.CourseID,
		event.SessionID,
		event.NodeID,
		event.Sequence,
		event.OperationID,
		string(payload),
	); err != nil {
		return false, fmt.Errorf("append event %q: %w", event.ID, err)
	}
	if event.LearnerID != "" {
		profile, err := loadLearnerForMutation(tx, event.LearnerID)
		if err != nil {
			return false, err
		}
		if err := ApplyEvent(&profile, courses, event); err != nil {
			return false, err
		}
		if err := saveLearnerState(tx, profile, event.At); err != nil {
			return false, err
		}
		if err := projectLearnerCollections(tx, profile, event); err != nil {
			return false, err
		}
		if eventAffectsQueuePlanning(event.Type) {
			if _, err := tx.Exec("UPDATE learners SET planning_revision = planning_revision + 1 WHERE id = ?", event.LearnerID); err != nil {
				return false, err
			}
		}
		updated, err := tx.Exec(`
			UPDATE learners SET aggregate_version = ?
			WHERE id = ? AND aggregate_version = ?`, event.Sequence, event.LearnerID, aggregateVersion)
		if err != nil {
			return false, err
		}
		count, err := updated.RowsAffected()
		if err != nil {
			return false, err
		}
		if count != 1 {
			if expectedPlanningRevision != nil || expectedAggregateVersion != nil {
				return false, nil
			}
			return false, ErrAggregateVersionConflict
		}
	}
	if err := projectQueryableEvent(tx, event); err != nil {
		return false, err
	}
	if account != nil {
		_, err := tx.Exec(`
			INSERT INTO user_accounts(
				username, learner_id, password_hash, created_at,
				password_changed_at, onboarding_required
			) VALUES (?, ?, ?, ?, ?, ?)`,
			account.Username, event.LearnerID, account.PasswordHash,
			formatSQLTime(account.CreatedAt), formatSQLTime(account.CreatedAt), boolInt(account.OnboardingRequired),
		)
		if err != nil {
			if isUniqueViolation(err) {
				return false, ErrAccountExists
			}
			return false, fmt.Errorf("create public user account: %w", err)
		}
	}
	if operation != nil {
		if err := commitIdempotencyMutation(tx, *operation, time.Now().UTC()); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func eventAffectsQueuePlanning(eventType EventType) bool {
	switch eventType {
	case EventQueuePlanned, EventContentServed, EventWorkProgressed, EventLessonBetStarted, EventProblemAnswered, EventActivityAssessed, EventAssessmentAdjudicated, EventAssistanceRecorded, EventLessonCompleted, EventLessonFailed, EventReviewCompleted, EventDiagnosticStarted, EventDiagnosticAnswered, EventDiagnosticCancelled, EventRemediationStarted, EventRemediationResolved, EventLearningContractUpdated, EventOnboardingCompleted:
		return true
	default:
		return false
	}
}

func eventUsesCourseGraph(eventType EventType) bool {
	switch eventType {
	case EventLessonCompleted, EventLessonFailed, EventReviewCompleted, EventDiagnosticAnswered, EventRemediationStarted:
		return true
	default:
		return false
	}
}

func eventCourseReleaseID(event Event) ID {
	if releaseID := ID(stringFromAny(event.Payload["release_id"])); releaseID != "" {
		return releaseID
	}
	if event.Type == EventRemediationStarted {
		var payload RemediationStartedPayload
		if decodePayload(event.Payload, &payload) == nil {
			return payload.TargetCapability.ReleaseID
		}
	}
	return ""
}

func ensureLearnerRow(tx *storeTx, learnerID ID, createdAt time.Time) error {
	_, err := tx.Exec(`
		INSERT INTO learners(id, created_at, interests_json, constraints_json, metadata_json)
		VALUES (?, ?, '[]', '[]', '{}')
		ON CONFLICT(id) DO NOTHING`, learnerID, formatSQLTime(createdAt))
	return err
}

// classifyProblemAnswerEvidence makes freshness a property of serialized
// aggregate order, rather than of a racy read performed before AppendEvent.
// Mutating the event before it is stored also keeps replay and the live
// projection on the same evidence classification.
func classifyProblemAnswerEvidence(tx *storeTx, event *Event) error {
	if event.Type != EventProblemAnswered {
		return nil
	}
	var payload ProblemAnsweredPayload
	if err := decodePayload(event.Payload, &payload); err != nil {
		return err
	}
	var priorAttempts int
	if err := tx.QueryRow(`
		SELECT COUNT(*) FROM problem_attempts
		WHERE learner_id = ? AND course_id = ? AND release_id = ? AND node_id = ?
			AND knowledge_point_id = ? AND problem_id = ?`,
		event.LearnerID, event.CourseID, payload.ReleaseID, event.NodeID,
		payload.KnowledgePointID, payload.ProblemID,
	).Scan(&priorAttempts); err != nil {
		return fmt.Errorf("classify problem answer evidence: %w", err)
	}
	fresh := priorAttempts == 0
	for index := range payload.Evidence {
		payload.Evidence[index].Fresh = fresh
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var normalized jsonMap
	if err := json.Unmarshal(encoded, &normalized); err != nil {
		return err
	}
	event.Payload = normalized
	return nil
}

func projectQueryableEvent(tx *storeTx, event Event) error {
	if err := projectLearnerCourseActivity(tx, event); err != nil {
		return err
	}
	switch event.Type {
	case EventOnboardingCompleted:
		_, err := tx.Exec(`UPDATE user_accounts SET onboarding_required = 0 WHERE learner_id = ?`, event.LearnerID)
		return err
	case EventSessionStarted:
		startedAt := event.At
		if value, ok := event.Payload["started_at"].(string); ok {
			if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
				startedAt = parsed
			}
		}
		_, err := tx.Exec(`
			INSERT INTO sessions(id, learner_id, course_id, release_id, seed, started_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET learner_id=excluded.learner_id,
				course_id=excluded.course_id, release_id=excluded.release_id,
				seed=excluded.seed, started_at=excluded.started_at`,
			event.SessionID,
			event.LearnerID,
			event.CourseID,
			ID(stringFromAny(event.Payload["release_id"])),
			int64FromAny(event.Payload["seed"]),
			formatSQLTime(startedAt),
		)
		return err
	case EventProblemAnswered:
		var payload ProblemAnsweredPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		_, err := tx.Exec(`
			INSERT INTO problem_attempts(
				id, event_id, operation_id, learner_id, course_id, release_id, session_id, queue_id, node_id,
				knowledge_point_id, problem_id, answer, satisfactory, feedback, hint,
				evaluator, duration_ms, content_version, practice_mode, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ID("attempt_"+string(event.ID)), event.ID, event.OperationID, event.LearnerID, event.CourseID,
			payload.ReleaseID, event.SessionID, payload.QueueID, event.NodeID, payload.KnowledgePointID,
			payload.ProblemID, payload.Answer, boolInt(payload.Satisfactory), payload.Feedback,
			payload.Hint, payload.Evaluator, payload.DurationMS, payload.ContentVersion, payload.PracticeMode, formatSQLTime(event.At),
		)
		if err != nil {
			return err
		}
		if err := projectLearnerProblemHistory(tx, event, payload); err != nil {
			return err
		}
		return insertCapabilityObservations(tx, event, payload.Evidence)
	case EventActivityAssessed:
		var payload ActivityAssessedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if err := projectWorkspaceEvent(tx, event); err != nil {
			return err
		}
		return insertCapabilityObservations(tx, event, payload.Evidence)
	case EventAssessmentAdjudicated:
		var payload AssessmentAdjudicatedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if err := projectWorkspaceEvent(tx, event); err != nil {
			return err
		}
		return insertCapabilityObservations(tx, event, payload.Evidence)
	case EventAssistanceRecorded:
		var payload AssistanceRecordedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		_, err := tx.Exec(`
			INSERT INTO assistance_events(
				id, event_id, learner_id, course_id, session_id, queue_id, node_id,
				knowledge_point_id, problem_id, kind, level, target, content_revealed,
				actor, content_version, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ID("assist_"+string(event.ID)), event.ID, event.LearnerID, event.CourseID,
			event.SessionID, payload.QueueID, event.NodeID, payload.KnowledgePointID,
			payload.ProblemID, payload.Kind, payload.Level, payload.Target,
			boolInt(payload.ContentRevealed), payload.Actor, payload.ContentVersion,
			formatSQLTime(event.At),
		)
		return err
	case EventTutorAsked:
		var payload TutorAskedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		_, err := tx.Exec(`
			INSERT INTO tutor_chats(
				id, event_id, learner_id, course_id, session_id, queue_id, node_id,
				knowledge_point_id, problem_id, screen_index, learner_message,
				tutor_message, provider, content_version, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ID("chat_"+string(event.ID)), event.ID, event.LearnerID, event.CourseID,
			event.SessionID, payload.QueueID, event.NodeID, payload.KnowledgePointID,
			payload.ProblemID, payload.ScreenIndex, payload.Question, payload.Answer,
			payload.Tutor, payload.ContentVersion, formatSQLTime(event.At),
		)
		return err
	case EventPageReported:
		var report PageReport
		if err := decodePayload(event.Payload, &report); err != nil {
			return err
		}
		_, err := tx.Exec(`
			INSERT INTO content_reports(
				id, event_id, learner_id, course_id, session_id, queue_id, node_id,
				knowledge_point_id, problem_id, screen_index, page_kind, message, status,
				content_version, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'open', ?, ?)`,
			ID("report_"+string(event.ID)), event.ID, event.LearnerID, event.CourseID,
			report.SessionID, report.QueueID, event.NodeID, report.KnowledgePointID,
			report.ProblemID, report.ScreenIndex, report.PageKind, report.Message, report.ContentVersion,
			formatSQLTime(event.At),
		)
		return err
	case EventContentReportStatusChanged:
		var payload ContentReportStatusChangedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		var currentStatus string
		if err := tx.QueryRow(`SELECT status FROM content_reports WHERE id = ?`, payload.ReportID).Scan(&currentStatus); errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("content report %q not found", payload.ReportID)
		} else if err != nil {
			return err
		}
		if !validContentReportTransition(currentStatus, payload.Status) {
			return fmt.Errorf("content report cannot move directly from %q to %q", currentStatus, payload.Status)
		}
		resolvedAt := ""
		if payload.Status == "resolved" || payload.Status == "dismissed" {
			resolvedAt = formatSQLTime(event.At)
		}
		result, err := tx.Exec(`
			UPDATE content_reports
			SET status = ?, resolution = ?, resolved_at = ?
			WHERE id = ?`, payload.Status, payload.Resolution, resolvedAt, payload.ReportID)
		if err != nil {
			return err
		}
		updated, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if updated == 0 {
			return fmt.Errorf("content report %q was not updated", payload.ReportID)
		}
		return nil
	case EventActivityAttemptStarted, EventActivityStageSubmitted, EventActivityAttemptCompleted,
		EventArtifactRevisionCreated, EventDialogueStarted, EventDialogueTurnAdded,
		EventAssessmentQueued, EventAssessmentFailed,
		EventReadingAnnotationAdded, EventAssessmentRetryScheduled:
		return projectWorkspaceEvent(tx, event)
	case EventStudyAssigned, EventStudyWithdrawn:
		return projectStudyEvent(tx, event)
	default:
		return nil
	}
}

func projectLearnerProblemHistory(tx *storeTx, event Event, payload ProblemAnsweredPayload) error {
	completedAt := ""
	completionCount := 0
	if payload.Satisfactory {
		completedAt = formatSQLTime(event.At)
		completionCount = 1
	}
	_, err := tx.Exec(`
		INSERT INTO learner_problem_history(
			learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id,
			first_attempt_at, first_completed_at, last_completed_at, completion_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(learner_id, course_id, release_id, node_id, knowledge_point_id, problem_id)
		DO UPDATE SET
			first_attempt_at = CASE WHEN learner_problem_history.first_attempt_at <= excluded.first_attempt_at THEN learner_problem_history.first_attempt_at ELSE excluded.first_attempt_at END,
			first_completed_at = CASE
				WHEN excluded.first_completed_at = '' THEN learner_problem_history.first_completed_at
				WHEN learner_problem_history.first_completed_at = '' THEN excluded.first_completed_at
				ELSE CASE WHEN learner_problem_history.first_completed_at <= excluded.first_completed_at THEN learner_problem_history.first_completed_at ELSE excluded.first_completed_at END
			END,
			last_completed_at = CASE WHEN learner_problem_history.last_completed_at >= excluded.last_completed_at THEN learner_problem_history.last_completed_at ELSE excluded.last_completed_at END,
			completion_count = learner_problem_history.completion_count + excluded.completion_count`,
		event.LearnerID, event.CourseID, payload.ReleaseID, event.NodeID,
		payload.KnowledgePointID, payload.ProblemID, formatSQLTime(event.At),
		completedAt, completedAt, completionCount,
	)
	return err
}

func projectLearnerCourseActivity(tx *storeTx, event Event) error {
	if event.LearnerID == "" || event.CourseID == "" {
		return nil
	}
	at := formatSQLTime(event.At)
	firstStudiedAt, lastStudiedAt := "", ""
	if tutorLearningActivityEvent(event.Type) {
		firstStudiedAt, lastStudiedAt = at, at
	}
	sessions, problemAttempts, satisfactoryProblems := 0, 0, 0
	lessonCompletions, lessonFailures := 0, 0
	reviewCompletions, reviewCorrect, reviewTotal := 0, 0, 0
	switch event.Type {
	case EventSessionStarted:
		sessions = 1
	case EventProblemAnswered:
		problemAttempts = 1
		var payload ProblemAnsweredPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		if payload.Satisfactory {
			satisfactoryProblems = 1
		}
	case EventLessonCompleted:
		lessonCompletions = 1
	case EventLessonFailed:
		lessonFailures = 1
	case EventReviewCompleted:
		reviewCompletions = 1
		var payload ReviewCompletedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		reviewCorrect, reviewTotal = payload.Correct, payload.Total
	}
	_, err := tx.Exec(`
		INSERT INTO learner_course_activity(
			learner_id, course_id, first_studied_at, last_studied_at, last_action_at,
			event_count, sessions, problem_attempts, satisfactory_problems,
			lesson_completions, lesson_failures, review_completions, review_correct, review_total
		) VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(learner_id, course_id) DO UPDATE SET
			first_studied_at = CASE
				WHEN excluded.first_studied_at = '' THEN learner_course_activity.first_studied_at
				WHEN learner_course_activity.first_studied_at = '' THEN excluded.first_studied_at
				ELSE CASE WHEN learner_course_activity.first_studied_at <= excluded.first_studied_at THEN learner_course_activity.first_studied_at ELSE excluded.first_studied_at END
			END,
			last_studied_at = CASE WHEN learner_course_activity.last_studied_at >= excluded.last_studied_at THEN learner_course_activity.last_studied_at ELSE excluded.last_studied_at END,
			last_action_at = CASE WHEN learner_course_activity.last_action_at >= excluded.last_action_at THEN learner_course_activity.last_action_at ELSE excluded.last_action_at END,
			event_count = learner_course_activity.event_count + excluded.event_count,
			sessions = learner_course_activity.sessions + excluded.sessions,
			problem_attempts = learner_course_activity.problem_attempts + excluded.problem_attempts,
			satisfactory_problems = learner_course_activity.satisfactory_problems + excluded.satisfactory_problems,
			lesson_completions = learner_course_activity.lesson_completions + excluded.lesson_completions,
			lesson_failures = learner_course_activity.lesson_failures + excluded.lesson_failures,
			review_completions = learner_course_activity.review_completions + excluded.review_completions,
			review_correct = learner_course_activity.review_correct + excluded.review_correct,
			review_total = learner_course_activity.review_total + excluded.review_total`,
		event.LearnerID, event.CourseID, firstStudiedAt, lastStudiedAt, at,
		sessions, problemAttempts, satisfactoryProblems, lessonCompletions, lessonFailures,
		reviewCompletions, reviewCorrect, reviewTotal,
	)
	return err
}

func insertCapabilityObservations(tx *storeTx, event Event, observations []EvidenceObservationPayload) error {
	for index, observation := range observations {
		criteriaJSON, err := json.Marshal(observation.RequiredCriteria)
		if err != nil {
			return err
		}
		policyJSON, err := json.Marshal(observation.EvidencePolicy)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`
			INSERT INTO capability_observations(
				id, event_id, observation_index, learner_id, course_id, release_id,
				capability_id, rollup_course_id, rollup_node_id, criterion, outcome,
				score, criterion_feedback, activity_id, activity_version, content_version,
				independent, assistance_cost, retrieval_delay_hours, novelty, context, fresh,
				latency_ms, assessor, assessor_confidence, coverage_weight, ambiguous, abstained,
				policy_version, required_criteria_json, evidence_policy_json, eligible, observed_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ID(fmt.Sprintf("obs_%s_%d", event.ID, index)), event.ID, index,
			event.LearnerID, observation.Capability.CourseID, observation.Capability.ReleaseID,
			observation.Capability.CapabilityID, observation.RollupNode.CourseID,
			observation.RollupNode.NodeID, observation.Criterion, observation.Outcome,
			observation.Score, observation.CriterionFeedback, observation.ActivityID,
			observation.ActivityVersion, observation.ContentVersion,
			boolInt(observation.Independent), observation.AssistanceCost,
			observation.RetrievalDelayHours, observation.Novelty, observation.Context,
			boolInt(observation.Fresh), observation.LatencyMS, observation.Assessor,
			observation.AssessorConfidence, normalizedCoverageWeight(observation.CoverageWeight), boolInt(observation.Ambiguous), boolInt(observation.Abstained),
			observation.PolicyVersion, string(criteriaJSON), string(policyJSON), boolInt(observation.Eligible), formatSQLTime(event.At),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

type sqlReader interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

func (s Store) Learner(learnerID ID) (LearnerProfile, error) {
	profile, _, _, err := s.learnerWithVersions(learnerID)
	return profile, err
}

func (s Store) LearnerWithPlanningVersion(learnerID ID) (LearnerProfile, int64, error) {
	profile, planningRevision, _, err := s.learnerWithVersions(learnerID)
	return profile, planningRevision, err
}

func (s Store) LearnerWithAggregateVersion(learnerID ID) (LearnerProfile, int64, error) {
	profile, _, aggregateVersion, err := s.learnerWithVersions(learnerID)
	return profile, aggregateVersion, err
}

func (s Store) learnerWithVersions(learnerID ID) (LearnerProfile, int64, int64, error) {
	db, err := s.database()
	if err != nil {
		return LearnerProfile{}, 0, 0, err
	}
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return LearnerProfile{}, 0, 0, err
	}
	defer tx.Rollback()
	profile, err := loadLearner(tx, learnerID)
	if err != nil {
		return LearnerProfile{}, 0, 0, err
	}
	var planningRevision, aggregateVersion int64
	err = tx.QueryRow(
		"SELECT planning_revision, aggregate_version FROM learners WHERE id = ?", learnerID,
	).Scan(&planningRevision, &aggregateVersion)
	if errors.Is(err, sql.ErrNoRows) {
		planningRevision = 0
		aggregateVersion = 0
	} else if err != nil {
		return LearnerProfile{}, 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return LearnerProfile{}, 0, 0, err
	}
	return profile, planningRevision, aggregateVersion, nil
}

func loadLearner(reader sqlReader, learnerID ID) (LearnerProfile, error) {
	return loadLearnerProjection(reader, learnerID, true)
}

func loadLearnerForMutation(reader sqlReader, learnerID ID) (LearnerProfile, error) {
	return loadLearnerProjection(reader, learnerID, false)
}

func loadLearnerProjection(reader sqlReader, learnerID ID, includeHistory bool) (LearnerProfile, error) {
	profile := NewLearnerProfile(learnerID)
	var interestsJSON, constraintsJSON, metadataJSON, learningStateJSON string
	err := reader.QueryRow(`
		SELECT tenant_id, interests_json, constraints_json, metadata_json, learning_state_json
		FROM learners WHERE id = ?`, learnerID).Scan(&profile.TenantID, &interestsJSON, &constraintsJSON, &metadataJSON, &learningStateJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return profile, nil
	}
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := unmarshalJSONColumn(interestsJSON, &profile.Interests); err != nil {
		return LearnerProfile{}, fmt.Errorf("decode learner interests: %w", err)
	}
	if err := unmarshalJSONColumn(constraintsJSON, &profile.Constraints); err != nil {
		return LearnerProfile{}, fmt.Errorf("decode learner constraints: %w", err)
	}
	if err := unmarshalJSONColumn(metadataJSON, &profile.Metadata); err != nil {
		return LearnerProfile{}, fmt.Errorf("decode learner metadata: %w", err)
	}
	removeLegacyProblemMetadata(profile.Metadata)
	var learningState struct {
		Diagnostics         map[ID]DiagnosticRecord        `json:"diagnostics"`
		Remediations        map[ID]RemediationCase         `json:"remediations"`
		LessonBets          map[ID]LessonBet               `json:"lesson_bets"`
		CapabilityState     map[string]CapabilityState     `json:"capability_state"`
		PlacementHypotheses map[string]PlacementHypothesis `json:"placement_hypotheses"`
		ActivityProgress    map[string]ActivityProgress    `json:"activity_progress"`
		LearningContract    LearningContract               `json:"learning_contract"`
		Onboarding          LearnerOnboarding              `json:"onboarding"`
		Rewards             RewardState                    `json:"rewards"`
	}
	if err := unmarshalJSONColumn(learningStateJSON, &learningState); err != nil {
		return LearnerProfile{}, fmt.Errorf("decode learner learning state: %w", err)
	}
	if learningState.Diagnostics != nil {
		profile.Diagnostics = learningState.Diagnostics
	}
	if learningState.Remediations != nil {
		profile.Remediations = learningState.Remediations
		for caseID, remediation := range profile.Remediations {
			if remediationIsUnresolved(remediation.Status) && remediation.OwnerID == "" {
				remediation.OwnerID = "system-remediation-triage"
				if remediation.Status == RemediationEscalated {
					remediation.NextAction = "human adjudication required before another target retest"
				} else {
					remediation.NextAction = "complete prerequisite intervention and retest"
				}
				profile.Remediations[caseID] = remediation
			}
		}
	}
	if learningState.LessonBets != nil {
		profile.LessonBets = learningState.LessonBets
	}
	if learningState.CapabilityState != nil {
		profile.CapabilityState = learningState.CapabilityState
	}
	if learningState.PlacementHypotheses != nil {
		profile.PlacementHypotheses = learningState.PlacementHypotheses
	}
	if learningState.ActivityProgress != nil {
		profile.ActivityProgress = learningState.ActivityProgress
	}
	if learningState.LearningContract.Version > 0 {
		profile.LearningContract = learningState.LearningContract
	}
	profile.Onboarding = learningState.Onboarding
	profile.Rewards = learningState.Rewards

	rows, err := reader.Query(`
		SELECT course_id, release_id, queue_id, session_id, seed, created_at, trace_provider,
			trace_thread_id, trace_turn_id, trace_prompt, trace_raw, trace_at
		FROM lesson_queues WHERE learner_id = ?`, learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	var queues []LessonQueue
	for rows.Next() {
		var createdAt, traceAt string
		var queue LessonQueue
		if err := rows.Scan(
			&queue.CourseID, &queue.ReleaseID, &queue.ID, &queue.SessionID, &queue.Seed, &createdAt,
			&queue.AgentTrace.Provider, &queue.AgentTrace.ThreadID, &queue.AgentTrace.TurnID,
			&queue.AgentTrace.Prompt, &queue.AgentTrace.Raw, &traceAt,
		); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		if queue.CreatedAt, err = parseSQLTime(createdAt); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		if queue.AgentTrace.At, err = parseSQLTime(traceAt); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		queues = append(queues, queue)
	}
	if err := rows.Close(); err != nil {
		return LearnerProfile{}, err
	}
	for _, queue := range queues {
		itemRows, err := reader.Query(`
			SELECT item_type, node_id, reason, review_of_json, remediation_id, agent_rank, debug_force
			FROM queue_items
			WHERE learner_id = ? AND course_id = ?
			ORDER BY position`, learnerID, queue.CourseID)
		if err != nil {
			return LearnerProfile{}, err
		}
		for itemRows.Next() {
			var item QueueItem
			var reviewOfJSON string
			var debugForce int
			if err := itemRows.Scan(&item.Type, &item.NodeID, &item.Reason, &reviewOfJSON, &item.RemediationID, &item.AgentRank, &debugForce); err != nil {
				itemRows.Close()
				return LearnerProfile{}, err
			}
			item.DebugForce = debugForce != 0
			if err := unmarshalJSONColumn(reviewOfJSON, &item.ReviewOf); err != nil {
				itemRows.Close()
				return LearnerProfile{}, err
			}
			queue.Items = append(queue.Items, item)
		}
		if err := itemRows.Close(); err != nil {
			return LearnerProfile{}, err
		}
		profile.Queues[queue.CourseID] = queue
	}
	if !includeHistory {
		return profile, nil
	}

	rows, err = reader.Query(`
		SELECT node_id, created_at, source, content
		FROM learner_notes WHERE learner_id = ?
		ORDER BY node_id, note_order`, learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	for rows.Next() {
		var nodeID ID
		var createdAt string
		var note LearnerNote
		if err := rows.Scan(&nodeID, &createdAt, &note.Source, &note.Content); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		if note.At, err = parseSQLTime(createdAt); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		profile.Notes[nodeID] = append(profile.Notes[nodeID], note)
	}
	if err := rows.Close(); err != nil {
		return LearnerProfile{}, err
	}

	rows, err = reader.Query(`
		SELECT course_id, release_id, node_id, knowledge_point_id, problem_id,
			first_attempt_at, first_completed_at, last_completed_at, completion_count
		FROM learner_problem_history
		WHERE learner_id = ?
		ORDER BY course_id, release_id, node_id, knowledge_point_id, problem_id`, learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	for rows.Next() {
		var firstAttemptAt, firstCompletedAt, lastCompletedAt string
		var completion ProblemCompletion
		if err := rows.Scan(
			&completion.CourseID,
			&completion.ReleaseID,
			&completion.NodeID,
			&completion.KnowledgePointID,
			&completion.ProblemID,
			&firstAttemptAt,
			&firstCompletedAt,
			&lastCompletedAt,
			&completion.CompletionCount,
		); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		firstAttempt, err := parseSQLTime(firstAttemptAt)
		if err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		profile.ProblemExposure[problemHistoryPrefix(
			completion.CourseID, completion.ReleaseID, completion.NodeID,
			completion.KnowledgePointID, completion.ProblemID,
		)] = ProblemExposure{FirstAttemptAt: firstAttempt}
		if completion.CompletionCount == 0 {
			continue
		}
		if completion.FirstCompletedAt, err = parseSQLTime(firstCompletedAt); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		if completion.LastCompletedAt, err = parseSQLTime(lastCompletedAt); err != nil {
			rows.Close()
			return LearnerProfile{}, err
		}
		profile.ProblemCompletions = append(profile.ProblemCompletions, completion)
	}
	if err := rows.Close(); err != nil {
		return LearnerProfile{}, err
	}
	return profile, nil
}

func removeLegacyProblemMetadata(metadata map[string]any) {
	for key := range metadata {
		if strings.HasPrefix(key, "problem:") {
			delete(metadata, key)
		}
	}
}

func saveLearnerState(tx *storeTx, profile LearnerProfile, fallbackCreatedAt time.Time) error {
	interests, err := json.Marshal(nonNilStrings(profile.Interests))
	if err != nil {
		return err
	}
	constraints, err := json.Marshal(nonNilStrings(profile.Constraints))
	if err != nil {
		return err
	}
	if profile.Metadata == nil {
		profile.Metadata = map[string]any{}
	}
	if profile.TenantID == "" {
		profile.TenantID = DefaultTenantID
	}
	metadata, err := json.Marshal(profile.Metadata)
	if err != nil {
		return err
	}
	if fallbackCreatedAt.IsZero() {
		fallbackCreatedAt = time.Now().UTC()
	}
	learningState, err := json.Marshal(struct {
		Diagnostics         map[ID]DiagnosticRecord        `json:"diagnostics"`
		Remediations        map[ID]RemediationCase         `json:"remediations"`
		LessonBets          map[ID]LessonBet               `json:"lesson_bets"`
		CapabilityState     map[string]CapabilityState     `json:"capability_state"`
		PlacementHypotheses map[string]PlacementHypothesis `json:"placement_hypotheses"`
		ActivityProgress    map[string]ActivityProgress    `json:"activity_progress"`
		LearningContract    LearningContract               `json:"learning_contract"`
		Onboarding          LearnerOnboarding              `json:"onboarding"`
		Rewards             RewardState                    `json:"rewards"`
	}{profile.Diagnostics, profile.Remediations, profile.LessonBets, profile.CapabilityState, profile.PlacementHypotheses, profile.ActivityProgress, profile.LearningContract, profile.Onboarding, profile.Rewards})
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO learners(id, tenant_id, created_at, interests_json, constraints_json, metadata_json, learning_state_json)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET interests_json=excluded.interests_json,
			constraints_json=excluded.constraints_json, metadata_json=excluded.metadata_json,
			learning_state_json=excluded.learning_state_json, tenant_id=excluded.tenant_id`,
		profile.LearnerID,
		profile.TenantID,
		formatSQLTime(fallbackCreatedAt),
		string(interests),
		string(constraints),
		string(metadata),
		string(learningState),
	); err != nil {
		return err
	}
	return nil
}

func saveLearner(tx *storeTx, profile LearnerProfile, fallbackCreatedAt time.Time) error {
	if err := saveLearnerState(tx, profile, fallbackCreatedAt); err != nil {
		return err
	}
	for _, table := range []string{"queue_items", "lesson_queues", "learner_notes"} {
		if _, err := tx.Exec("DELETE FROM "+table+" WHERE learner_id = ?", profile.LearnerID); err != nil {
			return err
		}
	}
	for _, courseID := range sortedQueueCourseIDs(profile.Queues) {
		queue := profile.Queues[courseID]
		if _, err := tx.Exec(`
			INSERT INTO lesson_queues(
				learner_id, course_id, release_id, queue_id, session_id, seed, created_at,
				trace_provider, trace_thread_id, trace_turn_id, trace_prompt, trace_raw, trace_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			profile.LearnerID, courseID, queue.ReleaseID, queue.ID, queue.SessionID, queue.Seed,
			formatSQLTime(queue.CreatedAt), queue.AgentTrace.Provider, queue.AgentTrace.ThreadID,
			queue.AgentTrace.TurnID, queue.AgentTrace.Prompt, queue.AgentTrace.Raw,
			formatSQLTime(queue.AgentTrace.At),
		); err != nil {
			return err
		}
		for position, item := range queue.Items {
			reviewOf, err := json.Marshal(nonNilCapabilityRefs(item.ReviewOf))
			if err != nil {
				return err
			}
			if _, err := tx.Exec(`
				INSERT INTO queue_items(
					learner_id, course_id, position, item_type, node_id, reason,
					review_of_json, remediation_id, agent_rank, debug_force
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				profile.LearnerID, courseID, position, item.Type, item.NodeID, item.Reason,
				string(reviewOf), item.RemediationID, item.AgentRank, boolInt(item.DebugForce),
			); err != nil {
				return err
			}
		}
	}

	for _, nodeID := range sortedNoteIDs(profile.Notes) {
		for position, note := range profile.Notes[nodeID] {
			if _, err := tx.Exec(`
				INSERT INTO learner_notes(learner_id, node_id, note_order, created_at, source, content)
				VALUES (?, ?, ?, ?, ?, ?)`,
				profile.LearnerID, nodeID, position, formatSQLTime(note.At), note.Source, note.Content,
			); err != nil {
				return err
			}
		}
	}
	return nil
}

func projectLearnerCollections(tx *storeTx, profile LearnerProfile, event Event) error {
	switch event.Type {
	case EventQueuePlanned:
		queue, ok := profile.Queues[event.CourseID]
		if !ok {
			return fmt.Errorf("planned queue for course %q is missing from the learner projection", event.CourseID)
		}
		if _, err := tx.Exec(`DELETE FROM lesson_queues WHERE learner_id = ? AND course_id = ?`,
			event.LearnerID, event.CourseID); err != nil {
			return err
		}
		return insertLearnerQueue(tx, event.LearnerID, event.CourseID, queue)
	case EventDiagnosticCancelled:
		_, err := tx.Exec(`DELETE FROM lesson_queues WHERE learner_id = ? AND course_id = ?`,
			event.LearnerID, event.CourseID)
		return err
	case EventNoteAdded:
		var payload NoteAddedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		_, err := tx.Exec(`
			INSERT INTO learner_notes(learner_id, node_id, note_order, created_at, source, content)
			SELECT ?, ?, COALESCE(MAX(note_order), -1) + 1, ?, ?, ?
			FROM learner_notes WHERE learner_id = ? AND node_id = ?`,
			event.LearnerID, event.NodeID, formatSQLTime(event.At), payload.Source, payload.Content,
			event.LearnerID, event.NodeID,
		)
		return err
	default:
		return nil
	}
}

func insertLearnerQueue(tx *storeTx, learnerID, courseID ID, queue LessonQueue) error {
	if _, err := tx.Exec(`
		INSERT INTO lesson_queues(
			learner_id, course_id, release_id, queue_id, session_id, seed, created_at,
			trace_provider, trace_thread_id, trace_turn_id, trace_prompt, trace_raw, trace_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		learnerID, courseID, queue.ReleaseID, queue.ID, queue.SessionID, queue.Seed,
		formatSQLTime(queue.CreatedAt), queue.AgentTrace.Provider, queue.AgentTrace.ThreadID,
		queue.AgentTrace.TurnID, queue.AgentTrace.Prompt, queue.AgentTrace.Raw,
		formatSQLTime(queue.AgentTrace.At),
	); err != nil {
		return err
	}
	for position, item := range queue.Items {
		reviewOf, err := json.Marshal(nonNilCapabilityRefs(item.ReviewOf))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`
			INSERT INTO queue_items(
				learner_id, course_id, position, item_type, node_id, reason,
				review_of_json, remediation_id, agent_rank, debug_force
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			learnerID, courseID, position, item.Type, item.NodeID, item.Reason,
			string(reviewOf), item.RemediationID, item.AgentRank, boolInt(item.DebugForce),
		); err != nil {
			return err
		}
	}
	return nil
}

func (s Store) Session(id ID) (Session, error) {
	db, err := s.database()
	if err != nil {
		return Session{}, err
	}
	var session Session
	var startedAt string
	err = db.QueryRow(`SELECT id, learner_id, course_id, release_id, seed, started_at
		FROM sessions WHERE id = ?`, id).Scan(
		&session.ID, &session.LearnerID, &session.CourseID, &session.ReleaseID,
		&session.Seed, &startedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, fmt.Errorf("session %q not found", id)
	}
	if err != nil {
		return Session{}, err
	}
	session.StartedAt, err = parseSQLTime(startedAt)
	return session, err
}

func (s Store) LoadEvents() ([]Event, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	return loadEvents(db, "", nil, "occurred_at, id")
}

func (s Store) EventsForLearner(learnerID ID) ([]Event, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	return loadEvents(db, "WHERE learner_id = ?", []any{learnerID}, "learner_sequence")
}

func (s Store) EventsForLearnerSession(learnerID, sessionID ID) ([]Event, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	return loadEvents(db, "WHERE learner_id = ? AND session_id = ?", []any{learnerID, sessionID}, "learner_sequence")
}

func (s Store) StudyMillisecondsSince(learnerID ID, since time.Time) (int64, error) {
	db, err := s.database()
	if err != nil {
		return 0, err
	}
	var milliseconds int64
	err = db.QueryRow(`
		SELECT
			COALESCE((SELECT SUM(duration_ms) FROM problem_attempts
				WHERE learner_id = ? AND created_at >= ?), 0) +
			COALESCE((SELECT SUM(submission.duration_ms)
				FROM activity_stage_submissions AS submission
				JOIN events AS event ON event.id = submission.event_id
				WHERE event.learner_id = ? AND event.occurred_at >= ?), 0)`,
		learnerID, formatSQLTime(since), learnerID, formatSQLTime(since),
	).Scan(&milliseconds)
	return milliseconds, err
}

func (s Store) LearnerCourseActivities(learnerID ID) (map[ID]learnerCourseActivity, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`
		SELECT course_id, first_studied_at, last_studied_at, last_action_at,
			event_count, sessions, problem_attempts, satisfactory_problems,
			lesson_completions, lesson_failures, review_completions, review_correct, review_total
		FROM learner_course_activity WHERE learner_id = ?`, learnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	activities := map[ID]learnerCourseActivity{}
	for rows.Next() {
		var activity learnerCourseActivity
		var firstStudiedAt, lastStudiedAt, lastActionAt string
		if err := rows.Scan(
			&activity.CourseID, &firstStudiedAt, &lastStudiedAt, &lastActionAt,
			&activity.EventCount, &activity.Sessions, &activity.ProblemAttempts,
			&activity.SatisfactoryProblems, &activity.LessonCompletions,
			&activity.LessonFailures, &activity.ReviewCompletions,
			&activity.ReviewCorrect, &activity.ReviewTotal,
		); err != nil {
			return nil, err
		}
		if activity.FirstStudiedAt, err = parseSQLTime(firstStudiedAt); err != nil {
			return nil, err
		}
		if activity.LastStudiedAt, err = parseSQLTime(lastStudiedAt); err != nil {
			return nil, err
		}
		if activity.LastActionAt, err = parseSQLTime(lastActionAt); err != nil {
			return nil, err
		}
		activities[activity.CourseID] = activity
	}
	return activities, rows.Err()
}

func (s Store) LearnerEventsPage(learnerID ID, query learnerEventQuery) (learnerEventPage, error) {
	db, err := s.database()
	if err != nil {
		return learnerEventPage{}, err
	}
	if query.Offset < 0 {
		query.Offset = 0
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}
	if query.Limit > 50 {
		query.Limit = 50
	}
	conditions := []string{"learner_id = ?"}
	args := []any{learnerID}
	if query.CourseID != "" {
		conditions = append(conditions, "course_id = ?")
		args = append(args, query.CourseID)
	}
	if len(query.EventTypes) > 0 {
		placeholders := make([]string, 0, len(query.EventTypes))
		for _, eventType := range query.EventTypes {
			placeholders = append(placeholders, "?")
			args = append(args, eventType)
		}
		conditions = append(conditions, "event_type IN ("+strings.Join(placeholders, ",")+")")
	}
	where := " WHERE " + strings.Join(conditions, " AND ")
	var total int
	if err := db.QueryRow("SELECT COUNT(*) FROM events"+where, args...).Scan(&total); err != nil {
		return learnerEventPage{}, err
	}
	pageArgs := append(append([]any(nil), args...), query.Limit, query.Offset)
	events, err := queryEvents(db, `
		SELECT id, event_type, occurred_at, learner_id, course_id, session_id, node_id,
			learner_sequence, operation_id, payload_json
		FROM events`+where+` ORDER BY occurred_at DESC, id DESC LIMIT ? OFFSET ?`, pageArgs...)
	if err != nil {
		return learnerEventPage{}, err
	}
	return learnerEventPage{Events: events, Total: total}, nil
}

func loadEvents(reader sqlReader, where string, args []any, orderBy string) ([]Event, error) {
	return queryEvents(reader, `
		SELECT id, event_type, occurred_at, learner_id, course_id, session_id, node_id,
			learner_sequence, operation_id, payload_json
		FROM events `+where+` ORDER BY `+orderBy, args...)
}

func queryEvents(reader sqlReader, query string, args ...any) ([]Event, error) {
	rows, err := reader.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []Event
	for rows.Next() {
		var event Event
		var occurredAt, payloadJSON string
		if err := rows.Scan(
			&event.ID, &event.Type, &occurredAt, &event.LearnerID, &event.CourseID,
			&event.SessionID, &event.NodeID, &event.Sequence, &event.OperationID, &payloadJSON,
		); err != nil {
			return nil, err
		}
		if event.At, err = parseSQLTime(occurredAt); err != nil {
			return nil, err
		}
		if err := unmarshalJSONColumn(payloadJSON, &event.Payload); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (s Store) ProblemAttemptStats(learnerID, courseID, sessionID, queueID, nodeID ID) (ProblemAttemptStats, error) {
	return s.problemAttemptStats(learnerID, courseID, sessionID, queueID, nodeID, "", "")
}

func (s Store) ProblemAttemptStatsForMode(learnerID, courseID, sessionID, queueID, nodeID ID, practiceMode string) (ProblemAttemptStats, error) {
	return s.problemAttemptStats(learnerID, courseID, sessionID, queueID, nodeID, "practice_mode = ?", practiceMode)
}

func (s Store) ProblemAttemptStatsExcludingMode(learnerID, courseID, sessionID, queueID, nodeID ID, practiceMode string) (ProblemAttemptStats, error) {
	return s.problemAttemptStats(learnerID, courseID, sessionID, queueID, nodeID, "practice_mode <> ?", practiceMode)
}

func (s Store) problemAttemptStats(learnerID, courseID, sessionID, queueID, nodeID ID, modeCondition, practiceMode string) (ProblemAttemptStats, error) {
	db, err := s.database()
	if err != nil {
		return ProblemAttemptStats{}, err
	}
	query := `
		SELECT knowledge_point_id, problem_id, satisfactory, duration_ms
		FROM problem_attempts
		WHERE learner_id = ? AND course_id = ? AND session_id = ? AND queue_id = ? AND node_id = ?`
	args := []any{learnerID, courseID, sessionID, queueID, nodeID}
	if modeCondition != "" {
		query += " AND " + modeCondition
		args = append(args, practiceMode)
	}
	query += " ORDER BY created_at, id"
	rows, err := db.Query(query, args...)
	if err != nil {
		return ProblemAttemptStats{}, err
	}
	defer rows.Close()
	stats := ProblemAttemptStats{ByKnowledgePoint: map[ID]KnowledgePointAttemptStats{}}
	completed := map[ID]bool{}
	for rows.Next() {
		var kpID, problemID ID
		var satisfactory int
		var durationMS int64
		if err := rows.Scan(&kpID, &problemID, &satisfactory, &durationMS); err != nil {
			return ProblemAttemptStats{}, err
		}
		stats.Attempts++
		kpStats := stats.ByKnowledgePoint[kpID]
		kpStats.Attempts++
		if durationMS > 0 {
			stats.DurationMS += durationMS
			stats.TimedAttempts++
		}
		if satisfactory != 0 {
			stats.Satisfactory++
			stats.TrailingSatisfactory++
			kpStats.Satisfactory++
			key := ID(string(kpID) + "\x00" + string(problemID))
			if !completed[key] {
				completed[key] = true
				stats.CompletedProblems++
				kpStats.CompletedProblems++
			}
		} else {
			stats.Mistakes++
			stats.TrailingSatisfactory = 0
			kpStats.Mistakes++
		}
		stats.ByKnowledgePoint[kpID] = kpStats
	}
	return stats, rows.Err()
}

// ContentSignals returns tutor chats and learner-reported errors through one
// indexed query surface. The underlying content_quality_signals view is also
// available for direct operational analytics queries.
func (s Store) ContentSignals(filter ContentSignalFilter) ([]ContentSignal, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	conditions := []string{"1 = 1"}
	var args []any
	add := func(column string, value any) {
		conditions = append(conditions, column+" = ?")
		args = append(args, value)
	}
	if filter.TenantID != "" {
		conditions = append(conditions, "learner_id IN (SELECT id FROM learners WHERE tenant_id = ?)")
		args = append(args, filter.TenantID)
	}
	if filter.ID != "" {
		add("id", filter.ID)
	}
	if filter.Kind != "" {
		add("kind", filter.Kind)
	}
	if filter.CourseID != "" {
		add("course_id", filter.CourseID)
	}
	if filter.NodeID != "" {
		add("node_id", filter.NodeID)
	}
	if filter.KnowledgePointID != "" {
		add("knowledge_point_id", filter.KnowledgePointID)
	}
	if filter.ProblemID != "" {
		add("problem_id", filter.ProblemID)
	}
	if filter.Status != "" {
		add("status", filter.Status)
	}
	if filter.ContentVersion != "" {
		version := filter.ContentVersion
		if version == legacyContentVersion {
			version = ""
		}
		add("content_version", version)
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	args = append(args, limit)
	rows, err := db.Query(`
		SELECT id, kind, learner_id, course_id, session_id, queue_id, node_id,
			knowledge_point_id, problem_id, screen_index, page_kind, message,
			response, provider, status, content_version, resolution, resolved_at, created_at
		FROM content_quality_signals
		WHERE `+strings.Join(conditions, " AND ")+`
		ORDER BY created_at DESC, id DESC
		LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var signals []ContentSignal
	for rows.Next() {
		var signal ContentSignal
		var createdAt, resolvedAt string
		if err := rows.Scan(
			&signal.ID, &signal.Kind, &signal.LearnerID, &signal.CourseID,
			&signal.SessionID, &signal.QueueID, &signal.NodeID,
			&signal.KnowledgePointID, &signal.ProblemID, &signal.ScreenIndex,
			&signal.PageKind, &signal.Message, &signal.Response, &signal.Provider,
			&signal.Status, &signal.ContentVersion, &signal.Resolution, &resolvedAt, &createdAt,
		); err != nil {
			return nil, err
		}
		if signal.At, err = parseSQLTime(createdAt); err != nil {
			return nil, err
		}
		signal.ContentVersion = displayContentVersion(signal.ContentVersion)
		if signal.ResolvedAt, err = parseSQLTime(resolvedAt); err != nil {
			return nil, err
		}
		signals = append(signals, signal)
	}
	return signals, rows.Err()
}

func (s Store) importLegacyEventLog(db *storeDB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM events").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return nil
	}
	file, err := os.Open(s.eventLogPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	var events []Event
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		if len(strings.TrimSpace(scanner.Text())) == 0 {
			continue
		}
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return fmt.Errorf("import legacy event log line %d: %w", lineNumber, err)
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(events) == 0 {
		return nil
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].At.Equal(events[j].At) {
			return events[i].ID < events[j].ID
		}
		return events[i].At.Before(events[j].At)
	})
	courses, err := loadCoursesFromRoot(s.CourseRoot)
	if err != nil {
		return fmt.Errorf("load courses for legacy event import: %w", err)
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	learnerIDs := map[ID]bool{}
	planningRevisions := map[ID]int64{}
	aggregateVersions := map[ID]int64{}
	for _, event := range events {
		if event.At.IsZero() {
			event.At = time.Now().UTC()
		}
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return err
		}
		if event.LearnerID != "" {
			learnerIDs[event.LearnerID] = true
			aggregateVersions[event.LearnerID]++
			event.Sequence = aggregateVersions[event.LearnerID]
			if eventAffectsQueuePlanning(event.Type) {
				planningRevisions[event.LearnerID]++
			}
			if err := ensureLearnerRow(tx, event.LearnerID, event.At); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`
			INSERT INTO events(
				id, event_type, occurred_at, learner_id, course_id, session_id, node_id,
				learner_sequence, operation_id, payload_json
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			event.ID, event.Type, formatSQLTime(event.At), event.LearnerID, event.CourseID,
			event.SessionID, event.NodeID, event.Sequence, event.OperationID, string(payload),
		); err != nil {
			return fmt.Errorf("import legacy event %q: %w", event.ID, err)
		}
		if err := projectQueryableEvent(tx, event); err != nil {
			return fmt.Errorf("project legacy event %q: %w", event.ID, err)
		}
	}
	for _, learnerID := range sortedIDSet(learnerIDs) {
		profile, err := ReplayLearner(learnerID, courses, events)
		if err != nil {
			return fmt.Errorf("replay legacy learner %q: %w", learnerID, err)
		}
		if err := saveLearner(tx, profile, events[0].At); err != nil {
			return err
		}
		if _, err := tx.Exec(`
			UPDATE learners SET planning_revision = ?, aggregate_version = ? WHERE id = ?`,
			planningRevisions[learnerID], aggregateVersions[learnerID], learnerID,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func formatSQLTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	// Fixed-width UTC text preserves chronological ordering across both SQL
	// backends and permits exact legacy replay comparisons.
	return value.UTC().Format(sqlTimeLayout)
}

func parseSQLTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse stored time %q: %w", value, err)
	}
	return parsed, nil
}

func unmarshalJSONColumn(value string, target any) error {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return json.Unmarshal([]byte(value), target)
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func int64FromAny(value any) int64 {
	switch value := value.(type) {
	case int:
		return int64(value)
	case int64:
		return value
	case float64:
		return int64(value)
	case json.Number:
		result, _ := value.Int64()
		return result
	default:
		return 0
	}
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func nonNilCapabilityRefs(values []CapabilityRef) []CapabilityRef {
	if values == nil {
		return []CapabilityRef{}
	}
	return values
}

func sortedQueueCourseIDs(values map[ID]LessonQueue) []ID {
	ids := make([]ID, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sortIDs(ids)
	return ids
}

func sortedNoteIDs(values map[ID][]LearnerNote) []ID {
	ids := make([]ID, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sortIDs(ids)
	return ids
}

func sortedIDSet(values map[ID]bool) []ID {
	ids := make([]ID, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sortIDs(ids)
	return ids
}
