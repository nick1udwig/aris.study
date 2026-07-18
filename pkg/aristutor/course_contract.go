package aristutor

import (
	"errors"
	"fmt"
	"sort"
)

// ValidateCourseContract enforces the only course-graph schema accepted by
// the runtime. Format conversion belongs in authoring tools, never in this
// package.
func ValidateCourseContract(course Course) error {
	if course.SchemaVersion != CourseSchemaVersion {
		return fmt.Errorf("unsupported course schema version %d (want %d)", course.SchemaVersion, CourseSchemaVersion)
	}
	if course.ReleaseID == "" {
		return errors.New("course release_id is required")
	}

	expectedCapabilities := map[ID]Capability{}
	nodeCapabilities := map[ID][]CapabilityRef{}
	for _, node := range course.Nodes {
		for _, knowledgePoint := range node.KnowledgePoints {
			if _, duplicate := expectedCapabilities[knowledgePoint.ID]; duplicate {
				return fmt.Errorf("knowledge point id %q is duplicated in course %q", knowledgePoint.ID, course.ID)
			}
			capability := Capability{
				Ref: CapabilityRef{
					CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: knowledgePoint.ID,
				},
				Type: CapabilityKnowledgePoint, Title: knowledgePoint.Title,
				RollupNode: NodeRef{CourseID: course.ID, NodeID: node.ID},
			}
			expectedCapabilities[knowledgePoint.ID] = capability
			nodeCapabilities[node.ID] = append(nodeCapabilities[node.ID], capability.Ref)
		}
	}
	if len(course.Capabilities) != len(expectedCapabilities) {
		return fmt.Errorf("course declares %d capabilities, want exactly %d for its knowledge points", len(course.Capabilities), len(expectedCapabilities))
	}
	seenCapabilities := map[ID]bool{}
	for _, capability := range course.Capabilities {
		id := capability.Ref.CapabilityID
		if id == "" {
			return errors.New("course capabilities require a capability_id")
		}
		if seenCapabilities[id] {
			return fmt.Errorf("duplicate course capability %q", id)
		}
		seenCapabilities[id] = true
		expected, ok := expectedCapabilities[id]
		if !ok {
			return fmt.Errorf("course capability %q does not name a knowledge point", id)
		}
		if capability.Ref != expected.Ref {
			return fmt.Errorf("course capability %q must be qualified as %q", id, expected.Ref.QualifiedID())
		}
		if capability.Type != expected.Type {
			return fmt.Errorf("course capability %q type must be %q", id, expected.Type)
		}
		if capability.Title != expected.Title {
			return fmt.Errorf("course capability %q title must match its knowledge point", id)
		}
		if capability.RollupNode != expected.RollupNode {
			return fmt.Errorf("course capability %q rollup_node must be %+v", id, expected.RollupNode)
		}
	}

	seenActivities := map[ID]bool{}
	lessonCount := map[ID]int{}
	for _, definition := range course.Activities {
		if err := definition.Validate(); err != nil {
			return fmt.Errorf("activity %q: %w", definition.ID, err)
		}
		if seenActivities[definition.ID] {
			return fmt.Errorf("duplicate course activity %q", definition.ID)
		}
		seenActivities[definition.ID] = true
		if definition.CourseID != course.ID || definition.ReleaseID != course.ReleaseID || definition.Version != string(course.ReleaseID) {
			return fmt.Errorf("activity %q must use course %q and release/version %q", definition.ID, course.ID, course.ReleaseID)
		}
		for _, target := range definition.CapabilityTargets {
			if expected, ok := expectedCapabilities[target.CapabilityID]; !ok || target != expected.Ref {
				return fmt.Errorf("activity %q targets capability %q outside this course release", definition.ID, target.QualifiedID())
			}
		}
		if definition.Kind != ActivityLesson {
			continue
		}
		if _, ok := nodeCapabilities[definition.NodeID]; !ok {
			return fmt.Errorf("lesson activity %q names unknown node %q", definition.ID, definition.NodeID)
		}
		wantID := lessonActivityID(course.ID, definition.NodeID)
		if definition.ID != wantID {
			return fmt.Errorf("lesson activity for node %q must use id %q", definition.NodeID, wantID)
		}
		if !sameCapabilityRefs(definition.CapabilityTargets, nodeCapabilities[definition.NodeID]) {
			return fmt.Errorf("lesson activity %q must target exactly its node capabilities", definition.ID)
		}
		lessonCount[definition.NodeID]++
	}
	for _, node := range course.Nodes {
		if lessonCount[node.ID] != 1 {
			return fmt.Errorf("node %q requires exactly one explicit lesson activity, got %d", node.ID, lessonCount[node.ID])
		}
	}
	return nil
}

func lessonActivityID(courseID, nodeID ID) ID {
	return ID(fmt.Sprintf("lesson:%s:%s", courseID, nodeID))
}

func lessonActivityForNode(course Course, nodeID ID) (ActivityDefinition, error) {
	want := lessonActivityID(course.ID, nodeID)
	for _, definition := range course.Activities {
		if definition.ID == want {
			return definition, nil
		}
	}
	return ActivityDefinition{}, fmt.Errorf("course %q has no lesson activity for node %q", course.ID, nodeID)
}

func sameCapabilityRefs(left, right []CapabilityRef) bool {
	if len(left) != len(right) {
		return false
	}
	left = append([]CapabilityRef(nil), left...)
	right = append([]CapabilityRef(nil), right...)
	sort.Slice(left, func(i, j int) bool { return left[i].QualifiedID() < left[j].QualifiedID() })
	sort.Slice(right, func(i, j int) bool { return right[i].QualifiedID() < right[j].QualifiedID() })
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
