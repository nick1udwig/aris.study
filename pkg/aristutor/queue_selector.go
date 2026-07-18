package aristutor

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
)

const (
	courseOrientationTag         = "course-orientation"
	completeReviewCoverageWeight = 1 - 0.000001
)

type localQueueCandidate struct {
	item  QueueItem
	score float64
	tie   int64
}

type efficientReviewCandidate struct {
	item     QueueItem
	coverage map[ID]float64
	cost     float64
	tie      int64
}

// selectLocalQueueItem provides the fast, non-LLM floor beneath the queue. It
// uses seeded randomness for a learner with no history, then shifts to an
// explainable non-interference score once there is learning data.
func selectLocalQueueItem(course Course, graph *Graph, profile LearnerProfile, now time.Time, seed int64) (QueueItem, error) {
	curriculum, err := NewCurriculumGraph(map[ID]Course{course.ID: course})
	if err != nil {
		return QueueItem{}, err
	}
	items, err := selectLocalQueueItems(course, graph, curriculum, profile, now, seed, 1)
	if err != nil {
		return QueueItem{}, err
	}
	return items[0], nil
}

// selectLocalQueueItems owns deterministic review selection. It considers the
// entire due set before adding work, then greedily chooses the highest
// urgency-weighted review coverage per estimated problem cost. Encompassing
// edges provide coverage; prerequisite edges determine which new lessons are
// actually on the frontier and therefore eligible to compress review.
func selectLocalQueueItems(course Course, graph *Graph, curriculum *CurriculumGraph, profile LearnerProfile, now time.Time, seed int64, maxItems int) ([]QueueItem, error) {
	if maxItems <= 0 {
		maxItems = 5
	}
	if seed == 0 {
		seed = now.UnixNano()
	}
	remediation := appendRemediationItems(course, curriculum, profile, nil, maxItems)
	if len(remediation) > 0 {
		return remediation, nil
	}
	frontier := frontierWithoutUnresolvedRemediationTargets(curriculum.KnowledgeFrontier(profile, course.ID), profile, course.ID)
	due := curriculum.DueReviewIDs(profile, course.ID, now)
	if len(due) > 0 {
		items := selectEfficientReviewSubset(course, graph, curriculum, profile, frontier, due, now, seed, maxItems)
		if len(items) > 0 {
			return items, nil
		}
	}
	if len(frontier) == 0 {
		return nil, errorsNoAvailableWork(course.ID)
	}
	return []QueueItem{selectFrontierLesson(course, graph, curriculum, profile, frontier, now, seed)}, nil
}

func frontierWithoutUnresolvedRemediationTargets(frontier []ID, profile LearnerProfile, courseID ID) []ID {
	filtered := make([]ID, 0, len(frontier))
	for _, nodeID := range frontier {
		blocked := false
		for _, remediation := range profile.Remediations {
			if remediationIsUnresolved(remediation.Status) && remediation.Target.CourseID == courseID && remediation.Target.NodeID == nodeID {
				blocked = true
				break
			}
		}
		if !blocked {
			filtered = append(filtered, nodeID)
		}
	}
	return filtered
}

