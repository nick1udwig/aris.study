package arisstudy

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Graph struct {
	Course               Course
	Nodes                map[ID]LessonNode
	Capabilities         map[CapabilityRef]Capability
	IncomingRequirements map[CapabilityRef][]CapabilityRequirement
	Prerequisites        map[ID]map[ID]Edge
	Postrequisites       map[ID]map[ID]Edge
	Associations         map[ID]map[ID]Edge
	Encompasses          map[ID]map[ID]Edge
	EncompassedBy        map[ID]map[ID]Edge
}

func NewGraph(course Course) (*Graph, error) {
	if course.ID == "" {
		return nil, errors.New("course id is required")
	}
	if err := ValidateCourseContract(course); err != nil {
		return nil, err
	}
	mediaAssets, err := validateMediaAssets(course.MediaAssets)
	if err != nil {
		return nil, err
	}
	g := &Graph{
		Course:               course,
		Nodes:                map[ID]LessonNode{},
		Capabilities:         map[CapabilityRef]Capability{},
		IncomingRequirements: map[CapabilityRef][]CapabilityRequirement{},
		Prerequisites:        map[ID]map[ID]Edge{},
		Postrequisites:       map[ID]map[ID]Edge{},
		Associations:         map[ID]map[ID]Edge{},
		Encompasses:          map[ID]map[ID]Edge{},
		EncompassedBy:        map[ID]map[ID]Edge{},
	}
	for _, capability := range course.Capabilities {
		g.Capabilities[capability.Ref] = capability
		g.IncomingRequirements[capability.Ref] = []CapabilityRequirement{}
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
		nonAssessableOrientation := isNonAssessableCourseOrientation(node)
		if err := validateMediaReferences(node.Media, mediaAssets, fmt.Sprintf("node %q", node.ID)); err != nil {
			return nil, err
		}
		for _, knowledgePoint := range node.KnowledgePoints {
			if !nonAssessableOrientation {
				if err := validateProblemPartition(knowledgePoint); err != nil {
					return nil, fmt.Errorf("node %q: %w", node.ID, err)
				}
			}
			if err := validateMediaReferences(knowledgePoint.Media, mediaAssets, fmt.Sprintf("knowledge point %q", knowledgePoint.ID)); err != nil {
				return nil, err
			}
			for _, attachment := range knowledgePoint.ExampleMedia {
				if attachment.ExampleIndex < 0 || attachment.ExampleIndex >= len(normalizeExamples(knowledgePoint)) {
					return nil, fmt.Errorf("knowledge point %q example_media index %d is out of range", knowledgePoint.ID, attachment.ExampleIndex)
				}
				if err := validateMediaReferences(attachment.Media, mediaAssets, fmt.Sprintf("knowledge point %q example %d", knowledgePoint.ID, attachment.ExampleIndex)); err != nil {
					return nil, err
				}
			}
			for _, problem := range knowledgePoint.Problems {
				if err := validateMediaReferences(problem.Media, mediaAssets, fmt.Sprintf("problem %q", problem.ID)); err != nil {
					return nil, err
				}
			}
		}
		g.Nodes[node.ID] = node
		g.Prerequisites[node.ID] = map[ID]Edge{}
		g.Postrequisites[node.ID] = map[ID]Edge{}
		g.Associations[node.ID] = map[ID]Edge{}
		g.Encompasses[node.ID] = map[ID]Edge{}
		g.EncompassedBy[node.ID] = map[ID]Edge{}
	}
	for _, capabilityEdge := range course.CapabilityEdges {
		fromCapability, fromLocal := g.Capabilities[capabilityEdge.From]
		toCapability, toLocal := g.Capabilities[capabilityEdge.To]
		if capabilityEdge.Kind == EdgePrerequisite && toLocal {
			g.IncomingRequirements[capabilityEdge.To] = append(g.IncomingRequirements[capabilityEdge.To], CapabilityRequirement{
				Capability: capabilityEdge.From, MinimumLevel: capabilityEdge.MinimumLevel,
			})
		}
		if !fromLocal || !toLocal || fromCapability.RollupNode.NodeID == toCapability.RollupNode.NodeID {
			continue
		}
		edge := Edge{
			From: fromCapability.RollupNode.NodeID, To: toCapability.RollupNode.NodeID,
			Kind: capabilityEdge.Kind, Weight: capabilityEdge.Weight, Metadata: capabilityEdge.Metadata,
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

// A course orientation may be a short, non-assessable motivation page. It is
// still represented by a knowledge point so the existing lesson renderer has
// a title and exposition, but it does not need artificial examples or recall
// questions merely to fit an assessment-shaped schema.
func isNonAssessableCourseOrientation(node LessonNode) bool {
	isOrientation := false
	for _, tag := range node.Tags {
		if tag == courseOrientationTag {
			isOrientation = true
			break
		}
	}
	if !isOrientation {
		return false
	}
	for _, knowledgePoint := range node.KnowledgePoints {
		if len(knowledgePoint.Problems) > 0 {
			return false
		}
	}
	return true
}

func validateProblemPartition(knowledgePoint KnowledgePoint) error {
	if len(knowledgePoint.Problems) < 2 {
		return fmt.Errorf("knowledge point %q needs at least two problems for acquisition and review partitions", knowledgePoint.ID)
	}
	acquisition, review := 0, 0
	problemIDs := map[ID]bool{}
	for _, problem := range knowledgePoint.Problems {
		if problem.ID == "" {
			return fmt.Errorf("knowledge point %q contains problem with empty id", knowledgePoint.ID)
		}
		if problemIDs[problem.ID] {
			return fmt.Errorf("knowledge point %q contains duplicate problem id %q", knowledgePoint.ID, problem.ID)
		}
		problemIDs[problem.ID] = true
		if problem.ReservedForReview == nil {
			return fmt.Errorf("problem %q must explicitly set reserved_for_review", problem.ID)
		}
		if *problem.ReservedForReview {
			review++
		} else {
			acquisition++
		}
	}
	if acquisition == 0 || review == 0 {
		return fmt.Errorf(
			"knowledge point %q must contain both acquisition and review problems (got %d acquisition, %d review)",
			knowledgePoint.ID, acquisition, review,
		)
	}
	return nil
}

func validateMediaAssets(assets []MediaAsset) (map[ID]MediaAsset, error) {
	result := make(map[ID]MediaAsset, len(assets))
	for _, asset := range assets {
		if asset.ID == "" {
			return nil, errors.New("course contains media asset with empty id")
		}
		if _, exists := result[asset.ID]; exists {
			return nil, fmt.Errorf("course contains duplicate media asset id %q", asset.ID)
		}
		if !safeCourseID(asset.ID) {
			return nil, fmt.Errorf("media asset id %q must be a portable path-safe id", asset.ID)
		}
		switch asset.Kind {
		case MediaImage, MediaVideo, MediaAudio, MediaInteractive:
		default:
			return nil, fmt.Errorf("media asset %q has unknown kind %q", asset.ID, asset.Kind)
		}
		source := strings.TrimSpace(asset.Src)
		clean := filepath.Clean(filepath.FromSlash(source))
		if source == "" || strings.ContainsAny(source, `\:`) || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || strings.Contains(source, "://") {
			return nil, fmt.Errorf("media asset %q src must be a relative path beside the course graph", asset.ID)
		}
		result[asset.ID] = asset
	}
	for _, asset := range assets {
		if asset.PosterAssetID != "" {
			if asset.PosterAssetID == asset.ID {
				return nil, fmt.Errorf("media asset %q cannot use itself as its poster", asset.ID)
			}
			poster, ok := result[asset.PosterAssetID]
			if !ok {
				return nil, fmt.Errorf("media asset %q references missing poster asset %q", asset.ID, asset.PosterAssetID)
			}
			if poster.Kind != MediaImage {
				return nil, fmt.Errorf("media asset %q poster %q must be an image", asset.ID, asset.PosterAssetID)
			}
		}
		if asset.FallbackAssetID != "" {
			if asset.FallbackAssetID == asset.ID {
				return nil, fmt.Errorf("media asset %q cannot use itself as its fallback", asset.ID)
			}
			fallback, ok := result[asset.FallbackAssetID]
			if !ok {
				return nil, fmt.Errorf("media asset %q references missing fallback asset %q", asset.ID, asset.FallbackAssetID)
			}
			if fallback.Kind != MediaImage {
				return nil, fmt.Errorf("media asset %q fallback %q must be an image", asset.ID, asset.FallbackAssetID)
			}
		}
	}
	return result, nil
}

func validateMediaReferences(references []MediaReference, assets map[ID]MediaAsset, owner string) error {
	for _, reference := range references {
		if reference.AssetID == "" {
			return fmt.Errorf("%s contains media reference with empty asset_id", owner)
		}
		if _, ok := assets[reference.AssetID]; !ok {
			return fmt.Errorf("%s references missing media asset %q", owner, reference.AssetID)
		}
	}
	return nil
}

func nowCapabilityScheduled(profile LearnerProfile, references []CapabilityRef) bool {
	if len(references) == 0 {
		return false
	}
	for _, reference := range references {
		if !capabilityHasReviewSchedule(profile, reference) {
			return false
		}
	}
	return true
}

func isUnresolvedRemediationTarget(profile LearnerProfile, courseID, nodeID ID) bool {
	for _, remediation := range profile.Remediations {
		if remediationIsUnresolved(remediation.Status) && remediation.Target.CourseID == courseID && remediation.Target.NodeID == nodeID {
			return true
		}
	}
	return false
}

func validateRemediationQueueReference(profile LearnerProfile, courseID ID, item QueueItem) error {
	if item.RemediationID == "" {
		return fmt.Errorf("%s %q is missing remediation_id", item.Type, item.NodeID)
	}
	remediation, ok := profile.Remediations[item.RemediationID]
	if !ok {
		return fmt.Errorf("queue references unknown remediation case %q", item.RemediationID)
	}
	if remediation.Status != RemediationOpen {
		return fmt.Errorf("queue references remediation case %q with status %q", item.RemediationID, remediation.Status)
	}
	if item.Type == QueueRetest {
		if remediation.Target.CourseID != courseID || remediation.Target.NodeID != item.NodeID {
			return fmt.Errorf("retest %q is not the target of remediation case %q", item.NodeID, item.RemediationID)
		}
		if !remediationPrerequisitesComplete(remediation) {
			return fmt.Errorf("retest %q is blocked on incomplete remediation prerequisites", item.NodeID)
		}
		return nil
	}
	for _, prerequisite := range remediation.Prerequisites {
		state := profile.CapabilityState[prerequisite.QualifiedID()]
		if prerequisite.CourseID == courseID && state.RollupNode.NodeID == item.NodeID {
			if remediation.CompletedPrerequisites[prerequisite.QualifiedID()] {
				return fmt.Errorf("remediation prerequisite %q is already complete", item.NodeID)
			}
			if item.Type == QueueRemedy && (len(item.ReviewOf) != 1 || item.ReviewOf[0] != prerequisite) {
				return fmt.Errorf("remedy %q must review its exact remediation prerequisite %q", item.NodeID, prerequisite.QualifiedID())
			}
			return nil
		}
	}
	return fmt.Errorf("queue item %q is not a prerequisite in remediation case %q", item.NodeID, item.RemediationID)
}

func (g *Graph) KnowledgeFrontier(profile LearnerProfile) []ID {
	var frontier []ID
	for id := range g.Nodes {
		if nodeProgressionSatisfied(nodeLearningState(g.Course, id, profile)) {
			continue
		}
		definition, err := lessonActivityForNode(g.Course, id)
		if err == nil && activityPrerequisitesSatisfied(profile, definition, g.IncomingRequirements) {
			frontier = append(frontier, id)
		}
	}
	sortIDs(frontier)
	return frontier
}

func (g *Graph) Roots() []ID {
	var roots []ID
	for id := range g.Nodes {
		definition, err := lessonActivityForNode(g.Course, id)
		if err != nil {
			continue
		}
		hasPrerequisite := len(definition.CompletionPrerequisites) > 0 || len(definition.PrerequisiteCapabilities) > 0
		for _, target := range definition.CapabilityTargets {
			hasPrerequisite = hasPrerequisite || len(g.IncomingRequirements[target]) > 0
		}
		if !hasPrerequisite {
			roots = append(roots, id)
		}
	}
	sortIDs(roots)
	return roots
}

func (g *Graph) DueReviewIDs(profile LearnerProfile, now time.Time) []ID {
	due := []ID{}
	for id := range g.Nodes {
		if nodeCapabilityReviewDue(profile, g.Course.ID, g.Course.ReleaseID, id, now) {
			due = append(due, id)
		}
	}
	sortIDs(due)
	return due
}

func (g *Graph) DueCapabilityRefs(profile LearnerProfile, now time.Time) []CapabilityRef {
	var due []CapabilityRef
	for reference := range g.Capabilities {
		if capabilityReviewDue(profile, reference, now) {
			due = append(due, reference)
		}
	}
	sort.Slice(due, func(i, j int) bool { return due[i].QualifiedID() < due[j].QualifiedID() })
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

func (g *Graph) KeyPrerequisites(nodeID, kpID ID) []CapabilityRef {
	node, ok := g.Nodes[nodeID]
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	var references []CapabilityRef
	for _, kp := range node.KnowledgePoints {
		if kpID != "" && kp.ID != kpID {
			continue
		}
		for _, reference := range kp.KeyPrerequisites {
			if !seen[reference.QualifiedID()] {
				seen[reference.QualifiedID()] = true
				references = append(references, reference)
			}
		}
	}
	sort.Slice(references, func(i, j int) bool { return references[i].QualifiedID() < references[j].QualifiedID() })
	return references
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

func setFromIDs(ids []ID) map[ID]bool {
	out := map[ID]bool{}
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func setFromCapabilityRefs(references []CapabilityRef) map[string]bool {
	out := make(map[string]bool, len(references))
	for _, reference := range references {
		out[reference.QualifiedID()] = true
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
