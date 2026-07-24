package arisstudy

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

type countingPlanner struct {
	calls int
	items []QueueItem
}

func TestQueuePlannerDefaultsUseSolutionModelAtXHighEffort(t *testing.T) {
	if DefaultQueuePlannerModel != "gpt-5.6-sol" || DefaultQueuePlannerEffort != "xhigh" {
		t.Fatalf("queue planner defaults = %s/%s, want gpt-5.6-sol/xhigh", DefaultQueuePlannerModel, DefaultQueuePlannerEffort)
	}
}

func (p *countingPlanner) PlanQueue(_ context.Context, req PlanRequest) (LessonQueue, error) {
	p.calls++
	return LessonQueue{
		CourseID:  req.Course.ID,
		SessionID: req.SessionID,
		Seed:      req.Seed,
		CreatedAt: req.RequestedAt,
		Items:     p.items,
	}, nil
}

func TestNextWorkItemBootstrapsWithoutCallingPlanner(t *testing.T) {
	store := newTestStore(t)
	planner := &countingPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "direct-instruction"}}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem() error = %v", err)
	}
	if planner.calls != 0 {
		t.Fatalf("planner calls = %d, want zero for synchronous queue floor", planner.calls)
	}
	if work.Queue.AgentTrace.Provider != "local-queue-selector" || len(work.Queue.Items) != 1 {
		t.Fatalf("bootstrap queue = %+v, want one local item", work.Queue)
	}
}

func TestQueueCreationUsesEfficientReviewSubsetBeforePlanner(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("review-course", "component-a", "component-b", "synthesis")
	course = withCurriculumTestEdges(course, []Edge{
		{From: "component-a", To: "synthesis", Kind: EdgePrerequisite},
		{From: "component-b", To: "synthesis", Kind: EdgePrerequisite},
		{From: "synthesis", To: "component-a", Kind: EdgeEncompassing, Weight: 1},
		{From: "synthesis", To: "component-b", Kind: EdgeEncompassing, Weight: 1},
	})
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "review-course.json"), course)
	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	planner := &countingPlanner{}
	service := NewService(store, planner)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	for _, nodeID := range []ID{"component-a", "component-b", "synthesis"} {
		event, err := NewEvent(EventLessonCompleted, "learner", course.ID, "session", nodeID, LessonCompletedPayload{Correct: 1, Total: 1})
		if err != nil {
			t.Fatalf("NewEvent() error = %v", err)
		}
		event.At = now.Add(-48 * time.Hour)
		if err := store.AppendEvent(event); err != nil {
			t.Fatalf("AppendEvent() error = %v", err)
		}
		appendTestCapabilityEvidence(
			t, store, "learner", course.ID, ID(string(course.ID)+"@test"), "session",
			nodeID, nodeID+"-kp", event.At,
		)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner",
		CourseID:  course.ID,
		Seed:      5,
		MaxItems:  1,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if planner.calls != 0 {
		t.Fatalf("planner calls = %d, want zero when optimized review fills the queue budget", planner.calls)
	}
	if len(queue.Items) != 1 || queue.Items[0].NodeID != "synthesis" || len(queue.Items[0].ReviewOf) != 3 {
		t.Fatalf("planned review queue = %+v, want one synthesis task covering all due nodes", queue.Items)
	}
}

