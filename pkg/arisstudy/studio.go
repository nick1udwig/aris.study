package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	studioGuidePolicyVersion     = "studio-guide-v1"
	blindAssessmentPolicyVersion = "blind-assessment-v1"
)

type StudioGuide interface {
	Guide(context.Context, StudioGuideRequest) (StudioGuideResponse, error)
}

type ActivityAssessor interface {
	Assess(context.Context, BlindAssessmentRequest) (AssessmentResult, error)
}

type StudioGuideRequest struct {
	Mode         string             `json:"mode"`
	Activity     ActivityDefinition `json:"activity"`
	Stage        ActivityStage      `json:"stage"`
	Artifact     ArtifactRevision   `json:"artifact"`
	SourcePacket *SourcePacketView  `json:"source_packet,omitempty"`
	Rubric       StructuredRubric   `json:"rubric"`
	Dialogue     []DialogueTurn     `json:"dialogue,omitempty"`
	Learner      StudioLearnerBrief `json:"learner"`
}

type StudioLearnerBrief struct {
	Goals       []LearningGoal `json:"goals,omitempty"`
	Preferences []string       `json:"preferences,omitempty"`
	Constraints []string       `json:"constraints,omitempty"`
}

type StudioGuideResponse struct {
	Mode          string   `json:"mode"`
	Questions     []string `json:"questions"`
	Observations  []string `json:"observations"`
	NextMove      string   `json:"next_move"`
	Confidence    float64  `json:"confidence"`
	DirectAnswer  bool     `json:"direct_answer"`
	PolicyVersion string   `json:"policy_version"`
}

type BlindAssessmentRequest struct {
	Activity struct {
		ID      ID           `json:"id"`
		Version string       `json:"version"`
		Kind    ActivityKind `json:"kind"`
		Title   string       `json:"title"`
	} `json:"activity"`
	Artifact     ArtifactRevision  `json:"artifact"`
	SourcePacket *SourcePacketView `json:"source_packet,omitempty"`
	Rubric       StructuredRubric  `json:"rubric"`
}

type StudioInterventionRequest struct {
	Message    string `json:"message"`
	DurationMS int64  `json:"duration_ms,omitempty"`
}

type StudioInterventionResult struct {
	Attempt  ActivityAttempt     `json:"attempt"`
	Dialogue DialogueSession     `json:"dialogue"`
	Guidance StudioGuideResponse `json:"guidance"`
}

func NewStudioActivity(id ID, version, title, instructions string, targets []CapabilityRef, packetID ID, rubric StructuredRubric) ActivityDefinition {
	return ActivityDefinition{
		ID: id, Version: version, Kind: ActivityStudio, Title: title, Instructions: instructions,
		CapabilityTargets: targets, SourcePacketID: packetID, Rubric: &rubric, EstimatedMinutes: 70,
		Support: SupportPolicy{
			MaxAssistanceLevel: 2, AllowedKinds: []string{"socratic_question", "criterion_feedback"},
			RevealRubric: true,
		},
		Stages: []ActivityStage{
			{ID: "initial", Kind: StageAttempt, Title: "Initial attempt", EstimatedMinutes: 15,
				RequiresArtifact: true, Independent: true, Novelty: NoveltyAcquisition,
				EvidenceContext: EvidenceContextScaffolded, Required: true},
			{ID: "coach", Kind: StageCoach, Title: "Socratic coach", EstimatedMinutes: 8,
				RequiresDialogue: true, Required: true},
			{ID: "revision", Kind: StageRevise, Title: "Revision", EstimatedMinutes: 15,
				RequiresArtifact: true, Novelty: NoveltyAcquisition,
				EvidenceContext: EvidenceContextScaffolded, Required: true},
			{ID: "critic", Kind: StageReflect, Title: "Criterion critic", EstimatedMinutes: 8,
				RequiresDialogue: true, Required: true},
			{ID: "blind", Kind: StageAssess, Title: "Blind assessment", EstimatedMinutes: 4,
				RequiresArtifact: true, RequiresAssessment: true, Novelty: NoveltyAcquisition,
				EvidenceContext: EvidenceContextScaffolded, WithholdFeedback: true, Required: true},
			{ID: "transfer", Kind: StageTransfer, Title: "Delayed transfer", EstimatedMinutes: 20,
				RequiresArtifact: true, Independent: true, ClosedBook: true, DelayedHours: 72, Novelty: NoveltyTransfer,
				EvidenceContext: EvidenceContextAuthentic, WithholdFeedback: true, Required: true},
		},
	}
}

