package arisstudy

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

const readingGuideColumns = `id, version, title, description, work_id, edition_id,
	activity_id, activity_version, source_packet_id, course_id, release_id, node_id,
	capability_targets_json, prerequisite_capabilities_json, themes_json, difficulty,
	steps_json, rubric_json, created_at`

// PublishReadingGuide commits the authored guide and generated activity as one
// immutable unit. A learner can therefore never see an activity whose reading
// boundaries or rights-cleared edition cannot be resolved.
func (s Store) PublishReadingGuide(guide ReadingGuide, definition ActivityDefinition) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := insertActivityDefinition(tx, definition); err != nil {
		return err
	}
	targets, _ := json.Marshal(guide.CapabilityTargets)
	prerequisites, _ := json.Marshal(guide.PrerequisiteCapabilities)
	themes, _ := json.Marshal(guide.Themes)
	steps, _ := json.Marshal(guide.Steps)
	rubric, _ := json.Marshal(guide.Rubric)
	_, err = tx.Exec(`INSERT INTO reading_guides(`+readingGuideColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		guide.ID, guide.Version, guide.Title, guide.Description, guide.WorkID, guide.EditionID,
		guide.ActivityID, guide.ActivityVersion, guide.SourcePacketID, guide.CourseID,
		guide.ReleaseID, guide.NodeID, string(targets), string(prerequisites), string(themes),
		guide.Difficulty, string(steps), string(rubric), formatSQLTime(guide.CreatedAt))
	if err != nil {
		return fmt.Errorf("publish immutable reading guide %q@%s: %w", guide.ID, guide.Version, err)
	}
	return tx.Commit()
}

func (s Store) ReadingGuide(id ID, version string) (ReadingGuide, error) {
	db, err := s.database()
	if err != nil {
		return ReadingGuide{}, err
	}
	query := `SELECT ` + readingGuideColumns + ` FROM reading_guides WHERE id = ?`
	args := []any{id}
	if version == "" {
		query += ` ORDER BY created_at DESC, version DESC LIMIT 1`
	} else {
		query += ` AND version = ?`
		args = append(args, version)
	}
	guide, err := scanReadingGuide(db.QueryRow(query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return ReadingGuide{}, fmt.Errorf("reading guide %q@%s not found", id, version)
	}
	return guide, err
}

func (s Store) ReadingGuideByActivity(id ID, version string) (ReadingGuide, error) {
	db, err := s.database()
	if err != nil {
		return ReadingGuide{}, err
	}
	query := `SELECT ` + readingGuideColumns + ` FROM reading_guides WHERE activity_id = ?`
	args := []any{id}
	if version == "" {
		query += ` ORDER BY created_at DESC, activity_version DESC LIMIT 1`
	} else {
		query += ` AND activity_version = ?`
		args = append(args, version)
	}
	guide, err := scanReadingGuide(db.QueryRow(query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return ReadingGuide{}, fmt.Errorf("reading activity %q@%s has no guide", id, version)
	}
	return guide, err
}

func (s Store) ReadingGuides() ([]ReadingGuide, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT ` + readingGuideColumns + ` FROM reading_guides ORDER BY title, id, version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var guides []ReadingGuide
	for rows.Next() {
		guide, scanErr := scanReadingGuide(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		guides = append(guides, guide)
	}
	return guides, rows.Err()
}

func scanReadingGuide(scanner editionScanner) (ReadingGuide, error) {
	var guide ReadingGuide
	var targets, prerequisites, themes, steps, rubric, created string
	err := scanner.Scan(&guide.ID, &guide.Version, &guide.Title, &guide.Description,
		&guide.WorkID, &guide.EditionID, &guide.ActivityID, &guide.ActivityVersion,
		&guide.SourcePacketID, &guide.CourseID, &guide.ReleaseID, &guide.NodeID,
		&targets, &prerequisites, &themes, &guide.Difficulty, &steps, &rubric, &created)
	if err != nil {
		return ReadingGuide{}, err
	}
	for _, value := range []struct {
		data   string
		target any
	}{
		{targets, &guide.CapabilityTargets},
		{prerequisites, &guide.PrerequisiteCapabilities},
		{themes, &guide.Themes},
		{steps, &guide.Steps},
		{rubric, &guide.Rubric},
	} {
		if err := unmarshalJSONColumn(value.data, value.target); err != nil {
			return ReadingGuide{}, err
		}
	}
	guide.CreatedAt, err = parseSQLTime(created)
	return guide, err
}

func (s Store) ReadingAnnotations(learnerID, attemptID ID) ([]ReadingAnnotation, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, learner_id, attempt_id, step_id, edition_id,
		segment_id, locator, start_offset, end_offset, quote_hash, kind, body, created_at
		FROM reading_annotations WHERE learner_id = ? AND attempt_id = ? ORDER BY created_at, id`,
		learnerID, attemptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var annotations []ReadingAnnotation
	for rows.Next() {
		var annotation ReadingAnnotation
		var created string
		if err := rows.Scan(&annotation.ID, &annotation.LearnerID, &annotation.AttemptID,
			&annotation.StepID, &annotation.EditionID, &annotation.SegmentID, &annotation.Locator,
			&annotation.StartOffset, &annotation.EndOffset, &annotation.QuoteHash,
			&annotation.Kind, &annotation.Body, &created); err != nil {
			return nil, err
		}
		annotation.CreatedAt, err = parseSQLTime(created)
		if err != nil {
			return nil, err
		}
		annotations = append(annotations, annotation)
	}
	return annotations, rows.Err()
}
