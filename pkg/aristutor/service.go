package aristutor

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Service struct {
	Store     Store
	Planner   Planner
	Evaluator AnswerEvaluator
	Tutor     Tutor
	Clock     timeProvider
	Logger    Logger
}

type PlanQueueOptions struct {
	LearnerID ID    `json:"learner_id"`
	CourseID  ID    `json:"course_id"`
	SessionID ID    `json:"session_id,omitempty"`
	Seed      int64 `json:"seed,omitempty"`
	MaxItems  int   `json:"max_items,omitempty"`
}

func NewService(store Store, planner Planner) Service {
	return Service{Store: store, Planner: planner, Clock: realClock{}, Logger: NewLogger(LogInfo, nil)}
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
	s.Logger.Debugf("event appended type=%s learner=%s", event.Type, learnerID)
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
	s.Logger.Debugf("event appended type=%s learner=%s course=%s session=%s seed=%d", event.Type, learnerID, courseID, session.ID, seed)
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
	s.Logger.Debugf("plan queue start learner=%s course=%s session=%s seed=%d frontier=%v due_reviews=%v", opts.LearnerID, opts.CourseID, sessionID, seed, req.Frontier, req.DueReviews)
	queue, err := s.Planner.PlanQueue(ctx, req)
	if err != nil {
		s.Logger.Errorf("plan queue failed learner=%s course=%s error=%v", opts.LearnerID, opts.CourseID, err)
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
	s.Logger.Debugf("event appended type=%s learner=%s course=%s session=%s queue=%s items=%d", event.Type, opts.LearnerID, opts.CourseID, queue.SessionID, queue.ID, len(queue.Items))
	return queue, nil
}

func (s Service) NextWorkItem(learnerID, courseID ID) (WorkItem, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return WorkItem{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return WorkItem{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return WorkItem{}, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return WorkItem{}, fmt.Errorf("no queue for learner %q course %q", learnerID, courseID)
	}
	s.Logger.Debugf("next work item scan learner=%s course=%s queue=%s items=%d", learnerID, courseID, queue.ID, len(queue.Items))
	for _, item := range queue.Items {
		node, ok := graph.Nodes[item.NodeID]
		if !ok {
			continue
		}
		switch item.Type {
		case QueueLesson:
			if !learner.Mastery[item.NodeID].IsMastered {
				s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s reason=%q", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.Reason)
				return WorkItem{Queue: queue, Item: item, Node: sanitizeNodeForWork(normalizeNodeProblems(node)), Position: workPositionFrom(learner, courseID, queue.ID, item.NodeID)}, nil
			}
		case QueueReview:
			review := learner.Reviews[item.NodeID]
			if !review.DueAt.IsZero() && !review.DueAt.After(s.now()) {
				s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s reason=%q", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.Reason)
				return WorkItem{Queue: queue, Item: item, Node: sanitizeNodeForWork(normalizeNodeProblems(node)), Position: workPositionFrom(learner, courseID, queue.ID, item.NodeID)}, nil
			}
		case QueueRemedy:
			s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s reason=%q", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.Reason)
			return WorkItem{Queue: queue, Item: item, Node: sanitizeNodeForWork(normalizeNodeProblems(node)), Position: workPositionFrom(learner, courseID, queue.ID, item.NodeID)}, nil
		}
	}
	return WorkItem{}, fmt.Errorf("queue %q has no actionable remaining items", queue.ID)
}

func (s Service) RecordWorkProgress(update WorkProgressUpdate) error {
	if update.ScreenIndex < 0 {
		return errors.New("screen index cannot be negative")
	}
	if update.LearnerID == "" || update.CourseID == "" || update.QueueID == "" || update.NodeID == "" {
		return errors.New("learner_id, course_id, queue_id, and node_id are required")
	}
	event, err := NewEvent(EventWorkProgressed, update.LearnerID, update.CourseID, update.SessionID, update.NodeID, WorkProgressPayload{
		QueueID:     update.QueueID,
		ScreenIndex: update.ScreenIndex,
	})
	if err != nil {
		return err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return err
	}
	s.Logger.Debugf("event appended type=%s learner=%s course=%s queue=%s node=%s screen=%d", event.Type, update.LearnerID, update.CourseID, update.QueueID, update.NodeID, update.ScreenIndex)
	return nil
}

func (s Service) SubmitAnswer(ctx context.Context, submission AnswerSubmission) (AnswerEvaluation, error) {
	if strings.TrimSpace(submission.Answer) == "" {
		return AnswerEvaluation{}, errors.New("answer is required")
	}
	course, err := s.Course(submission.CourseID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	learner, err := s.Learner(submission.LearnerID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	node, kp, problem, err := findProblem(course, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	var result AnswerEvaluation
	s.Logger.Debugf("answer evaluation start learner=%s course=%s node=%s kp=%s problem=%s type=%s", submission.LearnerID, submission.CourseID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID, problem.Type)
	switch problem.Type {
	case ProblemMultipleChoice:
		result = EvaluateMultipleChoice(problem, submission.Answer)
	case ProblemWritten, "":
		if s.Evaluator == nil {
			return AnswerEvaluation{}, errors.New("written answer evaluator is not configured")
		}
		result, err = s.Evaluator.EvaluateAnswer(ctx, AnswerEvaluationRequest{
			Course:         course,
			Node:           node,
			KnowledgePoint: kp,
			Problem:        problem,
			Answer:         submission.Answer,
			Learner:        LearnerForPlanner(learner),
		})
		if err != nil {
			return AnswerEvaluation{}, err
		}
	default:
		return AnswerEvaluation{}, fmt.Errorf("unknown problem type %q", problem.Type)
	}
	event, err := NewEvent(EventProblemAnswered, submission.LearnerID, submission.CourseID, submission.SessionID, submission.NodeID, ProblemAnsweredPayload{
		QueueID:          submission.QueueID,
		KnowledgePointID: submission.KnowledgePointID,
		ProblemID:        submission.ProblemID,
		Answer:           submission.Answer,
		Satisfactory:     result.Satisfactory,
		Feedback:         result.Feedback,
		Hint:             result.Hint,
		Evaluator:        result.Evaluator,
	})
	if err != nil {
		return AnswerEvaluation{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return AnswerEvaluation{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s kp=%s problem=%s satisfactory=%t evaluator=%s", event.Type, submission.LearnerID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID, result.Satisfactory, result.Evaluator)
	return result, nil
}

func (s Service) AskTutor(ctx context.Context, question TutorQuestion) (TutorAnswer, error) {
	if s.Tutor == nil {
		return TutorAnswer{}, errors.New("tutor is not configured")
	}
	if strings.TrimSpace(question.Question) == "" {
		return TutorAnswer{}, errors.New("question is required")
	}
	if question.NodeID == "" {
		return TutorAnswer{}, errors.New("node_id is required; ask is only available on lesson screens")
	}
	course, err := s.Course(question.CourseID)
	if err != nil {
		return TutorAnswer{}, err
	}
	learner, err := s.Learner(question.LearnerID)
	if err != nil {
		return TutorAnswer{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return TutorAnswer{}, err
	}
	node, ok := graph.Nodes[question.NodeID]
	if !ok {
		return TutorAnswer{}, fmt.Errorf("node %q not found", question.NodeID)
	}
	if screenIndex, ok := storedWorkScreen(learner, question.CourseID, question.QueueID, question.NodeID); ok {
		question.ScreenIndex = screenIndex
	}
	isProblem, err := isProblemScreen(node, question.ScreenIndex)
	if err != nil {
		return TutorAnswer{}, err
	}
	if isProblem {
		return TutorAnswer{}, errors.New("ask is only available on lesson screens")
	}
	node = lessonOnlyNode(node)
	s.Logger.Debugf("tutor question start learner=%s course=%s node=%s screen=%d", question.LearnerID, question.CourseID, question.NodeID, question.ScreenIndex)
	answer, err := s.Tutor.AskTutor(ctx, TutorRequest{
		Course:   course,
		Node:     node,
		Learner:  learner,
		Question: question,
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	event, err := NewEvent(EventTutorAsked, question.LearnerID, question.CourseID, question.SessionID, question.NodeID, TutorAskedPayload{
		Question:    question.Question,
		Answer:      answer.Answer,
		ScreenIndex: question.ScreenIndex,
		Tutor:       answer.Tutor,
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return TutorAnswer{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s course=%s node=%s tutor=%s", event.Type, question.LearnerID, question.CourseID, question.NodeID, answer.Tutor)
	return answer, nil
}

func (s Service) FinishQueueItem(learnerID, courseID, sessionID ID, item QueueItem, correct, total int) (LearnerProfile, error) {
	s.Logger.Debugf("finish queue item learner=%s course=%s session=%s type=%s node=%s correct=%d total=%d", learnerID, courseID, sessionID, item.Type, item.NodeID, correct, total)
	switch item.Type {
	case QueueReview, QueueRemedy:
		return s.RecordReviewCompleted(learnerID, courseID, sessionID, item.NodeID, correct, total, false)
	case QueueLesson:
		return s.RecordLessonCompleted(learnerID, courseID, sessionID, item.NodeID, correct, total)
	default:
		return LearnerProfile{}, fmt.Errorf("unknown queue item type %q", item.Type)
	}
}

func (s Service) QueueNeedsGeneration(learnerID, courseID ID) (bool, error) {
	_, err := s.NextWorkItem(learnerID, courseID)
	if err == nil {
		return false, nil
	}
	if isQueueUnavailableError(err) {
		return true, nil
	}
	return false, err
}

func (s Service) RecordLessonCompleted(learnerID, courseID, sessionID, nodeID ID, correct, total int) (LearnerProfile, error) {
	event, err := NewEvent(EventLessonCompleted, learnerID, courseID, sessionID, nodeID, LessonCompletedPayload{Correct: correct, Total: total})
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s correct=%d total=%d", event.Type, learnerID, nodeID, correct, total)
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
	s.Logger.Debugf("event appended type=%s learner=%s node=%s kp=%s reason=%q", event.Type, learnerID, nodeID, kpID, reason)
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
	s.Logger.Debugf("event appended type=%s learner=%s node=%s correct=%d total=%d looked_up=%t", event.Type, learnerID, nodeID, correct, total, lookedUp)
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
	s.Logger.Debugf("event appended type=%s learner=%s node=%s source=%q", event.Type, learnerID, nodeID, source)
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

func workPositionFrom(profile LearnerProfile, courseID, queueID, nodeID ID) WorkPosition {
	position := WorkPosition{
		QueueID:           queueID,
		NodeID:            nodeID,
		CompletedProblems: completedProblemsFrom(profile, courseID, queueID, nodeID),
	}
	prefix := workProgressKey(courseID)
	if stringFromAny(profile.Metadata[prefix+":queue_id"]) != string(queueID) {
		return position
	}
	if stringFromAny(profile.Metadata[prefix+":node_id"]) != string(nodeID) {
		return position
	}
	position.ScreenIndex = intFromAny(profile.Metadata[prefix+":screen_index"])
	return position
}

func storedWorkScreen(profile LearnerProfile, courseID, queueID, nodeID ID) (int, bool) {
	if queueID == "" {
		queue, ok := profile.Queues[courseID]
		if !ok {
			return 0, false
		}
		queueID = queue.ID
	}
	prefix := workProgressKey(courseID)
	if stringFromAny(profile.Metadata[prefix+":queue_id"]) != string(queueID) {
		return 0, false
	}
	if stringFromAny(profile.Metadata[prefix+":node_id"]) != string(nodeID) {
		return 0, false
	}
	return intFromAny(profile.Metadata[prefix+":screen_index"]), true
}

func completedProblemsFrom(profile LearnerProfile, courseID, queueID, nodeID ID) []CompletedProblem {
	prefix := completedProblemPrefix(courseID, queueID, nodeID)
	var completed []CompletedProblem
	for key, value := range profile.Metadata {
		isCompleted, ok := value.(bool)
		if !ok || !isCompleted || !strings.HasPrefix(key, prefix) {
			continue
		}
		parts := strings.SplitN(strings.TrimPrefix(key, prefix), ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		completed = append(completed, CompletedProblem{
			KnowledgePointID: ID(parts[0]),
			ProblemID:        ID(parts[1]),
		})
	}
	sort.Slice(completed, func(i, j int) bool {
		if completed[i].KnowledgePointID == completed[j].KnowledgePointID {
			return completed[i].ProblemID < completed[j].ProblemID
		}
		return completed[i].KnowledgePointID < completed[j].KnowledgePointID
	})
	return completed
}

func isQueueUnavailableError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "no queue") || strings.Contains(message, "no actionable remaining items")
}

func sanitizeNodeForWork(node LessonNode) LessonNode {
	for i := range node.KnowledgePoints {
		for j := range node.KnowledgePoints[i].Problems {
			node.KnowledgePoints[i].Problems[j].CorrectAnswer = ""
			node.KnowledgePoints[i].Problems[j].SampleAnswer = ""
		}
	}
	return node
}

func lessonOnlyNode(node LessonNode) LessonNode {
	for i := range node.KnowledgePoints {
		node.KnowledgePoints[i].Questions = nil
		node.KnowledgePoints[i].Problems = nil
	}
	return node
}

func isProblemScreen(node LessonNode, screenIndex int) (bool, error) {
	if screenIndex < 0 {
		return false, errors.New("screen index cannot be negative")
	}
	current := 0
	for _, kp := range node.KnowledgePoints {
		if current == screenIndex {
			return false, nil
		}
		current++
		for range normalizeProblems(kp) {
			if current == screenIndex {
				return true, nil
			}
			current++
		}
	}
	return false, fmt.Errorf("screen index %d out of range for node %q", screenIndex, node.ID)
}

func normalizeNodeProblems(node LessonNode) LessonNode {
	for i := range node.KnowledgePoints {
		node.KnowledgePoints[i].Problems = normalizeProblems(node.KnowledgePoints[i])
	}
	return node
}

func findProblem(course Course, nodeID, kpID, problemID ID) (LessonNode, KnowledgePoint, Problem, error) {
	for _, node := range course.Nodes {
		if node.ID != nodeID {
			continue
		}
		for _, kp := range node.KnowledgePoints {
			if kp.ID != kpID {
				continue
			}
			for _, problem := range normalizeProblems(kp) {
				if problem.ID == problemID {
					return node, kp, problem, nil
				}
			}
			return node, kp, Problem{}, fmt.Errorf("problem %q not found", problemID)
		}
		return node, KnowledgePoint{}, Problem{}, fmt.Errorf("knowledge point %q not found", kpID)
	}
	return LessonNode{}, KnowledgePoint{}, Problem{}, fmt.Errorf("node %q not found", nodeID)
}

func normalizeProblems(kp KnowledgePoint) []Problem {
	if len(kp.Problems) > 0 {
		return kp.Problems
	}
	problems := make([]Problem, 0, len(kp.Questions))
	for i, question := range kp.Questions {
		problems = append(problems, Problem{
			ID:     ID(fmt.Sprintf("%s-q%d", kp.ID, i+1)),
			Type:   ProblemWritten,
			Prompt: question,
			Rubric: "A satisfactory answer should directly answer the prompt using the knowledge point's exposition and example.",
		})
	}
	return problems
}
