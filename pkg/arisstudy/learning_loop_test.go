package arisstudy

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestQueueItemProblemBanksKeepReviewCasesFresh(t *testing.T) {
	node := LessonNode{
		ID: "topic",
		KnowledgePoints: []KnowledgePoint{
			{
				ID: "topic-core",
				Problems: []Problem{
					{ID: "learn-one", ReservedForReview: testProblemReservation(false)},
					{ID: "learn-two", ReservedForReview: testProblemReservation(false)},
					{ID: "learn-three", ReservedForReview: testProblemReservation(false)},
					{ID: "learn-four", ReservedForReview: testProblemReservation(false)},
					{ID: "review-one", ReservedForReview: testProblemReservation(true)},
					{ID: "review-two", ReservedForReview: testProblemReservation(true)},
					{ID: "review-three", ReservedForReview: testProblemReservation(true)},
				},
			},
		},
	}

	problemIDs := func(projected LessonNode) []ID {
		var ids []ID
		for _, knowledgePoint := range projected.KnowledgePoints {
			for _, problem := range knowledgePoint.Problems {
				ids = append(ids, problem.ID)
			}
		}
		return ids
	}

	if got := problemIDs(problemsForQueueItem(node, QueueItem{Type: QueueLesson})); !equalIDs(got, []ID{"learn-one", "learn-two", "learn-three"}) {
		t.Fatalf("lesson problems = %v, want three-problem acquisition cap", got)
	}
	for _, itemType := range []QueueItemType{QueueReview, QueueRemedy, QueueRetest} {
		got := problemIDs(problemsForQueueItem(node, QueueItem{Type: itemType}))
		if !equalIDs(got, []ID{"learn-four", "review-one", "review-two"}) {
			t.Fatalf("%s problems = %v, want unused acquisition plus review reserve capped at three", itemType, got)
		}
	}
	diagnostic := diagnosticNode(problemsForQueueItem(node, QueueItem{Type: QueueDiagnostic}))
	if got := problemIDs(diagnostic); !equalIDs(got, []ID{"learn-three"}) {
		t.Fatalf("diagnostic problems = %v, want one non-reserved problem", got)
	}

	completedAt := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	learner := NewLearnerProfile("learner")
	learner.ProblemCompletions = []ProblemCompletion{
		{CourseID: "course", NodeID: "topic", KnowledgePointID: "topic-core", ProblemID: "learn-four", FirstCompletedAt: completedAt},
		{CourseID: "course", NodeID: "topic", KnowledgePointID: "topic-core", ProblemID: "review-one", FirstCompletedAt: completedAt},
	}
	rotated := problemsForQueueItemForLearner(node, QueueItem{Type: QueueReview}, learner, "course", completedAt.Add(time.Hour))
	if got := problemIDs(rotated); !equalIDs(got, []ID{"review-two", "review-three", "learn-four"}) {
		t.Fatalf("rotated review problems = %v, want unseen cases before completed cases", got)
	}

}

func TestFailedLessonBetRestoresSavedLessonScreen(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 41, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RecordWorkProgress(WorkProgressUpdate{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID,
		QueueID: queue.ID, NodeID: "active-learning", ScreenIndex: 1,
	}); err != nil {
		t.Fatal(err)
	}

	betWork, err := service.StartLessonBet(StartLessonBetRequest{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID,
		QueueID: queue.ID, NodeID: "active-learning", ScreenIndex: 1,
	})
	if err != nil {
		t.Fatalf("StartLessonBet() error = %v", err)
	}
	if betWork.LessonBet == nil || len(betWork.LessonBet.SelectedProblems) != 2 {
		t.Fatalf("lesson bet = %+v, want two selected problems", betWork.LessonBet)
	}
	if got := problemCount(betWork.Node); got != 2 {
		t.Fatalf("bet problem count = %d, want 2", got)
	}
	if betWork.Position.ScreenIndex != 0 || betWork.CanBet {
		t.Fatalf("bet work position/can_bet = %+v/%t, want challenge start and no nested bet", betWork.Position, betWork.CanBet)
	}

	evaluation, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
		ProblemID: "active-learning-core-mc1", Answer: "A",
	})
	if err != nil {
		t.Fatal(err)
	}
	if evaluation.Satisfactory || !evaluation.LessonBetFailed {
		t.Fatalf("failed bet evaluation = %+v, want lesson_bet_failed", evaluation)
	}

	restored, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if restored.LessonBet != nil || restored.Position.ScreenIndex != 1 {
		t.Fatalf("restored work = bet=%+v position=%+v, want ordinary lesson screen 1", restored.LessonBet, restored.Position)
	}
	if restored.CanBet {
		t.Fatal("failed lesson bet was offered again in the same queue attempt")
	}
	if serviceProfile, err := service.Learner("learner"); err != nil {
		t.Fatal(err)
	} else if serviceProfile.CapabilityState[CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}.QualifiedID()].ReadyToLayer || len(serviceProfile.LessonBets) != 0 {
		t.Fatalf("profile after failed bet = capability_state=%+v bets=%+v", serviceProfile.CapabilityState, serviceProfile.LessonBets)
	}

	events, err := service.Events("learner")
	if err != nil {
		t.Fatal(err)
	}
	last := events[len(events)-1]
	if last.Type != EventContentServed {
		t.Fatalf("last event = %s, want content served after restoration", last.Type)
	}
	var sawBetAnswer bool
	for _, event := range events {
		if event.Type == EventProblemAnswered && stringFromAny(event.Payload["practice_mode"]) == PracticeModeLessonBet {
			sawBetAnswer = true
		}
	}
	if !sawBetAnswer {
		t.Fatal("failed problem attempt was not recorded as lesson-bet evidence")
	}
}

func TestPassingLessonBetCompletesLessonAndRecordsProblems(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Evaluator = &recordingAnswerEvaluator{evaluation: satisfactoryTestAnswerEvaluation()}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 43, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	betWork, err := service.StartLessonBet(StartLessonBetRequest{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID,
		QueueID: queue.ID, NodeID: "active-learning", ScreenIndex: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	course, err := service.Course("tmaw")
	if err != nil {
		t.Fatal(err)
	}
	for _, knowledgePoint := range betWork.Node.KnowledgePoints {
		for _, presented := range knowledgePoint.Problems {
			_, _, source, err := findProblem(course, betWork.Item.NodeID, knowledgePoint.ID, presented.ID)
			if err != nil {
				t.Fatal(err)
			}
			answer := "A sufficient written response."
			if source.Type == ProblemMultipleChoice {
				answer = source.CorrectAnswer
			}
			evaluation, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
				LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
				NodeID: betWork.Item.NodeID, KnowledgePointID: knowledgePoint.ID, ProblemID: presented.ID, Answer: answer,
			})
			if err != nil {
				t.Fatal(err)
			}
			if !evaluation.Satisfactory || evaluation.LessonBetFailed {
				t.Fatalf("bet answer evaluation = %+v, want satisfactory", evaluation)
			}
		}
	}

	profile, err := service.FinishQueueItemWithEvidence(
		"learner", "tmaw", queue.SessionID, betWork.Item,
		FinishEvidence{RequireStoredEvidence: true},
	)
	if err != nil {
		t.Fatalf("FinishQueueItemWithEvidence() bet error = %v", err)
	}
	if !profile.CapabilityState[CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}.QualifiedID()].ReadyToLayer {
		t.Fatalf("passing lesson bet did not establish capability: %+v", profile.CapabilityState)
	}
	if len(profile.LessonBets) != 0 {
		t.Fatalf("passing lesson bet remained active: %+v", profile.LessonBets)
	}
	var completed int
	for _, completion := range profile.ProblemCompletions {
		if completion.CourseID == "tmaw" && completion.NodeID == "active-learning" {
			completed++
			if completion.CompletionCount != 1 || completion.FirstCompletedAt.IsZero() {
				t.Fatalf("problem completion = %+v, want durable timestamp and count", completion)
			}
		}
	}
	if completed != 2 {
		t.Fatalf("recorded problem completions = %d, want 2", completed)
	}
}

