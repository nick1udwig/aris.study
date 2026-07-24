package arisstudy

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestMathAcademyWayCourseIsValid(t *testing.T) {
	course := MathAcademyWayCourse()
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	if len(graph.Nodes) < 10 {
		t.Fatalf("expected a useful seed graph, got %d nodes", len(graph.Nodes))
	}
	if len(graph.Roots()) == 0 {
		t.Fatal("expected at least one root/frontier lesson")
	}
}

func TestGraphValidatesCourseMediaReferences(t *testing.T) {
	course := MathAcademyWayCourse()
	course.MediaAssets = []MediaAsset{{
		ID:   "rate-diagram",
		Kind: MediaImage,
		Src:  "assets/rate-diagram.svg",
		Alt:  "A rate diagram.",
	}}
	course.Nodes[0].KnowledgePoints[0].Problems[0].Media = []MediaReference{{AssetID: "rate-diagram"}}
	if _, err := NewGraph(course); err != nil {
		t.Fatalf("NewGraph() valid media error = %v", err)
	}

	course.Nodes[0].KnowledgePoints[0].Problems[0].Media[0].AssetID = "missing"
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "missing media asset") {
		t.Fatalf("NewGraph() missing media error = %v", err)
	}
}

func TestGraphRejectsUnsafeMediaPathsAndExampleIndices(t *testing.T) {
	course := MathAcademyWayCourse()
	course.MediaAssets = []MediaAsset{{ID: "unsafe-image", Kind: MediaImage, Src: "../answer.svg"}}
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "relative path") {
		t.Fatalf("NewGraph() unsafe media path error = %v", err)
	}

	course.MediaAssets[0].Src = "assets/answer.svg"
	course.Nodes[0].KnowledgePoints[0].ExampleMedia = []ExampleMedia{{
		ExampleIndex: 99,
		Media:        []MediaReference{{AssetID: "unsafe-image"}},
	}}
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("NewGraph() example media index error = %v", err)
	}
}

func TestGraphValidatesStaticMediaFallback(t *testing.T) {
	course := MathAcademyWayCourse()
	course.MediaAssets = []MediaAsset{
		{ID: "static-plot", Kind: MediaImage, Src: "assets/plot.svg"},
		{ID: "interactive-plot", Kind: MediaInteractive, Src: "assets/plot.html", FallbackAssetID: "static-plot"},
	}
	if _, err := NewGraph(course); err != nil {
		t.Fatalf("NewGraph() valid fallback error = %v", err)
	}
	course.MediaAssets[1].FallbackAssetID = "missing"
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "missing fallback") {
		t.Fatalf("NewGraph() missing fallback error = %v", err)
	}
}

func TestLearnerWorkItemIncludesOnlyCurrentNodeMediaDependencies(t *testing.T) {
	course := MathAcademyWayCourse()
	course.MediaAssets = []MediaAsset{
		{ID: "current-static", Kind: MediaImage, Src: "assets/current.svg"},
		{ID: "current-interactive", Kind: MediaInteractive, Src: "assets/current.html", FallbackAssetID: "current-static"},
		{ID: "other-node", Kind: MediaImage, Src: "assets/other.svg"},
	}
	node := course.Nodes[0]
	node.Media = []MediaReference{{AssetID: "current-interactive"}}
	assets := mediaAssetsForNode(course, node)
	if len(assets) != 2 || assets[0].ID != "current-static" || assets[1].ID != "current-interactive" {
		t.Fatalf("mediaAssetsForNode() = %+v, want current asset and static fallback only", assets)
	}
}

func TestKnowledgeFrontierProgressesFromRoots(t *testing.T) {
	course := MathAcademyWayCourse()
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	learner := NewLearnerProfile("learner")
	initial := graph.KnowledgeFrontier(learner)
	if !containsID(initial, "active-learning") || !containsID(initial, "direct-instruction") {
		t.Fatalf("initial frontier = %v, want roots active-learning and direct-instruction", initial)
	}
	setTestNodeReady(&learner, course, "active-learning", time.Now())
	next := graph.KnowledgeFrontier(learner)
	if !containsID(next, "spaced-repetition") {
		t.Fatalf("frontier after active-learning = %v, want spaced-repetition", next)
	}
}

func TestReplayKeepsActivityCompletionSeparateFromKnowledgeClaims(t *testing.T) {
	course := MathAcademyWayCourse()
	courses := map[ID]Course{course.ID: course}
	first, err := NewEvent(EventLessonCompleted, "learner", course.ID, "session", "active-learning", LessonCompletedPayload{Correct: 3, Total: 3})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	second, err := NewEvent(EventLessonCompleted, "learner", course.ID, "session", "testing-effect", LessonCompletedPayload{Correct: 3, Total: 3})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	learner, err := ReplayLearner("learner", courses, []Event{first, second})
	if err != nil {
		t.Fatalf("ReplayLearner() error = %v", err)
	}
	if len(learner.CapabilityState) != 0 {
		t.Fatalf("completion created capability state: %+v", learner.CapabilityState)
	}
	for _, nodeID := range []ID{"active-learning", "testing-effect"} {
		definition, _ := lessonActivityForNode(course, nodeID)
		if learner.ActivityProgress[ActivityRef{ID: definition.ID, Version: definition.Version}.QualifiedID()].Completions != 1 {
			t.Fatalf("activity %s was not completed", nodeID)
		}
	}
}

