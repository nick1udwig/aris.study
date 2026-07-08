package aristutor

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

type Graph struct {
	Course         Course
	Nodes          map[ID]LessonNode
	Prerequisites  map[ID]map[ID]Edge
	Postrequisites map[ID]map[ID]Edge
	Associations   map[ID]map[ID]Edge
	Encompasses    map[ID]map[ID]Edge
	EncompassedBy  map[ID]map[ID]Edge
}

func NewGraph(course Course) (*Graph, error) {
	g := &Graph{
		Course:         course,
		Nodes:          map[ID]LessonNode{},
		Prerequisites:  map[ID]map[ID]Edge{},
		Postrequisites: map[ID]map[ID]Edge{},
		Associations:   map[ID]map[ID]Edge{},
		Encompasses:    map[ID]map[ID]Edge{},
		EncompassedBy:  map[ID]map[ID]Edge{},
	}
	for _, node := range course.Nodes {
		if node.ID == "" {
			return nil, errors.New("course contains node with empty id")
		}
		if _, exists := g.Nodes[node.ID]; exists {
			return nil, fmt.Errorf("course contains duplicate node id %q", node.ID)
		}
		if len(node.KnowledgePoints) == 0 {
			return nil, fmt.Errorf("node %q has no knowledge points", node.ID)
		}
		g.Nodes[node.ID] = node
		g.Prerequisites[node.ID] = map[ID]Edge{}
		g.Postrequisites[node.ID] = map[ID]Edge{}
		g.Associations[node.ID] = map[ID]Edge{}
		g.Encompasses[node.ID] = map[ID]Edge{}
		g.EncompassedBy[node.ID] = map[ID]Edge{}
	}
	for _, edge := range course.Edges {
		if _, ok := g.Nodes[edge.From]; !ok {
			return nil, fmt.Errorf("edge references missing from node %q", edge.From)
		}
		if _, ok := g.Nodes[edge.To]; !ok {
			return nil, fmt.Errorf("edge references missing to node %q", edge.To)
		}
		if edge.Weight == 0 {
			edge.Weight = 1
		}
		switch edge.Kind {
		case EdgePrerequisite:
			g.Postrequisites[edge.From][edge.To] = edge
			g.Prerequisites[edge.To][edge.From] = edge
		case EdgeAssociation:
			g.Associations[edge.From][edge.To] = edge
			g.Associations[edge.To][edge.From] = Edge{From: edge.To, To: edge.From, Kind: edge.Kind, Weight: edge.Weight, Metadata: edge.Metadata}
		case EdgeEncompassing:
			g.Encompasses[edge.From][edge.To] = edge
			g.EncompassedBy[edge.To][edge.From] = edge
		default:
			return nil, fmt.Errorf("edge %q -> %q has unknown kind %q", edge.From, edge.To, edge.Kind)
		}
	}
	return g, nil
}

func (g *Graph) ValidateQueue(queue LessonQueue, profile LearnerProfile, now timeProvider) error {
	if now == nil {
		now = realClock{}
	}
	frontier := setFromIDs(g.KnowledgeFrontier(profile))
	due := setFromIDs(g.DueReviewIDs(profile, now.Now()))
	for _, item := range queue.Items {
		if _, ok := g.Nodes[item.NodeID]; !ok {
			return fmt.Errorf("queue references unknown node %q", item.NodeID)
		}
		switch item.Type {
		case QueueLesson:
			if !frontier[item.NodeID] {
				return fmt.Errorf("lesson %q is not on the knowledge frontier", item.NodeID)
			}
		case QueueReview:
			if !due[item.NodeID] {
				return fmt.Errorf("review %q is not due", item.NodeID)
			}
		case QueueRemedy:
			// Remediation may target a key prerequisite that is not due yet.
		default:
			return fmt.Errorf("queue item %q has unknown type %q", item.NodeID, item.Type)
		}
	}
	return nil
}