func TestFailedOneProblemBetDoesNotPoisonOrdinaryLessonScore(t *testing.T) {
	course := Course{
		ID: "compact", Title: "Compact course",
		Nodes: []LessonNode{{
			ID: "single-check", Title: "Single check",
			KnowledgePoints: []KnowledgePoint{{
				ID: "single-check-core", Title: "One skill", Exposition: "Choose the active case.", Example: "Recall before looking.",
				Problems: []Problem{
					{
						ID: "learn", Type: ProblemMultipleChoice, Prompt: "Which choice is active?",
						Choices: []Choice{{ID: "A", Text: "Reread"}, {ID: "B", Text: "Recall"}}, CorrectAnswer: "B",
						ReservedForReview: testProblemReservation(false),
					},
					{
						ID: "review", Type: ProblemMultipleChoice, Prompt: "Which choice retrieves?",
						Choices: []Choice{{ID: "A", Text: "Copy"}, {ID: "B", Text: "Recall"}}, CorrectAnswer: "B",
						ReservedForReview: testProblemReservation(true),
					},
				},
			}},
		}},
	}
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "compact.json"), course)
	service := NewService(
		NewStoreWithCourseRoot(t.TempDir(), courseRoot),
		stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "single-check"}}},
	)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "compact", Seed: 53, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	betWork, err := service.StartLessonBet(StartLessonBetRequest{
		LearnerID: "learner", CourseID: "compact", SessionID: queue.SessionID,
		QueueID: queue.ID, NodeID: "single-check", ScreenIndex: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if betWork.LessonBet == nil || len(betWork.LessonBet.SelectedProblems) != 1 {
		t.Fatalf("one-problem bet = %+v, want one selected problem", betWork.LessonBet)
	}
	failed, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "compact", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "single-check", KnowledgePointID: "single-check-core", ProblemID: "learn", Answer: "A",
	})
	if err != nil || !failed.LessonBetFailed {
		t.Fatalf("failed bet = %+v error=%v", failed, err)
	}
	restored, err := service.NextWorkItem("learner", "compact")
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Position.CompletedProblems) != 0 {
		t.Fatalf("failed bet left queue-scoped completions: %+v", restored.Position.CompletedProblems)
	}
	passed, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "compact", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "single-check", KnowledgePointID: "single-check-core", ProblemID: "learn", Answer: "B",
	})
	if err != nil || !passed.Satisfactory {
		t.Fatalf("ordinary lesson answer = %+v error=%v", passed, err)
	}
	profile, err := service.FinishQueueItemWithEvidence(
		"learner", "compact", queue.SessionID, restored.Item,
		FinishEvidence{RequireStoredEvidence: true},
	)
	if err != nil {
		t.Fatalf("ordinary finish after failed bet error = %v", err)
	}
	state := profile.CapabilityState[CapabilityRef{CourseID: "compact", ReleaseID: "compact@test", CapabilityID: "single-check-core"}.QualifiedID()]
	if state.ReadyToLayer || !state.NeedsCleanConfirmation {
		t.Fatalf("hinted retry should require a fresh clean confirmation: %+v", state)
	}
}

func TestGraphRequiresExplicitAcquisitionAndReviewPartitions(t *testing.T) {
	course := Course{ID: "strict", Nodes: []LessonNode{{
		ID: "node", Title: "Node", KnowledgePoints: []KnowledgePoint{{
			ID: "point", Title: "Point", Problems: []Problem{{ID: "one"}, {ID: "two"}},
		}},
	}}}
	course = finalizeTestCourse(course, "strict@test")
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "explicitly set reserved_for_review") {
		t.Fatalf("NewGraph() error = %v, want explicit partition requirement", err)
	}

	course.Nodes[0].KnowledgePoints[0].Problems[0].ReservedForReview = testProblemReservation(false)
	course.Nodes[0].KnowledgePoints[0].Problems[1].ReservedForReview = testProblemReservation(false)
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "both acquisition and review") {
		t.Fatalf("NewGraph() error = %v, want both partition requirement", err)
	}
}

func TestNonAssessableCourseOrientationMayOmitExamplesAndProblems(t *testing.T) {
	orientation := LessonNode{
		ID:      "course-motivation",
		Title:   "Why this course matters",
		Summary: "See the useful destination before learning its details.",
		Tags:    []string{courseOrientationTag},
		KnowledgePoints: []KnowledgePoint{{
			ID:         "course-motivation-overview",
			Title:      "A useful destination",
			Exposition: "This course builds a practical capability and connects it to the learner's broader goals.",
		}},
	}
	course := finalizeTestCourse(Course{ID: "motivation-course", Nodes: []LessonNode{orientation}}, "motivation-course@test")
	if _, err := NewGraph(course); err != nil {
		t.Fatalf("NewGraph() non-assessable orientation error = %v", err)
	}

	course.Nodes[0].Tags = nil
	if _, err := NewGraph(course); err == nil || !strings.Contains(err.Error(), "needs at least two problems") {
		t.Fatalf("NewGraph() ordinary unassessed lesson error = %v, want partition requirement", err)
	}
}

