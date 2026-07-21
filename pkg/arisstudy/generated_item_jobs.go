package arisstudy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type FreshItemJobStatus string

const (
	FreshItemJobQueued    FreshItemJobStatus = "queued"
	FreshItemJobRunning   FreshItemJobStatus = "running"
	FreshItemJobCompleted FreshItemJobStatus = "completed"
	FreshItemJobFailed    FreshItemJobStatus = "failed"
)

type FreshItemJobTrigger string

const (
	FreshItemTriggerRuntime FreshItemJobTrigger = "runtime"
	FreshItemTriggerTutor   FreshItemJobTrigger = "tutor"
	FreshItemTriggerAdmin   FreshItemJobTrigger = "admin"
)

// FreshItemJob is a durable, learner-independent request to replenish one
// exact capability partition. The complete skill snapshot is persisted for
// execution after a restart but is deliberately omitted from API JSON.
type FreshItemJob struct {
	ID              ID                         `json:"id"`
	Target          CapabilityRef              `json:"target"`
	Partition       GeneratedItemPartition     `json:"partition"`
	RequestedCount  int                        `json:"requested_count"`
	ApprovedCount   int                        `json:"approved_count"`
	Model           string                     `json:"model"`
	Effort          string                     `json:"effort"`
	ReviewModel     string                     `json:"review_model"`
	ReviewEffort    string                     `json:"review_effort"`
	EvaluatorModel  string                     `json:"evaluator_model"`
	EvaluatorEffort string                     `json:"evaluator_effort"`
	SkillName       string                     `json:"skill_name"`
	SkillPath       string                     `json:"skill_path"`
	SkillSHA256     string                     `json:"skill_sha256"`
	Skill           GenerationSkill            `json:"-"`
	MaxRounds       int                        `json:"max_rounds"`
	MaxAttempts     int                        `json:"max_attempts"`
	Trigger         FreshItemJobTrigger        `json:"trigger"`
	RequestedBy     string                     `json:"requested_by"`
	Status          FreshItemJobStatus         `json:"status"`
	WorkerID        string                     `json:"worker_id,omitempty"`
	AttemptCount    int                        `json:"attempt_count"`
	Report          *FreshItemGenerationReport `json:"report,omitempty"`
	Error           string                     `json:"error,omitempty"`
	CreatedAt       time.Time                  `json:"created_at"`
	StartedAt       time.Time                  `json:"started_at,omitempty"`
	CompletedAt     time.Time                  `json:"completed_at,omitempty"`
	AvailableAt     time.Time                  `json:"available_at,omitempty"`
	LeaseExpiresAt  time.Time                  `json:"lease_expires_at,omitempty"`
}

type FreshItemJobFilter struct {
	CourseID     ID
	ReleaseID    ID
	CapabilityID ID
	Status       FreshItemJobStatus
	Limit        int
}

type RequestFreshItemJob struct {
	Target      CapabilityRef          `json:"target"`
	Partition   GeneratedItemPartition `json:"partition"`
	Count       int                    `json:"count,omitempty"`
	Trigger     FreshItemJobTrigger    `json:"-"`
	RequestedBy string                 `json:"-"`
}

type FreshItemSupplyStatus struct {
	JobID      ID                     `json:"job_id"`
	Capability CapabilityRef          `json:"capability"`
	Partition  GeneratedItemPartition `json:"partition"`
	Status     FreshItemJobStatus     `json:"status"`
}

type FreshItemRuntime struct {
	Generator         FreshItemDraftAgent
	Reviewer          FreshItemReviewAgent
	Evaluator         AnswerEvaluator
	EvaluatorFactory  func(model, effort string) AnswerEvaluator
	Model             string
	Effort            string
	ReviewModel       string
	ReviewEffort      string
	EvaluatorModel    string
	EvaluatorEffort   string
	Skill             GenerationSkill
	MinimumFreshItems int
	BatchSize         int
	MaxRounds         int
	MaxAttempts       int
	JobTimeout        time.Duration
	LeaseDuration     time.Duration
	RetryDelay        time.Duration
	FailureCooldown   time.Duration
}

