package arisstudy

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"
)

func (s Store) PublishWork(publication WorkPublication) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	subjects, _ := json.Marshal(publication.Work.Subjects)
	if _, err := tx.Exec(`INSERT INTO works(id, title, creator, kind, description, subjects_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, publication.Work.ID, publication.Work.Title,
		publication.Work.Creator, publication.Work.Kind, publication.Work.Description, string(subjects),
		formatSQLTime(publication.Work.CreatedAt)); err != nil {
		return fmt.Errorf("publish immutable work %q: %w", publication.Work.ID, err)
	}
	edition := publication.Edition
	if _, err := tx.Exec(`INSERT INTO editions(id, work_id, title, language, publication_label,
		rights_status, rights_note, source_url, content_hash, version, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, edition.ID, edition.WorkID, edition.Title,
		edition.Language, edition.PublicationLabel, edition.Rights, edition.RightsNote,
		edition.SourceURL, edition.ContentHash, edition.Version, formatSQLTime(edition.CreatedAt)); err != nil {
		return fmt.Errorf("publish immutable edition %q: %w", edition.ID, err)
	}
	for _, segment := range publication.Segments {
		if _, err := tx.Exec(`INSERT INTO segments(id, edition_id, parent_id, ordinal, title,
			stable_locator, body, spoiler_level, content_hash, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, segment.ID, segment.EditionID,
			segment.ParentID, segment.Ordinal, segment.Title, segment.StableLocator, segment.Body,
			segment.SpoilerLevel, segment.ContentHash, formatSQLTime(segment.CreatedAt)); err != nil {
			return fmt.Errorf("publish immutable segment %q: %w", segment.ID, err)
		}
	}
	return tx.Commit()
}

func (s Store) Works() ([]Work, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, title, creator, kind, description, subjects_json, created_at FROM works ORDER BY title, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var works []Work
	for rows.Next() {
		var work Work
		var subjects, created string
		if err := rows.Scan(&work.ID, &work.Title, &work.Creator, &work.Kind, &work.Description, &subjects, &created); err != nil {
			return nil, err
		}
		if err := unmarshalJSONColumn(subjects, &work.Subjects); err != nil {
			return nil, err
		}
		work.CreatedAt, err = parseSQLTime(created)
		if err != nil {
			return nil, err
		}
		works = append(works, work)
	}
	return works, rows.Err()
}

func (s Store) Work(id ID) (Work, error) {
	db, err := s.database()
	if err != nil {
		return Work{}, err
	}
	var work Work
	var subjects, created string
	err = db.QueryRow(`SELECT id, title, creator, kind, description, subjects_json, created_at FROM works WHERE id = ?`, id).
		Scan(&work.ID, &work.Title, &work.Creator, &work.Kind, &work.Description, &subjects, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Work{}, fmt.Errorf("work %q not found", id)
	}
	if err != nil {
		return Work{}, err
	}
	if err := unmarshalJSONColumn(subjects, &work.Subjects); err != nil {
		return Work{}, err
	}
	work.CreatedAt, err = parseSQLTime(created)
	return work, err
}

func (s Store) Editions(workID ID) ([]Edition, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	query := `SELECT id, work_id, title, language, publication_label, rights_status, rights_note,
		source_url, content_hash, version, created_at FROM editions`
	var rows *sql.Rows
	if workID == "" {
		rows, err = db.Query(query + ` ORDER BY created_at, id`)
	} else {
		rows, err = db.Query(query+` WHERE work_id = ? ORDER BY created_at, id`, workID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Edition
	for rows.Next() {
		edition, err := scanEdition(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, edition)
	}
	return result, rows.Err()
}

func (s Store) Edition(id ID) (Edition, error) {
	db, err := s.database()
	if err != nil {
		return Edition{}, err
	}
	edition, err := scanEdition(db.QueryRow(`SELECT id, work_id, title, language, publication_label,
		rights_status, rights_note, source_url, content_hash, version, created_at FROM editions WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Edition{}, fmt.Errorf("edition %q not found", id)
	}
	return edition, err
}

type editionScanner interface{ Scan(...any) error }

func scanEdition(scanner editionScanner) (Edition, error) {
	var edition Edition
	var created string
	err := scanner.Scan(&edition.ID, &edition.WorkID, &edition.Title, &edition.Language,
		&edition.PublicationLabel, &edition.Rights, &edition.RightsNote, &edition.SourceURL,
		&edition.ContentHash, &edition.Version, &created)
	if err != nil {
		return Edition{}, err
	}
	edition.CreatedAt, err = parseSQLTime(created)
	return edition, err
}

func (s Store) Segments(editionID ID) ([]Segment, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, edition_id, parent_id, ordinal, title, stable_locator,
		body, spoiler_level, content_hash, created_at FROM segments WHERE edition_id = ? ORDER BY ordinal, id`, editionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Segment
	for rows.Next() {
		segment, err := scanSegment(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, segment)
	}
	return result, rows.Err()
}

func (s Store) Segment(id ID) (Segment, error) {
	db, err := s.database()
	if err != nil {
		return Segment{}, err
	}
	segment, err := scanSegment(db.QueryRow(`SELECT id, edition_id, parent_id, ordinal, title,
		stable_locator, body, spoiler_level, content_hash, created_at FROM segments WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Segment{}, fmt.Errorf("segment %q not found", id)
	}
	return segment, err
}

