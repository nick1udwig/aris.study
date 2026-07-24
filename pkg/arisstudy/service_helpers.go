package arisstudy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

func (s Service) RecentQueue(learnerID, courseID ID) (LessonQueue, error) {
	course, err := s.Course(courseID)
	if err != nil {
		return LessonQueue{}, err
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return LessonQueue{}, err
	}
	queue, ok := learner.Queues[courseID]
	if !ok {
		return LessonQueue{}, fmt.Errorf("%w: no queue for learner %q course %q", ErrQueueUnavailable, learnerID, courseID)
	}
	if err := validateQueueRelease(queue, course); err != nil {
		return LessonQueue{}, err
	}
	return queue, nil
}

func (s Service) Events(learnerID ID) ([]Event, error) {
	if learnerID == "" {
		return s.Store.LoadEvents()
	}
	return s.Store.EventsForLearner(learnerID)
}

func (s Service) now() time.Time {
	if s.Clock == nil {
		return time.Now().UTC()
	}
	return s.Clock.Now()
}

func sortCourses(courses []Course) {
	sort.Slice(courses, func(i, j int) bool { return courses[i].ID < courses[j].ID })
}

func workPositionFrom(profile LearnerProfile, courseID, queueID, nodeID ID) WorkPosition {
	position := WorkPosition{
		QueueID:           queueID,
		NodeID:            nodeID,
		CompletedProblems: completedProblemsFrom(profile, courseID, queueID, nodeID),
	}
	prefix := workProgressKey(courseID)
	if stringFromAny(profile.Metadata[prefix+":queue_id"]) != string(queueID) {
		return position
	}
	if stringFromAny(profile.Metadata[prefix+":node_id"]) != string(nodeID) {
		return position
	}
	position.ScreenIndex = intFromAny(profile.Metadata[prefix+":screen_index"])
	return position
}

func storedWorkScreen(profile LearnerProfile, courseID, queueID, nodeID ID) (int, bool) {
	if queueID == "" {
		queue, ok := profile.Queues[courseID]
		if !ok {
			return 0, false
		}
		queueID = queue.ID
	}
	prefix := workProgressKey(courseID)
	if stringFromAny(profile.Metadata[prefix+":queue_id"]) != string(queueID) {
		return 0, false
	}
	if stringFromAny(profile.Metadata[prefix+":node_id"]) != string(nodeID) {
		return 0, false
	}
	return intFromAny(profile.Metadata[prefix+":screen_index"]), true
}

func completedProblemsFrom(profile LearnerProfile, courseID, queueID, nodeID ID) []CompletedProblem {
	prefix := completedProblemPrefix(courseID, queueID, nodeID)
	var completed []CompletedProblem
	for key, value := range profile.Metadata {
		isCompleted, ok := value.(bool)
		if !ok || !isCompleted || !strings.HasPrefix(key, prefix) {
			continue
		}
		parts := strings.SplitN(strings.TrimPrefix(key, prefix), ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		completed = append(completed, CompletedProblem{
			KnowledgePointID: ID(parts[0]),
			ProblemID:        ID(parts[1]),
		})
	}
	sort.Slice(completed, func(i, j int) bool {
		if completed[i].KnowledgePointID == completed[j].KnowledgePointID {
			return completed[i].ProblemID < completed[j].ProblemID
		}
		return completed[i].KnowledgePointID < completed[j].KnowledgePointID
	})
	return completed
}

func isQueueUnavailableError(err error) bool {
	return errors.Is(err, ErrQueueUnavailable) || errors.Is(err, ErrCourseReleaseChanged)
}

func validateQueueRelease(queue LessonQueue, course Course) error {
	if queue.CourseID != course.ID {
		return fmt.Errorf("queue course %q does not match loaded course %q", queue.CourseID, course.ID)
	}
	if queue.ReleaseID == "" {
		return fmt.Errorf("%w: queue %q has no durable release identity", ErrCourseReleaseChanged, queue.ID)
	}
	if queue.ReleaseID != course.ReleaseID {
		return fmt.Errorf("%w: queue %q is pinned to %q, current release is %q",
			ErrCourseReleaseChanged, queue.ID, queue.ReleaseID, course.ReleaseID)
	}
	return nil
}

func sanitizeNodeForWork(node LessonNode) LessonNode {
	for i := range node.KnowledgePoints {
		for j := range node.KnowledgePoints[i].Problems {
			node.KnowledgePoints[i].Problems[j].CorrectAnswer = ""
			node.KnowledgePoints[i].Problems[j].SampleAnswer = ""
		}
	}
	return node
}

func lessonOnlyNode(node LessonNode) LessonNode {
	for i := range node.KnowledgePoints {
		node.KnowledgePoints[i].Problems = nil
	}
	return node
}

func tutorLessonPage(node LessonNode, screenIndex int) (TutorLessonPage, error) {
	if screenIndex < 0 {
		return TutorLessonPage{}, errors.New("screen index cannot be negative")
	}
	current := 0
	for _, knowledgePoint := range node.KnowledgePoints {
		base := TutorLessonPage{
			ScreenIndex:         screenIndex,
			NodeID:              node.ID,
			NodeTitle:           node.Title,
			NodeSummary:         node.Summary,
			KnowledgePointID:    knowledgePoint.ID,
			KnowledgePointTitle: knowledgePoint.Title,
		}
		if current == screenIndex {
			base.Kind = "lesson"
			base.Content = knowledgePoint.Exposition
			return base, nil
		}
		current++
		for exampleIndex, example := range normalizeExamples(knowledgePoint) {
			if current == screenIndex {
				base.Kind = "example"
				base.ExampleIndex = exampleIndex
				base.Content = example
				return base, nil
			}
			current++
		}
		current += len(knowledgePoint.Problems)
	}
	return TutorLessonPage{}, fmt.Errorf("screen index %d out of range for node %q", screenIndex, node.ID)
}

func isProblemScreen(node LessonNode, screenIndex int) (bool, error) {
	if screenIndex < 0 {
		return false, errors.New("screen index cannot be negative")
	}
	current := 0
	for _, kp := range node.KnowledgePoints {
		if current == screenIndex {
			return false, nil
		}
		current++
		for range normalizeExamples(kp) {
			if current == screenIndex {
				return false, nil
			}
			current++
		}
		for range kp.Problems {
			if current == screenIndex {
				return true, nil
			}
			current++
		}
	}
	return false, fmt.Errorf("screen index %d out of range for node %q", screenIndex, node.ID)
}

func normalizeExamples(kp KnowledgePoint) []string {
	candidates := make([]string, 0, 1+len(kp.Examples))
	candidates = append(candidates, kp.Example)
	candidates = append(candidates, kp.Examples...)
	seen := map[string]bool{}
	examples := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		examples = append(examples, candidate)
	}
	return examples
}

func findProblem(course Course, nodeID, kpID, problemID ID) (LessonNode, KnowledgePoint, Problem, error) {
	for _, node := range course.Nodes {
		if node.ID != nodeID {
			continue
		}
		for _, kp := range node.KnowledgePoints {
			if kp.ID != kpID {
				continue
			}
			for _, problem := range kp.Problems {
				if problem.ID == problemID {
					return node, kp, problem, nil
				}
			}
			return node, kp, Problem{}, fmt.Errorf("problem %q not found", problemID)
		}
		return node, KnowledgePoint{}, Problem{}, fmt.Errorf("knowledge point %q not found", kpID)
	}
	return LessonNode{}, KnowledgePoint{}, Problem{}, fmt.Errorf("node %q not found", nodeID)
}
