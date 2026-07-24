package arisstudy

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRemediationCaseQueuesPrerequisitesThenRetestAndRecovers(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	for _, prerequisite := range []ID{"knowledge-frontier", "non-interference", "repetition-compression"} {
		appendTestCapabilityEvidence(t, store, "learner", "tmaw", "tmaw@test", "setup", prerequisite, prerequisite+"-core", time.Now().UTC())
	}
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := service.RecordLessonFailed("learner", "tmaw", "session", "lesson-queue", "lesson-queue-core", "failed queue construction"); err != nil {
			t.Fatalf("RecordLessonFailed(%d) error = %v", attempt, err)
		}
	}

	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner() error = %v", err)
	}
	if len(profile.Remediations) != 1 {
		t.Fatalf("remediations = %+v, want one durable case", profile.Remediations)
	}
	var remediation RemediationCase
	for _, candidate := range profile.Remediations {
		remediation = candidate
	}
	if remediation.Status != RemediationOpen || remediation.TriggerFailureCount != 2 || len(remediation.Prerequisites) != 3 {
		t.Fatalf("remediation = %+v", remediation)
	}

	queue, err := service.EnsureQueueFloor("learner", "tmaw")
	if err != nil {
		t.Fatalf("EnsureQueueFloor() error = %v", err)
	}
	if len(queue.Items) != 3 {
		t.Fatalf("remediation queue = %+v, want three prerequisite retrievals", queue.Items)
	}
	for _, item := range queue.Items {
		if item.Type != QueueRemedy || item.RemediationID != remediation.ID {
			t.Fatalf("remediation item = %+v", item)
		}
		if _, err := service.recordReviewCompleted("learner", "tmaw", queue.SessionID, item.NodeID, ReviewCompletedPayload{
			Correct: 1, Total: 1, RemediationID: remediation.ID,
		}); err != nil {
			t.Fatalf("complete remediation prerequisite %s: %v", item.NodeID, err)
		}
	}

	retestQueue, err := service.EnsureQueueFloor("learner", "tmaw")
	if err != nil {
		t.Fatalf("EnsureQueueFloor(retest) error = %v", err)
	}
	if len(retestQueue.Items) != 1 || retestQueue.Items[0].Type != QueueRetest || retestQueue.Items[0].NodeID != "lesson-queue" {
		t.Fatalf("retest queue = %+v", retestQueue.Items)
	}
	appendTestCapabilityEvidence(t, store, "learner", "tmaw", "tmaw@test", retestQueue.SessionID, "lesson-queue", "lesson-queue-core", time.Now().UTC())
	if _, err := service.recordLessonCompleted("learner", "tmaw", retestQueue.SessionID, "lesson-queue", LessonCompletedPayload{Correct: 1, Total: 1, RemediationID: remediation.ID}); err != nil {
		t.Fatal(err)
	}
	profile, err = service.Learner("learner")
	if err != nil {
		t.Fatalf("Learner(after recovery) error = %v", err)
	}
	recovered := profile.Remediations[remediation.ID]
	if recovered.Status != RemediationRecovered || recovered.CompletedAt.IsZero() || recovered.LastOutcome != "target retest succeeded" {
		t.Fatalf("recovered case = %+v", recovered)
	}
	if _, exists := profile.Metadata["failure_count:tmaw::tmaw@test::lesson-queue-core"]; exists {
		t.Fatal("successful retest should reset the target failure counter")
	}

	reopened := NewStoreWithCourseRoot(store.Root, store.CourseRoot)
	persisted, err := reopened.Learner("learner")
	if err != nil {
		t.Fatalf("reopened Learner() error = %v", err)
	}
	if persisted.Remediations[remediation.ID].Status != RemediationRecovered {
		t.Fatalf("persisted remediation = %+v", persisted.Remediations[remediation.ID])
	}
}

func TestOpenRemediationInterruptsUnrelatedActiveQueue(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	ordinary, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 5, MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, prerequisite := range []ID{"knowledge-frontier", "non-interference", "repetition-compression"} {
		appendTestCapabilityEvidence(t, store, "learner", "tmaw", "tmaw@test", "setup", prerequisite, prerequisite+"-core", time.Now().UTC())
	}
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := service.RecordLessonFailed("learner", "tmaw", "failure", "lesson-queue", "lesson-queue-core", "repeated queue failure"); err != nil {
			t.Fatal(err)
		}
	}

	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if work.Queue.ID == ordinary.ID {
		t.Fatalf("remediation did not replace ordinary queue %q", ordinary.ID)
	}
	if work.Item.Type != QueueRemedy || work.Item.RemediationID == "" {
		t.Fatalf("next work = %+v, want immediate prerequisite remedy", work.Item)
	}
}

