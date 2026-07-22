package arisstudy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// CurriculumGraph assembles every loaded course into one graph while retaining
// qualified node references at course boundaries. Independent subjects simply
// form separate connected components.
type CurriculumGraph struct {
	Courses                  map[ID]Course
	Nodes                    map[NodeRef]LessonNode
	CourseNodes              map[ID][]NodeRef
	Capabilities             map[CapabilityRef]Capability
	IncomingRequirements     map[CapabilityRef][]CapabilityRequirement
	CapabilityPrerequisites  map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge
	CapabilityPostrequisites map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge
	CapabilityAssociations   map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge
	CapabilityEncompasses    map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge
	CapabilityEncompassedBy  map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge
	Prerequisites            map[NodeRef]map[NodeRef]curriculumEdge
	Postrequisites           map[NodeRef]map[NodeRef]curriculumEdge
	Associations             map[NodeRef]map[NodeRef]curriculumEdge
	Encompasses              map[NodeRef]map[NodeRef]curriculumEdge
	EncompassedBy            map[NodeRef]map[NodeRef]curriculumEdge
}

type capabilityCurriculumEdge struct {
	From              CapabilityRef
	To                CapabilityRef
	Kind              EdgeKind
	MinimumLevel      CapabilityLevel
	Weight            float64
	CriterionMappings []CriterionMapping
	Metadata          map[string]any
}

type curriculumEdge struct {
	From     NodeRef
	To       NodeRef
	Kind     EdgeKind
	Weight   float64
	Metadata map[string]any
}

func NewCurriculumGraph(courses map[ID]Course) (*CurriculumGraph, error) {
	g := &CurriculumGraph{
		Courses:                  make(map[ID]Course, len(courses)),
		Nodes:                    map[NodeRef]LessonNode{},
		CourseNodes:              map[ID][]NodeRef{},
		Capabilities:             map[CapabilityRef]Capability{},
		IncomingRequirements:     map[CapabilityRef][]CapabilityRequirement{},
		CapabilityPrerequisites:  map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge{},
		CapabilityPostrequisites: map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge{},
		CapabilityAssociations:   map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge{},
		CapabilityEncompasses:    map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge{},
		CapabilityEncompassedBy:  map[CapabilityRef]map[CapabilityRef]capabilityCurriculumEdge{},
		Prerequisites:            map[NodeRef]map[NodeRef]curriculumEdge{},
		Postrequisites:           map[NodeRef]map[NodeRef]curriculumEdge{},
		Associations:             map[NodeRef]map[NodeRef]curriculumEdge{},
		Encompasses:              map[NodeRef]map[NodeRef]curriculumEdge{},
		EncompassedBy:            map[NodeRef]map[NodeRef]curriculumEdge{},
	}

	courseIDs := make([]ID, 0, len(courses))
	for courseID := range courses {
		courseIDs = append(courseIDs, courseID)
	}
	sortIDs(courseIDs)
	for _, courseID := range courseIDs {
		course := courses[courseID]
		if course.ID == "" {
			return nil, errors.New("curriculum contains course with empty id")
		}
		if course.ID != courseID {
			return nil, fmt.Errorf("course map key %q does not match course id %q", courseID, course.ID)
		}
		if _, err := NewGraph(course); err != nil {
			return nil, fmt.Errorf("course %q: %w", course.ID, err)
		}
		g.Courses[course.ID] = course
		for _, node := range course.Nodes {
			ref := NodeRef{CourseID: course.ID, NodeID: node.ID}
			g.Nodes[ref] = node
			g.CourseNodes[course.ID] = append(g.CourseNodes[course.ID], ref)
			g.Prerequisites[ref] = map[NodeRef]curriculumEdge{}
			g.Postrequisites[ref] = map[NodeRef]curriculumEdge{}
			g.Associations[ref] = map[NodeRef]curriculumEdge{}
			g.Encompasses[ref] = map[NodeRef]curriculumEdge{}
			g.EncompassedBy[ref] = map[NodeRef]curriculumEdge{}
		}
		for _, capability := range course.Capabilities {
			if _, exists := g.Capabilities[capability.Ref]; exists {
				return nil, fmt.Errorf("duplicate capability %q", capability.Ref.QualifiedID())
			}
			g.Capabilities[capability.Ref] = capability
			g.IncomingRequirements[capability.Ref] = []CapabilityRequirement{}
			g.CapabilityPrerequisites[capability.Ref] = map[CapabilityRef]capabilityCurriculumEdge{}
			g.CapabilityPostrequisites[capability.Ref] = map[CapabilityRef]capabilityCurriculumEdge{}
			g.CapabilityAssociations[capability.Ref] = map[CapabilityRef]capabilityCurriculumEdge{}
			g.CapabilityEncompasses[capability.Ref] = map[CapabilityRef]capabilityCurriculumEdge{}
			g.CapabilityEncompassedBy[capability.Ref] = map[CapabilityRef]capabilityCurriculumEdge{}
		}
	}

	seen := map[string]bool{}
	for _, courseID := range courseIDs {
		course := courses[courseID]
		for index, edge := range course.CapabilityEdges {
			if err := g.addCapabilityEdge(capabilityCurriculumEdge{
				From: edge.From, To: edge.To, Kind: edge.Kind, MinimumLevel: edge.MinimumLevel,
				Weight: edge.Weight, CriterionMappings: edge.CriterionMappings, Metadata: edge.Metadata,
			}, seen); err != nil {
				return nil, fmt.Errorf("course %q capability_edges[%d]: %w", course.ID, index, err)
			}
		}
	}
	if cycle := g.capabilityPrerequisiteCycle(); len(cycle) > 0 {
		parts := make([]string, len(cycle))
		for index, ref := range cycle {
			parts[index] = ref.QualifiedID()
		}
		return nil, fmt.Errorf("curriculum prerequisite graph contains a cycle involving %s", strings.Join(parts, ", "))
	}
	return g, nil
}

