package aristutor

import "time"

type ID string

const CourseSchemaVersion = 2

type Course struct {
	SchemaVersion    int                  `json:"schema_version"`
	ID               ID                   `json:"id"`
	ReleaseID        ID                   `json:"release_id"`
	Title            string               `json:"title"`
	Description      string               `json:"description,omitempty"`
	Source           string               `json:"source,omitempty"`
	MediaAssets      []MediaAsset         `json:"media_assets,omitempty"`
	Capabilities     []Capability         `json:"capabilities"`
	Activities       []ActivityDefinition `json:"activities"`
	Nodes            []LessonNode         `json:"nodes"`
	Edges            []Edge               `json:"edges"`
	InterCourseEdges []InterCourseEdge    `json:"inter_course_edges,omitempty"`
}

type LessonNode struct {
	ID              ID               `json:"id"`
	Title           string           `json:"title"`
	Summary         string           `json:"summary,omitempty"`
	Media           []MediaReference `json:"media,omitempty"`
	KnowledgePoints []KnowledgePoint `json:"knowledge_points"`
	Tags            []string         `json:"tags,omitempty"`
}

type KnowledgePoint struct {
	ID               ID               `json:"id"`
	Title            string           `json:"title"`
	Exposition       string           `json:"exposition"`
	Example          string           `json:"example"`
	Examples         []string         `json:"examples,omitempty"`
	Problems         []Problem        `json:"problems,omitempty"`
	Media            []MediaReference `json:"media,omitempty"`
	ExampleMedia     []ExampleMedia   `json:"example_media,omitempty"`
	KeyPrerequisites []ID             `json:"key_prerequisites,omitempty"`
}

type CapabilityType string

const CapabilityKnowledgePoint CapabilityType = "knowledge_point"

// CapabilityRef is the stable identity used by evidence. ReleaseID freezes the
// meaning of a knowledge point even when a later course release reuses its
// author-facing ID.
type CapabilityRef struct {
	CourseID     ID `json:"course_id"`
	ReleaseID    ID `json:"release_id"`
	CapabilityID ID `json:"capability_id"`
}

func (reference CapabilityRef) QualifiedID() string {
	return string(reference.CourseID) + "::" + string(reference.ReleaseID) + "::" + string(reference.CapabilityID)
}

type Capability struct {
	Ref        CapabilityRef  `json:"ref"`
	Type       CapabilityType `json:"type"`
	Title      string         `json:"title"`
	RollupNode NodeRef        `json:"rollup_node"`
}

type EvidenceOutcome string

const (
	EvidenceSatisfactory   EvidenceOutcome = "satisfactory"
	EvidenceUnsatisfactory EvidenceOutcome = "unsatisfactory"
	EvidenceAmbiguous      EvidenceOutcome = "ambiguous"
	EvidenceAbstained      EvidenceOutcome = "abstained"
)

type NoveltyClass string

const (
	NoveltyAcquisition NoveltyClass = "acquisition"
	NoveltyRetrieval   NoveltyClass = "retrieval"
	NoveltyTransfer    NoveltyClass = "transfer"
	NoveltyDiagnostic  NoveltyClass = "diagnostic"
)

type CriterionJudgment struct {
	Criterion  string          `json:"criterion"`
	Outcome    EvidenceOutcome `json:"outcome"`
	Score      float64         `json:"score"`
	Feedback   string          `json:"feedback,omitempty"`
	Confidence float64         `json:"confidence"`
	Ambiguous  bool            `json:"ambiguous,omitempty"`
}

type EvidenceObservation struct {
	ID                  ID              `json:"id"`
	EventID             ID              `json:"event_id"`
	LearnerID           ID              `json:"learner_id"`
	Capability          CapabilityRef   `json:"capability"`
	RollupNode          NodeRef         `json:"rollup_node"`
	Criterion           string          `json:"criterion"`
	Outcome             EvidenceOutcome `json:"outcome"`
	Score               float64         `json:"score"`
	CriterionFeedback   string          `json:"criterion_feedback,omitempty"`
	ActivityID          ID              `json:"activity_id"`
	ActivityVersion     string          `json:"activity_version"`
	ContentVersion      string          `json:"content_version"`
	Independent         bool            `json:"independent"`
	AssistanceCost      int             `json:"assistance_cost"`
	RetrievalDelayHours float64         `json:"retrieval_delay_hours,omitempty"`
	Novelty             NoveltyClass    `json:"novelty"`
	Fresh               bool            `json:"fresh"`
	LatencyMS           int64           `json:"latency_ms,omitempty"`
	Assessor            string          `json:"assessor"`
	AssessorConfidence  float64         `json:"assessor_confidence"`
	Ambiguous           bool            `json:"ambiguous,omitempty"`
	Abstained           bool            `json:"abstained,omitempty"`
	PolicyVersion       string          `json:"policy_version"`
	Eligible            bool            `json:"eligible"`
	ObservedAt          time.Time       `json:"observed_at"`
}

