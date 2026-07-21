package arisstudy

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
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

func (s Service) PlanQueue(ctx context.Context, opts PlanQueueOptions) (LessonQueue, error) {
	if s.Planner == nil {
		return LessonQueue{}, errors.New("planner is required")
	}
	if opts.MaxItems <= 0 {
		opts.MaxItems = 5
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return LessonQueue{}, err
	}
	course, ok := courses[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("course %q not found", opts.CourseID)
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	sessionID := opts.SessionID
	seed := opts.Seed
	if sessionID == "" {
		session, err := s.StartSession(opts.LearnerID, opts.CourseID, seed)
		if err != nil {
			return LessonQueue{}, err
		}
		if session.ReleaseID != course.ReleaseID {
			return LessonQueue{}, fmt.Errorf("%w: session %q started on %q while planning %q",
				ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
		}
		sessionID = session.ID
		seed = session.Seed
	} else {
		session, err := s.Store.Session(sessionID)
		if err != nil {
			return LessonQueue{}, err
		}
		if session.LearnerID != opts.LearnerID || session.CourseID != opts.CourseID {
			return LessonQueue{}, errors.New("session does not belong to this learner and course")
		}
		if session.ReleaseID != course.ReleaseID {
			return LessonQueue{}, fmt.Errorf("%w: session %q is pinned to %q, current release is %q",
				ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
		}
		if seed != 0 && seed != session.Seed {
			return LessonQueue{}, errors.New("session seed does not match the durable session")
		}
		seed = session.Seed
	}
	learner, planningRevision, err := s.Store.LearnerWithPlanningVersion(opts.LearnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	now := s.now()
	frontier := actionableLearningFrontier(course, curriculum.KnowledgeFrontier(learner, opts.CourseID), learner)
	var fixedItems []QueueItem
	if nodeID, ok := newCourseOrientationOnFrontier(course, learner, frontier); ok {
		fixedItems = append(fixedItems, courseOrientationQueueItem(nodeID))
	}
	fixedItems = appendRemediationItems(course, curriculum, learner, fixedItems, opts.MaxItems)
	fixedItems = appendEfficientReviewItems(course, graph, curriculum, learner, now, seed, fixedItems, opts.MaxItems)
	dueCapabilities := curriculum.DueCapabilityRefs(learner, opts.CourseID, now)
	remainingDue := uncoveredReviewIDs(opts.CourseID, curriculum, dueCapabilities, fixedItems)
	req := PlanRequest{
		Course:          course,
		Learner:         LearnerForPlanner(learner),
		SessionID:       sessionID,
		Seed:            seed,
		Frontier:        frontier,
		DueCapabilities: remainingDue,
		RecentlyStudied: recentlyStudiedNodes(learner, course, 5),
		ExcludeNodes:    queueItemNodeIDs(fixedItems),
		MaxItems:        opts.MaxItems - len(fixedItems),
		TutorRules:      DefaultTutorRules(),
		RequestedAt:     now,
	}
	s.Logger.Debugf("plan queue start learner=%s course=%s session=%s seed=%d frontier=%v due_capabilities=%v", opts.LearnerID, opts.CourseID, sessionID, seed, req.Frontier, req.DueCapabilities)
	queue := LessonQueue{}
	if req.MaxItems > 0 {
		queue, err = s.Planner.PlanQueue(ctx, req)
		if err != nil {
			s.Logger.Errorf("plan queue failed learner=%s course=%s error=%v", opts.LearnerID, opts.CourseID, err)
			return LessonQueue{}, err
		}
	} else {
		queue.AgentTrace = AgentTrace{Provider: "local-review-optimizer", At: now}
	}
	queue.Items = mergeQueueItems(opts.CourseID, fixedItems, queue.Items, opts.MaxItems, curriculum, dueCapabilities)
	if queue.SessionID == "" {
		queue.SessionID = sessionID
	}
	if queue.Seed == 0 {
		queue.Seed = seed
	}
	if queue.CourseID == "" {
		queue.CourseID = opts.CourseID
	}
	if queue.ReleaseID == "" {
		queue.ReleaseID = course.ReleaseID
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return LessonQueue{}, &plannerQueueValidationError{err: err}
	}
	if queue.CreatedAt.IsZero() {
		queue.CreatedAt = s.now()
	}
	if queue.ID == "" {
		queue.ID = ID(fmt.Sprintf("queue_%d", time.Now().UnixNano()))
	}
	if err := curriculum.ValidateQueue(queue, learner, s.Clock); err != nil {
		return LessonQueue{}, &plannerQueueValidationError{err: err}
	}
	event, err := NewEvent(EventQueuePlanned, opts.LearnerID, opts.CourseID, queue.SessionID, "", queue)
	if err != nil {
		return LessonQueue{}, err
	}
	stored, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
	if err != nil {
		return LessonQueue{}, err
	}
	if !stored {
		return LessonQueue{}, errors.New("learner state changed while the queue was being planned; retry")
	}
	s.Logger.Debugf("event appended type=%s learner=%s course=%s session=%s queue=%s items=%d", event.Type, opts.LearnerID, opts.CourseID, queue.SessionID, queue.ID, len(queue.Items))
	return queue, nil
}

// reconcileDueQueue promotes reviews that became due after the active queue
// was planned. An item with recorded progress remains stable until it is
// finished; otherwise due work moves ahead of untouched frontier lessons in a
// fresh queue attempt so earlier acquisition evidence cannot leak into review.
// The returned boolean reports that reconciliation is intentionally deferred
// behind an active item or higher-priority intervention.
func (s Service) reconcileDueQueue(learnerID, courseID ID) (bool, error) {
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return false, err
	}
	course, ok := courses[courseID]
	if !ok {
		return false, fmt.Errorf("course %q not found", courseID)
	}
	learner, planningRevision, err := s.Store.LearnerWithPlanningVersion(learnerID)
	if err != nil {
		return false, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return false, nil
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return false, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return false, err
	}
	now := s.now()
	due := curriculum.DueCapabilityRefs(learner, courseID, now)
	if len(due) == 0 {
		return false, nil
	}
	active := actionableQueueItems(queue, learner, graph, now, s.DebugUI)
	if len(active) == 0 {
		return false, nil
	}
	if learner.Diagnostics[courseID].Status == "active" || queueHasPriorityIntervention(active) || queueHasStartedActionableItem(learner, queue, active) {
		return true, nil
	}
	if remediation := appendRemediationItems(course, curriculum, learner, nil, 1); len(remediation) > 0 {
		return true, nil
	}

	target := 5
	if len(active) > target {
		target = len(active)
	}
	selected := selectEfficientReviewSubset(
		course,
		graph,
		curriculum,
		learner,
		actionableLearningFrontier(course, curriculum.KnowledgeFrontier(learner, courseID), learner),
		due,
		now,
		queue.Seed,
		target,
	)
	if len(selected) == 0 {
		return false, nil
	}
	remaining := append([]QueueItem(nil), active...)
	for index := range remaining {
		// Review claims are time-sensitive. The selected priority prefix below
		// reconstructs the claims that are valid for this exact due set.
		remaining[index].ReviewOf = nil
	}
	desired := mergeQueueItems(courseID, selected, remaining, target, curriculum, due)
	for index := range desired {
		desired[index].AgentRank = index + 1
	}
	if sameQueueWorkOrder(desired, active) && queueReviewAttemptsFresh(queue, desired, learner) {
		return false, nil
	}

	fresh := queue
	fresh.ID = ID(fmt.Sprintf("queue_review_%d", time.Now().UnixNano()))
	fresh.CreatedAt = now
	fresh.Items = desired
	fresh.AgentTrace = AgentTrace{Provider: "local-review-reconciler", At: now}
	if err := curriculum.ValidateQueue(fresh, learner, s.Clock); err != nil {
		return false, err
	}
	event, err := NewEvent(EventQueuePlanned, learnerID, courseID, fresh.SessionID, "", fresh)
	if err != nil {
		return false, err
	}
	stored, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
	if err != nil {
		return false, err
	}
	if stored {
		s.Logger.Debugf("due reviews promoted learner=%s course=%s old_queue=%s new_queue=%s due=%v items=%d", learnerID, courseID, queue.ID, fresh.ID, due, len(fresh.Items))
	}
	return false, nil
}

func queueHasPriorityIntervention(items []QueueItem) bool {
	for _, item := range items {
		if item.Type == QueueRemedy || item.Type == QueueRetest || item.Type == QueueDiagnostic || item.RemediationID != "" || item.DebugForce {
			return true
		}
	}
	return false
}

func queueHasStartedActionableItem(learner LearnerProfile, queue LessonQueue, items []QueueItem) bool {
	if bet, ok := activeLessonBet(learner, queue.CourseID, queue.ID, ""); ok {
		for _, item := range items {
			if item.NodeID == bet.NodeID {
				return true
			}
		}
	}
	for _, item := range items {
		if _, ok := storedWorkScreen(learner, queue.CourseID, queue.ID, item.NodeID); ok {
			return true
		}
	}
	return false
}

func queueReviewAttemptsFresh(queue LessonQueue, items []QueueItem, learner LearnerProfile) bool {
	for _, item := range items {
		if item.Type == QueueReview && !reviewAttemptFreshByNode(learner, queue.CourseID, item, queue.CreatedAt) {
			return false
		}
	}
	return true
}

func sameQueueWorkOrder(left, right []QueueItem) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].Type != right[index].Type || left[index].NodeID != right[index].NodeID ||
			left[index].RemediationID != right[index].RemediationID || left[index].DebugForce != right[index].DebugForce ||
			!sameCapabilityRefs(left[index].ReviewOf, right[index].ReviewOf) {
			return false
		}
	}
	return true
}

