package arisstudy

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

func projectWorkspaceEvent(tx *storeTx, event Event) error {
	switch event.Type {
	case EventActivityAttemptStarted:
		var attempt ActivityAttempt
		if err := decodePayload(event.Payload, &attempt); err != nil {
			return err
		}
		definition, _ := json.Marshal(attempt.Definition)
		_, err := tx.Exec(`INSERT INTO activity_attempts(id, learner_id, activity_id,
			activity_version, definition_json, course_id, session_id, source_packet_id,
			status, current_stage_index, assistance_cost, started_at, completed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '')`, attempt.ID, attempt.LearnerID,
			attempt.ActivityID, attempt.ActivityVersion, string(definition), attempt.CourseID,
			attempt.SessionID, attempt.SourcePacketID, attempt.Status, attempt.CurrentStageIndex,
			attempt.AssistanceCost, formatSQLTime(attempt.StartedAt))
		return err
	case EventActivityStageSubmitted:
		var payload ActivityStageSubmittedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		submission := payload.Submission
		expectedStageIndex := payload.NextStageIndex - 1
		if expectedStageIndex < 0 {
			return errors.New("activity stage transition requires the next stage index")
		}
		citations, err := json.Marshal(submission.Citations)
		if err != nil {
			return fmt.Errorf("encode stage submission citations: %w", err)
		}
		stageCheck := "json_extract(definition_json, ?) = ?"
		stageCheckArgs := []any{fmt.Sprintf("$.stages[%d].id", expectedStageIndex), submission.StageID}
		if tx.dialect == dialectPostgres {
			stageCheck = "definition_json::jsonb -> 'stages' -> ?::int ->> 'id' = ?"
			stageCheckArgs = []any{expectedStageIndex, submission.StageID}
		}
		arguments := []any{submission.AssistanceCost, submission.AttemptID, expectedStageIndex}
		arguments = append(arguments, stageCheckArgs...)
		result, err := tx.Exec(`UPDATE activity_attempts SET current_stage_index = current_stage_index + 1,
			assistance_cost = assistance_cost + ? WHERE id = ? AND status = 'active'
			AND current_stage_index = ? AND `+stageCheck, arguments...)
		if err != nil {
			return err
		}
		if err := requireWorkspaceCAS(result, "activity stage", submission.StageID); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO activity_stage_submissions(id, event_id, attempt_id,
			stage_id, response, artifact_revision_id, dialogue_id, citations_json, assistance_cost, duration_ms, submitted_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, submission.ID, event.ID, submission.AttemptID,
			submission.StageID, submission.Response, submission.ArtifactRevisionID,
			submission.DialogueID, string(citations), submission.AssistanceCost, submission.DurationMS,
			formatSQLTime(submission.SubmittedAt)); err != nil {
			return err
		}
		return nil
	case EventActivityAttemptCompleted:
		var payload ActivityAttemptCompletedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		stageCount := "json_array_length(definition_json, '$.stages')"
		if tx.dialect == dialectPostgres {
			stageCount = "jsonb_array_length(definition_json::jsonb -> 'stages')"
		}
		result, err := tx.Exec(`UPDATE activity_attempts SET status = 'completed', completed_at = ?
			WHERE id = ? AND status = 'active'
			AND current_stage_index = `+stageCount,
			formatSQLTime(event.At), payload.AttemptID)
		if err != nil {
			return err
		}
		if err := requireWorkspaceCAS(result, "activity completion", payload.AttemptID); err != nil {
			return err
		}
		for _, job := range payload.AssessmentJobs {
			if job.AttemptID != payload.AttemptID || job.LearnerID != event.LearnerID {
				return errors.New("completion assessment job does not match its activity attempt")
			}
			if err := insertAssessmentJobProjection(tx, job, true); err != nil {
				return err
			}
		}
		return nil
	case EventArtifactRevisionCreated:
		var payload ArtifactRevisionCreatedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		artifact := payload.Artifact
		revision := payload.Revision
		if artifact.ID == "" || artifact.ID != revision.ArtifactID {
			return errors.New("artifact revision event has inconsistent artifact identity")
		}
		if artifact.CreatedAt.IsZero() {
			var owner ID
			if err := tx.QueryRow(`SELECT learner_id FROM artifacts WHERE id = ?`, artifact.ID).Scan(&owner); err != nil {
				return err
			}
			if owner != event.LearnerID {
				return errors.New("artifact owner does not match revision event")
			}
			if revision.ParentRevisionID == "" || artifact.CurrentRevisionID != revision.ParentRevisionID {
				return errors.New("artifact revision event requires its expected parent")
			}
			result, err := tx.Exec(`UPDATE artifacts SET current_revision_id = ?
				WHERE id = ? AND current_revision_id = ?`, revision.ID, artifact.ID, revision.ParentRevisionID)
			if err != nil {
				return err
			}
			if err := requireWorkspaceCAS(result, "artifact revision", revision.ParentRevisionID); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(`INSERT INTO artifacts(id, learner_id, attempt_id, kind, title,
				current_revision_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, artifact.ID,
				artifact.LearnerID, artifact.AttemptID, artifact.Kind, artifact.Title, revision.ID,
				formatSQLTime(artifact.CreatedAt)); err != nil {
				return err
			}
		}
		citations, _ := json.Marshal(revision.Citations)
		if _, err := tx.Exec(`INSERT INTO artifact_revisions(id, event_id, artifact_id,
			parent_revision_id, stage_id, body, citations_json, content_hash, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, revision.ID, event.ID, revision.ArtifactID,
			revision.ParentRevisionID, revision.StageID, revision.Body, string(citations),
			revision.ContentHash, formatSQLTime(revision.CreatedAt)); err != nil {
			return err
		}
		return nil
	case EventDialogueStarted:
		var dialogue DialogueSession
		if err := decodePayload(event.Payload, &dialogue); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO dialogue_sessions(id, learner_id, attempt_id,
			source_packet_id, mode, status, created_at, closed_at) VALUES (?, ?, ?, ?, ?, ?, ?, '')`,
			dialogue.ID, dialogue.LearnerID, dialogue.AttemptID, dialogue.SourcePacketID,
			dialogue.Mode, dialogue.Status, formatSQLTime(dialogue.CreatedAt))
		return err
	case EventDialogueTurnAdded:
		var payload DialogueTurnAddedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		turn := payload.Turn
		citations, _ := json.Marshal(turn.Citations)
		_, err := tx.Exec(`INSERT INTO dialogue_turns(id, event_id, dialogue_id, role,
			content, citations_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, turn.ID,
			event.ID, turn.DialogueID, turn.Role, turn.Content, string(citations),
			formatSQLTime(turn.CreatedAt))
		return err
	case EventReadingAnnotationAdded:
		var payload ReadingAnnotationAddedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		annotation := payload.Annotation
		_, err := tx.Exec(`INSERT INTO reading_annotations(id, event_id, learner_id,
			attempt_id, step_id, edition_id, segment_id, locator, start_offset, end_offset,
			quote_hash, kind, body, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			annotation.ID, event.ID, annotation.LearnerID, annotation.AttemptID,
			annotation.StepID, annotation.EditionID, annotation.SegmentID, annotation.Locator,
			annotation.StartOffset, annotation.EndOffset, annotation.QuoteHash,
			annotation.Kind, annotation.Body, formatSQLTime(annotation.CreatedAt))
		return err
	case EventAssessmentQueued:
		var job AssessmentJob
		if err := decodePayload(event.Payload, &job); err != nil {
			return err
		}
		return insertAssessmentJobProjection(tx, job, false)
	case EventActivityAssessed:
		var payload ActivityAssessedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		resultJSON, _ := json.Marshal(payload.Result)
		status := AssessmentCompleted
		if payload.Result.Ambiguous || payload.Result.Abstained || payload.Result.Confidence < .7 {
			status = AssessmentReview
		}
		result, err := tx.Exec(`UPDATE assessment_jobs SET status = ?, result_json = ?,
			completed_at = ?, lease_expires_at = '' WHERE id = ? AND status = 'running'
			AND worker_id = ? AND attempt_count = ?`, status, string(resultJSON),
			formatSQLTime(event.At), payload.JobID, payload.WorkerID, payload.AttemptCount)
		if err != nil {
			return err
		}
		if err := requireOneRow(result, "running assessment job", payload.JobID); err != nil {
			return err
		}
		return nil
	case EventAssessmentFailed:
		var payload AssessmentFailedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		result, err := tx.Exec(`UPDATE assessment_jobs SET status = 'failed', error = ?,
			completed_at = ?, lease_expires_at = '' WHERE id = ? AND status = 'running'
			AND worker_id = ? AND attempt_count = ?`, payload.Error,
			formatSQLTime(event.At), payload.JobID, payload.WorkerID, payload.AttemptCount)
		if err != nil {
			return err
		}
		return requireOneRow(result, "running assessment job", payload.JobID)
	case EventAssessmentRetryScheduled:
		var payload AssessmentRetryScheduledPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		result, err := tx.Exec(`UPDATE assessment_jobs SET status = 'queued', worker_id = '',
			error = ?, available_at = ?, lease_expires_at = '' WHERE id = ? AND status = 'running'
			AND worker_id = ? AND attempt_count = ?`, payload.Error, formatSQLTime(payload.AvailableAt),
			payload.JobID, payload.WorkerID, payload.AttemptCount)
		if err != nil {
			return err
		}
		return requireOneRow(result, "running assessment job", payload.JobID)
	case EventAssessmentAdjudicated:
		var payload AssessmentAdjudicatedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		adjudication := payload.Adjudication
		original, _ := json.Marshal(adjudication.OriginalResult)
		final, _ := json.Marshal(adjudication.FinalResult)
		if _, err := tx.Exec(`INSERT INTO assessment_adjudications(id, event_id, job_id,
			learner_id, adjudicator_id, rationale, original_result_json, final_result_json, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, adjudication.ID, event.ID, adjudication.JobID,
			adjudication.LearnerID, adjudication.AdjudicatorID, adjudication.Rationale,
			string(original), string(final), formatSQLTime(adjudication.CreatedAt)); err != nil {
			return err
		}
		result, err := tx.Exec(`UPDATE assessment_jobs SET status = 'completed', result_json = ?,
			error = '', completed_at = ? WHERE id = ? AND status IN ('needs_review', 'failed')`,
			string(final), formatSQLTime(event.At), adjudication.JobID)
		if err != nil {
			return err
		}
		if err := requireOneRow(result, "reviewable assessment job", adjudication.JobID); err != nil {
			return err
		}
		return nil
	default:
		return nil
	}
}

func insertAssessmentJobProjection(tx *storeTx, job AssessmentJob, allowExisting bool) error {
	if job.ID == "" || job.LearnerID == "" || job.AttemptID == "" ||
		job.ArtifactRevisionID == "" || job.StageID == "" || job.Kind == "" ||
		job.Status != AssessmentQueued || job.CreatedAt.IsZero() {
		return errors.New("queued assessment job is incomplete")
	}
	var existing ID
	err := tx.QueryRow(`SELECT id FROM assessment_jobs
		WHERE learner_id = ? AND attempt_id = ? AND artifact_revision_id = ?
		AND stage_id = ? AND kind = ? AND status <> 'failed' LIMIT 1`,
		job.LearnerID, job.AttemptID, job.ArtifactRevisionID, job.StageID, job.Kind).Scan(&existing)
	if err == nil {
		if allowExisting {
			return nil
		}
		return fmt.Errorf("%w: assessment job %q already exists", ErrWorkspaceConflict, existing)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	rubric, err := json.Marshal(job.Rubric)
	if err != nil {
		return fmt.Errorf("encode assessment rubric: %w", err)
	}
	_, err = tx.Exec(`INSERT INTO assessment_jobs(id, learner_id, attempt_id,
		artifact_revision_id, stage_id, kind, rubric_json, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, job.ID, job.LearnerID, job.AttemptID,
		job.ArtifactRevisionID, job.StageID, job.Kind, string(rubric), job.Status,
		formatSQLTime(job.CreatedAt))
	return err
}

func requireWorkspaceCAS(result sql.Result, kind string, id ID) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return fmt.Errorf("%w: stale %s %q", ErrWorkspaceConflict, kind, id)
	}
	return nil
}

func requireOneRow(result sql.Result, kind string, id ID) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return fmt.Errorf("%s %q was not updated", kind, id)
	}
	return nil
}
