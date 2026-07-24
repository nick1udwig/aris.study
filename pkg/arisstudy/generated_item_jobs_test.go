package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func freshItemRuntimeFixture(agent FreshItemDraftAgent, reviewer FreshItemReviewAgent, evaluator AnswerEvaluator) *FreshItemRuntime {
	return &FreshItemRuntime{
		Generator: agent, Reviewer: reviewer, Evaluator: evaluator,
		Model: "runtime-author", Effort: "xhigh", ReviewModel: "runtime-review", ReviewEffort: "high",
		EvaluatorModel: "runtime-evaluator", EvaluatorEffort: "medium",
		Skill:             generatedItemRequestFixture().Skill,
		MinimumFreshItems: 10, BatchSize: 1, MaxRounds: 1, MaxAttempts: 2,
		JobTimeout: time.Minute, LeaseDuration: 2 * time.Minute,
		RetryDelay: time.Minute, FailureCooldown: 30 * time.Minute,
	}
}

func TestRuntimeSupplyDetectionQueuesOneLearnerIndependentJob(t *testing.T) {
	store := newTestStore(t)
	agent := &stubFreshItemAgent{drafts: []GeneratedItemDraft{generatedItemDraftFixture()}, review: generatedItemReviewFixture()}
	service := NewService(store, stubPlanner{})
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 19, 14, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	item := QueueItem{Type: QueueReview, NodeID: "active-learning", ReviewOf: []CapabilityRef{{
		CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core",
	}}}
	first, err := service.EnsureFreshItemSupply("learner", "tmaw", item, FreshItemTriggerRuntime)
	if err != nil || len(first) != 1 {
		t.Fatalf("first supply scheduling = %+v, %v", first, err)
	}
	second, err := service.EnsureFreshItemSupply("learner", "tmaw", item, FreshItemTriggerTutor)
	if err != nil || len(second) != 1 || second[0].JobID != first[0].JobID {
		t.Fatalf("deduplicated supply scheduling = %+v, %v", second, err)
	}
	jobs, err := store.FreshItemJobs(FreshItemJobFilter{})
	if err != nil || len(jobs) != 1 {
		t.Fatalf("stored jobs = %+v, %v", jobs, err)
	}
	job := jobs[0]
	if job.Trigger != FreshItemTriggerRuntime || job.RequestedBy != "runtime" || job.Target.CapabilityID != "active-learning-core" || job.Partition != GeneratedPartitionReview {
		t.Fatalf("stored runtime job = %+v", job)
	}
	encoded, err := json.Marshal(job)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), service.FreshItems.Skill.Instructions) {
		t.Fatal("fresh-item job API JSON exposed persisted skill instructions")
	}
}

func TestFreshItemWorkerApprovesAndPublishesRuntimeContent(t *testing.T) {
	store := newTestStore(t)
	agent := &stubFreshItemAgent{drafts: []GeneratedItemDraft{generatedItemDraftFixture()}, review: generatedItemReviewFixture()}
	service := NewService(store, stubPlanner{})
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 19, 15, 0, 0, 0, time.UTC)}
	request := generatedItemRequestFixture()
	job, created, err := service.RequestFreshItems(RequestFreshItemJob{
		Target: request.Target, Partition: GeneratedPartitionReview, Count: 1,
		Trigger: FreshItemTriggerAdmin, RequestedBy: "content-admin",
	})
	if err != nil || !created {
		t.Fatalf("RequestFreshItems() = %+v, %t, %v", job, created, err)
	}
	completed, handled, err := service.RunNextFreshItemJob(context.Background(), "worker")
	if err != nil || !handled || completed.Status != FreshItemJobCompleted || completed.ApprovedCount != 1 || completed.AttemptCount != 1 {
		t.Fatalf("RunNextFreshItemJob() = %+v, %t, %v", completed, handled, err)
	}
	items, err := store.GeneratedItems("tmaw", "tmaw@test")
	if err != nil || len(items) != 1 || items[0].Status != GeneratedItemApproved || items[0].Provenance.JobID != job.ID {
		t.Fatalf("runtime generated items = %+v, %v", items, err)
	}
	if items[0].Provenance.Model != "runtime-author" || items[0].Provenance.Effort != "xhigh" || items[0].Provenance.ReviewModel != "runtime-review" || items[0].Provenance.EvaluatorModel != "runtime-evaluator" {
		t.Fatalf("runtime item provenance = %+v", items[0].Provenance)
	}
	course, err := service.Course("tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := findProblem(course, items[0].NodeID, items[0].KnowledgePointID, items[0].ID); err != nil {
		t.Fatalf("approved runtime item was not hydrated: %v", err)
	}
	reopened := NewStoreWithCourseRoot(store.Root, store.CourseRoot)
	reopenedJob, err := reopened.FreshItemJob(job.ID)
	if err != nil || reopenedJob.SkillName != service.FreshItems.Skill.Name || len(reopenedJob.Skill.Files) != 0 || reopenedJob.Status != FreshItemJobCompleted {
		t.Fatalf("reopened runtime job = %+v, %v", reopenedJob, err)
	}
	executionJob, err := reopened.freshItemJobForExecution(job.ID)
	if err != nil || executionJob.Skill.Instructions != service.FreshItems.Skill.Instructions || len(executionJob.Skill.Files) != len(service.FreshItems.Skill.Files) {
		t.Fatalf("reopened execution snapshot = %+v, %v", executionJob.Skill, err)
	}
}

