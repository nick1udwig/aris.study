package aristutor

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
	Courses        map[ID]Course
	Nodes          map[NodeRef]LessonNode
	NodeRefs       map[ID]NodeRef
	CourseNodes    map[ID][]NodeRef
	Prerequisites  map[NodeRef]map[NodeRef]curriculumEdge
	Postrequisites map[NodeRef]map[NodeRef]curriculumEdge
	Associations   map[NodeRef]map[NodeRef]curriculumEdge
	Encompasses    map[NodeRef]map[NodeRef]curriculumEdge
	EncompassedBy  map[NodeRef]map[NodeRef]curriculumEdge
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
		Courses:        make(map[ID]Course, len(courses)),
		Nodes:          map[NodeRef]LessonNode{},
		NodeRefs:       map[ID]NodeRef{},
		CourseNodes:    map[ID][]NodeRef{},
		Prerequisites:  map[NodeRef]map[NodeRef]curriculumEdge{},
		Postrequisites: map[NodeRef]map[NodeRef]curriculumEdge{},
		Associations:   map[NodeRef]map[NodeRef]curriculumEdge{},
		Encompasses:    map[NodeRef]map[NodeRef]curriculumEdge{},
		EncompassedBy:  map[NodeRef]map[NodeRef]curriculumEdge{},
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
			if previous, exists := g.NodeRefs[node.ID]; exists {
				return nil, fmt.Errorf(
					"node id %q is used by both courses %q and %q; learner state currently requires catalog-wide unique node IDs",
					node.ID, previous.CourseID, course.ID,
				)
			}
			g.Nodes[ref] = node
			g.NodeRefs[node.ID] = ref
			g.CourseNodes[course.ID] = append(g.CourseNodes[course.ID], ref)
			g.Prerequisites[ref] = map[NodeRef]curriculumEdge{}
			g.Postrequisites[ref] = map[NodeRef]curriculumEdge{}
			g.Associations[ref] = map[NodeRef]curriculumEdge{}
			g.Encompasses[ref] = map[NodeRef]curriculumEdge{}
			g.EncompassedBy[ref] = map[NodeRef]curriculumEdge{}
		}
	}

	seen := map[string]bool{}
	for _, courseID := range courseIDs {
		course := courses[courseID]
		for _, edge := range course.Edges {
			from := NodeRef{CourseID: course.ID, NodeID: edge.From}
			to := NodeRef{CourseID: course.ID, NodeID: edge.To}
			if err := g.addEdge(curriculumEdge{From: from, To: to, Kind: edge.Kind, Weight: edge.Weight, Metadata: edge.Metadata}, seen); err != nil {
				return nil, fmt.Errorf("course %q edge %q -> %q: %w", course.ID, edge.From, edge.To, err)
			}
		}
		for index, edge := range course.InterCourseEdges {
			if edge.From.CourseID == edge.To.CourseID {
				return nil, fmt.Errorf("course %q inter_course_edges[%d] must connect different courses", course.ID, index)
			}
			if edge.From.CourseID != course.ID && edge.To.CourseID != course.ID {
				return nil, fmt.Errorf("course %q inter_course_edges[%d] must include a node from the declaring course", course.ID, index)
			}
			if err := g.addEdge(curriculumEdge{From: edge.From, To: edge.To, Kind: edge.Kind, Weight: edge.Weight, Metadata: edge.Metadata}, seen); err != nil {
				return nil, fmt.Errorf("course %q inter_course_edges[%d]: %w", course.ID, index, err)
			}
		}
	}
	if cycle := g.prerequisiteCycle(); len(cycle) > 0 {
		parts := make([]string, len(cycle))
		for index, ref := range cycle {
			parts[index] = refLabel(ref)
		}
		return nil, fmt.Errorf("curriculum prerequisite graph contains a cycle involving %s", strings.Join(parts, ", "))
	}
	return g, nil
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

func (g *CurriculumGraph) prerequisiteCycle() []NodeRef {
	indegree := make(map[NodeRef]int, len(g.Nodes))
	for ref := range g.Nodes {
		indegree[ref] = len(g.Prerequisites[ref])
	}
	queue := make([]NodeRef, 0, len(indegree))
	for ref, degree := range indegree {
		if degree == 0 {
			queue = append(queue, ref)
		}
	}
	sortNodeRefs(queue)
	processed := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		processed++
		for next := range g.Postrequisites[current] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
				sortNodeRefs(queue)
			}
		}
	}
	if processed == len(indegree) {
		return nil
	}
	var blocked []NodeRef
	for ref, degree := range indegree {
		if degree > 0 {
			blocked = append(blocked, ref)
		}
	}
	sortNodeRefs(blocked)
	return blocked
}

func (g *CurriculumGraph) Node(nodeID ID) (NodeRef, LessonNode, bool) {
	ref, ok := g.NodeRefs[nodeID]
	if !ok {
		return NodeRef{}, LessonNode{}, false
	}
	node, ok := g.Nodes[ref]
	return ref, node, ok
}