func (g *CurriculumGraph) addCapabilityEdge(edge capabilityCurriculumEdge, seen map[string]bool) error {
	fromCapability, fromOK := g.Capabilities[edge.From]
	toCapability, toOK := g.Capabilities[edge.To]
	if !fromOK {
		return fmt.Errorf("references missing from capability %q", edge.From.QualifiedID())
	}
	if !toOK {
		return fmt.Errorf("references missing to capability %q", edge.To.QualifiedID())
	}
	if edge.From == edge.To {
		return errors.New("self edge is not allowed")
	}
	if err := validateCriterionMappings(CapabilityEdge{
		From: edge.From, To: edge.To, Kind: edge.Kind, MinimumLevel: edge.MinimumLevel,
		Weight: edge.Weight, CriterionMappings: edge.CriterionMappings,
	}, &fromCapability, &toCapability); err != nil {
		return err
	}
	if edge.Weight == 0 {
		edge.Weight = 1
	}
	if edge.Weight < 0 || (edge.Kind == EdgeEncompassing && edge.Weight > 1) {
		return errors.New("invalid capability edge weight")
	}
	key := capabilityEdgeKey(CapabilityEdge{From: edge.From, To: edge.To, Kind: edge.Kind})
	if seen[key] {
		return fmt.Errorf("duplicate %s edge %q -> %q", edge.Kind, edge.From.QualifiedID(), edge.To.QualifiedID())
	}
	seen[key] = true
	switch edge.Kind {
	case EdgePrerequisite:
		g.CapabilityPostrequisites[edge.From][edge.To] = edge
		g.CapabilityPrerequisites[edge.To][edge.From] = edge
		g.IncomingRequirements[edge.To] = append(g.IncomingRequirements[edge.To], CapabilityRequirement{
			Capability: edge.From, MinimumLevel: edge.MinimumLevel,
		})
	case EdgeAssociation:
		g.CapabilityAssociations[edge.From][edge.To] = edge
		reverse := edge
		reverse.From, reverse.To = edge.To, edge.From
		g.CapabilityAssociations[edge.To][edge.From] = reverse
	case EdgeEncompassing:
		g.CapabilityEncompasses[edge.From][edge.To] = edge
		g.CapabilityEncompassedBy[edge.To][edge.From] = edge
	default:
		return fmt.Errorf("unknown edge kind %q", edge.Kind)
	}

	fromNode, toNode := fromCapability.RollupNode, toCapability.RollupNode
	if fromNode == toNode {
		return nil
	}
	return g.addEdge(curriculumEdge{
		From: fromNode, To: toNode, Kind: edge.Kind, Weight: edge.Weight, Metadata: edge.Metadata,
	}, map[string]bool{})
}