func (g *Graph) KnowledgeFrontier(profile LearnerProfile) []ID {
	mastered := masteredSet(profile)
	var frontier []ID
	for id := range g.Nodes {
		if mastered[id] {
			continue
		}
		prereqs := g.Prerequisites[id]
		if len(prereqs) == 0 {
			frontier = append(frontier, id)
			continue
		}
		allMastered := true
		adjacentMastered := false
		for prereq := range prereqs {
			if mastered[prereq] {
				adjacentMastered = true
				continue
			}
			allMastered = false
			break
		}
		if allMastered && adjacentMastered {
			frontier = append(frontier, id)
		}
	}
	if len(frontier) == 0 {
		frontier = g.NearestUnmastered(profile)
	}
	sortIDs(frontier)
	return frontier
}

func (g *Graph) NearestUnmastered(profile LearnerProfile) []ID {
	mastered := masteredSet(profile)
	if len(mastered) == 0 {
		return g.Roots()
	}
	distance := map[ID]int{}
	queue := make([]ID, 0, len(mastered))
	for id := range mastered {
		if _, ok := g.Nodes[id]; ok {
			distance[id] = 0
			queue = append(queue, id)
		}
	}
	bestDistance := -1
	var nearest []ID
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for next := range g.neighbors(id) {
			if _, seen := distance[next]; seen {
				continue
			}
			distance[next] = distance[id] + 1
			queue = append(queue, next)
			if mastered[next] {
				continue
			}
			if bestDistance == -1 || distance[next] < bestDistance {
				bestDistance = distance[next]
				nearest = nearest[:0]
			}
			if distance[next] == bestDistance {
				nearest = append(nearest, next)
			}
		}
	}
	if len(nearest) == 0 {
		for id := range g.Nodes {
			if !mastered[id] {
				nearest = append(nearest, id)
			}
		}
	}
	sortIDs(nearest)
	return nearest
}

func (g *Graph) Roots() []ID {
	var roots []ID
	for id := range g.Nodes {
		if len(g.Prerequisites[id]) == 0 {
			roots = append(roots, id)
		}
	}
	sortIDs(roots)
	return roots
}

func (g *Graph) DueReviewIDs(profile LearnerProfile, now time.Time) []ID {
	due := []ID{}
	for id, review := range profile.Reviews {
		if masteredSet(profile)[id] && !review.DueAt.IsZero() && !review.DueAt.After(now) {
			due = append(due, id)
		}
	}
	sortIDs(due)
	return due
}

func (g *Graph) EncompassedClosure(id ID) map[ID]float64 {
	out := map[ID]float64{}
	var visit func(ID, float64)
	visit = func(current ID, weight float64) {
		for child, edge := range g.Encompasses[current] {
			nextWeight := weight * edge.Weight
			if nextWeight <= out[child] {
				continue
			}
			out[child] = nextWeight
			visit(child, nextWeight)
		}
	}
	visit(id, 1)
	return out
}

func (g *Graph) KeyPrerequisites(nodeID, kpID ID) []ID {
	node, ok := g.Nodes[nodeID]
	if !ok {
		return nil
	}
	seen := map[ID]bool{}
	var ids []ID
	for _, kp := range node.KnowledgePoints {
		if kpID != "" && kp.ID != kpID {
			continue
		}
		for _, id := range kp.KeyPrerequisites {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	sortIDs(ids)
	return ids
}

func (g *Graph) neighbors(id ID) map[ID]bool {
	out := map[ID]bool{}
	for next := range g.Prerequisites[id] {
		out[next] = true
	}
	for next := range g.Postrequisites[id] {
		out[next] = true
	}
	for next := range g.Associations[id] {
		out[next] = true
	}
	for next := range g.Encompasses[id] {
		out[next] = true
	}
	for next := range g.EncompassedBy[id] {
		out[next] = true
	}
	return out
}

func masteredSet(profile LearnerProfile) map[ID]bool {
	out := map[ID]bool{}
	for id, record := range profile.Mastery {
		if record.IsMastered {
			out[id] = true
		}
	}
	return out
}

func setFromIDs(ids []ID) map[ID]bool {
	out := map[ID]bool{}
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func sortIDs(ids []ID) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}

type timeProvider interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }
