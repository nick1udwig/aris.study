package aristutor

import (
	"strings"
	"testing"
	"time"
)

func TestCurriculumGraphConnectsCoursesWithoutRequiringOneGlobalComponent(t *testing.T) {
	foundations := curriculumTestCourse("foundations", "whole-number-addition")
	algebra := curriculumTestCourse("algebra", "linear-equations")
	algebra.InterCourseEdges = []InterCourseEdge{
		{
			From:   NodeRef{CourseID: foundations.ID, NodeID: "whole-number-addition"},
			To:     NodeRef{CourseID: algebra.ID, NodeID: "linear-equations"},
			Kind:   EdgePrerequisite,
			Weight: 1,
		},
		{
			From:   NodeRef{CourseID: algebra.ID, NodeID: "linear-equations"},
			To:     NodeRef{CourseID: foundations.ID, NodeID: "whole-number-addition"},
			Kind:   EdgeEncompassing,
			Weight: 0.8,
		},
	}
	history := curriculumTestCourse("history", "source-corroboration")

	graph, err := NewCurriculumGraph(map[ID]Course{
		foundations.ID: foundations,
		algebra.ID:     algebra,
		history.ID:     history,
	})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	learner := NewLearnerProfile("learner")
	if frontier := graph.KnowledgeFrontier(learner, algebra.ID); len(frontier) != 0 {
		t.Fatalf("algebra frontier before external prerequisite = %v, want none", frontier)
	}
	learner.Mastery["whole-number-addition"] = MasteryRecord{IsMastered: true}
	frontier := graph.KnowledgeFrontier(learner, algebra.ID)
	if len(frontier) != 1 || frontier[0] != "linear-equations" {
		t.Fatalf("algebra frontier after external prerequisite = %v", frontier)
	}
	if weight := graph.EncompassedClosure("linear-equations")["whole-number-addition"]; weight != 0.8 {
		t.Fatalf("cross-course encompassing weight = %v, want 0.8", weight)
	}
	if graph.courseComponent(algebra.ID)[NodeRef{CourseID: history.ID, NodeID: "source-corroboration"}] {
		t.Fatal("unrelated history course should remain a disconnected component")
	}
}

func TestCurriculumGraphRejectsDanglingCrossCourseEndpoint(t *testing.T) {
	course := curriculumTestCourse("algebra", "linear-equations")
	course.InterCourseEdges = []InterCourseEdge{{
		From: NodeRef{CourseID: "missing-course", NodeID: "arithmetic"},
		To:   NodeRef{CourseID: course.ID, NodeID: "linear-equations"},
		Kind: EdgePrerequisite,
	}}
	_, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err == nil || !strings.Contains(err.Error(), "missing from node") {
		t.Fatalf("NewCurriculumGraph() dangling endpoint error = %v", err)
	}
}

func TestCurriculumGraphRejectsNodeIDCollisionAcrossCourses(t *testing.T) {
	first := curriculumTestCourse("first", "shared-node")
	second := curriculumTestCourse("second", "shared-node")
	_, err := NewCurriculumGraph(map[ID]Course{first.ID: first, second.ID: second})
	if err == nil || !strings.Contains(err.Error(), "catalog-wide unique node IDs") {
		t.Fatalf("NewCurriculumGraph() collision error = %v", err)
	}
}

func TestCurriculumGraphRejectsCrossCoursePrerequisiteCycle(t *testing.T) {
	first := curriculumTestCourse("first", "first-node")
	second := curriculumTestCourse("second", "second-node")
	second.InterCourseEdges = []InterCourseEdge{
		{From: NodeRef{CourseID: first.ID, NodeID: "first-node"}, To: NodeRef{CourseID: second.ID, NodeID: "second-node"}, Kind: EdgePrerequisite},
		{From: NodeRef{CourseID: second.ID, NodeID: "second-node"}, To: NodeRef{CourseID: first.ID, NodeID: "first-node"}, Kind: EdgePrerequisite},
	}
	_, err := NewCurriculumGraph(map[ID]Course{first.ID: first, second.ID: second})
	if err == nil || !strings.Contains(err.Error(), "contains a cycle") {
		t.Fatalf("NewCurriculumGraph() cycle error = %v", err)
	}
}

