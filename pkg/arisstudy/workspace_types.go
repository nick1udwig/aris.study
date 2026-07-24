package arisstudy

import "time"

type ActivityAttemptStatus string

const (
	AttemptActive    ActivityAttemptStatus = "active"
	AttemptCompleted ActivityAttemptStatus = "completed"
	AttemptAbandoned ActivityAttemptStatus = "abandoned"
)

type ActivityAttempt struct {
	ID                ID                    `json:"id"`
	LearnerID         ID                    `json:"learner_id"`
	ActivityID        ID                    `json:"activity_id"`
	ActivityVersion   string                `json:"activity_version"`
	Definition        ActivityDefinition    `json:"definition"`
	CourseID          ID                    `json:"course_id,omitempty"`
	SessionID         ID                    `json:"session_id,omitempty"`
	SourcePacketID    ID                    `json:"source_packet_id,omitempty"`
	Status            ActivityAttemptStatus `json:"status"`
	CurrentStageIndex int                   `json:"current_stage_index"`
	AssistanceCost    int                   `json:"assistance_cost"`
	StartedAt         time.Time             `json:"started_at"`
	CompletedAt       time.Time             `json:"completed_at,omitempty"`
	StageAvailableAt  time.Time             `json:"stage_available_at,omitempty"`
}

type StageSubmission struct {
	ID                 ID         `json:"id"`
	AttemptID          ID         `json:"attempt_id"`
	StageID            ID         `json:"stage_id"`
	Response           string     `json:"response,omitempty"`
	ArtifactRevisionID ID         `json:"artifact_revision_id,omitempty"`
	DialogueID         ID         `json:"dialogue_id,omitempty"`
	Citations          []Citation `json:"citations,omitempty"`
	AssistanceCost     int        `json:"assistance_cost"`
	DurationMS         int64      `json:"duration_ms,omitempty"`
	SubmittedAt        time.Time  `json:"submitted_at"`
}

type Artifact struct {
	ID                ID        `json:"id"`
	LearnerID         ID        `json:"learner_id"`
	AttemptID         ID        `json:"attempt_id"`
	Kind              string    `json:"kind"`
	Title             string    `json:"title"`
	CurrentRevisionID ID        `json:"current_revision_id"`
	CreatedAt         time.Time `json:"created_at"`
}

type ArtifactRevision struct {
	ID               ID         `json:"id"`
	ArtifactID       ID         `json:"artifact_id"`
	ParentRevisionID ID         `json:"parent_revision_id,omitempty"`
	StageID          ID         `json:"stage_id,omitempty"`
	Body             string     `json:"body"`
	Citations        []Citation `json:"citations,omitempty"`
	ContentHash      string     `json:"content_hash"`
	CreatedAt        time.Time  `json:"created_at"`
}

type ArtifactWithRevisions struct {
	Artifact  Artifact           `json:"artifact"`
	Revisions []ArtifactRevision `json:"revisions"`
}

type DialogueRole string

const (
	DialogueLearner DialogueRole = "learner"
	DialogueTutor   DialogueRole = "tutor"
	DialogueSystem  DialogueRole = "system"
)

type DialogueSession struct {
	ID             ID             `json:"id"`
	LearnerID      ID             `json:"learner_id"`
	AttemptID      ID             `json:"attempt_id,omitempty"`
	SourcePacketID ID             `json:"source_packet_id,omitempty"`
	Mode           string         `json:"mode"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	ClosedAt       time.Time      `json:"closed_at,omitempty"`
	Turns          []DialogueTurn `json:"turns,omitempty"`
}

type DialogueTurn struct {
	ID         ID           `json:"id"`
	DialogueID ID           `json:"dialogue_id"`
	Role       DialogueRole `json:"role"`
	Content    string       `json:"content"`
	Citations  []Citation   `json:"citations,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
}

type AssessmentJobStatus string

const (
	AssessmentQueued    AssessmentJobStatus = "queued"
	AssessmentRunning   AssessmentJobStatus = "running"
	AssessmentCompleted AssessmentJobStatus = "completed"
	AssessmentFailed    AssessmentJobStatus = "failed"
	AssessmentReview    AssessmentJobStatus = "needs_review"
)

const (
	assessmentKindFormative      = "formative"
	assessmentKindStudioBlind    = "blind"
	assessmentKindStudioTransfer = "transfer"
	assessmentKindReadingAfter   = "reading_after"
	assessmentKindReadingDelayed = "reading_delayed"
)

type CriterionAssessment struct {
	CriterionID ID              `json:"criterion_id"`
	Outcome     EvidenceOutcome `json:"outcome"`
	Score       float64         `json:"score"`
	Confidence  float64         `json:"confidence"`
	Feedback    string          `json:"feedback"`
	Evidence    []Citation      `json:"evidence,omitempty"`
}