func (runtime FreshItemRuntime) normalized() (FreshItemRuntime, error) {
	if runtime.Generator == nil || runtime.Reviewer == nil {
		return runtime, errors.New("fresh-item runtime requires generator and reviewer agents")
	}
	if runtime.Evaluator == nil && runtime.EvaluatorFactory == nil {
		return runtime, errors.New("fresh-item runtime requires an evaluator or evaluator factory")
	}
	if strings.TrimSpace(runtime.Model) == "" {
		runtime.Model = DefaultFreshItemModel
	}
	if strings.TrimSpace(runtime.Effort) == "" {
		runtime.Effort = DefaultFreshItemEffort
	}
	if strings.TrimSpace(runtime.ReviewModel) == "" {
		runtime.ReviewModel = runtime.Model
	}
	if strings.TrimSpace(runtime.ReviewEffort) == "" {
		runtime.ReviewEffort = runtime.Effort
	}
	if strings.TrimSpace(runtime.EvaluatorModel) == "" {
		runtime.EvaluatorModel = runtime.ReviewModel
	}
	if strings.TrimSpace(runtime.EvaluatorEffort) == "" {
		runtime.EvaluatorEffort = DefaultTutorEffort
	}
	if err := validateGenerationSkill(runtime.Skill); err != nil {
		return runtime, fmt.Errorf("fresh-item runtime skill: %w", err)
	}
	if runtime.MinimumFreshItems == 0 {
		runtime.MinimumFreshItems = 2
	}
	if runtime.MinimumFreshItems < 1 || runtime.MinimumFreshItems > 10 {
		return runtime, errors.New("minimum fresh items must be between 1 and 10")
	}
	if runtime.BatchSize == 0 {
		runtime.BatchSize = 2
	}
	if runtime.BatchSize < 1 || runtime.BatchSize > 20 {
		return runtime, errors.New("fresh-item batch size must be between 1 and 20")
	}
	if runtime.MaxRounds == 0 {
		runtime.MaxRounds = 3
	}
	if runtime.MaxRounds < 1 || runtime.MaxRounds > 10 {
		return runtime, errors.New("fresh-item max rounds must be between 1 and 10")
	}
	if runtime.MaxAttempts == 0 {
		runtime.MaxAttempts = 3
	}
	if runtime.MaxAttempts < 1 || runtime.MaxAttempts > 10 {
		return runtime, errors.New("fresh-item max attempts must be between 1 and 10")
	}
	if runtime.JobTimeout <= 0 {
		runtime.JobTimeout = 45 * time.Minute
	}
	if runtime.LeaseDuration <= 0 {
		runtime.LeaseDuration = time.Hour
	}
	if runtime.JobTimeout >= runtime.LeaseDuration {
		return runtime, errors.New("fresh-item job timeout must be shorter than its lease")
	}
	if runtime.RetryDelay <= 0 {
		runtime.RetryDelay = time.Minute
	}
	if runtime.FailureCooldown <= 0 {
		runtime.FailureCooldown = 30 * time.Minute
	}
	return runtime, nil
}

func (runtime FreshItemRuntime) Validate() error {
	_, err := runtime.normalized()
	return err
}

func (s Service) freshItemRuntime() (FreshItemRuntime, bool, error) {
	if s.FreshItems == nil {
		return FreshItemRuntime{}, false, nil
	}
	runtime, err := s.FreshItems.normalized()
	return runtime, true, err
}