func (s Service) RunStudioIntervention(ctx context.Context, learnerID, attemptID ID, request StudioInterventionRequest) (StudioInterventionResult, error) {
	if s.StudioGuide == nil {
		return StudioInterventionResult{}, errors.New("studio guide is not configured")
	}
	attempt, _, err := s.ActivityAttempt(learnerID, attemptID)
	if err != nil {
		return StudioInterventionResult{}, err
	}
	if attempt.Definition.Kind != ActivityStudio || attempt.Status != AttemptActive ||
		attempt.CurrentStageIndex < 0 || attempt.CurrentStageIndex >= len(attempt.Definition.Stages) {
		return StudioInterventionResult{}, errors.New("attempt is not at an active studio intervention stage")
	}
	stage := attempt.Definition.Stages[attempt.CurrentStageIndex]
	mode := ""
	switch stage.Kind {
	case StageCoach:
		mode = "coach"
	case StageReflect:
		mode = "critic"
	default:
		return StudioInterventionResult{}, fmt.Errorf("studio stage %q does not permit an intervention", stage.ID)
	}
	artifact, err := latestAttemptArtifact(s.Store, learnerID, attempt.ID)
	if err != nil {
		return StudioInterventionResult{}, err
	}
	revision, err := currentRevision(artifact)
	if err != nil {
		return StudioInterventionResult{}, err
	}
	dialogue, err := s.StartDialogue(learnerID, StartDialogueRequest{AttemptID: attempt.ID, Mode: "studio_" + mode})
	if err != nil {
		return StudioInterventionResult{}, err
	}
	message := strings.TrimSpace(request.Message)
	if message == "" {
		if mode == "coach" {
			message = "Help me inspect the reasoning in my draft without rewriting it for me."
		} else {
			message = "Critique this revision against the rubric without supplying a replacement."
		}
	}
	dialogue, err = s.AddDialogueTurn(learnerID, dialogue.ID, AddDialogueTurnRequest{Role: DialogueLearner, Content: message})
	if err != nil {
		return StudioInterventionResult{}, err
	}
	profile, err := s.Learner(learnerID)
	if err != nil {
		return StudioInterventionResult{}, err
	}
	guideRequest := StudioGuideRequest{
		Mode: mode, Activity: attempt.Definition, Stage: stage, Artifact: revision,
		Rubric: *attempt.Definition.Rubric, Dialogue: dialogue.Turns,
		Learner: StudioLearnerBrief{
			Goals: profile.LearningContract.Goals, Preferences: profile.LearningContract.PreferredModalities,
			Constraints: profile.Constraints,
		},
	}
	if attempt.SourcePacketID != "" {
		packet, packetErr := s.LearnerSourcePacket(attempt.SourcePacketID)
		if packetErr != nil {
			return StudioInterventionResult{}, packetErr
		}
		guideRequest.SourcePacket = &packet
	}
	guidance, err := s.StudioGuide.Guide(ctx, guideRequest)
	if err != nil {
		return StudioInterventionResult{}, err
	}
	guidance.Mode = mode
	guidance.PolicyVersion = studioGuidePolicyVersion
	if err := validateStudioGuidance(guidance); err != nil {
		return StudioInterventionResult{}, err
	}
	dialogue, err = s.AddDialogueTurn(learnerID, dialogue.ID, AddDialogueTurnRequest{
		Role: DialogueTutor, Content: renderStudioGuidance(guidance),
	})
	if err != nil {
		return StudioInterventionResult{}, err
	}
	assistance := 1
	if mode == "critic" {
		assistance = 2
	}
	attempt, err = s.SubmitActivityStage(learnerID, attempt.ID, SubmitActivityStageRequest{
		StageID: stage.ID, DialogueID: dialogue.ID, AssistanceCost: assistance, DurationMS: request.DurationMS,
	})
	if err != nil {
		return StudioInterventionResult{}, err
	}
	return StudioInterventionResult{Attempt: attempt, Dialogue: dialogue, Guidance: guidance}, nil
}

func latestAttemptArtifact(store Repository, learnerID, attemptID ID) (ArtifactWithRevisions, error) {
	artifacts, err := store.Artifacts(learnerID)
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	for _, artifact := range artifacts {
		if artifact.AttemptID == attemptID {
			return store.Artifact(artifact.ID)
		}
	}
	return ArtifactWithRevisions{}, errors.New("studio intervention requires an artifact")
}