func TestRemediationEscalatesAfterTwoFailedTargetRetests(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	profile := NewLearnerProfile("learner")
	caseID := ID("remediation")
	profile.Remediations[caseID] = RemediationCase{
		ID: caseID, Target: NodeRef{CourseID: course.ID, NodeID: "lesson-queue"},
		TargetCapability: testCapabilityReference(course, "lesson-queue-core"), Status: RemediationOpen,
		CompletedPrerequisites: map[string]bool{},
	}
	for attempt := 0; attempt < 2; attempt++ {
		event, err := NewEvent(EventLessonFailed, profile.LearnerID, course.ID, "session", "lesson-queue", LessonFailedPayload{
			KnowledgePointID: "lesson-queue-core", RemediationID: caseID,
		})
		if err != nil {
			t.Fatalf("NewEvent() error = %v", err)
		}
		if err := ApplyEvent(&profile, map[ID]Course{course.ID: course}, event); err != nil {
			t.Fatalf("ApplyEvent() error = %v", err)
		}
	}
	remediation := profile.Remediations[caseID]
	if remediation.Status != RemediationEscalated || remediation.RetestAttempts != 2 || remediation.CompletedAt.IsZero() {
		t.Fatalf("escalated remediation = %+v", remediation)
	}
}

func TestFailedRemediationRetrievalFallsBackToRelearning(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	setTestNodeReady(&profile, course, "active-learning", time.Now().Add(-24*time.Hour))
	caseID := ID("remediation")
	prerequisite := testCapabilityReference(course, "active-learning-core")
	profile.Remediations[caseID] = RemediationCase{
		ID: caseID, Target: NodeRef{CourseID: course.ID, NodeID: "testing-effect"},
		TargetCapability: testCapabilityReference(course, "testing-effect-core"),
		Status:           RemediationOpen, Prerequisites: []CapabilityRef{prerequisite},
		CompletedPrerequisites: map[string]bool{prerequisite.QualifiedID(): false},
	}
	failure := validTestEvidence(prerequisite)
	failure.RollupNode = NodeRef{CourseID: course.ID, NodeID: "active-learning"}
	failure.Outcome, failure.Score, failure.Context = EvidenceUnsatisfactory, 0, EvidenceContextUnprimed
	applyTestEvidenceEvent(t, &profile, "remediation-failure", time.Now(), failure)
	event, err := NewEvent(EventReviewCompleted, profile.LearnerID, course.ID, "session", "active-learning", ReviewCompletedPayload{
		Correct: 0, Total: 1, RemediationID: caseID,
	})
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	if err := ApplyEvent(&profile, map[ID]Course{course.ID: course}, event); err != nil {
		t.Fatalf("ApplyEvent() error = %v", err)
	}
	if capabilitySatisfied(profile, prerequisite, CapabilityReadyToLayer) {
		t.Fatal("high-confidence unprimed failure should require recovery")
	}
	items := appendRemediationItems(course, curriculum, profile, nil, 5)
	if len(items) != 1 || items[0].Type != QueueLesson || items[0].NodeID != "active-learning" {
		t.Fatalf("remediation items = %+v, want relearning lesson", items)
	}
	if len(items[0].ReviewOf) != 0 {
		t.Fatalf("relearning item review_of = %+v, want acquisition without a review claim", items[0].ReviewOf)
	}
}

func TestRemediationRetrievalDoesNotRequireOrdinaryReviewDue(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	setTestNodeReady(&profile, course, "active-learning", time.Now().Add(-time.Hour))
	prerequisite := testCapabilityReference(course, "active-learning-core")
	profile.Remediations["case"] = RemediationCase{
		ID: "case", Target: NodeRef{CourseID: course.ID, NodeID: "testing-effect"},
		TargetCapability: testCapabilityReference(course, "testing-effect-core"),
		Status:           RemediationOpen, Prerequisites: []CapabilityRef{prerequisite},
		CompletedPrerequisites: map[string]bool{prerequisite.QualifiedID(): false},
	}

	items := appendRemediationItems(course, curriculum, profile, nil, 1)
	if len(items) != 1 || items[0].Type != QueueRemedy || len(items[0].ReviewOf) != 1 {
		t.Fatalf("remediation items = %+v, want one explicit retrieval", items)
	}
	queue := LessonQueue{CourseID: course.ID, ReleaseID: course.ReleaseID, CreatedAt: time.Now(), Items: items}
	if err := curriculum.ValidateQueue(queue, profile, fixedTestClock{at: time.Now()}); err != nil {
		t.Fatalf("ValidateQueue(remediation retrieval) error = %v", err)
	}
	queue.Items[0].ReviewOf = []CapabilityRef{profile.Remediations["case"].TargetCapability}
	if err := curriculum.ValidateQueue(queue, profile, fixedTestClock{at: time.Now()}); err == nil || !strings.Contains(err.Error(), "exact remediation prerequisite") {
		t.Fatalf("ValidateQueue(wrong remediation capability) error = %v", err)
	}
}

func TestQueueRejectsRemedyWithoutDurableCase(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	queue := LessonQueue{
		CourseID: course.ID, ReleaseID: course.ReleaseID, CreatedAt: time.Now(),
		Items: []QueueItem{{Type: QueueRemedy, NodeID: "active-learning"}},
	}
	if err := curriculum.ValidateQueue(queue, profile, fixedTestClock{at: time.Now()}); err == nil {
		t.Fatal("ValidateQueue() accepted a remedy without a durable remediation case")
	}
}

func TestQueueRejectsReviewWithoutExactCapabilityIdentity(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	queue := LessonQueue{
		CourseID: course.ID, ReleaseID: course.ReleaseID, CreatedAt: time.Now(),
		Items: []QueueItem{{Type: QueueReview, NodeID: "active-learning"}},
	}
	err = curriculum.ValidateQueue(queue, profile, fixedTestClock{at: time.Now()})
	if err == nil || !strings.Contains(err.Error(), "exact capability") {
		t.Fatalf("ValidateQueue() error = %v, want missing capability identity", err)
	}
}

func TestQueueRejectsDiagnosticOutsidePlacementStateMachine(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	queue := LessonQueue{
		CourseID: course.ID, ReleaseID: course.ReleaseID, CreatedAt: time.Now(),
		Items: []QueueItem{{Type: QueueDiagnostic, NodeID: "active-learning"}},
	}
	if err := curriculum.ValidateQueue(queue, profile, fixedTestClock{at: time.Now()}); err == nil || !strings.Contains(err.Error(), "no active diagnostic") {
		t.Fatalf("ValidateQueue() error = %v, want diagnostic state-machine rejection", err)
	}
}

func TestOpenRemediationBlocksStaleOrdinaryTargetLesson(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	profile := NewLearnerProfile("learner")
	profile.Remediations["case"] = RemediationCase{
		ID: "case", Target: NodeRef{CourseID: course.ID, NodeID: "active-learning"}, Status: RemediationOpen,
		CompletedPrerequisites: map[string]bool{},
	}
	queue := LessonQueue{CourseID: course.ID, ReleaseID: course.ReleaseID, CreatedAt: time.Now(), Items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}}
	if items := actionableQueueItems(queue, profile, graph, time.Now(), false); len(items) != 0 {
		t.Fatalf("actionable stale target lesson = %+v", items)
	}
	if err := curriculum.ValidateQueue(queue, profile, fixedTestClock{at: time.Now()}); err == nil {
		t.Fatal("ValidateQueue() should reject an ordinary lesson that bypasses remediation")
	}
}

func TestContentAnalyticsKeepVersionsSeparateAndCloseReportLoop(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	base := time.Date(2026, 7, 11, 12, 0, 0, 0, time.UTC)
	attempts := []struct {
		id, queue, version string
		satisfactory       bool
	}{
		{"a1", "q1", "v1", false},
		{"a2", "q1", "v1", true},
		{"a3", "q2", "v1", true},
		{"a4", "q3", "v2", false},
	}
	for index, attempt := range attempts {
		event, err := NewEvent(EventProblemAnswered, "learner", "tmaw", "session", "active-learning", ProblemAnsweredPayload{
			QueueID: "queue-" + ID(attempt.queue), KnowledgePointID: "active-learning-core",
			ProblemID: "active-learning-core-mc1", Answer: "answer", Satisfactory: attempt.satisfactory,
			Hint: "hint", Evaluator: "test", DurationMS: 1000, ContentVersion: attempt.version,
		})
		if err != nil {
			t.Fatalf("NewEvent() error = %v", err)
		}
		event.ID = ID(attempt.id)
		event.At = base.Add(time.Duration(index) * time.Minute)
		if err := store.AppendEvent(event); err != nil {
			t.Fatalf("AppendEvent(%s) error = %v", attempt.id, err)
		}
	}
	reportEvent, err := NewEvent(EventPageReported, "learner", "tmaw", "session", "active-learning", PageReport{
		LearnerID: "learner", CourseID: "tmaw", NodeID: "active-learning",
		KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1",
		PageKind: "problem", Message: "ambiguous", ContentVersion: "v1",
	})
	if err != nil {
		t.Fatalf("NewEvent(report) error = %v", err)
	}
	reportEvent.ID = "report-event"
	reportEvent.At = base.Add(5 * time.Minute)
	if err := store.AppendEvent(reportEvent); err != nil {
		t.Fatalf("AppendEvent(report) error = %v", err)
	}

	metrics, err := store.ContentAnalytics(ContentAnalyticsFilter{CourseID: "tmaw", ProblemID: "active-learning-core-mc1"})
	if err != nil {
		t.Fatalf("ContentAnalytics() error = %v", err)
	}
	if len(metrics) != 2 {
		t.Fatalf("metrics = %+v, want independent v1 and v2 rows", metrics)
	}
	byVersion := map[string]ContentMetric{}
	for _, metric := range metrics {
		byVersion[metric.ContentVersion] = metric
	}
	v1 := byVersion["v1"]
	if v1.Exposures != 2 || v1.Attempts != 3 || math.Abs(v1.FirstAttemptSuccessRate-0.5) > 0.0001 || v1.EventualSuccessRate != 1 || v1.OpenReports != 1 || !v1.NeedsReview {
		t.Fatalf("v1 metric = %+v", v1)
	}
	v2 := byVersion["v2"]
	if v2.Exposures != 1 || v2.Attempts != 1 || v2.EventualSuccessRate != 0 {
		t.Fatalf("v2 metric = %+v", v2)
	}

	reportID := ID("report_" + string(reportEvent.ID))
	if err := service.ChangeContentReportStatus(reportID, "resolved", "rewrote the distractor"); err != nil {
		t.Fatalf("ChangeContentReportStatus() error = %v", err)
	}
	signals, err := store.ContentSignals(ContentSignalFilter{ProblemID: "active-learning-core-mc1", Status: "resolved"})
	if err != nil {
		t.Fatalf("ContentSignals(resolved) error = %v", err)
	}
	if len(signals) != 1 || signals[0].Resolution != "rewrote the distractor" || signals[0].ResolvedAt.IsZero() {
		t.Fatalf("resolved signals = %+v", signals)
	}
	if err := service.ChangeContentReportStatus(reportID, "investigating", ""); err == nil {
		t.Fatal("resolved report should be reopened before returning to investigation")
	}
	metrics, err = store.ContentAnalytics(ContentAnalyticsFilter{ContentVersion: "v1"})
	if err != nil {
		t.Fatalf("ContentAnalytics(v1) error = %v", err)
	}
	if len(metrics) != 1 || metrics[0].OpenReports != 0 || metrics[0].NeedsReview {
		t.Fatalf("resolved metric = %+v", metrics)
	}
}

func TestContentVersionChangesWhenProblemChanges(t *testing.T) {
	course := MathAcademyWayCourse()
	before, err := contentVersion(course, "active-learning", "active-learning-core", "active-learning-core-mc1")
	if err != nil {
		t.Fatalf("contentVersion(before) error = %v", err)
	}
	for nodeIndex := range course.Nodes {
		for pointIndex := range course.Nodes[nodeIndex].KnowledgePoints {
			for problemIndex := range course.Nodes[nodeIndex].KnowledgePoints[pointIndex].Problems {
				problem := &course.Nodes[nodeIndex].KnowledgePoints[pointIndex].Problems[problemIndex]
				if problem.ID == "active-learning-core-mc1" {
					problem.Prompt += " Revised."
				}
			}
		}
	}
	after, err := contentVersion(course, "active-learning", "active-learning-core", "active-learning-core-mc1")
	if err != nil {
		t.Fatalf("contentVersion(after) error = %v", err)
	}
	if before == after || before == "" || after == "" {
		t.Fatalf("versions before=%q after=%q", before, after)
	}
}