type EvidenceObservationPayload struct {
	Capability          CapabilityRef   `json:"capability"`
	RollupNode          NodeRef         `json:"rollup_node"`
	Criterion           string          `json:"criterion"`
	Outcome             EvidenceOutcome `json:"outcome"`
	Score               float64         `json:"score"`
	CriterionFeedback   string          `json:"criterion_feedback,omitempty"`
	ActivityID          ID              `json:"activity_id"`
	ActivityVersion     string          `json:"activity_version"`
	ContentVersion      string          `json:"content_version"`
	Independent         bool            `json:"independent"`
	AssistanceCost      int             `json:"assistance_cost"`
	RetrievalDelayHours float64         `json:"retrieval_delay_hours,omitempty"`
	Novelty             NoveltyClass    `json:"novelty"`
	Fresh               bool            `json:"fresh"`
	LatencyMS           int64           `json:"latency_ms,omitempty"`
	Assessor            string          `json:"assessor"`
	AssessorConfidence  float64         `json:"assessor_confidence"`
	Ambiguous           bool            `json:"ambiguous,omitempty"`
	Abstained           bool            `json:"abstained,omitempty"`
	PolicyVersion       string          `json:"policy_version"`
	Eligible            bool            `json:"eligible"`
}

type EvidenceFilter struct {
	LearnerID    ID
	CourseID     ID
	ReleaseID    ID
	CapabilityID ID
	ActivityID   ID
	Independent  *bool
	Eligible     *bool
	Limit        int
}

type CriterionMastery struct {
	Criterion                string          `json:"criterion"`
	EvidenceCount            int             `json:"evidence_count"`
	EligibleEvidenceCount    int             `json:"eligible_evidence_count"`
	IndependentEvidenceCount int             `json:"independent_evidence_count"`
	CoachedEvidenceCount     int             `json:"coached_evidence_count"`
	IndependentEstimate      float64         `json:"independent_estimate"`
	CoachedEstimate          float64         `json:"coached_estimate"`
	Confidence               float64         `json:"confidence"`
	LastOutcome              EvidenceOutcome `json:"last_outcome"`
	LastObservedAt           time.Time       `json:"last_observed_at"`
}

type CapabilityMasteryRecord struct {
	Capability                CapabilityRef               `json:"capability"`
	RollupNode                NodeRef                     `json:"rollup_node"`
	Criteria                  map[string]CriterionMastery `json:"criteria"`
	EvidenceCount             int                         `json:"evidence_count"`
	EligibleEvidenceCount     int                         `json:"eligible_evidence_count"`
	AcquisitionEvidenceCount  int                         `json:"acquisition_evidence_count"`
	RetentionEvidenceCount    int                         `json:"retention_evidence_count"`
	TransferEvidenceCount     int                         `json:"transfer_evidence_count"`
	FluencyEvidenceCount      int                         `json:"fluency_evidence_count"`
	IndependenceEvidenceCount int                         `json:"independence_evidence_count"`
	Acquisition               float64                     `json:"acquisition"`
	Retention                 float64                     `json:"retention"`
	Transfer                  float64                     `json:"transfer"`
	Fluency                   float64                     `json:"fluency"`
	Independence              float64                     `json:"independence"`
	Confidence                float64                     `json:"confidence"`
	NeedsCleanConfirmation    bool                        `json:"needs_clean_confirmation"`
	Certified                 bool                        `json:"certified"`
	Durable                   bool                        `json:"durable"`
	NextReviewAt              time.Time                   `json:"next_review_at,omitempty"`
	LastObservedAt            time.Time                   `json:"last_observed_at"`
	LastIndependentAt         time.Time                   `json:"last_independent_at,omitempty"`
	LastAssistedAt            time.Time                   `json:"last_assisted_at,omitempty"`
	EvidenceIDs               []ID                        `json:"evidence_ids"`
}

type ProblemType string

const (
	ProblemWritten        ProblemType = "written"
	ProblemMultipleChoice ProblemType = "multiple_choice"
)

type Problem struct {
	ID                ID               `json:"id"`
	Type              ProblemType      `json:"type"`
	Prompt            string           `json:"prompt"`
	Choices           []Choice         `json:"choices,omitempty"`
	CorrectAnswer     string           `json:"correct_answer,omitempty"`
	Rubric            string           `json:"rubric,omitempty"`
	SampleAnswer      string           `json:"sample_answer,omitempty"`
	Media             []MediaReference `json:"media,omitempty"`
	ReservedForReview *bool            `json:"reserved_for_review"`
}

type MediaKind string

const (
	MediaImage       MediaKind = "image"
	MediaVideo       MediaKind = "video"
	MediaAudio       MediaKind = "audio"
	MediaInteractive MediaKind = "interactive"
)

