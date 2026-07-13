package aristutor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Tutor interface {
	AskTutor(context.Context, TutorRequest) (TutorAnswer, error)
}

type TutorRequest struct {
	Course   Course         `json:"course"`
	Courses  []Course       `json:"courses,omitempty"`
	Node     LessonNode     `json:"node,omitempty"`
	Learner  LearnerProfile `json:"learner"`
	Question TutorQuestion  `json:"question"`
}

type CodexAppServerTutor struct {
	Bin    string
	Model  string
	Effort string
	CWD    string
	Logger Logger
}

const (
	DefaultTutorModel  = "gpt-5.6-sol"
	DefaultTutorEffort = "medium"
)

func (t CodexAppServerTutor) AskTutor(ctx context.Context, req TutorRequest) (TutorAnswer, error) {
	prompt, err := BuildTutorPrompt(req)
	if err != nil {
		return TutorAnswer{}, err
	}
	bin := t.Bin
	if bin == "" {
		bin = "codex"
	}
	model := t.Model
	if model == "" {
		model = DefaultTutorModel
	}
	effort := t.Effort
	if strings.TrimSpace(effort) == "" {
		effort = DefaultTutorEffort
	}
	effort = normalizedCodexEffort(effort)
	t.Logger.Debugf("tutor: starting codex app-server model=%s effort=%s prompt_bytes=%d", model, effort, len(prompt))
	client := NewCodexAppServerClient(bin, t.CWD)
	if err := client.Start(ctx); err != nil {
		return TutorAnswer{}, err
	}
	defer client.Close()
	if err := client.Initialize(ctx); err != nil {
		return TutorAnswer{}, err
	}
	threadID, err := client.StartThread(ctx, model)
	if err != nil {
		return TutorAnswer{}, err
	}
	raw, err := client.StartTurnAndCollect(ctx, threadID, prompt, CodexTurnOptions{Effort: effort})
	if err != nil {
		return TutorAnswer{}, err
	}
	answer := strings.TrimSpace(raw)
	if answer == "" {
		return TutorAnswer{}, errors.New("tutor returned empty answer")
	}
	t.Logger.Debugf("tutor: completed thread=%s raw_bytes=%d", threadID, len(raw))
	return TutorAnswer{
		Answer: answer,
		Tutor:  "codex-app-server",
		AgentTrace: AgentTrace{
			Provider: "codex-app-server",
			ThreadID: threadID,
			Prompt:   prompt,
			Raw:      raw,
			At:       time.Now().UTC(),
		},
	}, nil
}

func BuildTutorPrompt(req TutorRequest) (string, error) {
	if len(req.Courses) > 0 {
		courses := make([]Course, len(req.Courses))
		for i, course := range req.Courses {
			courses[i] = tutorCourseFrom(course)
		}
		payload := map[string]any{
			"courses": courses,
			"learner": LearnerForPlanner(req.Learner),
			"question": map[string]any{
				"text": req.Question.Question,
			},
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(`You are the Aristutor tutoring agent.

Answer the learner's general question using only the provided course catalog and learner state. Help them understand course concepts, choose where to learn, or make sense of their progress.

No internet access is available or allowed. Do not browse, search, call external tools, cite outside sources, or introduce facts that are not supported by the provided context. If the question is outside the available course context, say so and offer a course-grounded next step.

Keep the answer concise, warm, and practical. Use Markdown when structure helps, TeX delimiters $...$ or $$...$$ for math, and backticks or fenced blocks for code. Do not solve, grade, hint at, narrow down, or give the answer to any assessment problem.

Context:
%s
`, string(data)), nil
	}

	payload := map[string]any{
		"course":  tutorCourseFrom(req.Course),
		"node":    lessonOnlyNode(req.Node),
		"learner": LearnerForPlanner(req.Learner),
		"question": map[string]any{
			"session_id":         req.Question.SessionID,
			"queue_id":           req.Question.QueueID,
			"node_id":            req.Question.NodeID,
			"knowledge_point_id": req.Question.KnowledgePointID,
			"problem_id":         req.Question.ProblemID,
			"screen_index":       req.Question.ScreenIndex,
			"text":               req.Question.Question,
		},
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`You are the Aristutor tutoring agent.

Answer the learner's lesson-clarification question using only the provided course graph, current lesson context, and learner state.

No internet access is available or allowed. Do not browse, search, call external tools, cite outside sources, or introduce facts that are not supported by the provided context. If the learner asks for something outside the course context, say that it is outside the current course context and offer a course-grounded next step.

Keep the answer concise and helpful. Clarify terms, restate examples, or give a small analogous example when useful. Use Markdown when structure helps, TeX delimiters $...$ or $$...$$ for math, and backticks or fenced blocks for code.

Do not solve, grade, hint at, narrow down, or give the answer to any problem. If the learner asks about a problem prompt, choices, written answer, whether an answer is correct, what to choose, or how to solve the current problem, refuse briefly and tell them to attempt the problem or go back to the lesson screen for conceptual clarification.

Context:
%s
`, string(data)), nil
}

func tutorCourseFrom(course Course) Course {
	for i := range course.Nodes {
		course.Nodes[i] = lessonOnlyNode(course.Nodes[i])
	}
	return course
}