// appendRemediationItems materializes the next steps of every open case before
// ordinary review or frontier work. Mastered suspects get retrieval practice;
// unmastered suspects get instruction when they are on the current frontier;
// the failed target is only retested after every suspect has succeeded.
func appendRemediationItems(course Course, curriculum *CurriculumGraph, profile LearnerProfile, items []QueueItem, target int) []QueueItem {
	if len(items) >= target || len(profile.Remediations) == 0 {
		return items
	}
	frontier := setFromIDs(curriculum.KnowledgeFrontier(profile, course.ID))
	seen := map[ID]bool{}
	for _, item := range items {
		seen[item.NodeID] = true
	}
	type caseEntry struct {
		id ID
		at time.Time
	}
	cases := make([]caseEntry, 0, len(profile.Remediations))
	for id, remediation := range profile.Remediations {
		if remediation.Status == RemediationOpen {
			cases = append(cases, caseEntry{id: id, at: remediation.TriggeredAt})
		}
	}
	sort.Slice(cases, func(i, j int) bool {
		if cases[i].at.Equal(cases[j].at) {
			return cases[i].id < cases[j].id
		}
		return cases[i].at.Before(cases[j].at)
	})
	for _, entry := range cases {
		remediation := profile.Remediations[entry.id]
		for _, prerequisite := range remediation.Prerequisites {
			if len(items) >= target {
				return items
			}
			if prerequisite.CourseID != course.ID || remediation.CompletedPrerequisites[nodeRefKey(prerequisite)] || seen[prerequisite.NodeID] {
				continue
			}
			if isUnresolvedRemediationTarget(profile, course.ID, prerequisite.NodeID) {
				continue
			}
			itemType := QueueRemedy
			reason := fmt.Sprintf("Remediation %s: retrieve key prerequisite %s before retesting %s.", remediation.ID, prerequisite.NodeID, remediation.Target.NodeID)
			if !profile.Mastery[prerequisite.NodeID].IsMastered {
				if !frontier[prerequisite.NodeID] {
					continue
				}
				itemType = QueueLesson
				reason = fmt.Sprintf("Remediation %s: relearn missing prerequisite %s before retesting %s.", remediation.ID, prerequisite.NodeID, remediation.Target.NodeID)
			}
			items = append(items, QueueItem{
				Type: itemType, NodeID: prerequisite.NodeID, Reason: reason,
				RemediationID: remediation.ID, AgentRank: len(items) + 1,
			})
			seen[prerequisite.NodeID] = true
		}
		if len(items) >= target || remediation.Target.CourseID != course.ID || !remediationPrerequisitesComplete(remediation) || seen[remediation.Target.NodeID] {
			continue
		}
		if profile.Mastery[remediation.Target.NodeID].IsMastered {
			continue
		}
		items = append(items, QueueItem{
			Type: QueueRetest, NodeID: remediation.Target.NodeID,
			Reason:        fmt.Sprintf("Remediation %s: verify recovery on the original target after prerequisite practice.", remediation.ID),
			RemediationID: remediation.ID, AgentRank: len(items) + 1,
		})
		seen[remediation.Target.NodeID] = true
	}
	return items
}

func selectEfficientReviewSubset(course Course, graph *Graph, curriculum *CurriculumGraph, profile LearnerProfile, frontier, due []ID, now time.Time, seed int64, maxItems int) []QueueItem {
	rng := rand.New(rand.NewSource(seed))
	dueSet := setFromIDs(due)
	candidates := make([]efficientReviewCandidate, 0, len(due)+len(frontier))
	for _, nodeID := range due {
		node := graph.Nodes[nodeID]
		candidates = append(candidates, efficientReviewCandidate{
			item:     QueueItem{Type: QueueReview, NodeID: nodeID},
			coverage: dueCoverage(curriculum, nodeID, dueSet),
			cost:     queueCandidateCost(node, QueueReview),
			tie:      rng.Int63(),
		})
	}
	for _, nodeID := range frontier {
		coverage := dueCoverage(curriculum, nodeID, dueSet)
		if len(coverage) == 0 {
			continue
		}
		candidates = append(candidates, efficientReviewCandidate{
			item:     QueueItem{Type: QueueLesson, NodeID: nodeID},
			coverage: coverage,
			cost:     queueCandidateCost(graph.Nodes[nodeID], QueueLesson),
			tie:      rng.Int63(),
		})
	}

	uncovered := make(map[ID]bool, len(due))
	for _, nodeID := range due {
		uncovered[nodeID] = true
	}
	selected := make([]QueueItem, 0, minInt(maxItems, len(candidates)))
	used := map[ID]bool{}
	recent := recentlyStudiedNodes(profile, course, 5)
	for len(uncovered) > 0 && len(selected) < maxItems {
		bestIndex := -1
		bestEfficiency := -1.0
		bestGain := -1.0
		for index, candidate := range candidates {
			if used[candidate.item.NodeID] {
				continue
			}
			gain := 0.0
			for reviewID, weight := range candidate.coverage {
				if uncovered[reviewID] {
					gain += reviewUrgency(profile.Reviews[reviewID], now) * weight
				}
			}
			if gain <= 0 {
				continue
			}
			interference := recentInterferencePenalty(graph, candidate.item.NodeID, recent)
			efficiency := gain/candidate.cost - 0.02*interference
			if bestIndex == -1 || efficiency > bestEfficiency+0.000001 ||
				(math.Abs(efficiency-bestEfficiency) <= 0.000001 && (gain > bestGain+0.000001 ||
					(math.Abs(gain-bestGain) <= 0.000001 && candidate.tie < candidates[bestIndex].tie))) {
				bestIndex = index
				bestEfficiency = efficiency
				bestGain = gain
			}
		}
		if bestIndex < 0 {
			break
		}
		candidate := candidates[bestIndex]
		used[candidate.item.NodeID] = true
		covered := make([]ID, 0, len(candidate.coverage))
		for reviewID := range candidate.coverage {
			if uncovered[reviewID] {
				covered = append(covered, reviewID)
				delete(uncovered, reviewID)
			}
		}
		sortIDs(covered)
		candidate.item.ReviewOf = covered
		candidate.item.AgentRank = len(selected) + 1
		candidate.item.Reason = efficientReviewReason(candidate.item, covered, bestGain, candidate.cost)
		selected = append(selected, candidate.item)
	}
	return selected
}