func TestCrossCourseEncompassingEdgeGrantsImplicitReviewCredit(t *testing.T) {
	foundations := curriculumTestCourse("foundations", "whole-number-addition")
	algebra := curriculumTestCourse("algebra", "linear-equations")
	algebra.InterCourseEdges = []InterCourseEdge{{
		From:   NodeRef{CourseID: algebra.ID, NodeID: "linear-equations"},
		To:     NodeRef{CourseID: foundations.ID, NodeID: "whole-number-addition"},
		Kind:   EdgeEncompassing,
		Weight: 0.8,
	}}
	courses := map[ID]Course{foundations.ID: foundations, algebra.ID: algebra}
	foundationEvent, err := NewEvent(EventLessonCompleted, "learner", foundations.ID, "session", "whole-number-addition", LessonCompletedPayload{Correct: 1, Total: 1})
	if err != nil {
		t.Fatalf("NewEvent() foundation error = %v", err)
	}
	algebraEvent, err := NewEvent(EventLessonCompleted, "learner", algebra.ID, "session", "linear-equations", LessonCompletedPayload{Correct: 1, Total: 1})
	if err != nil {
		t.Fatalf("NewEvent() algebra error = %v", err)
	}
	algebraEvent.At = foundationEvent.At.Add(24 * time.Hour)
	profile, err := ReplayLearner("learner", courses, []Event{foundationEvent, algebraEvent})
	if err != nil {
		t.Fatalf("ReplayLearner() error = %v", err)
	}
	if profile.Reviews["whole-number-addition"].ImplicitReps <= 0 {
		t.Fatalf("foundation review = %+v, want cross-course implicit credit", profile.Reviews["whole-number-addition"])
	}
}

func TestEfficientReviewSubsetUsesOneEncompassingTaskForThreeDueTopics(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("course", "component-a", "component-b", "synthesis")
	course.Edges = []Edge{
		{From: "component-a", To: "synthesis", Kind: EdgePrerequisite},
		{From: "component-b", To: "synthesis", Kind: EdgePrerequisite},
		{From: "synthesis", To: "component-a", Kind: EdgeEncompassing, Weight: 1},
		{From: "synthesis", To: "component-b", Kind: EdgeEncompassing, Weight: 1},
	}
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatalf("NewGraph() error = %v", err)
	}
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatalf("NewCurriculumGraph() error = %v", err)
	}
	profile := dueProfile(now, "component-a", "component-b", "synthesis")
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 7, 5)
	if err != nil {
		t.Fatalf("selectLocalQueueItems() error = %v", err)
	}
	if len(items) != 1 || items[0].Type != QueueReview || items[0].NodeID != "synthesis" {
		t.Fatalf("selected items = %+v, want one synthesis review", items)
	}
	if got := strings.Join(idsToStrings(items[0].ReviewOf), ","); got != "component-a,component-b,synthesis" {
		t.Fatalf("synthesis ReviewOf = %v", items[0].ReviewOf)
	}
}

func TestEfficientReviewSubsetLetsExtremeOverdueRiskBeatWeakCompression(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("course", "foundation", "advanced")
	course.Edges = []Edge{{From: "advanced", To: "foundation", Kind: EdgeEncompassing, Weight: 0.4}}
	graph, _ := NewGraph(course)
	curriculum, _ := NewCurriculumGraph(map[ID]Course{course.ID: course})
	profile := dueProfile(now, "foundation", "advanced")
	foundation := profile.Reviews["foundation"]
	foundation.IntervalHours = 24
	foundation.DueAt = now.Add(-30 * 24 * time.Hour)
	profile.Reviews["foundation"] = foundation
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@test", CapabilityID: "foundation-kp"}
	record := profile.CapabilityMastery[reference.QualifiedID()]
	record.NextReviewAt = foundation.DueAt
	profile.CapabilityMastery[reference.QualifiedID()] = record
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 9, 1)
	if err != nil {
		t.Fatalf("selectLocalQueueItems() error = %v", err)
	}
	if len(items) != 1 || items[0].NodeID != "foundation" {
		t.Fatalf("selected items = %+v, want the severely overdue direct retrieval", items)
	}
}