func scanSegment(scanner editionScanner) (Segment, error) {
	var segment Segment
	var created string
	err := scanner.Scan(&segment.ID, &segment.EditionID, &segment.ParentID, &segment.Ordinal,
		&segment.Title, &segment.StableLocator, &segment.Body, &segment.SpoilerLevel,
		&segment.ContentHash, &created)
	if err != nil {
		return Segment{}, err
	}
	segment.CreatedAt, err = parseSQLTime(created)
	return segment, err
}

func (s Store) PublishSourcePacket(packet SourcePacket) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO source_packets(id, edition_id, title, version, instructions,
		citation_style, closed_book, fingerprint, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		packet.ID, packet.EditionID, packet.Title, packet.Version, packet.Instructions,
		packet.CitationStyle, boolInt(packet.ClosedBook), packet.Fingerprint, formatSQLTime(packet.CreatedAt)); err != nil {
		return fmt.Errorf("publish immutable source packet %q: %w", packet.ID, err)
	}
	position := 0
	for _, group := range []struct {
		visibility string
		ids        []ID
	}{{"allowed", packet.AllowedSegmentIDs}, {"withheld", packet.WithheldSegmentIDs}} {
		for _, segmentID := range group.ids {
			if _, err := tx.Exec(`INSERT INTO source_packet_segments(packet_id, segment_id, visibility, position)
				VALUES (?, ?, ?, ?)`, packet.ID, segmentID, group.visibility, position); err != nil {
				return err
			}
			position++
		}
	}
	return tx.Commit()
}

func (s Store) SourcePacket(id ID) (SourcePacket, error) {
	db, err := s.database()
	if err != nil {
		return SourcePacket{}, err
	}
	var packet SourcePacket
	var closed int
	var created string
	err = db.QueryRow(`SELECT id, edition_id, title, version, instructions, citation_style,
		closed_book, fingerprint, created_at FROM source_packets WHERE id = ?`, id).Scan(
		&packet.ID, &packet.EditionID, &packet.Title, &packet.Version, &packet.Instructions,
		&packet.CitationStyle, &closed, &packet.Fingerprint, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return SourcePacket{}, fmt.Errorf("source packet %q not found", id)
	}
	if err != nil {
		return SourcePacket{}, err
	}
	packet.ClosedBook = closed != 0
	packet.CreatedAt, err = parseSQLTime(created)
	if err != nil {
		return SourcePacket{}, err
	}
	rows, err := db.Query(`SELECT segment_id, visibility FROM source_packet_segments WHERE packet_id = ? ORDER BY position`, id)
	if err != nil {
		return SourcePacket{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var segmentID ID
		var visibility string
		if err := rows.Scan(&segmentID, &visibility); err != nil {
			return SourcePacket{}, err
		}
		if visibility == "allowed" {
			packet.AllowedSegmentIDs = append(packet.AllowedSegmentIDs, segmentID)
		} else {
			packet.WithheldSegmentIDs = append(packet.WithheldSegmentIDs, segmentID)
		}
	}
	return packet, rows.Err()
}

func (s Store) PublishActivityDefinition(definition ActivityDefinition) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	return insertActivityDefinition(db, definition)
}

type sqlExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func insertActivityDefinition(executor sqlExecutor, definition ActivityDefinition) error {
	targets, _ := json.Marshal(definition.CapabilityTargets)
	stages, _ := json.Marshal(definition.Stages)
	support, _ := json.Marshal(definition.Support)
	rubric, _ := json.Marshal(definition.Rubric)
	_, err := executor.Exec(`INSERT INTO activity_definitions(id, version, kind, title, instructions,
		course_id, release_id, node_id, capability_targets_json, stages_json, source_packet_id,
		support_policy_json, rubric_json, estimated_minutes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, definition.ID,
		definition.Version, definition.Kind, definition.Title, definition.Instructions,
		definition.CourseID, definition.ReleaseID, definition.NodeID, string(targets), string(stages),
		definition.SourcePacketID, string(support), string(rubric), definition.EstimatedMinutes,
		formatSQLTime(definition.CreatedAt))
	if err != nil {
		return fmt.Errorf("publish immutable activity %q@%s: %w", definition.ID, definition.Version, err)
	}
	return nil
}

func (s Store) ActivityDefinition(id ID, version string) (ActivityDefinition, error) {
	db, err := s.database()
	if err != nil {
		return ActivityDefinition{}, err
	}
	query := `SELECT id, version, kind, title, instructions, course_id, release_id, node_id,
		capability_targets_json, stages_json, source_packet_id, support_policy_json, rubric_json,
		estimated_minutes, created_at FROM activity_definitions WHERE id = ?`
	args := []any{id}
	if version != "" {
		query += ` AND version = ?`
		args = append(args, version)
	} else {
		query += ` ORDER BY created_at DESC LIMIT 1`
	}
	definition, err := scanActivityDefinition(db.QueryRow(query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return ActivityDefinition{}, fmt.Errorf("activity %q@%s not found", id, version)
	}
	return definition, err
}

func (s Store) ActivityDefinitions() ([]ActivityDefinition, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, version, kind, title, instructions, course_id, release_id,
		node_id, capability_targets_json, stages_json, source_packet_id, support_policy_json,
		rubric_json, estimated_minutes, created_at FROM activity_definitions ORDER BY created_at, id, version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []ActivityDefinition
	for rows.Next() {
		definition, err := scanActivityDefinition(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, definition)
	}
	return result, rows.Err()
}

func scanActivityDefinition(scanner editionScanner) (ActivityDefinition, error) {
	var definition ActivityDefinition
	var targets, stages, support, rubric, created string
	err := scanner.Scan(&definition.ID, &definition.Version, &definition.Kind, &definition.Title,
		&definition.Instructions, &definition.CourseID, &definition.ReleaseID, &definition.NodeID,
		&targets, &stages, &definition.SourcePacketID, &support, &rubric,
		&definition.EstimatedMinutes, &created)
	if err != nil {
		return ActivityDefinition{}, err
	}
	for _, value := range []struct {
		data   string
		target any
	}{{targets, &definition.CapabilityTargets}, {stages, &definition.Stages},
		{support, &definition.Support}, {rubric, &definition.Rubric}} {
		if err := unmarshalJSONColumn(value.data, value.target); err != nil {
			return ActivityDefinition{}, err
		}
	}
	definition.CreatedAt, err = parseSQLTime(created)
	return definition, err
}

func (s Store) ActivityAttempt(id ID) (ActivityAttempt, error) {
	db, err := s.database()
	if err != nil {
		return ActivityAttempt{}, err
	}
	attempt, err := scanActivityAttempt(db.QueryRow(`SELECT id, learner_id, activity_id,
		activity_version, definition_json, course_id, session_id, source_packet_id, status,
		current_stage_index, assistance_cost, started_at, completed_at FROM activity_attempts WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ActivityAttempt{}, fmt.Errorf("activity attempt %q not found", id)
	}
	return attempt, err
}