func dueCoverage(curriculum *CurriculumGraph, candidate ID, due map[ID]bool) map[ID]float64 {
	coverage := map[ID]float64{}
	if due[candidate] {
		coverage[candidate] = 1
	}
	for nodeID, weight := range curriculum.EncompassedClosure(candidate) {
		if due[nodeID] && reviewCoverageComplete(weight) {
			coverage[nodeID] = weight
		}
	}
	return coverage
}

func reviewCoverageComplete(weight float64) bool {
	return weight >= completeReviewCoverageWeight
}

func reviewUrgency(review ReviewRecord, now time.Time) float64 {
	overdueHours := math.Max(0, now.Sub(review.DueAt).Hours())
	intervalHours := math.Max(24, review.IntervalHours)
	relativeOverdue := overdueHours / intervalHours
	return 1 + math.Log1p(relativeOverdue) + 0.15*math.Min(float64(review.Lapses), 4)
}

func queueCandidateCost(node LessonNode, itemType QueueItemType) float64 {
	cost := 0.0
	node = problemsForQueueItem(node, QueueItem{Type: itemType})
	for _, knowledgePoint := range node.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			if problem.Type == ProblemMultipleChoice {
				cost += 1
			} else {
				cost += 2.5
			}
		}
	}
	if cost == 0 {
		cost = 1
	}
	if itemType == QueueLesson {
		cost *= 1.25
	}
	return cost
}

func efficientReviewReason(item QueueItem, covered []ID, gain, cost float64) string {
	kind := "Due retrieval"
	if item.Type == QueueLesson {
		kind = "Frontier lesson"
	}
	return fmt.Sprintf(
		"%s selected by the local review optimizer: covers %d due topic(s) through encompassing edges (urgency-weighted gain %.2f; estimated practice cost %.1f).",
		kind, len(covered), gain, cost,
	)
}