func TestNewlyDueReviewWaitsForStartedWorkThenPreemptsUntouchedLessons(t *testing.T) {
	initialNow := time.Now().UTC()
	course := curriculumTestCourse("review-transition", "learned", "next-a", "next-b")
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "review-transition.json"), course)
	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	planner := &countingPlanner{items: []QueueItem{
		{Type: QueueLesson, NodeID: "learned", Reason: "initial acquisition"},
		{Type: QueueLesson, NodeID: "next-a", Reason: "first untouched lesson"},
		{Type: QueueLesson, NodeID: "next-b", Reason: "second untouched lesson"},
	}}
	service := NewService(store, planner)
	service.Clock = fixedTestClock{at: initialNow}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	_, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: course.ID, Seed: 17, MaxItems: 3,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	acquisition, err := service.NextWorkItem("learner", course.ID)
	if err != nil {
		t.Fatalf("NextWorkItem(acquisition) error = %v", err)
	}
	if acquisition.Item.NodeID != "learned" {
		t.Fatalf("acquisition item = %+v, want learned", acquisition.Item)
	}
	if _, err := service.FinishQueueItem("learner", course.ID, acquisition.Queue.SessionID, acquisition.Item, 1, 1); err != nil {
		t.Fatalf("FinishQueueItem(acquisition) error = %v", err)
	}
	appendTestCapabilityEvidence(
		t, store, "learner", course.ID, ID(string(course.ID)+"@test"), acquisition.Queue.SessionID,
		"learned", "learned-kp", initialNow,
	)
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner(after acquisition) error = %v", err)
	}
	reference := CapabilityRef{CourseID: course.ID, ReleaseID: ID(string(course.ID) + "@test"), CapabilityID: "learned-kp"}
	dueAt := profile.CapabilityState[reference.QualifiedID()].NextReviewAt
	service.Clock = fixedTestClock{at: dueAt.Add(-time.Hour)}
	started, err := service.NextWorkItem("learner", course.ID)
	if err != nil {
		t.Fatalf("NextWorkItem(start) error = %v", err)
	}
	if started.Item.Type != QueueLesson || (started.Item.NodeID != "next-a" && started.Item.NodeID != "next-b") {
		t.Fatalf("started item = %+v, want one untouched lesson", started.Item)
	}
	startedNode := started.Item.NodeID
	startedQueueID := started.Queue.ID
	if err := service.RecordWorkProgress(WorkProgressUpdate{
		LearnerID: "learner", CourseID: course.ID, SessionID: started.Queue.SessionID,
		QueueID: started.Queue.ID, NodeID: started.Item.NodeID, ScreenIndex: 1,
	}); err != nil {
		t.Fatalf("RecordWorkProgress() error = %v", err)
	}

	service.Clock = fixedTestClock{at: dueAt.Add(time.Hour)}
	replenished, err := service.ReplenishQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: course.ID, MaxItems: 5,
	})
	if err != nil {
		t.Fatalf("ReplenishQueue(in progress) error = %v", err)
	}
	if replenished.ID != startedQueueID || planner.calls != 1 {
		t.Fatalf("in-progress replenishment = queue %s planner_calls %d, want unchanged queue and no new planner call", replenished.ID, planner.calls)
	}
	resumed, err := service.NextWorkItem("learner", course.ID)
	if err != nil {
		t.Fatalf("NextWorkItem(resume) error = %v", err)
	}
	if resumed.Queue.ID != startedQueueID || resumed.Item.NodeID != startedNode {
		t.Fatalf("resumed work = queue %s item %+v, want the already-started %s", resumed.Queue.ID, resumed.Item, startedNode)
	}
	if _, err := service.FinishQueueItem("learner", course.ID, resumed.Queue.SessionID, resumed.Item, 1, 1); err != nil {
		t.Fatalf("FinishQueueItem() error = %v", err)
	}
	review, err := service.NextWorkItem("learner", course.ID)
	if err != nil {
		t.Fatalf("NextWorkItem(review) error = %v", err)
	}
	if review.Queue.ID == startedQueueID {
		t.Fatalf("review queue reused acquisition attempt scope %q", startedQueueID)
	}
	if review.Queue.AgentTrace.Provider != "local-review-reconciler" || review.Item.Type != QueueReview || review.Item.NodeID != "learned" {
		t.Fatalf("promoted work = queue %+v item %+v, want learned review", review.Queue, review.Item)
	}
	if len(review.Queue.Items) < 1 {
		t.Fatalf("reconciled queue = %+v, want a due review", review.Queue.Items)
	}
	seenLesson := false
	for _, item := range review.Queue.Items {
		if item.Type == QueueLesson {
			seenLesson = true
		}
		if seenLesson && item.Type == QueueReview {
			t.Fatalf("reconciled queue = %+v, want every due review ahead of untouched lessons", review.Queue.Items)
		}
	}
	profile, err = service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	if !reviewAttemptFresh(profile, course, review.Item, review.Queue.CreatedAt) {
		t.Fatalf("review queue created_at = %s, preceding capability state = %+v", review.Queue.CreatedAt, profile.CapabilityState[reference.QualifiedID()])
	}
	if planner.calls != 1 {
		t.Fatalf("planner calls = %d, want reconciliation to remain local", planner.calls)
	}
}