func TestFreshItemBackgroundWorkerProcessesRuntimeQueue(t *testing.T) {
	store := newTestStore(t)
	agent := &stubFreshItemAgent{drafts: []GeneratedItemDraft{generatedItemDraftFixture()}, review: generatedItemReviewFixture()}
	service := NewService(store, stubPlanner{})
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 19, 15, 30, 0, 0, time.UTC)}
	request := generatedItemRequestFixture()
	job, created, err := service.RequestFreshItems(RequestFreshItemJob{
		Target: request.Target, Partition: GeneratedPartitionReview, Count: 1,
		Trigger: FreshItemTriggerAdmin, RequestedBy: "content-admin",
	})
	if err != nil || !created {
		t.Fatalf("RequestFreshItems() = %+v, %t, %v", job, created, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- service.RunFreshItemWorker(ctx, "background-test-worker", 5*time.Millisecond) }()
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for {
		stored, loadErr := store.FreshItemJob(job.ID)
		if loadErr != nil {
			cancel()
			t.Fatal(loadErr)
		}
		if stored.Status == FreshItemJobCompleted {
			break
		}
		select {
		case <-deadline.C:
			cancel()
			t.Fatalf("background job did not complete: %+v", stored)
		case <-time.After(5 * time.Millisecond):
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("RunFreshItemWorker() error = %v", err)
	}
	if agent.draftCalls == 0 || agent.reviewCalls == 0 {
		t.Fatalf("background worker did not invoke generation gates: draft=%d review=%d", agent.draftCalls, agent.reviewCalls)
	}
}

type failingFreshItemAgent struct{ err error }

func (agent failingFreshItemAgent) DraftFreshItems(context.Context, FreshItemDraftRequest) (FreshItemDraftResponse, error) {
	return FreshItemDraftResponse{}, agent.err
}

func (agent failingFreshItemAgent) ReviewFreshItem(context.Context, FreshItemReviewRequest) (FreshItemReviewResponse, error) {
	return FreshItemReviewResponse{}, agent.err
}

func TestFreshItemWorkerRetriesThenFailsWithDurableAttemptFencing(t *testing.T) {
	store := newTestStore(t)
	agent := failingFreshItemAgent{err: errors.New("author unavailable")}
	service := NewService(store, stubPlanner{})
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	now := time.Date(2026, 7, 19, 16, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	request := generatedItemRequestFixture()
	job, _, err := service.RequestFreshItems(RequestFreshItemJob{
		Target: request.Target, Partition: GeneratedPartitionReview, Count: 1,
		Trigger: FreshItemTriggerAdmin, RequestedBy: "content-admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	retried, handled, runErr := service.RunNextFreshItemJob(context.Background(), "worker-a")
	if runErr == nil || !handled || retried.Status != FreshItemJobQueued || retried.AttemptCount != 1 || retried.AvailableAt != now.Add(time.Minute) {
		t.Fatalf("first failed attempt = %+v, %t, %v", retried, handled, runErr)
	}
	service.Clock = fixedTestClock{at: now.Add(2 * time.Minute)}
	failed, handled, runErr := service.RunNextFreshItemJob(context.Background(), "worker-b")
	if runErr == nil || !handled || failed.Status != FreshItemJobFailed || failed.AttemptCount != 2 || failed.Error == "" {
		t.Fatalf("terminal failed attempt = %+v, %t, %v", failed, handled, runErr)
	}
	if _, ok, err := store.ClaimNextFreshItemJob("worker-c", now.Add(3*time.Minute), time.Minute); err != nil || ok {
		t.Fatalf("terminal job was claimable: ok=%t err=%v job=%s", ok, err, job.ID)
	}
}

func TestFreshItemJobLeaseRejectsStaleWorkerAndDeduplicatesConcurrentRequests(t *testing.T) {
	store := newTestStore(t)
	agent := &stubFreshItemAgent{}
	service := NewService(store, stubPlanner{})
	runtime := freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	runtime.MaxAttempts = 3
	service.FreshItems = runtime
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 19, 17, 0, 0, 0, time.UTC)}
	request := generatedItemRequestFixture()

	const callers = 8
	ids := make(chan ID, callers)
	errs := make(chan error, callers)
	var wait sync.WaitGroup
	for index := 0; index < callers; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			job, _, err := service.RequestFreshItems(RequestFreshItemJob{
				Target: request.Target, Partition: GeneratedPartitionReview, Count: 1,
				Trigger: FreshItemTriggerRuntime,
			})
			if err != nil {
				errs <- err
				return
			}
			ids <- job.ID
		}()
	}
	wait.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	var only ID
	for id := range ids {
		if only == "" {
			only = id
		} else if id != only {
			t.Fatalf("concurrent requests produced jobs %s and %s", only, id)
		}
	}
	now := service.now()
	first, ok, err := store.ClaimNextFreshItemJob("worker-a", now, time.Minute)
	if err != nil || !ok {
		t.Fatalf("first claim = %+v, %t, %v", first, ok, err)
	}
	if _, ok, err := store.ClaimNextFreshItemJob("worker-b", now.Add(30*time.Second), time.Minute); err != nil || ok {
		t.Fatalf("unexpired job was double claimed: ok=%t err=%v", ok, err)
	}
	second, ok, err := store.ClaimNextFreshItemJob("worker-b", now.Add(2*time.Minute), time.Minute)
	if err != nil || !ok || second.AttemptCount != 2 || second.WorkerID != "worker-b" {
		t.Fatalf("expired lease reclaim = %+v, %t, %v", second, ok, err)
	}
	if err := store.RetryFreshItemJob(first.ID, first.WorkerID, first.AttemptCount, 0, nil, "stale", now.Add(3*time.Minute)); err == nil {
		t.Fatal("stale worker mutated a reclaimed fresh-item job")
	}
}

