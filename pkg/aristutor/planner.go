package aristutor

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Planner interface {
	PlanQueue(context.Context, PlanRequest) (LessonQueue, error)
}

type PlanRequest struct {
	Course          Course         `json:"course"`
	Learner         LearnerProfile `json:"learner"`
	SessionID       ID             `json:"session_id"`
	Seed            int64          `json:"seed"`
	Frontier        []ID           `json:"frontier"`
	DueReviews      []ID           `json:"due_reviews"`
	RecentlyStudied []ID           `json:"recently_studied"`
	ExcludeNodes    []ID           `json:"exclude_nodes"`
	MaxItems        int            `json:"max_items"`
	TutorRules      []string       `json:"tutor_rules"`
	RequestedAt     time.Time      `json:"requested_at"`
}

func DefaultTutorRules() []string {
	return []string{
		"Only place new lessons on the learner's knowledge frontier.",
		"Prefer short exposition, then worked example, then active questions for every knowledge point.",
		"Use retrieval practice for reviews; reference material is a last resort.",
		"Interleave review topics and avoid back-to-back highly similar new lessons when alternatives exist.",
		"Apply non-interference: prefer new material dissimilar to recently studied concepts when the frontier offers alternatives.",
		"Use only full-weight encompassing edges to discharge and compress due reviews; partial edges earn fractional implicit credit but do not replace retrieval.",
		"Treat due_reviews as the uncovered remainder after deterministic review optimization; do not duplicate review coverage already represented by queued items.",
		"Trigger remedial review of key prerequisites when repeated failure localizes to a knowledge point.",
		"Keep cognitive load low by choosing bite-size lessons with mastered prerequisites.",
	}
}

func LearnerForPlanner(profile LearnerProfile) LearnerProfile {
	queues := profile.Queues
	profile.Queues = map[ID]LessonQueue{}
	for id, queue := range queues {
		queue.AgentTrace.Prompt = ""
		queue.AgentTrace.Raw = ""
		profile.Queues[id] = queue
	}
	metadata := make(map[string]any, len(profile.Metadata))
	for key, value := range profile.Metadata {
		if strings.HasPrefix(key, "served_content\x00") {
			continue
		}
		metadata[key] = value
	}
	profile.Metadata = metadata
	return profile
}

func BuildPlannerPrompt(req PlanRequest) (string, error) {
	payload, err := json.MarshalIndent(plannerPayload(req), "", "  ")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`You are the Aristotle tutor planning agent for Aristutor.

Select the next lesson queue for the learner. Return only JSON matching this shape:
{
  "items": [
    {"type":"lesson|review|remedy","node_id":"...","reason":"...", "review_of":["..."]}
  ],
  "rationale": "brief explanation"
}

Hard constraints:
- Use the provided seed for any nondeterministic tie-breaks.
- New lessons must come from frontier unless the learner explicitly changed course or hit a wall.
- Prefer due reviews when they cannot be compressed by a frontier lesson through full-weight encompassing edges. Partial encompassing edges do not discharge due_reviews.
- Avoid conceptually similar new lessons in close succession when a dissimilar frontier option exists.
- Do not return nodes listed in exclude_nodes; they are already on the active queue.
- Never mark mastery. The backend updates learner state only from logged learner actions.

Planning context:
%s
`, string(payload)), nil
}

type plannerPromptPayload struct {
	Course          plannerCourse  `json:"course"`
	Learner         plannerLearner `json:"learner"`
	SessionID       ID             `json:"session_id"`
	Seed            int64          `json:"seed"`
	Frontier        []ID           `json:"frontier"`
	DueReviews      []ID           `json:"due_reviews"`
	RecentlyStudied []ID           `json:"recently_studied"`
	ExcludeNodes    []ID           `json:"exclude_nodes"`
	MaxItems        int            `json:"max_items"`
	TutorRules      []string       `json:"tutor_rules"`
	RequestedAt     time.Time      `json:"requested_at"`
}

