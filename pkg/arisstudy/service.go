package arisstudy

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	maxProblemsPerKnowledgePoint = 3
	maxLessonBetProblems         = 2
)

type Service struct {
	Store            Repository
	Planner          Planner
	Evaluator        AnswerEvaluator
	Tutor            Tutor
	Scaffolder       ProblemScaffolder
	StudioGuide      StudioGuide
	ActivityAssessor ActivityAssessor
	FreshItems       *FreshItemRuntime
	Authenticator    Authenticator
	Sessions         *SessionAuthenticator
	Billing          *BillingManager
	Clock            timeProvider
	Logger           Logger
	DebugUI          bool
	GraphViewerURL   string
	queues           *queueCoordinator
	contentVersions  *contentVersionCache
}

// ContentRepository owns immutable authored material. It may remain backed by
// the release manifest and local files when learner data moves to PostgreSQL.
type ContentRepository interface {
	LoadCourses() (map[ID]Course, error)
	ResolveMediaAsset(courseID, assetID ID) (ResolvedMediaAsset, error)
	CourseReleaseID(courseID ID) (ID, error)
	SaveCourse(course Course) error
	PublishGeneratedItem(item GeneratedItem) error
	GeneratedItems(courseID, releaseID ID) ([]GeneratedItem, error)
	EnqueueFreshItemJob(job FreshItemJob) (FreshItemJob, bool, error)
	FreshItemJob(id ID) (FreshItemJob, error)
	FreshItemJobs(filter FreshItemJobFilter) ([]FreshItemJob, error)
	ClaimNextFreshItemJob(workerID string, at time.Time, lease time.Duration) (FreshItemJob, bool, error)
	RetryFreshItemJob(id ID, workerID string, attemptCount, approvedCount int, report *FreshItemGenerationReport, message string, availableAt time.Time) error
	CompleteFreshItemJob(id ID, workerID string, attemptCount, approvedCount int, report *FreshItemGenerationReport, at time.Time) error
	FailFreshItemJob(id ID, workerID string, attemptCount, approvedCount int, report *FreshItemGenerationReport, message string, at time.Time) error
	PublishWork(publication WorkPublication) error
	Works() ([]Work, error)
	Work(id ID) (Work, error)
	Editions(workID ID) ([]Edition, error)
	Edition(id ID) (Edition, error)
	Segments(editionID ID) ([]Segment, error)
	Segment(id ID) (Segment, error)
	PublishSourcePacket(packet SourcePacket) error
	SourcePacket(id ID) (SourcePacket, error)
	PublishActivityDefinition(definition ActivityDefinition) error
	ActivityDefinition(id ID, version string) (ActivityDefinition, error)
	ActivityDefinitions() ([]ActivityDefinition, error)
	PublishReadingGuide(guide ReadingGuide, definition ActivityDefinition) error
	ReadingGuide(id ID, version string) (ReadingGuide, error)
	ReadingGuideByActivity(id ID, version string) (ReadingGuide, error)
	ReadingGuides() ([]ReadingGuide, error)
	PublishCalibrationCase(calibration AssessmentCalibrationCase) error
	CalibrationCase(id ID) (AssessmentCalibrationCase, error)
	CalibrationCases() ([]AssessmentCalibrationCase, error)
	PublishLearningStudy(study LearningStudy) error
	LearningStudy(id ID, version string) (LearningStudy, error)
	LearningStudies() ([]LearningStudy, error)
}

// LearnerRepository is the horizontally scalable data boundary. Its methods
// require transactional event/projection writes and durable compare-and-set or
// lease behavior, but do not depend on SQLite-specific syntax.
type LearnerRepository interface {
	AppendEvent(event Event) error
	AppendEventIfPlanningVersion(event Event, expected int64) (bool, error)
	AppendEventIfAggregateVersion(event Event, expected int64) (bool, error)
	AppendEventForIdempotency(event Event, operation IdempotencyOperation) error
	AppendEventIfPlanningVersionForIdempotency(event Event, expected int64, operation IdempotencyOperation) (bool, error)
	AppendEventIfAggregateVersionForIdempotency(event Event, expected int64, operation IdempotencyOperation) (bool, error)
	Session(id ID) (Session, error)
	Learner(learnerID ID) (LearnerProfile, error)
	LearnerWithPlanningVersion(learnerID ID) (LearnerProfile, int64, error)
	LearnerWithAggregateVersion(learnerID ID) (LearnerProfile, int64, error)
	ProblemAttemptStats(learnerID, courseID, sessionID, queueID, nodeID ID) (ProblemAttemptStats, error)
	ProblemAttemptStatsForMode(learnerID, courseID, sessionID, queueID, nodeID ID, practiceMode string) (ProblemAttemptStats, error)
	ProblemAttemptStatsExcludingMode(learnerID, courseID, sessionID, queueID, nodeID ID, practiceMode string) (ProblemAttemptStats, error)
	AssistanceForAttempt(learnerID, courseID, sessionID, queueID, nodeID ID) ([]AssistanceEvent, error)
	ProblemAttemptCount(learnerID, courseID, queueID, nodeID, knowledgePointID, problemID ID) (int, error)
	EvidenceObservations(filter EvidenceFilter) ([]EvidenceObservation, error)
	ReadingAnnotations(learnerID, attemptID ID) ([]ReadingAnnotation, error)
	ActivityAttempt(id ID) (ActivityAttempt, error)
	ActivityAttempts(learnerID ID) ([]ActivityAttempt, error)
	StageSubmissions(attemptID ID) ([]StageSubmission, error)
	Artifact(id ID) (ArtifactWithRevisions, error)
	Artifacts(learnerID ID) ([]Artifact, error)
	ArtifactRevision(id ID) (ArtifactRevision, error)
	Dialogue(id ID) (DialogueSession, error)
	AssessmentJob(id ID) (AssessmentJob, error)
	AssessmentJobs(learnerID ID) ([]AssessmentJob, error)
	ClaimNextAssessmentJob(workerID string, at time.Time) (AssessmentJob, bool, error)
	RecordCalibrationRun(run AssessmentCalibrationRun) error
	CalibrationRuns(assessor string) ([]AssessmentCalibrationRun, error)
	StudyAssignment(learnerID, studyID ID, version string) (StudyAssignment, error)
	StudyAssignments(learnerID ID) ([]StudyAssignment, error)
	AssignmentsForStudy(studyID ID, version string) ([]StudyAssignment, error)
	LearningOutcomeWindow(learnerID ID, from, to time.Time) (LearningOutcomeWindow, error)
	AssessmentOperationsSummary() (AssessmentOperationsSummary, error)
	ContentAnalytics(filter ContentAnalyticsFilter) ([]ContentMetric, error)
	ContentSignals(filter ContentSignalFilter) ([]ContentSignal, error)
	ClaimIdempotency(scope, key, requestHash, claimToken string, at time.Time) (IdempotencyResult, bool, error)
	CompleteIdempotency(scope, key, requestHash, claimToken string, result IdempotencyResult, at time.Time) error
	SealIdempotency(scope, key, requestHash, claimToken string, at time.Time) error
	LoadEvents() ([]Event, error)
	EventsForLearner(learnerID ID) ([]Event, error)
}

var ErrAggregateVersionConflict = errors.New("learner aggregate changed while the event was being committed")
var ErrWorkspaceConflict = errors.New("workspace changed while the operation was being committed")
var ErrCourseReleaseChanged = errors.New("course release changed while work was in progress")
var ErrQueueUnavailable = errors.New("learner queue is unavailable")

// Repository composes immutable content with learner state. RepositorySet lets
// deployments keep release files while substituting a PostgreSQL-backed
// LearnerRepository without changing the learning service.
type Repository interface {
	ContentRepository
	LearnerRepository
}

type RepositorySet struct {
	ContentRepository
	LearnerRepository
}

func NewRepositorySet(content ContentRepository, learners LearnerRepository) RepositorySet {
	return RepositorySet{ContentRepository: content, LearnerRepository: learners}
}

type curriculumRepository interface {
	LoadCurriculum() (map[ID]Course, *CurriculumGraph, error)
}

// LoadCurriculum preserves an immutable content repository's cached graph when
// content and learner persistence are composed behind RepositorySet.
func (repositories RepositorySet) LoadCurriculum() (map[ID]Course, *CurriculumGraph, error) {
	if loader, ok := repositories.ContentRepository.(curriculumRepository); ok {
		return loader.LoadCurriculum()
	}
	courses, err := repositories.ContentRepository.LoadCourses()
	if err != nil {
		return nil, nil, err
	}
	curriculum, err := NewCurriculumGraph(courses)
	if err != nil {
		return nil, nil, err
	}
	return courses, curriculum, nil
}

type queueCoordinator struct {
	mu      sync.Mutex
	filling map[string]bool
	wg      sync.WaitGroup
}

type PlanQueueOptions struct {
	LearnerID ID    `json:"learner_id"`
	CourseID  ID    `json:"course_id"`
	SessionID ID    `json:"session_id,omitempty"`
	Seed      int64 `json:"seed,omitempty"`
	MaxItems  int   `json:"max_items,omitempty"`
}

type plannerQueueValidationError struct {
	err error
}

func (e *plannerQueueValidationError) Error() string {
	return "planner returned an invalid queue: " + e.err.Error()
}

func (e *plannerQueueValidationError) Unwrap() error {
	return e.err
}

func isPlannerQueueValidationError(err error) bool {
	var validationErr *plannerQueueValidationError
	return errors.As(err, &validationErr)
}

func NewService(store Repository, planner Planner) Service {
	return Service{
		Store:           store,
		Planner:         planner,
		Clock:           realClock{},
		Logger:          NewLogger(LogInfo, nil),
		queues:          &queueCoordinator{filling: map[string]bool{}},
		contentVersions: &contentVersionCache{files: map[string]cachedMediaDigest{}},
	}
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

func (s Service) CourseCatalog() ([]Course, error) {
	courses, err := s.Courses()
	if err != nil {
		return nil, err
	}
	for courseIndex := range courses {
		courses[courseIndex].Nodes = append([]LessonNode(nil), courses[courseIndex].Nodes...)
		courses[courseIndex].CapabilityEdges = nil
		courses[courseIndex].MediaAssets = nil
		courses[courseIndex].Activities = nil
		for nodeIndex := range courses[courseIndex].Nodes {
			courses[courseIndex].Nodes[nodeIndex].KnowledgePoints = nil
		}
	}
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
	items, err := s.Store.GeneratedItems(course.ID, course.ReleaseID)
	if err != nil {
		return Course{}, err
	}
	return hydrateGeneratedItems(course, items)
}

func (s Service) Evidence(learnerID ID, filter EvidenceFilter) ([]EvidenceObservation, error) {
	if learnerID == "" {
		return nil, errors.New("learner id is required")
	}
	filter.LearnerID = learnerID
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 200
	}
	return s.Store.EvidenceObservations(filter)
}

func (s Service) curriculum() (map[ID]Course, *CurriculumGraph, error) {
	if loader, ok := s.Store.(curriculumRepository); ok {
		return loader.LoadCurriculum()
	}
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return nil, nil, err
	}
	graph, err := NewCurriculumGraph(courses)
	if err != nil {
		return nil, nil, err
	}
	return courses, graph, nil
}

func (s Service) CourseMediaAsset(courseID, assetID ID) (ResolvedMediaAsset, error) {
	return s.Store.ResolveMediaAsset(courseID, assetID)
}

func (s Service) SaveCourse(course Course) error {
	return s.Store.SaveCourse(course)
}

func (s Service) CreateLearner(learnerID ID) (LearnerProfile, error) {
	return s.CreateLearnerInTenant(learnerID, DefaultTenantID)
}

func (s Service) CreateLearnerInTenant(learnerID, tenantID ID) (LearnerProfile, error) {
	if learnerID == "" {
		return LearnerProfile{}, errors.New("learner id is required")
	}
	if tenantID == "" {
		return LearnerProfile{}, errors.New("tenant id is required")
	}
	event, err := NewEvent(EventLearnerCreated, learnerID, "", "", "", LearnerCreatedPayload{TenantID: tenantID})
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
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return nil, err
	}
	if _, ok := courses[courseID]; !ok {
		return nil, fmt.Errorf("course %q not found", courseID)
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return nil, err
	}
	return curriculum.KnowledgeFrontier(learner, courseID), nil
}

func (s Service) DueCapabilities(learnerID, courseID ID) ([]CapabilityRef, error) {
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return nil, err
	}
	if _, ok := courses[courseID]; !ok {
		return nil, fmt.Errorf("course %q not found", courseID)
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return nil, err
	}
	return curriculum.DueCapabilityRefs(learner, courseID, s.now()), nil
}

func (s Service) StartSession(learnerID, courseID ID, seed int64) (Session, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return Session{}, err
	}
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	session := Session{
		ID:        ID(fmt.Sprintf("ses_%d", time.Now().UnixNano())),
		LearnerID: learnerID,
		CourseID:  courseID,
		ReleaseID: course.ReleaseID,
		Seed:      seed,
		StartedAt: s.now(),
	}
	event, err := NewEvent(EventSessionStarted, learnerID, courseID, session.ID, "", map[string]any{
		"release_id": session.ReleaseID,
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
