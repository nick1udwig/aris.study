package arisstudy

import (
	"fmt"
	"reflect"
	"time"
)

// actionableQueueItems is the single eligibility policy used for queue counts,
// replenishment decisions, generation checks, and next-item delivery.
func actionableQueueItems(queue LessonQueue, learner LearnerProfile, graph *Graph, now time.Time, debugUI bool) []QueueItem {
	items := make([]QueueItem, 0, len(queue.Items))
	for _, item := range queue.Items {
		if queueItemActionable(queue, item, learner, graph, now, debugUI) {
			items = append(items, item)
		}
	}
	return items
}

func queueItemActionable(queue LessonQueue, item QueueItem, learner LearnerProfile, graph *Graph, now time.Time, debugUI bool) bool {
	if _, ok := graph.Nodes[item.NodeID]; !ok {
		return false
	}
	diagnostic := learner.Diagnostics[queue.CourseID]
	if item.Type == QueueDiagnostic {
		return diagnostic.Status == "active" && !diagnostic.Tested[item.NodeID]
	}
	if diagnostic.Status == "active" {
		return false
	}
	switch item.Type {
	case QueueLesson:
		definition, _ := lessonActivityForNode(graph.Course, item.NodeID)
		progress := learner.ActivityProgress[ActivityRef{ID: definition.ID, Version: definition.Version}.QualifiedID()]
		started := queueItemStarted(learner, queue.CourseID, queue.ID, item.NodeID)
		state := nodeLearningState(graph.Course, item.NodeID, learner)
		failureRetry := item.RemediationID == "" && lessonRetryAfterFirstFailure(learner, graph.Course, item.NodeID)
		confirmationBlocked := item.RemediationID == "" && !started &&
			(state.RecoveryRequired || state.NeedsCleanConfirmation) && !failureRetry
		return (started || !nodeProgressionSatisfied(state)) && !confirmationBlocked &&
			!isUnresolvedRemediationTarget(learner, queue.CourseID, item.NodeID) &&
			lessonAttemptFresh(progress, queue.CreatedAt) &&
			(item.RemediationID == "" || remediationQueueItemActionable(learner, queue.CourseID, item))
	case QueueReview:
		fresh := reviewAttemptFresh(learner, graph.Course, item, queue.CreatedAt)
		return fresh && (nodeCapabilityReviewDue(learner, queue.CourseID, graph.Course.ReleaseID, item.NodeID, now) ||
			(debugUI && item.DebugForce))
	case QueueRemedy:
		return remediationQueueItemActionable(learner, queue.CourseID, item)
	case QueueRetest:
		return remediationQueueItemActionable(learner, queue.CourseID, item) &&
			remediationAttemptFresh(learner, item, queue.CreatedAt)
	default:
		return false
	}
}

// A localized remediation case opens after two failed lesson completions. The
// first failure may also set a clean-confirmation clock, so it needs one
// explicit acquisition retry in a new queue scope or the second observation
// can never occur. This exception does not apply to failed reviews, assisted
// work, or an already-open remediation case, and repeated problems remain
// ineligible as fresh capability evidence.
func lessonRetryAfterFirstFailure(learner LearnerProfile, course Course, nodeID ID) bool {
	if isUnresolvedRemediationTarget(learner, course.ID, nodeID) {
		return false
	}
	definition, err := lessonActivityForNode(course, nodeID)
	if err != nil {
		return false
	}
	for _, reference := range definition.CapabilityTargets {
		if intFromAny(learner.Metadata["failure_count:"+reference.QualifiedID()]) == 1 {
			return true
		}
	}
	return false
}

func remediationQueueItemActionable(learner LearnerProfile, courseID ID, item QueueItem) bool {
	remediation, ok := learner.Remediations[item.RemediationID]
	if !ok || remediation.Status != RemediationOpen {
		return false
	}
	switch item.Type {
	case QueueRetest:
		return remediation.Target.CourseID == courseID && remediation.Target.NodeID == item.NodeID &&
			remediationPrerequisitesComplete(remediation) && !capabilitySatisfied(learner, remediation.TargetCapability, CapabilityReadyToLayer)
	case QueueLesson, QueueRemedy:
		for _, prerequisite := range remediation.Prerequisites {
			state := learner.CapabilityState[prerequisite.QualifiedID()]
			if prerequisite.CourseID == courseID && state.RollupNode.NodeID == item.NodeID {
				if remediation.CompletedPrerequisites[prerequisite.QualifiedID()] {
					return false
				}
				if item.Type == QueueRemedy {
					return capabilitySatisfied(learner, prerequisite, CapabilityReadyToLayer)
				}
				return !capabilitySatisfied(learner, prerequisite, CapabilityReadyToLayer)
			}
		}
	}
	return false
}