func (g *CurriculumGraph) addEdge(edge curriculumEdge, seen map[string]bool) error {
	if _, ok := g.Nodes[edge.From]; !ok {
		return fmt.Errorf("references missing from node %s", refLabel(edge.From))
	}
	if _, ok := g.Nodes[edge.To]; !ok {
		return fmt.Errorf("references missing to node %s", refLabel(edge.To))
	}
	if edge.From == edge.To {
		return errors.New("self edge is not allowed")
	}
	if edge.Weight == 0 {
		edge.Weight = 1
	}
	if edge.Weight < 0 {
		return errors.New("weight must be positive")
	}
	if edge.Kind == EdgeEncompassing && edge.Weight > 1 {
		return errors.New("encompassing weight must be at most 1")
	}
	key := curriculumEdgeKey(edge)
	if seen[key] {
		return fmt.Errorf("duplicate %s edge %s -> %s", edge.Kind, refLabel(edge.From), refLabel(edge.To))
	}
	seen[key] = true
	return g.indexEdge(edge)
}

func (g *CurriculumGraph) indexEdge(edge curriculumEdge) error {
	switch edge.Kind {
	case EdgePrerequisite:
		g.Postrequisites[edge.From][edge.To] = edge
		g.Prerequisites[edge.To][edge.From] = edge
	case EdgeAssociation:
		g.Associations[edge.From][edge.To] = edge
		reverse := edge
		reverse.From, reverse.To = edge.To, edge.From
		g.Associations[edge.To][edge.From] = reverse
	case EdgeEncompassing:
		g.Encompasses[edge.From][edge.To] = edge
		g.EncompassedBy[edge.To][edge.From] = edge
	default:
		return fmt.Errorf("unknown edge kind %q", edge.Kind)
	}
	return nil
}

func curriculumEdgeKey(edge curriculumEdge) string {
	from, to := refKey(edge.From), refKey(edge.To)
	if edge.Kind == EdgeAssociation && to < from {
		from, to = to, from
	}
	return string(edge.Kind) + "\x00" + from + "\x00" + to
}

func refKey(ref NodeRef) string {
	return string(ref.CourseID) + "\x00" + string(ref.NodeID)
}

func refLabel(ref NodeRef) string {
	return fmt.Sprintf("%q/%q", ref.CourseID, ref.NodeID)
}

func (g *CurriculumGraph) capabilityPrerequisiteCycle() []CapabilityRef {
	indegree := make(map[CapabilityRef]int, len(g.Capabilities))
	for ref := range g.Capabilities {
		indegree[ref] = len(g.CapabilityPrerequisites[ref])
	}
	queue := make([]CapabilityRef, 0, len(indegree))
	for ref, degree := range indegree {
		if degree == 0 {
			queue = append(queue, ref)
		}
	}
	sortCapabilityRefs(queue)
	processed := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		processed++
		for next := range g.CapabilityPostrequisites[current] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
				sortCapabilityRefs(queue)
			}
		}
	}
	if processed == len(indegree) {
		return nil
	}
	var blocked []CapabilityRef
	for ref, degree := range indegree {
		if degree > 0 {
			blocked = append(blocked, ref)
		}
	}
	sortCapabilityRefs(blocked)
	return blocked
}

func (g *CurriculumGraph) Node(courseID, nodeID ID) (NodeRef, LessonNode, bool) {
	ref := NodeRef{CourseID: courseID, NodeID: nodeID}
	node, ok := g.Nodes[ref]
	return ref, node, ok
}

func (g *CurriculumGraph) KnowledgeFrontier(profile LearnerProfile, courseID ID) []ID {
	course, ok := g.Courses[courseID]
	if !ok {
		return nil
	}
	var frontier []ID
	for _, ref := range g.CourseNodes[courseID] {
		if nodeProgressionSatisfied(nodeLearningState(course, ref.NodeID, profile)) {
			continue
		}
		definition, err := lessonActivityForNode(course, ref.NodeID)
		if err == nil && activityPrerequisitesSatisfied(profile, definition, g.IncomingRequirements) {
			frontier = append(frontier, ref.NodeID)
		}
	}
	sortIDs(frontier)
	return frontier
}