func selectFrontierLesson(course Course, graph *Graph, curriculum *CurriculumGraph, profile LearnerProfile, frontier []ID, now time.Time, seed int64) QueueItem {
	if nodeID, ok := courseOrientationOnFrontier(course, frontier); ok {
		return QueueItem{
			Type:      QueueLesson,
			NodeID:    nodeID,
			AgentRank: 1,
			Reason:    "Course opening: present the motivating orientation before other frontier lessons.",
		}
	}
	rng := rand.New(rand.NewSource(seed))
	if !hasLearningHistory(profile, course) {
		nodeID := frontier[rng.Intn(len(frontier))]
		return QueueItem{
			Type:      QueueLesson,
			NodeID:    nodeID,
			AgentRank: 1,
			Reason:    "Local bootstrap: seeded random selection because no learner history exists yet.",
		}
	}

	recent := recentlyStudiedNodes(profile, course, 5)
	componentDue := setFromIDs(curriculum.ComponentDueReviewIDs(profile, course.ID, now))
	candidates := make([]localQueueCandidate, 0, len(frontier))
	for _, nodeID := range frontier {
		coverage := 0.0
		closure := curriculum.EncompassedClosure(nodeID)
		for reviewID := range componentDue {
			coverage += closure[reviewID] * reviewUrgency(profile.Reviews[reviewID], now)
		}
		candidates = append(candidates, localQueueCandidate{
			item: QueueItem{
				Type:      QueueLesson,
				NodeID:    nodeID,
				AgentRank: 1,
				Reason:    "Local bootstrap: frontier lesson chosen for review coverage and low interference with recent work.",
			},
			score: coverage * 8,
			tie:   rng.Int63(),
		})
	}
	for index := range candidates {
		candidates[index].score -= recentInterferencePenalty(graph, candidates[index].item.NodeID, recent)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if math.Abs(candidates[i].score-candidates[j].score) > 0.000001 {
			return candidates[i].score > candidates[j].score
		}
		return candidates[i].tie < candidates[j].tie
	})
	return candidates[0].item
}