func TestFreshItemClaimQuarantinesCorruptSnapshotAndContinues(t *testing.T) {
	store := newTestStore(t)
	agent := &stubFreshItemAgent{}
	service := NewService(store, stubPlanner{})
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	base := time.Date(2026, 7, 19, 17, 30, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: base}
	target := generatedItemRequestFixture().Target
	corrupt, _, err := service.RequestFreshItems(RequestFreshItemJob{
		Target: target, Partition: GeneratedPartitionReview, Count: 1,
		Trigger: FreshItemTriggerAdmin, RequestedBy: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	service.Clock = fixedTestClock{at: base.Add(time.Minute)}
	healthy, _, err := service.RequestFreshItems(RequestFreshItemJob{
		Target: target, Partition: GeneratedPartitionAcquisition, Count: 1,
		Trigger: FreshItemTriggerAdmin, RequestedBy: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE fresh_item_jobs SET skill_json = '{broken' WHERE id = ?`, corrupt.ID); err != nil {
		t.Fatal(err)
	}

	jobs, err := store.FreshItemJobs(FreshItemJobFilter{})
	if err != nil || len(jobs) != 2 {
		t.Fatalf("FreshItemJobs() = %+v, %v; corrupt private snapshot poisoned listing", jobs, err)
	}
	for _, job := range jobs {
		if job.SkillName == "" || len(job.Skill.Files) != 0 {
			t.Fatalf("summary job hydrated private skill data: %+v", job)
		}
	}
	claimed, ok, err := store.ClaimNextFreshItemJob("worker", base.Add(2*time.Minute), time.Minute)
	if err != nil || !ok || claimed.ID != healthy.ID || len(claimed.Skill.Files) == 0 {
		t.Fatalf("ClaimNextFreshItemJob() = %+v, %t, %v; want healthy hydrated job", claimed, ok, err)
	}
	quarantined, err := store.FreshItemJob(corrupt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if quarantined.Status != FreshItemJobFailed || quarantined.AttemptCount != quarantined.MaxAttempts ||
		!strings.Contains(quarantined.Error, "invalid persisted fresh-item job") || !quarantined.LeaseExpiresAt.IsZero() {
		t.Fatalf("quarantined job = %+v", quarantined)
	}
}

func TestTutorSchedulesSupplyWithoutRunningGenerationInline(t *testing.T) {
	store := newTestStore(t)
	agent := &stubFreshItemAgent{drafts: []GeneratedItemDraft{generatedItemDraftFixture()}, review: generatedItemReviewFixture()}
	tutor := &stubTutor{answer: "Use the lesson's retrieval cycle as the organizing idea."}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 19, 18, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	answer, err := service.AskTutor(context.Background(), TutorQuestion{
		LearnerID: "learner", CourseID: "tmaw", NodeID: "active-learning", ScreenIndex: 0,
		Question: "How should I organize this idea?",
	})
	if err != nil || len(answer.ContentSupply) != 1 {
		t.Fatalf("tutor answer supply = %+v, %v", answer, err)
	}
	if agent.draftCalls != 0 || agent.reviewCalls != 0 {
		t.Fatalf("tutor request ran generation inline: draft=%d review=%d", agent.draftCalls, agent.reviewCalls)
	}
	job, err := store.FreshItemJob(answer.ContentSupply[0].JobID)
	if err != nil || job.Trigger != FreshItemTriggerTutor || job.Status != FreshItemJobQueued {
		t.Fatalf("tutor-scheduled job = %+v, %v", job, err)
	}
}

func TestFreshItemAdminHTTPQueuesAndReadsJob(t *testing.T) {
	store := newTestStore(t)
	agent := &stubFreshItemAgent{}
	service := NewService(store, stubPlanner{})
	service.FreshItems = freshItemRuntimeFixture(agent, agent, generatedItemTestEvaluator{})
	handler := newAuthorizedTestHandler(t, service)
	body := `{"target":{"course_id":"tmaw","release_id":"tmaw@test","capability_id":"active-learning-core"},"partition":"review","count":1}`
	request := httptest.NewRequest(http.MethodPost, "/admin/fresh-item-jobs", strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("queue response = %d %s", response.Code, response.Body.String())
	}
	var queued FreshItemJob
	if err := json.Unmarshal(response.Body.Bytes(), &queued); err != nil {
		t.Fatal(err)
	}
	if queued.ID == "" || queued.RequestedBy != "test-system" || queued.Trigger != FreshItemTriggerAdmin {
		t.Fatalf("queued HTTP job = %+v", queued)
	}
	request = httptest.NewRequest(http.MethodGet, "/admin/fresh-item-jobs/"+string(queued.ID), nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), string(queued.ID)) {
		t.Fatalf("job detail response = %d %s", response.Code, response.Body.String())
	}
}

func TestProblemSelectionPrefersNeverAttemptedAndFreezesWithinQueue(t *testing.T) {
	reserved := true
	node := LessonNode{ID: "node", KnowledgePoints: []KnowledgePoint{{ID: "kp", Problems: []Problem{
		{ID: "exposed", ReservedForReview: &reserved},
		{ID: "fresh", ReservedForReview: &reserved},
	}}}}
	queueAt := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	learner := NewLearnerProfile("learner")
	learner.Metadata[problemHistoryPrefix("course", "", "node", "kp", "exposed")+":first_attempt_at"] = queueAt.Add(-time.Hour).Format(time.RFC3339Nano)
	selected := problemsForQueueItemForLearner(node, QueueItem{Type: QueueReview}, learner, "course", queueAt)
	if selected.KnowledgePoints[0].Problems[0].ID != "fresh" {
		t.Fatalf("selection did not prioritize never-attempted problem: %+v", selected.KnowledgePoints[0].Problems)
	}
	learner.Metadata[problemHistoryPrefix("course", "", "node", "kp", "exposed")+":first_attempt_at"] = queueAt.Add(time.Minute).Format(time.RFC3339Nano)
	selected = problemsForQueueItemForLearner(node, QueueItem{Type: QueueReview}, learner, "course", queueAt)
	if selected.KnowledgePoints[0].Problems[0].ID != "exposed" {
		t.Fatalf("within-queue selection was reordered after serving: %+v", selected.KnowledgePoints[0].Problems)
	}
}

func TestServedProblemSetDoesNotAdmitNewRuntimeItemsMidAttempt(t *testing.T) {
	reserved := true
	queueAt := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	item := QueueItem{Type: QueueReview, NodeID: "node"}
	queue := LessonQueue{ID: "queue", CourseID: "course", CreatedAt: queueAt, Items: []QueueItem{item}}
	learner := NewLearnerProfile("learner")
	learner.Queues[queue.CourseID] = queue
	for _, problemID := range []ID{"old-1", "old-2", "old-3"} {
		learner.ProblemCompletions = append(learner.ProblemCompletions, ProblemCompletion{
			CourseID: "course", NodeID: "node", KnowledgePointID: "kp", ProblemID: problemID,
			FirstCompletedAt: queueAt.Add(-time.Hour),
		})
	}
	node := LessonNode{ID: "node", KnowledgePoints: []KnowledgePoint{{ID: "kp", Problems: []Problem{
		{ID: "old-1", ReservedForReview: &reserved},
		{ID: "old-2", ReservedForReview: &reserved},
		{ID: "old-3", ReservedForReview: &reserved},
	}}}}
	initial := problemsForQueueItemForLearner(node, item, learner, "course", queueAt)
	event, err := NewEvent(EventContentServed, "learner", "course", "session", "node", ContentServedPayload{
		QueueID: queue.ID, Versions: map[string]string{"node": "version"},
		FreezeSelection: true, SelectedProblems: selectedProblemsFromNode(initial),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyEvent(&learner, nil, event); err != nil {
		t.Fatal(err)
	}

	node.KnowledgePoints[0].Problems = append(node.KnowledgePoints[0].Problems, Problem{ID: "generated-fresh", ReservedForReview: &reserved})
	recomputed := problemsForQueueItemForLearner(node, item, learner, "course", queueAt)
	if recomputed.KnowledgePoints[0].Problems[0].ID != "generated-fresh" {
		t.Fatalf("test setup did not make the runtime item newly preferable: %+v", recomputed.KnowledgePoints[0].Problems)
	}
	frozen, ok := workSelectionFromProfile(learner, "course", queue.ID, "node")
	if !ok {
		t.Fatal("served problem selection was not projected into learner state")
	}
	projected := problemsForSelectedProblems(node, frozen)
	if got := selectedProblemsFromNode(projected); !equalCompletedProblems(got, []CompletedProblem{
		{KnowledgePointID: "kp", ProblemID: "old-1"},
		{KnowledgePointID: "kp", ProblemID: "old-2"},
		{KnowledgePointID: "kp", ProblemID: "old-3"},
	}) {
		t.Fatalf("frozen attempt problems = %+v", got)
	}
	if problemAvailableForQueueItems(node, "kp", "generated-fresh", []QueueItem{item}, learner, "course", queue) {
		t.Fatal("newly approved runtime item became answerable in an already-served attempt")
	}

	second, err := NewEvent(EventContentServed, "learner", "course", "session", "node", ContentServedPayload{
		QueueID: queue.ID, Versions: map[string]string{"node": "version"},
		FreezeSelection: true, SelectedProblems: []CompletedProblem{{KnowledgePointID: "kp", ProblemID: "generated-fresh"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyEvent(&learner, nil, second); err != nil {
		t.Fatal(err)
	}
	stillFrozen, _ := workSelectionFromProfile(learner, "course", queue.ID, "node")
	if !equalCompletedProblems(stillFrozen, frozen) {
		t.Fatalf("later content-served event replaced frozen selection: %+v -> %+v", frozen, stillFrozen)
	}
}

func equalCompletedProblems(left, right []CompletedProblem) bool {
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
