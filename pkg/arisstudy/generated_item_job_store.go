package arisstudy

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (s Store) EnqueueFreshItemJob(job FreshItemJob) (FreshItemJob, bool, error) {
	if err := validateFreshItemJob(job); err != nil {
		return FreshItemJob{}, false, err
	}
	db, err := s.database()
	if err != nil {
		return FreshItemJob{}, false, err
	}
	skill, err := json.Marshal(job.Skill)
	if err != nil {
		return FreshItemJob{}, false, err
	}
	_, insertErr := db.Exec(`
		INSERT INTO fresh_item_jobs(
			id, course_id, release_id, capability_id, partition, requested_count,
			approved_count, model, effort, review_model, review_effort,
			evaluator_model, evaluator_effort, skill_json, skill_name, skill_path,
			skill_sha256, max_rounds, max_attempts,
			trigger, requested_by, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, job.ID, job.Target.CourseID, job.Target.ReleaseID, job.Target.CapabilityID,
		job.Partition, job.RequestedCount, job.ApprovedCount, job.Model, job.Effort,
		job.ReviewModel, job.ReviewEffort, job.EvaluatorModel, job.EvaluatorEffort,
		string(skill), job.Skill.Name, job.Skill.Path, job.Skill.SHA256,
		job.MaxRounds, job.MaxAttempts, job.Trigger, job.RequestedBy,
		job.Status, formatSQLTime(job.CreatedAt))
	if insertErr == nil {
		stored, loadErr := s.FreshItemJob(job.ID)
		return stored, true, loadErr
	}
	existing, queryErr := scanFreshItemJobSummary(db.QueryRow(`
		SELECT `+freshItemJobSummaryColumns+` FROM fresh_item_jobs
		WHERE course_id = ? AND release_id = ? AND capability_id = ? AND partition = ?
			AND status IN ('queued', 'running')
		ORDER BY created_at, id LIMIT 1
	`, job.Target.CourseID, job.Target.ReleaseID, job.Target.CapabilityID, job.Partition))
	if queryErr == nil {
		return existing, false, nil
	}
	return FreshItemJob{}, false, fmt.Errorf("enqueue fresh-item job: %w", insertErr)
}

const freshItemJobSummaryColumns = `
	id, course_id, release_id, capability_id, partition, requested_count,
	approved_count, model, effort, review_model, review_effort, evaluator_model,
	evaluator_effort, skill_name, skill_path, skill_sha256, max_rounds, max_attempts, trigger, requested_by,
	status, worker_id, attempt_count, report_json, error, created_at, started_at,
	completed_at, available_at, lease_expires_at`

const freshItemJobExecutionColumns = freshItemJobSummaryColumns + `, skill_json`

func (s Store) FreshItemJob(id ID) (FreshItemJob, error) {
	if id == "" {
		return FreshItemJob{}, errors.New("fresh-item job id is required")
	}
	db, err := s.database()
	if err != nil {
		return FreshItemJob{}, err
	}
	job, err := scanFreshItemJobSummary(db.QueryRow(`SELECT `+freshItemJobSummaryColumns+` FROM fresh_item_jobs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return FreshItemJob{}, fmt.Errorf("fresh-item job %q not found", id)
	}
	return job, err
}

func (s Store) freshItemJobForExecution(id ID) (FreshItemJob, error) {
	if id == "" {
		return FreshItemJob{}, errors.New("fresh-item job id is required")
	}
	db, err := s.database()
	if err != nil {
		return FreshItemJob{}, err
	}
	job, err := loadFreshItemJobForExecution(db, id)
	if errors.Is(err, sql.ErrNoRows) {
		return FreshItemJob{}, fmt.Errorf("fresh-item job %q not found", id)
	}
	return job, err
}

func loadFreshItemJobForExecution(reader sqlReader, id ID) (FreshItemJob, error) {
	return scanFreshItemJobExecution(reader.QueryRow(
		`SELECT `+freshItemJobExecutionColumns+` FROM fresh_item_jobs WHERE id = ?`, id,
	))
}

