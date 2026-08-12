package arisstudy

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

func (s Store) PublishLearningStudy(study LearningStudy) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	variants, err := json.Marshal(study.Variants)
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO learning_studies(id, version, title, hypothesis,
		analysis_plan, primary_metric, variants_json, control_variant_id,
		treatment_variant_id, allocation_salt, minimum_sample_size,
		maximum_sample_size, noninferiority_margin, consent_required, starts_at,
		ends_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		study.ID, study.Version, study.Title, study.Hypothesis, study.AnalysisPlan,
		study.PrimaryMetric, string(variants), study.ControlVariantID,
		study.TreatmentVariantID, study.AllocationSalt, study.MinimumSampleSize,
		study.MaximumSampleSize, study.NoninferiorityMargin, boolInt(study.ConsentRequired),
		formatSQLTime(study.StartsAt), formatSQLTime(study.EndsAt), formatSQLTime(study.CreatedAt))
	if err != nil {
		return fmt.Errorf("publish immutable learning study %q@%s: %w", study.ID, study.Version, err)
	}
	return nil
}

func (s Store) LearningOutcomeWindow(learnerID ID, from, to time.Time) (LearningOutcomeWindow, error) {
	db, err := s.database()
	if err != nil {
		return LearningOutcomeWindow{}, err
	}
	if learnerID == "" || from.IsZero() || !to.After(from) {
		return LearningOutcomeWindow{}, errors.New("learning outcome window requires a learner and increasing time bounds")
	}
	fromText, toText := formatSQLTime(from), formatSQLTime(to)
	var window LearningOutcomeWindow
	if err := db.QueryRow(`SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN eligible = 1 THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN novelty = 'transfer' AND independent = 1
			AND retrieval_delay_hours >= 24 THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN novelty = 'transfer' AND independent = 1
			AND retrieval_delay_hours >= 24 AND eligible = 1
			AND outcome = 'satisfactory' THEN 1 ELSE 0 END), 0)
		FROM capability_observations WHERE learner_id = ? AND observed_at >= ? AND observed_at < ?`,
		learnerID, fromText, toText).Scan(&window.EvidenceObservations, &window.EligibleEvidence,
		&window.DelayedTransferAttempts, &window.DelayedTransferSuccesses); err != nil {
		return LearningOutcomeWindow{}, err
	}
	var problemDuration, workspaceDuration int64
	if err := db.QueryRow(`SELECT COALESCE(SUM(duration_ms), 0) FROM problem_attempts
		WHERE learner_id = ? AND created_at >= ? AND created_at < ?`, learnerID, fromText, toText).Scan(&problemDuration); err != nil {
		return LearningOutcomeWindow{}, err
	}
	if err := db.QueryRow(`SELECT COALESCE(SUM(submission.duration_ms), 0)
		FROM activity_stage_submissions submission
		JOIN activity_attempts attempt ON attempt.id = submission.attempt_id
		WHERE attempt.learner_id = ? AND submission.submitted_at >= ? AND submission.submitted_at < ?`,
		learnerID, fromText, toText).Scan(&workspaceDuration); err != nil {
		return LearningOutcomeWindow{}, err
	}
	window.LearningDurationMS = problemDuration + workspaceDuration
	return window, nil
}

func (s Store) LearningStudy(id ID, version string) (LearningStudy, error) {
	db, err := s.database()
	if err != nil {
		return LearningStudy{}, err
	}
	study, err := scanLearningStudy(db.QueryRow(`SELECT id, version, title, hypothesis,
		analysis_plan, primary_metric, variants_json, control_variant_id,
		treatment_variant_id, allocation_salt, minimum_sample_size,
		maximum_sample_size, noninferiority_margin, consent_required, starts_at,
		ends_at, created_at FROM learning_studies WHERE id = ? AND version = ?`, id, version))
	if errors.Is(err, sql.ErrNoRows) {
		return LearningStudy{}, fmt.Errorf("learning study %q@%s not found", id, version)
	}
	return study, err
}

func (s Store) LearningStudies() ([]LearningStudy, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, version, title, hypothesis, analysis_plan,
		primary_metric, variants_json, control_variant_id, treatment_variant_id,
		allocation_salt, minimum_sample_size, maximum_sample_size,
		noninferiority_margin, consent_required, starts_at, ends_at, created_at
		FROM learning_studies ORDER BY created_at, id, version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var studies []LearningStudy
	for rows.Next() {
		study, err := scanLearningStudy(rows)
		if err != nil {
			return nil, err
		}
		studies = append(studies, study)
	}
	return studies, rows.Err()
}

