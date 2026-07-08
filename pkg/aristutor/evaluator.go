package aristutor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type AnswerEvaluator interface {
	EvaluateAnswer(context.Context, AnswerEvaluationRequest) (AnswerEvaluation, error)
}

type AnswerEvaluationRequest struct {
	Course         Course         `json:"course"`
	Node           LessonNode     `json:"node"`
	KnowledgePoint KnowledgePoint `json:"knowledge_point"`
	Problem        Problem        `json:"problem"`
	Answer         string         `json:"answer"`
	Learner        LearnerProfile `json:"learner"`
}

func EvaluateMultipleChoice(problem Problem, answer string) AnswerEvaluation {
	normalized := normalizeAnswer(answer)
	correct := normalizeAnswer(problem.CorrectAnswer)
	ok := correct != "" && normalized == correct
	result := AnswerEvaluation{
		Satisfactory: ok,
		Evaluator:    "code",
	}
	if ok {
		result.Feedback = "Correct."
		return result
	}
	result.Feedback = "Not quite. Choose the option that best matches the lesson."
	result.Hint = "Review the exposition and worked example, then answer with the choice id."
	return result
}

type CodexAppServerEvaluator struct {
	Bin    string
	Model  string
	CWD    string
	Logger Logger
}

func (e CodexAppServerEvaluator) EvaluateAnswer(ctx context.Context, req AnswerEvaluationRequest) (AnswerEvaluation, error) {
	prompt, err := BuildAnswerEvaluationPrompt(req)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	bin := e.Bin
	if bin == "" {
		bin = "codex"
	}
	model := e.Model
	if model == "" {
		model = "gpt-5.4"
	}
	e.Logger.Debugf("answer evaluator: starting codex app-server model=%s prompt_bytes=%d", model, len(prompt))
	client := NewCodexAppServerClient(bin, e.CWD)
	if err := client.Start(ctx); err != nil {
		return AnswerEvaluation{}, err
	}
	defer client.Close()
	if err := client.Initialize(ctx); err != nil {
		return AnswerEvaluation{}, err
	}
	threadID, err := client.StartThread(ctx, model)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	raw, err := client.StartTurnAndCollect(ctx, threadID, prompt)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	eval, err := parseAnswerEvaluation(raw)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	eval.Evaluator = "codex-app-server"
	eval.AgentTrace = AgentTrace{
		Provider: "codex-app-server",
		ThreadID: threadID,
		Prompt:   prompt,
		Raw:      raw,
		At:       time.Now().UTC(),
	}
	e.Logger.Debugf("answer evaluator: completed thread=%s satisfactory=%t raw_bytes=%d", threadID, eval.Satisfactory, len(raw))
	return eval, nil
}

func BuildAnswerEvaluationPrompt(req AnswerEvaluationRequest) (string, error) {
	payload := map[string]any{
		"course": map[string]any{
			"id":    req.Course.ID,
			"title": req.Course.Title,
		},
		"node": map[string]any{
			"id":      req.Node.ID,
			"title":   req.Node.Title,
			"summary": req.Node.Summary,
		},
		"knowledge_point": map[string]any{
			"id":         req.KnowledgePoint.ID,
			"title":      req.KnowledgePoint.Title,
			"exposition": req.KnowledgePoint.Exposition,
			"example":    req.KnowledgePoint.Example,
		},
		"problem": map[string]any{
			"id":            req.Problem.ID,
			"type":          req.Problem.Type,
			"prompt":        req.Problem.Prompt,
			"rubric":        req.Problem.Rubric,
			"sample_answer": req.Problem.SampleAnswer,
		},
		"answer": req.Answer,
		"learner": map[string]any{
			"id":        req.Learner.LearnerID,
			"interests": req.Learner.Interests,
		},
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`You are grading a learner's written answer inside Aristutor.

Return only JSON:
{
  "satisfactory": true|false,
  "feedback": "brief, direct feedback",
  "hint": "optional next-step hint if unsatisfactory"
}

Grade for conceptual sufficiency, not polish. Accept concise answers when they show the core idea. Do not reveal a full model answer when unsatisfactory; give a hint that helps the learner retry.

Context:
%s
`, string(data)), nil
}

func parseAnswerEvaluation(raw string) (AnswerEvaluation, error) {
	candidate := strings.TrimSpace(raw)
	start := strings.Index(candidate, "{")
	end := strings.LastIndex(candidate, "}")
	if start < 0 || end < start {
		return AnswerEvaluation{}, errors.New("answer evaluator response did not contain JSON")
	}
	var decoded AnswerEvaluation
	if err := json.Unmarshal([]byte(candidate[start:end+1]), &decoded); err != nil {
		return AnswerEvaluation{}, err
	}
	if decoded.Feedback == "" {
		if decoded.Satisfactory {
			decoded.Feedback = "Satisfactory."
		} else {
			decoded.Feedback = "Not yet satisfactory."
		}
	}
	return decoded, nil
}

func normalizeAnswer(answer string) string {
	return strings.ToUpper(strings.TrimSpace(answer))
}