func TestLessonContentVersionsIgnoreProblemBankAdditions(t *testing.T) {
	course := MathAcademyWayCourse()
	nodeBefore, err := contentVersion(course, "active-learning", "", "")
	if err != nil {
		t.Fatal(err)
	}
	pointBefore, err := contentVersion(course, "active-learning", "active-learning-core", "")
	if err != nil {
		t.Fatal(err)
	}

	for nodeIndex := range course.Nodes {
		if course.Nodes[nodeIndex].ID != "active-learning" {
			continue
		}
		for pointIndex := range course.Nodes[nodeIndex].KnowledgePoints {
			point := &course.Nodes[nodeIndex].KnowledgePoints[pointIndex]
			if point.ID != "active-learning-core" {
				continue
			}
			point.Problems = append(point.Problems, Problem{
				ID: "new-approved-adjunct", Type: ProblemWritten,
				Prompt: "Apply the idea in a new situation.", Rubric: "Uses the idea correctly.",
				SampleAnswer: "A correct application.", ReservedForReview: testProblemReservation(true),
			})
		}
	}
	nodeAfterAddition, err := contentVersion(course, "active-learning", "", "")
	if err != nil {
		t.Fatal(err)
	}
	pointAfterAddition, err := contentVersion(course, "active-learning", "active-learning-core", "")
	if err != nil {
		t.Fatal(err)
	}
	if nodeAfterAddition != nodeBefore || pointAfterAddition != pointBefore {
		t.Fatalf("problem-bank append changed lesson versions: node %q -> %q; point %q -> %q", nodeBefore, nodeAfterAddition, pointBefore, pointAfterAddition)
	}

	for nodeIndex := range course.Nodes {
		if course.Nodes[nodeIndex].ID != "active-learning" {
			continue
		}
		for pointIndex := range course.Nodes[nodeIndex].KnowledgePoints {
			if course.Nodes[nodeIndex].KnowledgePoints[pointIndex].ID == "active-learning-core" {
				course.Nodes[nodeIndex].KnowledgePoints[pointIndex].Exposition += " Revised instruction."
			}
		}
	}
	nodeAfterInstruction, err := contentVersion(course, "active-learning", "", "")
	if err != nil {
		t.Fatal(err)
	}
	pointAfterInstruction, err := contentVersion(course, "active-learning", "active-learning-core", "")
	if err != nil {
		t.Fatal(err)
	}
	if nodeAfterInstruction == nodeBefore || pointAfterInstruction == pointBefore {
		t.Fatalf("instruction edit did not change lesson versions: node=%q point=%q", nodeAfterInstruction, pointAfterInstruction)
	}
}

func TestServedContentVersionChangesWhenInteractiveMediaChanges(t *testing.T) {
	dataRoot, courseRoot := t.TempDir(), t.TempDir()
	directory := filepath.Join(courseRoot, "media-course")
	course := Course{
		ID: "media-version", Title: "Media version",
		MediaAssets: []MediaAsset{{ID: "plot", Kind: MediaInteractive, Src: "plot.html", MIMEType: "text/html"}},
		Nodes: []LessonNode{{
			ID: "node", Title: "Node", KnowledgePoints: []KnowledgePoint{{
				ID: "kp", Title: "Point", Exposition: "Explore the plot.", Example: "Move the slider.",
				Problems: []Problem{
					{
						ID: "problem", Type: ProblemMultipleChoice, Prompt: "What changes?",
						Choices: []Choice{{ID: "A", Text: "The slope"}, {ID: "B", Text: "Nothing"}}, CorrectAnswer: "A",
						Media: []MediaReference{{AssetID: "plot"}}, ReservedForReview: testProblemReservation(false),
					},
					{
						ID: "problem-review", Type: ProblemMultipleChoice, Prompt: "What changes after a delay?",
						Choices: []Choice{{ID: "A", Text: "The slope"}, {ID: "B", Text: "Nothing"}}, CorrectAnswer: "A",
						Media: []MediaReference{{AssetID: "plot"}}, ReservedForReview: testProblemReservation(true),
					},
				},
			}},
		}},
	}
	writeTestCourse(t, filepath.Join(directory, "course.json"), course)
	mediaPath := filepath.Join(directory, "plot.html")
	if err := os.WriteFile(mediaPath, []byte("<script>const slope = 1</script>"), 0o644); err != nil {
		t.Fatalf("WriteFile(media v1) error = %v", err)
	}
	service := NewService(NewStoreWithCourseRoot(dataRoot, courseRoot), stubPlanner{})
	before, err := service.servedContentVersion(course, "node", "kp", "problem")
	if err != nil {
		t.Fatalf("servedContentVersion(before) error = %v", err)
	}
	if err := os.WriteFile(mediaPath, []byte("<script>const slope = 22</script>"), 0o644); err != nil {
		t.Fatalf("WriteFile(media v2) error = %v", err)
	}
	after, err := service.servedContentVersion(course, "node", "kp", "problem")
	if err != nil {
		t.Fatalf("servedContentVersion(after) error = %v", err)
	}
	if before == after {
		t.Fatalf("media versions before=%q after=%q", before, after)
	}
}