func (g *CurriculumGraph) KnowledgeFrontier(profile LearnerProfile, courseID ID) []ID {
	mastered := masteredSet(profile)
	var frontier []ID
	for _, ref := range g.CourseNodes[courseID] {
		if mastered[ref.NodeID] {
			continue
		}
		ready := true
		for prerequisite := range g.Prerequisites[ref] {
			if !mastered[prerequisite.NodeID] {
				ready = false
				break
			}
		}
		if ready {
			frontier = append(frontier, ref.NodeID)
		}
	}
	sortIDs(frontier)
	return frontier
}

func (g *CurriculumGraph) DueReviewIDs(profile LearnerProfile, courseID ID, now time.Time) []ID {
	var due []ID
	for _, ref := range g.CourseNodes[courseID] {
		if capabilityDue, projected := capabilityReviewDueForNode(profile, ref.CourseID, ref.NodeID, now); projected {
			if capabilityDue {
				due = append(due, ref.NodeID)
			}
			continue
		}
		review, ok := profile.Reviews[ref.NodeID]
		if ok && profile.Mastery[ref.NodeID].IsMastered && !review.DueAt.IsZero() && !review.DueAt.After(now) {
			due = append(due, ref.NodeID)
		}
	}
	sortIDs(due)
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
		if capabilityDue, projected := capabilityReviewDueForNode(profile, ref.CourseID, ref.NodeID, now); projected {
			if capabilityDue {
				due = append(due, ref.NodeID)
			}
			continue
		}
		review, ok := profile.Reviews[ref.NodeID]
		if ok && profile.Mastery[ref.NodeID].IsMastered && !review.DueAt.IsZero() && !review.DueAt.After(now) {
			due = append(due, ref.NodeID)
		}
	}
	sortIDs(due)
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

func (g *CurriculumGraph) EncompassedClosure(nodeID ID) map[ID]float64 {
	ref, ok := g.NodeRefs[nodeID]
	if !ok {
		return map[ID]float64{}
	}
	qualified := g.encompassedClosure(ref)
	out := make(map[ID]float64, len(qualified))
	for target, weight := range qualified {
		out[target.NodeID] = weight
	}
	return out
}

func (g *CurriculumGraph) encompassedClosure(ref NodeRef) map[NodeRef]float64 {
	out := map[NodeRef]float64{}
	var visit func(NodeRef, float64)
	visit = func(current NodeRef, weight float64) {
		for child, edge := range g.Encompasses[current] {
			nextWeight := weight * edge.Weight
			if nextWeight <= out[child] {
				continue
			}
			out[child] = nextWeight
			visit(child, nextWeight)
		}
	}
	visit(ref, 1)
	return out
}

func (g *CurriculumGraph) coverageWeight(candidate, target ID) float64 {
	if candidate == target {
		return 1
	}
	return g.EncompassedClosure(candidate)[target]
}

func (g *CurriculumGraph) ValidateQueue(queue LessonQueue, profile LearnerProfile, now timeProvider) error {
	if now == nil {
		now = realClock{}
	}
	if _, ok := g.Courses[queue.CourseID]; !ok {
		return fmt.Errorf("queue references unknown course %q", queue.CourseID)
	}
	frontier := setFromIDs(g.KnowledgeFrontier(profile, queue.CourseID))
	due := setFromIDs(g.DueReviewIDs(profile, queue.CourseID, now.Now()))
	for _, item := range queue.Items {
		ref, _, ok := g.Node(item.NodeID)
		if !ok || ref.CourseID != queue.CourseID {
			return fmt.Errorf("queue for course %q references unknown or external node %q", queue.CourseID, item.NodeID)
		}
		switch item.Type {
		case QueueLesson:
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
			if !due[item.NodeID] {
				return fmt.Errorf("review %q is not due", item.NodeID)
			}
		case QueueRemedy:
			// Remediation may target a key prerequisite that is not due yet.
			if item.RemediationID != "" {
				if err := validateRemediationQueueReference(profile, queue.CourseID, item); err != nil {
					return err
				}
			}
		case QueueRetest:
			if err := validateRemediationQueueReference(profile, queue.CourseID, item); err != nil {
				return err
			}
		case QueueDiagnostic:
			// Placement deliberately samples beyond the learner's current frontier.
		default:
			return fmt.Errorf("queue item %q has unknown type %q", item.NodeID, item.Type)
		}
		for _, reviewID := range item.ReviewOf {
			if !due[reviewID] {
				return fmt.Errorf("queue item %q claims review coverage for %q, which is not due in course %q", item.NodeID, reviewID, queue.CourseID)
			}
			if !reviewCoverageComplete(g.coverageWeight(item.NodeID, reviewID)) {
				return fmt.Errorf("queue item %q does not fully encompass claimed review topic %q", item.NodeID, reviewID)
			}
		}
	}
	return nil
}

func (g *CurriculumGraph) KeyPrerequisites(nodeID, knowledgePointID ID) []ID {
	_, node, ok := g.Node(nodeID)
	if !ok {
		return nil
	}
	seen := map[ID]bool{}
	var ids []ID
	for _, knowledgePoint := range node.KnowledgePoints {
		if knowledgePointID != "" && knowledgePoint.ID != knowledgePointID {
			continue
		}
		for _, prerequisite := range knowledgePoint.KeyPrerequisites {
			_, exists := g.NodeRefs[prerequisite]
			if exists && !seen[prerequisite] {
				seen[prerequisite] = true
				ids = append(ids, prerequisite)
			}
		}
	}
	sortIDs(ids)
	return ids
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
