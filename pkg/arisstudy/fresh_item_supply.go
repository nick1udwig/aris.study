package arisstudy

import (
	"fmt"
	"strings"
	"time"
)

func problemPartitionCandidates(point KnowledgePoint, partition GeneratedItemPartition) []Problem {
	acquisition := make([]Problem, 0, len(point.Problems))
	review := make([]Problem, 0, len(point.Problems))
	for _, problem := range point.Problems {
		if problem.ReservedForReview != nil && *problem.ReservedForReview {
			review = append(review, problem)
		} else {
			acquisition = append(acquisition, problem)
		}
	}
	if partition == GeneratedPartitionAcquisition {
		return acquisition
	}
	// Acquisition cases beyond the lesson cap are intentionally available for
	// later retrieval, matching the runtime queue projection.
	if len(acquisition) > maxProblemsPerKnowledgePoint {
		review = append(append([]Problem(nil), acquisition[maxProblemsPerKnowledgePoint:]...), review...)
	}
	return review
}

func problemHistoryPrefix(courseID, releaseID, nodeID, knowledgePointID, problemID ID) string {
	return fmt.Sprintf("problem:%s:%s:%s:%s:%s", courseID, releaseID, nodeID, knowledgePointID, problemID)
}

func problemAttemptedBefore(learner LearnerProfile, courseID, releaseID, nodeID, knowledgePointID, problemID ID, before time.Time) bool {
	historyKey := problemHistoryPrefix(courseID, releaseID, nodeID, knowledgePointID, problemID)
	if exposure, ok := learner.ProblemExposure[historyKey]; ok && !exposure.FirstAttemptAt.IsZero() {
		return before.IsZero() || !exposure.FirstAttemptAt.After(before)
	}
	// Read the legacy metadata key during the schema transition. New writes use
	// the bounded problem-history projection and never recreate this key.
	first := strings.TrimSpace(stringFromAny(learner.Metadata[historyKey+":first_attempt_at"]))
	if first != "" {
		if at, err := time.Parse(time.RFC3339Nano, first); err == nil {
			return before.IsZero() || !at.After(before)
		}
	}
	for _, completion := range learner.ProblemCompletions {
		if completion.CourseID == courseID && completion.ReleaseID == releaseID && completion.NodeID == nodeID && completion.KnowledgePointID == knowledgePointID && completion.ProblemID == problemID {
			return before.IsZero() || !completion.FirstCompletedAt.After(before)
		}
	}
	return false
}

func orderedProblemsByExposure(problems []Problem, learner LearnerProfile, courseID, releaseID, nodeID, knowledgePointID ID, before time.Time) []Problem {
	fresh := make([]Problem, 0, len(problems))
	exposed := make([]Problem, 0, len(problems))
	completed := make([]Problem, 0, len(problems))
	for _, problem := range problems {
		if problemCompletedBefore(learner, courseID, releaseID, nodeID, knowledgePointID, problem.ID, before) {
			completed = append(completed, problem)
		} else if problemAttemptedBefore(learner, courseID, releaseID, nodeID, knowledgePointID, problem.ID, before) {
			exposed = append(exposed, problem)
		} else {
			fresh = append(fresh, problem)
		}
	}
	result := append(fresh, exposed...)
	return append(result, completed...)
}

func freshProblemCount(point KnowledgePoint, partition GeneratedItemPartition, learner LearnerProfile, courseID, releaseID, nodeID ID, at time.Time) int {
	count := 0
	for _, problem := range problemPartitionCandidates(point, partition) {
		if !problemAttemptedBefore(learner, courseID, releaseID, nodeID, point.ID, problem.ID, at) {
			count++
		}
	}
	return count
}

func partitionForQueueItem(item QueueItem) (GeneratedItemPartition, bool) {
	switch item.Type {
	case QueueLesson:
		return GeneratedPartitionAcquisition, true
	case QueueReview, QueueRemedy, QueueRetest:
		return GeneratedPartitionReview, true
	default:
		return "", false
	}
}

// EnsureFreshItemSupply performs only the fast, durable scheduling step. It
// never calls a model in the learner request. The background worker owns all
// generation and validation work.
func (s Service) EnsureFreshItemSupply(learnerID, courseID ID, item QueueItem, trigger FreshItemJobTrigger) ([]FreshItemSupplyStatus, error) {
	runtime, enabled, err := s.freshItemRuntime()
	if err != nil || !enabled {
		return nil, err
	}
	partition, supported := partitionForQueueItem(item)
	if !supported {
		return nil, nil
	}
	course, err := s.Course(courseID)
	if err != nil {
		return nil, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return nil, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return nil, err
	}
	node, ok := graph.Nodes[item.NodeID]
	if !ok {
		return nil, fmt.Errorf("node %q not found", item.NodeID)
	}
	targeted := map[ID]bool{}
	for _, reference := range item.ReviewOf {
		if reference.CourseID == course.ID && reference.ReleaseID == course.ReleaseID {
			targeted[reference.CapabilityID] = true
		}
	}
	hasLocalTarget := false
	for _, point := range node.KnowledgePoints {
		if targeted[point.ID] {
			hasLocalTarget = true
			break
		}
	}
	if !hasLocalTarget {
		targeted = map[ID]bool{}
	}
	statuses := []FreshItemSupplyStatus{}
	now := s.now()
	for _, point := range node.KnowledgePoints {
		if len(targeted) > 0 && !targeted[point.ID] {
			continue
		}
		if freshProblemCount(point, partition, learner, course.ID, course.ReleaseID, node.ID, now) >= runtime.MinimumFreshItems {
			continue
		}
		target := CapabilityRef{CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: point.ID}
		jobs, listErr := s.Store.FreshItemJobs(FreshItemJobFilter{
			CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: point.ID, Limit: 10,
		})
		if listErr != nil {
			return nil, listErr
		}
		coolingDown := false
		for _, existing := range jobs {
			if existing.Partition != partition {
				continue
			}
			if existing.Status == FreshItemJobFailed && !existing.CompletedAt.IsZero() && now.Sub(existing.CompletedAt) < runtime.FailureCooldown {
				statuses = append(statuses, freshItemSupplyStatus(existing))
				coolingDown = true
			}
			break
		}
		if coolingDown {
			continue
		}
		job, _, requestErr := s.RequestFreshItems(RequestFreshItemJob{
			Target: target, Partition: partition, Count: runtime.BatchSize,
			Trigger: trigger, RequestedBy: string(trigger),
		})
		if requestErr != nil {
			return nil, requestErr
		}
		statuses = append(statuses, freshItemSupplyStatus(job))
	}
	return statuses, nil
}

func freshItemSupplyStatus(job FreshItemJob) FreshItemSupplyStatus {
	return FreshItemSupplyStatus{JobID: job.ID, Capability: job.Target, Partition: job.Partition, Status: job.Status}
}