func scanLearningStudy(scanner editionScanner) (LearningStudy, error) {
	var study LearningStudy
	var variants, starts, ends, created string
	var consent int
	if err := scanner.Scan(&study.ID, &study.Version, &study.Title, &study.Hypothesis,
		&study.AnalysisPlan, &study.PrimaryMetric, &variants, &study.ControlVariantID,
		&study.TreatmentVariantID, &study.AllocationSalt, &study.MinimumSampleSize,
		&study.MaximumSampleSize, &study.NoninferiorityMargin, &consent, &starts,
		&ends, &created); err != nil {
		return LearningStudy{}, err
	}
	if err := unmarshalJSONColumn(variants, &study.Variants); err != nil {
		return LearningStudy{}, err
	}
	study.ConsentRequired = consent != 0
	var err error
	if study.StartsAt, err = parseSQLTime(starts); err != nil {
		return LearningStudy{}, err
	}
	if study.EndsAt, err = parseSQLTime(ends); err != nil {
		return LearningStudy{}, err
	}
	study.CreatedAt, err = parseSQLTime(created)
	return study, err
}

func projectStudyEvent(tx *storeTx, event Event) error {
	if event.Type == EventStudyWithdrawn {
		var payload StudyWithdrawnPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		result, err := tx.Exec(`UPDATE study_assignments SET withdrawn_at = ?
			WHERE study_id = ? AND study_version = ? AND learner_id = ? AND withdrawn_at = ''`,
			formatSQLTime(event.At), payload.StudyID, payload.StudyVersion, event.LearnerID)
		if err != nil {
			return err
		}
		return requireOneRow(result, "active study assignment", payload.StudyID)
	}
	var payload StudyAssignedPayload
	if err := decodePayload(event.Payload, &payload); err != nil {
		return err
	}
	assignment := payload.Assignment
	if assignment.LearnerID != event.LearnerID || assignment.StudyID == "" ||
		assignment.StudyVersion == "" || assignment.VariantID == "" || payload.MaximumSampleSize < 1 {
		return errors.New("invalid study assignment event")
	}
	var assigned int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM study_assignments
		WHERE study_id = ? AND study_version = ?`, assignment.StudyID, assignment.StudyVersion).Scan(&assigned); err != nil {
		return err
	}
	if assigned >= payload.MaximumSampleSize {
		return errors.New("study reached its preregistered maximum sample size")
	}
	_, err := tx.Exec(`INSERT INTO study_assignments(study_id, study_version,
		learner_id, variant_id, event_id, assigned_at) VALUES (?, ?, ?, ?, ?, ?)`,
		assignment.StudyID, assignment.StudyVersion, assignment.LearnerID,
		assignment.VariantID, event.ID, formatSQLTime(assignment.AssignedAt))
	return err
}

func (s Store) StudyAssignment(learnerID, studyID ID, version string) (StudyAssignment, error) {
	db, err := s.database()
	if err != nil {
		return StudyAssignment{}, err
	}
	assignment, err := scanStudyAssignment(db.QueryRow(`SELECT study_id, study_version,
		learner_id, variant_id, assigned_at, withdrawn_at FROM study_assignments
		WHERE learner_id = ? AND study_id = ? AND study_version = ?`, learnerID, studyID, version))
	if errors.Is(err, sql.ErrNoRows) {
		return StudyAssignment{}, fmt.Errorf("study assignment not found")
	}
	return assignment, err
}

func (s Store) StudyAssignments(learnerID ID) ([]StudyAssignment, error) {
	return s.queryStudyAssignments(`WHERE learner_id = ? ORDER BY assigned_at, study_id, study_version`, learnerID)
}

func (s Store) AssignmentsForStudy(studyID ID, version string) ([]StudyAssignment, error) {
	return s.queryStudyAssignments(`WHERE study_id = ? AND study_version = ? ORDER BY assigned_at, learner_id`, studyID, version)
}

func (s Store) queryStudyAssignments(clause string, arguments ...any) ([]StudyAssignment, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT study_id, study_version, learner_id, variant_id,
		assigned_at, withdrawn_at FROM study_assignments `+clause, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var assignments []StudyAssignment
	for rows.Next() {
		assignment, err := scanStudyAssignment(rows)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	return assignments, rows.Err()
}

func scanStudyAssignment(scanner editionScanner) (StudyAssignment, error) {
	var assignment StudyAssignment
	var assigned, withdrawn string
	if err := scanner.Scan(&assignment.StudyID, &assignment.StudyVersion,
		&assignment.LearnerID, &assignment.VariantID, &assigned, &withdrawn); err != nil {
		return StudyAssignment{}, err
	}
	var err error
	assignment.AssignedAt, err = parseSQLTime(assigned)
	if err == nil && withdrawn != "" {
		assignment.WithdrawnAt, err = parseSQLTime(withdrawn)
	}
	return assignment, err
}