func TestEfficientReviewSubsetCanUseFrontierLessonToCompressDueReviews(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("course", "component-a", "component-b", "synthesis")
	course.Edges = []Edge{
		{From: "component-a", To: "synthesis", Kind: EdgePrerequisite},
		{From: "component-b", To: "synthesis", Kind: EdgePrerequisite},
		{From: "synthesis", To: "component-a", Kind: EdgeEncompassing, Weight: 1},
		{From: "synthesis", To: "component-b", Kind: EdgeEncompassing, Weight: 1},
	}
	graph, _ := NewGraph(course)
	curriculum, _ := NewCurriculumGraph(map[ID]Course{course.ID: course})
	profile := dueProfile(now, "component-a", "component-b")
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 11, 1)
	if err != nil {
		t.Fatalf("selectLocalQueueItems() error = %v", err)
	}
	if len(items) != 1 || items[0].Type != QueueLesson || items[0].NodeID != "synthesis" {
		t.Fatalf("selected items = %+v, want frontier synthesis lesson", items)
	}
	if len(items[0].ReviewOf) != 2 {
		t.Fatalf("frontier lesson ReviewOf = %v, want both due components", items[0].ReviewOf)
	}
}

func TestPartialEncompassingCoverageDoesNotReplaceExplicitReview(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("course", "component-a", "component-b", "advanced")
	course.Edges = []Edge{
		{From: "component-a", To: "advanced", Kind: EdgePrerequisite},
		{From: "component-b", To: "advanced", Kind: EdgePrerequisite},
		{From: "advanced", To: "component-a", Kind: EdgeEncompassing, Weight: 0.7},
		{From: "advanced", To: "component-b", Kind: EdgeEncompassing, Weight: 0.7},
	}
	graph, _ := NewGraph(course)
	curriculum, _ := NewCurriculumGraph(map[ID]Course{course.ID: course})
	profile := dueProfile(now, "component-a", "component-b")
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 13, 1)
	if err != nil {
		t.Fatalf("selectLocalQueueItems() error = %v", err)
	}
	if len(items) != 1 || items[0].Type != QueueReview {
		t.Fatalf("selected items = %+v, want explicit retrieval instead of partial encompassing lesson", items)
	}
}

func curriculumTestCourse(courseID ID, nodeIDs ...ID) Course {
	course := Course{ID: courseID, Title: string(courseID)}
	for _, nodeID := range nodeIDs {
		course.Nodes = append(course.Nodes, LessonNode{
			ID:    nodeID,
			Title: string(nodeID),
			KnowledgePoints: []KnowledgePoint{{
				ID:         nodeID + "-kp",
				Title:      string(nodeID),
				Exposition: "Explanation",
				Example:    "Worked example",
				Problems: []Problem{
					{
						ID:                nodeID + "-problem",
						Type:              ProblemMultipleChoice,
						Prompt:            "Choose the result.",
						ReservedForReview: testProblemReservation(false),
					},
					{
						ID:                nodeID + "-review",
						Type:              ProblemMultipleChoice,
						Prompt:            "Choose the result after a delay.",
						ReservedForReview: testProblemReservation(true),
					},
				},
			}},
		})
	}
	return course
}

func dueProfile(now time.Time, nodeIDs ...ID) LearnerProfile {
	profile := NewLearnerProfile("learner")
	for _, nodeID := range nodeIDs {
		profile.Mastery[nodeID] = MasteryRecord{IsMastered: true, UpdatedAt: now.Add(-48 * time.Hour)}
		profile.Reviews[nodeID] = ReviewRecord{NodeID: nodeID, DueAt: now, IntervalHours: 24}
		reference := CapabilityRef{CourseID: "course", ReleaseID: "course@test", CapabilityID: nodeID + "-kp"}
		profile.CapabilityMastery[reference.QualifiedID()] = CapabilityMasteryRecord{
			Capability: reference, RollupNode: NodeRef{CourseID: "course", NodeID: nodeID},
			EligibleEvidenceCount: 1, Certified: true, NextReviewAt: now,
			LastObservedAt: now.Add(-48 * time.Hour), LastIndependentAt: now.Add(-48 * time.Hour),
		}
	}
	return profile
}

func idsToStrings(ids []ID) []string {
	result := make([]string, len(ids))
	for index, id := range ids {
		result[index] = string(id)
	}
	return result
}
