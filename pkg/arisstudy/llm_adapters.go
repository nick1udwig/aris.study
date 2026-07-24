package arisstudy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// LLMPlanner adapts the provider-neutral backend to the deterministic learning
// core's existing Planner boundary.
type LLMPlanner struct {
	Backend LLMBackend
	Model   string
	Effort  string
	Logger  Logger
}

func (planner LLMPlanner) PlanQueue(ctx context.Context, request PlanRequest) (LessonQueue, error) {
	if planner.Backend == nil {
		return LessonQueue{}, errors.New("queue planner LLM backend is not configured")
	}
	prompt, err := BuildPlannerPrompt(request)
	if err != nil {
		return LessonQueue{}, err
	}
	model := strings.TrimSpace(planner.Model)
	if model == "" {
		model = DefaultQueuePlannerModel
	}
	effort := normalizedLLMEffort(planner.Effort)
	if effort == "" {
		effort = DefaultQueuePlannerEffort
	}
	planner.Logger.Debugf("planner: starting provider=%s model=%s effort=%s prompt_bytes=%d frontier=%v due_capabilities=%v",
		planner.Backend.Provider(), model, effort, len(prompt), request.Frontier, request.DueCapabilities)
	response, err := planner.Backend.Generate(ctx, LLMRequest{
		Model: model, Effort: effort, Prompt: prompt,
		OutputSchemaName: "lesson_queue", OutputSchema: plannerOutputSchema(request.MaxItems),
		SafetyIdentifier: llmSafetyIdentifier(request.Learner.LearnerID),
		Metadata:         map[string]string{"component": "planner"},
	})
	if err != nil {
		return LessonQueue{}, fmt.Errorf("plan queue with %s: %w", planner.Backend.Provider(), err)
	}
	items, err := parsePlannerItems(response.Text)
	if err != nil {
		return LessonQueue{}, err
	}
	response = completeLLMResponse(planner.Backend, response)
	planner.Logger.Debugf("planner: completed provider=%s model=%s response=%s request=%s input_tokens=%d output_tokens=%d",
		response.Provider, response.Model, response.ID, response.RequestID, response.Usage.InputTokens, response.Usage.OutputTokens)
	now := timeNowUTC()
	return LessonQueue{
		ID:         ID(fmt.Sprintf("queue_%d", now.UnixNano())),
		CourseID:   request.Course.ID,
		ReleaseID:  request.Course.ReleaseID,
		SessionID:  request.SessionID,
		Seed:       request.Seed,
		CreatedAt:  now,
		Items:      items,
		AgentTrace: llmAgentTrace(response, prompt),
	}, nil
}

// LLMAnswerEvaluator adapts an LLMBackend to criterion-structured grading.
type LLMAnswerEvaluator struct {
	Backend         LLMBackend
	VerifierBackend LLMBackend
	Model           string
	VerifierModel   string
	Effort          string
	VerifierEffort  string
	CWD             string
	Logger          Logger
}

func (evaluator LLMAnswerEvaluator) EvaluateAnswer(ctx context.Context, request AnswerEvaluationRequest) (AnswerEvaluation, error) {
	if evaluator.Backend == nil {
		return AnswerEvaluation{}, errors.New("answer evaluator LLM backend is not configured")
	}
	prompt, err := BuildAnswerEvaluationPrompt(request)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	model := strings.TrimSpace(evaluator.Model)
	if model == "" {
		model = DefaultTutorModel
	}
	effort := normalizedLLMEffort(evaluator.Effort)
	if effort == "" {
		effort = DefaultTutorEffort
	}
	evaluator.Logger.Debugf("answer evaluator: starting provider=%s model=%s effort=%s prompt_bytes=%d",
		evaluator.Backend.Provider(), model, effort, len(prompt))
	response, err := evaluator.Backend.Generate(ctx, LLMRequest{
		Model: model, Effort: effort, Prompt: prompt,
		OutputSchemaName: "answer_evaluation", OutputSchema: answerEvaluationOutputSchema(request.Capability.Criteria),
		Workspace:        optionalLLMDirectory(evaluator.CWD),
		SafetyIdentifier: llmSafetyIdentifier(request.Learner.LearnerID),
		Metadata:         map[string]string{"component": "answer_evaluator"},
	})
	if err != nil {
		return AnswerEvaluation{}, fmt.Errorf("evaluate answer with %s: %w", evaluator.Backend.Provider(), err)
	}
	result, err := parseAnswerEvaluation(response.Text)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	response = completeLLMResponse(evaluator.Backend, response)
	result = finalizeAnswerEvaluation(result, request.Problem, request.Capability)
	result.Evaluator = response.Provider
	result.AgentTrace = llmAgentTrace(response, prompt)
	if result.Satisfactory {
		result, err = evaluator.verifySatisfactoryAnswer(ctx, request, result, response, prompt, model, effort)
		if err != nil {
			return AnswerEvaluation{}, err
		}
	}
	evaluator.Logger.Debugf("answer evaluator: completed provider=%s model=%s response=%s request=%s satisfactory=%t input_tokens=%d output_tokens=%d",
		response.Provider, response.Model, response.ID, response.RequestID, result.Satisfactory,
		response.Usage.InputTokens, response.Usage.OutputTokens)
	return result, nil
}

