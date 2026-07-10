package aristutor

import "time"

type ID string

type Course struct {
	ID          ID           `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description,omitempty"`
	Source      string       `json:"source,omitempty"`
	Nodes       []LessonNode `json:"nodes"`
	Edges       []Edge       `json:"edges"`
}

type LessonNode struct {
	ID              ID               `json:"id"`
	Title           string           `json:"title"`
	Summary         string           `json:"summary,omitempty"`
	KnowledgePoints []KnowledgePoint `json:"knowledge_points"`
	Tags            []string         `json:"tags,omitempty"`
}

type KnowledgePoint struct {
	ID               ID        `json:"id"`
	Title            string    `json:"title"`
	Exposition       string    `json:"exposition"`
	Example          string    `json:"example"`
	Examples         []string  `json:"examples,omitempty"`
	Questions        []string  `json:"questions,omitempty"`
	Problems         []Problem `json:"problems,omitempty"`
	KeyPrerequisites []ID      `json:"key_prerequisites,omitempty"`
}

type ProblemType string

const (
	ProblemWritten        ProblemType = "written"
	ProblemMultipleChoice ProblemType = "multiple_choice"
)

type Problem struct {
	ID            ID          `json:"id"`
	Type          ProblemType `json:"type"`
	Prompt        string      `json:"prompt"`
	Choices       []Choice    `json:"choices,omitempty"`
	CorrectAnswer string      `json:"correct_answer,omitempty"`
	Rubric        string      `json:"rubric,omitempty"`
	SampleAnswer  string      `json:"sample_answer,omitempty"`
}

type Choice struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type EdgeKind string

const (
	EdgePrerequisite EdgeKind = "prerequisite"
	EdgeAssociation  EdgeKind = "association"
	EdgeEncompassing EdgeKind = "encompassing"
)

type Edge struct {
	From     ID             `json:"from"`
	To       ID             `json:"to"`
	Kind     EdgeKind       `json:"kind"`
	Weight   float64        `json:"weight,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type LearnerProfile struct {
	LearnerID   ID                   `json:"learner_id"`
	Interests   []string             `json:"interests,omitempty"`
	Constraints []string             `json:"constraints,omitempty"`
	Mastery     map[ID]MasteryRecord `json:"mastery"`
	Reviews     map[ID]ReviewRecord  `json:"reviews"`
	Queues      map[ID]LessonQueue   `json:"queues"`
	Notes       map[ID][]LearnerNote `json:"notes,omitempty"`
	Metadata    map[string]any       `json:"metadata,omitempty"`
}

type Session struct {
	ID        ID        `json:"id"`
	LearnerID ID        `json:"learner_id"`
	CourseID  ID        `json:"course_id"`
	Seed      int64     `json:"seed"`
	StartedAt time.Time `json:"started_at"`
}

type MasteryRecord struct {
	IsMastered  bool       `json:"is_mastered"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Attempts    int        `json:"attempts,omitempty"`
	Correct     int        `json:"correct,omitempty"`
	LastFailure *time.Time `json:"last_failure,omitempty"`
}

type ReviewRecord struct {
	NodeID          ID        `json:"node_id"`
	DueAt           time.Time `json:"due_at"`
	SuccessfulReps  int       `json:"successful_reps"`
	ImplicitReps    float64   `json:"implicit_reps,omitempty"`
	LastReviewedAt  time.Time `json:"last_reviewed_at,omitempty"`
	LastScheduledAt time.Time `json:"last_scheduled_at,omitempty"`
}

type LearnerNote struct {
	At      time.Time `json:"at"`
	Source  string    `json:"source,omitempty"`
	Content string    `json:"content"`
}

type LessonQueue struct {
	ID         ID          `json:"id"`
	CourseID   ID          `json:"course_id"`
	SessionID  ID          `json:"session_id"`
	Seed       int64       `json:"seed"`
	CreatedAt  time.Time   `json:"created_at"`
	Items      []QueueItem `json:"items"`
	AgentTrace AgentTrace  `json:"agent_trace"`
}

type QueueItem struct {
	Type      QueueItemType `json:"type"`
	NodeID    ID            `json:"node_id"`
	Reason    string        `json:"reason"`
	ReviewOf  []ID          `json:"review_of,omitempty"`
	AgentRank int           `json:"agent_rank,omitempty"`
}

type QueueItemType string

const (
	QueueLesson QueueItemType = "lesson"
	QueueReview QueueItemType = "review"
	QueueRemedy QueueItemType = "remedy"
)

type AgentTrace struct {
	Provider string    `json:"provider"`
	ThreadID string    `json:"thread_id,omitempty"`
	TurnID   string    `json:"turn_id,omitempty"`
	Prompt   string    `json:"prompt,omitempty"`
	Raw      string    `json:"raw,omitempty"`
	At       time.Time `json:"at"`
}

type EventType string

const (
	EventLearnerCreated  EventType = "learner_created"
	EventSessionStarted  EventType = "session_started"
	EventQueuePlanned    EventType = "queue_planned"
	EventWorkProgressed  EventType = "work_progressed"
	EventProblemAnswered EventType = "problem_answered"
	EventTutorAsked      EventType = "tutor_asked"
	EventLessonCompleted EventType = "lesson_completed"
	EventLessonFailed    EventType = "lesson_failed"
	EventReviewCompleted EventType = "review_completed"
	EventNoteAdded       EventType = "note_added"
)

type Event struct {
	ID        ID        `json:"id"`
	Type      EventType `json:"type"`
	At        time.Time `json:"at"`
	LearnerID ID        `json:"learner_id,omitempty"`
	CourseID  ID        `json:"course_id,omitempty"`
	SessionID ID        `json:"session_id,omitempty"`
	NodeID    ID        `json:"node_id,omitempty"`
	Payload   jsonMap   `json:"payload,omitempty"`
}

type LessonCompletedPayload struct {
	Correct int `json:"correct"`
	Total   int `json:"total"`
}

type LessonFailedPayload struct {
	KnowledgePointID ID     `json:"knowledge_point_id,omitempty"`
	Reason           string `json:"reason,omitempty"`
}

type ProblemAnsweredPayload struct {
	QueueID          ID     `json:"queue_id,omitempty"`
	KnowledgePointID ID     `json:"knowledge_point_id"`
	ProblemID        ID     `json:"problem_id"`
	Answer           string `json:"answer"`
	Satisfactory     bool   `json:"satisfactory"`
	Feedback         string `json:"feedback,omitempty"`
	Hint             string `json:"hint,omitempty"`
	Evaluator        string `json:"evaluator,omitempty"`
}

type WorkProgressPayload struct {
	QueueID     ID  `json:"queue_id"`
	ScreenIndex int `json:"screen_index"`
}

type TutorAskedPayload struct {
	Question    string `json:"question"`
	Answer      string `json:"answer"`
	ScreenIndex int    `json:"screen_index,omitempty"`
	Tutor       string `json:"tutor,omitempty"`
}

type ReviewCompletedPayload struct {
	Correct  int  `json:"correct"`
	Total    int  `json:"total"`
	LookedUp bool `json:"looked_up,omitempty"`
}

type NoteAddedPayload struct {
	Source  string `json:"source,omitempty"`
	Content string `json:"content"`
}

type WorkItem struct {
	Queue    LessonQueue  `json:"queue"`
	Item     QueueItem    `json:"item"`
	Node     LessonNode   `json:"node"`
	Position WorkPosition `json:"position"`
}

type WorkPosition struct {
	QueueID           ID                 `json:"queue_id,omitempty"`
	NodeID            ID                 `json:"node_id,omitempty"`
	ScreenIndex       int                `json:"screen_index"`
	CompletedProblems []CompletedProblem `json:"completed_problems,omitempty"`
}

type CompletedProblem struct {
	KnowledgePointID ID `json:"knowledge_point_id"`
	ProblemID        ID `json:"problem_id"`
}

type WorkProgressUpdate struct {
	LearnerID   ID  `json:"learner_id,omitempty"`
	CourseID    ID  `json:"course_id,omitempty"`
	SessionID   ID  `json:"session_id,omitempty"`
	QueueID     ID  `json:"queue_id"`
	NodeID      ID  `json:"node_id"`
	ScreenIndex int `json:"screen_index"`
}

type AnswerSubmission struct {
	LearnerID        ID     `json:"learner_id,omitempty"`
	CourseID         ID     `json:"course_id,omitempty"`
	SessionID        ID     `json:"session_id,omitempty"`
	QueueID          ID     `json:"queue_id,omitempty"`
	NodeID           ID     `json:"node_id"`
	KnowledgePointID ID     `json:"knowledge_point_id"`
	ProblemID        ID     `json:"problem_id"`
	Answer           string `json:"answer"`
}

type AnswerEvaluation struct {
	Satisfactory bool       `json:"satisfactory"`
	Feedback     string     `json:"feedback,omitempty"`
	Hint         string     `json:"hint,omitempty"`
	Evaluator    string     `json:"evaluator"`
	AgentTrace   AgentTrace `json:"agent_trace,omitempty"`
}

type TutorQuestion struct {
	LearnerID   ID     `json:"learner_id,omitempty"`
	CourseID    ID     `json:"course_id,omitempty"`
	SessionID   ID     `json:"session_id,omitempty"`
	QueueID     ID     `json:"queue_id,omitempty"`
	NodeID      ID     `json:"node_id,omitempty"`
	ScreenIndex int    `json:"screen_index,omitempty"`
	Question    string `json:"question"`
}

type TutorAnswer struct {
	Answer     string     `json:"answer"`
	Tutor      string     `json:"tutor"`
	AgentTrace AgentTrace `json:"agent_trace,omitempty"`
}

type jsonMap map[string]any

func NewLearnerProfile(id ID) LearnerProfile {
	return LearnerProfile{
		LearnerID: id,
		Mastery:   map[ID]MasteryRecord{},
		Reviews:   map[ID]ReviewRecord{},
		Queues:    map[ID]LessonQueue{},
		Notes:     map[ID][]LearnerNote{},
		Metadata:  map[string]any{},
	}
}