func (s Store) FreshItemJobs(filter FreshItemJobFilter) ([]FreshItemJob, error) {
	if filter.Status != "" {
		switch filter.Status {
		case FreshItemJobQueued, FreshItemJobRunning, FreshItemJobCompleted, FreshItemJobFailed:
		default:
			return nil, fmt.Errorf("invalid fresh-item job status %q", filter.Status)
		}
	}
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	query := `SELECT ` + freshItemJobSummaryColumns + ` FROM fresh_item_jobs WHERE 1 = 1`
	arguments := []any{}
	add := func(clause string, value any) {
		query += " AND " + clause
		arguments = append(arguments, value)
	}
	if filter.CourseID != "" {
		add("course_id = ?", filter.CourseID)
	}
	if filter.ReleaseID != "" {
		add("release_id = ?", filter.ReleaseID)
	}
	if filter.CapabilityID != "" {
		add("capability_id = ?", filter.CapabilityID)
	}
	if filter.Status != "" {
		add("status = ?", filter.Status)
	}
	query += " ORDER BY created_at DESC, id DESC"
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 100
	}
	query += " LIMIT ?"
	arguments = append(arguments, filter.Limit)
	rows, err := db.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []FreshItemJob{}
	for rows.Next() {
		job, scanErr := scanFreshItemJobSummary(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

type freshItemJobScan struct {
	job                                                  FreshItemJob
	reportJSON                                           string
	created, started, completed, available, leaseExpires string
}

func (row *freshItemJobScan) destinations() []any {
	return []any{
		&row.job.ID, &row.job.Target.CourseID, &row.job.Target.ReleaseID, &row.job.Target.CapabilityID,
		&row.job.Partition, &row.job.RequestedCount, &row.job.ApprovedCount, &row.job.Model, &row.job.Effort,
		&row.job.ReviewModel, &row.job.ReviewEffort, &row.job.EvaluatorModel, &row.job.EvaluatorEffort,
		&row.job.SkillName, &row.job.SkillPath, &row.job.SkillSHA256,
		&row.job.MaxRounds, &row.job.MaxAttempts, &row.job.Trigger, &row.job.RequestedBy,
		&row.job.Status, &row.job.WorkerID, &row.job.AttemptCount, &row.reportJSON, &row.job.Error,
		&row.created, &row.started, &row.completed, &row.available, &row.leaseExpires,
	}
}

func scanFreshItemJobSummary(scanner editionScanner) (FreshItemJob, error) {
	var row freshItemJobScan
	if err := scanner.Scan(row.destinations()...); err != nil {
		return FreshItemJob{}, err
	}
	return row.decode(false)
}

func scanFreshItemJobExecution(scanner editionScanner) (FreshItemJob, error) {
	var row freshItemJobScan
	var skillJSON string
	destinations := append(row.destinations(), &skillJSON)
	if err := scanner.Scan(destinations...); err != nil {
		return FreshItemJob{}, err
	}
	job, err := row.decode(true)
	if err != nil {
		return FreshItemJob{}, err
	}
	if err := json.Unmarshal([]byte(skillJSON), &job.Skill); err != nil {
		return FreshItemJob{}, fmt.Errorf("decode fresh-item job %q skill: %w", job.ID, err)
	}
	if job.SkillName != job.Skill.Name || job.SkillPath != job.Skill.Path || job.SkillSHA256 != job.Skill.SHA256 {
		return FreshItemJob{}, fmt.Errorf("stored fresh-item job %q skill provenance does not match its snapshot", job.ID)
	}
	if err := validateFreshItemJob(job); err != nil {
		return FreshItemJob{}, fmt.Errorf("stored fresh-item job %q is invalid: %w", job.ID, err)
	}
	return job, nil
}

func (row freshItemJobScan) decode(strict bool) (FreshItemJob, error) {
	job := row.job
	readError := func(message string, err error) error {
		wrapped := fmt.Errorf("decode fresh-item job %q %s: %w", job.ID, message, err)
		if strict {
			return wrapped
		}
		if job.Error == "" {
			job.Error = wrapped.Error()
		} else {
			job.Error += "; " + wrapped.Error()
		}
		return nil
	}
	if strings.TrimSpace(row.reportJSON) != "" && row.reportJSON != "null" {
		var report FreshItemGenerationReport
		if err := json.Unmarshal([]byte(row.reportJSON), &report); err != nil {
			if decodeErr := readError("report", err); decodeErr != nil {
				return FreshItemJob{}, decodeErr
			}
		} else {
			job.Report = &report
		}
	}
	timestamps := []struct {
		name string
		raw  string
		to   *time.Time
	}{
		{"creation timestamp", row.created, &job.CreatedAt},
		{"start timestamp", row.started, &job.StartedAt},
		{"completion timestamp", row.completed, &job.CompletedAt},
		{"availability timestamp", row.available, &job.AvailableAt},
		{"lease timestamp", row.leaseExpires, &job.LeaseExpiresAt},
	}
	for _, timestamp := range timestamps {
		if timestamp.raw == "" {
			continue
		}
		parsed, err := parseSQLTime(timestamp.raw)
		if err != nil {
			if decodeErr := readError(timestamp.name, err); decodeErr != nil {
				return FreshItemJob{}, decodeErr
			}
			continue
		}
		*timestamp.to = parsed
	}
	return job, nil
}

func (s Store) ClaimNextFreshItemJob(workerID string, at time.Time, lease time.Duration) (FreshItemJob, bool, error) {
	workerID = strings.TrimSpace(workerID)
	if workerID == "" || at.IsZero() || lease <= 0 {
		return FreshItemJob{}, false, errors.New("fresh-item claim requires worker, time, and positive lease")
	}
	db, err := s.database()
	if err != nil {
		return FreshItemJob{}, false, err
	}
	tx, err := db.Begin()
	if err != nil {
		return FreshItemJob{}, false, err
	}
	defer tx.Rollback()
	atText := formatSQLTime(at)
	if _, err := tx.Exec(`UPDATE fresh_item_jobs SET status = 'failed',
		error = 'worker lease expired after the maximum number of attempts',
		completed_at = ?, lease_expires_at = '' WHERE status = 'running'
		AND lease_expires_at <> '' AND lease_expires_at <= ?
		AND attempt_count >= max_attempts`, atText, atText); err != nil {
		return FreshItemJob{}, false, err
	}
	for {
		var id ID
		claimQuery := `SELECT id FROM fresh_item_jobs WHERE
			((status = 'queued' AND (available_at = '' OR available_at <= ?)) OR
			(status = 'running' AND lease_expires_at <> '' AND lease_expires_at <= ?))
			AND attempt_count < max_attempts
			ORDER BY CASE status WHEN 'running' THEN 0 ELSE 1 END, created_at, id LIMIT 1`
		if tx.dialect == dialectPostgres {
			claimQuery += ` FOR UPDATE SKIP LOCKED`
		}
		err = tx.QueryRow(claimQuery, atText, atText).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			if commitErr := tx.Commit(); commitErr != nil {
				return FreshItemJob{}, false, commitErr
			}
			return FreshItemJob{}, false, nil
		}
		if err != nil {
			return FreshItemJob{}, false, err
		}
		job, loadErr := loadFreshItemJobForExecution(tx, id)
		if loadErr != nil {
			message := "invalid persisted fresh-item job: " + loadErr.Error()
			if _, err := tx.Exec(`UPDATE fresh_item_jobs SET status = 'failed', worker_id = '',
				attempt_count = max_attempts, error = ?, completed_at = ?, available_at = '',
				lease_expires_at = '' WHERE id = ?`, message, atText, id); err != nil {
				return FreshItemJob{}, false, err
			}
			continue
		}
		result, err := tx.Exec(`UPDATE fresh_item_jobs SET status = 'running', worker_id = ?,
			started_at = CASE WHEN started_at = '' THEN ? ELSE started_at END,
			lease_expires_at = ?, available_at = '', attempt_count = attempt_count + 1,
			error = '' WHERE id = ? AND (
				(status = 'queued' AND (available_at = '' OR available_at <= ?)) OR
				(status = 'running' AND lease_expires_at <> '' AND lease_expires_at <= ?)
			) AND attempt_count < max_attempts`, workerID, atText, formatSQLTime(at.Add(lease)), id, atText, atText)
		if err != nil {
			return FreshItemJob{}, false, err
		}
		if err := requireOneRow(result, "claimable fresh-item job", id); err != nil {
			return FreshItemJob{}, false, err
		}
		job.Status = FreshItemJobRunning
		job.WorkerID = workerID
		job.AttemptCount++
		if job.StartedAt.IsZero() {
			job.StartedAt = at
		}
		job.LeaseExpiresAt = at.Add(lease)
		job.AvailableAt = time.Time{}
		job.Error = ""
		if err := tx.Commit(); err != nil {
			return FreshItemJob{}, false, err
		}
		return job, true, nil
	}
}

func (s Store) RetryFreshItemJob(id ID, workerID string, attemptCount, approvedCount int, report *FreshItemGenerationReport, message string, availableAt time.Time) error {
	reportJSON, err := json.Marshal(report)
	if err != nil {
		return err
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	result, err := db.Exec(`UPDATE fresh_item_jobs SET status = 'queued', worker_id = '',
		approved_count = ?, report_json = ?, error = ?, available_at = ?,
		lease_expires_at = '' WHERE id = ? AND status = 'running' AND worker_id = ?
		AND attempt_count = ?`, approvedCount, string(reportJSON), strings.TrimSpace(message),
		formatSQLTime(availableAt), id, workerID, attemptCount)
	if err != nil {
		return err
	}
	return requireOneRow(result, "running fresh-item job", id)
}

func (s Store) CompleteFreshItemJob(id ID, workerID string, attemptCount, approvedCount int, report *FreshItemGenerationReport, at time.Time) error {
	reportJSON, err := json.Marshal(report)
	if err != nil {
		return err
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	result, err := db.Exec(`UPDATE fresh_item_jobs SET status = 'completed',
		approved_count = ?, report_json = ?, error = '', completed_at = ?,
		lease_expires_at = '' WHERE id = ? AND status = 'running' AND worker_id = ?
		AND attempt_count = ?`, approvedCount, string(reportJSON), formatSQLTime(at),
		id, workerID, attemptCount)
	if err != nil {
		return err
	}
	return requireOneRow(result, "running fresh-item job", id)
}

func (s Store) FailFreshItemJob(id ID, workerID string, attemptCount, approvedCount int, report *FreshItemGenerationReport, message string, at time.Time) error {
	reportJSON, err := json.Marshal(report)
	if err != nil {
		return err
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	result, err := db.Exec(`UPDATE fresh_item_jobs SET status = 'failed',
		approved_count = ?, report_json = ?, error = ?, completed_at = ?,
		lease_expires_at = '' WHERE id = ? AND status = 'running' AND worker_id = ?
		AND attempt_count = ?`, approvedCount, string(reportJSON), strings.TrimSpace(message),
		formatSQLTime(at), id, workerID, attemptCount)
	if err != nil {
		return err
	}
	return requireOneRow(result, "running fresh-item job", id)
}

func validateFreshItemJob(job FreshItemJob) error {
	if job.ID == "" {
		return errors.New("fresh-item job id is required")
	}
	if err := validateCapabilityRef(job.Target); err != nil {
		return err
	}
	if job.Partition != GeneratedPartitionAcquisition && job.Partition != GeneratedPartitionReview {
		return errors.New("fresh-item job partition is invalid")
	}
	if job.RequestedCount < 1 || job.RequestedCount > 20 || job.ApprovedCount < 0 || job.ApprovedCount > job.RequestedCount {
		return errors.New("fresh-item job counts are invalid")
	}
	if strings.TrimSpace(job.Model) == "" || strings.TrimSpace(job.Effort) == "" || strings.TrimSpace(job.ReviewModel) == "" || strings.TrimSpace(job.ReviewEffort) == "" || strings.TrimSpace(job.EvaluatorModel) == "" || strings.TrimSpace(job.EvaluatorEffort) == "" {
		return errors.New("fresh-item job model configuration is incomplete")
	}
	if err := validateGenerationSkill(job.Skill); err != nil {
		return fmt.Errorf("fresh-item job skill snapshot: %w", err)
	}
	if (job.SkillName != "" && job.SkillName != job.Skill.Name) || (job.SkillPath != "" && job.SkillPath != job.Skill.Path) || (job.SkillSHA256 != "" && job.SkillSHA256 != job.Skill.SHA256) {
		return errors.New("fresh-item job public skill provenance is inconsistent")
	}
	if job.MaxRounds < 1 || job.MaxRounds > 10 || job.MaxAttempts < 1 || job.MaxAttempts > 10 || job.AttemptCount < 0 || job.AttemptCount > job.MaxAttempts {
		return errors.New("fresh-item job retry configuration is invalid")
	}
	switch job.Trigger {
	case FreshItemTriggerRuntime, FreshItemTriggerTutor, FreshItemTriggerAdmin:
	default:
		return errors.New("fresh-item job trigger is invalid")
	}
	if job.CreatedAt.IsZero() {
		return errors.New("fresh-item job creation time is required")
	}
	switch job.Status {
	case FreshItemJobQueued:
		if job.WorkerID != "" || !job.LeaseExpiresAt.IsZero() || !job.CompletedAt.IsZero() {
			return errors.New("queued fresh-item job has running or terminal state")
		}
	case FreshItemJobRunning:
		if strings.TrimSpace(job.WorkerID) == "" || job.StartedAt.IsZero() || job.LeaseExpiresAt.IsZero() || job.AttemptCount < 1 || !job.CompletedAt.IsZero() {
			return errors.New("running fresh-item job has invalid lease state")
		}
	case FreshItemJobCompleted:
		if job.CompletedAt.IsZero() || job.CompletedAt.Before(job.CreatedAt) || job.ApprovedCount < job.RequestedCount {
			return errors.New("completed fresh-item job did not satisfy its request")
		}
	case FreshItemJobFailed:
		if job.CompletedAt.IsZero() || strings.TrimSpace(job.Error) == "" || job.AttemptCount < job.MaxAttempts {
			return errors.New("failed fresh-item job has invalid terminal state")
		}
	default:
		return errors.New("fresh-item job status is invalid")
	}
	return nil
}
