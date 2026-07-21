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
			evaluator_model, evaluator_effort, skill_json, max_rounds, max_attempts,
			trigger, requested_by, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, job.ID, job.Target.CourseID, job.Target.ReleaseID, job.Target.CapabilityID,
		job.Partition, job.RequestedCount, job.ApprovedCount, job.Model, job.Effort,
		job.ReviewModel, job.ReviewEffort, job.EvaluatorModel, job.EvaluatorEffort,
		string(skill), job.MaxRounds, job.MaxAttempts, job.Trigger, job.RequestedBy,
		job.Status, formatSQLTime(job.CreatedAt))
	if insertErr == nil {
		stored, loadErr := s.FreshItemJob(job.ID)
		return stored, true, loadErr
	}
	existing, queryErr := scanFreshItemJob(db.QueryRow(`
		SELECT `+freshItemJobColumns+` FROM fresh_item_jobs
		WHERE course_id = ? AND release_id = ? AND capability_id = ? AND partition = ?
			AND status IN ('queued', 'running')
		ORDER BY created_at, id LIMIT 1
	`, job.Target.CourseID, job.Target.ReleaseID, job.Target.CapabilityID, job.Partition))
	if queryErr == nil {
		return existing, false, nil
	}
	return FreshItemJob{}, false, fmt.Errorf("enqueue fresh-item job: %w", insertErr)
}

const freshItemJobColumns = `
	id, course_id, release_id, capability_id, partition, requested_count,
	approved_count, model, effort, review_model, review_effort, evaluator_model,
	evaluator_effort, skill_json, max_rounds, max_attempts, trigger, requested_by,
	status, worker_id, attempt_count, report_json, error, created_at, started_at,
	completed_at, available_at, lease_expires_at`

func (s Store) FreshItemJob(id ID) (FreshItemJob, error) {
	if id == "" {
		return FreshItemJob{}, errors.New("fresh-item job id is required")
	}
	db, err := s.database()
	if err != nil {
		return FreshItemJob{}, err
	}
	job, err := scanFreshItemJob(db.QueryRow(`SELECT `+freshItemJobColumns+` FROM fresh_item_jobs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return FreshItemJob{}, fmt.Errorf("fresh-item job %q not found", id)
	}
	return job, err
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
	query := `SELECT ` + freshItemJobColumns + ` FROM fresh_item_jobs WHERE 1 = 1`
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
		job, scanErr := scanFreshItemJob(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func scanFreshItemJob(scanner editionScanner) (FreshItemJob, error) {
	var job FreshItemJob
	var skillJSON, reportJSON, created, started, completed, available, leaseExpires string
	err := scanner.Scan(
		&job.ID, &job.Target.CourseID, &job.Target.ReleaseID, &job.Target.CapabilityID,
		&job.Partition, &job.RequestedCount, &job.ApprovedCount, &job.Model, &job.Effort,
		&job.ReviewModel, &job.ReviewEffort, &job.EvaluatorModel, &job.EvaluatorEffort,
		&skillJSON, &job.MaxRounds, &job.MaxAttempts, &job.Trigger, &job.RequestedBy,
		&job.Status, &job.WorkerID, &job.AttemptCount, &reportJSON, &job.Error,
		&created, &started, &completed, &available, &leaseExpires,
	)
	if err != nil {
		return FreshItemJob{}, err
	}
	if err := json.Unmarshal([]byte(skillJSON), &job.Skill); err != nil {
		return FreshItemJob{}, fmt.Errorf("decode fresh-item job %q skill: %w", job.ID, err)
	}
	job.SkillName = job.Skill.Name
	job.SkillPath = job.Skill.Path
	job.SkillSHA256 = job.Skill.SHA256
	if strings.TrimSpace(reportJSON) != "" && reportJSON != "null" {
		var report FreshItemGenerationReport
		if err := json.Unmarshal([]byte(reportJSON), &report); err != nil {
			return FreshItemJob{}, fmt.Errorf("decode fresh-item job %q report: %w", job.ID, err)
		}
		job.Report = &report
	}
	job.CreatedAt, err = parseSQLTime(created)
	if err == nil && started != "" {
		job.StartedAt, err = parseSQLTime(started)
	}
	if err == nil && completed != "" {
		job.CompletedAt, err = parseSQLTime(completed)
	}
	if err == nil && available != "" {
		job.AvailableAt, err = parseSQLTime(available)
	}
	if err == nil && leaseExpires != "" {
		job.LeaseExpiresAt, err = parseSQLTime(leaseExpires)
	}
	if err != nil {
		return FreshItemJob{}, fmt.Errorf("decode fresh-item job %q timestamp: %w", job.ID, err)
	}
	if err := validateFreshItemJob(job); err != nil {
		return FreshItemJob{}, fmt.Errorf("stored fresh-item job %q is invalid: %w", job.ID, err)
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
	var id ID
	err = tx.QueryRow(`SELECT id FROM fresh_item_jobs WHERE
		((status = 'queued' AND (available_at = '' OR available_at <= ?)) OR
		(status = 'running' AND lease_expires_at <> '' AND lease_expires_at <= ?))
		AND attempt_count < max_attempts
		ORDER BY CASE status WHEN 'running' THEN 0 ELSE 1 END, created_at, id LIMIT 1`, atText, atText).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		if commitErr := tx.Commit(); commitErr != nil {
			return FreshItemJob{}, false, commitErr
		}
		return FreshItemJob{}, false, nil
	}
	if err != nil {
		return FreshItemJob{}, false, err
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
	if err := tx.Commit(); err != nil {
		return FreshItemJob{}, false, err
	}
	job, err := s.FreshItemJob(id)
	return job, err == nil, err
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