type plannerCourse struct {
	ID               ID                `json:"id"`
	Title            string            `json:"title"`
	Description      string            `json:"description,omitempty"`
	Source           string            `json:"source,omitempty"`
	Nodes            []plannerNode     `json:"nodes"`
	Edges            []Edge            `json:"edges"`
	InterCourseEdges []InterCourseEdge `json:"inter_course_edges,omitempty"`
}

type plannerNode struct {
	ID               ID       `json:"id"`
	Title            string   `json:"title"`
	Summary          string   `json:"summary,omitempty"`
	Tags             []string `json:"tags,omitempty"`
	KnowledgePoints  []ID     `json:"knowledge_points,omitempty"`
	KeyPrerequisites []ID     `json:"key_prerequisites,omitempty"`
}

type plannerLearner struct {
	LearnerID   ID                         `json:"learner_id"`
	Interests   []string                   `json:"interests,omitempty"`
	Constraints []string                   `json:"constraints,omitempty"`
	Mastery     map[ID]MasteryRecord       `json:"mastery"`
	Reviews     map[ID]ReviewRecord        `json:"reviews"`
	Queues      map[ID]plannerQueueSummary `json:"queues,omitempty"`
	Metadata    map[string]any             `json:"metadata,omitempty"`
}

type plannerQueueSummary struct {
	ID        ID          `json:"id"`
	CourseID  ID          `json:"course_id"`
	SessionID ID          `json:"session_id"`
	Seed      int64       `json:"seed"`
	Items     []QueueItem `json:"items"`
}

func plannerPayload(req PlanRequest) plannerPromptPayload {
	return plannerPromptPayload{
		Course:          plannerCourseFrom(req.Course),
		Learner:         plannerLearnerFrom(req.Learner),
		SessionID:       req.SessionID,
		Seed:            req.Seed,
		Frontier:        nonNilIDs(req.Frontier),
		DueReviews:      nonNilIDs(req.DueReviews),
		RecentlyStudied: nonNilIDs(req.RecentlyStudied),
		ExcludeNodes:    nonNilIDs(req.ExcludeNodes),
		MaxItems:        req.MaxItems,
		TutorRules:      req.TutorRules,
		RequestedAt:     req.RequestedAt,
	}
}

func plannerCourseFrom(course Course) plannerCourse {
	out := plannerCourse{
		ID:               course.ID,
		Title:            course.Title,
		Description:      course.Description,
		Source:           course.Source,
		Edges:            course.Edges,
		InterCourseEdges: course.InterCourseEdges,
	}
	for _, node := range course.Nodes {
		brief := plannerNode{
			ID:      node.ID,
			Title:   node.Title,
			Summary: node.Summary,
			Tags:    node.Tags,
		}
		seenPrereq := map[ID]bool{}
		for _, kp := range node.KnowledgePoints {
			brief.KnowledgePoints = append(brief.KnowledgePoints, kp.ID)
			for _, prereq := range kp.KeyPrerequisites {
				if !seenPrereq[prereq] {
					brief.KeyPrerequisites = append(brief.KeyPrerequisites, prereq)
					seenPrereq[prereq] = true
				}
			}
		}
		out.Nodes = append(out.Nodes, brief)
	}
	return out
}

func plannerLearnerFrom(profile LearnerProfile) plannerLearner {
	out := plannerLearner{
		LearnerID:   profile.LearnerID,
		Interests:   profile.Interests,
		Constraints: profile.Constraints,
		Mastery:     profile.Mastery,
		Reviews:     profile.Reviews,
		Queues:      map[ID]plannerQueueSummary{},
		Metadata:    profile.Metadata,
	}
	for id, queue := range profile.Queues {
		out.Queues[id] = plannerQueueSummary{
			ID:        queue.ID,
			CourseID:  queue.CourseID,
			SessionID: queue.SessionID,
			Seed:      queue.Seed,
			Items:     queue.Items,
		}
	}
	return out
}

func nonNilIDs(ids []ID) []ID {
	if ids == nil {
		return []ID{}
	}
	return ids
}