func TestNonAssessableCourseOrientationCompletesWithoutPracticeOrReview(t *testing.T) {
	course := MathAcademyWayCourse()
	orientation := LessonNode{
		ID:      "course-motivation",
		Title:   "Why learning design matters",
		Summary: "Connect the course to more effective teaching and learning.",
		Tags:    []string{courseOrientationTag},
		KnowledgePoints: []KnowledgePoint{{
			ID:         "course-motivation-overview",
			Title:      "The destination",
			Exposition: "Learning design turns evidence about memory and practice into courses that help people build durable, usable skills.",
		}},
	}
	course.Nodes = append([]LessonNode{orientation}, course.Nodes...)
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "course.json"), course)
	service := NewService(NewStoreWithCourseRoot(t.TempDir(), courseRoot), stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}

	work, err := service.NextWorkItem("learner", course.ID)
	if err != nil {
		t.Fatal(err)
	}
	if work.Item.NodeID != orientation.ID {
		t.Fatalf("first work item = %s, want motivation node %s", work.Item.NodeID, orientation.ID)
	}
	profile, err := service.FinishQueueItemWithEvidence(
		"learner",
		course.ID,
		work.Queue.SessionID,
		work.Item,
		FinishEvidence{RequireStoredEvidence: true},
	)
	if err != nil {
		t.Fatalf("FinishQueueItemWithEvidence() motivation error = %v", err)
	}
	loadedCourse, err := service.Course(course.ID)
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := lessonActivityForNode(loadedCourse, orientation.ID)
	if profile.ActivityProgress[ActivityRef{ID: definition.ID, Version: definition.Version}.QualifiedID()].Completions != 1 {
		t.Fatal("reading the motivation node did not complete it")
	}
	if len(profile.CapabilityState) != 0 {
		t.Fatal("non-assessable motivation node created knowledge or review state")
	}
	rollup := nodeLearningState(loadedCourse, orientation.ID, profile)
	if !rollup.ActivityCompleted || rollup.ReadyToLayer || rollup.IndependentlyConfirmed || rollup.Durable || rollup.Automatic {
		t.Fatalf("orientation rollup manufactured capability levels: %+v", rollup)
	}
	if profile.Rewards.ExperiencePoints != 0 {
		t.Fatalf("motivation reading awarded %d practice XP, want 0", profile.Rewards.ExperiencePoints)
	}

	graph, err := NewGraph(loadedCourse)
	if err != nil {
		t.Fatal(err)
	}
	diagnosticItem, err := selectDiagnosticQueueItem(graph, NewLearnerProfile("new-learner"), DiagnosticRecord{})
	if err != nil {
		t.Fatal(err)
	}
	if diagnosticItem.NodeID == orientation.ID {
		t.Fatal("placement diagnostic selected a non-assessable motivation node")
	}
}

func TestLessonAnswerCannotUseReservedReviewProblem(t *testing.T) {
	course := MathAcademyWayCourse()
	for nodeIndex := range course.Nodes {
		if course.Nodes[nodeIndex].ID != "active-learning" {
			continue
		}
		course.Nodes[nodeIndex].KnowledgePoints[0].Problems = append(
			course.Nodes[nodeIndex].KnowledgePoints[0].Problems,
			Problem{
				ID:                "active-learning-core-review",
				Type:              ProblemMultipleChoice,
				Prompt:            "Which fresh case uses retrieval?",
				Choices:           []Choice{{ID: "A", Text: "Recall"}, {ID: "B", Text: "Reread"}},
				CorrectAnswer:     "A",
				Rubric:            "Choose the retrieval case.",
				ReservedForReview: testProblemReservation(true),
			},
		)
	}
	dataRoot := t.TempDir()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw.json"), course)
	service := NewService(NewStoreWithCourseRoot(dataRoot, courseRoot), stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	for _, knowledgePoint := range work.Node.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			if problem.ID == "active-learning-core-review" {
				t.Fatal("lesson work exposed a problem reserved for review")
			}
		}
	}
	_, err = service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
		ProblemID: "active-learning-core-review", Answer: "A",
	})
	if err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("reserved lesson answer error = %v, want queue-item availability error", err)
	}
}

