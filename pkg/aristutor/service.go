package aristutor

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"
)

type Service struct {
	Store   Store
	Planner Planner
	Clock   timeProvider
}

type PlanQueueOptions struct {
	LearnerID ID    `json:"learner_id"`
	CourseID  ID    `json:"course_id"`
	SessionID ID    `json:"session_id,omitempty"`
	Seed      int64 `json:"seed,omitempty"`
	MaxItems  int   `json:"max_items,omitempty"`
}

func NewService(store Store, planner Planner) Service {
	return Service{Store: store, Planner: planner, Clock: realClock{}}
}

func (s Service) Courses() ([]Course, error) {
	courseMap, err := s.Store.LoadCourses()
	if err != nil {
		return nil, err
	}
	courses := make([]Course, 0, len(courseMap))
	for _, course := range courseMap {
		courses = append(courses, course)
	}
	sortCourses(courses)
	return courses, nil
}

func (s Service) Course(id ID) (Course, error) {
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return Course{}, err
	}
	course, ok := courses[id]
	if !ok {
		return Course{}, fmt.Errorf("course %q not found", id)
	}
	return course, nil
}

func (s Service) SaveCourse(course Course) error {
	return s.Store.SaveCourse(course)
}

func (s Service) CreateLearner(learnerID ID) (LearnerProfile, error) {
	if learnerID == "" {
		return LearnerProfile{}, errors.New("learner id is required")
	}
	event, err := NewEvent(EventLearnerCreated, learnerID, "", "", "", nil)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	return s.Store.Learner(learnerID)
}

func (s Service) Learner(learnerID ID) (LearnerProfile, error) {
	if learnerID == "" {
		return LearnerProfile{}, errors.New("learner id is required")
	}
	return s.Store.Learner(learnerID)
}

func (s Service) Frontier(learnerID, courseID ID) ([]ID, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return nil, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return nil, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return nil, err
	}
	return graph.KnowledgeFrontier(learner), nil
}

func (s Service) DueReviews(learnerID, courseID ID) ([]ID, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return nil, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return nil, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return nil, err
	}
	return graph.DueReviewIDs(learner, s.now()), nil
}

func (s Service) StartSession(learnerID, courseID ID, seed int64) (Session, error) {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	session := Session{
		ID:        ID(fmt.Sprintf("ses_%d", time.Now().UnixNano())),
		LearnerID: learnerID,
		CourseID:  courseID,
		Seed:      seed,
		StartedAt: s.now(),
	}
	event, err := NewEvent(EventSessionStarted, learnerID, courseID, session.ID, "", map[string]any{
		"seed":       seed,
		"started_at": session.StartedAt,
	})
	if err != nil {
		return Session{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return Session{}, err
	}
	return session, nil
}

func (s Service) PlanQueue(ctx context.Context, opts PlanQueueOptions) (LessonQueue, error) {
	if s.Planner == nil {
		return LessonQueue{}, errors.New("planner is required")
	}
	if opts.MaxItems <= 0 {
		opts.MaxItems = 5
	}
	course, err := s.Course(opts.CourseID)
	if err != nil {
		return LessonQueue{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, err := s.Learner(opts.LearnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	sessionID := opts.SessionID
	seed := opts.Seed
	if sessionID == "" || seed == 0 {
		session, err := s.StartSession(opts.LearnerID, opts.CourseID, seed)
		if err != nil {
			return LessonQueue{}, err
		}
		sessionID = session.ID
		seed = session.Seed
		learner, err = s.Learner(opts.LearnerID)
		if err != nil {
			return LessonQueue{}, err
		}
	}
	req := PlanRequest{
		Course:      course,
		Learner:     LearnerForPlanner(learner),
		SessionID:   sessionID,
		Seed:        seed,
		Frontier:    graph.KnowledgeFrontier(learner),
		DueReviews:  graph.DueReviewIDs(learner, s.now()),
		MaxItems:    opts.MaxItems,
		TutorRules:  DefaultTutorRules(),
		RequestedAt: s.now(),
	}
	queue, err := s.Planner.PlanQueue(ctx, req)
	if err != nil {
		return LessonQueue{}, err
	}
	if queue.SessionID == "" {
		queue.SessionID = sessionID
	}
	if queue.Seed == 0 {
		queue.Seed = seed
	}
	if queue.CourseID == "" {
		queue.CourseID = opts.CourseID
	}
	if queue.CreatedAt.IsZero() {
		queue.CreatedAt = s.now()
	}
	if queue.ID == "" {
		queue.ID = ID(fmt.Sprintf("queue_%d", time.Now().UnixNano()))
	}
	if err := graph.ValidateQueue(queue, learner, s.Clock); err != nil {
		return LessonQueue{}, err
	}
	event, err := NewEvent(EventQueuePlanned, opts.LearnerID, opts.CourseID, queue.SessionID, "", queue)
	if err != nil {
		return LessonQueue{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LessonQueue{}, err
	}
	return queue, nil
}

func (s Service) RecordLessonCompleted(learnerID, courseID, sessionID, nodeID ID, correct, total int) (LearnerProfile, error) {
	event, err := NewEvent(EventLessonCompleted, learnerID, courseID, sessionID, nodeID, LessonCompletedPayload{Correct: correct, Total: total})
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	return s.Learner(learnerID)
}

func (s Service) RecordLessonFailed(learnerID, courseID, sessionID, nodeID, kpID ID, reason string) (LearnerProfile, error) {
	event, err := NewEvent(EventLessonFailed, learnerID, courseID, sessionID, nodeID, LessonFailedPayload{KnowledgePointID: kpID, Reason: reason})
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	return s.Learner(learnerID)
}

func (s Service) RecordReviewCompleted(learnerID, courseID, sessionID, nodeID ID, correct, total int, lookedUp bool) (LearnerProfile, error) {
	event, err := NewEvent(EventReviewCompleted, learnerID, courseID, sessionID, nodeID, ReviewCompletedPayload{Correct: correct, Total: total, LookedUp: lookedUp})
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	return s.Learner(learnerID)
}

func (s Service) AddNote(learnerID, courseID, sessionID, nodeID ID, source, content string) (LearnerProfile, error) {
	event, err := NewEvent(EventNoteAdded, learnerID, courseID, sessionID, nodeID, NoteAddedPayload{Source: source, Content: content})
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	return s.Learner(learnerID)
}

func (s Service) RecentQueue(learnerID, courseID ID) (LessonQueue, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("no queue for learner %q course %q", learnerID, courseID)
	}
	return queue, nil
}

func (s Service) Events(learnerID ID) ([]Event, error) {
	if learnerID == "" {
		return s.Store.LoadEvents()
	}
	return s.Store.EventsForLearner(learnerID)
}

func (s Service) now() time.Time {
	if s.Clock == nil {
		return time.Now().UTC()
	}
	return s.Clock.Now()
}

func sortCourses(courses []Course) {
	sort.Slice(courses, func(i, j int) bool { return courses[i].ID < courses[j].ID })
}
