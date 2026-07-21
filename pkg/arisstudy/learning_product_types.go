package arisstudy

import "time"

const (
	LearningContractPolicyVersion = "learning-contract-v1"
	LearnerOnboardingVersion      = 1
	TodayPolicyVersion            = "durable-gain-budget-v2"
	KnowledgeMapPolicyVersion     = "capability-map-v1"
)

// LearnerOnboarding is the durable result of the short first-login interview.
// It is intentionally small: the learning contract owns ongoing planning,
// while this record preserves the original goal and catalog feedback.
type LearnerOnboarding struct {
	Version          int       `json:"version"`
	Completed        bool      `json:"completed"`
	Goal             string    `json:"goal"`
	CourseIDs        []ID      `json:"course_ids,omitempty"`
	RequestedCourses []string  `json:"requested_courses,omitempty"`
	CompletedAt      time.Time `json:"completed_at"`
}

type CompleteOnboardingRequest struct {
	Goal             string   `json:"goal"`
	CourseIDs        []ID     `json:"course_ids,omitempty"`
	RequestedCourses []string `json:"requested_courses,omitempty"`
}

type CompleteOnboardingResult struct {
	Onboarding       LearnerOnboarding `json:"onboarding"`
	LearningContract LearningContract  `json:"learning_contract"`
	Interests        []string          `json:"interests,omitempty"`
}

type LearningGoal struct {
	ID                 ID              `json:"id"`
	Title              string          `json:"title"`
	Motivation         string          `json:"motivation,omitempty"`
	CourseIDs          []ID            `json:"course_ids,omitempty"`
	TargetCapabilities []CapabilityRef `json:"target_capabilities,omitempty"`
	Deadline           time.Time       `json:"deadline,omitempty"`
	Priority           int             `json:"priority"`
}

type LearningContract struct {
	Version               int            `json:"version"`
	PolicyVersion         string         `json:"policy_version"`
	WeeklyMinutes         int            `json:"weekly_minutes"`
	DefaultSessionMinutes int            `json:"default_session_minutes"`
	Goals                 []LearningGoal `json:"goals"`
	PreferredModalities   []string       `json:"preferred_modalities,omitempty"`
	Constraints           []string       `json:"constraints,omitempty"`
	UpdatedAt             time.Time      `json:"updated_at"`
}

type LearningContractUpdate struct {
	WeeklyMinutes         int            `json:"weekly_minutes"`
	DefaultSessionMinutes int            `json:"default_session_minutes"`
	Goals                 []LearningGoal `json:"goals"`
	PreferredModalities   []string       `json:"preferred_modalities,omitempty"`
	Constraints           []string       `json:"constraints,omitempty"`
}

type TodayCandidate struct {
	Surface                  string          `json:"surface"`
	ID                       ID              `json:"id"`
	CourseID                 ID              `json:"course_id,omitempty"`
	CourseTitle              string          `json:"course_title,omitempty"`
	NodeID                   ID              `json:"node_id,omitempty"`
	NodeTitle                string          `json:"node_title"`
	Item                     QueueItem       `json:"item,omitempty"`
	ActivityID               ID              `json:"activity_id,omitempty"`
	ActivityVersion          string          `json:"activity_version,omitempty"`
	ActivityKind             ActivityKind    `json:"activity_kind,omitempty"`
	AttemptID                ID              `json:"attempt_id,omitempty"`
	StageAvailableAt         time.Time       `json:"stage_available_at,omitempty"`
	TargetCapabilities       []CapabilityRef `json:"target_capabilities"`
	GoalIDs                  []ID            `json:"goal_ids,omitempty"`
	EstimatedMinutes         int             `json:"estimated_minutes"`
	ExpectedDurableGain      float64         `json:"expected_durable_gain"`
	ValuePerMinute           float64         `json:"value_per_minute"`
	EstimatedRecall          float64         `json:"estimated_recall,omitempty"`
	ReviewCostAvoidedMinutes int             `json:"review_cost_avoided_minutes,omitempty"`
	PrerequisiteStatus       string          `json:"prerequisite_status"`
	WhyNow                   string          `json:"why_now"`
	GoalServed               string          `json:"goal_served,omitempty"`
	HardConstraint           bool            `json:"hard_constraint"`
	NeedsCleanConfirmation   bool            `json:"needs_clean_confirmation,omitempty"`
	Resume                   bool            `json:"resume,omitempty"`
	QueueID                  ID              `json:"queue_id,omitempty"`
	SessionID                ID              `json:"session_id,omitempty"`
	AlternativeReason        string          `json:"alternative_reason,omitempty"`
}

type TodayPlan struct {
	LearnerID               ID               `json:"learner_id"`
	GeneratedAt             time.Time        `json:"generated_at"`
	PolicyVersion           string           `json:"policy_version"`
	RequestedMinutes        int              `json:"requested_minutes"`
	AvailableMinutes        int              `json:"available_minutes"`
	PlannedMinutes          int              `json:"planned_minutes"`
	RollingWeekUsedMinutes  int              `json:"rolling_week_used_minutes"`
	RollingWeekLimitMinutes int              `json:"rolling_week_limit_minutes"`
	Items                   []TodayCandidate `json:"items"`
	Alternatives            []TodayCandidate `json:"alternatives"`
	Explanation             string           `json:"explanation"`
}