func equalIDs(left, right []ID) bool {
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

func TestFinishUsesStoredAttemptsInsteadOfClientMasteryClaim(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 3, MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
		ProblemID: "active-learning-core-mc1", Answer: "B", DurationMS: 12_000,
	}); err != nil {
		t.Fatal(err)
	}
	profile, err := service.FinishQueueItem("learner", "tmaw", queue.SessionID, queue.Items[0], 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state := profile.CapabilityState[CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}.QualifiedID()]
	if state.EvidenceCount != 1 {
		t.Fatalf("client summary altered evidence count: %+v", state)
	}
	if profile.Rewards.ExperiencePoints != 0 {
		t.Fatalf("unmastered work awarded %d XP", profile.Rewards.ExperiencePoints)
	}
}

func TestFailedLessonRetryUsesFreshQueueAttemptScope(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Evaluator = &recordingAnswerEvaluator{evaluation: satisfactoryTestAnswerEvaluation()}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 7, MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	base := AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
	}
	for attempt := 0; attempt < 4; attempt++ {
		wrong := base
		wrong.ProblemID = "active-learning-core-mc1"
		wrong.Answer = "A"
		if _, err := service.SubmitAnswer(context.Background(), wrong); err != nil {
			t.Fatalf("wrong attempt %d: %v", attempt, err)
		}
	}
	correct := base
	correct.ProblemID = "active-learning-core-mc1"
	correct.Answer = "B"
	if _, err := service.SubmitAnswer(context.Background(), correct); err != nil {
		t.Fatal(err)
	}
	written := base
	written.ProblemID = "active-learning-core-written1"
	written.Answer = "Ask the learner to close the text and explain the claim from memory."
	if _, err := service.SubmitAnswer(context.Background(), written); err != nil {
		t.Fatal(err)
	}
	profile, err := service.FinishQueueItemWithEvidence("learner", "tmaw", queue.SessionID, queue.Items[0], FinishEvidence{RequireStoredEvidence: true})
	if err != nil {
		t.Fatal(err)
	}
	if nodeActivityProgress(profile, "tmaw", "active-learning").LastFailureAt.IsZero() {
		t.Fatal("weak attempt should record a lesson failure")
	}

	retry, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if retry.Queue.ID == queue.ID {
		t.Fatalf("retry reused failed queue %q", queue.ID)
	}
	if retry.Item.Type != QueueLesson || retry.Item.NodeID != queue.Items[0].NodeID {
		t.Fatalf("retry item = %+v, want the first failed lesson before unrelated frontier work", retry.Item)
	}
	if len(retry.Position.CompletedProblems) != 0 {
		t.Fatalf("fresh retry inherited completed problems: %+v", retry.Position.CompletedProblems)
	}
}

func TestReviewSummaryAwardsPracticeButCannotManufactureFluency(t *testing.T) {
	at := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	profile := NewLearnerProfile("learner")
	applyReview(&profile, "course", "topic", at, ReviewCompletedPayload{
		Correct: 1, Total: 1, Attempts: 1, TrailingSatisfactory: 1,
		AverageDurationMS: 30_000, TimedAttempts: 1, AutomaticityThresholdMS: 45_000,
	})
	if profile.Rewards.ExperiencePoints == 0 || profile.Rewards.CurrentStreak != 1 || len(profile.CapabilityState) != 0 {
		t.Fatalf("review summary manufactured knowledge state; rewards=%+v state=%+v", profile.Rewards, profile.CapabilityState)
	}
	before := profile.Rewards
	applyReview(&profile, "course", "topic", at.Add(time.Hour), ReviewCompletedPayload{
		Correct: 1, Total: 1, Attempts: 1, TrailingSatisfactory: 1, LookedUp: true,
		AverageDurationMS: 20_000, TimedAttempts: 1, AutomaticityThresholdMS: 45_000,
	})
	if profile.Rewards.ExperiencePoints != before.ExperiencePoints {
		t.Fatal("looked-up review awarded XP")
	}
}