// A failed lesson closes that queue-scoped attempt. Starting it again in the
// same queue would replay completed problems and aggregate old mistakes into
// the new score, so retries must be served from a queue created after failure.
func lessonAttemptFresh(progress ActivityProgress, queueCreatedAt time.Time) bool {
	lastFinished := progress.LastFailureAt
	if progress.LastCompletedAt.After(lastFinished) {
		lastFinished = progress.LastCompletedAt
	}
	return lastFinished.IsZero() || !lastFinished.After(queueCreatedAt)
}

func queueItemStarted(profile LearnerProfile, courseID, queueID, nodeID ID) bool {
	if queueID == "" || nodeID == "" {
		return false
	}
	if stringFromAny(profile.Metadata[servedContentMetadataKey(courseID, queueID, nodeID, "served_at")]) != "" {
		return true
	}
	if len(completedProblemsFrom(profile, courseID, queueID, nodeID)) > 0 {
		return true
	}
	_, ok := storedWorkScreen(profile, courseID, queueID, nodeID)
	return ok
}

func queueItemFinished(profile LearnerProfile, courseID, queueID, nodeID ID) bool {
	finished, _ := profile.Metadata[finishedQueueItemKey(courseID, queueID, nodeID)].(bool)
	return finished
}

func finishedQueueItemKey(courseID, queueID, nodeID ID) string {
	return fmt.Sprintf("finished_queue_item:%s:%s:%s", courseID, queueID, nodeID)
}

// A delayed retrieval needs an attempt scope created after the preceding
// lesson or review. Otherwise node-level problem statistics from acquisition
// can be mistaken for evidence from the review bank.
func reviewAttemptFresh(learner LearnerProfile, course Course, item QueueItem, queueCreatedAt time.Time) bool {
	references := append([]CapabilityRef(nil), item.ReviewOf...)
	if len(references) == 0 {
		if definition, err := lessonActivityForNode(course, item.NodeID); err == nil {
			references = definition.CapabilityTargets
		}
	}
	for _, reference := range references {
		if learner.CapabilityState[reference.QualifiedID()].LastObservedAt.After(queueCreatedAt) {
			return false
		}
	}
	return true
}

func reviewAttemptFreshByNode(learner LearnerProfile, courseID ID, item QueueItem, queueCreatedAt time.Time) bool {
	references := append([]CapabilityRef(nil), item.ReviewOf...)
	if len(references) == 0 {
		for _, state := range learner.CapabilityState {
			if state.Capability.CourseID == courseID && state.RollupNode.NodeID == item.NodeID {
				references = append(references, state.Capability)
			}
		}
	}
	for _, reference := range references {
		if learner.CapabilityState[reference.QualifiedID()].LastObservedAt.After(queueCreatedAt) {
			return false
		}
	}
	return true
}

// Retest failures update the durable remediation case. A retest item created
// before that update is the completed attempt, not a reusable retry token.
func remediationAttemptFresh(learner LearnerProfile, item QueueItem, queueCreatedAt time.Time) bool {
	remediation, ok := learner.Remediations[item.RemediationID]
	return ok && !remediation.UpdatedAt.After(queueCreatedAt)
}

// Answer evidence and completed-problem markers are scoped by queue ID. Once
// any lesson or retest attempt in a queue has failed, rotate the queue before
// serving more work so that a later retry cannot inherit that evidence or be
// starved by perpetual replenishment of the old queue.
func queueNeedsFreshAttemptScope(learner LearnerProfile, queue LessonQueue) bool {
	for _, item := range queue.Items {
		switch item.Type {
		case QueueLesson:
			if !lessonAttemptFresh(nodeActivityProgress(learner, queue.CourseID, item.NodeID), queue.CreatedAt) {
				return true
			}
		case QueueRetest:
			if item.RemediationID != "" && !remediationAttemptFresh(learner, item, queue.CreatedAt) {
				return true
			}
		}
	}
	return false
}

func queueItemNodeIDs(items []QueueItem) []ID {
	ids := make([]ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.NodeID)
	}
	return ids
}

func sameQueueItems(left, right []QueueItem) bool {
	return reflect.DeepEqual(left, right)
}