func TestRepeatedFailureSummaryDoesNotInventPrerequisiteReviewState(t *testing.T) {
	course := MathAcademyWayCourse()
	courses := map[ID]Course{course.ID: course}
	first, err := NewEvent(EventLessonFailed, "learner", course.ID, "session", "lesson-queue", LessonFailedPayload{KnowledgePointID: "lesson-queue-core"})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	second, err := NewEvent(EventLessonFailed, "learner", course.ID, "session", "lesson-queue", LessonFailedPayload{KnowledgePointID: "lesson-queue-core"})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	learner, err := ReplayLearner("learner", courses, []Event{first, second})
	if err != nil {
		t.Fatalf("ReplayLearner() error = %v", err)
	}
	if len(learner.CapabilityState) != 0 {
		t.Fatalf("failure summaries manufactured prerequisite review state: %+v", learner.CapabilityState)
	}
	target := testCapabilityReference(course, "lesson-queue-core")
	if got := intFromAny(learner.Metadata["failure_count:"+target.QualifiedID()]); got != 2 {
		t.Fatalf("failure count = %d, want 2 for service-level remediation trigger", got)
	}
}

func TestLowScoreCompletionStillRecordsActivityButNotKnowledge(t *testing.T) {
	course := MathAcademyWayCourse()
	courses := map[ID]Course{course.ID: course}
	event, err := NewEvent(EventLessonCompleted, "learner", course.ID, "session", "direct-instruction", LessonCompletedPayload{Correct: 1, Total: 2})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	learner, err := ReplayLearner("learner", courses, []Event{event})
	if err != nil {
		t.Fatalf("ReplayLearner() error = %v", err)
	}
	if len(learner.CapabilityState) != 0 {
		t.Fatal("completion summary should not create knowledge state")
	}
	definition, _ := lessonActivityForNode(course, "direct-instruction")
	if learner.ActivityProgress[ActivityRef{ID: definition.ID, Version: definition.Version}.QualifiedID()].Completions != 1 {
		t.Fatal("activity completion missing")
	}
}

func TestServicePlanQueueLogsSessionSeedAndQueue(t *testing.T) {
	store := newTestStore(t)
	planner := stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root frontier"}}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 99, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if queue.Seed != 99 {
		t.Fatalf("queue seed = %d, want 99", queue.Seed)
	}
	recent, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		t.Fatalf("RecentQueue() error = %v", err)
	}
	if recent.ID != queue.ID {
		t.Fatalf("recent queue id = %q, want %q", recent.ID, queue.ID)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	if len(events) < 3 {
		t.Fatalf("events = %d, want learner_created, session_started, queue_planned", len(events))
	}
	if events[1].Type != EventSessionStarted {
		t.Fatalf("event[1] = %s, want %s", events[1].Type, EventSessionStarted)
	}
}

func TestMultipleChoiceEvaluationUsesCode(t *testing.T) {
	problem := Problem{Type: ProblemMultipleChoice, CorrectAnswer: "B"}
	correct := EvaluateMultipleChoice(problem, evaluatorTestCapability(), " b ")
	if !correct.Satisfactory || correct.Evaluator != "code" {
		t.Fatalf("correct evaluation = %+v, want satisfactory code result", correct)
	}
	wrong := EvaluateMultipleChoice(problem, evaluatorTestCapability(), "A")
	if wrong.Satisfactory {
		t.Fatalf("wrong evaluation = %+v, want unsatisfactory result", wrong)
	}
	if wrong.Hint != socraticRetryHint {
		t.Fatalf("wrong hint = %q, want Socratic retry questions", wrong.Hint)
	}
}

func TestSubmitAnswerLogsProblemAttempt(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	result, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		SessionID:        "session",
		NodeID:           "active-learning",
		KnowledgePointID: "active-learning-core",
		ProblemID:        "active-learning-core-mc1",
		Answer:           "B",
	})
	if err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	if !result.Satisfactory {
		t.Fatalf("SubmitAnswer() = %+v, want satisfactory", result)
	}
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	prefix := "problem:tmaw:tmaw@test:active-learning:active-learning-core:active-learning-core-mc1"
	if exposure := profile.ProblemExposure[prefix]; exposure.FirstAttemptAt.IsZero() {
		t.Fatalf("problem exposure = %+v, want a first-attempt timestamp", exposure)
	}
	if _, legacy := profile.Metadata[prefix+":attempts"]; legacy {
		t.Fatal("problem attempt was copied into unbounded learner metadata")
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	if events[len(events)-1].Type != EventProblemAnswered {
		t.Fatalf("last event = %s, want %s", events[len(events)-1].Type, EventProblemAnswered)
	}
}

