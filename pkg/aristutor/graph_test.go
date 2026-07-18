package aristutor

import (
	"context"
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
	learner.Mastery["active-learning"] = MasteryRecord{IsMastered: true, UpdatedAt: time.Now()}
	next := graph.KnowledgeFrontier(learner)
	if !containsID(next, "spaced-repetition") {
		t.Fatalf("frontier after active-learning = %v, want spaced-repetition", next)
	}
}

func TestReplaySchedulesReviewsAndImplicitCredit(t *testing.T) {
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
	if !learner.Mastery["testing-effect"].IsMastered {
		t.Fatal("testing-effect should be mastered after successful completion")
	}
	if learner.Reviews["testing-effect"].DueAt.IsZero() {
		t.Fatal("completion should schedule an explicit future review")
	}
	if learner.Reviews["active-learning"].ImplicitReps == 0 {
		t.Fatal("testing-effect should give implicit review credit to active-learning")
	}
}

func TestRepeatedFailureSchedulesKeyPrerequisiteRemediation(t *testing.T) {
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
	for _, id := range []ID{"knowledge-frontier", "repetition-compression", "non-interference"} {
		review := learner.Reviews[id]
		if review.NodeID == "" || review.DueAt.IsZero() {
			t.Fatalf("expected remedial review for %s, got %+v", id, review)
		}
	}
}

func TestFailedLessonDoesNotCreateSpacedReviewForUnmasteredNode(t *testing.T) {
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
	if learner.Mastery["direct-instruction"].IsMastered {
		t.Fatal("low-score completion should not mark mastery")
	}
	if _, ok := learner.Reviews["direct-instruction"]; ok {
		t.Fatal("unmastered failed lesson should not be scheduled as spaced review")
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
	correct := EvaluateMultipleChoice(problem, " b ")
	if !correct.Satisfactory || correct.Evaluator != "code" {
		t.Fatalf("correct evaluation = %+v, want satisfactory code result", correct)
	}
	wrong := EvaluateMultipleChoice(problem, "A")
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
	prefix := "problem:active-learning:active-learning-core:active-learning-core-mc1"
	if got := intFromAny(profile.Metadata[prefix+":attempts"]); got != 1 {
		t.Fatalf("attempts metadata = %d, want 1", got)
	}
	if got := profile.Metadata[prefix+":last_satisfactory"]; got != true {
		t.Fatalf("last_satisfactory metadata = %#v, want true", got)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatalf("EventsForLearner() error = %v", err)
	}
	if events[len(events)-1].Type != EventProblemAnswered {
		t.Fatalf("last event = %s, want %s", events[len(events)-1].Type, EventProblemAnswered)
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
	service := NewService(store, stubPlanner{})
	service.Tutor = tutor
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	if err := service.RecordWorkProgress(WorkProgressUpdate{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   "session",
		QueueID:     "queue",
		NodeID:      "active-learning",
		ScreenIndex: 2,
	}); err != nil {
		t.Fatalf("RecordWorkProgress() error = %v", err)
	}
	_, err := service.AskTutor(context.Background(), TutorQuestion{
		LearnerID:   "learner",
		CourseID:    "tmaw",
		SessionID:   "session",
		QueueID:     "queue",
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
	})
	if err != nil {
		t.Fatalf("AskTutor() error = %v", err)
	}
	if answer.Answer != tutor.answer || tutor.calls != 1 {
		t.Fatalf("AskTutor() = %+v calls=%d, want example answer and one call", answer, tutor.calls)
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
		if len(course.MediaAssets) != 0 || len(course.Edges) != 0 || len(course.InterCourseEdges) != 0 {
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
		Course:      MathAcademyWayCourse(),
		Learner:     LearnerForPlanner(profile),
		SessionID:   "session",
		Seed:        1,
		Frontier:    []ID{"active-learning"},
		DueReviews:  []ID{},
		MaxItems:    1,
		TutorRules:  DefaultTutorRules(),
		RequestedAt: time.Now(),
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
		Course:      MathAcademyWayCourse(),
		Learner:     NewLearnerProfile("learner"),
		SessionID:   "session",
		Seed:        1,
		Frontier:    []ID{"active-learning"},
		DueReviews:  []ID{},
		MaxItems:    1,
		TutorRules:  DefaultTutorRules(),
		RequestedAt: time.Now(),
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
	answer string
	last   TutorRequest
	calls  int
}

func (t *stubTutor) AskTutor(_ context.Context, req TutorRequest) (TutorAnswer, error) {
	t.calls++
	t.last = req
	return TutorAnswer{Answer: t.answer, Tutor: "test-stub"}, nil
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