func (s Store) ActivityAttempts(learnerID ID) ([]ActivityAttempt, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, learner_id, activity_id, activity_version,
		definition_json, course_id, session_id, source_packet_id, status, current_stage_index,
		assistance_cost, started_at, completed_at FROM activity_attempts WHERE learner_id = ?
		ORDER BY started_at DESC, id`, learnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []ActivityAttempt
	for rows.Next() {
		attempt, err := scanActivityAttempt(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, attempt)
	}
	return result, rows.Err()
}

func scanActivityAttempt(scanner editionScanner) (ActivityAttempt, error) {
	var attempt ActivityAttempt
	var definition, started, completed string
	err := scanner.Scan(&attempt.ID, &attempt.LearnerID, &attempt.ActivityID,
		&attempt.ActivityVersion, &definition, &attempt.CourseID, &attempt.SessionID,
		&attempt.SourcePacketID, &attempt.Status, &attempt.CurrentStageIndex,
		&attempt.AssistanceCost, &started, &completed)
	if err != nil {
		return ActivityAttempt{}, err
	}
	if err := unmarshalJSONColumn(definition, &attempt.Definition); err != nil {
		return ActivityAttempt{}, err
	}
	attempt.StartedAt, err = parseSQLTime(started)
	if err != nil {
		return ActivityAttempt{}, err
	}
	if completed != "" {
		attempt.CompletedAt, err = parseSQLTime(completed)
	}
	return attempt, err
}

func (s Store) StageSubmissions(attemptID ID) ([]StageSubmission, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, attempt_id, stage_id, response, artifact_revision_id,
		dialogue_id, citations_json, assistance_cost, duration_ms, submitted_at FROM activity_stage_submissions
		WHERE attempt_id = ? ORDER BY submitted_at, id`, attemptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []StageSubmission
	for rows.Next() {
		var submission StageSubmission
		var at string
		var citationsJSON string
		if err := rows.Scan(&submission.ID, &submission.AttemptID, &submission.StageID,
			&submission.Response, &submission.ArtifactRevisionID, &submission.DialogueID,
			&citationsJSON, &submission.AssistanceCost, &submission.DurationMS, &at); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(citationsJSON), &submission.Citations); err != nil {
			return nil, fmt.Errorf("decode stage submission citations: %w", err)
		}
		submission.SubmittedAt, err = parseSQLTime(at)
		if err != nil {
			return nil, err
		}
		result = append(result, submission)
	}
	return result, rows.Err()
}

func (s Store) Artifact(id ID) (ArtifactWithRevisions, error) {
	db, err := s.database()
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	var result ArtifactWithRevisions
	var created string
	err = db.QueryRow(`SELECT id, learner_id, attempt_id, kind, title, current_revision_id,
		created_at FROM artifacts WHERE id = ?`, id).Scan(&result.Artifact.ID,
		&result.Artifact.LearnerID, &result.Artifact.AttemptID, &result.Artifact.Kind,
		&result.Artifact.Title, &result.Artifact.CurrentRevisionID, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return ArtifactWithRevisions{}, fmt.Errorf("artifact %q not found", id)
	}
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	result.Artifact.CreatedAt, err = parseSQLTime(created)
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	rows, err := db.Query(`SELECT id, artifact_id, parent_revision_id, stage_id, body,
		citations_json, content_hash, created_at FROM artifact_revisions WHERE artifact_id = ?
		ORDER BY created_at, id`, id)
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	defer rows.Close()
	for rows.Next() {
		revision, err := scanArtifactRevision(rows)
		if err != nil {
			return ArtifactWithRevisions{}, err
		}
		result.Revisions = append(result.Revisions, revision)
	}
	return result, rows.Err()
}