func TestDeferredAnswerRecordsNotYetWithoutCallingWrittenEvaluator(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 29, MaxItems: 1,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem() error = %v", err)
	}
	var problemID ID
	for _, problem := range work.Node.KnowledgePoints[0].Problems {
		if problem.Type == ProblemWritten {
			problemID = problem.ID
			break
		}
	}
	if problemID == "" {
		t.Fatal("active queue did not expose a written problem for the deferral test")
	}
	result, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		SessionID:        queue.SessionID,
		QueueID:          queue.ID,
		NodeID:           "active-learning",
		KnowledgePointID: "active-learning-core",
		ProblemID:        problemID,
		Deferred:         true,
	})
	if err != nil {
		t.Fatalf("SubmitAnswer(deferred) error = %v", err)
	}
	if !result.Deferred || result.Satisfactory || result.Evaluator != "learner-deferred" || result.Hint != "" {
		t.Fatalf("SubmitAnswer(deferred) = %+v, want an explicit not-yet result", result)
	}
	if len(result.Criteria) == 0 || result.Criteria[0].Outcome != EvidenceUnsatisfactory {
		t.Fatalf("deferred criteria = %+v, want auditable unsatisfactory evidence", result.Criteria)
	}
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	prefix := "problem:tmaw:tmaw@test:active-learning:active-learning-core:" + string(problemID)
	if exposure := profile.ProblemExposure[prefix]; exposure.FirstAttemptAt.IsZero() {
		t.Fatalf("deferred problem exposure = %+v, want a first-attempt timestamp", exposure)
	}
	if _, legacy := profile.Metadata[prefix+":attempts"]; legacy {
		t.Fatal("deferred attempt was copied into unbounded learner metadata")
	}
	stats, err := store.ProblemAttemptStats("learner", "tmaw", queue.SessionID, queue.ID, "active-learning")
	if err != nil {
		t.Fatalf("ProblemAttemptStats() error = %v", err)
	}
	if stats.Attempts != 1 || stats.CompletedProblems != 0 {
		t.Fatalf("deferred attempt stats = %+v, want one attempt and no false completion", stats)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	last := events[len(events)-1]
	if last.Type != EventProblemAnswered || last.Payload["deferred"] != true {
		t.Fatalf("deferred event = %+v, want problem_answered with deferred=true", last)
	}
}

func TestNextWorkItemSanitizesProblemAnswers(t *testing.T) {
	store := newTestStore(t)
	planner := stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root frontier"}}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	if _, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 7, MaxItems: 1}); err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem() error = %v", err)
	}
	for _, kp := range work.Node.KnowledgePoints {
		for _, problem := range kp.Problems {
			if problem.CorrectAnswer != "" {
				t.Fatalf("problem %s leaked correct answer %q", problem.ID, problem.CorrectAnswer)
			}
			if problem.SampleAnswer != "" {
				t.Fatalf("problem %s leaked sample answer %q", problem.ID, problem.SampleAnswer)
			}
		}
	}
}

func TestWorkProgressIsReplayedIntoNextWorkItem(t *testing.T) {
	store := newTestStore(t)
	planner := stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root frontier"}}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 11, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if err := service.RecordWorkProgress(WorkProgressUpdate{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   queue.SessionID,
		QueueID:     queue.ID,
		NodeID:      "active-learning",
		ScreenIndex: 2,
	}); err != nil {
		t.Fatalf("RecordWorkProgress() error = %v", err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem() error = %v", err)
	}
	if work.Position.ScreenIndex != 2 {
		t.Fatalf("screen index = %d, want 2", work.Position.ScreenIndex)
	}
	if work.Position.QueueID != queue.ID || work.Position.NodeID != "active-learning" {
		t.Fatalf("position = %+v, want queue %s node active-learning", work.Position, queue.ID)
	}
}

func TestCompletedProblemIsReplayedIntoNextWorkItem(t *testing.T) {
	store := newTestStore(t)
	planner := stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root frontier"}}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 13, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	result, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		SessionID:        queue.SessionID,
		QueueID:          queue.ID,
		NodeID:           "active-learning",
		KnowledgePointID: "active-learning-core",
		ProblemID:        "active-learning-core-mc1",
		Answer:           "B",
	})
	if err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	if !result.Satisfactory {
		t.Fatalf("SubmitAnswer() = %+v, want satisfactory", result)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem() error = %v", err)
	}
	if !hasCompletedProblem(work.Position.CompletedProblems, "active-learning-core", "active-learning-core-mc1") {
		t.Fatalf("completed problems = %+v, want active-learning-core-mc1", work.Position.CompletedProblems)
	}
}

func TestCompletedProblemsAreQueueScoped(t *testing.T) {
	profile := NewLearnerProfile("learner")
	profile.Metadata[servedContentMetadataKey("tmaw", "queue", "active-learning", "node")] = "do not include this served-content fingerprint"
	setCompletedProblem(&profile, "tmaw", "queue-a", "active-learning", "active-learning-core", "active-learning-core-mc1")
	oldQueuePosition := workPositionFrom(profile, "tmaw", "queue-a", "active-learning")
	if !hasCompletedProblem(oldQueuePosition.CompletedProblems, "active-learning-core", "active-learning-core-mc1") {
		t.Fatalf("completed problems for old queue = %+v, want active-learning-core-mc1", oldQueuePosition.CompletedProblems)
	}
	newQueuePosition := workPositionFrom(profile, "tmaw", "queue-b", "active-learning")
	if len(newQueuePosition.CompletedProblems) != 0 {
		t.Fatalf("completed problems for new queue = %+v, want none", newQueuePosition.CompletedProblems)
	}
}

func TestFinishClearsWorkProgressAndExhaustsQueue(t *testing.T) {
	store := newTestStore(t)
	planner := stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning", Reason: "root frontier"}}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 12, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if err := service.RecordWorkProgress(WorkProgressUpdate{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   queue.SessionID,
		QueueID:     queue.ID,
		NodeID:      "active-learning",
		ScreenIndex: 1,
	}); err != nil {
		t.Fatalf("RecordWorkProgress() error = %v", err)
	}
	profile, err := service.FinishQueueItem("learner", "tmaw", queue.SessionID, queue.Items[0], 1, 1)
	if err != nil {
		t.Fatalf("FinishQueueItem() error = %v", err)
	}
	if got := stringFromAny(profile.Metadata["work:tmaw:node_id"]); got != "" {
		t.Fatalf("work progress node_id = %q, want cleared", got)
	}
	needed, err := service.QueueNeedsGeneration("learner", "tmaw")
	if err != nil {
		t.Fatalf("QueueNeedsGeneration() error = %v", err)
	}
	if !needed {
		t.Fatal("QueueNeedsGeneration() = false, want true after only queue item is complete")
	}
}

func TestAskTutorLogsQuestion(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{answer: "Use the lesson's example and try a smaller case."}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	answer, err := service.AskTutor(context.Background(), TutorQuestion{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   "session",
		NodeID:      "active-learning",
		ScreenIndex: 0,
		Question:    "What does active mean here?",
	})
	if err != nil {
		t.Fatalf("AskTutor() error = %v", err)
	}
	if answer.Answer != tutor.answer {
		t.Fatalf("answer = %q, want %q", answer.Answer, tutor.answer)
	}
	if tutor.last.Question.Question != "What does active mean here?" {
		t.Fatalf("tutor request question = %q", tutor.last.Question.Question)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	if events[len(events)-1].Type != EventTutorAsked {
		t.Fatalf("last event = %s, want %s", events[len(events)-1].Type, EventTutorAsked)
	}
}

func TestAskTutorRejectsProblemScreen(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{answer: "should not be called"}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	_, err := service.AskTutor(context.Background(), TutorQuestion{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   "session",
		NodeID:      "active-learning",
		ScreenIndex: 2,
		Question:    "Which choice should I pick?",
	})
	if err == nil {
		t.Fatal("AskTutor() error = nil, want problem-screen rejection")
	}
	if !strings.Contains(err.Error(), "lesson screens") {
		t.Fatalf("AskTutor() error = %q, want lesson screen rejection", err)
	}
	if tutor.calls != 0 {
		t.Fatalf("stub tutor calls = %d, want 0", tutor.calls)
	}
}

func TestAskTutorRequiresNode(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{answer: "should not be called"}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	_, err := service.AskTutor(context.Background(), TutorQuestion{
		LearnerID: "learner",
		CourseID:  "tmaw",
		Question:  "What should I study?",
	})
	if err == nil {
		t.Fatal("AskTutor() error = nil, want node_id requirement")
	}
	if !strings.Contains(err.Error(), "node_id is required") {
		t.Fatalf("AskTutor() error = %q, want node_id requirement", err)
	}
	if tutor.calls != 0 {
		t.Fatalf("stub tutor calls = %d, want 0", tutor.calls)
	}
}

func TestAskTutorUsesStoredProblemScreen(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{answer: "should not be called"}
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 31, MaxItems: 1,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if err := service.RecordWorkProgress(WorkProgressUpdate{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   queue.SessionID,
		QueueID:     queue.ID,
		NodeID:      "active-learning",
		ScreenIndex: 2,
	}); err != nil {
		t.Fatalf("RecordWorkProgress() error = %v", err)
	}
	_, err = service.AskTutor(context.Background(), TutorQuestion{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   queue.SessionID,
		QueueID:     queue.ID,
		NodeID:      "active-learning",
		ScreenIndex: 0,
		Question:    "Please answer the problem.",
	})
	if err == nil {
		t.Fatal("AskTutor() error = nil, want stored problem-screen rejection")
	}
	if !strings.Contains(err.Error(), "lesson screens") {
		t.Fatalf("AskTutor() error = %q, want lesson screen rejection", err)
	}
	if tutor.calls != 0 {
		t.Fatalf("stub tutor calls = %d, want 0", tutor.calls)
	}
}

func TestAskTutorAllowsExampleScreen(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{answer: "The example applies the lesson idea to retrieval."}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	answer, err := service.AskTutor(context.Background(), TutorQuestion{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		NodeID:      "active-learning",
		ScreenIndex: 1,
		Question:    "How does this example use retrieval?",
		Conversation: []TutorConversationTurn{
			{Role: "learner", Content: "I understand the definition."},
		},
	})
	if err != nil {
		t.Fatalf("AskTutor() error = %v", err)
	}
	if answer.Answer != tutor.answer || tutor.calls != 1 {
		t.Fatalf("AskTutor() = %+v calls=%d, want example answer and one call", answer, tutor.calls)
	}
	if tutor.last.LessonPage.Kind != "example" || tutor.last.LessonPage.ScreenIndex != 1 ||
		tutor.last.LessonPage.KnowledgePointID != "active-learning-core" ||
		tutor.last.LessonPage.Content != "After reading a short explanation of retrieval practice, a learner closes the reference and explains the idea in their own words." {
		t.Fatalf("lesson page = %+v, want the exact active-learning example screen", tutor.last.LessonPage)
	}
	if len(tutor.last.Question.Conversation) != 1 {
		t.Fatalf("conversation = %+v, want the current tutor thread", tutor.last.Question.Conversation)
	}
}

func TestAskGeneralTutorUsesCourseCatalogAndLogsQuestion(t *testing.T) {
	store := newTestStore(t)
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	course.Nodes[0].KnowledgePoints[0].Exposition = strings.Repeat("unneeded lesson detail ", 60_000)
	if err := store.SaveCourse(course); err != nil {
		t.Fatalf("SaveCourse() error = %v", err)
	}
	tutor := &stubTutor{answer: "Start with one of the two frontier lessons."}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	answer, err := service.AskGeneralTutor(context.Background(), TutorQuestion{
		LearnerID: "learner",
		Question:  strings.Repeat("Where should I begin, and how do the courses fit together? ", 200),
	})
	if err != nil {
		t.Fatalf("AskGeneralTutor() error = %v", err)
	}
	if answer.Answer != tutor.answer {
		t.Fatalf("answer = %q, want %q", answer.Answer, tutor.answer)
	}
	if len(tutor.last.Courses) == 0 || tutor.last.Course.ID != "" || tutor.last.Node.ID != "" {
		t.Fatalf("general tutor request = %+v, want catalog without lesson context", tutor.last)
	}
	for _, course := range tutor.last.Courses {
		if len(course.MediaAssets) != 0 || len(course.CapabilityEdges) != 0 {
			t.Fatalf("general tutor course %q contains non-catalog graph detail", course.ID)
		}
		for _, node := range course.Nodes {
			if len(node.KnowledgePoints) != 0 {
				t.Fatalf("general tutor node %q contains lesson content", node.ID)
			}
		}
	}
	prompt, err := BuildTutorPrompt(tutor.last)
	if err != nil {
		t.Fatalf("BuildTutorPrompt() error = %v", err)
	}
	if len(prompt) >= 1<<20 {
		t.Fatalf("general tutor prompt bytes = %d, want below codex app-server's 1 MiB input limit", len(prompt))
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	last := events[len(events)-1]
	if last.Type != EventTutorAsked || last.CourseID != "" || last.NodeID != "" {
		t.Fatalf("last event = %+v, want general tutor event", last)
	}
}

func TestGeneralTutorCanSetAndReviseAnExplicitlyRequestedGoal(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{
		answer: "I set that as your course goal.",
		goalDecision: &TutorGoalDecision{
			Intent: TutorGoalIntentSave, Evidence: "lets make that a goal",
			Action: TutorGoalAction{Operation: "upsert", Title: "Explain active learning clearly", CourseIDs: []ID{"tmaw"}, Priority: 3},
		},
	}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	answer, err := service.AskGeneralTutor(context.Background(), TutorQuestion{
		LearnerID: "learner", GoalCourseID: "tmaw",
		Conversation: []TutorConversationTurn{
			{Role: "learner", Content: "I want to use this material in my teaching."},
			{Role: "tutor", Content: "A concrete goal would be to explain active learning clearly."},
		},
		Question: "ok nice, lets make that a goal",
	})
	if err != nil {
		t.Fatalf("AskGeneralTutor() error = %v", err)
	}
	if answer.LearningContract == nil || len(answer.LearningContract.Goals) != 1 {
		t.Fatalf("answer contract = %+v, want one tutor-set goal", answer.LearningContract)
	}
	goal := answer.LearningContract.Goals[0]
	if goal.Title != "Explain active learning clearly" || !containsID(goal.CourseIDs, "tmaw") {
		t.Fatalf("goal = %+v, want course-scoped tutor goal", goal)
	}
	if len(tutor.last.Question.Conversation) != 2 || tutor.last.Question.GoalCourseID != "tmaw" {
		t.Fatalf("tutor context = %+v, want conversation and enrollment course", tutor.last.Question)
	}
	if answer.Answer != "Done — I saved your learning goal: Explain active learning clearly" {
		t.Fatalf("answer = %q, want an unambiguous save confirmation", answer.Answer)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	var logged TutorAskedPayload
	if err := decodePayload(events[len(events)-1].Payload, &logged); err != nil {
		t.Fatalf("decode tutor event error = %v", err)
	}
	if logged.GoalIntent != "save" || logged.GoalEvidence != "lets make that a goal" || logged.GoalOperation != "upsert" || !logged.GoalApplied {
		t.Fatalf("logged goal decision = %+v", logged)
	}

	tutor.answer = "Yes — I set it."
	tutor.goalDecision = &TutorGoalDecision{
		Intent: TutorGoalIntentStatus,
		Action: TutorGoalAction{Operation: "none", Priority: 3},
	}
	status, err := service.AskGeneralTutor(context.Background(), TutorQuestion{
		LearnerID: "learner", GoalCourseID: "tmaw",
		Conversation: []TutorConversationTurn{
			{Role: "tutor", Content: "A concrete goal would be to explain active learning clearly."},
			{Role: "learner", Content: "ok nice, lets make that a goal"},
			{Role: "tutor", Content: answer.Answer},
		},
		Question: "ok did you set it",
	})
	if err != nil {
		t.Fatalf("AskGeneralTutor() status error = %v", err)
	}
	if status.LearningContract != nil || status.Answer != "Yes — it’s saved. Your learning goal for this course is: Explain active learning clearly" {
		t.Fatalf("status answer = %+v, want authoritative saved-goal confirmation", status)
	}
	if tutor.calls != 2 {
		t.Fatalf("tutor calls = %d, want the model to classify both learner turns", tutor.calls)
	}

	tutor.goalDecision = &TutorGoalDecision{
		Intent: TutorGoalIntentRevise, Evidence: "Revise my learning goal",
		Action: TutorGoalAction{
			Operation: "upsert", GoalID: goal.ID, Title: "Teach active learning with concrete examples", CourseIDs: []ID{"tmaw"}, Priority: 4,
		},
	}
	revised, err := service.AskGeneralTutor(context.Background(), TutorQuestion{
		LearnerID: "learner", Question: "Revise my learning goal to focus on teaching with examples.",
	})
	if err != nil {
		t.Fatalf("AskGeneralTutor() revision error = %v", err)
	}
	if revised.LearningContract == nil || len(revised.LearningContract.Goals) != 1 || revised.LearningContract.Goals[0].Title != "Teach active learning with concrete examples" {
		t.Fatalf("revised contract = %+v, want one updated goal", revised.LearningContract)
	}
}

func TestGeneralTutorIgnoresUnrequestedGoalMutation(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{
		answer: "Here is how the course is organized.",
		goalDecision: &TutorGoalDecision{
			Intent: TutorGoalIntentDiscuss,
			Action: TutorGoalAction{Operation: "upsert", Title: "An unsolicited goal", CourseIDs: []ID{"tmaw"}, Priority: 3},
		},
	}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	answer, err := service.AskGeneralTutor(context.Background(), TutorQuestion{
		LearnerID: "learner", Question: "How is this course organized?",
	})
	if err != nil {
		t.Fatalf("AskGeneralTutor() error = %v", err)
	}
	if answer.LearningContract != nil {
		t.Fatalf("answer contract = %+v, want no unsolicited update", answer.LearningContract)
	}
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	if len(profile.LearningContract.Goals) != 0 {
		t.Fatalf("learner goals = %+v, want no unsolicited mutation", profile.LearningContract.Goals)
	}
}

func TestGeneralTutorRejectsMutationWithoutLatestTurnEvidence(t *testing.T) {
	store := newTestStore(t)
	tutor := &stubTutor{
		answer: "I saved it.",
		goalDecision: &TutorGoalDecision{
			Intent: TutorGoalIntentSave, Evidence: "please save this goal",
			Action: TutorGoalAction{
				Operation: "upsert", Title: "Explain active learning clearly", CourseIDs: []ID{"tmaw"}, Priority: 3,
			},
		},
	}
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	answer, err := service.AskGeneralTutor(context.Background(), TutorQuestion{
		LearnerID: "learner", GoalCourseID: "tmaw", Question: "ok nice, lets make that a goal",
	})
	if err != nil {
		t.Fatalf("AskGeneralTutor() error = %v", err)
	}
	if answer.LearningContract != nil || !strings.Contains(answer.Answer, "Nothing was changed") {
		t.Fatalf("answer = %+v, want rejected unsupported mutation", answer)
	}
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	if len(profile.LearningContract.Goals) != 0 {
		t.Fatalf("learner goals = %+v, want no mutation", profile.LearningContract.Goals)
	}
}

func TestGeneralTutorAnswersGoalStatusFromStoredContract(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	tutor := &stubTutor{
		answer: "I’ve set your goal now.",
		goalDecision: &TutorGoalDecision{
			Intent: TutorGoalIntentStatus,
			Action: TutorGoalAction{Operation: "upsert", Title: "Explain active learning clearly", CourseIDs: []ID{"tmaw"}, Priority: 3},
		},
	}
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}

	answer, err := service.AskGeneralTutor(context.Background(), TutorQuestion{
		LearnerID: "learner", GoalCourseID: "tmaw", Question: "Did you set the goal?",
	})
	if err != nil {
		t.Fatalf("AskGeneralTutor() error = %v", err)
	}
	if answer.LearningContract != nil || answer.Answer != "No — it isn’t saved yet. I don’t see a learning goal for this course." {
		t.Fatalf("answer = %+v, want an authoritative not-saved confirmation", answer)
	}
	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	if len(profile.LearningContract.Goals) != 0 {
		t.Fatalf("learner goals = %+v, want no mutation", profile.LearningContract.Goals)
	}
	if tutor.calls != 1 {
		t.Fatalf("tutor calls = %d, want the model to classify the status request", tutor.calls)
	}
}

func TestTutorGoalMutationDecisionRequiresEvidenceAndAConsistentAction(t *testing.T) {
	tests := []struct {
		name     string
		question string
		decision TutorGoalDecision
		wantErr  bool
	}{
		{
			name: "natural save", question: "ok nice, lets make that a goal",
			decision: TutorGoalDecision{
				Intent: TutorGoalIntentSave, Evidence: "lets make that a goal",
				Action: TutorGoalAction{Operation: "upsert"},
			},
		},
		{
			name: "case insensitive quote", question: "Please REMOVE that goal.",
			decision: TutorGoalDecision{
				Intent: TutorGoalIntentRemove, Evidence: "remove that goal",
				Action: TutorGoalAction{Operation: "remove"},
			},
		},
		{
			name: "missing evidence", question: "save it",
			decision: TutorGoalDecision{Intent: TutorGoalIntentSave, Action: TutorGoalAction{Operation: "upsert"}},
			wantErr:  true,
		},
		{
			name: "paraphrased evidence", question: "ok nice, lets make that a goal",
			decision: TutorGoalDecision{
				Intent: TutorGoalIntentSave, Evidence: "please save this goal",
				Action: TutorGoalAction{Operation: "upsert"},
			},
			wantErr: true,
		},
		{
			name: "save with remove action", question: "save this goal",
			decision: TutorGoalDecision{
				Intent: TutorGoalIntentSave, Evidence: "save this goal",
				Action: TutorGoalAction{Operation: "remove"},
			},
			wantErr: true,
		},
		{
			name: "status is not a mutation", question: "did you save it",
			decision: TutorGoalDecision{
				Intent: TutorGoalIntentStatus, Evidence: "did you save it",
				Action: TutorGoalAction{Operation: "upsert"},
			},
			wantErr: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateTutorGoalMutationDecision(test.question, test.decision)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateTutorGoalMutationDecision() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestGeneralTutorPromptDelegatesNaturalGoalIntentAndCarriesSavedState(t *testing.T) {
	profile := NewLearnerProfile("learner")
	profile.LearningContract.Goals = []LearningGoal{{
		ID: "goal-existing", Title: "Explain active learning", CourseIDs: []ID{"tmaw"}, Priority: 3,
	}}
	prompt, err := BuildTutorPrompt(TutorRequest{
		Courses: []Course{MathAcademyWayCourse()}, Learner: profile,
		Question: TutorQuestion{
			Question: "ok nice, lets make that a goal",
			Conversation: []TutorConversationTurn{
				{Role: "tutor", Content: "I suggest a concrete learning goal."},
			},
		},
	})
	if err != nil {
		t.Fatalf("BuildTutorPrompt() error = %v", err)
	}
	for _, required := range []string{`"current_goals"`, `"title": "Explain active learning"`, `“ok nice, lets make that a goal”`, `“Did you set it?” is "status"`} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("general tutor prompt omitted %s", required)
		}
	}
	for _, forbidden := range []string{"goal_edit_authorized", "goal_status_requested"} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("general tutor prompt retained hand-written intent gate %q", forbidden)
		}
	}
}

func TestTutorPromptOmitsProblems(t *testing.T) {
	course := MathAcademyWayCourse()
	prompt, err := BuildTutorPrompt(TutorRequest{
		Course:   course,
		Node:     course.Nodes[0],
		Learner:  NewLearnerProfile("learner"),
		Question: TutorQuestion{NodeID: "active-learning", ScreenIndex: 0, Question: "What does active mean here?"},
	})
	if err != nil {
		t.Fatalf("BuildTutorPrompt() error = %v", err)
	}
	for _, forbidden := range []string{"\"problems\"", "\"questions\"", "Which activity best demonstrates active learning?", "\"correct_answer\"", "\"sample_answer\""} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("tutor prompt should omit assessment content, found %q", forbidden)
		}
	}
}

func TestGeneralTutorPromptOmitsAssessmentContent(t *testing.T) {
	prompt, err := BuildTutorPrompt(TutorRequest{
		Courses:  []Course{MathAcademyWayCourse()},
		Learner:  NewLearnerProfile("learner"),
		Question: TutorQuestion{Question: "Where should I begin?"},
	})
	if err != nil {
		t.Fatalf("BuildTutorPrompt() error = %v", err)
	}
	if !strings.Contains(prompt, "course catalog") {
		t.Fatal("general tutor prompt should identify the course catalog scope")
	}
	for _, forbidden := range []string{"\"problems\"", "\"questions\"", "Which activity best demonstrates active learning?", "\"correct_answer\"", "\"sample_answer\""} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("general tutor prompt should omit assessment content, found %q", forbidden)
		}
	}
}

func TestTutorContextIsLazyAndFullProfileRemainsAvailable(t *testing.T) {
	profile := NewLearnerProfile("learner")
	profile.Constraints = []string{"state-only constraint"}
	profile.Metadata["served_content\x00node"] = "full-state-only sentinel"
	profile.Queues["tmaw"] = LessonQueue{
		ID: "queue", CourseID: "tmaw",
		AgentTrace: AgentTrace{Prompt: "full-state-only prior prompt", Raw: "full-state-only prior result"},
	}
	course := MathAcademyWayCourse()
	course.Nodes[1].KnowledgePoints[0].Exposition = "other-node content only available on demand"
	requests := []TutorRequest{
		{
			Course: course, Node: course.Nodes[0], Learner: profile,
			Question: TutorQuestion{NodeID: course.Nodes[0].ID, Question: "What does this mean?"},
		},
		{
			Courses: []Course{course}, Learner: profile,
			Question: TutorQuestion{Question: "How am I doing?"},
		},
	}
	for _, request := range requests {
		prompt, err := BuildTutorPrompt(request)
		if err != nil {
			t.Fatalf("BuildTutorPrompt() error = %v", err)
		}
		for _, required := range []string{`"access": "on_demand"`, `"tool": "inspect_learning_context"`} {
			if !strings.Contains(prompt, required) {
				t.Fatalf("tutor prompt omitted learner-state reference %s", required)
			}
		}
		for _, fullStateOnly := range []string{"state-only constraint", "full-state-only sentinel", "full-state-only prior prompt", "full-state-only prior result", `"capability_state"`, "other-node content only available on demand"} {
			if strings.Contains(prompt, fullStateOnly) {
				t.Fatalf("tutor prompt eagerly embedded learner state %q", fullStateOnly)
			}
		}
	}

	tool := tutorContextDynamicTool(TutorRequest{Course: course, Learner: profile})
	if tool.Name != TutorContextToolName {
		t.Fatalf("context tool name = %q, want %q", tool.Name, TutorContextToolName)
	}
	stateJSON, err := tool.Handler(context.Background(), json.RawMessage(`{"view":"profile","profile_section":"full"}`))
	if err != nil {
		t.Fatalf("context tool error = %v", err)
	}
	var response struct {
		Data LearnerProfile `json:"data"`
	}
	if err := json.Unmarshal([]byte(stateJSON), &response); err != nil {
		t.Fatalf("context tool returned invalid JSON: %v", err)
	}
	gotJSON, err := json.Marshal(response.Data)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("context tool profile = %s, want complete snapshot %s", gotJSON, wantJSON)
	}
}

func TestLearnerForPlannerStripsRecursiveTrace(t *testing.T) {
	profile := NewLearnerProfile("learner")
	profile.Queues["tmaw"] = LessonQueue{
		ID:       "queue",
		CourseID: "tmaw",
		AgentTrace: AgentTrace{
			Provider: "codex-app-server",
			Prompt:   "do not include this previous prompt",
			Raw:      "do not include this previous raw response",
		},
	}
	req := PlanRequest{
		Course:          MathAcademyWayCourse(),
		Learner:         LearnerForPlanner(profile),
		SessionID:       "session",
		Seed:            1,
		Frontier:        []ID{"active-learning"},
		DueCapabilities: []CapabilityRef{},
		MaxItems:        1,
		TutorRules:      DefaultTutorRules(),
		RequestedAt:     time.Now(),
	}
	prompt, err := BuildPlannerPrompt(req)
	if err != nil {
		t.Fatalf("BuildPlannerPrompt() error = %v", err)
	}
	for _, forbidden := range []string{"do not include this previous prompt", "do not include this previous raw response", "do not include this served-content fingerprint"} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("planner prompt includes recursive trace %q", forbidden)
		}
	}
}

func TestPlannerPromptUsesSlimCourseContext(t *testing.T) {
	req := PlanRequest{
		Course:          MathAcademyWayCourse(),
		Learner:         NewLearnerProfile("learner"),
		SessionID:       "session",
		Seed:            1,
		Frontier:        []ID{"active-learning"},
		DueCapabilities: []CapabilityRef{},
		MaxItems:        1,
		TutorRules:      DefaultTutorRules(),
		RequestedAt:     time.Now(),
	}
	prompt, err := BuildPlannerPrompt(req)
	if err != nil {
		t.Fatalf("BuildPlannerPrompt() error = %v", err)
	}
	if !strings.Contains(prompt, "Learning must require the learner") {
		t.Fatal("planner prompt should include lesson summaries")
	}
	for _, forbidden := range []string{"Passive fluency can feel productive", "Why can following along"} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("planner prompt should omit full lesson content, found %q", forbidden)
		}
	}
}