type fixedTestClock struct {
	at time.Time
}

func (clock fixedTestClock) Now() time.Time { return clock.at }

func TestLocalQueueSelectionAvoidsRecentlyStudiedSimilarConcept(t *testing.T) {
	course := finalizeTestCourse(Course{
		ID: "course",
		Nodes: []LessonNode{
			{ID: "fraction-addition", Title: "Adding Fractions", Tags: []string{"fractions", "arithmetic"}, KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("kp-a")}},
			{ID: "fraction-subtraction", Title: "Subtracting Fractions", Tags: []string{"fractions", "arithmetic"}, KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("kp-b")}},
			{ID: "angle-measure", Title: "Measuring Angles", Tags: []string{"geometry", "angles"}, KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("kp-c")}},
		},
	}, "course@test")
	course = withCurriculumTestEdges(course, []Edge{{From: "fraction-addition", To: "fraction-subtraction", Kind: EdgeAssociation}})
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	setTestCapabilityState(&profile, course, "kp-a", time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC), nil)
	item, err := selectLocalQueueItem(course, graph, profile, time.Date(2026, 7, 1, 13, 0, 0, 0, time.UTC), 1)
	if err != nil {
		t.Fatalf("selectLocalQueueItem() error = %v", err)
	}
	if item.NodeID != "angle-measure" {
		t.Fatalf("selected %s, want dissimilar angle-measure", item.NodeID)
	}
}

func TestLocalQueueSelectionPresentsCourseOrientationBeforeKnownFrontier(t *testing.T) {
	course := finalizeTestCourse(Course{
		ID: "course",
		Nodes: []LessonNode{
			{ID: "already-known", Title: "Known", KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("known-kp")}},
			{ID: "course-welcome", Title: "Welcome", Tags: []string{"course-orientation"}, KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("welcome-kp")}},
			{ID: "other-frontier", Title: "Other", KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("other-kp")}},
		},
	}, "course@test")
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	setTestCapabilityState(&profile, course, "known-kp", time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC), nil)
	item, err := selectLocalQueueItem(
		course,
		graph,
		profile,
		time.Date(2026, 7, 1, 13, 0, 0, 0, time.UTC),
		99,
	)
	if err != nil {
		t.Fatalf("selectLocalQueueItem() error = %v", err)
	}
	if item.NodeID != "course-welcome" {
		t.Fatalf("selected %s, want course-welcome before other frontier work", item.NodeID)
	}
	if item.Reason != courseOrientationReason {
		t.Fatalf("orientation reason = %q", item.Reason)
	}
}

func TestPlanQueuePinsCourseOrientationAheadOfPlannerForNewCourse(t *testing.T) {
	course := finalizeTestCourse(Course{
		ID: "course",
		Nodes: []LessonNode{
			{ID: "course-welcome", Title: "Welcome", Tags: []string{courseOrientationTag}, KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("welcome-kp")}},
			{ID: "other-frontier", Title: "Other", KnowledgePoints: []KnowledgePoint{queueSelectorTestPoint("other-kp")}},
		},
	}, "course@test")
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "course.json"), course)
	planner := &countingPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "other-frontier", Reason: "planner choice"}}}
	service := NewService(NewStoreWithCourseRoot(t.TempDir(), courseRoot), planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}

	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: course.ID, Seed: 7, MaxItems: 2,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if len(queue.Items) != 2 || queue.Items[0].NodeID != "course-welcome" || queue.Items[1].NodeID != "other-frontier" {
		t.Fatalf("planned queue = %+v, want orientation before planner-selected frontier work", queue.Items)
	}
	if queue.Items[0].Reason != courseOrientationReason {
		t.Fatalf("orientation reason = %q", queue.Items[0].Reason)
	}
}

func TestRecoveryRequiredCapabilityWaitsForFreshReviewInsteadOfReplayingLesson(t *testing.T) {
	now := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("recovery-course", "orientation", "next", "other")
	course.Nodes[0].Tags = []string{courseOrientationTag}
	course = withCurriculumTestEdges(course, []Edge{{From: "orientation", To: "next", Kind: EdgePrerequisite}})
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	reference := setTestCapabilityState(&profile, course, "orientation-kp", now.Add(-time.Hour), func(state *CapabilityState) {
		state.ReadyToLayer = false
		state.IndependentlyConfirmed = false
		state.RecoveryRequired = true
		state.NeedsCleanConfirmation = true
		state.ReviewIntervalHours = 24
		state.NextReviewAt = now.Add(24 * time.Hour)
	})

	frontier := curriculum.KnowledgeFrontier(profile, course.ID)
	frontierSet := setFromIDs(frontier)
	if len(frontier) != 2 || !frontierSet["orientation"] || !frontierSet["other"] {
		t.Fatalf("raw frontier = %v, want recovery target and independent work", frontier)
	}
	if actionable := actionableLearningFrontier(course, frontier, profile); len(actionable) != 1 || actionable[0] != "other" {
		t.Fatalf("actionable frontier = %v, want other work while recovery target waits", actionable)
	}
	if items, selectErr := selectLocalQueueItems(course, graph, curriculum, profile, now, 7, 5); selectErr != nil ||
		len(items) != 1 || items[0].Type != QueueLesson || items[0].NodeID != "other" {
		t.Fatalf("pre-review selection = %+v, error %v; want other acquisition work", items, selectErr)
	}

	ordinary := LessonQueue{
		CourseID: course.ID, ReleaseID: course.ReleaseID, CreatedAt: now,
		Items: []QueueItem{{Type: QueueLesson, NodeID: "orientation"}},
	}
	if err := curriculum.ValidateQueue(ordinary, profile, fixedTestClock{at: now}); err == nil {
		t.Fatal("ValidateQueue() accepted an ordinary lesson for a recovery-required capability")
	}
	ordinary.ID, ordinary.SessionID = "ordinary", "session"
	if items := actionableQueueItems(ordinary, profile, graph, now, false); len(items) != 0 {
		t.Fatalf("stale ordinary queue remained actionable: %+v", items)
	}

	dueAt := profile.CapabilityState[reference.QualifiedID()].NextReviewAt.Add(time.Second)
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, dueAt, 7, 5)
	if err != nil {
		t.Fatalf("due recovery selection error = %v", err)
	}
	if len(items) != 1 || items[0].Type != QueueReview || items[0].NodeID != "orientation" ||
		len(items[0].ReviewOf) != 1 || items[0].ReviewOf[0] != reference {
		t.Fatalf("due recovery selection = %+v, want exact fresh orientation review", items)
	}
}

func TestFirstLessonFailureGetsOneFreshQueueRetryBeforeRemediation(t *testing.T) {
	now := time.Date(2026, 7, 21, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("failure-retry", "target", "other")
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatal(err)
	}
	profile := NewLearnerProfile("learner")
	reference := curriculumCapabilityRef(course, "target")
	state := newCapabilityStateFromDefinition(graph.Capabilities[reference])
	state.NeedsCleanConfirmation = true
	state.NextReviewAt = now.Add(24 * time.Hour)
	profile.CapabilityState[reference.QualifiedID()] = state
	profile.Metadata["failure_count:"+reference.QualifiedID()] = 1

	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 7, 5)
	if err != nil {
		t.Fatalf("selectLocalQueueItems() error = %v", err)
	}
	if len(items) != 1 || items[0].Type != QueueLesson || items[0].NodeID != "target" {
		t.Fatalf("first-failure retry = %+v, want target lesson", items)
	}
	queue := LessonQueue{
		ID: "retry", CourseID: course.ID, ReleaseID: course.ReleaseID, SessionID: "session",
		CreatedAt: now, Items: items,
	}
	if err := curriculum.ValidateQueue(queue, profile, fixedTestClock{at: now}); err != nil {
		t.Fatalf("ValidateQueue(first-failure retry) error = %v", err)
	}
	if actionable := actionableQueueItems(queue, profile, graph, now, false); len(actionable) != 1 {
		t.Fatalf("actionable first-failure retry = %+v", actionable)
	}

	profile.Metadata["failure_count:"+reference.QualifiedID()] = 2
	if items, err = selectLocalQueueItems(course, graph, curriculum, profile, now, 7, 5); err != nil || len(items) != 1 || items[0].NodeID != "other" {
		t.Fatalf("selection after retry allowance is exhausted = %+v, error %v; want unrelated work", items, err)
	}
}

func TestFailedReviewServesOtherWorkThenBecomesAttemptableNextDay(t *testing.T) {
	now := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("next-day-recovery", "target", "dependent", "other")
	course = withCurriculumTestEdges(course, []Edge{{From: "target", To: "dependent", Kind: EdgePrerequisite}})
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "next-day-recovery.json"), course)
	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	service := NewService(store, &countingPlanner{})
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}

	reference := curriculumCapabilityRef(course, "target")
	appendTestCapabilityEvidence(
		t, store, "learner", course.ID, course.ReleaseID, "acquisition-session",
		"target", reference.CapabilityID, now.Add(-24*time.Hour),
	)
	failure := validTestEvidence(reference)
	failure.RollupNode = NodeRef{CourseID: course.ID, NodeID: "target"}
	failure.ActivityID = "failed-review"
	failure.Novelty = NoveltyRetrieval
	failure.Context = EvidenceContextUnprimed
	failure.RetrievalDelayHours = 24
	failure.Outcome = EvidenceUnsatisfactory
	failure.Score = 0
	event, err := NewEvent(EventProblemAnswered, "learner", course.ID, "review-session", "target", ProblemAnsweredPayload{
		KnowledgePointID: reference.CapabilityID,
		ProblemID:        failure.ActivityID,
		Satisfactory:     false,
		Evidence:         []EvidenceObservationPayload{failure},
	})
	if err != nil {
		t.Fatal(err)
	}
	event.At = now
	if err := store.AppendEvent(event); err != nil {
		t.Fatal(err)
	}

	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	state := profile.CapabilityState[reference.QualifiedID()]
	if !state.RecoveryRequired || !state.NextReviewAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("failed review state = %+v, want next-day recovery", state)
	}
	queue, err := service.EnsureQueueFloor("learner", course.ID)
	if err != nil {
		t.Fatalf("EnsureQueueFloor() before recovery due = %v", err)
	}
	if len(queue.Items) != 1 || queue.Items[0].Type != QueueLesson || queue.Items[0].NodeID != "other" {
		t.Fatalf("cool-off queue = %+v, want independent work", queue.Items)
	}

	service.Clock = fixedTestClock{at: now.Add(24*time.Hour + time.Second)}
	work, err := service.NextWorkItem("learner", course.ID)
	if err != nil {
		t.Fatalf("NextWorkItem() after recovery due = %v", err)
	}
	if work.Item.Type != QueueReview || work.Item.NodeID != "target" || work.Queue.ID == queue.ID {
		t.Fatalf("next-day work = %+v queue=%s, want fresh target review", work.Item, work.Queue.ID)
	}
}

func TestAssistedTopicWaitsForCleanReviewWhileOtherWorkContinues(t *testing.T) {
	now := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("clean-confirmation-course", "target", "dependent", "other")
	course = withCurriculumTestEdges(course, []Edge{{From: "target", To: "dependent", Kind: EdgePrerequisite}})
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatal(err)
	}
	profile := NewLearnerProfile("learner")
	reference := setTestCapabilityState(&profile, course, "target-kp", now, func(state *CapabilityState) {
		state.ReadyToLayer = false
		state.IndependentlyConfirmed = false
		state.RecoveryRequired = false
		state.NeedsCleanConfirmation = true
		state.ReviewIntervalHours = 24
		state.NextReviewAt = now.Add(24 * time.Hour)
	})

	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 7, 5)
	if err != nil {
		t.Fatalf("selection during confirmation cooldown = %v", err)
	}
	if len(items) != 1 || items[0].Type != QueueLesson || items[0].NodeID != "other" {
		t.Fatalf("cooldown selection = %+v, want independent work", items)
	}

	items, err = selectLocalQueueItems(course, graph, curriculum, profile, now.Add(24*time.Hour), 7, 5)
	if err != nil {
		t.Fatalf("selection when clean confirmation is due = %v", err)
	}
	if len(items) != 1 || items[0].Type != QueueReview || items[0].NodeID != "target" ||
		len(items[0].ReviewOf) != 1 || items[0].ReviewOf[0] != reference {
		t.Fatalf("due clean-confirmation selection = %+v, want fresh target review", items)
	}
}