type MediaAsset struct {
	ID              ID             `json:"id"`
	Kind            MediaKind      `json:"kind"`
	Src             string         `json:"src"`
	MIMEType        string         `json:"mime_type,omitempty"`
	Alt             string         `json:"alt,omitempty"`
	Caption         string         `json:"caption,omitempty"`
	PosterAssetID   ID             `json:"poster_asset_id,omitempty"`
	FallbackAssetID ID             `json:"fallback_asset_id,omitempty"`
	Transcript      string         `json:"transcript,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}

type MediaReference struct {
	AssetID      ID     `json:"asset_id"`
	Role         string `json:"role,omitempty"`
	Caption      string `json:"caption,omitempty"`
	Presentation string `json:"presentation,omitempty"`
}

type ExampleMedia struct {
	ExampleIndex int              `json:"example_index"`
	Media        []MediaReference `json:"media"`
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

// NodeRef names a node without assuming that node IDs alone are sufficient to
// identify content across a catalog. Learner projections currently use bare
// node IDs, so the loaded catalog also enforces catalog-wide node-ID
// uniqueness until those projections are migrated to qualified keys.
type NodeRef struct {
	CourseID ID `json:"course_id"`
	NodeID   ID `json:"node_id"`
}

// InterCourseEdge is declared by exactly one of its endpoint courses and is
// assembled with ordinary course edges into the runtime curriculum graph.
// Courses may remain disconnected when their subjects have no justified link.
type InterCourseEdge struct {
	From     NodeRef        `json:"from"`
	To       NodeRef        `json:"to"`
	Kind     EdgeKind       `json:"kind"`
	Weight   float64        `json:"weight,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type LearnerProfile struct {
	LearnerID          ID                                 `json:"learner_id"`
	TenantID           ID                                 `json:"tenant_id"`
	Interests          []string                           `json:"interests,omitempty"`
	Constraints        []string                           `json:"constraints,omitempty"`
	Mastery            map[ID]MasteryRecord               `json:"mastery"`
	CapabilityMastery  map[string]CapabilityMasteryRecord `json:"capability_mastery"`
	LearningContract   LearningContract                   `json:"learning_contract"`
	Reviews            map[ID]ReviewRecord                `json:"reviews"`
	Queues             map[ID]LessonQueue                 `json:"queues"`
	Notes              map[ID][]LearnerNote               `json:"notes,omitempty"`
	Diagnostics        map[ID]DiagnosticRecord            `json:"diagnostics,omitempty"`
	Remediations       map[ID]RemediationCase             `json:"remediations,omitempty"`
	LessonBets         map[ID]LessonBet                   `json:"lesson_bets,omitempty"`
	ProblemCompletions []ProblemCompletion                `json:"problem_completions,omitempty"`
	Rewards            RewardState                        `json:"rewards"`
	Metadata           map[string]any                     `json:"metadata,omitempty"`
}

type Session struct {
	ID        ID        `json:"id"`
	LearnerID ID        `json:"learner_id"`
	CourseID  ID        `json:"course_id"`
	Seed      int64     `json:"seed"`
	StartedAt time.Time `json:"started_at"`
}

type MasteryRecord struct {
	IsMastered        bool       `json:"is_mastered"`
	UpdatedAt         time.Time  `json:"updated_at"`
	Attempts          int        `json:"attempts,omitempty"`
	Correct           int        `json:"correct,omitempty"`
	LastFailure       *time.Time `json:"last_failure,omitempty"`
	AverageDurationMS int64      `json:"average_duration_ms,omitempty"`
	TimedAttempts     int        `json:"timed_attempts,omitempty"`
	Fluent            bool       `json:"fluent,omitempty"`
	Confidence        float64    `json:"confidence,omitempty"`
	Provisional       bool       `json:"provisional,omitempty"`
	EvidenceIDs       []ID       `json:"evidence_ids,omitempty"`
	CapabilityIDs     []string   `json:"capability_ids,omitempty"`
	ProjectionVersion string     `json:"projection_version,omitempty"`
}

type DiagnosticRecord struct {
	CourseID          ID          `json:"course_id"`
	Status            string      `json:"status"`
	StartedAt         time.Time   `json:"started_at"`
	CompletedAt       time.Time   `json:"completed_at,omitempty"`
	QuestionsAnswered int         `json:"questions_answered"`
	MaxQuestions      int         `json:"max_questions"`
	Tested            map[ID]bool `json:"tested,omitempty"`
	Passed            map[ID]bool `json:"passed,omitempty"`
}

type RemediationStatus string

const (
	RemediationOpen      RemediationStatus = "open"
	RemediationRecovered RemediationStatus = "recovered"
	RemediationEscalated RemediationStatus = "escalated"
	RemediationResolved  RemediationStatus = "resolved"
)

type RemediationResolutionKind string

