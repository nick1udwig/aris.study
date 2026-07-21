package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
)

// LLMFreshItemAgent provides provider-neutral fresh-item authoring and review.
// The author receives an immutable skill workspace; the independent reviewer
// deliberately does not.
type LLMFreshItemAgent struct {
	Backend      LLMBackend
	Model        string
	ReviewModel  string
	Effort       string
	ReviewEffort string
	CWD          string
	Logger       Logger
}

func (agent LLMFreshItemAgent) DraftFreshItems(ctx context.Context, request FreshItemDraftRequest) (FreshItemDraftResponse, error) {
	if agent.Backend == nil {
		return FreshItemDraftResponse{}, errors.New("fresh-item LLM backend is not configured")
	}
	materialized, workspace, cleanup, err := materializeGenerationSkill(request.Skill)
	if err != nil {
		return FreshItemDraftResponse{}, fmt.Errorf("materialize generation skill: %w", err)
	}
	defer cleanup()
	contextFiles := generationSkillContextFiles(request.Skill.Files)
	for index := range contextFiles {
		contextFiles[index].Path = path.Join("skills", materialized.Name, contextFiles[index].Path)
	}
	request.Skill = materialized
	// This path is valid relative to the materialized Codex workspace and is a
	// stable label for remote providers; never serialize the host temp path.
	request.Skill.Path = path.Join("skills", materialized.Name, "SKILL.md")
	prompt, err := BuildFreshItemDraftPrompt(request)
	if err != nil {
		return FreshItemDraftResponse{}, err
	}
	model := strings.TrimSpace(request.Model)
	if model == "" {
		model = strings.TrimSpace(agent.Model)
	}
	if model == "" {
		model = DefaultFreshItemModel
	}
	effort := normalizedLLMEffort(request.Effort)
	if effort == "" {
		effort = normalizedLLMEffort(agent.Effort)
	}
	if effort == "" {
		effort = DefaultFreshItemEffort
	}
	response, err := agent.run(ctx, model, effort, prompt, "fresh_item_draft", freshItemDraftOutputSchema(request), &LLMWorkspace{
		Directory: workspace, Files: contextFiles,
	})
	if err != nil {
		return FreshItemDraftResponse{}, err
	}
	var decoded struct {
		Items []GeneratedItemDraft `json:"items"`
	}
	if err := parseStructuredJSON(response.Text, &decoded); err != nil {
		return FreshItemDraftResponse{}, err
	}
	if len(decoded.Items) == 0 {
		return FreshItemDraftResponse{}, errors.New("fresh-item agent returned no drafts")
	}
	return FreshItemDraftResponse{Items: decoded.Items, Trace: llmAgentTrace(response, prompt)}, nil
}

func (agent LLMFreshItemAgent) ReviewFreshItem(ctx context.Context, request FreshItemReviewRequest) (FreshItemReviewResponse, error) {
	if agent.Backend == nil {
		return FreshItemReviewResponse{}, errors.New("fresh-item review LLM backend is not configured")
	}
	prompt, err := BuildFreshItemReviewPrompt(request)
	if err != nil {
		return FreshItemReviewResponse{}, err
	}
	model := strings.TrimSpace(request.Model)
	if model == "" {
		model = strings.TrimSpace(agent.ReviewModel)
	}
	if model == "" {
		model = strings.TrimSpace(agent.Model)
	}
	if model == "" {
		model = DefaultFreshItemModel
	}
	effort := normalizedLLMEffort(request.Effort)
	if effort == "" {
		effort = normalizedLLMEffort(agent.ReviewEffort)
	}
	if effort == "" {
		effort = normalizedLLMEffort(agent.Effort)
	}
	if effort == "" {
		effort = DefaultFreshItemEffort
	}
	workspace := (*LLMWorkspace)(nil)
	if strings.TrimSpace(agent.CWD) != "" {
		workspace = &LLMWorkspace{Directory: agent.CWD}
	}
	response, err := agent.run(ctx, model, effort, prompt, "fresh_item_review", freshItemReviewOutputSchema(request.Capability.Criteria), workspace)
	if err != nil {
		return FreshItemReviewResponse{}, err
	}
	var review GeneratedItemReview
	if err := parseStructuredJSON(response.Text, &review); err != nil {
		return FreshItemReviewResponse{}, err
	}
	return FreshItemReviewResponse{Review: review, Trace: llmAgentTrace(response, prompt)}, nil
}