func TestPlannerContractKeepsDueCapabilityIdentity(t *testing.T) {
	course := MathAcademyWayCourse()
	reference := course.Capabilities[0].Ref
	req := PlanRequest{
		Course: course, Learner: NewLearnerProfile("learner"), SessionID: "session", Seed: 1,
		Frontier: []ID{"active-learning"}, DueCapabilities: []CapabilityRef{reference},
		MaxItems: 1, TutorRules: DefaultTutorRules(), RequestedAt: time.Now(),
	}
	prompt, err := BuildPlannerPrompt(req)
	if err != nil {
		t.Fatalf("BuildPlannerPrompt() error = %v", err)
	}
	for _, required := range []string{"\"due_capabilities\"", "\"course_id\"", "\"release_id\"", "\"capability_id\""} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("planner prompt omitted %s", required)
		}
	}
	if strings.Contains(prompt, "\"due_reviews\"") {
		t.Fatal("planner prompt collapsed due capabilities into legacy due_reviews")
	}
	raw := `{"items":[{"type":"review","node_id":"active-learning","reason":"retrieve","review_of":[{"course_id":"` +
		string(reference.CourseID) + `","release_id":"` + string(reference.ReleaseID) + `","capability_id":"` +
		string(reference.CapabilityID) + `"}]}],"rationale":"due"}`
	items, err := parsePlannerItems(raw)
	if err != nil {
		t.Fatalf("parsePlannerItems() error = %v", err)
	}
	if len(items) != 1 || len(items[0].ReviewOf) != 1 || items[0].ReviewOf[0] != reference {
		t.Fatalf("parsed review targets = %+v, want %+v", items, reference)
	}
	schemaJSON, err := json.Marshal(plannerOutputSchema(1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(schemaJSON), "capability_id") {
		t.Fatal("planner output schema does not require qualified capability references")
	}
	if strings.Contains(string(schemaJSON), `"remedy"`) {
		t.Fatal("planner output schema lets the model invent deterministic remediation work")
	}
}

