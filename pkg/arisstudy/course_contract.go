package arisstudy

import (
	"errors"
	"fmt"
	"math"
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
		nodeCapabilities[node.ID] = []CapabilityRef{}
		for _, knowledgePoint := range node.KnowledgePoints {
			if len(knowledgePoint.Problems) == 0 {
				continue
			}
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
		if len(capability.Criteria) == 0 {
			return fmt.Errorf("course capability %q requires authored criteria", id)
		}
		seenCriteria := map[ID]bool{}
		for _, criterion := range capability.Criteria {
			if criterion.ID == "" || criterion.Title == "" || criterion.Description == "" ||
				math.IsNaN(criterion.MinimumScore) || criterion.MinimumScore <= 0 || criterion.MinimumScore > 1 {
				return fmt.Errorf("course capability %q contains an invalid criterion", id)
			}
			if seenCriteria[criterion.ID] {
				return fmt.Errorf("course capability %q repeats criterion %q", id, criterion.ID)
			}
			seenCriteria[criterion.ID] = true
		}
		if err := validateCapabilityEvidencePolicy(capability.EvidencePolicy); err != nil {
			return fmt.Errorf("course capability %q: %w", id, err)
		}
	}

	seenEdges := map[string]bool{}
	for index, edge := range course.CapabilityEdges {
		if err := validateCapabilityRef(edge.From); err != nil {
			return fmt.Errorf("capability_edges[%d] from: %w", index, err)
		}
		if err := validateCapabilityRef(edge.To); err != nil {
			return fmt.Errorf("capability_edges[%d] to: %w", index, err)
		}
		if edge.From == edge.To {
			return fmt.Errorf("capability_edges[%d] is a self edge", index)
		}
		if edge.From.CourseID == course.ID {
			if expected, ok := expectedCapabilities[edge.From.CapabilityID]; !ok || expected.Ref != edge.From {
				return fmt.Errorf("capability_edges[%d] references unknown local from capability %q", index, edge.From.QualifiedID())
			}
		}
		if edge.To.CourseID == course.ID {
			if expected, ok := expectedCapabilities[edge.To.CapabilityID]; !ok || expected.Ref != edge.To {
				return fmt.Errorf("capability_edges[%d] references unknown local to capability %q", index, edge.To.QualifiedID())
			}
		}
		if edge.From.CourseID != course.ID && edge.To.CourseID != course.ID {
			return fmt.Errorf("capability_edges[%d] must include the declaring course", index)
		}
		var fromCapability, toCapability *Capability
		if edge.From.CourseID == course.ID {
			value := courseCapabilityByRef(course, edge.From)
			fromCapability = &value
		}
		if edge.To.CourseID == course.ID {
			value := courseCapabilityByRef(course, edge.To)
			toCapability = &value
		}
		switch edge.Kind {
		case EdgePrerequisite:
			if edge.To.CourseID != course.ID {
				return fmt.Errorf("capability_edges[%d] cross-course prerequisite must be declared by its dependent course", index)
			}
			if edge.MinimumLevel == "" {
				return fmt.Errorf("capability_edges[%d] prerequisite must declare minimum_level", index)
			}
			if !validCapabilityLevel(edge.MinimumLevel) {
				return fmt.Errorf("capability_edges[%d] has invalid minimum_level %q", index, edge.MinimumLevel)
			}
		case EdgeAssociation:
			if edge.MinimumLevel != "" {
				return fmt.Errorf("capability_edges[%d] only prerequisite edges may declare minimum_level", index)
			}
			if edge.From.CourseID != edge.To.CourseID {
				owner := edge.From.CourseID
				if edge.To.CourseID < owner {
					owner = edge.To.CourseID
				}
				if course.ID != owner {
					return fmt.Errorf("capability_edges[%d] cross-course association must be declared by course %q", index, owner)
				}
			}
		case EdgeEncompassing:
			if edge.MinimumLevel != "" {
				return fmt.Errorf("capability_edges[%d] only prerequisite edges may declare minimum_level", index)
			}
			if edge.From.CourseID != course.ID {
				return fmt.Errorf("capability_edges[%d] cross-course encompassing edge must be declared by its richer source course", index)
			}
		default:
			return fmt.Errorf("capability_edges[%d] has unknown kind %q", index, edge.Kind)
		}
		if err := validateCriterionMappings(edge, fromCapability, toCapability); err != nil {
			return fmt.Errorf("capability_edges[%d]: %w", index, err)
		}
		if edge.Weight < 0 || (edge.Kind == EdgeEncompassing && edge.Weight > 1) {
			return fmt.Errorf("capability_edges[%d] has invalid weight %g", index, edge.Weight)
		}
		key := capabilityEdgeKey(edge)
		if seenEdges[key] {
			return fmt.Errorf("capability_edges[%d] duplicates an earlier edge", index)
		}
		seenEdges[key] = true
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
		for _, requirement := range definition.PrerequisiteCapabilities {
			if requirement.Capability.CourseID == course.ID {
				if expected, ok := expectedCapabilities[requirement.Capability.CapabilityID]; !ok || expected.Ref != requirement.Capability {
					return fmt.Errorf("activity %q requires unknown local capability %q", definition.ID, requirement.Capability.QualifiedID())
				}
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

func validateCapabilityEvidencePolicy(policy CapabilityEvidencePolicy) error {
	if policy.MinimumReadyObservations < 1 || policy.MinimumIndependentConfirmations < 1 {
		return errors.New("evidence policy observation counts must be positive")
	}
	values := []float64{
		policy.MinimumAcquisition, policy.MinimumConfidence, policy.MinimumRetention,
		policy.MinimumTransfer, policy.MinimumFluency,
	}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 || value > 1 {
			return errors.New("evidence policy thresholds must be in (0, 1]")
		}
	}
	return nil
}

func validCapabilityLevel(level CapabilityLevel) bool {
	switch level {
	case CapabilityReadyToLayer, CapabilityIndependentlyConfirmed, CapabilityDurable, CapabilityAutomatic:
		return true
	default:
		return false
	}
}

func courseCapabilityByRef(course Course, reference CapabilityRef) Capability {
	for _, capability := range course.Capabilities {
		if capability.Ref == reference {
			return capability
		}
	}
	return Capability{}
}

func validateCriterionMappings(edge CapabilityEdge, fromCapability, toCapability *Capability) error {
	if edge.Kind != EdgeEncompassing {
		if len(edge.CriterionMappings) != 0 {
			return errors.New("only encompassing edges may declare criterion_mappings")
		}
		return nil
	}
	if len(edge.CriterionMappings) == 0 {
		return errors.New("encompassing edge requires criterion_mappings")
	}
	fromCriteria := map[ID]bool{}
	toCriteria := map[ID]bool{}
	if fromCapability != nil {
		for _, criterion := range fromCapability.Criteria {
			fromCriteria[criterion.ID] = true
		}
	}
	if toCapability != nil {
		for _, criterion := range toCapability.Criteria {
			toCriteria[criterion.ID] = true
		}
	}
	seenTo := map[ID]bool{}
	for _, mapping := range edge.CriterionMappings {
		if mapping.FromCriterion == "" || mapping.ToCriterion == "" {
			return errors.New("criterion mappings require from_criterion and to_criterion")
		}
		if seenTo[mapping.ToCriterion] {
			return fmt.Errorf("criterion mapping repeats target criterion %q", mapping.ToCriterion)
		}
		seenTo[mapping.ToCriterion] = true
		if fromCapability != nil && !fromCriteria[mapping.FromCriterion] {
			return fmt.Errorf("criterion mapping references unknown source criterion %q", mapping.FromCriterion)
		}
		if toCapability != nil && !toCriteria[mapping.ToCriterion] {
			return fmt.Errorf("criterion mapping references unknown target criterion %q", mapping.ToCriterion)
		}
	}
	if toCapability != nil && len(seenTo) != len(toCapability.Criteria) {
		return errors.New("criterion mappings must cover every target criterion exactly once")
	}
	return nil
}

func capabilityEdgeKey(edge CapabilityEdge) string {
	from, to := edge.From.QualifiedID(), edge.To.QualifiedID()
	if edge.Kind == EdgeAssociation && to < from {
		from, to = to, from
	}
	return string(edge.Kind) + "\x00" + from + "\x00" + to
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