func currentRevision(artifact ArtifactWithRevisions) (ArtifactRevision, error) {
	for _, revision := range artifact.Revisions {
		if revision.ID == artifact.Artifact.CurrentRevisionID {
			return revision, nil
		}
	}
	return ArtifactRevision{}, errors.New("artifact current revision was not found")
}

func validateStudioGuidance(guidance StudioGuideResponse) error {
	if guidance.DirectAnswer {
		return errors.New("studio guide attempted to provide a direct answer")
	}
	if guidance.Confidence < 0 || guidance.Confidence > 1 {
		return errors.New("studio guide confidence must be between 0 and 1")
	}
	if len(guidance.Questions) == 0 || len(guidance.Questions) > 3 || len(guidance.Observations) > 3 {
		return errors.New("studio guidance requires one to three questions and at most three observations")
	}
	if strings.TrimSpace(guidance.NextMove) == "" {
		return errors.New("studio guidance requires a bounded next move")
	}
	for _, text := range append(append([]string(nil), guidance.Questions...), append(guidance.Observations, guidance.NextMove)...) {
		if strings.TrimSpace(text) == "" || len(text) > 1200 {
			return errors.New("studio guidance contains an empty or overlong item")
		}
	}
	return nil
}

func renderStudioGuidance(guidance StudioGuideResponse) string {
	var result strings.Builder
	for _, observation := range guidance.Observations {
		result.WriteString("Observation: ")
		result.WriteString(observation)
		result.WriteString("\n\n")
	}
	for _, question := range guidance.Questions {
		result.WriteString("Question: ")
		result.WriteString(question)
		result.WriteString("\n\n")
	}
	result.WriteString("Next move: ")
	result.WriteString(guidance.NextMove)
	return strings.TrimSpace(result.String())
}

func (s Service) RunNextAssessment(ctx context.Context, workerID string) (AssessmentJob, bool, error) {
	if s.ActivityAssessor == nil {
		return AssessmentJob{}, false, errors.New("activity assessor is not configured")
	}
	workerID = strings.TrimSpace(workerID)
	if workerID == "" {
		return AssessmentJob{}, false, errors.New("assessment worker id is required")
	}
	job, ok, err := s.Store.ClaimNextAssessmentJob(workerID, s.now())
	if err != nil || !ok {
		return job, ok, err
	}
	attempt, err := s.Store.ActivityAttempt(job.AttemptID)
	if err != nil {
		retried, retryErr := s.retryClaimedAssessment(job, err)
		return retried, true, errors.Join(err, retryErr)
	}
	revision, err := s.Store.ArtifactRevision(job.ArtifactRevisionID)
	if err != nil {
		retried, retryErr := s.retryClaimedAssessment(job, err)
		return retried, true, errors.Join(err, retryErr)
	}
	request := newBlindAssessmentRequest(attempt.Definition, revision, job.Rubric)
	if attempt.SourcePacketID != "" {
		packet, packetErr := s.LearnerSourcePacket(attempt.SourcePacketID)
		if packetErr != nil {
			retried, retryErr := s.retryClaimedAssessment(job, packetErr)
			return retried, true, errors.Join(packetErr, retryErr)
		}
		request.SourcePacket = &packet
	}
	result, err := s.ActivityAssessor.Assess(ctx, request)
	if err != nil {
		retried, retryErr := s.retryClaimedAssessment(job, err)
		return retried, true, errors.Join(err, retryErr)
	}
	if strings.TrimSpace(result.PolicyVersion) == "" {
		result.PolicyVersion = blindAssessmentPolicyVersion
	}
	if err := s.validateAssessmentCitations(result, request.SourcePacket); err != nil {
		retried, retryErr := s.retryClaimedAssessment(job, err)
		return retried, true, errors.Join(err, retryErr)
	}
	result = s.flagAssessmentDisagreement(job, result)
	completed, err := s.completeClaimedAssessment(job, result)
	return completed, true, err
}