const (
	ResolutionAlternateRepresentation RemediationResolutionKind = "alternate_representation"
	ResolutionPrerequisiteSplit       RemediationResolutionKind = "prerequisite_split"
	ResolutionContentDefect           RemediationResolutionKind = "content_defect"
	ResolutionEvaluatorDispute        RemediationResolutionKind = "evaluator_dispute"
	ResolutionHumanReview             RemediationResolutionKind = "human_review"
	ResolutionTemporaryBypass         RemediationResolutionKind = "temporary_bypass"
	ResolutionRecovered               RemediationResolutionKind = "recovered"
	ResolutionCurriculumMigration     RemediationResolutionKind = "curriculum_migration"
)

// RemediationCase is the durable feedback loop created after repeated,
// localized failure. Prerequisites can live in other courses; their qualified
// references let one remediation plan span a connected curriculum graph.
type RemediationCase struct {
	ID                     ID                        `json:"id"`
	Target                 NodeRef                   `json:"target"`
	KnowledgePointID       ID                        `json:"knowledge_point_id,omitempty"`
	Status                 RemediationStatus         `json:"status"`
	TriggerReason          string                    `json:"trigger_reason,omitempty"`
	TriggerFailureCount    int                       `json:"trigger_failure_count"`
	Prerequisites          []NodeRef                 `json:"prerequisites,omitempty"`
	CompletedPrerequisites map[string]bool           `json:"completed_prerequisites,omitempty"`
	RetestAttempts         int                       `json:"retest_attempts,omitempty"`
	LastOutcome            string                    `json:"last_outcome,omitempty"`
	TriggeredAt            time.Time                 `json:"triggered_at"`
	UpdatedAt              time.Time                 `json:"updated_at"`
	CompletedAt            time.Time                 `json:"completed_at,omitempty"`
	OwnerID                ID                        `json:"owner_id"`
	NextAction             string                    `json:"next_action"`
	ResolutionKind         RemediationResolutionKind `json:"resolution_kind,omitempty"`
	ResolutionRationale    string                    `json:"resolution_rationale,omitempty"`
	ResolvedBy             ID                        `json:"resolved_by,omitempty"`
	ResolvedAt             time.Time                 `json:"resolved_at,omitempty"`
	Replacement            *NodeRef                  `json:"replacement,omitempty"`
	BypassUntil            time.Time                 `json:"bypass_until,omitempty"`
}

type RewardState struct {
	ExperiencePoints int    `json:"experience_points"`
	CurrentStreak    int    `json:"current_streak"`
	LongestStreak    int    `json:"longest_streak"`
	LastPracticeDate string `json:"last_practice_date,omitempty"`
}

type ReviewRecord struct {
	NodeID          ID        `json:"node_id"`
	DueAt           time.Time `json:"due_at"`
	SuccessfulReps  int       `json:"successful_reps"`
	EffectiveReps   float64   `json:"effective_reps,omitempty"`
	ImplicitReps    float64   `json:"implicit_reps,omitempty"`
	IntervalHours   float64   `json:"interval_hours,omitempty"`
	EaseFactor      float64   `json:"ease_factor,omitempty"`
	Lapses          int       `json:"lapses,omitempty"`
	LastScore       float64   `json:"last_score,omitempty"`
	LastLookedUp    bool      `json:"last_looked_up,omitempty"`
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
	Type          QueueItemType `json:"type"`
	NodeID        ID            `json:"node_id"`
	Reason        string        `json:"reason"`
	ReviewOf      []ID          `json:"review_of,omitempty"`
	RemediationID ID            `json:"remediation_id,omitempty"`
	AgentRank     int           `json:"agent_rank,omitempty"`
	DebugForce    bool          `json:"debug_force,omitempty"`
}

type QueueItemType string

