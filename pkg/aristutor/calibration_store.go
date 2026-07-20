package aristutor

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

func (s Store) PublishCalibrationCase(calibration AssessmentCalibrationCase) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	artifact, _ := json.Marshal(calibration.Artifact)
	rubric, _ := json.Marshal(calibration.Rubric)
	expectations, _ := json.Marshal(calibration.Expectations)
	_, err = db.Exec(`INSERT INTO assessment_calibration_cases(id, title, activity_id,
		activity_version, activity_kind, artifact_json, source_packet_id, rubric_json,
		expectations_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		calibration.ID, calibration.Title, calibration.ActivityID, calibration.ActivityVersion,
		calibration.ActivityKind, string(artifact), calibration.SourcePacketID, string(rubric),
		string(expectations), formatSQLTime(calibration.CreatedAt))
	if err != nil {
		return fmt.Errorf("publish immutable calibration case %q: %w", calibration.ID, err)
	}
	return nil
}

func (s Store) CalibrationCase(id ID) (AssessmentCalibrationCase, error) {
	db, err := s.database()
	if err != nil {
		return AssessmentCalibrationCase{}, err
	}
	calibration, err := scanCalibrationCase(db.QueryRow(`SELECT id, title, activity_id,
		activity_version, activity_kind, artifact_json, source_packet_id, rubric_json,
		expectations_json, created_at FROM assessment_calibration_cases WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return AssessmentCalibrationCase{}, fmt.Errorf("calibration case %q not found", id)
	}
	return calibration, err
}

func (s Store) CalibrationCases() ([]AssessmentCalibrationCase, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, title, activity_id, activity_version, activity_kind,
		artifact_json, source_packet_id, rubric_json, expectations_json, created_at
		FROM assessment_calibration_cases ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []AssessmentCalibrationCase
	for rows.Next() {
		calibration, err := scanCalibrationCase(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, calibration)
	}
	return result, rows.Err()
}

func scanCalibrationCase(scanner editionScanner) (AssessmentCalibrationCase, error) {
	var calibration AssessmentCalibrationCase
	var artifact, rubric, expectations, created string
	err := scanner.Scan(&calibration.ID, &calibration.Title, &calibration.ActivityID,
		&calibration.ActivityVersion, &calibration.ActivityKind, &artifact,
		&calibration.SourcePacketID, &rubric, &expectations, &created)
	if err != nil {
		return AssessmentCalibrationCase{}, err
	}
	for _, value := range []struct {
		data   string
		target any
	}{{artifact, &calibration.Artifact}, {rubric, &calibration.Rubric}, {expectations, &calibration.Expectations}} {
		if err := unmarshalJSONColumn(value.data, value.target); err != nil {
			return AssessmentCalibrationCase{}, err
		}
	}
	calibration.CreatedAt, err = parseSQLTime(created)
	return calibration, err
}

func (s Store) RecordCalibrationRun(run AssessmentCalibrationRun) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	result, _ := json.Marshal(run.Result)
	_, err = db.Exec(`INSERT INTO assessment_calibration_runs(id, case_id, assessor,
		result_json, mean_absolute_error, passed, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.CaseID, run.Assessor, string(result), run.MeanAbsoluteError,
		boolInt(run.Passed), formatSQLTime(run.CreatedAt))
	return err
}

func (s Store) CalibrationRuns(assessor string) ([]AssessmentCalibrationRun, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	query := `SELECT id, case_id, assessor, result_json, mean_absolute_error, passed,
		created_at FROM assessment_calibration_runs`
	var rows *sql.Rows
	if assessor == "" {
		rows, err = db.Query(query + ` ORDER BY created_at, id`)
	} else {
		rows, err = db.Query(query+` WHERE assessor = ? ORDER BY created_at, id`, assessor)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []AssessmentCalibrationRun
	for rows.Next() {
		var run AssessmentCalibrationRun
		var result, created string
		var passed int
		if err := rows.Scan(&run.ID, &run.CaseID, &run.Assessor, &result,
			&run.MeanAbsoluteError, &passed, &created); err != nil {
			return nil, err
		}
		if err := unmarshalJSONColumn(result, &run.Result); err != nil {
			return nil, err
		}
		run.Passed = passed != 0
		run.CreatedAt, err = parseSQLTime(created)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}