func TestDiagnosticCreatesPlacementHypothesesWithoutEvidence(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.StartDiagnostic("learner", "tmaw", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(queue.Items) != 1 || queue.Items[0].Type != QueueDiagnostic {
		t.Fatalf("diagnostic queue = %+v", queue)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if problemCount(work.Node) != 1 {
		t.Fatalf("diagnostic exposed %d problems, want one", problemCount(work.Node))
	}
	profile, err := service.FinishQueueItem("learner", "tmaw", queue.SessionID, queue.Items[0], 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	course, _ := service.Course("tmaw")
	state := nodeLearningState(course, queue.Items[0].NodeID, profile)
	if !state.ConditionalReady || !state.ReadyToLayer {
		t.Fatalf("diagnostic state = %+v, want conditional readiness", state)
	}
	if status, _ := knowledgeMapNodeStatus(profile, course, NodeRef{CourseID: course.ID, NodeID: queue.Items[0].NodeID}, false, false); status != "conditional_ready" {
		t.Fatalf("placement knowledge-map status = %q, want conditional_ready", status)
	}
	if len(profile.PlacementHypotheses) == 0 || len(profile.CapabilityState) != 0 {
		t.Fatalf("placement hypothesis leaked into capability knowledge state: placements=%+v capabilities=%+v", profile.PlacementHypotheses, profile.CapabilityState)
	}
	if profile.Rewards.ExperiencePoints != 0 {
		t.Fatal("diagnostic awarded gamification points")
	}
	report, err := service.PlacementReport("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.PassedProbes) != 1 || len(report.FailedProbes) != 0 || len(report.DirectHypotheses) == 0 {
		t.Fatalf("placement report did not separate probe history from current hypotheses: %+v", report)
	}
	for _, hypothesis := range report.DirectHypotheses {
		if hypothesis.Basis != PlacementDiagnosticDirect || hypothesis.Capability == (CapabilityRef{}) {
			t.Fatalf("direct placement report hypothesis = %+v", hypothesis)
		}
	}
	for _, hypothesis := range report.InferredHypotheses {
		if hypothesis.Basis != PlacementPrerequisiteInference || hypothesis.Capability == (CapabilityRef{}) {
			t.Fatalf("inferred placement report hypothesis = %+v", hypothesis)
		}
	}
}

func TestDiagnosticCannotOverrideCapabilityRecovery(t *testing.T) {
	course := MathAcademyWayCourse()
	profile := NewLearnerProfile("learner")
	reference := testCapabilityReference(course, "active-learning-core")
	capability, _ := courseCapability(course, reference)
	state := newCapabilityStateFromDefinition(capability)
	state.RecoveryRequired = true
	profile.CapabilityState[reference.QualifiedID()] = state
	profile.Diagnostics[course.ID] = DiagnosticRecord{
		CourseID: course.ID, Status: "active", MaxQuestions: 1,
		Tested: map[ID]bool{}, Passed: map[ID]bool{},
	}

	applyDiagnosticAnswer(&profile, map[ID]Course{course.ID: course}, course.ID, "active-learning", time.Now(), DiagnosticAnsweredPayload{Passed: true, Complete: true})
	if _, placed := profile.PlacementHypotheses[reference.QualifiedID()]; placed {
		t.Fatal("diagnostic pass overrode an unresolved capability recovery")
	}
	if capabilitySatisfied(profile, reference, CapabilityReadyToLayer) {
		t.Fatal("diagnostic pass reopened a recovery-blocked capability gate")
	}
}

func TestDiagnosticCompletesWhenNoUsefulProbeRemains(t *testing.T) {
	course := curriculumTestCourse("single", "only-node")
	profile := NewLearnerProfile("learner")
	profile.Diagnostics[course.ID] = DiagnosticRecord{
		CourseID: course.ID, Status: "active", MaxQuestions: 6,
		Tested: map[ID]bool{}, Passed: map[ID]bool{},
	}
	applyDiagnosticAnswer(&profile, map[ID]Course{course.ID: course}, course.ID, "only-node", time.Now(), DiagnosticAnsweredPayload{Passed: true})
	if diagnostic := profile.Diagnostics[course.ID]; diagnostic.Status != "completed" || diagnostic.QuestionsAnswered != 1 {
		t.Fatalf("diagnostic = %+v, want completion after the only useful probe", diagnostic)
	}
}

func TestDiagnosticCanBeCancelledWithoutBlockingCourseWork(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDiagnostic("learner", "tmaw", 3); err != nil {
		t.Fatal(err)
	}
	profile, err := service.CancelDiagnostic("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if got := profile.Diagnostics["tmaw"].Status; got != "cancelled" {
		t.Fatalf("diagnostic status = %q, want cancelled", got)
	}
	if _, ok := profile.Queues["tmaw"]; ok {
		t.Fatal("cancelled diagnostic left its queue active")
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if work.Item.Type != QueueLesson {
		t.Fatalf("next work type = %q, want ordinary lesson", work.Item.Type)
	}
}

func TestDiagnosticCannotBeRestartedWhileActive(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDiagnostic("learner", "tmaw", 3); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDiagnostic("learner", "tmaw", 3); err == nil || !strings.Contains(err.Error(), "already active") {
		t.Fatalf("second StartDiagnostic() error = %v", err)
	}
}