func (s Service) RequestFreshItems(request RequestFreshItemJob) (FreshItemJob, bool, error) {
	runtime, enabled, err := s.freshItemRuntime()
	if err != nil {
		return FreshItemJob{}, false, err
	}
	if !enabled {
		return FreshItemJob{}, false, errors.New("runtime fresh-item generation is not enabled")
	}
	if err := validateCapabilityRef(request.Target); err != nil {
		return FreshItemJob{}, false, err
	}
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return FreshItemJob{}, false, err
	}
	course, ok := courses[request.Target.CourseID]
	if !ok {
		return FreshItemJob{}, false, fmt.Errorf("course %q not found", request.Target.CourseID)
	}
	if course.ReleaseID != request.Target.ReleaseID {
		return FreshItemJob{}, false, fmt.Errorf("target release %q is not the loaded immutable release %q", request.Target.ReleaseID, course.ReleaseID)
	}
	if _, _, _, err := generatedItemTarget(course, request.Target); err != nil {
		return FreshItemJob{}, false, err
	}
	if request.Partition != GeneratedPartitionAcquisition && request.Partition != GeneratedPartitionReview {
		return FreshItemJob{}, false, errors.New("partition must be acquisition or review")
	}
	if request.Count == 0 {
		request.Count = runtime.BatchSize
	}
	if request.Count < 1 || request.Count > 20 {
		return FreshItemJob{}, false, errors.New("fresh-item job count must be between 1 and 20")
	}
	if request.Trigger == "" {
		request.Trigger = FreshItemTriggerAdmin
	}
	switch request.Trigger {
	case FreshItemTriggerRuntime, FreshItemTriggerTutor, FreshItemTriggerAdmin:
	default:
		return FreshItemJob{}, false, errors.New("fresh-item job trigger is invalid")
	}
	job := FreshItemJob{
		ID: nextWorkspaceID("fresh-item-job"), Target: request.Target, Partition: request.Partition,
		RequestedCount: request.Count, Model: runtime.Model, Effort: runtime.Effort,
		ReviewModel: runtime.ReviewModel, ReviewEffort: runtime.ReviewEffort,
		EvaluatorModel: runtime.EvaluatorModel, EvaluatorEffort: runtime.EvaluatorEffort,
		SkillName: runtime.Skill.Name, SkillPath: runtime.Skill.Path, SkillSHA256: runtime.Skill.SHA256,
		Skill: runtime.Skill, MaxRounds: runtime.MaxRounds, MaxAttempts: runtime.MaxAttempts,
		Trigger: request.Trigger, RequestedBy: strings.TrimSpace(request.RequestedBy),
		Status: FreshItemJobQueued, CreatedAt: s.now(),
	}
	return s.Store.EnqueueFreshItemJob(job)
}

func (s Service) FreshItemJob(id ID) (FreshItemJob, error) {
	return s.Store.FreshItemJob(id)
}

func (s Service) FreshItemJobs(filter FreshItemJobFilter) ([]FreshItemJob, error) {
	return s.Store.FreshItemJobs(filter)
}