func TestPlannerContextKeepsPlacementSeparateFromCapabilityState(t *testing.T) {
	course := MathAcademyWayCourse()
	reference := course.Capabilities[0].Ref
	profile := NewLearnerProfile("learner")
	profile.PlacementHypotheses[reference.QualifiedID()] = PlacementHypothesis{
		Capability: reference, RollupNode: course.Capabilities[0].RollupNode,
		SourceNode: course.Capabilities[0].RollupNode, Basis: PlacementDiagnosticDirect,
		Confidence: 0.8, GrantedAt: time.Now(), ConfirmBy: time.Now().Add(24 * time.Hour),
	}
	prompt, err := BuildPlannerPrompt(PlanRequest{
		Course: course, Learner: profile, SessionID: "session", Seed: 1,
		Frontier: []ID{"active-learning"}, MaxItems: 1, TutorRules: DefaultTutorRules(), RequestedAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{`"capability_state": {}`, `"placement_hypotheses"`, `"diagnostic_direct"`} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("planner prompt omitted separate placement state %s", required)
		}
	}
}

type stubPlanner struct {
	items []QueueItem
}

func (p stubPlanner) PlanQueue(_ context.Context, req PlanRequest) (LessonQueue, error) {
	return LessonQueue{
		ID:        "queue_stub",
		CourseID:  req.Course.ID,
		SessionID: req.SessionID,
		Seed:      req.Seed,
		CreatedAt: req.RequestedAt,
		Items:     p.items,
		AgentTrace: AgentTrace{
			Provider: "test-stub",
			At:       req.RequestedAt,
		},
	}, nil
}

type stubTutor struct {
	answer       string
	goalDecision *TutorGoalDecision
	last         TutorRequest
	calls        int
}

func (t *stubTutor) AskTutor(_ context.Context, req TutorRequest) (TutorAnswer, error) {
	t.calls++
	t.last = req
	return TutorAnswer{Answer: t.answer, Tutor: "test-stub", GoalDecision: t.goalDecision}, nil
}

func containsID(ids []ID, target ID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

func hasCompletedProblem(completed []CompletedProblem, kpID, problemID ID) bool {
	for _, problem := range completed {
		if problem.KnowledgePointID == kpID && problem.ProblemID == problemID {
			return true
		}
	}
	return false
}