type AssessmentResult struct {
	OverallScore  float64               `json:"overall_score"`
	Confidence    float64               `json:"confidence"`
	Ambiguous     bool                  `json:"ambiguous,omitempty"`
	Abstained     bool                  `json:"abstained,omitempty"`
	Summary       string                `json:"summary"`
	Criteria      []CriterionAssessment `json:"criteria"`
	Assessor      string                `json:"assessor"`
	PolicyVersion string                `json:"policy_version"`
}

type AssessmentJob struct {
	ID                 ID                  `json:"id"`
	LearnerID          ID                  `json:"learner_id"`
	AttemptID          ID                  `json:"attempt_id"`
	ArtifactRevisionID ID                  `json:"artifact_revision_id"`
	StageID            ID                  `json:"stage_id"`
	Kind               string              `json:"kind"`
	Rubric             StructuredRubric    `json:"rubric"`
	Status             AssessmentJobStatus `json:"status"`
	WorkerID           string              `json:"worker_id,omitempty"`
	Result             *AssessmentResult   `json:"result,omitempty"`
	Error              string              `json:"error,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	StartedAt          time.Time           `json:"started_at,omitempty"`
	CompletedAt        time.Time           `json:"completed_at,omitempty"`
	AttemptCount       int                 `json:"attempt_count"`
	AvailableAt        time.Time           `json:"available_at,omitempty"`
	LeaseExpiresAt     time.Time           `json:"lease_expires_at,omitempty"`
	FeedbackWithheld   bool                `json:"feedback_withheld,omitempty"`
}

type StartActivityAttemptRequest struct {
	ActivityID      ID     `json:"activity_id"`
	ActivityVersion string `json:"activity_version"`
	SessionID       ID     `json:"session_id,omitempty"`
}

type SubmitActivityStageRequest struct {
	StageID            ID         `json:"stage_id"`
	Response           string     `json:"response,omitempty"`
	ArtifactRevisionID ID         `json:"artifact_revision_id,omitempty"`
	DialogueID         ID         `json:"dialogue_id,omitempty"`
	Citations          []Citation `json:"citations,omitempty"`
	AssistanceCost     int        `json:"assistance_cost,omitempty"`
	DurationMS         int64      `json:"duration_ms,omitempty"`
}

type CreateArtifactRequest struct {
	AttemptID ID         `json:"attempt_id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	StageID   ID         `json:"stage_id,omitempty"`
	Body      string     `json:"body"`
	Citations []Citation `json:"citations,omitempty"`
}

type ReviseArtifactRequest struct {
	ParentRevisionID ID         `json:"parent_revision_id"`
	StageID          ID         `json:"stage_id,omitempty"`
	Body             string     `json:"body"`
	Citations        []Citation `json:"citations,omitempty"`
}

type StartDialogueRequest struct {
	AttemptID ID     `json:"attempt_id,omitempty"`
	Mode      string `json:"mode"`
}

type AddDialogueTurnRequest struct {
	Role      DialogueRole `json:"role"`
	Content   string       `json:"content"`
	Citations []Citation   `json:"citations,omitempty"`
}

type QueueAssessmentRequest struct {
	AttemptID          ID     `json:"attempt_id"`
	ArtifactRevisionID ID     `json:"artifact_revision_id"`
	Kind               string `json:"kind,omitempty"`
}

type ActivityStageSubmittedPayload struct {
	Submission     StageSubmission `json:"submission"`
	NextStageIndex int             `json:"next_stage_index"`
}

type ActivityAttemptCompletedPayload struct {
	AttemptID      ID              `json:"attempt_id"`
	AssessmentJobs []AssessmentJob `json:"assessment_jobs,omitempty"`
}

type ArtifactRevisionCreatedPayload struct {
	Artifact Artifact         `json:"artifact"`
	Revision ArtifactRevision `json:"revision"`
}

type DialogueTurnAddedPayload struct {
	Turn DialogueTurn `json:"turn"`
}

type ActivityAssessedPayload struct {
	JobID        ID                           `json:"job_id"`
	AttemptID    ID                           `json:"attempt_id"`
	RevisionID   ID                           `json:"revision_id"`
	Result       AssessmentResult             `json:"result"`
	Evidence     []EvidenceObservationPayload `json:"evidence,omitempty"`
	WorkerID     string                       `json:"worker_id,omitempty"`
	AttemptCount int                          `json:"attempt_count,omitempty"`
}

type AssessmentFailedPayload struct {
	JobID        ID     `json:"job_id"`
	Error        string `json:"error"`
	WorkerID     string `json:"worker_id,omitempty"`
	AttemptCount int    `json:"attempt_count,omitempty"`
}

type AssessmentRetryScheduledPayload struct {
	JobID        ID        `json:"job_id"`
	WorkerID     string    `json:"worker_id"`
	AttemptCount int       `json:"attempt_count"`
	Error        string    `json:"error"`
	AvailableAt  time.Time `json:"available_at"`
}

type AssessmentAdjudicatedPayload struct {
	Adjudication AssessmentAdjudication       `json:"adjudication"`
	Evidence     []EvidenceObservationPayload `json:"evidence,omitempty"`
}