func (agent LLMFreshItemAgent) run(ctx context.Context, model, effort, prompt, schemaName string, schema any, workspace *LLMWorkspace) (LLMResponse, error) {
	agent.Logger.Debugf("fresh-item agent starting provider=%s model=%s effort=%s prompt_bytes=%d",
		agent.Backend.Provider(), model, effort, len(prompt))
	response, err := agent.Backend.Generate(ctx, LLMRequest{
		Model: model, Effort: effort, Prompt: prompt,
		OutputSchemaName: schemaName, OutputSchema: schema, Workspace: workspace,
		Metadata: map[string]string{"component": schemaName},
	})
	if err != nil {
		return LLMResponse{}, fmt.Errorf("run fresh-item %s with %s: %w", schemaName, agent.Backend.Provider(), err)
	}
	response = completeLLMResponse(agent.Backend, response)
	agent.Logger.Debugf("fresh-item agent completed provider=%s model=%s response=%s request=%s output_bytes=%d",
		response.Provider, response.Model, response.ID, response.RequestID, len(response.Text))
	return response, nil
}

// LLMProblemScaffolder uses the same provider boundary for the answer-safe,
// bounded support mode attached to an already visible problem.
type LLMProblemScaffolder struct {
	Backend LLMBackend
	Model   string
	Effort  string
	CWD     string
	Logger  Logger
}

func (agent LLMProblemScaffolder) GenerateProblemScaffold(ctx context.Context, request ProblemScaffoldAgentRequest) (ProblemScaffoldResponse, error) {
	if agent.Backend == nil {
		return ProblemScaffoldResponse{}, errors.New("problem scaffolder LLM backend is not configured")
	}
	prompt, err := BuildProblemScaffoldPrompt(request)
	if err != nil {
		return ProblemScaffoldResponse{}, err
	}
	model := strings.TrimSpace(agent.Model)
	if model == "" {
		model = DefaultFreshItemModel
	}
	effort := normalizedLLMEffort(agent.Effort)
	if effort == "" {
		effort = DefaultFreshItemEffort
	}
	var workspace *LLMWorkspace
	if strings.TrimSpace(agent.CWD) != "" {
		workspace = &LLMWorkspace{Directory: agent.CWD}
	}
	response, err := agent.Backend.Generate(ctx, LLMRequest{
		Model: model, Effort: effort, Prompt: prompt,
		OutputSchemaName: "problem_scaffold", OutputSchema: problemScaffoldOutputSchema(), Workspace: workspace,
		Metadata: map[string]string{"component": "problem_scaffolder"},
	})
	if err != nil {
		return ProblemScaffoldResponse{}, fmt.Errorf("generate problem scaffold with %s: %w", agent.Backend.Provider(), err)
	}
	response = completeLLMResponse(agent.Backend, response)
	var decoded struct {
		Scaffold string `json:"scaffold"`
	}
	if err := parseStructuredJSON(response.Text, &decoded); err != nil {
		return ProblemScaffoldResponse{}, err
	}
	scaffold := strings.TrimSpace(decoded.Scaffold)
	if scaffold == "" {
		return ProblemScaffoldResponse{}, errors.New("problem scaffolder returned no guidance")
	}
	if len([]rune(scaffold)) > maxProblemScaffoldRunes {
		return ProblemScaffoldResponse{}, fmt.Errorf("problem scaffold exceeds %d characters", maxProblemScaffoldRunes)
	}
	return ProblemScaffoldResponse{Scaffold: scaffold, AgentTrace: llmAgentTrace(response, prompt)}, nil
}

type LLMStudioGuide struct {
	Backend LLMBackend
	Model   string
	Effort  string
	CWD     string
	Logger  Logger
}

func (guide LLMStudioGuide) Guide(ctx context.Context, request StudioGuideRequest) (StudioGuideResponse, error) {
	if guide.Backend == nil {
		return StudioGuideResponse{}, errors.New("studio guide LLM backend is not configured")
	}
	data, err := json.MarshalIndent(request, "", "  ")
	if err != nil {
		return StudioGuideResponse{}, err
	}
	prompt := `You are the bounded Studio ` + request.Mode + ` inside aris.study.
Your job is to increase the learner's thinking, not replace it. Inspect the
artifact against the structured rubric and allowed source packet. Return one
to three Socratic questions, at most three observations, and exactly one small
next move. Never write replacement prose, a model answer, a completed argument,
or a direct solution. Set direct_answer=true if your own output violates that
boundary so the product can reject it. The critic may name rubric gaps but must
still leave the repair to the learner.

Context:
` + string(data)
	response, err := guide.Backend.Generate(ctx, LLMRequest{
		Model: defaultString(guide.Model, DefaultTutorModel), Effort: defaultString(normalizedLLMEffort(guide.Effort), DefaultTutorEffort),
		Prompt: prompt, OutputSchemaName: "studio_guidance", OutputSchema: studioGuideOutputSchema(),
		Workspace: optionalLLMDirectory(guide.CWD), Metadata: map[string]string{"component": "studio_guide"},
	})
	if err != nil {
		return StudioGuideResponse{}, fmt.Errorf("run studio guide with %s: %w", guide.Backend.Provider(), err)
	}
	var result StudioGuideResponse
	if err := parseStructuredJSON(response.Text, &result); err != nil {
		return StudioGuideResponse{}, err
	}
	result.PolicyVersion = studioGuidePolicyVersion
	return result, nil
}

type LLMActivityAssessor struct {
	Backend LLMBackend
	Model   string
	Effort  string
	CWD     string
	Logger  Logger
}

func (assessor LLMActivityAssessor) Assess(ctx context.Context, request BlindAssessmentRequest) (AssessmentResult, error) {
	if assessor.Backend == nil {
		return AssessmentResult{}, errors.New("activity assessor LLM backend is not configured")
	}
	data, err := json.MarshalIndent(request, "", "  ")
	if err != nil {
		return AssessmentResult{}, err
	}
	prompt := `You are a blind assessor inside aris.study. Judge only the artifact,
the immutable source packet, and the structured rubric below. You have no learner
identity, coaching transcript, prior score, or mastery estimate; do not infer
them. Score every rubric criterion separately. Cite only supplied source segment
IDs and exact stable locators. Abstain when the packet or artifact is insufficient.
Use ambiguous=true when defensible readings would materially change the score.
Do not reward polish unless the rubric asks for it.

Assessment material:
` + string(data)
	response, err := assessor.Backend.Generate(ctx, LLMRequest{
		Model: defaultString(assessor.Model, DefaultTutorModel), Effort: defaultString(normalizedLLMEffort(assessor.Effort), DefaultTutorEffort),
		Prompt: prompt, OutputSchemaName: "blind_assessment", OutputSchema: assessmentOutputSchema(request.Rubric),
		Workspace: optionalLLMDirectory(assessor.CWD), Metadata: map[string]string{"component": "activity_assessor"},
	})
	if err != nil {
		return AssessmentResult{}, fmt.Errorf("run activity assessor with %s: %w", assessor.Backend.Provider(), err)
	}
	response = completeLLMResponse(assessor.Backend, response)
	var result AssessmentResult
	if err := parseStructuredJSON(response.Text, &result); err != nil {
		return AssessmentResult{}, err
	}
	result.Assessor = response.Provider + "-blind-assessor"
	if response.Provider == LLMProviderCodexAppServer {
		result.Assessor = "codex-blind-assessor"
	}
	result.PolicyVersion = blindAssessmentPolicyVersion
	return result, nil
}

func optionalLLMDirectory(directory string) *LLMWorkspace {
	if strings.TrimSpace(directory) == "" {
		return nil
	}
	return &LLMWorkspace{Directory: directory}
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}