func (g *CurriculumGraph) DueReviewIDs(profile LearnerProfile, courseID ID, now time.Time) []ID {
	var due []ID
	for _, ref := range g.CourseNodes[courseID] {
		course := g.Courses[ref.CourseID]
		if nodeCapabilityReviewDue(profile, ref.CourseID, course.ReleaseID, ref.NodeID, now) {
			due = append(due, ref.NodeID)
		}
	}
	sortIDs(due)
	return due
}

func (g *CurriculumGraph) DueCapabilityRefs(profile LearnerProfile, courseID ID, now time.Time) []CapabilityRef {
	var due []CapabilityRef
	for reference := range g.Capabilities {
		if reference.CourseID != courseID {
			continue
		}
		if capabilityReviewDue(profile, reference, now) {
			due = append(due, reference)
		}
	}
	sortCapabilityRefs(due)
	return due
}

// ComponentDueReviewIDs includes due topics in every course connected to the
// selected course. Course-local queues cannot directly assign those topics,
// but this lets a local lesson or review receive credit for genuinely
// encompassing work across a course boundary.
func (g *CurriculumGraph) ComponentDueReviewIDs(profile LearnerProfile, courseID ID, now time.Time) []ID {
	component := g.courseComponent(courseID)
	var due []ID
	for ref := range component {
		course := g.Courses[ref.CourseID]
		if nodeCapabilityReviewDue(profile, ref.CourseID, course.ReleaseID, ref.NodeID, now) {
			due = append(due, ref.NodeID)
		}
	}
	sortIDs(due)
	return due
}

func (g *CurriculumGraph) ComponentDueCapabilityRefs(profile LearnerProfile, courseID ID, now time.Time) []CapabilityRef {
	component := g.courseComponent(courseID)
	var due []CapabilityRef
	for reference, capability := range g.Capabilities {
		if !component[capability.RollupNode] {
			continue
		}
		if capabilityReviewDue(profile, reference, now) {
			due = append(due, reference)
		}
	}
	sortCapabilityRefs(due)
	return due
}