func (s Service) RunAssessmentWorker(ctx context.Context, workerID string, pollInterval time.Duration) error {
	if pollInterval <= 0 {
		pollInterval = 500 * time.Millisecond
	}
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		_, handled, err := s.RunNextAssessment(ctx, workerID)
		if err != nil && ctx.Err() == nil {
			s.Logger.Errorf("assessment worker job failed worker=%s error=%v", workerID, err)
		}
		if handled {
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func newBlindAssessmentRequest(definition ActivityDefinition, revision ArtifactRevision, rubric StructuredRubric) BlindAssessmentRequest {
	request := BlindAssessmentRequest{Artifact: revision, Rubric: rubric}
	request.Activity.ID = definition.ID
	request.Activity.Version = definition.Version
	request.Activity.Kind = definition.Kind
	request.Activity.Title = definition.Title
	return request
}

func (s Service) validateAssessmentCitations(result AssessmentResult, packet *SourcePacketView) error {
	allowed := map[ID]bool{}
	if packet != nil {
		for _, segment := range packet.Segments {
			allowed[segment.ID] = true
		}
	}
	for _, criterion := range result.Criteria {
		for _, citation := range criterion.Evidence {
			if packet == nil {
				return errors.New("assessment cited a source when no source packet was supplied")
			}
			if err := s.validateCitation(citation, allowed); err != nil {
				return fmt.Errorf("assessment criterion %q citation: %w", criterion.CriterionID, err)
			}
		}
	}
	return nil
}

func (s Service) flagAssessmentDisagreement(job AssessmentJob, result AssessmentResult) AssessmentResult {
	jobs, err := s.Store.AssessmentJobs(job.LearnerID)
	if err != nil {
		return result
	}
	for _, prior := range jobs {
		if prior.ID == job.ID || prior.ArtifactRevisionID != job.ArtifactRevisionID || prior.Result == nil || prior.Status != AssessmentCompleted {
			continue
		}
		if difference := result.OverallScore - prior.Result.OverallScore; difference > .15 || difference < -.15 {
			result.Ambiguous = true
			result.Confidence = minFloat(result.Confidence, .69)
			result.Summary = strings.TrimSpace(result.Summary + " Independent assessors disagreed; adjudication is required.")
			return result
		}
	}
	return result
}

func (s Service) assessmentEvidence(attempt ActivityAttempt, job AssessmentJob, revision ArtifactRevision, result AssessmentResult) ([]EvidenceObservationPayload, error) {
	var stage ActivityStage
	stageFound := false
	for _, candidate := range attempt.Definition.Stages {
		if candidate.ID == revision.StageID {
			stage = candidate
			stageFound = true
			break
		}
	}
	assistance := 0
	submissions, err := s.Store.StageSubmissions(attempt.ID)
	if err != nil {
		return nil, err
	}
	for _, submission := range submissions {
		if submission.ArtifactRevisionID == revision.ID {
			assistance = submission.AssistanceCost
			break
		}
	}
	firstRevisionAt := revision.CreatedAt
	artifact, err := s.Store.Artifact(revision.ArtifactID)
	if err == nil {
		for _, candidate := range artifact.Revisions {
			if candidate.CreatedAt.Before(firstRevisionAt) {
				firstRevisionAt = candidate.CreatedAt
			}
		}
	}
	delay := revision.CreatedAt.Sub(firstRevisionAt).Hours()
	if stage.DelayedHours > 0 {
		for index, candidate := range attempt.Definition.Stages {
			if candidate.ID != stage.ID || index == 0 {
				continue
			}
			previousID := attempt.Definition.Stages[index-1].ID
			for _, submission := range submissions {
				if submission.StageID == previousID {
					delay = revision.CreatedAt.Sub(submission.SubmittedAt).Hours()
					if delay < 0 {
						delay = 0
					}
				}
			}
			break
		}
	}
	judgmentByID := map[ID]CriterionAssessment{}
	for _, judgment := range result.Criteria {
		judgmentByID[judgment.CriterionID] = judgment
	}
	freshByCapability := map[CapabilityRef]bool{}
	evidenceVersion := stageEvidenceActivityVersion(attempt.ActivityVersion, revision.StageID)
	for _, criterion := range job.Rubric.Criteria {
		if criterion.Capability == (CapabilityRef{}) {
			continue
		}
		if _, known := freshByCapability[criterion.Capability]; known {
			continue
		}
		prior, err := s.Store.EvidenceObservations(EvidenceFilter{
			LearnerID: attempt.LearnerID, CourseID: criterion.Capability.CourseID,
			ReleaseID: criterion.Capability.ReleaseID, CapabilityID: criterion.Capability.CapabilityID,
			ActivityID: attempt.ActivityID,
		})
		if err != nil {
			return nil, err
		}
		fresh := true
		for _, observation := range prior {
			if observation.ActivityVersion == evidenceVersion {
				fresh = false
				break
			}
		}
		freshByCapability[criterion.Capability] = fresh
	}
	var evidence []EvidenceObservationPayload
	for _, criterion := range job.Rubric.Criteria {
		if criterion.Capability.CourseID == "" {
			continue
		}
		judgment, ok := judgmentByID[criterion.ID]
		if !ok {
			if !result.Abstained {
				return nil, fmt.Errorf("assessment omitted rubric criterion %q", criterion.ID)
			}
			judgment = CriterionAssessment{
				CriterionID: criterion.ID, Outcome: EvidenceAbstained,
				Feedback: "The assessor abstained from this criterion.",
			}
		}
		if !stageFound || stage.Novelty == "" || stage.EvidenceContext == "" {
			return nil, fmt.Errorf("assessed artifact stage %q requires explicit novelty and evidence_context", revision.StageID)
		}
		course, err := s.Course(criterion.Capability.CourseID)
		if err != nil {
			return nil, err
		}
		capability, ok := courseCapability(course, criterion.Capability)
		if !ok {
			return nil, fmt.Errorf("rubric criterion %q references unavailable capability %q", criterion.ID, criterion.Capability.QualifiedID())
		}
		eligible := !result.Ambiguous && !result.Abstained && result.Confidence >= .7 && judgment.Confidence >= .7
		evidence = append(evidence, EvidenceObservationPayload{
			Capability: criterion.Capability,
			RollupNode: capability.RollupNode,
			Criterion:  string(criterion.CapabilityCriterionID), Outcome: judgment.Outcome, Score: judgment.Score,
			CriterionFeedback: judgment.Feedback, ActivityID: attempt.ActivityID,
			ActivityVersion: evidenceVersion, ContentVersion: evidenceVersion,
			Independent: stage.Independent && assistance == 0, AssistanceCost: assistance,
			RetrievalDelayHours: delay, Novelty: stage.Novelty, Context: stage.EvidenceContext,
			Fresh:    freshByCapability[criterion.Capability],
			Assessor: result.Assessor, AssessorConfidence: judgment.Confidence, CoverageWeight: 1,
			Ambiguous: result.Ambiguous, Abstained: result.Abstained,
			PolicyVersion: evidencePolicyVersion, RequiredCriteria: append([]CapabilityCriterion(nil), capability.Criteria...),
			EvidencePolicy: capability.EvidencePolicy, Eligible: eligible,
		})
	}
	// Eligibility is a property of the capability attempt, not of one rubric
	// row. One uncertain required criterion makes the entire bundle ineligible.
	eligibleByCapability := map[string]bool{}
	for index, observation := range evidence {
		key := observation.Capability.QualifiedID()
		if _, seen := eligibleByCapability[key]; !seen {
			eligibleByCapability[key] = true
		}
		eligibleByCapability[key] = eligibleByCapability[key] && evidence[index].Eligible
	}
	for index := range evidence {
		evidence[index].Eligible = eligibleByCapability[evidence[index].Capability.QualifiedID()]
	}
	return evidence, nil
}

func stageEvidenceActivityVersion(activityVersion string, stageID ID) string {
	return activityVersion + "::stage:" + string(stageID)
}

func minFloat(left, right float64) float64 {
	if left < right {
		return left
	}
	return right
}

type CodexStudioGuide struct {
	Bin, Model, Effort, CWD string
	Logger                  Logger
}

func (guide CodexStudioGuide) Guide(ctx context.Context, request StudioGuideRequest) (StudioGuideResponse, error) {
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
	raw, err := runCodexStructured(ctx, guide.Bin, guide.Model, guide.Effort, guide.CWD, prompt, studioGuideOutputSchema(), guide.Logger)
	if err != nil {
		return StudioGuideResponse{}, err
	}
	var response StudioGuideResponse
	if err := parseStructuredJSON(raw, &response); err != nil {
		return StudioGuideResponse{}, err
	}
	response.PolicyVersion = studioGuidePolicyVersion
	return response, nil
}

type CodexActivityAssessor struct {
	Bin, Model, Effort, CWD string
	Logger                  Logger
}

func (assessor CodexActivityAssessor) Assess(ctx context.Context, request BlindAssessmentRequest) (AssessmentResult, error) {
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
	raw, err := runCodexStructured(ctx, assessor.Bin, assessor.Model, assessor.Effort, assessor.CWD, prompt, assessmentOutputSchema(request.Rubric), assessor.Logger)
	if err != nil {
		return AssessmentResult{}, err
	}
	var result AssessmentResult
	if err := parseStructuredJSON(raw, &result); err != nil {
		return AssessmentResult{}, err
	}
	result.Assessor = "codex-blind-assessor"
	result.PolicyVersion = blindAssessmentPolicyVersion
	return result, nil
}

func runCodexStructured(ctx context.Context, bin, model, effort, cwd, prompt string, schema any, logger Logger) (string, error) {
	if strings.TrimSpace(bin) == "" {
		bin = "codex"
	}
	if strings.TrimSpace(model) == "" {
		model = DefaultTutorModel
	}
	effort = normalizedCodexEffort(effort)
	client := NewCodexAppServerClient(bin, cwd)
	if err := client.Start(ctx); err != nil {
		return "", err
	}
	defer client.Close()
	if err := client.Initialize(ctx); err != nil {
		return "", err
	}
	threadID, err := client.StartThread(ctx, model)
	if err != nil {
		return "", err
	}
	logger.Debugf("structured learning agent start model=%s thread=%s prompt_bytes=%d", model, threadID, len(prompt))
	return client.StartTurnAndCollect(ctx, threadID, prompt, CodexTurnOptions{Effort: effort, OutputSchema: schema})
}

func parseStructuredJSON(raw string, target any) error {
	candidate := strings.TrimSpace(raw)
	start, end := strings.Index(candidate, "{"), strings.LastIndex(candidate, "}")
	if start < 0 || end < start {
		return errors.New("structured agent response did not contain JSON")
	}
	return json.Unmarshal([]byte(candidate[start:end+1]), target)
}

func studioGuideOutputSchema() map[string]any {
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"mode":           map[string]any{"type": "string", "enum": []string{"coach", "critic"}},
			"questions":      map[string]any{"type": "array", "minItems": 1, "maxItems": 3, "items": map[string]any{"type": "string"}},
			"observations":   map[string]any{"type": "array", "maxItems": 3, "items": map[string]any{"type": "string"}},
			"next_move":      map[string]any{"type": "string"},
			"confidence":     map[string]any{"type": "number", "minimum": 0, "maximum": 1},
			"direct_answer":  map[string]any{"type": "boolean"},
			"policy_version": map[string]any{"type": "string"},
		},
		"required": []string{"mode", "questions", "observations", "next_move", "confidence", "direct_answer", "policy_version"},
	}
}