func (s Store) Artifacts(learnerID ID) ([]Artifact, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, learner_id, attempt_id, kind, title, current_revision_id,
		created_at FROM artifacts WHERE learner_id = ? ORDER BY created_at DESC, id`, learnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Artifact
	for rows.Next() {
		var artifact Artifact
		var created string
		if err := rows.Scan(&artifact.ID, &artifact.LearnerID, &artifact.AttemptID, &artifact.Kind,
			&artifact.Title, &artifact.CurrentRevisionID, &created); err != nil {
			return nil, err
		}
		artifact.CreatedAt, err = parseSQLTime(created)
		if err != nil {
			return nil, err
		}
		result = append(result, artifact)
	}
	return result, rows.Err()
}

func (s Store) ArtifactRevision(id ID) (ArtifactRevision, error) {
	db, err := s.database()
	if err != nil {
		return ArtifactRevision{}, err
	}
	revision, err := scanArtifactRevision(db.QueryRow(`SELECT id, artifact_id, parent_revision_id,
		stage_id, body, citations_json, content_hash, created_at FROM artifact_revisions WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ArtifactRevision{}, fmt.Errorf("artifact revision %q not found", id)
	}
	return revision, err
}

func scanArtifactRevision(scanner editionScanner) (ArtifactRevision, error) {
	var revision ArtifactRevision
	var citations, created string
	err := scanner.Scan(&revision.ID, &revision.ArtifactID, &revision.ParentRevisionID,
		&revision.StageID, &revision.Body, &citations, &revision.ContentHash, &created)
	if err != nil {
		return ArtifactRevision{}, err
	}
	if err := unmarshalJSONColumn(citations, &revision.Citations); err != nil {
		return ArtifactRevision{}, err
	}
	revision.CreatedAt, err = parseSQLTime(created)
	return revision, err
}