func (g *CurriculumGraph) courseComponent(courseID ID) map[NodeRef]bool {
	seen := map[NodeRef]bool{}
	queue := append([]NodeRef(nil), g.CourseNodes[courseID]...)
	for _, ref := range queue {
		seen[ref] = true
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for neighbor := range g.neighbors(current) {
			if !seen[neighbor] {
				seen[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
	return seen
}

func (g *CurriculumGraph) EncompassedClosure(reference CapabilityRef) map[CapabilityRef]float64 {
	out := map[CapabilityRef]float64{}
	var visit func(CapabilityRef, float64)
	visit = func(current CapabilityRef, weight float64) {
		for child, edge := range g.CapabilityEncompasses[current] {
			nextWeight := weight * edge.Weight
			if nextWeight <= out[child] {
				continue
			}
			out[child] = nextWeight
			visit(child, nextWeight)
		}
	}
	visit(reference, 1)
	return out
}

type capabilityEvidenceRoute struct {
	Weight         float64
	TargetToSource map[ID]ID
}

// evidenceRoute returns the strongest encompassing path whose authored
// criterion mappings carry every target criterion back to one criterion on
// the assessed source capability. Topological relatedness without this mapping
// is never treated as learner evidence.
func (g *CurriculumGraph) evidenceRoute(source, target CapabilityRef) (capabilityEvidenceRoute, bool) {
	sourceCapability, sourceOK := g.Capabilities[source]
	targetCapability, targetOK := g.Capabilities[target]
	if !sourceOK || !targetOK {
		return capabilityEvidenceRoute{}, false
	}
	identity := make(map[ID]ID, len(sourceCapability.Criteria))
	for _, criterion := range sourceCapability.Criteria {
		identity[criterion.ID] = criterion.ID
	}
	best := capabilityEvidenceRoute{}
	var visit func(CapabilityRef, float64, map[ID]ID, map[CapabilityRef]bool)
	visit = func(current CapabilityRef, weight float64, currentToSource map[ID]ID, seen map[CapabilityRef]bool) {
		if current == target {
			if len(currentToSource) == len(targetCapability.Criteria) && weight > best.Weight {
				best.Weight = weight
				best.TargetToSource = cloneCriterionRoute(currentToSource)
			}
			return
		}
		if seen[current] {
			return
		}
		seen = cloneCapabilitySet(seen)
		seen[current] = true
		for next, edge := range g.CapabilityEncompasses[current] {
			nextToSource := make(map[ID]ID, len(edge.CriterionMappings))
			for _, mapping := range edge.CriterionMappings {
				if sourceCriterion, ok := currentToSource[mapping.FromCriterion]; ok {
					nextToSource[mapping.ToCriterion] = sourceCriterion
				}
			}
			if len(nextToSource) != len(g.Capabilities[next].Criteria) {
				continue
			}
			edgeWeight := edge.Weight
			if edgeWeight == 0 {
				edgeWeight = 1
			}
			visit(next, weight*edgeWeight, nextToSource, seen)
		}
	}
	visit(source, 1, identity, map[CapabilityRef]bool{})
	return best, best.Weight > 0
}

func cloneCriterionRoute(source map[ID]ID) map[ID]ID {
	copy := make(map[ID]ID, len(source))
	for key, value := range source {
		copy[key] = value
	}
	return copy
}

func cloneCapabilitySet(source map[CapabilityRef]bool) map[CapabilityRef]bool {
	copy := make(map[CapabilityRef]bool, len(source))
	for key, value := range source {
		copy[key] = value
	}
	return copy
}

func (g *CurriculumGraph) coverageWeight(candidate, target CapabilityRef) float64 {
	route, ok := g.evidenceRoute(candidate, target)
	if !ok {
		return 0
	}
	return route.Weight
}

func (g *CurriculumGraph) ValidateQueue(queue LessonQueue, profile LearnerProfile, now timeProvider) error {
	if now == nil {
		now = realClock{}
	}
	course, ok := g.Courses[queue.CourseID]
	if !ok {
		return fmt.Errorf("queue references unknown course %q", queue.CourseID)
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return err
	}
	frontier := setFromIDs(g.KnowledgeFrontier(profile, queue.CourseID))
	due := setFromIDs(g.DueReviewIDs(profile, queue.CourseID, now.Now()))
	dueCapabilities := setFromCapabilityRefs(g.DueCapabilityRefs(profile, queue.CourseID, now.Now()))
	for _, item := range queue.Items {
		_, _, ok := g.Node(queue.CourseID, item.NodeID)
		if !ok {
			return fmt.Errorf("queue for course %q references unknown or external node %q", queue.CourseID, item.NodeID)
		}
		switch item.Type {
		case QueueLesson:
			state := nodeLearningState(g.Courses[queue.CourseID], item.NodeID, profile)
			failureRetry := item.RemediationID == "" && lessonRetryAfterFirstFailure(profile, course, item.NodeID)
			if item.RemediationID == "" && (state.RecoveryRequired || state.NeedsCleanConfirmation) && !failureRetry {
				return fmt.Errorf("lesson %q is awaiting its scheduled fresh confirmation review", item.NodeID)
			}
			if isUnresolvedRemediationTarget(profile, queue.CourseID, item.NodeID) {
				return fmt.Errorf("lesson %q is blocked by an unresolved remediation case and must be completed through its retest", item.NodeID)
			}
			if !frontier[item.NodeID] {
				return fmt.Errorf("lesson %q is not on the knowledge frontier", item.NodeID)
			}
			if item.RemediationID != "" {
				if err := validateRemediationQueueReference(profile, queue.CourseID, item); err != nil {
					return err
				}
			}
		case QueueReview:
			if len(item.ReviewOf) == 0 {
				return fmt.Errorf("review %q must name at least one exact capability in review_of", item.NodeID)
			}
			if !due[item.NodeID] && !(item.DebugForce && nowCapabilityScheduled(profile, item.ReviewOf)) {
				return fmt.Errorf("review %q is not due", item.NodeID)
			}
		case QueueRemedy:
			// Remediation may target a key prerequisite that is not due yet.
			if len(item.ReviewOf) == 0 {
				return fmt.Errorf("remedy %q must name its exact prerequisite capability in review_of", item.NodeID)
			}
			if err := validateRemediationQueueReference(profile, queue.CourseID, item); err != nil {
				return err
			}
		case QueueRetest:
			if err := validateRemediationQueueReference(profile, queue.CourseID, item); err != nil {
				return err
			}
		case QueueDiagnostic:
			// Placement deliberately samples beyond the learner's current frontier,
			// but only the deterministic diagnostic state machine may create it.
			diagnostic := profile.Diagnostics[queue.CourseID]
			if diagnostic.Status != "active" {
				return fmt.Errorf("diagnostic item %q has no active diagnostic", item.NodeID)
			}
			if diagnostic.Tested[item.NodeID] {
				return fmt.Errorf("diagnostic item %q was already tested", item.NodeID)
			}
			if len(item.ReviewOf) != 0 || item.RemediationID != "" {
				return fmt.Errorf("diagnostic item %q cannot claim review or remediation state", item.NodeID)
			}
		default:
			return fmt.Errorf("queue item %q has unknown type %q", item.NodeID, item.Type)
		}
		for _, reviewReference := range item.ReviewOf {
			remediationRetrieval := item.Type == QueueRemedy && item.RemediationID != ""
			if !remediationRetrieval && !dueCapabilities[reviewReference.QualifiedID()] && !(item.DebugForce && capabilityHasReviewSchedule(profile, reviewReference)) {
				return fmt.Errorf("queue item %q claims review coverage for %q, which is not due in course %q", item.NodeID, reviewReference.QualifiedID(), queue.CourseID)
			}
			if !g.nodeCoversCapability(queue.CourseID, item.NodeID, reviewReference) {
				return fmt.Errorf("queue item %q does not fully assess or encompass claimed capability %q", item.NodeID, reviewReference.QualifiedID())
			}
		}
	}
	return nil
}

func (g *CurriculumGraph) KeyPrerequisites(courseID, nodeID, knowledgePointID ID) []CapabilityRef {
	_, node, ok := g.Node(courseID, nodeID)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	var references []CapabilityRef
	for _, knowledgePoint := range node.KnowledgePoints {
		if knowledgePointID != "" && knowledgePoint.ID != knowledgePointID {
			continue
		}
		for _, prerequisite := range knowledgePoint.KeyPrerequisites {
			_, exists := g.Capabilities[prerequisite]
			if exists && !seen[prerequisite.QualifiedID()] {
				seen[prerequisite.QualifiedID()] = true
				references = append(references, prerequisite)
			}
		}
	}
	sortCapabilityRefs(references)
	return references
}

func (g *CurriculumGraph) nodeCoversCapability(courseID, nodeID ID, target CapabilityRef) bool {
	return reviewCoverageComplete(g.nodeCapabilityCoverageWeight(courseID, nodeID, target))
}

func (g *CurriculumGraph) nodeCapabilityCoverageWeight(courseID, nodeID ID, target CapabilityRef) float64 {
	course, ok := g.Courses[courseID]
	if !ok {
		return 0
	}
	definition, err := lessonActivityForNode(course, nodeID)
	if err != nil {
		return 0
	}
	best := 0.0
	for _, source := range definition.CapabilityTargets {
		if weight := g.coverageWeight(source, target); weight > best {
			best = weight
		}
	}
	return best
}

func (g *CurriculumGraph) neighbors(ref NodeRef) map[NodeRef]bool {
	out := map[NodeRef]bool{}
	for next := range g.Prerequisites[ref] {
		out[next] = true
	}
	for next := range g.Postrequisites[ref] {
		out[next] = true
	}
	for next := range g.Associations[ref] {
		out[next] = true
	}
	for next := range g.Encompasses[ref] {
		out[next] = true
	}
	for next := range g.EncompassedBy[ref] {
		out[next] = true
	}
	return out
}

func sortNodeRefs(refs []NodeRef) {
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].CourseID == refs[j].CourseID {
			return refs[i].NodeID < refs[j].NodeID
		}
		return refs[i].CourseID < refs[j].CourseID
	})
}

func sortCapabilityRefs(references []CapabilityRef) {
	sort.Slice(references, func(i, j int) bool {
		return references[i].QualifiedID() < references[j].QualifiedID()
	})
}
