package aristutor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type Planner interface {
	PlanQueue(context.Context, PlanRequest) (LessonQueue, error)
}

type PlanRequest struct {
	Course      Course         `json:"course"`
	Learner     LearnerProfile `json:"learner"`
	SessionID   ID             `json:"session_id"`
	Seed        int64          `json:"seed"`
	Frontier    []ID           `json:"frontier"`
	DueReviews  []ID           `json:"due_reviews"`
	MaxItems    int            `json:"max_items"`
	TutorRules  []string       `json:"tutor_rules"`
	RequestedAt time.Time      `json:"requested_at"`
}

func DefaultTutorRules() []string {
	return []string{
		"Only place new lessons on the learner's knowledge frontier.",
		"Prefer short exposition, then worked example, then active questions for every knowledge point.",
		"Use retrieval practice for reviews; reference material is a last resort.",
		"Interleave review topics and avoid back-to-back highly similar new lessons when alternatives exist.",
		"Use encompassing edges to compress due reviews when one task practices several topics.",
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
	return profile
}

func BuildPlannerPrompt(req PlanRequest) (string, error) {
	payload, err := json.MarshalIndent(req, "", "  ")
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
- Prefer due reviews when they cannot be compressed by a frontier lesson.
- Never mark mastery. The backend updates learner state only from logged learner actions.

Planning context:
%s
`, string(payload)), nil
}