func TestContentAnalyticsAndTriageHTTPRoutes(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	if err := service.ReportPage(PageReport{
		LearnerID: "learner", CourseID: "tmaw", NodeID: "active-learning",
		KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1",
		PageKind: "problem", Message: "wrong answer key",
	}); err != nil {
		t.Fatalf("ReportPage() error = %v", err)
	}
	signals, err := store.ContentSignals(ContentSignalFilter{Status: "open"})
	if err != nil || len(signals) != 1 {
		t.Fatalf("ContentSignals() = %+v, %v", signals, err)
	}
	handler := newAuthorizedTestHandler(t, service)
	analytics := httptest.NewRecorder()
	handler.ServeHTTP(analytics, httptest.NewRequest(http.MethodGet, "/analytics/content?course=tmaw", nil))
	if analytics.Code != http.StatusOK || !bytes.Contains(analytics.Body.Bytes(), []byte(`"needs_review":true`)) {
		t.Fatalf("analytics response = %d %s", analytics.Code, analytics.Body.String())
	}
	body, _ := json.Marshal(map[string]string{"status": "investigating"})
	triage := httptest.NewRecorder()
	handler.ServeHTTP(triage, httptest.NewRequest(http.MethodPatch, "/content-reports/"+string(signals[0].ID), bytes.NewReader(body)))
	if triage.Code != http.StatusOK {
		t.Fatalf("triage response = %d %s", triage.Code, triage.Body.String())
	}
	updated, err := store.ContentSignals(ContentSignalFilter{Status: "investigating"})
	if err != nil || len(updated) != 1 {
		t.Fatalf("investigating signals = %+v, %v", updated, err)
	}
}

func TestSubmittedAnswerStoresComputedContentVersion(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	if _, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", NodeID: "active-learning",
		KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1", Answer: "B",
	}); err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	metrics, err := store.ContentAnalytics(ContentAnalyticsFilter{ProblemID: "active-learning-core-mc1"})
	if err != nil || len(metrics) != 1 {
		t.Fatalf("ContentAnalytics() = %+v, %v", metrics, err)
	}
	if metrics[0].ContentVersion == legacyContentVersion || metrics[0].ContentVersion == "" {
		t.Fatalf("content version = %q", metrics[0].ContentVersion)
	}
}

func TestAnswerRejectsAssessmentChangedSinceItWasServed(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 7, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem() error = %v", err)
	}
	contextKey := contentContextKey("active-learning-core", "active-learning-core-mc1")
	servedVersion := work.ContentVersions[contextKey]
	if servedVersion == "" {
		t.Fatalf("served versions = %+v", work.ContentVersions)
	}
	course, err := service.Course("tmaw")
	if err != nil {
		t.Fatalf("Course() error = %v", err)
	}
	for nodeIndex := range course.Nodes {
		for pointIndex := range course.Nodes[nodeIndex].KnowledgePoints {
			for problemIndex := range course.Nodes[nodeIndex].KnowledgePoints[pointIndex].Problems {
				problem := &course.Nodes[nodeIndex].KnowledgePoints[pointIndex].Problems[problemIndex]
				if problem.ID == "active-learning-core-mc1" {
					problem.Prompt += " Edited while the page was open."
				}
			}
		}
	}
	writeTestCourse(t, filepath.Join(store.CourseRoot, "tmaw-test-fixture.json"), course)
	currentVersion, err := service.servedContentVersion(course, "active-learning", "active-learning-core", "active-learning-core-mc1")
	if err != nil {
		t.Fatalf("servedContentVersion(current) error = %v", err)
	}
	if currentVersion == servedVersion {
		t.Fatal("test edit did not change the current content version")
	}
	_, err = service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
		ProblemID: "active-learning-core-mc1", Answer: "B",
	})
	if err == nil || !strings.Contains(err.Error(), "reload") {
		t.Fatalf("SubmitAnswer() error = %v, want stale-content reload error", err)
	}
	metrics, err := store.ContentAnalytics(ContentAnalyticsFilter{ProblemID: "active-learning-core-mc1"})
	if err != nil || len(metrics) != 0 {
		t.Fatalf("ContentAnalytics() = %+v, %v", metrics, err)
	}
}