func (s Service) RunNextFreshItemJob(ctx context.Context, workerID string) (FreshItemJob, bool, error) {
	if err := ctx.Err(); err != nil {
		return FreshItemJob{}, false, err
	}
	runtime, enabled, err := s.freshItemRuntime()
	if err != nil {
		return FreshItemJob{}, false, err
	}
	if !enabled {
		return FreshItemJob{}, false, errors.New("runtime fresh-item generation is not enabled")
	}
	workerID = strings.TrimSpace(workerID)
	if workerID == "" {
		return FreshItemJob{}, false, errors.New("fresh-item worker id is required")
	}
	job, claimed, err := s.Store.ClaimNextFreshItemJob(workerID, s.now(), runtime.LeaseDuration)
	if err != nil || !claimed {
		return job, claimed, err
	}
	approved, err := s.approvedItemsForJob(job)
	if err != nil {
		return s.resolveFreshItemJobFailure(job, nil, err, runtime)
	}
	if approved >= job.RequestedCount {
		if err := s.Store.CompleteFreshItemJob(job.ID, job.WorkerID, job.AttemptCount, approved, nil, s.now()); err != nil {
			return job, true, err
		}
		completed, loadErr := s.Store.FreshItemJob(job.ID)
		return completed, true, loadErr
	}
	evaluator := runtime.Evaluator
	if runtime.EvaluatorFactory != nil {
		evaluator = runtime.EvaluatorFactory(job.EvaluatorModel, job.EvaluatorEffort)
	}
	if evaluator == nil {
		return s.resolveFreshItemJobFailure(job, nil, errors.New("fresh-item evaluator factory returned nil"), runtime)
	}
	pipeline := FreshItemPipeline{
		Repository: s.Store, Generator: runtime.Generator, Reviewer: runtime.Reviewer,
		Evaluator: evaluator, Clock: s.Clock,
	}
	jobCtx, cancel := context.WithTimeout(ctx, runtime.JobTimeout)
	defer cancel()
	report, generationErr := pipeline.Generate(jobCtx, FreshItemGenerationRequest{
		JobID: job.ID, Target: job.Target, Count: job.RequestedCount - approved,
		Partition: job.Partition, MaxRounds: job.MaxRounds,
		Model: job.Model, Effort: job.Effort, ReviewModel: job.ReviewModel,
		ReviewEffort: job.ReviewEffort, EvaluatorModel: job.EvaluatorModel,
		EvaluatorEffort: job.EvaluatorEffort, Skill: job.Skill,
	})
	after, countErr := s.approvedItemsForJob(job)
	if countErr != nil {
		generationErr = errors.Join(generationErr, countErr)
	} else {
		approved = after
	}
	if approved >= job.RequestedCount {
		if err := s.Store.CompleteFreshItemJob(job.ID, job.WorkerID, job.AttemptCount, approved, &report, s.now()); err != nil {
			return job, true, err
		}
		completed, loadErr := s.Store.FreshItemJob(job.ID)
		return completed, true, loadErr
	}
	if generationErr == nil {
		generationErr = fmt.Errorf("approved %d of %d requested fresh items", approved, job.RequestedCount)
	}
	return s.resolveFreshItemJobFailure(job, &report, generationErr, runtime)
}

func (s Service) approvedItemsForJob(job FreshItemJob) (int, error) {
	items, err := s.Store.GeneratedItems(job.Target.CourseID, job.Target.ReleaseID)
	if err != nil {
		return 0, err
	}
	approved := 0
	for _, item := range items {
		if item.Status == GeneratedItemApproved && item.Provenance.JobID == job.ID {
			approved++
		}
	}
	return approved, nil
}

func (s Service) resolveFreshItemJobFailure(job FreshItemJob, report *FreshItemGenerationReport, cause error, runtime FreshItemRuntime) (FreshItemJob, bool, error) {
	approved, countErr := s.approvedItemsForJob(job)
	if countErr != nil {
		cause = errors.Join(cause, countErr)
	}
	message := strings.TrimSpace(cause.Error())
	if job.AttemptCount < job.MaxAttempts {
		delay := runtime.RetryDelay
		for attempt := 1; attempt < job.AttemptCount; attempt++ {
			delay *= 2
			if delay >= 30*time.Minute {
				delay = 30 * time.Minute
				break
			}
		}
		if err := s.Store.RetryFreshItemJob(job.ID, job.WorkerID, job.AttemptCount, approved, report, message, s.now().Add(delay)); err != nil {
			return job, true, errors.Join(cause, err)
		}
	} else if err := s.Store.FailFreshItemJob(job.ID, job.WorkerID, job.AttemptCount, approved, report, message, s.now()); err != nil {
		return job, true, errors.Join(cause, err)
	}
	resolved, loadErr := s.Store.FreshItemJob(job.ID)
	return resolved, true, errors.Join(cause, loadErr)
}

func (s Service) RunFreshItemWorker(ctx context.Context, workerID string, pollInterval time.Duration) error {
	if pollInterval <= 0 {
		pollInterval = 500 * time.Millisecond
	}
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		_, handled, err := s.RunNextFreshItemJob(ctx, workerID)
		if err != nil && ctx.Err() == nil {
			s.Logger.Errorf("fresh-item worker job failed worker=%s error=%v", workerID, err)
		}
		if handled {
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
