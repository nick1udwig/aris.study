package aristutor

import (
	"strings"
	"testing"
	"time"
)

func TestTutorTrajectoryValidatesApplicationActions(t *testing.T) {
	course := MathAcademyWayCourse()
	trajectory := TutorTrajectory{
		Name:      "comparison",
		CourseID:  course.ID,
		LearnerID: "harness-learner",
		Events: []Event{{
			ID: "recent", Type: EventSessionStarted, LearnerID: "harness-learner", CourseID: course.ID,
		}},
		Steps: []TutorTrajectoryStep{
			{ID: "ask", Action: TutorHarnessAsk, NodeID: "active-learning", ScreenIndex: 0, Text: "Why is retrieval useful?"},
			{ID: "answer", Action: TutorHarnessAnswer, NodeID: "testing-effect", KnowledgePointID: "testing-effect-core", ProblemID: "testing-effect-core-q1", Text: "My attempt"},
		},
	}
	if err := trajectory.Validate(course); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	trajectory.Events[0].LearnerID = "another-learner"
	if err := trajectory.Validate(course); err == nil || !strings.Contains(err.Error(), "does not match trajectory learner") {
		t.Fatalf("Validate() cross-learner event error = %v", err)
	}
	trajectory.Events[0].LearnerID = trajectory.LearnerID

	trajectory.Steps[0].ScreenIndex = 3
	if err := trajectory.Validate(course); err == nil || !strings.Contains(err.Error(), "problem screen") {
		t.Fatalf("Validate() problem-screen error = %v", err)
	}
}

func TestRenderTutorHarnessHTMLAlignsModelsAndEscapesOutput(t *testing.T) {
	trajectory := TutorTrajectory{
		Name:     "Two model comparison",
		CourseID: "course",
		Steps: []TutorTrajectoryStep{{
			ID:     "clarify",
			Action: TutorHarnessAsk,
			Text:   "What does this mean?",
		}},
	}
	report := TutorHarnessReport{
		Name:        trajectory.Name,
		CourseID:    trajectory.CourseID,
		CourseTitle: "Course <One>",
		GeneratedAt: time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC),
		Trajectory:  trajectory,
		Models: []TutorHarnessModelResult{
			{Model: "model-a", Effort: "medium", Steps: []TutorHarnessStepResult{{StepID: "clarify", Action: TutorHarnessAsk, Input: trajectory.Steps[0].Text, Output: "First answer", Prompt: "first prompt", Raw: "first raw"}}},
			{Model: "model-b", Effort: "medium", Steps: []TutorHarnessStepResult{{StepID: "clarify", Action: TutorHarnessAsk, Input: trajectory.Steps[0].Text, Output: "<script>bad()</script>", Prompt: "second prompt", Raw: "second raw"}}},
		},
	}
	data, err := RenderTutorHarnessHTML(report)
	if err != nil {
		t.Fatalf("RenderTutorHarnessHTML() error = %v", err)
	}
	html := string(data)
	for _, expected := range []string{"model-a", "model-b", "First answer", "Prompt / raw chain", "first prompt", "second raw", `style="--models:2"`, "&lt;script&gt;bad()&lt;/script&gt;"} {
		if !strings.Contains(html, expected) {
			t.Fatalf("HTML missing %q", expected)
		}
	}
	if strings.Contains(html, "<script>bad()") {
		t.Fatal("HTML report did not escape model output")
	}
}