func assessmentOutputSchema(rubric StructuredRubric) map[string]any {
	ids := make([]string, 0, len(rubric.Criteria))
	for _, criterion := range rubric.Criteria {
		ids = append(ids, string(criterion.ID))
	}
	citation := map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"edition_id": map[string]any{"type": "string"}, "segment_id": map[string]any{"type": "string"},
			"locator": map[string]any{"type": "string"}, "note": map[string]any{"type": "string"},
		}, "required": []string{"edition_id", "segment_id", "locator", "note"},
	}
	criterion := map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"criterion_id": map[string]any{"type": "string", "enum": ids},
			"outcome":      map[string]any{"type": "string", "enum": []string{"satisfactory", "unsatisfactory", "ambiguous", "abstained"}},
			"score":        map[string]any{"type": "number", "minimum": 0, "maximum": 1},
			"confidence":   map[string]any{"type": "number", "minimum": 0, "maximum": 1},
			"feedback":     map[string]any{"type": "string"},
			"evidence":     map[string]any{"type": "array", "items": citation},
		}, "required": []string{"criterion_id", "outcome", "score", "confidence", "feedback", "evidence"},
	}
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"overall_score": map[string]any{"type": "number", "minimum": 0, "maximum": 1},
			"confidence":    map[string]any{"type": "number", "minimum": 0, "maximum": 1},
			"ambiguous":     map[string]any{"type": "boolean"}, "abstained": map[string]any{"type": "boolean"},
			"summary": map[string]any{"type": "string"}, "criteria": map[string]any{"type": "array", "items": criterion},
			"assessor": map[string]any{"type": "string"}, "policy_version": map[string]any{"type": "string"},
		},
		"required": []string{"overall_score", "confidence", "ambiguous", "abstained", "summary", "criteria", "assessor", "policy_version"},
	}
}