func (s Store) Dialogue(id ID) (DialogueSession, error) {
	db, err := s.database()
	if err != nil {
		return DialogueSession{}, err
	}
	var dialogue DialogueSession
	var created, closed string
	err = db.QueryRow(`SELECT id, learner_id, attempt_id, source_packet_id, mode, status,
		created_at, closed_at FROM dialogue_sessions WHERE id = ?`, id).Scan(&dialogue.ID,
		&dialogue.LearnerID, &dialogue.AttemptID, &dialogue.SourcePacketID, &dialogue.Mode,
		&dialogue.Status, &created, &closed)
	if errors.Is(err, sql.ErrNoRows) {
		return DialogueSession{}, fmt.Errorf("dialogue %q not found", id)
	}
	if err != nil {
		return DialogueSession{}, err
	}
	dialogue.CreatedAt, err = parseSQLTime(created)
	if err != nil {
		return DialogueSession{}, err
	}
	if closed != "" {
		dialogue.ClosedAt, err = parseSQLTime(closed)
		if err != nil {
			return DialogueSession{}, err
		}
	}
	rows, err := db.Query(`SELECT id, dialogue_id, role, content, citations_json, created_at
		FROM dialogue_turns WHERE dialogue_id = ? ORDER BY created_at, id`, id)
	if err != nil {
		return DialogueSession{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var turn DialogueTurn
		var citations, at string
		if err := rows.Scan(&turn.ID, &turn.DialogueID, &turn.Role, &turn.Content, &citations, &at); err != nil {
			return DialogueSession{}, err
		}
		if err := unmarshalJSONColumn(citations, &turn.Citations); err != nil {
			return DialogueSession{}, err
		}
		turn.CreatedAt, err = parseSQLTime(at)
		if err != nil {
			return DialogueSession{}, err
		}
		dialogue.Turns = append(dialogue.Turns, turn)
	}
	return dialogue, rows.Err()
}

func (s Store) AssessmentJob(id ID) (AssessmentJob, error) {
	db, err := s.database()
	if err != nil {
		return AssessmentJob{}, err
	}
	job, err := scanAssessmentJob(db.QueryRow(`SELECT id, learner_id, attempt_id,
		artifact_revision_id, stage_id, kind, rubric_json, status, worker_id, result_json, error,
		created_at, started_at, completed_at, attempt_count, available_at, lease_expires_at
		FROM assessment_jobs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return AssessmentJob{}, fmt.Errorf("assessment job %q not found", id)
	}
	return job, err
}

func (s Store) AssessmentJobs(learnerID ID) ([]AssessmentJob, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, learner_id, attempt_id, artifact_revision_id, stage_id, kind,
		rubric_json, status, worker_id, result_json, error, created_at, started_at, completed_at
		, attempt_count, available_at, lease_expires_at
		FROM assessment_jobs WHERE learner_id = ? ORDER BY created_at DESC, id`, learnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []AssessmentJob
	for rows.Next() {
		job, err := scanAssessmentJob(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, job)
	}
	return result, rows.Err()
}

func scanAssessmentJob(scanner editionScanner) (AssessmentJob, error) {
	var job AssessmentJob
	var rubric, result, created, started, completed, available, leaseExpires string
	err := scanner.Scan(&job.ID, &job.LearnerID, &job.AttemptID, &job.ArtifactRevisionID,
		&job.StageID, &job.Kind, &rubric, &job.Status, &job.WorkerID, &result, &job.Error,
		&created, &started, &completed, &job.AttemptCount, &available, &leaseExpires)
	if err != nil {
		return AssessmentJob{}, err
	}
	if err := unmarshalJSONColumn(rubric, &job.Rubric); err != nil {
		return AssessmentJob{}, err
	}
	if result != "" && result != "null" {
		var assessment AssessmentResult
		if err := unmarshalJSONColumn(result, &assessment); err != nil {
			return AssessmentJob{}, err
		}
		job.Result = &assessment
	}
	job.CreatedAt, err = parseSQLTime(created)
	if err != nil {
		return AssessmentJob{}, err
	}
	if started != "" {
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
	return job, err
}

const assessmentJobLease = 5 * time.Minute

// ClaimNextAssessmentJob is the durable queue boundary. Claims are leased, so
// a process crash cannot leave work permanently running. The attempt counter
// is also the fencing token used when a worker commits a result.
func (s Store) ClaimNextAssessmentJob(workerID string, at time.Time) (AssessmentJob, bool, error) {
	db, err := s.database()
	if err != nil {
		return AssessmentJob{}, false, err
	}
	tx, err := db.Begin()
	if err != nil {
		return AssessmentJob{}, false, err
	}
	defer tx.Rollback()
	var id ID
	atText := formatSQLTime(at)
	claimQuery := `SELECT id FROM assessment_jobs WHERE
		(status = 'queued' AND (available_at = '' OR available_at <= ?)) OR
		(status = 'running' AND lease_expires_at <> '' AND lease_expires_at <= ?)
		ORDER BY CASE status WHEN 'running' THEN 0 ELSE 1 END, created_at, id LIMIT 1`
	if tx.dialect == dialectPostgres {
		claimQuery += ` FOR UPDATE SKIP LOCKED`
	}
	err = tx.QueryRow(claimQuery, atText, atText).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return AssessmentJob{}, false, nil
	}
	if err != nil {
		return AssessmentJob{}, false, err
	}
	result, err := tx.Exec(`UPDATE assessment_jobs SET status = 'running', worker_id = ?,
		started_at = ?, lease_expires_at = ?, available_at = '', attempt_count = attempt_count + 1,
		error = '' WHERE id = ? AND (
			(status = 'queued' AND (available_at = '' OR available_at <= ?)) OR
			(status = 'running' AND lease_expires_at <> '' AND lease_expires_at <= ?)
		)`, workerID, atText, formatSQLTime(at.Add(assessmentJobLease)), id, atText, atText)
	if err != nil {
		return AssessmentJob{}, false, err
	}
	rows, err := result.RowsAffected()
	if err != nil || rows != 1 {
		return AssessmentJob{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return AssessmentJob{}, false, err
	}
	job, err := s.AssessmentJob(id)
	return job, err == nil, err
}

func sortSegmentsByPacketOrder(segments []Segment, ids []ID) []Segment {
	position := make(map[ID]int, len(ids))
	for index, id := range ids {
		position[id] = index
	}
	sort.Slice(segments, func(i, j int) bool { return position[segments[i].ID] < position[segments[j].ID] })
	return segments
}
