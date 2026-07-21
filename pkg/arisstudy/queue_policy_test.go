package arisstudy

import (
	"testing"
	"time"
)

func TestActionableQueuePolicyExcludesOrdinaryWorkDuringDiagnostic(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	learner := NewLearnerProfile("learner")
	learner.Diagnostics[course.ID] = DiagnosticRecord{
		CourseID: course.ID,
		Status:   "active",
		Tested:   map[ID]bool{},
		Passed:   map[ID]bool{},
	}
	queue := LessonQueue{
		ID: "queue", CourseID: course.ID, ReleaseID: course.ReleaseID,
		CreatedAt: time.Now(),
		Items: []QueueItem{
			{Type: QueueLesson, NodeID: "active-learning"},
			{Type: QueueDiagnostic, NodeID: "testing-effect"},
		},
	}
	items := actionableQueueItems(queue, learner, graph, time.Now(), false)
	if len(items) != 1 || items[0].Type != QueueDiagnostic || items[0].NodeID != "testing-effect" {
		t.Fatalf("actionable items during diagnostic = %+v, want only diagnostic work", items)
	}

	diagnostic := learner.Diagnostics[course.ID]
	diagnostic.Status = "cancelled"
	learner.Diagnostics[course.ID] = diagnostic
	items = actionableQueueItems(queue, learner, graph, time.Now(), false)
	if len(items) != 1 || items[0].Type != QueueLesson || items[0].NodeID != "active-learning" {
		t.Fatalf("actionable items after diagnostic = %+v, want ordinary lesson", items)
	}
}
