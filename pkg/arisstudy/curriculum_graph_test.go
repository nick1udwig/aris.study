package arisstudy

import (
	"strings"
	"testing"
	"time"
)

func TestCurriculumGraphUsesReleaseQualifiedCapabilitiesAcrossCourses(t *testing.T) {
	foundations := curriculumTestCourse("foundations", "whole-number-addition")
	algebra := curriculumTestCourse("algebra", "linear-equations")
	foundationRef := curriculumCapabilityRef(foundations, "whole-number-addition")
	algebraRef := curriculumCapabilityRef(algebra, "linear-equations")
	algebra.CapabilityEdges = []CapabilityEdge{
		{From: foundationRef, To: algebraRef, Kind: EdgePrerequisite, MinimumLevel: CapabilityReadyToLayer, Weight: 1},
		{From: algebraRef, To: foundationRef, Kind: EdgeEncompassing, Weight: 0.8,
			CriterionMappings: []CriterionMapping{{FromCriterion: "correctness", ToCriterion: "correctness"}}},
	}
	history := curriculumTestCourse("history", "source-corroboration")

	graph, err := NewCurriculumGraph(map[ID]Course{foundations.ID: foundations, algebra.ID: algebra, history.ID: history})
	if err != nil {
		t.Fatal(err)
	}
	learner := NewLearnerProfile("learner")
	if frontier := graph.KnowledgeFrontier(learner, algebra.ID); len(frontier) != 0 {
		t.Fatalf("algebra frontier before external prerequisite = %v", frontier)
	}
	setTestNodeReady(&learner, foundations, "whole-number-addition", time.Now().UTC())
	if frontier := graph.KnowledgeFrontier(learner, algebra.ID); len(frontier) != 1 || frontier[0] != "linear-equations" {
		t.Fatalf("algebra frontier after external prerequisite = %v", frontier)
	}
	if weight := graph.EncompassedClosure(algebraRef)[foundationRef]; weight != 0.8 {
		t.Fatalf("cross-course encompassing weight = %v", weight)
	}
	if graph.courseComponent(algebra.ID)[NodeRef{CourseID: history.ID, NodeID: "source-corroboration"}] {
		t.Fatal("unrelated course should remain disconnected")
	}
}

func TestCurriculumGraphRejectsDanglingCapabilityEndpoint(t *testing.T) {
	course := curriculumTestCourse("algebra", "linear-equations")
	course.CapabilityEdges = []CapabilityEdge{{
		From: CapabilityRef{CourseID: "missing", ReleaseID: "missing@1", CapabilityID: "arithmetic"},
		To:   curriculumCapabilityRef(course, "linear-equations"), Kind: EdgePrerequisite, MinimumLevel: CapabilityReadyToLayer,
	}}
	_, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err == nil || !strings.Contains(err.Error(), "missing from capability") {
		t.Fatalf("dangling endpoint error = %v", err)
	}
}

func TestCurriculumGraphRejectsUnmappedEncompassingEvidence(t *testing.T) {
	course := curriculumTestCourse("course", "component", "synthesis")
	course.CapabilityEdges = []CapabilityEdge{{
		From: curriculumCapabilityRef(course, "synthesis"),
		To:   curriculumCapabilityRef(course, "component"),
		Kind: EdgeEncompassing, Weight: 0.7,
	}}
	_, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err == nil || !strings.Contains(err.Error(), "criterion_mappings") {
		t.Fatalf("missing mapping error = %v", err)
	}
}

func TestCurriculumGraphAllowsSameNodeIDAcrossCourses(t *testing.T) {
	first := curriculumTestCourse("first", "shared-node")
	second := curriculumTestCourse("second", "shared-node")
	graph, err := NewCurriculumGraph(map[ID]Course{first.ID: first, second.ID: second})
	if err != nil {
		t.Fatal(err)
	}
	if len(graph.Nodes) != 2 {
		t.Fatalf("qualified nodes = %d, want 2", len(graph.Nodes))
	}
}

func TestCurriculumGraphRejectsCapabilityPrerequisiteCycle(t *testing.T) {
	first := curriculumTestCourse("first", "first-node")
	second := curriculumTestCourse("second", "second-node")
	firstRef := curriculumCapabilityRef(first, "first-node")
	secondRef := curriculumCapabilityRef(second, "second-node")
	second.CapabilityEdges = []CapabilityEdge{
		{From: firstRef, To: secondRef, Kind: EdgePrerequisite, MinimumLevel: CapabilityReadyToLayer},
	}
	first.CapabilityEdges = []CapabilityEdge{
		{From: secondRef, To: firstRef, Kind: EdgePrerequisite, MinimumLevel: CapabilityReadyToLayer},
	}
	_, err := NewCurriculumGraph(map[ID]Course{first.ID: first, second.ID: second})
	if err == nil || !strings.Contains(err.Error(), "contains a cycle") {
		t.Fatalf("cycle error = %v", err)
	}
}

func TestLessonCompletionDoesNotGrantImplicitCapabilityCredit(t *testing.T) {
	foundations := curriculumTestCourse("foundations", "foundation")
	algebra := curriculumTestCourse("algebra", "synthesis")
	foundationRef := curriculumCapabilityRef(foundations, "foundation")
	algebraRef := curriculumCapabilityRef(algebra, "synthesis")
	algebra.CapabilityEdges = []CapabilityEdge{{From: algebraRef, To: foundationRef, Kind: EdgeEncompassing, Weight: 1,
		CriterionMappings: []CriterionMapping{{FromCriterion: "correctness", ToCriterion: "correctness"}}}}
	event, _ := NewEvent(EventLessonCompleted, "learner", algebra.ID, "session", "synthesis", LessonCompletedPayload{Correct: 1, Total: 1})
	profile, err := ReplayLearner("learner", map[ID]Course{foundations.ID: foundations, algebra.ID: algebra}, []Event{event})
	if err != nil {
		t.Fatal(err)
	}
	if len(profile.CapabilityState) != 0 {
		t.Fatalf("completion manufactured knowledge state: %+v", profile.CapabilityState)
	}
	if profile.ActivityProgress[ActivityRef{ID: lessonActivityID(algebra.ID, "synthesis"), Version: string(algebra.ReleaseID)}.QualifiedID()].Completions != 1 {
		t.Fatal("lesson completion was not recorded as activity progress")
	}
}

func TestEncompassingEvidenceRouteComposesCriterionMappingsAndWeights(t *testing.T) {
	course := curriculumTestCourse("course", "source", "middle", "target")
	course = withCurriculumTestEdges(course, []Edge{
		encompass("source", "middle", 0.8), encompass("middle", "target", 0.5),
	})
	graph, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		t.Fatal(err)
	}
	route, ok := graph.evidenceRoute(
		curriculumCapabilityRef(course, "source"), curriculumCapabilityRef(course, "target"),
	)
	if !ok || route.Weight != 0.4 || route.TargetToSource["correctness"] != "correctness" {
		t.Fatalf("composed evidence route = %+v, ok=%t", route, ok)
	}
}

func TestEfficientReviewSubsetUsesOneEncompassingTaskForDueCapabilities(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("course", "component-a", "component-b", "synthesis")
	course = withCurriculumTestEdges(course, []Edge{
		pre("component-a", "synthesis"), pre("component-b", "synthesis"),
		encompass("synthesis", "component-a", 1), encompass("synthesis", "component-b", 1),
	})
	graph, _ := NewGraph(course)
	curriculum, _ := NewCurriculumGraph(map[ID]Course{course.ID: course})
	profile := dueProfile(course, now, "component-a", "component-b", "synthesis")
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 7, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Type != QueueReview || items[0].NodeID != "synthesis" || len(items[0].ReviewOf) != 3 {
		t.Fatalf("selected items = %+v", items)
	}
}

func TestEfficientReviewSubsetCanUseFrontierLessonForFullCoverage(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("course", "component-a", "component-b", "synthesis")
	course = withCurriculumTestEdges(course, []Edge{
		pre("component-a", "synthesis"), pre("component-b", "synthesis"),
		encompass("synthesis", "component-a", 1), encompass("synthesis", "component-b", 1),
	})
	graph, _ := NewGraph(course)
	curriculum, _ := NewCurriculumGraph(map[ID]Course{course.ID: course})
	profile := dueProfile(course, now, "component-a", "component-b")
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 11, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Type != QueueLesson || items[0].NodeID != "synthesis" || len(items[0].ReviewOf) != 2 {
		t.Fatalf("selected items = %+v", items)
	}
}

func TestPartialEncompassingCoverageDoesNotReplaceRetrieval(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	course := curriculumTestCourse("course", "component-a", "advanced")
	course = withCurriculumTestEdges(course, []Edge{pre("component-a", "advanced"), encompass("advanced", "component-a", 0.7)})
	graph, _ := NewGraph(course)
	curriculum, _ := NewCurriculumGraph(map[ID]Course{course.ID: course})
	profile := dueProfile(course, now, "component-a")
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, 13, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Type != QueueReview || items[0].NodeID != "component-a" {
		t.Fatalf("selected items = %+v", items)
	}
}

func curriculumTestCourse(courseID ID, nodeIDs ...ID) Course {
	course := Course{ID: courseID, Title: string(courseID)}
	for _, nodeID := range nodeIDs {
		course.Nodes = append(course.Nodes, LessonNode{ID: nodeID, Title: string(nodeID), KnowledgePoints: []KnowledgePoint{{
			ID: nodeID + "-kp", Title: string(nodeID), Exposition: "Explanation", Example: "Worked example",
			Problems: []Problem{
				{ID: nodeID + "-problem", Type: ProblemMultipleChoice, Prompt: "Choose.", ReservedForReview: testProblemReservation(false)},
				{ID: nodeID + "-review", Type: ProblemMultipleChoice, Prompt: "Retrieve.", ReservedForReview: testProblemReservation(true)},
			},
		}}})
	}
	return finalizeTestCourse(course, ID(string(courseID)+"@test"))
}

func curriculumCapabilityRef(course Course, nodeID ID) CapabilityRef {
	definition, _ := lessonActivityForNode(course, nodeID)
	return definition.CapabilityTargets[0]
}

func withCurriculumTestEdges(course Course, edges []Edge) Course {
	for _, edge := range edges {
		minimum := CapabilityLevel("")
		if edge.Kind == EdgePrerequisite {
			minimum = CapabilityReadyToLayer
		}
		course.CapabilityEdges = append(course.CapabilityEdges, CapabilityEdge{
			From: curriculumCapabilityRef(course, edge.From), To: curriculumCapabilityRef(course, edge.To),
			Kind: edge.Kind, MinimumLevel: minimum, Weight: edge.Weight,
			CriterionMappings: func() []CriterionMapping {
				if edge.Kind == EdgeEncompassing {
					return []CriterionMapping{{FromCriterion: "correctness", ToCriterion: "correctness"}}
				}
				return nil
			}(),
			Metadata: edge.Metadata,
		})
	}
	return course
}

func dueProfile(course Course, now time.Time, nodeIDs ...ID) LearnerProfile {
	profile := NewLearnerProfile("learner")
	for _, nodeID := range nodeIDs {
		reference := curriculumCapabilityRef(course, nodeID)
		setTestCapabilityState(&profile, course, reference.CapabilityID, now.Add(-48*time.Hour), func(state *CapabilityState) {
			state.NextReviewAt = now
			state.ReviewIntervalHours = 24
		})
	}
	return profile
}