func (evaluator LLMAnswerEvaluator) verifySatisfactoryAnswer(
	ctx context.Context,
	request AnswerEvaluationRequest,
	primary AnswerEvaluation,
	primaryResponse LLMResponse,
	primaryPrompt, primaryModel, primaryEffort string,
) (AnswerEvaluation, error) {
	prompt, err := BuildAnswerVerificationPrompt(request)
	if err != nil {
		return AnswerEvaluation{}, err
	}
	backend := evaluator.VerifierBackend
	if backend == nil {
		backend = evaluator.Backend
	}
	model := strings.TrimSpace(evaluator.VerifierModel)
	if model == "" {
		model = primaryModel
	}
	effort := normalizedLLMEffort(evaluator.VerifierEffort)
	if effort == "" {
		effort = primaryEffort
	}
	evaluator.Logger.Debugf("answer verifier: starting provider=%s model=%s effort=%s prompt_bytes=%d",
		backend.Provider(), model, effort, len(prompt))
	response, err := backend.Generate(ctx, LLMRequest{
		Model: model, Effort: effort, Prompt: prompt,
		OutputSchemaName: "answer_evaluation_verification", OutputSchema: answerEvaluationOutputSchema(request.Capability.Criteria),
		Workspace:        optionalLLMDirectory(evaluator.CWD),
		SafetyIdentifier: llmSafetyIdentifier(request.Learner.LearnerID),
		Metadata:         map[string]string{"component": "answer_evaluator_verifier"},
	})
	if err != nil {
		return AnswerEvaluation{}, fmt.Errorf("verify answer with %s: %w", backend.Provider(), err)
	}
	verification, err := parseAnswerEvaluation(response.Text)
	if err != nil {
		return AnswerEvaluation{}, fmt.Errorf("parse answer verification: %w", err)
	}
	response = completeLLMResponse(backend, response)
	verification = finalizeAnswerEvaluation(verification, request.Problem, request.Capability)
	result := combineVerifiedAnswerEvaluation(primary, verification)
	result.Evaluator = primaryResponse.Provider + "+" + response.Provider
	result.AgentTrace = combinedAnswerEvaluationTrace(primaryResponse, primaryPrompt, response, prompt)
	evaluator.Logger.Debugf("answer verifier: completed provider=%s model=%s response=%s request=%s satisfactory=%t input_tokens=%d output_tokens=%d",
		response.Provider, response.Model, response.ID, response.RequestID, result.Satisfactory,
		response.Usage.InputTokens, response.Usage.OutputTokens)
	return result, nil
}

func combineVerifiedAnswerEvaluation(primary, verification AnswerEvaluation) AnswerEvaluation {
	if !verification.Satisfactory {
		return verification
	}
	verifiedCriteria := make(map[string]CriterionJudgment, len(verification.Criteria))
	for _, criterion := range verification.Criteria {
		verifiedCriteria[criterion.Criterion] = criterion
	}
	for index := range primary.Criteria {
		verified, ok := verifiedCriteria[primary.Criteria[index].Criterion]
		if !ok {
			primary.Satisfactory = false
			primary.Abstained = true
			continue
		}
		if verified.Score < primary.Criteria[index].Score {
			primary.Criteria[index].Score = verified.Score
		}
		if verified.Confidence < primary.Criteria[index].Confidence {
			primary.Criteria[index].Confidence = verified.Confidence
		}
		primary.Criteria[index].Ambiguous = primary.Criteria[index].Ambiguous || verified.Ambiguous
	}
	if verification.Confidence < primary.Confidence {
		primary.Confidence = verification.Confidence
	}
	primary.Ambiguous = primary.Ambiguous || verification.Ambiguous
	primary.Abstained = primary.Abstained || verification.Abstained
	primary.Satisfactory = primary.Satisfactory && verification.Satisfactory && !primary.Ambiguous && !primary.Abstained
	return primary
}