type TodayStartRequest struct {
	CandidateID    ID     `json:"candidate_id"`
	PlanMinutes    int    `json:"plan_minutes,omitempty"`
	OverrideReason string `json:"override_reason,omitempty"`
}

type TodayStartResult struct {
	Candidate       TodayCandidate   `json:"candidate"`
	Queue           LessonQueue      `json:"queue,omitempty"`
	ActivityAttempt *ActivityAttempt `json:"activity_attempt,omitempty"`
	Overrode        bool             `json:"overrode"`
}

type TodayPlanOverriddenPayload struct {
	PolicyVersion string `json:"policy_version"`
	RecommendedID ID     `json:"recommended_id"`
	SelectedID    ID     `json:"selected_id"`
	Reason        string `json:"reason"`
}

type KnowledgeMap struct {
	LearnerID     ID                   `json:"learner_id"`
	GeneratedAt   time.Time            `json:"generated_at"`
	PolicyVersion string               `json:"policy_version"`
	Courses       []KnowledgeMapCourse `json:"courses"`
}

type KnowledgeMapCourse struct {
	CourseID ID                 `json:"course_id"`
	Title    string             `json:"title"`
	Nodes    []KnowledgeMapNode `json:"nodes"`
}

type KnowledgeMapNode struct {
	Ref           NodeRef                  `json:"ref"`
	Title         string                   `json:"title"`
	Status        string                   `json:"status"`
	Why           string                   `json:"why"`
	Prerequisites []NodeRef                `json:"prerequisites,omitempty"`
	GoalIDs       []ID                     `json:"goal_ids,omitempty"`
	Capabilities  []KnowledgeMapCapability `json:"capabilities"`
}

type KnowledgeMapCapability struct {
	Ref                    CapabilityRef  `json:"ref"`
	Title                  string         `json:"title"`
	Status                 string         `json:"status"`
	Acquisition            float64        `json:"acquisition"`
	Retention              float64        `json:"retention"`
	Transfer               float64        `json:"transfer"`
	Fluency                float64        `json:"fluency"`
	Independence           float64        `json:"independence"`
	Confidence             float64        `json:"confidence"`
	NeedsCleanConfirmation bool           `json:"needs_clean_confirmation"`
	ConditionalPlacement   bool           `json:"conditional_placement"`
	PlacementBasis         PlacementBasis `json:"placement_basis,omitempty"`
	NextReviewAt           time.Time      `json:"next_review_at,omitempty"`
	EvidenceCount          int            `json:"evidence_count"`
}

type PlacementReport struct {
	LearnerID             ID                    `json:"learner_id"`
	CourseID              ID                    `json:"course_id"`
	CourseTitle           string                `json:"course_title"`
	Status                string                `json:"status"`
	GeneratedAt           time.Time             `json:"generated_at"`
	QuestionsAnswered     int                   `json:"questions_answered"`
	MaxQuestions          int                   `json:"max_questions"`
	TestedActivities      []ID                  `json:"tested_activities"`
	PassedProbes          []ID                  `json:"passed_probes"`
	FailedProbes          []ID                  `json:"failed_probes"`
	DirectHypotheses      []PlacementHypothesis `json:"direct_hypotheses"`
	InferredHypotheses    []PlacementHypothesis `json:"inferred_hypotheses"`
	RecommendedActivities []ID                  `json:"recommended_activities"`
	SamplingCoverage      float64               `json:"sampling_coverage"`
	Explanation           string                `json:"explanation"`
}

type SessionDebrief struct {
	LearnerID           ID              `json:"learner_id"`
	SessionID           ID              `json:"session_id"`
	CourseID            ID              `json:"course_id,omitempty"`
	StartedAt           time.Time       `json:"started_at"`
	EndedAt             time.Time       `json:"ended_at"`
	ActiveMinutes       int             `json:"active_minutes"`
	Attempts            int             `json:"attempts"`
	Satisfactory        int             `json:"satisfactory"`
	IndependentEvidence int             `json:"independent_evidence"`
	AssistedEvidence    int             `json:"assisted_evidence"`
	Capabilities        []CapabilityRef `json:"capabilities"`
	Summary             string          `json:"summary"`
	Wins                []string        `json:"wins,omitempty"`
	FollowUps           []string        `json:"follow_ups,omitempty"`
	Next                *TodayCandidate `json:"next,omitempty"`
}

type OutlookDay struct {
	Date             string `json:"date"`
	DueCapabilities  int    `json:"due_capabilities"`
	EstimatedMinutes int    `json:"estimated_minutes"`
}

type WeeklyOutlook struct {
	LearnerID         ID               `json:"learner_id"`
	GeneratedAt       time.Time        `json:"generated_at"`
	WeeklyMinutes     int              `json:"weekly_minutes"`
	UsedMinutes       int              `json:"used_minutes"`
	RemainingMinutes  int              `json:"remaining_minutes"`
	SuggestedSessions int              `json:"suggested_sessions"`
	Upcoming          []OutlookDay     `json:"upcoming"`
	GoalDeadlines     []LearningGoal   `json:"goal_deadlines,omitempty"`
	RecommendedFocus  []TodayCandidate `json:"recommended_focus,omitempty"`
	Explanation       string           `json:"explanation"`
}