const (
	QueueLesson     QueueItemType = "lesson"
	QueueReview     QueueItemType = "review"
	QueueRemedy     QueueItemType = "remedy"
	QueueRetest     QueueItemType = "retest"
	QueueDiagnostic QueueItemType = "diagnostic"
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
	EventLearnerCreated             EventType = "learner_created"
	EventSessionStarted             EventType = "session_started"
	EventQueuePlanned               EventType = "queue_planned"
	EventContentServed              EventType = "content_served"
	EventWorkProgressed             EventType = "work_progressed"
	EventLessonBetStarted           EventType = "lesson_bet_started"
	EventProblemAnswered            EventType = "problem_answered"
	EventAssistanceRecorded         EventType = "assistance_recorded"
	EventTutorAsked                 EventType = "tutor_asked"
	EventPageReported               EventType = "page_reported"
	EventLessonCompleted            EventType = "lesson_completed"
	EventLessonFailed               EventType = "lesson_failed"
	EventReviewCompleted            EventType = "review_completed"
	EventDiagnosticStarted          EventType = "diagnostic_started"
	EventDiagnosticAnswered         EventType = "diagnostic_answered"
	EventDiagnosticCancelled        EventType = "diagnostic_cancelled"
	EventRemediationStarted         EventType = "remediation_started"
	EventRemediationResolved        EventType = "remediation_resolved"
	EventContentReportStatusChanged EventType = "content_report_status_changed"
	EventNoteAdded                  EventType = "note_added"
	EventLearningContractUpdated    EventType = "learning_contract_updated"
	EventTodayPlanOverridden        EventType = "today_plan_overridden"
	EventActivityAttemptStarted     EventType = "activity_attempt_started"
	EventActivityStageSubmitted     EventType = "activity_stage_submitted"
	EventActivityAttemptCompleted   EventType = "activity_attempt_completed"
	EventArtifactRevisionCreated    EventType = "artifact_revision_created"
	EventDialogueStarted            EventType = "dialogue_started"
	EventDialogueTurnAdded          EventType = "dialogue_turn_added"
	EventAssessmentQueued           EventType = "assessment_queued"
	EventActivityAssessed           EventType = "activity_assessed"
	EventAssessmentFailed           EventType = "assessment_failed"
	EventAssessmentAdjudicated      EventType = "assessment_adjudicated"
	EventReadingAnnotationAdded     EventType = "reading_annotation_added"
	EventAssessmentRetryScheduled   EventType = "assessment_retry_scheduled"
	EventStudyAssigned              EventType = "study_assigned"
	EventStudyWithdrawn             EventType = "study_withdrawn"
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

type LearnerCreatedPayload struct {
	TenantID ID `json:"tenant_id"`
}

type LearningContractUpdatedPayload struct {
	Contract LearningContract `json:"contract"`
}

type LessonCompletedPayload struct {
	Correct              int   `json:"correct"`
	Total                int   `json:"total"`
	Attempts             int   `json:"attempts,omitempty"`
	Mistakes             int   `json:"mistakes,omitempty"`
	TrailingSatisfactory int   `json:"trailing_satisfactory,omitempty"`
	AverageDurationMS    int64 `json:"average_duration_ms,omitempty"`
	TimedAttempts        int   `json:"timed_attempts,omitempty"`
	RemediationID        ID    `json:"remediation_id,omitempty"`
}

type LessonFailedPayload struct {
	KnowledgePointID ID     `json:"knowledge_point_id,omitempty"`
	Reason           string `json:"reason,omitempty"`
	RemediationID    ID     `json:"remediation_id,omitempty"`
}

type ProblemAnsweredPayload struct {
	QueueID          ID                           `json:"queue_id,omitempty"`
	KnowledgePointID ID                           `json:"knowledge_point_id"`
	ProblemID        ID                           `json:"problem_id"`
	Answer           string                       `json:"answer"`
	Satisfactory     bool                         `json:"satisfactory"`
	Feedback         string                       `json:"feedback,omitempty"`
	Hint             string                       `json:"hint,omitempty"`
	Evaluator        string                       `json:"evaluator,omitempty"`
	DurationMS       int64                        `json:"duration_ms,omitempty"`
	ContentVersion   string                       `json:"content_version,omitempty"`
	PracticeMode     string                       `json:"practice_mode,omitempty"`
	Evidence         []EvidenceObservationPayload `json:"evidence,omitempty"`
}

type AssistanceKind string

const (
	AssistanceClarifyGoal       AssistanceKind = "clarify_goal"
	AssistanceSelfExplanation   AssistanceKind = "self_explanation_prompt"
	AssistanceRepresentation    AssistanceKind = "representation_cue"
	AssistancePartialStep       AssistanceKind = "partial_step"
	AssistanceWorkedExample     AssistanceKind = "worked_example"
	AssistanceReferenceOpened   AssistanceKind = "reference_opened"
	AssistanceTutorDialogue     AssistanceKind = "tutor_dialogue"
	AssistanceEvaluatorHint     AssistanceKind = "evaluator_hint"
	AssistanceSourceSegmentOpen AssistanceKind = "source_segment_opened"
)

// AssistanceEvent is immutable, attempt-scoped evidence that distinguishes
// coached performance from independent performance.
type AssistanceEvent struct {
	ID               ID             `json:"id"`
	EventID          ID             `json:"event_id"`
	LearnerID        ID             `json:"learner_id"`
	CourseID         ID             `json:"course_id"`
	SessionID        ID             `json:"session_id,omitempty"`
	QueueID          ID             `json:"queue_id"`
	NodeID           ID             `json:"node_id"`
	KnowledgePointID ID             `json:"knowledge_point_id,omitempty"`
	ProblemID        ID             `json:"problem_id,omitempty"`
	Kind             AssistanceKind `json:"kind"`
	Level            int            `json:"level"`
	Target           string         `json:"target,omitempty"`
	ContentRevealed  bool           `json:"content_revealed,omitempty"`
	Actor            string         `json:"actor"`
	ContentVersion   string         `json:"content_version,omitempty"`
	At               time.Time      `json:"at"`
}

type AssistanceRequest struct {
	LearnerID        ID             `json:"learner_id,omitempty"`
	CourseID         ID             `json:"course_id,omitempty"`
	SessionID        ID             `json:"session_id,omitempty"`
	QueueID          ID             `json:"queue_id"`
	NodeID           ID             `json:"node_id"`
	KnowledgePointID ID             `json:"knowledge_point_id,omitempty"`
	ProblemID        ID             `json:"problem_id,omitempty"`
	Kind             AssistanceKind `json:"kind"`
	Level            int            `json:"level"`
	Target           string         `json:"target,omitempty"`
	ContentRevealed  bool           `json:"content_revealed,omitempty"`
}

type AssistanceRecordedPayload struct {
	QueueID          ID             `json:"queue_id"`
	KnowledgePointID ID             `json:"knowledge_point_id,omitempty"`
	ProblemID        ID             `json:"problem_id,omitempty"`
	Kind             AssistanceKind `json:"kind"`
	Level            int            `json:"level"`
	Target           string         `json:"target,omitempty"`
	ContentRevealed  bool           `json:"content_revealed,omitempty"`
	Actor            string         `json:"actor"`
	ContentVersion   string         `json:"content_version,omitempty"`
}

const PracticeModeLessonBet = "lesson_bet"

type WorkProgressPayload struct {
	QueueID     ID  `json:"queue_id"`
	ScreenIndex int `json:"screen_index"`
}

type ContentServedPayload struct {
	QueueID  ID                `json:"queue_id"`
	Versions map[string]string `json:"versions"`
}

type TutorAskedPayload struct {
	QueueID          ID     `json:"queue_id,omitempty"`
	KnowledgePointID ID     `json:"knowledge_point_id,omitempty"`
	ProblemID        ID     `json:"problem_id,omitempty"`
	Question         string `json:"question"`
	Answer           string `json:"answer"`
	ScreenIndex      int    `json:"screen_index,omitempty"`
	Tutor            string `json:"tutor,omitempty"`
	ContentVersion   string `json:"content_version,omitempty"`
}

type ReviewCompletedPayload struct {
	Correct                 int   `json:"correct"`
	Total                   int   `json:"total"`
	Attempts                int   `json:"attempts,omitempty"`
	Mistakes                int   `json:"mistakes,omitempty"`
	TrailingSatisfactory    int   `json:"trailing_satisfactory,omitempty"`
	LookedUp                bool  `json:"looked_up,omitempty"`
	AverageDurationMS       int64 `json:"average_duration_ms,omitempty"`
	TimedAttempts           int   `json:"timed_attempts,omitempty"`
	AutomaticityThresholdMS int64 `json:"automaticity_threshold_ms,omitempty"`
	RemediationID           ID    `json:"remediation_id,omitempty"`
}

type RemediationStartedPayload struct {
	CaseID              ID        `json:"case_id"`
	Target              NodeRef   `json:"target"`
	KnowledgePointID    ID        `json:"knowledge_point_id,omitempty"`
	TriggerReason       string    `json:"trigger_reason,omitempty"`
	TriggerFailureCount int       `json:"trigger_failure_count"`
	Prerequisites       []NodeRef `json:"prerequisites,omitempty"`
}

type RemediationResolutionRequest struct {
	LearnerID   ID                        `json:"learner_id"`
	Kind        RemediationResolutionKind `json:"kind"`
	OwnerID     ID                        `json:"owner_id"`
	NextAction  string                    `json:"next_action"`
	Rationale   string                    `json:"rationale"`
	Replacement *NodeRef                  `json:"replacement,omitempty"`
	BypassUntil time.Time                 `json:"bypass_until,omitempty"`
}

type RemediationResolvedPayload struct {
	CaseID      ID                        `json:"case_id"`
	Kind        RemediationResolutionKind `json:"kind"`
	OwnerID     ID                        `json:"owner_id"`
	NextAction  string                    `json:"next_action"`
	Rationale   string                    `json:"rationale"`
	ResolvedBy  ID                        `json:"resolved_by"`
	Replacement *NodeRef                  `json:"replacement,omitempty"`
	BypassUntil time.Time                 `json:"bypass_until,omitempty"`
}

type ContentReportStatusChangedPayload struct {
	ReportID   ID     `json:"report_id"`
	Status     string `json:"status"`
	Resolution string `json:"resolution,omitempty"`
}

type DiagnosticStartedPayload struct {
	MaxQuestions int `json:"max_questions"`
}

type DiagnosticAnsweredPayload struct {
	Passed            bool  `json:"passed"`
	AverageDurationMS int64 `json:"average_duration_ms,omitempty"`
	TimedAttempts     int   `json:"timed_attempts,omitempty"`
	Complete          bool  `json:"complete,omitempty"`
}

type ProblemAttemptStats struct {
	Attempts             int                               `json:"attempts"`
	Satisfactory         int                               `json:"satisfactory"`
	Mistakes             int                               `json:"mistakes"`
	TrailingSatisfactory int                               `json:"trailing_satisfactory"`
	CompletedProblems    int                               `json:"completed_problems"`
	DurationMS           int64                             `json:"duration_ms"`
	TimedAttempts        int                               `json:"timed_attempts"`
	ByKnowledgePoint     map[ID]KnowledgePointAttemptStats `json:"by_knowledge_point,omitempty"`
}

type KnowledgePointAttemptStats struct {
	Attempts          int `json:"attempts"`
	Satisfactory      int `json:"satisfactory"`
	Mistakes          int `json:"mistakes"`
	CompletedProblems int `json:"completed_problems"`
}

func (s ProblemAttemptStats) AverageDurationMS() int64 {
	if s.TimedAttempts == 0 {
		return 0
	}
	return s.DurationMS / int64(s.TimedAttempts)
}

type NoteAddedPayload struct {
	Source  string `json:"source,omitempty"`
	Content string `json:"content"`
}

type WorkItem struct {
	Queue           LessonQueue          `json:"queue"`
	Item            QueueItem            `json:"item"`
	Node            LessonNode           `json:"node"`
	Activities      []ActivityDefinition `json:"activities"`
	MediaAssets     []MediaAsset         `json:"media_assets,omitempty"`
	ContentVersions map[string]string    `json:"content_versions,omitempty"`
	Position        WorkPosition         `json:"position"`
	LessonBet       *LessonBet           `json:"lesson_bet,omitempty"`
	CanBet          bool                 `json:"can_bet,omitempty"`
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

// LessonBet is the durable, queue-scoped acceleration check for a lesson. The
// saved return screen is deliberately separate from challenge navigation so a
// failed check can restore the learner's exact reading position.
type LessonBet struct {
	QueueID           ID                 `json:"queue_id"`
	NodeID            ID                 `json:"node_id"`
	ReturnScreenIndex int                `json:"return_screen_index"`
	SelectedProblems  []CompletedProblem `json:"selected_problems"`
	StartedAt         time.Time          `json:"started_at"`
}

type LessonBetStartedPayload struct {
	QueueID           ID                 `json:"queue_id"`
	ReturnScreenIndex int                `json:"return_screen_index"`
	SelectedProblems  []CompletedProblem `json:"selected_problems"`
}

type StartLessonBetRequest struct {
	LearnerID   ID  `json:"learner_id,omitempty"`
	CourseID    ID  `json:"course_id,omitempty"`
	SessionID   ID  `json:"session_id,omitempty"`
	QueueID     ID  `json:"queue_id"`
	NodeID      ID  `json:"node_id"`
	ScreenIndex int `json:"screen_index"`
}

// ProblemCompletion records durable, learner-level problem coverage. Queue
// completion remains separately scoped in WorkPosition so retry attempts do
// not inherit mastery credit from an earlier queue.
type ProblemCompletion struct {
	CourseID         ID        `json:"course_id"`
	NodeID           ID        `json:"node_id"`
	KnowledgePointID ID        `json:"knowledge_point_id"`
	ProblemID        ID        `json:"problem_id"`
	FirstCompletedAt time.Time `json:"first_completed_at"`
	LastCompletedAt  time.Time `json:"last_completed_at"`
	CompletionCount  int       `json:"completion_count"`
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
	DurationMS       int64  `json:"duration_ms,omitempty"`
}

type FinishEvidence struct {
	Correct               int  `json:"correct,omitempty"`
	Total                 int  `json:"total,omitempty"`
	LookedUp              bool `json:"looked_up,omitempty"`
	RequireStoredEvidence bool `json:"-"`
}

type AnswerEvaluation struct {
	Satisfactory    bool                `json:"satisfactory"`
	Feedback        string              `json:"feedback,omitempty"`
	Hint            string              `json:"hint,omitempty"`
	Evaluator       string              `json:"evaluator"`
	Criteria        []CriterionJudgment `json:"criteria,omitempty"`
	Confidence      float64             `json:"confidence,omitempty"`
	Ambiguous       bool                `json:"ambiguous,omitempty"`
	Abstained       bool                `json:"abstained,omitempty"`
	LessonBetFailed bool                `json:"lesson_bet_failed,omitempty"`
	AgentTrace      AgentTrace          `json:"agent_trace,omitempty"`
}

type TutorQuestion struct {
	LearnerID        ID     `json:"learner_id,omitempty"`
	CourseID         ID     `json:"course_id,omitempty"`
	SessionID        ID     `json:"session_id,omitempty"`
	QueueID          ID     `json:"queue_id,omitempty"`
	NodeID           ID     `json:"node_id,omitempty"`
	KnowledgePointID ID     `json:"knowledge_point_id,omitempty"`
	ProblemID        ID     `json:"problem_id,omitempty"`
	ScreenIndex      int    `json:"screen_index,omitempty"`
	Question         string `json:"question"`
}

type TutorAnswer struct {
	Answer     string     `json:"answer"`
	Tutor      string     `json:"tutor"`
	AgentTrace AgentTrace `json:"agent_trace,omitempty"`
}

type PageReport struct {
	LearnerID        ID     `json:"learner_id,omitempty"`
	CourseID         ID     `json:"course_id,omitempty"`
	SessionID        ID     `json:"session_id,omitempty"`
	QueueID          ID     `json:"queue_id,omitempty"`
	NodeID           ID     `json:"node_id"`
	KnowledgePointID ID     `json:"knowledge_point_id,omitempty"`
	ProblemID        ID     `json:"problem_id,omitempty"`
	ScreenIndex      int    `json:"screen_index"`
	PageKind         string `json:"page_kind"`
	Message          string `json:"message"`
	ContentVersion   string `json:"content_version,omitempty"`
}

type ContentSignalKind string

const (
	ContentSignalTutorChat    ContentSignalKind = "tutor_chat"
	ContentSignalProblemError ContentSignalKind = "reported_error"
)

// ContentSignal is a query-oriented view of learner messages that may reveal
// confusing or incorrect course content. Response is populated for tutor chats.
type ContentSignal struct {
	ID               ID                `json:"id"`
	Kind             ContentSignalKind `json:"kind"`
	LearnerID        ID                `json:"learner_id"`
	CourseID         ID                `json:"course_id,omitempty"`
	SessionID        ID                `json:"session_id,omitempty"`
	QueueID          ID                `json:"queue_id,omitempty"`
	NodeID           ID                `json:"node_id,omitempty"`
	KnowledgePointID ID                `json:"knowledge_point_id,omitempty"`
	ProblemID        ID                `json:"problem_id,omitempty"`
	ScreenIndex      int               `json:"screen_index,omitempty"`
	PageKind         string            `json:"page_kind,omitempty"`
	Message          string            `json:"message"`
	Response         string            `json:"response,omitempty"`
	Provider         string            `json:"provider,omitempty"`
	Status           string            `json:"status,omitempty"`
	ContentVersion   string            `json:"content_version,omitempty"`
	Resolution       string            `json:"resolution,omitempty"`
	ResolvedAt       time.Time         `json:"resolved_at,omitempty"`
	At               time.Time         `json:"at"`
}

type ContentSignalFilter struct {
	Kind             ContentSignalKind
	CourseID         ID
	NodeID           ID
	KnowledgePointID ID
	ProblemID        ID
	Status           string
	ContentVersion   string
	Limit            int
}

type ContentAnalyticsFilter struct {
	CourseID         ID
	NodeID           ID
	KnowledgePointID ID
	ProblemID        ID
	ContentVersion   string
	MinExposures     int
	Limit            int
}

// ContentMetric keeps each immutable content version separate, so a revision
// can be compared with the material it replaced instead of mixing both into a
// misleading lifetime average.
type ContentMetric struct {
	CourseID                ID        `json:"course_id"`
	NodeID                  ID        `json:"node_id,omitempty"`
	KnowledgePointID        ID        `json:"knowledge_point_id,omitempty"`
	ProblemID               ID        `json:"problem_id,omitempty"`
	ContentVersion          string    `json:"content_version"`
	Learners                int       `json:"learners"`
	Exposures               int       `json:"exposures"`
	Attempts                int       `json:"attempts"`
	FirstAttemptSuccessRate float64   `json:"first_attempt_success_rate"`
	EventualSuccessRate     float64   `json:"eventual_success_rate"`
	AverageAttempts         float64   `json:"average_attempts_per_exposure"`
	AverageDurationMS       int64     `json:"average_duration_ms,omitempty"`
	HintRate                float64   `json:"hint_rate"`
	TutorChats              int       `json:"tutor_chats"`
	Reports                 int       `json:"reports"`
	OpenReports             int       `json:"open_reports"`
	NeedsReview             bool      `json:"needs_review"`
	ReviewReasons           []string  `json:"review_reasons,omitempty"`
	FirstSeenAt             time.Time `json:"first_seen_at,omitempty"`
	LastSeenAt              time.Time `json:"last_seen_at,omitempty"`
}

type jsonMap map[string]any

func NewLearnerProfile(id ID) LearnerProfile {
	return LearnerProfile{
		LearnerID:         id,
		TenantID:          DefaultTenantID,
		Mastery:           map[ID]MasteryRecord{},
		CapabilityMastery: map[string]CapabilityMasteryRecord{},
		LearningContract:  DefaultLearningContract(),
		Reviews:           map[ID]ReviewRecord{},
		Queues:            map[ID]LessonQueue{},
		Notes:             map[ID][]LearnerNote{},
		Diagnostics:       map[ID]DiagnosticRecord{},
		Remediations:      map[ID]RemediationCase{},
		LessonBets:        map[ID]LessonBet{},
		Metadata:          map[string]any{},
	}
}