func courseOrientationOnFrontier(course Course, frontier []ID) (ID, bool) {
	ready := setFromIDs(frontier)
	for _, node := range course.Nodes {
		if !ready[node.ID] {
			continue
		}
		for _, tag := range node.Tags {
			if tag == courseOrientationTag {
				return node.ID, true
			}
		}
	}
	return "", false
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func appendEfficientReviewItems(course Course, graph *Graph, curriculum *CurriculumGraph, profile LearnerProfile, now time.Time, seed int64, items []QueueItem, target int) []QueueItem {
	if len(items) >= target {
		return items
	}
	due := curriculum.DueReviewIDs(profile, course.ID, now)
	if len(due) == 0 {
		return items
	}
	covered := map[ID]bool{}
	for _, item := range items {
		for _, reviewID := range due {
			if reviewCoverageComplete(curriculum.coverageWeight(item.NodeID, reviewID)) {
				covered[reviewID] = true
			}
		}
	}
	uncovered := make([]ID, 0, len(due))
	for _, reviewID := range due {
		if !covered[reviewID] {
			uncovered = append(uncovered, reviewID)
		}
	}
	if len(uncovered) == 0 {
		return items
	}
	additions := selectEfficientReviewSubset(
		course,
		graph,
		curriculum,
		profile,
		frontierWithoutUnresolvedRemediationTargets(curriculum.KnowledgeFrontier(profile, course.ID), profile, course.ID),
		uncovered,
		now,
		seed,
		target-len(items),
	)
	seen := map[ID]bool{}
	for _, item := range items {
		seen[item.NodeID] = true
	}
	for _, item := range additions {
		if seen[item.NodeID] {
			continue
		}
		seen[item.NodeID] = true
		items = append(items, item)
	}
	return items
}

func uncoveredReviewIDs(curriculum *CurriculumGraph, due []ID, items []QueueItem) []ID {
	var uncovered []ID
	for _, reviewID := range due {
		covered := false
		for _, item := range items {
			if reviewCoverageComplete(curriculum.coverageWeight(item.NodeID, reviewID)) {
				covered = true
				break
			}
		}
		if !covered {
			uncovered = append(uncovered, reviewID)
		}
	}
	return uncovered
}

func mergeQueueItems(fixed, planned []QueueItem, limit int, curriculum *CurriculumGraph, due []ID) []QueueItem {
	merged := append([]QueueItem(nil), fixed...)
	seen := map[ID]bool{}
	covered := map[ID]bool{}
	markCoverage := func(item QueueItem) {
		for _, reviewID := range due {
			if reviewCoverageComplete(curriculum.coverageWeight(item.NodeID, reviewID)) {
				covered[reviewID] = true
			}
		}
	}
	for _, item := range merged {
		seen[item.NodeID] = true
		markCoverage(item)
	}
	for _, item := range planned {
		if len(merged) >= limit || seen[item.NodeID] {
			continue
		}
		if item.Type == QueueReview {
			marginal := false
			for _, reviewID := range due {
				if !covered[reviewID] && reviewCoverageComplete(curriculum.coverageWeight(item.NodeID, reviewID)) {
					marginal = true
					break
				}
			}
			if !marginal {
				continue
			}
		}
		seen[item.NodeID] = true
		merged = append(merged, item)
		markCoverage(item)
	}
	return merged
}

func errorsNoAvailableWork(courseID ID) error {
	return fmt.Errorf("course %q has no actionable remaining items: no frontier lesson or due review", courseID)
}

func hasLearningHistory(profile LearnerProfile, course Course) bool {
	for _, node := range course.Nodes {
		if record, ok := profile.Mastery[node.ID]; ok && (record.Attempts > 0 || !record.UpdatedAt.IsZero()) {
			return true
		}
		if review, ok := profile.Reviews[node.ID]; ok && (!review.LastReviewedAt.IsZero() || review.SuccessfulReps > 0 || review.Lapses > 0) {
			return true
		}
	}
	return false
}

type studiedNode struct {
	id ID
	at time.Time
}

func recentlyStudiedNodes(profile LearnerProfile, course Course, limit int) []ID {
	var studied []studiedNode
	for _, node := range course.Nodes {
		at := profile.Mastery[node.ID].UpdatedAt
		if reviewedAt := profile.Reviews[node.ID].LastReviewedAt; reviewedAt.After(at) {
			at = reviewedAt
		}
		if !at.IsZero() {
			studied = append(studied, studiedNode{id: node.ID, at: at})
		}
	}
	sort.SliceStable(studied, func(i, j int) bool {
		if studied[i].at.Equal(studied[j].at) {
			return studied[i].id < studied[j].id
		}
		return studied[i].at.After(studied[j].at)
	})
	if limit > 0 && len(studied) > limit {
		studied = studied[:limit]
	}
	ids := make([]ID, len(studied))
	for index, node := range studied {
		ids[index] = node.id
	}
	return ids
}

func recentInterferencePenalty(graph *Graph, candidate ID, recent []ID) float64 {
	penalty := 0.0
	for index, previous := range recent {
		weight := 1 / float64(index+1)
		penalty += conceptSimilarity(graph, candidate, previous) * weight
	}
	return penalty
}

func conceptSimilarity(graph *Graph, left, right ID) float64 {
	if left == right {
		return 20
	}
	score := 0.0
	if graph.neighbors(left)[right] || graph.neighbors(right)[left] {
		score += 5
	}
	leftNode, leftOK := graph.Nodes[left]
	rightNode, rightOK := graph.Nodes[right]
	if !leftOK || !rightOK {
		return score
	}
	leftTokens := nodeConceptTokens(leftNode)
	rightTokens := nodeConceptTokens(rightNode)
	intersection := 0
	for token := range leftTokens {
		if rightTokens[token] {
			intersection++
		}
	}
	union := len(leftTokens) + len(rightTokens) - intersection
	if union > 0 {
		score += 4 * float64(intersection) / float64(union)
	}
	return score
}

func nodeConceptTokens(node LessonNode) map[string]bool {
	values := []string{node.Title, node.Summary, strings.Join(node.Tags, " ")}
	for _, kp := range node.KnowledgePoints {
		values = append(values, kp.Title)
	}
	tokens := map[string]bool{}
	for _, value := range values {
		for _, token := range strings.Fields(strings.ToLower(value)) {
			token = strings.Trim(token, ".,:;!?()[]{}\"'`-_/\\")
			if len(token) >= 4 {
				tokens[token] = true
			}
		}
	}
	return tokens
}