func sameIDs(left, right []ID) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// EnsureQueueFloor synchronously places locally selected work on an empty
// queue. A normal frontier bootstrap remains one item, while due reviews are
// compressed into an efficient subset of at most five tasks. It never calls
// the planner, so a learner is not blocked on an LLM.
func (s Service) EnsureQueueFloor(learnerID, courseID ID) (LessonQueue, error) {
	if s.queues != nil {
		s.queues.mu.Lock()
		defer s.queues.mu.Unlock()
	}
	if work, err := s.nextWorkItemFromQueue(learnerID, courseID); err == nil {
		learner, learnerErr := s.Learner(learnerID)
		if learnerErr != nil {
			return LessonQueue{}, learnerErr
		}
		remediationPending, remediationErr := s.remediationWorkPending(learner, courseID)
		if remediationErr != nil {
			return LessonQueue{}, remediationErr
		}
		if (work.Item.RemediationID != "" || !remediationPending) && !queueNeedsFreshAttemptScope(learner, work.Queue) {
			return work.Queue, nil
		}
	} else if !isQueueUnavailableError(err) {
		return LessonQueue{}, err
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return LessonQueue{}, err
	}
	course, ok := courses[courseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("course %q not found", courseID)
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	seed := s.now().UnixNano()
	var items []QueueItem
	if diagnostic := learner.Diagnostics[courseID]; diagnostic.Status == "active" {
		item, selectErr := selectDiagnosticQueueItem(graph, learner, diagnostic)
		err = selectErr
		if err == nil {
			items = []QueueItem{item}
		}
	} else {
		items, err = selectLocalQueueItems(course, graph, curriculum, learner, s.now(), seed, 5)
	}
	if err != nil {
		return LessonQueue{}, err
	}
	session, err := s.StartSession(learnerID, courseID, seed)
	if err != nil {
		return LessonQueue{}, err
	}
	if session.ReleaseID != course.ReleaseID {
		return LessonQueue{}, fmt.Errorf("%w: session %q started on %q while selecting %q",
			ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
	}
	now := s.now()
	queue := LessonQueue{
		ID:        ID(fmt.Sprintf("queue_local_%d", time.Now().UnixNano())),
		CourseID:  courseID,
		ReleaseID: course.ReleaseID,
		SessionID: session.ID,
		Seed:      session.Seed,
		CreatedAt: now,
		Items:     items,
		AgentTrace: AgentTrace{
			Provider: "local-queue-selector",
			At:       now,
		},
	}
	if err := curriculum.ValidateQueue(queue, learner, s.Clock); err != nil {
		return LessonQueue{}, err
	}
	event, err := NewEvent(EventQueuePlanned, learnerID, courseID, queue.SessionID, "", queue)
	if err != nil {
		return LessonQueue{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LessonQueue{}, err
	}
	s.Logger.Debugf("local queue floor created learner=%s course=%s queue=%s items=%d", learnerID, courseID, queue.ID, len(items))
	return queue, nil
}

// ReplenishQueue asks the planner for additions and appends them to the active
// queue while preserving the locally available head item.
func (s Service) ReplenishQueue(ctx context.Context, opts PlanQueueOptions) (LessonQueue, error) {
	if s.Planner == nil {
		return LessonQueue{}, errors.New("planner is required")
	}
	targetItems := opts.MaxItems
	if targetItems <= 0 {
		targetItems = 5
	}
	if _, err := s.EnsureQueueFloor(opts.LearnerID, opts.CourseID); err != nil {
		return LessonQueue{}, err
	}
	deferred, err := s.reconcileDueQueue(opts.LearnerID, opts.CourseID)
	if err != nil {
		return LessonQueue{}, err
	}
	if deferred {
		return s.RecentQueue(opts.LearnerID, opts.CourseID)
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return LessonQueue{}, err
	}
	course, ok := courses[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("course %q not found", opts.CourseID)
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, planningRevision, err := s.Store.LearnerWithPlanningVersion(opts.LearnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	queue, ok := learner.Queues[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("%w: no queue for learner %q course %q", ErrQueueUnavailable, opts.LearnerID, opts.CourseID)
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return LessonQueue{}, err
	}
	remaining := actionableQueueItems(queue, learner, graph, s.now(), s.DebugUI)
	remaining = appendRemediationItems(course, curriculum, learner, remaining, targetItems)
	remaining = appendEfficientReviewItems(course, graph, curriculum, learner, s.now(), queue.Seed, remaining, targetItems)
	if len(remaining) >= targetItems {
		queue.Items = remaining
		if !sameQueueItems(queue.Items, learner.Queues[opts.CourseID].Items) {
			event, eventErr := NewEvent(EventQueuePlanned, opts.LearnerID, opts.CourseID, queue.SessionID, "", queue)
			if eventErr != nil {
				return LessonQueue{}, eventErr
			}
			stored, storeErr := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
			if storeErr != nil {
				return LessonQueue{}, storeErr
			}
			if !stored {
				return s.RecentQueue(opts.LearnerID, opts.CourseID)
			}
		}
		return queue, nil
	}
	wanted := targetItems - len(remaining)
	plannerLearner := LearnerForPlanner(learner)
	queueForPrompt := queue
	queueForPrompt.Items = remaining
	plannerLearner.Queues[opts.CourseID] = queueForPrompt
	dueCapabilities := curriculum.DueCapabilityRefs(learner, opts.CourseID, s.now())
	req := PlanRequest{
		Course:          course,
		Learner:         plannerLearner,
		SessionID:       queue.SessionID,
		Seed:            queue.Seed,
		Frontier:        actionableLearningFrontier(course, curriculum.KnowledgeFrontier(learner, opts.CourseID), learner),
		DueCapabilities: uncoveredReviewIDs(opts.CourseID, curriculum, dueCapabilities, remaining),
		RecentlyStudied: recentlyStudiedNodes(learner, course, 5),
		// A failed item is intentionally absent from remaining, but must not be
		// planned back into the same queue: attempts and completed-problem state
		// are scoped to the queue ID. Retrying requires a fresh queue.
		ExcludeNodes: queueItemNodeIDs(queue.Items),
		MaxItems:     wanted,
		TutorRules:   DefaultTutorRules(),
		RequestedAt:  s.now(),
	}
	s.Logger.Debugf("queue replenishment start learner=%s course=%s queue=%s remaining=%d requested=%d", opts.LearnerID, opts.CourseID, queue.ID, len(remaining), wanted)
	planned, err := s.Planner.PlanQueue(ctx, req)
	if err != nil {
		return LessonQueue{}, err
	}
	deferred, err = s.reconcileDueQueue(opts.LearnerID, opts.CourseID)
	if err != nil {
		return LessonQueue{}, err
	}
	if deferred {
		return s.RecentQueue(opts.LearnerID, opts.CourseID)
	}
	currentLearner, currentRevision, err := s.Store.LearnerWithPlanningVersion(opts.LearnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	currentQueue, ok := currentLearner.Queues[opts.CourseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("active queue disappeared for learner %q course %q", opts.LearnerID, opts.CourseID)
	}
	if err := validateQueueRelease(currentQueue, course); err != nil {
		return LessonQueue{}, err
	}
	if currentRevision != planningRevision || currentQueue.ID != queue.ID {
		s.Logger.Debugf("discarded stale queue replenishment learner=%s course=%s expected_revision=%d actual_revision=%d", opts.LearnerID, opts.CourseID, planningRevision, currentRevision)
		return currentQueue, nil
	}
	remaining = actionableQueueItems(currentQueue, currentLearner, graph, s.now(), s.DebugUI)
	remaining = appendRemediationItems(course, curriculum, currentLearner, remaining, targetItems)
	remaining = appendEfficientReviewItems(course, graph, curriculum, currentLearner, s.now(), currentQueue.Seed, remaining, targetItems)
	if len(remaining) >= targetItems {
		planned.Items = nil
	}
	wanted = targetItems - len(remaining)
	if wanted < 0 {
		wanted = 0
	}
	if planned.CourseID == "" {
		planned.CourseID = opts.CourseID
	}
	if planned.ReleaseID == "" {
		planned.ReleaseID = course.ReleaseID
	}
	if err := curriculum.ValidateQueue(planned, currentLearner, s.Clock); err != nil {
		return LessonQueue{}, &plannerQueueValidationError{err: err}
	}
	dueCapabilities = curriculum.DueCapabilityRefs(currentLearner, opts.CourseID, s.now())
	merged := mergeQueueItems(opts.CourseID, remaining, planned.Items, targetItems, curriculum, dueCapabilities)
	if sameQueueItems(merged, currentQueue.Items) {
		currentQueue.Items = remaining
		return currentQueue, nil
	}
	added := len(merged) - len(remaining)
	if added < 0 {
		added = 0
	}
	currentQueue.Items = merged
	currentQueue.AgentTrace = planned.AgentTrace
	event, err := NewEvent(EventQueuePlanned, opts.LearnerID, opts.CourseID, currentQueue.SessionID, "", currentQueue)
	if err != nil {
		return LessonQueue{}, err
	}
	stored, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
	if err != nil {
		return LessonQueue{}, err
	}
	if !stored {
		latest, latestErr := s.RecentQueue(opts.LearnerID, opts.CourseID)
		if latestErr != nil {
			return LessonQueue{}, latestErr
		}
		s.Logger.Debugf("discarded queue replenishment changed during commit learner=%s course=%s", opts.LearnerID, opts.CourseID)
		return latest, nil
	}
	s.Logger.Debugf("queue replenishment completed learner=%s course=%s queue=%s planner_added=%d total=%d", opts.LearnerID, opts.CourseID, currentQueue.ID, added, len(currentQueue.Items))
	return currentQueue, nil
}

func actionableQueueItems(queue LessonQueue, learner LearnerProfile, graph *Graph, now time.Time, debugUI bool) []QueueItem {
	items := make([]QueueItem, 0, len(queue.Items))
	for _, item := range queue.Items {
		if _, ok := graph.Nodes[item.NodeID]; !ok {
			continue
		}
		switch item.Type {
		case QueueLesson:
			definition, _ := lessonActivityForNode(graph.Course, item.NodeID)
			progress := learner.ActivityProgress[ActivityRef{ID: definition.ID, Version: definition.Version}.QualifiedID()]
			started := queueItemStarted(learner, queue.CourseID, queue.ID, item.NodeID)
			state := nodeLearningState(graph.Course, item.NodeID, learner)
			confirmationBlocked := item.RemediationID == "" && !started && (state.RecoveryRequired || state.NeedsCleanConfirmation)
			if (started || !nodeProgressionSatisfied(state)) && !confirmationBlocked && !isUnresolvedRemediationTarget(learner, queue.CourseID, item.NodeID) &&
				lessonAttemptFresh(progress, queue.CreatedAt) &&
				(item.RemediationID == "" || remediationQueueItemActionable(learner, queue.CourseID, item)) {
				items = append(items, item)
			}
		case QueueReview:
			forcedAvailable := debugUI && item.DebugForce && reviewAttemptFresh(learner, graph.Course, item, queue.CreatedAt)
			if (nodeCapabilityReviewDue(learner, queue.CourseID, graph.Course.ReleaseID, item.NodeID, now) && reviewAttemptFresh(learner, graph.Course, item, queue.CreatedAt)) || forcedAvailable {
				items = append(items, item)
			}
		case QueueRemedy:
			if remediationQueueItemActionable(learner, queue.CourseID, item) {
				items = append(items, item)
			}
		case QueueRetest:
			if remediationQueueItemActionable(learner, queue.CourseID, item) && remediationAttemptFresh(learner, item, queue.CreatedAt) {
				items = append(items, item)
			}
		case QueueDiagnostic:
			diagnostic := learner.Diagnostics[queue.CourseID]
			if diagnostic.Status == "active" && !diagnostic.Tested[item.NodeID] {
				items = append(items, item)
			}
		}
	}
	return items
}

func remediationQueueItemActionable(learner LearnerProfile, courseID ID, item QueueItem) bool {
	remediation, ok := learner.Remediations[item.RemediationID]
	if !ok || remediation.Status != RemediationOpen {
		return false
	}
	switch item.Type {
	case QueueRetest:
		return remediation.Target.CourseID == courseID && remediation.Target.NodeID == item.NodeID &&
			remediationPrerequisitesComplete(remediation) && !capabilitySatisfied(learner, remediation.TargetCapability, CapabilityReadyToLayer)
	case QueueLesson, QueueRemedy:
		for _, prerequisite := range remediation.Prerequisites {
			state := learner.CapabilityState[prerequisite.QualifiedID()]
			if prerequisite.CourseID == courseID && state.RollupNode.NodeID == item.NodeID {
				if remediation.CompletedPrerequisites[prerequisite.QualifiedID()] {
					return false
				}
				if item.Type == QueueRemedy {
					return capabilitySatisfied(learner, prerequisite, CapabilityReadyToLayer)
				}
				return !capabilitySatisfied(learner, prerequisite, CapabilityReadyToLayer)
			}
		}
	}
	return false
}

// A failed lesson closes that queue-scoped attempt. Starting it again in the
// same queue would replay completed problems and aggregate old mistakes into
// the new score, so retries must be served from a queue created after failure.
func lessonAttemptFresh(progress ActivityProgress, queueCreatedAt time.Time) bool {
	lastFinished := progress.LastFailureAt
	if progress.LastCompletedAt.After(lastFinished) {
		lastFinished = progress.LastCompletedAt
	}
	return lastFinished.IsZero() || !lastFinished.After(queueCreatedAt)
}

func queueItemStarted(profile LearnerProfile, courseID, queueID, nodeID ID) bool {
	if queueID == "" || nodeID == "" {
		return false
	}
	if stringFromAny(profile.Metadata[servedContentMetadataKey(courseID, queueID, nodeID, "served_at")]) != "" {
		return true
	}
	if len(completedProblemsFrom(profile, courseID, queueID, nodeID)) > 0 {
		return true
	}
	_, ok := storedWorkScreen(profile, courseID, queueID, nodeID)
	return ok
}

func queueItemFinished(profile LearnerProfile, courseID, queueID, nodeID ID) bool {
	finished, _ := profile.Metadata[finishedQueueItemKey(courseID, queueID, nodeID)].(bool)
	return finished
}

func finishedQueueItemKey(courseID, queueID, nodeID ID) string {
	return fmt.Sprintf("finished_queue_item:%s:%s:%s", courseID, queueID, nodeID)
}

// A delayed retrieval needs an attempt scope created after the preceding
// lesson or review. Otherwise node-level problem statistics from acquisition
// can be mistaken for evidence from the review bank.
func reviewAttemptFresh(learner LearnerProfile, course Course, item QueueItem, queueCreatedAt time.Time) bool {
	references := append([]CapabilityRef(nil), item.ReviewOf...)
	if len(references) == 0 {
		if definition, err := lessonActivityForNode(course, item.NodeID); err == nil {
			references = definition.CapabilityTargets
		}
	}
	for _, reference := range references {
		if learner.CapabilityState[reference.QualifiedID()].LastObservedAt.After(queueCreatedAt) {
			return false
		}
	}
	return true
}

func reviewAttemptFreshByNode(learner LearnerProfile, courseID ID, item QueueItem, queueCreatedAt time.Time) bool {
	references := append([]CapabilityRef(nil), item.ReviewOf...)
	if len(references) == 0 {
		for _, state := range learner.CapabilityState {
			if state.Capability.CourseID == courseID && state.RollupNode.NodeID == item.NodeID {
				references = append(references, state.Capability)
			}
		}
	}
	for _, reference := range references {
		if learner.CapabilityState[reference.QualifiedID()].LastObservedAt.After(queueCreatedAt) {
			return false
		}
	}
	return true
}

// Retest failures update the durable remediation case. A retest item created
// before that update is the completed attempt, not a reusable retry token.
func remediationAttemptFresh(learner LearnerProfile, item QueueItem, queueCreatedAt time.Time) bool {
	remediation, ok := learner.Remediations[item.RemediationID]
	return ok && !remediation.UpdatedAt.After(queueCreatedAt)
}

// Once a case has an actionable prerequisite or retest in this course, it
// interrupts unrelated queue work. Asking the same materializer used by the
// local selector avoids blocking a course while its next remediation step
// actually belongs to another course or is not yet on the frontier.
func (s Service) remediationWorkPending(learner LearnerProfile, courseID ID) (bool, error) {
	hasOpenCase := false
	for _, remediation := range learner.Remediations {
		if remediation.Status == RemediationOpen {
			hasOpenCase = true
			break
		}
	}
	if !hasOpenCase {
		return false, nil
	}
	courses, curriculum, err := s.curriculum()
	if err != nil {
		return false, err
	}
	course, ok := courses[courseID]
	if !ok {
		return false, fmt.Errorf("course %q not found", courseID)
	}
	return len(appendRemediationItems(course, curriculum, learner, nil, 1)) > 0, nil
}

// Answer evidence and completed-problem markers are scoped by queue ID. Once
// any lesson or retest attempt in a queue has failed, rotate the queue before
// serving more work so that a later retry cannot inherit that evidence or be
// starved by perpetual replenishment of the old queue.
func queueNeedsFreshAttemptScope(learner LearnerProfile, queue LessonQueue) bool {
	for _, item := range queue.Items {
		switch item.Type {
		case QueueLesson:
			if !lessonAttemptFresh(nodeActivityProgress(learner, queue.CourseID, item.NodeID), queue.CreatedAt) {
				return true
			}
		case QueueRetest:
			if item.RemediationID != "" && !remediationAttemptFresh(learner, item, queue.CreatedAt) {
				return true
			}
		}
	}
	return false
}

func queueItemNodeIDs(items []QueueItem) []ID {
	ids := make([]ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.NodeID)
	}
	return ids
}

func sameQueueItems(left, right []QueueItem) bool {
	return reflect.DeepEqual(left, right)
}

func (s Service) QueueRemaining(learnerID, courseID ID) (int, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return 0, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return 0, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return 0, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return 0, nil
	}
	return len(actionableQueueItems(queue, learner, graph, s.now(), s.DebugUI)), nil
}

func (s Service) QueueNeedsReplenishment(learnerID, courseID ID) (bool, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return false, err
	}
	if learner.Diagnostics[courseID].Status == "active" {
		return false, nil
	}
	remaining, err := s.QueueRemaining(learnerID, courseID)
	return remaining <= 1, err
}

func (s Service) BeginQueueReplenishment(learnerID, courseID ID) bool {
	if s.queues == nil {
		return true
	}
	key := string(learnerID) + "\x00" + string(courseID)
	s.queues.mu.Lock()
	defer s.queues.mu.Unlock()
	if s.queues.filling[key] {
		return false
	}
	s.queues.filling[key] = true
	s.queues.wg.Add(1)
	return true
}

func (s Service) EndQueueReplenishment(learnerID, courseID ID) {
	if s.queues == nil {
		return
	}
	key := string(learnerID) + "\x00" + string(courseID)
	s.queues.mu.Lock()
	delete(s.queues.filling, key)
	s.queues.mu.Unlock()
	s.queues.wg.Done()
}

// WaitForQueueReplenishments gives tests and graceful shutdown a precise
// boundary around background planning work.
func (s Service) WaitForQueueReplenishments() {
	if s.queues != nil {
		s.queues.wg.Wait()
	}
}

func (s Service) NextWorkItem(learnerID, courseID ID) (WorkItem, error) {
	if _, err := s.reconcileDueQueue(learnerID, courseID); err != nil && !errors.Is(err, ErrCourseReleaseChanged) {
		return WorkItem{}, err
	}
	work, err := s.nextWorkItemFromQueue(learnerID, courseID)
	if err == nil {
		learner, learnerErr := s.Learner(learnerID)
		if learnerErr != nil {
			return WorkItem{}, learnerErr
		}
		remediationPending, remediationErr := s.remediationWorkPending(learner, courseID)
		if remediationErr != nil {
			return WorkItem{}, remediationErr
		}
		if (work.Item.RemediationID != "" || !remediationPending) && !queueNeedsFreshAttemptScope(learner, work.Queue) {
			return s.recordContentServed(learnerID, work)
		}
		err = fmt.Errorf("%w: queue %q has no actionable remaining items after its attempt scope closed", ErrQueueUnavailable, work.Queue.ID)
	}
	if !isQueueUnavailableError(err) {
		return WorkItem{}, err
	}
	if _, bootstrapErr := s.EnsureQueueFloor(learnerID, courseID); bootstrapErr != nil {
		return WorkItem{}, bootstrapErr
	}
	work, err = s.nextWorkItemFromQueue(learnerID, courseID)
	if err != nil {
		return WorkItem{}, err
	}
	return s.recordContentServed(learnerID, work)
}

func (s Service) nextWorkItemFromQueue(learnerID, courseID ID) (WorkItem, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return WorkItem{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return WorkItem{}, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return WorkItem{}, fmt.Errorf("%w: no queue for learner %q course %q", ErrQueueUnavailable, learnerID, courseID)
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return WorkItem{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return WorkItem{}, err
	}
	s.Logger.Debugf("next work item scan learner=%s course=%s queue=%s items=%d", learnerID, courseID, queue.ID, len(queue.Items))
	diagnosticActive := learner.Diagnostics[courseID].Status == "active"
	for _, item := range queue.Items {
		node, ok := graph.Nodes[item.NodeID]
		if !ok {
			continue
		}
		switch item.Type {
		case QueueLesson:
			if diagnosticActive {
				continue
			}
			definition, _ := lessonActivityForNode(course, item.NodeID)
			progress := learner.ActivityProgress[ActivityRef{ID: definition.ID, Version: definition.Version}.QualifiedID()]
			started := queueItemStarted(learner, courseID, queue.ID, item.NodeID)
			state := nodeLearningState(course, item.NodeID, learner)
			confirmationBlocked := item.RemediationID == "" && !started && (state.RecoveryRequired || state.NeedsCleanConfirmation)
			if (started || !nodeProgressionSatisfied(state)) && !confirmationBlocked && !isUnresolvedRemediationTarget(learner, courseID, item.NodeID) &&
				lessonAttemptFresh(progress, queue.CreatedAt) &&
				(item.RemediationID == "" || remediationQueueItemActionable(learner, courseID, item)) {
				s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s reason=%q", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.Reason)
				return s.learnerWorkItemWithSupply(course, queue, item, node, learner, FreshItemTriggerRuntime)
			}
		case QueueReview:
			if diagnosticActive {
				continue
			}
			forcedAvailable := s.DebugUI && item.DebugForce && reviewAttemptFresh(learner, course, item, queue.CreatedAt)
			if (nodeCapabilityReviewDue(learner, courseID, course.ReleaseID, item.NodeID, s.now()) && reviewAttemptFresh(learner, course, item, queue.CreatedAt)) || forcedAvailable {
				s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s reason=%q", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.Reason)
				return s.learnerWorkItemWithSupply(course, queue, item, node, learner, FreshItemTriggerRuntime)
			}
		case QueueRemedy:
			if diagnosticActive {
				continue
			}
			if item.RemediationID != "" {
				if remediationQueueItemActionable(learner, courseID, item) {
					s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s remediation=%s", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.RemediationID)
					return s.learnerWorkItemWithSupply(course, queue, item, node, learner, FreshItemTriggerRuntime)
				}
				continue
			}
			if reviewAttemptFresh(learner, course, item, queue.CreatedAt) {
				s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s reason=%q", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.Reason)
				return s.learnerWorkItemWithSupply(course, queue, item, node, learner, FreshItemTriggerRuntime)
			}
		case QueueRetest:
			if diagnosticActive {
				continue
			}
			if remediationQueueItemActionable(learner, courseID, item) && remediationAttemptFresh(learner, item, queue.CreatedAt) {
				s.Logger.Debugf("next work item selected learner=%s course=%s queue=%s type=%s node=%s remediation=%s", learnerID, courseID, queue.ID, item.Type, item.NodeID, item.RemediationID)
				return s.learnerWorkItemWithSupply(course, queue, item, node, learner, FreshItemTriggerRuntime)
			}
		case QueueDiagnostic:
			diagnostic := learner.Diagnostics[courseID]
			if diagnostic.Status == "active" && !diagnostic.Tested[item.NodeID] {
				return learnerWorkItem(course, queue, item, node, workPositionFrom(learner, courseID, queue.ID, item.NodeID), learner)
			}
		}
	}
	return WorkItem{}, fmt.Errorf("%w: queue %q has no actionable remaining items", ErrQueueUnavailable, queue.ID)
}

func (s Service) learnerWorkItemWithSupply(course Course, queue LessonQueue, item QueueItem, node LessonNode, learner LearnerProfile, trigger FreshItemJobTrigger) (WorkItem, error) {
	if _, err := s.EnsureFreshItemSupply(learner.LearnerID, course.ID, item, trigger); err != nil {
		s.Logger.Errorf("fresh-item supply scheduling failed learner=%s capability_node=%s error=%v", learner.LearnerID, item.NodeID, err)
	}
	return learnerWorkItem(course, queue, item, node, workPositionFrom(learner, course.ID, queue.ID, item.NodeID), learner)
}

func learnerWorkItem(course Course, queue LessonQueue, item QueueItem, node LessonNode, position WorkPosition, learner LearnerProfile) (WorkItem, error) {
	activity, err := lessonActivityForNode(course, node.ID)
	if err != nil {
		return WorkItem{}, err
	}
	node = problemsForActiveQueueItem(node, item, learner, course.ID, queue)
	var lessonBet *LessonBet
	if bet, ok := activeLessonBet(learner, course.ID, queue.ID, item.NodeID); ok && item.Type == QueueLesson {
		node = problemsForSelectedProblems(node, bet.SelectedProblems)
		position.ScreenIndex = firstIncompleteProblemIndex(node, position.CompletedProblems)
		betCopy := bet
		lessonBet = &betCopy
	}
	return WorkItem{
		Queue:       queue,
		Item:        item,
		Node:        sanitizeNodeForWork(node),
		Activities:  []ActivityDefinition{activity},
		MediaAssets: mediaAssetsForNode(course, node),
		Position:    position,
		LessonBet:   lessonBet,
		CanBet: item.Type == QueueLesson && lessonBet == nil && !isNonAssessableCourseOrientation(node) &&
			len(position.CompletedProblems) == 0 && !lessonBetWasAttempted(learner, course.ID, queue.ID, item.NodeID),
	}, nil
}

func lessonBetWasAttempted(learner LearnerProfile, courseID, queueID, nodeID ID) bool {
	attempted, _ := learner.Metadata[lessonBetAttemptKey(courseID, queueID, nodeID)].(bool)
	return attempted
}

// problemsForQueueItem caps each knowledge point at three visible problems.
// Initial work uses the first acquisition cases; later retrieval draws from
// unused acquisition cases plus the authored review reserve.
func problemsForQueueItem(node LessonNode, item QueueItem) LessonNode {
	return problemsForQueueItemForLearner(node, item, LearnerProfile{}, "", time.Time{})
}

func problemsForQueueItemForLearner(node LessonNode, item QueueItem, learner LearnerProfile, courseID ID, queueCreatedAt time.Time) LessonNode {
	return problemsForQueueItemForLearnerAtRelease(node, item, learner, courseID, "", queueCreatedAt)
}

func problemsForQueueItemForLearnerAtRelease(node LessonNode, item QueueItem, learner LearnerProfile, courseID, releaseID ID, queueCreatedAt time.Time) LessonNode {
	node.KnowledgePoints = append([]KnowledgePoint(nil), node.KnowledgePoints...)
	useReviewReserve := item.Type == QueueReview || item.Type == QueueRemedy || item.Type == QueueRetest
	for kpIndex := range node.KnowledgePoints {
		point := node.KnowledgePoints[kpIndex]
		if !useReviewReserve {
			acquisition := orderedProblemsByExposure(problemPartitionCandidates(point, GeneratedPartitionAcquisition), learner, courseID, releaseID, node.ID, point.ID, queueCreatedAt)
			if len(acquisition) > maxProblemsPerKnowledgePoint {
				acquisition = acquisition[:maxProblemsPerKnowledgePoint]
			}
			node.KnowledgePoints[kpIndex].Problems = acquisition
			continue
		}
		preferred := orderedProblemsByExposure(problemPartitionCandidates(point, GeneratedPartitionReview), learner, courseID, releaseID, node.ID, point.ID, queueCreatedAt)
		if len(preferred) > maxProblemsPerKnowledgePoint {
			preferred = preferred[:maxProblemsPerKnowledgePoint]
		}
		node.KnowledgePoints[kpIndex].Problems = preferred
	}
	return node
}

func problemCompletedBefore(learner LearnerProfile, courseID, releaseID, nodeID, knowledgePointID, problemID ID, before time.Time) bool {
	for _, completion := range learner.ProblemCompletions {
		if completion.CourseID != courseID || completion.ReleaseID != releaseID || completion.NodeID != nodeID ||
			completion.KnowledgePointID != knowledgePointID || completion.ProblemID != problemID {
			continue
		}
		return before.IsZero() || !completion.FirstCompletedAt.After(before)
	}
	return false
}

func problemsForSelectedProblems(node LessonNode, selected []CompletedProblem) LessonNode {
	node.KnowledgePoints = append([]KnowledgePoint(nil), node.KnowledgePoints...)
	for kpIndex := range node.KnowledgePoints {
		problems := node.KnowledgePoints[kpIndex].Problems
		filtered := make([]Problem, 0, len(problems))
		for _, problem := range problems {
			if containsCompletedProblem(selected, node.KnowledgePoints[kpIndex].ID, problem.ID) {
				filtered = append(filtered, problem)
			}
		}
		node.KnowledgePoints[kpIndex].Problems = filtered
	}
	return node
}

func firstIncompleteProblemIndex(node LessonNode, completed []CompletedProblem) int {
	index := 0
	for _, knowledgePoint := range node.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			if !containsCompletedProblem(completed, knowledgePoint.ID, problem.ID) {
				return index
			}
			index++
		}
	}
	if index > 0 {
		return index - 1
	}
	return 0
}

func queueItemsForNode(queue LessonQueue, nodeID ID) []QueueItem {
	items := make([]QueueItem, 0, 1)
	for _, item := range queue.Items {
		if item.NodeID == nodeID {
			items = append(items, item)
		}
	}
	return items
}

func problemsForActiveQueueItem(node LessonNode, item QueueItem, learner LearnerProfile, courseID ID, queue LessonQueue) LessonNode {
	if selected, frozen := workSelectionFromProfile(learner, courseID, queue.ID, item.NodeID); frozen {
		return problemsForSelectedProblems(node, selected)
	}
	projected := problemsForQueueItemForLearnerAtRelease(node, item, learner, courseID, queue.ReleaseID, queue.CreatedAt)
	if item.Type == QueueDiagnostic {
		projected = diagnosticNode(projected)
	}
	return projected
}

func problemAvailableForQueueItems(node LessonNode, knowledgePointID, problemID ID, items []QueueItem, learner LearnerProfile, courseID ID, queue LessonQueue) bool {
	for _, item := range items {
		projected := problemsForActiveQueueItem(node, item, learner, courseID, queue)
		if bet, ok := activeLessonBet(learner, courseID, queue.ID, item.NodeID); ok && item.Type == QueueLesson {
			projected = problemsForSelectedProblems(projected, bet.SelectedProblems)
		}
		for _, knowledgePoint := range projected.KnowledgePoints {
			if knowledgePoint.ID != knowledgePointID {
				continue
			}
			for _, problem := range knowledgePoint.Problems {
				if problem.ID == problemID {
					return true
				}
			}
		}
	}
	return false
}

func diagnosticNode(node LessonNode) LessonNode {
	for kpIndex := len(node.KnowledgePoints) - 1; kpIndex >= 0; kpIndex-- {
		kp := node.KnowledgePoints[kpIndex]
		if len(kp.Problems) == 0 {
			continue
		}
		kp.Problems = []Problem{kp.Problems[len(kp.Problems)-1]}
		node.KnowledgePoints = []KnowledgePoint{kp}
		return node
	}
	return node
}

func mediaAssetsForNode(course Course, node LessonNode) []MediaAsset {
	referenced := map[ID]bool{}
	addReferences := func(references []MediaReference) {
		for _, reference := range references {
			referenced[reference.AssetID] = true
		}
	}
	addReferences(node.Media)
	for _, knowledgePoint := range node.KnowledgePoints {
		addReferences(knowledgePoint.Media)
		for _, attachment := range knowledgePoint.ExampleMedia {
			addReferences(attachment.Media)
		}
		for _, problem := range knowledgePoint.Problems {
			addReferences(problem.Media)
		}
	}
	assetsByID := make(map[ID]MediaAsset, len(course.MediaAssets))
	for _, asset := range course.MediaAssets {
		assetsByID[asset.ID] = asset
	}
	for changed := true; changed; {
		changed = false
		for id := range referenced {
			asset, ok := assetsByID[id]
			if !ok {
				continue
			}
			for _, related := range []ID{asset.PosterAssetID, asset.FallbackAssetID} {
				if related != "" && !referenced[related] {
					referenced[related] = true
					changed = true
				}
			}
		}
	}
	assets := make([]MediaAsset, 0, len(referenced))
	for _, asset := range course.MediaAssets {
		if referenced[asset.ID] {
			assets = append(assets, asset)
		}
	}
	return assets
}

func (s Service) StartDebugReviewNow(learnerID, courseID, nodeID ID) (LessonQueue, error) {
	if !s.DebugUI {
		return LessonQueue{}, errors.New("debug UI is not enabled")
	}
	if learnerID == "" || courseID == "" || nodeID == "" {
		return LessonQueue{}, errors.New("learner_id, course_id, and node_id are required")
	}
	// Debug review creation and the local queue floor both replace the active
	// queue. Serialize them so an in-flight floor cannot overwrite the review
	// the learner just requested.
	if s.queues != nil {
		s.queues.mu.Lock()
		defer s.queues.mu.Unlock()
	}
	course, err := s.Course(courseID)
	if err != nil {
		return LessonQueue{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	if _, ok := graph.Nodes[nodeID]; !ok {
		return LessonQueue{}, fmt.Errorf("node %q not found", nodeID)
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	definition, err := lessonActivityForNode(course, nodeID)
	if err != nil {
		return LessonQueue{}, err
	}
	var scheduled []CapabilityRef
	for _, reference := range definition.CapabilityTargets {
		if capabilityHasReviewSchedule(learner, reference) {
			scheduled = append(scheduled, reference)
		}
	}
	if len(scheduled) == 0 {
		return LessonQueue{}, fmt.Errorf("review %q is not scheduled", nodeID)
	}
	session, err := s.StartSession(learnerID, courseID, time.Now().UnixNano())
	if err != nil {
		return LessonQueue{}, err
	}
	if session.ReleaseID != course.ReleaseID {
		return LessonQueue{}, fmt.Errorf("%w: session %q started on %q while selecting %q",
			ErrCourseReleaseChanged, session.ID, session.ReleaseID, course.ReleaseID)
	}
	now := s.now()
	queue := LessonQueue{
		ID:        ID(fmt.Sprintf("queue_debug_review_%d", time.Now().UnixNano())),
		CourseID:  courseID,
		ReleaseID: course.ReleaseID,
		SessionID: session.ID,
		Seed:      session.Seed,
		CreatedAt: now,
		Items: []QueueItem{{
			Type:       QueueReview,
			NodeID:     nodeID,
			Reason:     "Debug UI: review requested immediately",
			ReviewOf:   scheduled,
			AgentRank:  1,
			DebugForce: true,
		}},
		AgentTrace: AgentTrace{Provider: "debug-ui", At: now},
	}
	event, err := NewEvent(EventQueuePlanned, learnerID, courseID, session.ID, "", queue)
	if err != nil {
		return LessonQueue{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LessonQueue{}, err
	}
	s.Logger.Debugf("debug review queued learner=%s course=%s node=%s due_at=%s queue=%s", learnerID, courseID, nodeID, todayNodeDueAt(learner, courseID, nodeID).Format(time.RFC3339), queue.ID)
	return queue, nil
}

// StartDiagnostic begins a short, adaptive placement check. Diagnostic items
// sample beyond the normal frontier and create expiring placement hypotheses,
// never capability evidence. Confirmation is deliberately scheduled later.
func (s Service) StartDiagnostic(learnerID, courseID ID, maxQuestions int) (LessonQueue, error) {
	if learnerID == "" || courseID == "" {
		return LessonQueue{}, errors.New("learner_id and course_id are required")
	}
	if maxQuestions <= 0 {
		maxQuestions = 6
	}
	if maxQuestions > 12 {
		maxQuestions = 12
	}
	course, err := s.Course(courseID)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	if learner.Diagnostics[courseID].Status == "active" {
		return LessonQueue{}, errors.New("diagnostic is already active")
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LessonQueue{}, err
	}
	prospective := DiagnosticRecord{
		CourseID: courseID, Status: "active", MaxQuestions: maxQuestions,
		Tested: map[ID]bool{}, Passed: map[ID]bool{},
	}
	if _, err := selectDiagnosticQueueItem(graph, learner, prospective); err != nil {
		return LessonQueue{}, err
	}
	event, err := NewEvent(EventDiagnosticStarted, learnerID, courseID, "", "", DiagnosticStartedPayload{MaxQuestions: maxQuestions})
	if err != nil {
		return LessonQueue{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LessonQueue{}, err
	}
	return s.EnsureQueueFloor(learnerID, courseID)
}

// CancelDiagnostic abandons an active placement check without changing the
// evidence already recorded. Its diagnostic queue and saved page position are
// removed so the next ordinary course request can schedule normal work.
func (s Service) CancelDiagnostic(learnerID, courseID ID) (LearnerProfile, error) {
	if learnerID == "" || courseID == "" {
		return LearnerProfile{}, errors.New("learner_id and course_id are required")
	}
	if _, err := s.Course(courseID); err != nil {
		return LearnerProfile{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	if learner.Diagnostics[courseID].Status != "active" {
		return learner, nil
	}
	event, err := NewEvent(EventDiagnosticCancelled, learnerID, courseID, "", "", nil)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("diagnostic cancelled learner=%s course=%s", learnerID, courseID)
	return s.Learner(learnerID)
}

func selectDiagnosticQueueItem(graph *Graph, learner LearnerProfile, diagnostic DiagnosticRecord) (QueueItem, error) {
	depthMemo := map[ID]int{}
	var depth func(ID) int
	depth = func(id ID) int {
		if value, ok := depthMemo[id]; ok {
			return value
		}
		best := 0
		for prerequisite := range graph.Prerequisites[id] {
			if candidate := depth(prerequisite) + 1; candidate > best {
				best = candidate
			}
		}
		depthMemo[id] = best
		return best
	}
	maxDepth, lower, upper := 0, -1, int(^uint(0)>>1)
	for id, node := range graph.Nodes {
		if isNonAssessableCourseOrientation(node) {
			continue
		}
		d := depth(id)
		if d > maxDepth {
			maxDepth = d
		}
		if diagnostic.Tested[id] {
			if diagnostic.Passed[id] && d > lower {
				lower = d
			}
			if !diagnostic.Passed[id] && d < upper {
				upper = d
			}
		}
	}
	if upper == int(^uint(0)>>1) {
		upper = maxDepth + 1
	}
	target := (lower + upper) / 2
	if lower < 0 && upper == maxDepth+1 {
		target = maxDepth / 2
	}
	ids := make([]ID, 0, len(graph.Nodes))
	for id, node := range graph.Nodes {
		if isNonAssessableCourseOrientation(node) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	bestDistance := int(^uint(0) >> 1)
	var selected ID
	for _, id := range ids {
		if !diagnosticNodeEligible(graph, learner, diagnostic, id) {
			continue
		}
		d := depth(id)
		if d <= lower || d >= upper {
			continue
		}
		distance := d - target
		if distance < 0 {
			distance = -distance
		}
		if selected == "" || distance < bestDistance {
			selected, bestDistance = id, distance
		}
	}
	if selected == "" {
		for _, id := range ids {
			if diagnosticNodeEligible(graph, learner, diagnostic, id) {
				selected = id
				break
			}
		}
	}
	if selected == "" {
		return QueueItem{}, errors.New("diagnostic has no useful untested course nodes")
	}
	return QueueItem{Type: QueueDiagnostic, NodeID: selected, Reason: "Adaptive placement check near the current knowledge boundary"}, nil
}

func diagnosticNodeEligible(graph *Graph, learner LearnerProfile, diagnostic DiagnosticRecord, nodeID ID) bool {
	if diagnostic.Tested[nodeID] || isNonAssessableCourseOrientation(graph.Nodes[nodeID]) {
		return false
	}
	state := nodeLearningState(graph.Course, nodeID, learner)
	return !state.RecoveryRequired && (!state.ReadyToLayer || state.ConditionalReady)
}

func (s Service) RecordWorkProgress(update WorkProgressUpdate) error {
	if update.ScreenIndex < 0 {
		return errors.New("screen index cannot be negative")
	}
	if update.LearnerID == "" || update.CourseID == "" || update.QueueID == "" || update.NodeID == "" {
		return errors.New("learner_id, course_id, queue_id, and node_id are required")
	}
	learner, err := s.Learner(update.LearnerID)
	if err != nil {
		return err
	}
	course, err := s.Course(update.CourseID)
	if err != nil {
		return err
	}
	queue, ok := learner.Queues[update.CourseID]
	if !ok || queue.ID != update.QueueID || (update.SessionID != "" && queue.SessionID != update.SessionID) {
		return errors.New("work progress does not belong to the active queue")
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return err
	}
	if len(queueItemsForNode(queue, update.NodeID)) == 0 {
		return errors.New("work progress node is not in the active queue")
	}
	update.SessionID = queue.SessionID
	if _, ok := activeLessonBet(learner, update.CourseID, update.QueueID, update.NodeID); ok {
		return errors.New("lesson bet navigation cannot replace the saved lesson position")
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

// StartLessonBet opens a one- or two-problem acceleration check without
// replacing ordinary lesson progress. The learner may start it only before
// attempting lesson problems, which keeps its evidence isolated and lets a
// failed check return to the exact reading or example screen.
func (s Service) StartLessonBet(request StartLessonBetRequest) (WorkItem, error) {
	if request.LearnerID == "" || request.CourseID == "" || request.QueueID == "" || request.NodeID == "" {
		return WorkItem{}, errors.New("learner_id, course_id, queue_id, and node_id are required")
	}
	if request.ScreenIndex < 0 {
		return WorkItem{}, errors.New("screen index cannot be negative")
	}
	learner, err := s.Learner(request.LearnerID)
	if err != nil {
		return WorkItem{}, err
	}
	queue, ok := learner.Queues[request.CourseID]
	if !ok || queue.ID != request.QueueID || (request.SessionID != "" && queue.SessionID != request.SessionID) {
		return WorkItem{}, errors.New("lesson bet does not belong to the active queue")
	}
	if _, ok := activeLessonBet(learner, request.CourseID, request.QueueID, request.NodeID); ok {
		return s.NextWorkItem(request.LearnerID, request.CourseID)
	}

	work, err := s.nextWorkItemFromQueue(request.LearnerID, request.CourseID)
	if err != nil {
		return WorkItem{}, err
	}
	if work.Queue.ID != request.QueueID || work.Item.NodeID != request.NodeID || work.Item.Type != QueueLesson {
		return WorkItem{}, errors.New("only the active new lesson can be bet on")
	}
	if isNonAssessableCourseOrientation(work.Node) {
		return WorkItem{}, errors.New("this reading-only lesson does not need an acceleration check")
	}
	if work.Position.ScreenIndex != request.ScreenIndex {
		return WorkItem{}, errors.New("lesson bet must save the learner's current screen")
	}
	if _, frozen := workSelectionFromProfile(learner, request.CourseID, request.QueueID, request.NodeID); !frozen {
		work, err = s.recordContentServed(request.LearnerID, work)
		if err != nil {
			return WorkItem{}, err
		}
	}
	validScreen, readingScreen := lessonScreenLocation(work.Node, request.ScreenIndex)
	if !validScreen {
		return WorkItem{}, errors.New("lesson bet return screen is outside the lesson")
	}
	if !readingScreen {
		return WorkItem{}, errors.New("start a lesson bet from a lesson or worked-example page")
	}
	stats, err := s.Store.ProblemAttemptStats(
		request.LearnerID,
		request.CourseID,
		queue.SessionID,
		queue.ID,
		request.NodeID,
	)
	if err != nil {
		return WorkItem{}, err
	}
	if stats.Attempts > 0 {
		return WorkItem{}, errors.New("a lesson bet must be placed before attempting lesson problems")
	}
	selected := selectLessonBetProblems(work.Node)
	if len(selected) == 0 {
		return WorkItem{}, errors.New("lesson has no problems available for an acceleration check")
	}
	event, err := NewEvent(EventLessonBetStarted, request.LearnerID, request.CourseID, queue.SessionID, request.NodeID, LessonBetStartedPayload{
		QueueID:           queue.ID,
		ReturnScreenIndex: request.ScreenIndex,
		SelectedProblems:  selected,
	})
	if err != nil {
		return WorkItem{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return WorkItem{}, err
	}
	s.Logger.Debugf("lesson bet started learner=%s course=%s queue=%s node=%s return_screen=%d problems=%d", request.LearnerID, request.CourseID, queue.ID, request.NodeID, request.ScreenIndex, len(selected))
	return s.NextWorkItem(request.LearnerID, request.CourseID)
}

func lessonScreenLocation(node LessonNode, target int) (valid, reading bool) {
	index := 0
	for _, knowledgePoint := range node.KnowledgePoints {
		if index == target {
			return true, true
		}
		index++
		seenExamples := map[string]bool{}
		for _, example := range append([]string{knowledgePoint.Example}, knowledgePoint.Examples...) {
			example = strings.TrimSpace(example)
			if example == "" || seenExamples[example] {
				continue
			}
			seenExamples[example] = true
			if index == target {
				return true, true
			}
			index++
		}
		for range knowledgePoint.Problems {
			if index == target {
				return true, false
			}
			index++
		}
	}
	return false, false
}

func selectLessonBetProblems(node LessonNode) []CompletedProblem {
	selected := make([]CompletedProblem, 0, maxLessonBetProblems)
	for _, knowledgePoint := range node.KnowledgePoints {
		if len(knowledgePoint.Problems) == 0 {
			continue
		}
		problem := knowledgePoint.Problems[len(knowledgePoint.Problems)-1]
		selected = append(selected, CompletedProblem{KnowledgePointID: knowledgePoint.ID, ProblemID: problem.ID})
		if len(selected) == maxLessonBetProblems {
			return selected
		}
	}
	for _, knowledgePoint := range node.KnowledgePoints {
		for problemIndex := len(knowledgePoint.Problems) - 2; problemIndex >= 0; problemIndex-- {
			problem := knowledgePoint.Problems[problemIndex]
			selected = append(selected, CompletedProblem{KnowledgePointID: knowledgePoint.ID, ProblemID: problem.ID})
			if len(selected) == maxLessonBetProblems {
				return selected
			}
		}
	}
	return selected
}

func (s Service) SubmitAnswer(ctx context.Context, submission AnswerSubmission) (AnswerEvaluation, error) {
	if strings.TrimSpace(submission.Answer) == "" && !submission.Deferred {
		return AnswerEvaluation{}, errors.New("answer is required")
	}
	if submission.DurationMS < 0 || submission.DurationMS > int64(4*time.Hour/time.Millisecond) {
		return AnswerEvaluation{}, errors.New("duration_ms must be between 0 and four hours")
	}
	course, err := s.Course(submission.CourseID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	learner, err := s.Learner(submission.LearnerID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	var activeItems []QueueItem
	var activeQueue LessonQueue
	if submission.QueueID != "" {
		queue, ok := learner.Queues[submission.CourseID]
		if !ok || queue.ID != submission.QueueID || (submission.SessionID != "" && queue.SessionID != submission.SessionID) {
			return AnswerEvaluation{}, errors.New("answer does not belong to the active queue")
		}
		activeItems = queueItemsForNode(queue, submission.NodeID)
		if len(activeItems) == 0 {
			return AnswerEvaluation{}, errors.New("answer node is not in the active queue")
		}
		activeQueue = queue
		submission.SessionID = queue.SessionID
	}
	node, kp, problem, err := findProblem(course, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	capability, ok := courseCapability(course, CapabilityRef{CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: kp.ID})
	if !ok {
		return AnswerEvaluation{}, fmt.Errorf("knowledge point %q has no authored capability", kp.ID)
	}
	if submission.QueueID != "" && !problemAvailableForQueueItems(node, submission.KnowledgePointID, submission.ProblemID, activeItems, learner, submission.CourseID, activeQueue) {
		return AnswerEvaluation{}, errors.New("problem is not available for this queue item")
	}
	version, err := s.actionContentVersion(learner, course, submission.QueueID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	var result AnswerEvaluation
	s.Logger.Debugf("answer evaluation start learner=%s course=%s node=%s kp=%s problem=%s type=%s", submission.LearnerID, submission.CourseID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID, problem.Type)
	if submission.Deferred {
		result = deferredAnswerEvaluation(capability)
	} else {
		switch problem.Type {
		case ProblemMultipleChoice:
			result = EvaluateMultipleChoice(problem, capability, submission.Answer)
			if !result.Satisfactory && s.Evaluator != nil {
				generated, generationErr := s.Evaluator.EvaluateAnswer(ctx, AnswerEvaluationRequest{
					Course:         course,
					Node:           node,
					KnowledgePoint: kp,
					Capability:     capability,
					Problem:        problem,
					Answer:         submission.Answer,
					Learner:        LearnerForPlanner(learner),
				})
				if generationErr != nil {
					s.Logger.Warnf("Socratic hint generation failed learner=%s problem=%s error=%v", submission.LearnerID, submission.ProblemID, generationErr)
				} else {
					generated.Satisfactory = false
					generated = finalizeAnswerEvaluation(generated, problem, capability)
					result.Hint = generated.Hint
					result.Feedback = generated.Feedback
					result.AgentTrace = generated.AgentTrace
					result.Evaluator = "code+" + strings.TrimSpace(generated.Evaluator)
					if result.Evaluator == "code+" {
						result.Evaluator = "code+model"
					}
				}
			}
		case ProblemWritten, "":
			if s.Evaluator == nil {
				return AnswerEvaluation{}, errors.New("written answer evaluator is not configured")
			}
			result, err = s.Evaluator.EvaluateAnswer(ctx, AnswerEvaluationRequest{
				Course:         course,
				Node:           node,
				KnowledgePoint: kp,
				Capability:     capability,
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
	}
	result = finalizeAnswerEvaluation(result, problem, capability)
	if strings.TrimSpace(result.Evaluator) == "" {
		result.Evaluator = "model"
	}
	practiceMode := ""
	if _, ok := activeLessonBet(learner, submission.CourseID, submission.QueueID, submission.NodeID); ok {
		practiceMode = PracticeModeLessonBet
		result.LessonBetFailed = !result.Satisfactory
	}
	observedAt := s.now()
	evidence, err := s.answerEvidence(
		learner, course, submission, activeItems, result, version, observedAt,
		submission.QueueID != "",
	)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event, err := NewEvent(EventProblemAnswered, submission.LearnerID, submission.CourseID, submission.SessionID, submission.NodeID, ProblemAnsweredPayload{
		QueueID:          submission.QueueID,
		ReleaseID:        course.ReleaseID,
		KnowledgePointID: submission.KnowledgePointID,
		ProblemID:        submission.ProblemID,
		Answer:           submission.Answer,
		Deferred:         submission.Deferred,
		Satisfactory:     result.Satisfactory,
		Feedback:         result.Feedback,
		Hint:             result.Hint,
		Evaluator:        result.Evaluator,
		DurationMS:       submission.DurationMS,
		ContentVersion:   version,
		PracticeMode:     practiceMode,
		Evidence:         evidence,
	})
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event.At = observedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return AnswerEvaluation{}, err
	}
	if submission.QueueID != "" && strings.TrimSpace(result.Hint) != "" {
		if _, assistanceErr := s.RecordAssistance(AssistanceRequest{
			LearnerID: submission.LearnerID, CourseID: submission.CourseID,
			SessionID: submission.SessionID, QueueID: submission.QueueID, NodeID: submission.NodeID,
			KnowledgePointID: submission.KnowledgePointID, ProblemID: submission.ProblemID,
			Kind: AssistanceEvaluatorHint, Level: 2, Target: "retry reasoning",
			ContentRevealed: false,
		}, "evaluator:"+result.Evaluator); assistanceErr != nil {
			s.Logger.Errorf("record evaluator assistance learner=%s queue=%s problem=%s error=%v", submission.LearnerID, submission.QueueID, submission.ProblemID, assistanceErr)
		}
	}
	for _, item := range activeItems {
		if _, supplyErr := s.EnsureFreshItemSupply(submission.LearnerID, submission.CourseID, item, FreshItemTriggerRuntime); supplyErr != nil {
			s.Logger.Errorf("answer fresh-item supply scheduling failed learner=%s node=%s error=%v", submission.LearnerID, submission.NodeID, supplyErr)
		}
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s kp=%s problem=%s satisfactory=%t evaluator=%s", event.Type, submission.LearnerID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID, result.Satisfactory, result.Evaluator)
	return result, nil
}

// DebugSkipProblem records a satisfactory attempt without invoking an answer
// evaluator. The service-level gate prevents a crafted request from enabling
// this behavior when debug mode is off.
func (s Service) DebugSkipProblem(submission AnswerSubmission) (AnswerEvaluation, error) {
	if !s.DebugUI {
		return AnswerEvaluation{}, errors.New("debug UI is not enabled")
	}
	if submission.LearnerID == "" || submission.CourseID == "" || submission.NodeID == "" || submission.KnowledgePointID == "" || submission.ProblemID == "" {
		return AnswerEvaluation{}, errors.New("learner_id, course_id, node_id, knowledge_point_id, and problem_id are required")
	}
	course, err := s.Course(submission.CourseID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	node, knowledgePoint, problem, err := findProblem(course, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	capability, ok := courseCapability(course, CapabilityRef{CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: knowledgePoint.ID})
	if !ok {
		return AnswerEvaluation{}, fmt.Errorf("knowledge point %q has no authored capability", knowledgePoint.ID)
	}
	learner, err := s.Learner(submission.LearnerID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	queue, ok := learner.Queues[submission.CourseID]
	if !ok || submission.QueueID == "" || queue.ID != submission.QueueID {
		return AnswerEvaluation{}, errors.New("debug skip requires the active queue")
	}
	submission.SessionID = queue.SessionID
	version, err := s.actionContentVersion(learner, course, submission.QueueID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	activeItems := queueItemsForNode(queue, submission.NodeID)
	if len(activeItems) == 0 {
		return AnswerEvaluation{}, errors.New("debug skip problem is not part of the active queue")
	}
	if !problemAvailableForQueueItems(node, submission.KnowledgePointID, submission.ProblemID, activeItems, learner, submission.CourseID, queue) {
		return AnswerEvaluation{}, errors.New("debug skip problem is not available for this queue item")
	}
	result := AnswerEvaluation{
		Satisfactory: true,
		Feedback:     "Marked correct by the debug problem skip.",
		Evaluator:    "debug-skip",
		Confidence:   1,
	}
	for _, criterion := range capability.Criteria {
		result.Criteria = append(result.Criteria, CriterionJudgment{
			Criterion: string(criterion.ID), Outcome: EvidenceSatisfactory, Score: 1, Confidence: 1,
		})
	}
	result = finalizeAnswerEvaluation(result, problem, capability)
	practiceMode := ""
	if _, ok := activeLessonBet(learner, submission.CourseID, submission.QueueID, submission.NodeID); ok {
		practiceMode = PracticeModeLessonBet
	}
	observedAt := s.now()
	evidence, err := s.answerEvidence(learner, course, submission, activeItems, result, version, observedAt, false)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event, err := NewEvent(EventProblemAnswered, submission.LearnerID, submission.CourseID, submission.SessionID, submission.NodeID, ProblemAnsweredPayload{
		QueueID:          submission.QueueID,
		ReleaseID:        course.ReleaseID,
		KnowledgePointID: submission.KnowledgePointID,
		ProblemID:        submission.ProblemID,
		Answer:           "[debug skip]",
		Satisfactory:     true,
		Feedback:         result.Feedback,
		Evaluator:        result.Evaluator,
		ContentVersion:   version,
		PracticeMode:     practiceMode,
		Evidence:         evidence,
	})
	if err != nil {
		return AnswerEvaluation{}, err
	}
	event.At = observedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return AnswerEvaluation{}, err
	}
	s.Logger.Debugf("debug problem skipped learner=%s course=%s queue=%s node=%s kp=%s problem=%s", submission.LearnerID, submission.CourseID, submission.QueueID, submission.NodeID, submission.KnowledgePointID, submission.ProblemID)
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
	question.Conversation = normalizedTutorConversation(question.Conversation)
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
	if question.KnowledgePointID != "" {
		found := false
		for _, knowledgePoint := range node.KnowledgePoints {
			if knowledgePoint.ID == question.KnowledgePointID {
				found = true
				break
			}
		}
		if !found {
			return TutorAnswer{}, fmt.Errorf("knowledge point %q not found in node %q", question.KnowledgePointID, question.NodeID)
		}
	}
	if question.ProblemID != "" {
		if question.KnowledgePointID == "" {
			return TutorAnswer{}, errors.New("knowledge_point_id is required when problem_id is provided")
		}
		if _, _, _, err := findProblem(course, question.NodeID, question.KnowledgePointID, question.ProblemID); err != nil {
			return TutorAnswer{}, err
		}
	}
	version, err := s.actionContentVersion(learner, course, question.QueueID, question.NodeID, question.KnowledgePointID, question.ProblemID)
	if err != nil {
		return TutorAnswer{}, err
	}
	if screenIndex, ok := storedWorkScreen(learner, question.CourseID, question.QueueID, question.NodeID); ok {
		question.ScreenIndex = screenIndex
	}
	if question.QueueID != "" {
		if queue, active := learner.Queues[question.CourseID]; active && queue.ID == question.QueueID && (question.SessionID == "" || queue.SessionID == question.SessionID) {
			items := queueItemsForNode(queue, question.NodeID)
			if len(items) > 0 {
				node = problemsForActiveQueueItem(node, items[0], learner, question.CourseID, queue)
				if bet, activeBet := activeLessonBet(learner, question.CourseID, queue.ID, question.NodeID); activeBet && items[0].Type == QueueLesson {
					node = problemsForSelectedProblems(node, bet.SelectedProblems)
				}
			}
		}
	}
	isProblem, err := isProblemScreen(node, question.ScreenIndex)
	if err != nil {
		return TutorAnswer{}, err
	}
	if isProblem {
		return TutorAnswer{}, errors.New("ask is only available on lesson screens")
	}
	page, err := tutorLessonPage(node, question.ScreenIndex)
	if err != nil {
		return TutorAnswer{}, err
	}
	node = lessonOnlyNode(node)
	s.Logger.Debugf("tutor question start learner=%s course=%s node=%s screen=%d", question.LearnerID, question.CourseID, question.NodeID, question.ScreenIndex)
	answer, err := s.Tutor.AskTutor(ctx, TutorRequest{
		Course:        course,
		Node:          node,
		LessonPage:    page,
		Learner:       learner,
		Question:      question,
		Introspection: newServiceTutorContextReader(s, question.LearnerID),
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	event, err := NewEvent(EventTutorAsked, question.LearnerID, question.CourseID, question.SessionID, question.NodeID, TutorAskedPayload{
		QueueID:          question.QueueID,
		KnowledgePointID: question.KnowledgePointID,
		ProblemID:        question.ProblemID,
		Question:         question.Question,
		Answer:           answer.Answer,
		ScreenIndex:      question.ScreenIndex,
		Tutor:            answer.Tutor,
		ContentVersion:   version,
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return TutorAnswer{}, err
	}
	if question.QueueID != "" {
		if _, assistanceErr := s.RecordAssistance(AssistanceRequest{
			LearnerID: question.LearnerID, CourseID: question.CourseID,
			SessionID: question.SessionID, QueueID: question.QueueID, NodeID: question.NodeID,
			KnowledgePointID: question.KnowledgePointID, ProblemID: question.ProblemID,
			Kind: AssistanceTutorDialogue, Level: 2, Target: "lesson understanding",
			ContentRevealed: true,
		}, "tutor:"+answer.Tutor); assistanceErr != nil {
			s.Logger.Errorf("record tutor assistance learner=%s queue=%s node=%s error=%v", question.LearnerID, question.QueueID, question.NodeID, assistanceErr)
		}
	}
	supplyItem := QueueItem{Type: QueueLesson, NodeID: question.NodeID}
	if queue, ok := learner.Queues[question.CourseID]; ok && (question.QueueID == "" || queue.ID == question.QueueID) {
		for _, candidate := range queue.Items {
			if candidate.NodeID == question.NodeID {
				supplyItem = candidate
				break
			}
		}
	}
	statuses, supplyErr := s.EnsureFreshItemSupply(question.LearnerID, question.CourseID, supplyItem, FreshItemTriggerTutor)
	if supplyErr != nil {
		s.Logger.Errorf("tutor fresh-item supply scheduling failed learner=%s node=%s error=%v", question.LearnerID, question.NodeID, supplyErr)
	} else {
		answer.ContentSupply = statuses
	}
	s.Logger.Debugf("event appended type=%s learner=%s course=%s node=%s tutor=%s", event.Type, question.LearnerID, question.CourseID, question.NodeID, answer.Tutor)
	return answer, nil
}

func (s Service) AskGeneralTutor(ctx context.Context, question TutorQuestion) (TutorAnswer, error) {
	if s.Tutor == nil {
		return TutorAnswer{}, errors.New("tutor is not configured")
	}
	if strings.TrimSpace(question.Question) == "" {
		return TutorAnswer{}, errors.New("question is required")
	}
	if question.LearnerID == "" {
		return TutorAnswer{}, errors.New("learner_id is required")
	}
	question.Conversation = normalizedTutorConversation(question.Conversation)
	courses, err := s.CourseCatalog()
	if err != nil {
		return TutorAnswer{}, err
	}
	if question.GoalCourseID != "" {
		knownCourse := false
		for _, course := range courses {
			if course.ID == question.GoalCourseID {
				knownCourse = true
				break
			}
		}
		if !knownCourse {
			return TutorAnswer{}, fmt.Errorf("goal_course_id references unknown course %q", question.GoalCourseID)
		}
	}
	learner, err := s.Learner(question.LearnerID)
	if err != nil {
		return TutorAnswer{}, err
	}
	s.Logger.Debugf("general tutor question start learner=%s courses=%d", question.LearnerID, len(courses))
	answer, err := s.Tutor.AskTutor(ctx, TutorRequest{
		Courses:       courses,
		Learner:       learner,
		Question:      question,
		Introspection: newServiceTutorContextReader(s, question.LearnerID),
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	goalApplied := false
	if answer.GoalDecision != nil {
		decision := *answer.GoalDecision
		intent := TutorGoalIntent(strings.ToLower(strings.TrimSpace(string(decision.Intent))))
		operation := strings.ToLower(strings.TrimSpace(decision.Action.Operation))
		switch intent {
		case TutorGoalIntentStatus:
			if operation != "" && operation != "none" {
				s.Logger.Warnf("ignored goal action on status intent learner=%s operation=%s", question.LearnerID, operation)
			}
			answer.Answer = tutorGoalStatusAnswer(learner.LearningContract, question.GoalCourseID)
		case TutorGoalIntentSave, TutorGoalIntentRevise, TutorGoalIntentRemove:
			if decisionErr := validateTutorGoalMutationDecision(question.Question, decision); decisionErr != nil {
				s.Logger.Warnf("rejected tutor goal decision learner=%s intent=%s error=%v", question.LearnerID, intent, decisionErr)
				answer.Answer = "I understood that as a request to change your learning goal, but I couldn’t validate the requested action. Nothing was changed."
				break
			}
			contract, changed, updateErr := s.applyTutorGoalAction(question.LearnerID, question.GoalCourseID, decision.Action)
			if updateErr != nil {
				return TutorAnswer{}, updateErr
			}
			if changed {
				answer.LearningContract = &contract
				answer.Answer = tutorGoalActionConfirmation(decision)
				goalApplied = true
			}
		default:
			if operation != "" && operation != "none" {
				s.Logger.Warnf("ignored goal action without mutation intent learner=%s intent=%s operation=%s", question.LearnerID, intent, operation)
				answer.Answer = "I haven’t changed your learning goal."
			}
		}
	}
	payload := TutorAskedPayload{
		Question: question.Question,
		Answer:   answer.Answer,
		Tutor:    answer.Tutor,
	}
	if answer.GoalDecision != nil {
		payload.GoalIntent = strings.ToLower(strings.TrimSpace(string(answer.GoalDecision.Intent)))
		payload.GoalEvidence = strings.TrimSpace(answer.GoalDecision.Evidence)
		payload.GoalOperation = strings.ToLower(strings.TrimSpace(answer.GoalDecision.Action.Operation))
		payload.GoalApplied = goalApplied
	}
	event, err := NewEvent(EventTutorAsked, question.LearnerID, "", "", "", payload)
	if err != nil {
		return TutorAnswer{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return TutorAnswer{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s tutor=%s scope=general", event.Type, question.LearnerID, answer.Tutor)
	return answer, nil
}

func normalizedTutorConversation(turns []TutorConversationTurn) []TutorConversationTurn {
	if len(turns) > 12 {
		turns = turns[len(turns)-12:]
	}
	normalized := make([]TutorConversationTurn, 0, len(turns))
	for _, turn := range turns {
		role := strings.ToLower(strings.TrimSpace(turn.Role))
		switch role {
		case "learner", "user":
			role = "learner"
		case "tutor", "assistant":
			role = "tutor"
		default:
			continue
		}
		content := strings.TrimSpace(turn.Content)
		if content == "" {
			continue
		}
		runes := []rune(content)
		if len(runes) > 4000 {
			content = string(runes[:4000])
		}
		normalized = append(normalized, TutorConversationTurn{Role: role, Content: content})
	}
	return normalized
}

func validateTutorGoalMutationDecision(question string, decision TutorGoalDecision) error {
	intent := TutorGoalIntent(strings.ToLower(strings.TrimSpace(string(decision.Intent))))
	operation := strings.ToLower(strings.TrimSpace(decision.Action.Operation))
	switch intent {
	case TutorGoalIntentSave, TutorGoalIntentRevise:
		if operation != "upsert" {
			return fmt.Errorf("intent %q requires an upsert action", intent)
		}
	case TutorGoalIntentRemove:
		if operation != "remove" {
			return fmt.Errorf("intent %q requires a remove action", intent)
		}
	default:
		return fmt.Errorf("intent %q is not a goal mutation", intent)
	}
	evidence := strings.TrimSpace(decision.Evidence)
	if evidence == "" {
		return errors.New("goal mutation requires evidence from the latest learner message")
	}
	if !strings.Contains(strings.ToLower(question), strings.ToLower(evidence)) {
		return errors.New("goal mutation evidence is not an exact span of the latest learner message")
	}
	return nil
}

func tutorGoalActionConfirmation(decision TutorGoalDecision) string {
	switch TutorGoalIntent(strings.ToLower(strings.TrimSpace(string(decision.Intent)))) {
	case TutorGoalIntentSave:
		return fmt.Sprintf("Done — I saved your learning goal: %s", strings.TrimSpace(decision.Action.Title))
	case TutorGoalIntentRevise:
		return fmt.Sprintf("Done — I updated your learning goal: %s", strings.TrimSpace(decision.Action.Title))
	case TutorGoalIntentRemove:
		return "Done — I removed that learning goal."
	default:
		return "Done — I updated your learning goals."
	}
}

func tutorGoalStatusAnswer(contract LearningContract, preferredCourseID ID) string {
	contract = effectiveLearningContract(contract)
	goals := make([]LearningGoal, 0, len(contract.Goals))
	for _, goal := range contract.Goals {
		if preferredCourseID == "" || idInSlice(goal.CourseIDs, preferredCourseID) {
			goals = append(goals, goal)
		}
	}
	if len(goals) == 0 {
		if preferredCourseID != "" {
			return "No — it isn’t saved yet. I don’t see a learning goal for this course."
		}
		return "No — you don’t have a saved learning goal yet."
	}
	if len(goals) == 1 {
		if preferredCourseID != "" {
			return fmt.Sprintf("Yes — it’s saved. Your learning goal for this course is: %s", goals[0].Title)
		}
		return fmt.Sprintf("Yes — it’s saved. Your learning goal is: %s", goals[0].Title)
	}
	var answer strings.Builder
	fmt.Fprintf(&answer, "You have %d saved learning goals:", len(goals))
	for _, goal := range goals {
		fmt.Fprintf(&answer, "\n- %s", goal.Title)
	}
	return answer.String()
}

func (s Service) ReportPage(report PageReport) error {
	_, err := s.ReportPageWithID(report)
	return err
}

func (s Service) ReportPageWithID(report PageReport) (ID, error) {
	report.Message = strings.TrimSpace(report.Message)
	report.PageKind = strings.ToLower(strings.TrimSpace(report.PageKind))
	if report.LearnerID == "" || report.CourseID == "" || report.NodeID == "" {
		return "", errors.New("learner_id, course_id, and node_id are required")
	}
	if report.Message == "" {
		return "", errors.New("report message is required")
	}
	if report.ScreenIndex < 0 {
		return "", errors.New("screen_index cannot be negative")
	}
	if len(report.Message) > 4000 {
		return "", errors.New("report message must be at most 4000 characters")
	}
	switch report.PageKind {
	case "lesson", "example", "problem":
	default:
		return "", errors.New("page_kind must be lesson, example, or problem")
	}
	course, err := s.Course(report.CourseID)
	if err != nil {
		return "", err
	}
	learner, err := s.Learner(report.LearnerID)
	if err != nil {
		return "", err
	}
	report.ContentVersion, err = s.actionContentVersion(
		learner, course, report.QueueID, report.NodeID, report.KnowledgePointID, report.ProblemID,
	)
	if err != nil {
		return "", err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return "", err
	}
	node, ok := graph.Nodes[report.NodeID]
	if !ok {
		return "", fmt.Errorf("node %q not found", report.NodeID)
	}
	if report.KnowledgePointID != "" {
		found := false
		for _, knowledgePoint := range node.KnowledgePoints {
			if knowledgePoint.ID == report.KnowledgePointID {
				found = true
				break
			}
		}
		if !found {
			return "", fmt.Errorf("knowledge point %q not found in node %q", report.KnowledgePointID, report.NodeID)
		}
	}
	if report.ProblemID != "" {
		if report.KnowledgePointID == "" {
			return "", errors.New("knowledge_point_id is required when problem_id is provided")
		}
		if _, _, _, err := findProblem(course, report.NodeID, report.KnowledgePointID, report.ProblemID); err != nil {
			return "", err
		}
	}
	if report.PageKind == "problem" && report.ProblemID == "" {
		return "", errors.New("problem_id is required for a problem page report")
	}
	event, err := NewEvent(EventPageReported, report.LearnerID, report.CourseID, report.SessionID, report.NodeID, report)
	if err != nil {
		return "", err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return "", err
	}
	s.Logger.Errorf(
		"learner page report learner=%s course=%s session=%s queue=%s node=%s knowledge_point=%s problem=%s screen=%d page_kind=%s message=%q",
		report.LearnerID,
		report.CourseID,
		report.SessionID,
		report.QueueID,
		report.NodeID,
		report.KnowledgePointID,
		report.ProblemID,
		report.ScreenIndex,
		report.PageKind,
		report.Message,
	)
	return ID("report_" + string(event.ID)), nil
}

func (s Service) FinishQueueItem(learnerID, courseID, sessionID ID, item QueueItem, correct, total int) (LearnerProfile, error) {
	return s.FinishQueueItemWithEvidence(learnerID, courseID, sessionID, item, FinishEvidence{Correct: correct, Total: total})
}

func (s Service) FinishQueueItemWithEvidence(learnerID, courseID, sessionID ID, item QueueItem, evidence FinishEvidence) (LearnerProfile, error) {
	correct, total := evidence.Correct, evidence.Total
	s.Logger.Debugf("finish queue item learner=%s course=%s session=%s type=%s node=%s correct=%d total=%d", learnerID, courseID, sessionID, item.Type, item.NodeID, correct, total)
	queueID := ID("")
	var activeQueue LessonQueue
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	course, err := s.Course(courseID)
	if err != nil {
		return LearnerProfile{}, err
	}
	if queue, ok := learner.Queues[courseID]; ok && (sessionID == "" || queue.SessionID == sessionID) {
		if err := validateQueueRelease(queue, course); err != nil {
			return LearnerProfile{}, err
		}
		queueID = queue.ID
		activeQueue = queue
		if sessionID == "" {
			sessionID = queue.SessionID
		}
		if evidence.RequireStoredEvidence {
			matched := false
			var activeItem QueueItem
			for _, queuedItem := range queue.Items {
				if queuedItem.NodeID == item.NodeID && queuedItem.Type == item.Type {
					matched = true
					activeItem = queuedItem
					break
				}
			}
			if !matched {
				return LearnerProfile{}, errors.New("finished item does not belong to the active queue")
			}
			item = activeItem
			started := queueItemStarted(learner, courseID, queue.ID, activeItem.NodeID)
			switch activeItem.Type {
			case QueueLesson:
				if activeItem.RemediationID == "" && nodeLearningState(course, activeItem.NodeID, learner).RecoveryRequired {
					return LearnerProfile{}, errors.New("lesson is awaiting its scheduled fresh recovery review")
				}
				if isUnresolvedRemediationTarget(learner, courseID, activeItem.NodeID) {
					return LearnerProfile{}, errors.New("lesson is blocked by an unresolved remediation case")
				}
				if nodeProgressionSatisfied(nodeLearningState(course, activeItem.NodeID, learner)) && !started {
					return LearnerProfile{}, errors.New("lesson activity is already progression-satisfied")
				}
				if !lessonAttemptFresh(nodeActivityProgress(learner, courseID, activeItem.NodeID), queue.CreatedAt) {
					return LearnerProfile{}, errors.New("lesson attempt is already finished; load a fresh queue before retrying")
				}
				if activeItem.RemediationID != "" && !remediationQueueItemActionable(learner, courseID, activeItem) {
					return LearnerProfile{}, errors.New("remediation lesson is no longer actionable")
				}
			case QueueReview:
				if queueItemFinished(learner, courseID, queue.ID, activeItem.NodeID) {
					return LearnerProfile{}, errors.New("review attempt is already finished")
				}
				forced := s.DebugUI && activeItem.DebugForce && reviewAttemptFresh(learner, course, activeItem, queue.CreatedAt)
				if !forced && !started {
					if !reviewAttemptFresh(learner, course, activeItem, queue.CreatedAt) {
						return LearnerProfile{}, errors.New("review requires a fresh queue attempt")
					}
					if !nodeCapabilityReviewDue(learner, courseID, course.ReleaseID, activeItem.NodeID, s.now()) {
						return LearnerProfile{}, errors.New("review is not currently due")
					}
				}
			case QueueRemedy:
				if queueItemFinished(learner, courseID, queue.ID, activeItem.NodeID) {
					return LearnerProfile{}, errors.New("remedy attempt is already finished")
				}
				if !remediationAttemptFresh(learner, activeItem, queue.CreatedAt) {
					return LearnerProfile{}, errors.New("remedy attempt is already finished")
				}
				if !started && !remediationQueueItemActionable(learner, courseID, activeItem) {
					return LearnerProfile{}, errors.New("remedy is no longer actionable")
				}
			case QueueRetest:
				if !started && !remediationQueueItemActionable(learner, courseID, activeItem) {
					return LearnerProfile{}, errors.New("remediation retest is not actionable")
				}
				if !remediationAttemptFresh(learner, activeItem, queue.CreatedAt) {
					return LearnerProfile{}, errors.New("remediation retest attempt is already finished; load a fresh queue before retrying")
				}
			case QueueDiagnostic:
				if learner.Diagnostics[courseID].Tested[activeItem.NodeID] {
					return LearnerProfile{}, errors.New("diagnostic item is already complete")
				}
			}
		}
	}
	if evidence.RequireStoredEvidence && queueID == "" {
		return LearnerProfile{}, errors.New("cannot finish work outside the active queue")
	}
	lessonBet, lessonBetActive := activeLessonBet(learner, courseID, queueID, item.NodeID)
	stats := ProblemAttemptStats{}
	if queueID != "" {
		if lessonBetActive {
			stats, err = s.Store.ProblemAttemptStatsForMode(learnerID, courseID, sessionID, queueID, item.NodeID, PracticeModeLessonBet)
		} else {
			stats, err = s.Store.ProblemAttemptStatsExcludingMode(learnerID, courseID, sessionID, queueID, item.NodeID, PracticeModeLessonBet)
		}
		if err != nil {
			return LearnerProfile{}, err
		}
	}
	graph, err := NewGraph(course)
	if err != nil {
		return LearnerProfile{}, err
	}
	node, ok := graph.Nodes[item.NodeID]
	if !ok {
		return LearnerProfile{}, fmt.Errorf("node %q not found", item.NodeID)
	}
	workNode := problemsForActiveQueueItem(node, item, learner, courseID, activeQueue)
	if lessonBetActive {
		if item.Type != QueueLesson {
			return LearnerProfile{}, errors.New("lesson bet does not match the active queue item")
		}
		workNode = problemsForSelectedProblems(workNode, lessonBet.SelectedProblems)
	}
	expected := problemCount(workNode)
	if evidence.RequireStoredEvidence && stats.Attempts == 0 && !isNonAssessableCourseOrientation(node) {
		return LearnerProfile{}, errors.New("cannot finish work without stored problem attempts")
	}
	if stats.Attempts > 0 {
		correct, total = stats.CompletedProblems, expected
	}
	averageDuration := stats.AverageDurationMS()
	lookedUp := evidence.LookedUp
	if evidence.RequireStoredEvidence {
		assistance, assistanceErr := s.Store.AssistanceForAttempt(learnerID, courseID, sessionID, queueID, item.NodeID)
		if assistanceErr != nil {
			return LearnerProfile{}, assistanceErr
		}
		lookedUp, _ = assistanceSummary(assistance)
	}
	passed := completionEvidencePasses(correct, total, stats)
	if lessonBetActive && !passed {
		return LearnerProfile{}, errors.New("complete every lesson bet problem before finishing")
	}
	switch item.Type {
	case QueueReview, QueueRemedy:
		return s.recordReviewCompleted(learnerID, courseID, sessionID, item.NodeID, ReviewCompletedPayload{
			QueueID:                 queueID,
			ReleaseID:               course.ReleaseID,
			Correct:                 correct,
			Total:                   total,
			Attempts:                stats.Attempts,
			Mistakes:                stats.Mistakes,
			TrailingSatisfactory:    stats.TrailingSatisfactory,
			LookedUp:                lookedUp,
			AverageDurationMS:       averageDuration,
			TimedAttempts:           stats.TimedAttempts,
			AutomaticityThresholdMS: automaticityThresholdMS(workNode),
			RemediationID:           item.RemediationID,
		})
	case QueueLesson, QueueRetest:
		if stats.Attempts > 0 && !passed {
			return s.recordLessonFailed(learnerID, courseID, sessionID, item.NodeID, LessonFailedPayload{
				ReleaseID: course.ReleaseID, KnowledgePointID: weakestKnowledgePoint(workNode, stats),
				Reason: "verified attempts did not meet the activity-completion threshold", RemediationID: item.RemediationID,
			})
		}
		return s.recordLessonCompleted(learnerID, courseID, sessionID, item.NodeID, LessonCompletedPayload{
			ReleaseID:            course.ReleaseID,
			Correct:              correct,
			Total:                total,
			Attempts:             stats.Attempts,
			Mistakes:             stats.Mistakes,
			TrailingSatisfactory: stats.TrailingSatisfactory,
			AverageDurationMS:    averageDuration,
			TimedAttempts:        stats.TimedAttempts,
			RemediationID:        item.RemediationID,
		})
	case QueueDiagnostic:
		diagnostic := learner.Diagnostics[courseID]
		complete := diagnostic.QuestionsAnswered+1 >= diagnostic.MaxQuestions
		event, eventErr := NewEvent(EventDiagnosticAnswered, learnerID, courseID, sessionID, item.NodeID, DiagnosticAnsweredPayload{
			ReleaseID: course.ReleaseID, Passed: passed && !lookedUp, AverageDurationMS: averageDuration,
			TimedAttempts: stats.TimedAttempts, Complete: complete,
		})
		if eventErr != nil {
			return LearnerProfile{}, eventErr
		}
		if err := s.Store.AppendEvent(event); err != nil {
			return LearnerProfile{}, err
		}
		return s.Learner(learnerID)
	default:
		return LearnerProfile{}, fmt.Errorf("unknown queue item type %q", item.Type)
	}
}

func completionEvidencePasses(correct, total int, stats ProblemAttemptStats) bool {
	if total <= 0 || correct < total {
		return false
	}
	if stats.Attempts == 0 {
		return correct*5 >= total*4
	}
	minimumTrailing := total
	if minimumTrailing > 2 {
		minimumTrailing = 2
	}
	if minimumTrailing < 1 {
		minimumTrailing = 1
	}
	return reviewPerformanceScore(correct, total, stats.Attempts) >= 0.6 && stats.TrailingSatisfactory >= minimumTrailing
}

func problemCount(node LessonNode) int {
	total := 0
	for _, kp := range node.KnowledgePoints {
		total += len(kp.Problems)
	}
	return total
}

func weakestKnowledgePoint(node LessonNode, stats ProblemAttemptStats) ID {
	var weakest ID
	worstScore := 2.0
	for _, kp := range node.KnowledgePoints {
		kpStats := stats.ByKnowledgePoint[kp.ID]
		score := 0.0
		if kpStats.Attempts > 0 {
			score = float64(kpStats.Satisfactory) / float64(kpStats.Attempts)
		}
		if weakest == "" || score < worstScore {
			weakest, worstScore = kp.ID, score
		}
	}
	return weakest
}

func automaticityThresholdMS(node LessonNode) int64 {
	var total int64
	count := 0
	for _, kp := range node.KnowledgePoints {
		for _, problem := range kp.Problems {
			if problem.Type == ProblemMultipleChoice {
				total += 45_000
			} else {
				total += 120_000
			}
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return total / int64(count)
}

func (s Service) QueueNeedsGeneration(learnerID, courseID ID) (bool, error) {
	_, err := s.nextWorkItemFromQueue(learnerID, courseID)
	if err == nil {
		return false, nil
	}
	if isQueueUnavailableError(err) {
		return true, nil
	}
	return false, err
}

func (s Service) RecordLessonCompleted(learnerID, courseID, sessionID, nodeID ID, correct, total int) (LearnerProfile, error) {
	return s.recordLessonCompleted(learnerID, courseID, sessionID, nodeID, LessonCompletedPayload{Correct: correct, Total: total})
}

func (s Service) recordLessonCompleted(learnerID, courseID, sessionID, nodeID ID, payload LessonCompletedPayload) (LearnerProfile, error) {
	if payload.ReleaseID == "" {
		course, err := s.Course(courseID)
		if err != nil {
			return LearnerProfile{}, err
		}
		payload.ReleaseID = course.ReleaseID
	}
	event, err := NewEvent(EventLessonCompleted, learnerID, courseID, sessionID, nodeID, payload)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s correct=%d total=%d attempts=%d mistakes=%d", event.Type, learnerID, nodeID, payload.Correct, payload.Total, payload.Attempts, payload.Mistakes)
	return s.Learner(learnerID)
}

func (s Service) RecordLessonFailed(learnerID, courseID, sessionID, nodeID, kpID ID, reason string) (LearnerProfile, error) {
	return s.recordLessonFailed(learnerID, courseID, sessionID, nodeID, LessonFailedPayload{
		KnowledgePointID: kpID, Reason: reason,
	})
}

func (s Service) recordLessonFailed(learnerID, courseID, sessionID, nodeID ID, payload LessonFailedPayload) (LearnerProfile, error) {
	if payload.ReleaseID == "" {
		course, err := s.Course(courseID)
		if err != nil {
			return LearnerProfile{}, err
		}
		payload.ReleaseID = course.ReleaseID
	}
	event, err := NewEvent(EventLessonFailed, learnerID, courseID, sessionID, nodeID, payload)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s kp=%s reason=%q", event.Type, learnerID, nodeID, payload.KnowledgePointID, payload.Reason)
	if payload.RemediationID == "" {
		if err := s.maybeStartRemediation(learnerID, courseID, sessionID, nodeID, payload.KnowledgePointID, payload.Reason); err != nil {
			return LearnerProfile{}, err
		}
	}
	return s.Learner(learnerID)
}

func (s Service) maybeStartRemediation(learnerID, courseID, sessionID, nodeID, kpID ID, reason string) error {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return err
	}
	course, err := s.Course(courseID)
	if err != nil {
		return err
	}
	targetCapability := CapabilityRef{CourseID: courseID, ReleaseID: course.ReleaseID, CapabilityID: kpID}
	failureCount := intFromAny(learner.Metadata["failure_count:"+targetCapability.QualifiedID()])
	if failureCount < 2 {
		return nil
	}
	for _, remediation := range learner.Remediations {
		if remediation.Target.CourseID == courseID && remediation.Target.NodeID == nodeID && remediationIsUnresolved(remediation.Status) {
			return nil
		}
	}
	_, curriculum, err := s.curriculum()
	if err != nil {
		return err
	}
	prerequisites := curriculum.KeyPrerequisites(courseID, nodeID, kpID)
	sortCapabilityRefs(prerequisites)
	caseID := ID(fmt.Sprintf("rem_%d", time.Now().UnixNano()))
	event, err := NewEvent(EventRemediationStarted, learnerID, courseID, sessionID, nodeID, RemediationStartedPayload{
		CaseID: caseID, Target: NodeRef{CourseID: courseID, NodeID: nodeID}, TargetCapability: targetCapability,
		TriggerReason: reason, TriggerFailureCount: failureCount,
		Prerequisites: prerequisites,
	})
	if err != nil {
		return err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return err
	}
	s.Logger.Infof("remediation opened learner=%s case=%s target=%s prerequisites=%d failures=%d", learnerID, caseID, nodeID, len(prerequisites), failureCount)
	return nil
}

func (s Service) RecordReviewCompleted(learnerID, courseID, sessionID, nodeID ID, correct, total int, lookedUp bool) (LearnerProfile, error) {
	return s.recordReviewCompleted(learnerID, courseID, sessionID, nodeID, ReviewCompletedPayload{Correct: correct, Total: total, LookedUp: lookedUp})
}

func (s Service) recordReviewCompleted(learnerID, courseID, sessionID, nodeID ID, payload ReviewCompletedPayload) (LearnerProfile, error) {
	if payload.ReleaseID == "" {
		course, err := s.Course(courseID)
		if err != nil {
			return LearnerProfile{}, err
		}
		payload.ReleaseID = course.ReleaseID
	}
	event, err := NewEvent(EventReviewCompleted, learnerID, courseID, sessionID, nodeID, payload)
	if err != nil {
		return LearnerProfile{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return LearnerProfile{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s node=%s correct=%d total=%d attempts=%d mistakes=%d trailing_satisfactory=%d looked_up=%t", event.Type, learnerID, nodeID, payload.Correct, payload.Total, payload.Attempts, payload.Mistakes, payload.TrailingSatisfactory, payload.LookedUp)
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
	course, err := s.Course(courseID)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("%w: no queue for learner %q course %q", ErrQueueUnavailable, learnerID, courseID)
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return LessonQueue{}, err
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
	return errors.Is(err, ErrQueueUnavailable) || errors.Is(err, ErrCourseReleaseChanged)
}

func validateQueueRelease(queue LessonQueue, course Course) error {
	if queue.CourseID != course.ID {
		return fmt.Errorf("queue course %q does not match loaded course %q", queue.CourseID, course.ID)
	}
	if queue.ReleaseID == "" {
		return fmt.Errorf("%w: queue %q has no durable release identity", ErrCourseReleaseChanged, queue.ID)
	}
	if queue.ReleaseID != course.ReleaseID {
		return fmt.Errorf("%w: queue %q is pinned to %q, current release is %q",
			ErrCourseReleaseChanged, queue.ID, queue.ReleaseID, course.ReleaseID)
	}
	return nil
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
		node.KnowledgePoints[i].Problems = nil
	}
	return node
}

func tutorLessonPage(node LessonNode, screenIndex int) (TutorLessonPage, error) {
	if screenIndex < 0 {
		return TutorLessonPage{}, errors.New("screen index cannot be negative")
	}
	current := 0
	for _, knowledgePoint := range node.KnowledgePoints {
		base := TutorLessonPage{
			ScreenIndex:         screenIndex,
			NodeID:              node.ID,
			NodeTitle:           node.Title,
			NodeSummary:         node.Summary,
			KnowledgePointID:    knowledgePoint.ID,
			KnowledgePointTitle: knowledgePoint.Title,
		}
		if current == screenIndex {
			base.Kind = "lesson"
			base.Content = knowledgePoint.Exposition
			return base, nil
		}
		current++
		for exampleIndex, example := range normalizeExamples(knowledgePoint) {
			if current == screenIndex {
				base.Kind = "example"
				base.ExampleIndex = exampleIndex
				base.Content = example
				return base, nil
			}
			current++
		}
		current += len(knowledgePoint.Problems)
	}
	return TutorLessonPage{}, fmt.Errorf("screen index %d out of range for node %q", screenIndex, node.ID)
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
		for range normalizeExamples(kp) {
			if current == screenIndex {
				return false, nil
			}
			current++
		}
		for range kp.Problems {
			if current == screenIndex {
				return true, nil
			}
			current++
		}
	}
	return false, fmt.Errorf("screen index %d out of range for node %q", screenIndex, node.ID)
}

func normalizeExamples(kp KnowledgePoint) []string {
	candidates := make([]string, 0, 1+len(kp.Examples))
	candidates = append(candidates, kp.Example)
	candidates = append(candidates, kp.Examples...)
	seen := map[string]bool{}
	examples := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		examples = append(examples, candidate)
	}
	return examples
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
			for _, problem := range kp.Problems {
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
