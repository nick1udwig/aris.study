package aristutor

import (
	"encoding/json"
	"fmt"
	"time"
)

func NewEvent(eventType EventType, learnerID, courseID, sessionID, nodeID ID, payload any) (Event, error) {
	data := jsonMap{}
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return Event{}, err
		}
		if err := json.Unmarshal(b, &data); err != nil {
			return Event{}, err
		}
	}
	now := time.Now().UTC()
	return Event{
		ID:        ID(fmt.Sprintf("evt_%d", now.UnixNano())),
		Type:      eventType,
		At:        now,
		LearnerID: learnerID,
		CourseID:  courseID,
		SessionID: sessionID,
		NodeID:    nodeID,
		Payload:   data,
	}, nil
}

func ReplayLearner(learnerID ID, courses map[ID]Course, events []Event) (LearnerProfile, error) {
	profile := NewLearnerProfile(learnerID)
	for _, event := range events {
		if event.LearnerID != "" && event.LearnerID != learnerID {
			continue
		}
		if err := ApplyEvent(&profile, courses, event); err != nil {
			return profile, err
		}
	}
	return profile, nil
}

func ApplyEvent(profile *LearnerProfile, courses map[ID]Course, event Event) error {
	if profile.Mastery == nil {
		profile.Mastery = map[ID]MasteryRecord{}
	}
	if profile.Reviews == nil {
		profile.Reviews = map[ID]ReviewRecord{}
	}
	if profile.Queues == nil {
		profile.Queues = map[ID]LessonQueue{}
	}
	if profile.Notes == nil {
		profile.Notes = map[ID][]LearnerNote{}
	}
	if profile.Metadata == nil {
		profile.Metadata = map[string]any{}
	}
	switch event.Type {
	case EventLearnerCreated:
		if event.LearnerID != "" {
			profile.LearnerID = event.LearnerID
		}
	case EventSessionStarted:
		profile.Metadata["last_session_id"] = string(event.SessionID)
		profile.Metadata["last_course_id"] = string(event.CourseID)
		profile.Metadata["last_seed"] = event.Payload["seed"]
	case EventQueuePlanned:
		var queue LessonQueue
		if err := decodePayload(event.Payload, &queue); err != nil {
			return err
		}
		if queue.CourseID == "" {
			queue.CourseID = event.CourseID
		}
		profile.Queues[queue.CourseID] = queue
	case EventLessonCompleted:
		var payload LessonCompletedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		applyCompletion(profile, courses, event.CourseID, event.NodeID, event.At, payload.Correct, payload.Total)
	case EventLessonFailed:
		var payload LessonFailedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		applyFailure(profile, courses, event.CourseID, event.NodeID, event.At, payload)
	case EventReviewCompleted:
		var payload ReviewCompletedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		applyReview(profile, courses, event.CourseID, event.NodeID, event.At, payload)
	case EventNoteAdded:
		var payload NoteAddedPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return err
		}
		profile.Notes[event.NodeID] = append(profile.Notes[event.NodeID], LearnerNote{
			At:      event.At,
			Source:  payload.Source,
			Content: payload.Content,
		})
	}
	return nil
}

func applyCompletion(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time, correct, total int) {
	record := profile.Mastery[nodeID]
	record.Attempts++
	record.Correct += correct
	record.UpdatedAt = at
	if total <= 0 || correct*5 >= total*4 {
		record.IsMastered = true
		record.LastFailure = nil
		profile.Mastery[nodeID] = record
		scheduleReview(profile, nodeID, at, true)
		applyImplicitReview(profile, courses, courseID, nodeID, at)
		return
	}
	record.IsMastered = false
	record.LastFailure = &at
	profile.Mastery[nodeID] = record
	scheduleReviewAt(profile, nodeID, at.Add(30*time.Minute), at)
}

func applyFailure(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time, payload LessonFailedPayload) {
	record := profile.Mastery[nodeID]
	record.Attempts++
	record.UpdatedAt = at
	record.IsMastered = false
	record.LastFailure = &at
	profile.Mastery[nodeID] = record
	key := fmt.Sprintf("failure_count:%s:%s", nodeID, payload.KnowledgePointID)
	count := intFromAny(profile.Metadata[key]) + 1
	profile.Metadata[key] = count
	scheduleReviewAt(profile, nodeID, at.Add(30*time.Minute), at)
	if count < 2 {
		return
	}
	graph := graphFor(courses, courseID)
	if graph == nil {
		return
	}
	for _, prereq := range graph.KeyPrerequisites(nodeID, payload.KnowledgePointID) {
		scheduleReviewAt(profile, prereq, at, at)
	}
}

func applyReview(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time, payload ReviewCompletedPayload) {
	success := payload.Total <= 0 || payload.Correct*5 >= payload.Total*4
	if payload.LookedUp {
		success = false
	}
	if success {
		scheduleReview(profile, nodeID, at, true)
		applyImplicitReview(profile, courses, courseID, nodeID, at)
		return
	}
	scheduleReviewAt(profile, nodeID, at.Add(45*time.Minute), at)
}

func applyImplicitReview(profile *LearnerProfile, courses map[ID]Course, courseID, nodeID ID, at time.Time) {
	graph := graphFor(courses, courseID)
	if graph == nil {
		return
	}
	for encompassed, weight := range graph.EncompassedClosure(nodeID) {
		record, ok := profile.Mastery[encompassed]
		if !ok || !record.IsMastered {
			continue
		}
		review := profile.Reviews[encompassed]
		review.NodeID = encompassed
		review.ImplicitReps += weight
		review.LastReviewedAt = at
		if weight >= 1 {
			review.SuccessfulReps++
			review.DueAt = nextReviewDue(at, review.SuccessfulReps)
		}
		profile.Reviews[encompassed] = review
	}
}

func scheduleReview(profile *LearnerProfile, nodeID ID, at time.Time, success bool) {
	review := profile.Reviews[nodeID]
	review.NodeID = nodeID
	review.LastReviewedAt = at
	if success {
		review.SuccessfulReps++
	}
	review.DueAt = nextReviewDue(at, review.SuccessfulReps)
	review.LastScheduledAt = at
	profile.Reviews[nodeID] = review
}

func scheduleReviewAt(profile *LearnerProfile, nodeID ID, dueAt, scheduledAt time.Time) {
	review := profile.Reviews[nodeID]
	review.NodeID = nodeID
	review.DueAt = dueAt
	review.LastScheduledAt = scheduledAt
	profile.Reviews[nodeID] = review
}

func nextReviewDue(at time.Time, reps int) time.Time {
	intervals := []time.Duration{
		1 * time.Hour,
		24 * time.Hour,
		3 * 24 * time.Hour,
		7 * 24 * time.Hour,
		21 * 24 * time.Hour,
		60 * 24 * time.Hour,
	}
	if reps <= 0 {
		return at.Add(intervals[0])
	}
	if reps > len(intervals) {
		return at.Add(intervals[len(intervals)-1])
	}
	return at.Add(intervals[reps-1])
}

func graphFor(courses map[ID]Course, courseID ID) *Graph {
	course, ok := courses[courseID]
	if !ok {
		return nil
	}
	graph, err := NewGraph(course)
	if err != nil {
		return nil
	}
	return graph
}

func decodePayload(payload jsonMap, out any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func intFromAny(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		i, _ := v.Int64()
		return int(i)
	default:
		return 0
	}
}