func queueSelectorTestPoint(id ID) KnowledgePoint {
	return KnowledgePoint{
		ID: id, Title: string(id), Exposition: "Explanation", Example: "Worked example",
		Problems: []Problem{
			{ID: id + "-acquisition", Type: ProblemWritten, Prompt: "Solve the acquisition case.", ReservedForReview: testProblemReservation(false)},
			{ID: id + "-review", Type: ProblemWritten, Prompt: "Solve the delayed case.", ReservedForReview: testProblemReservation(true)},
		},
	}
}

func TestReplenishQueueAppendsToExistingQueue(t *testing.T) {
	store := newTestStore(t)
	planner := &sequencePlanner{items: [][]QueueItem{
		{{Type: QueueLesson, NodeID: "active-learning", Reason: "initial"}},
		{{Type: QueueLesson, NodeID: "direct-instruction", Reason: "dissimilar addition"}},
	}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	initial, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner",
		CourseID:  "tmaw",
		Seed:      9,
		MaxItems:  1,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	replenished, err := service.ReplenishQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner",
		CourseID:  "tmaw",
		MaxItems:  2,
	})
	if err != nil {
		t.Fatalf("ReplenishQueue() error = %v", err)
	}
	if replenished.ID != initial.ID {
		t.Fatalf("queue id = %s, want existing %s", replenished.ID, initial.ID)
	}
	if len(replenished.Items) != 2 || replenished.Items[0].NodeID != "active-learning" || replenished.Items[1].NodeID != "direct-instruction" {
		t.Fatalf("replenished items = %+v", replenished.Items)
	}
}

func TestStaleReplenishmentCannotOverwriteQueueAfterCompletion(t *testing.T) {
	store := newTestStore(t)
	planner := &blockingComplementPlanner{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	oldQueue, err := service.EnsureQueueFloor("learner", "tmaw")
	if err != nil {
		t.Fatalf("EnsureQueueFloor() error = %v", err)
	}
	type replenishResult struct {
		queue LessonQueue
		err   error
	}
	result := make(chan replenishResult, 1)
	go func() {
		queue, err := service.ReplenishQueue(context.Background(), PlanQueueOptions{
			LearnerID: "learner",
			CourseID:  "tmaw",
			MaxItems:  5,
		})
		result <- replenishResult{queue: queue, err: err}
	}()
	select {
	case <-planner.started:
	case <-time.After(time.Second):
		close(planner.release)
		t.Fatal("planner did not start")
	}
	if _, err := service.FinishQueueItem("learner", "tmaw", oldQueue.SessionID, oldQueue.Items[0], 1, 1); err != nil {
		close(planner.release)
		t.Fatalf("FinishQueueItem() error = %v", err)
	}
	newQueue, err := service.EnsureQueueFloor("learner", "tmaw")
	if err != nil {
		close(planner.release)
		t.Fatalf("replacement EnsureQueueFloor() error = %v", err)
	}
	if newQueue.ID == oldQueue.ID {
		close(planner.release)
		t.Fatalf("replacement queue id = old id %s", oldQueue.ID)
	}
	close(planner.release)
	select {
	case outcome := <-result:
		if outcome.err != nil {
			t.Fatalf("ReplenishQueue() error = %v", outcome.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("replenishment did not finish")
	}
	recent, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		t.Fatalf("RecentQueue() error = %v", err)
	}
	if recent.ID != newQueue.ID {
		t.Fatalf("recent queue = %s, want replacement %s; stale planner overwrote it", recent.ID, newQueue.ID)
	}
}
