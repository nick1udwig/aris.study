package arisstudy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

func (s Service) RecordAssistance(request AssistanceRequest, actor string) (AssistanceEvent, error) {
	if request.LearnerID == "" || request.CourseID == "" || request.QueueID == "" || request.NodeID == "" {
		return AssistanceEvent{}, errors.New("learner_id, course_id, queue_id, and node_id are required")
	}
	if !validAssistanceKind(request.Kind) {
		return AssistanceEvent{}, fmt.Errorf("unsupported assistance kind %q", request.Kind)
	}
	if request.Level < 1 || request.Level > 5 {
		return AssistanceEvent{}, errors.New("assistance level must be between 1 and 5")
	}
	if strings.TrimSpace(actor) == "" {
		return AssistanceEvent{}, errors.New("assistance actor is required")
	}
	learner, err := s.Learner(request.LearnerID)
	if err != nil {
		return AssistanceEvent{}, err
	}
	queue, ok := learner.Queues[request.CourseID]
	if !ok || queue.ID != request.QueueID || (request.SessionID != "" && queue.SessionID != request.SessionID) {
		return AssistanceEvent{}, errors.New("assistance does not belong to the active queue")
	}
	if request.SessionID == "" {
		request.SessionID = queue.SessionID
	}
	items := queueItemsForNode(queue, request.NodeID)
	if len(items) == 0 {
		return AssistanceEvent{}, errors.New("assistance node is not in the active queue")
	}
	course, err := s.Course(request.CourseID)
	if err != nil {
		return AssistanceEvent{}, err
	}
	if request.ProblemID != "" {
		if request.KnowledgePointID == "" {
			return AssistanceEvent{}, errors.New("knowledge_point_id is required with problem_id")
		}
		node, _, _, err := findProblem(course, request.NodeID, request.KnowledgePointID, request.ProblemID)
		if err != nil {
			return AssistanceEvent{}, err
		}
		if !problemAvailableForQueueItems(node, request.KnowledgePointID, request.ProblemID, items, learner, request.CourseID, queue) {
			return AssistanceEvent{}, errors.New("assistance problem is not available in the active queue")
		}
	}
	version, err := s.actionContentVersion(
		learner, course, request.QueueID, request.NodeID, request.KnowledgePointID, request.ProblemID,
	)
	if err != nil {
		return AssistanceEvent{}, err
	}
	event, err := NewEvent(EventAssistanceRecorded, request.LearnerID, request.CourseID, request.SessionID, request.NodeID, AssistanceRecordedPayload{
		QueueID:          request.QueueID,
		KnowledgePointID: request.KnowledgePointID,
		ProblemID:        request.ProblemID,
		Kind:             request.Kind,
		Level:            request.Level,
		Target:           strings.TrimSpace(request.Target),
		ContentRevealed:  request.ContentRevealed,
		Actor:            strings.TrimSpace(actor),
		ContentVersion:   version,
	})
	if err != nil {
		return AssistanceEvent{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return AssistanceEvent{}, err
	}
	return AssistanceEvent{
		ID:               ID("assist_" + string(event.ID)),
		EventID:          event.ID,
		LearnerID:        event.LearnerID,
		CourseID:         event.CourseID,
		SessionID:        event.SessionID,
		QueueID:          request.QueueID,
		NodeID:           event.NodeID,
		KnowledgePointID: request.KnowledgePointID,
		ProblemID:        request.ProblemID,
		Kind:             request.Kind,
		Level:            request.Level,
		Target:           strings.TrimSpace(request.Target),
		ContentRevealed:  request.ContentRevealed,
		Actor:            strings.TrimSpace(actor),
		ContentVersion:   version,
		At:               event.At,
	}, nil
}

func validAssistanceKind(kind AssistanceKind) bool {
	switch kind {
	case AssistanceClarifyGoal, AssistanceSelfExplanation, AssistanceRepresentation,
		AssistancePartialStep, AssistanceWorkedExample, AssistanceReferenceOpened,
		AssistanceTutorDialogue, AssistanceEvaluatorHint, AssistanceSourceSegmentOpen:
		return true
	default:
		return false
	}
}

func (s Store) AssistanceForAttempt(learnerID, courseID, sessionID, queueID, nodeID ID) ([]AssistanceEvent, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	query := `
		SELECT id, event_id, learner_id, course_id, session_id, queue_id, node_id,
			knowledge_point_id, problem_id, kind, level, target, content_revealed,
			actor, content_version, created_at
		FROM assistance_events
		WHERE learner_id = ? AND course_id = ? AND queue_id = ? AND node_id = ?`
	arguments := []any{learnerID, courseID, queueID, nodeID}
	if sessionID != "" {
		query += " AND session_id = ?"
		arguments = append(arguments, sessionID)
	}
	query += " ORDER BY created_at, id"
	rows, err := db.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []AssistanceEvent
	for rows.Next() {
		var event AssistanceEvent
		var revealed int
		var createdAt string
		if err := rows.Scan(
			&event.ID, &event.EventID, &event.LearnerID, &event.CourseID, &event.SessionID,
			&event.QueueID, &event.NodeID, &event.KnowledgePointID, &event.ProblemID,
			&event.Kind, &event.Level, &event.Target, &revealed, &event.Actor,
			&event.ContentVersion, &createdAt,
		); err != nil {
			return nil, err
		}
		event.ContentRevealed = revealed != 0
		event.At, err = parseSQLTime(createdAt)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].At.Equal(events[j].At) {
			return events[i].ID < events[j].ID
		}
		return events[i].At.Before(events[j].At)
	})
	return events, nil
}

func assistanceSummary(events []AssistanceEvent) (lookedUp bool, cost int) {
	for _, event := range events {
		if event.Kind == AssistanceReferenceOpened || event.Kind == AssistanceSourceSegmentOpen {
			lookedUp = true
		}
		cost += event.Level
		if event.ContentRevealed {
			cost++
		}
	}
	return lookedUp, cost
}