func combinedAnswerEvaluationTrace(primary LLMResponse, primaryPrompt string, verification LLMResponse, verificationPrompt string) AgentTrace {
	trace := llmAgentTrace(primary, primaryPrompt)
	trace.Provider = primary.Provider + "+" + verification.Provider
	trace.Prompt = "PRIMARY JUDGMENT\n" + primaryPrompt + "\n\nVERIFICATION JUDGMENT\n" + verificationPrompt
	trace.Raw = "PRIMARY JUDGMENT\n" + primary.Text + "\n\nVERIFICATION JUDGMENT\n" + verification.Text
	if verification.ID != "" {
		trace.ThreadID += "," + verification.ID
	}
	if verification.RequestID != "" {
		trace.TurnID += "," + verification.RequestID
	}
	return trace
}

// LLMTutor adapts an LLMBackend to both contextual and general tutor turns,
// including the application-side inspect_learning_context function loop.
type LLMTutor struct {
	Backend               LLMBackend
	Model                 string
	Effort                string
	ReadingFeedbackEffort string
	Logger                Logger
}

func (tutor LLMTutor) AskTutor(ctx context.Context, request TutorRequest) (TutorAnswer, error) {
	if tutor.Backend == nil {
		return TutorAnswer{}, errors.New("tutor LLM backend is not configured")
	}
	prompt, err := BuildTutorPrompt(request)
	if err != nil {
		return TutorAnswer{}, err
	}
	model := strings.TrimSpace(tutor.Model)
	if model == "" {
		model = DefaultTutorModel
	}
	effort := normalizedLLMEffort(tutor.Effort)
	if effort == "" {
		effort = DefaultTutorEffort
	}
	readingFeedback := request.Reading != nil && request.Question.RequestKind == "feedback"
	if readingFeedback {
		effort = normalizedLLMEffort(tutor.ReadingFeedbackEffort)
		if effort == "" {
			effort = DefaultReadingFeedbackEffort
		}
	}
	llmRequest := LLMRequest{
		Model: model, Effort: effort, Prompt: prompt,
		SafetyIdentifier: llmSafetyIdentifier(request.Learner.LearnerID),
		Metadata:         map[string]string{"component": "tutor"},
	}
	if !readingFeedback {
		llmRequest.Tools = []LLMTool{tutorContextDynamicTool(request)}
	}
	if len(request.Courses) > 0 {
		llmRequest.OutputSchemaName = "general_tutor_answer"
		llmRequest.OutputSchema = generalTutorOutputSchema(request)
	}
	tutor.Logger.Debugf("tutor: starting provider=%s model=%s effort=%s prompt_bytes=%d",
		tutor.Backend.Provider(), model, effort, len(prompt))
	started := time.Now()
	response, err := tutor.Backend.Generate(ctx, llmRequest)
	if err != nil {
		return TutorAnswer{}, fmt.Errorf("ask tutor with %s after %s: %w", tutor.Backend.Provider(), time.Since(started), err)
	}
	answer := strings.TrimSpace(response.Text)
	var goalDecision *TutorGoalDecision
	if len(request.Courses) > 0 {
		var structured struct {
			Answer       string            `json:"answer"`
			GoalDecision TutorGoalDecision `json:"goal_decision"`
		}
		if err := parseStructuredJSON(response.Text, &structured); err != nil {
			return TutorAnswer{}, fmt.Errorf("parse general tutor response: %w", err)
		}
		answer = strings.TrimSpace(structured.Answer)
		goalDecision = &structured.GoalDecision
	}
	if answer == "" {
		return TutorAnswer{}, errors.New("tutor returned empty answer")
	}
	response = completeLLMResponse(tutor.Backend, response)
	tutor.Logger.Debugf("tutor: completed provider=%s model=%s response=%s request=%s duration=%s input_tokens=%d output_tokens=%d",
		response.Provider, response.Model, response.ID, response.RequestID,
		time.Since(started), response.Usage.InputTokens, response.Usage.OutputTokens)
	return TutorAnswer{
		Answer: answer, Tutor: response.Provider, GoalDecision: goalDecision,
		AgentTrace: llmAgentTrace(response, prompt),
	}, nil
}

func completeLLMResponse(backend LLMBackend, response LLMResponse) LLMResponse {
	if strings.TrimSpace(response.Provider) == "" {
		response.Provider = backend.Provider()
	}
	return response
}

func llmSafetyIdentifier(learnerID ID) string {
	if learnerID == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(learnerID))
	return "aris_study_" + hex.EncodeToString(digest[:16])
}

// Kept behind a helper so adapter timestamps remain consistent within one
// result while tests can continue to compare ordinary UTC values.
func timeNowUTC() time.Time {
	return time.Now().UTC()
}
