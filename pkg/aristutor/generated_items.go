package aristutor

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	GeneratedItemContractVersion = "generated-item-v2"
	DefaultFreshItemModel        = "gpt-5.6-sol"
	DefaultFreshItemEffort       = "xhigh"
)

type GeneratedItemPartition string

const (
	GeneratedPartitionAcquisition GeneratedItemPartition = "acquisition"
	GeneratedPartitionReview      GeneratedItemPartition = "review"
)

type GeneratedItemStatus string

const (
	GeneratedItemApproved GeneratedItemStatus = "approved"
	GeneratedItemRejected GeneratedItemStatus = "rejected"
)

// GenerationSkill is the exact authoring policy supplied to the item agent.
// SHA256 covers the skill's regular policy files, not just SKILL.md, so
// referenced instructions cannot change without changing item provenance.
type GenerationSkill struct {
	Name         string                `json:"name"`
	Path         string                `json:"path"`
	SHA256       string                `json:"sha256"`
	Instructions string                `json:"instructions"`
	Files        []GenerationSkillFile `json:"files,omitempty"`
}

// GenerationSkillFile is an exact, portable snapshot of one regular file in
// the selected skill tree. Runtime jobs persist this private payload so a
// restarted worker cannot silently author under a different policy revision.
type GenerationSkillFile struct {
	Path       string `json:"path"`
	Data       []byte `json:"data"`
	Executable bool   `json:"executable,omitempty"`
}

type GeneratedItemDraft struct {
	Prompt           string `json:"prompt"`
	Rubric           string `json:"rubric"`
	SampleAnswer     string `json:"sample_answer"`
	CriterionIDs     []ID   `json:"criterion_ids"`
	NoveltyRationale string `json:"novelty_rationale"`
}

type FreshItemDraftRequest struct {
	Course           Course                 `json:"course"`
	Node             LessonNode             `json:"node"`
	KnowledgePoint   KnowledgePoint         `json:"knowledge_point"`
	Capability       Capability             `json:"capability"`
	ExistingProblems []Problem              `json:"existing_problems"`
	Count            int                    `json:"count"`
	Partition        GeneratedItemPartition `json:"partition"`
	Skill            GenerationSkill        `json:"skill"`
	Model            string                 `json:"model"`
	Effort           string                 `json:"effort"`
}

type FreshItemDraftResponse struct {
	Items []GeneratedItemDraft `json:"items"`
	Trace AgentTrace           `json:"trace"`
}

type GeneratedCriterionCoverage struct {
	Criterion ID     `json:"criterion"`
	Covered   bool   `json:"covered"`
	Reason    string `json:"reason"`
}

type GeneratedNegativeAnswer struct {
	Answer         string `json:"answer"`
	FailedCriteria []ID   `json:"failed_criteria"`
	Reason         string `json:"reason"`
}

// GeneratedItemReview is a fresh, independent audit request. Its booleans are
// necessary but never sufficient: code recomputes structural novelty and runs
// the actual answer evaluator against positive and negative cases.
type GeneratedItemReview struct {
	Standalone           bool                         `json:"standalone"`
	Answerable           bool                         `json:"answerable"`
	Unambiguous          bool                         `json:"unambiguous"`
	RubricAligned        bool                         `json:"rubric_aligned"`
	SampleCorrect        bool                         `json:"sample_correct"`
	MateriallyDistinct   bool                         `json:"materially_distinct"`
	NoAnswerLeak         bool                         `json:"no_answer_leak"`
	Safe                 bool                         `json:"safe"`
	CriterionCoverage    []GeneratedCriterionCoverage `json:"criterion_coverage"`
	AlternateValidAnswer string                       `json:"alternate_valid_answer"`
	NegativeAnswers      []GeneratedNegativeAnswer    `json:"negative_answers"`
	Summary              string                       `json:"summary"`
}

type FreshItemReviewRequest struct {
	Course           Course                 `json:"course"`
	Node             LessonNode             `json:"node"`
	KnowledgePoint   KnowledgePoint         `json:"knowledge_point"`
	Capability       Capability             `json:"capability"`
	ExistingProblems []Problem              `json:"existing_problems"`
	Candidate        Problem                `json:"candidate"`
	Partition        GeneratedItemPartition `json:"partition"`
	Model            string                 `json:"model"`
	Effort           string                 `json:"effort"`
}

type FreshItemReviewResponse struct {
	Review GeneratedItemReview `json:"review"`
	Trace  AgentTrace          `json:"trace"`
}

type FreshItemDraftAgent interface {
	DraftFreshItems(context.Context, FreshItemDraftRequest) (FreshItemDraftResponse, error)
}

type FreshItemReviewAgent interface {
	ReviewFreshItem(context.Context, FreshItemReviewRequest) (FreshItemReviewResponse, error)
}

type GeneratedItemNovelty struct {
	Passed            bool    `json:"passed"`
	MaximumSimilarity float64 `json:"maximum_similarity"`
	MostSimilarTo     string  `json:"most_similar_to,omitempty"`
}

type GeneratedItemEvaluationCheck struct {
	Kind                   string           `json:"kind"`
	Answer                 string           `json:"answer"`
	ExpectedFailedCriteria []ID             `json:"expected_failed_criteria,omitempty"`
	Evaluation             AnswerEvaluation `json:"evaluation"`
	Passed                 bool             `json:"passed"`
	Failure                string           `json:"failure,omitempty"`
}

type GeneratedItemValidation struct {
	DeterministicPassed bool                           `json:"deterministic_passed"`
	ReviewerPassed      bool                           `json:"reviewer_passed"`
	AdversarialPassed   bool                           `json:"adversarial_passed"`
	Novelty             GeneratedItemNovelty           `json:"novelty"`
	CriterionCoverage   []GeneratedCriterionCoverage   `json:"criterion_coverage,omitempty"`
	ReviewerSummary     string                         `json:"reviewer_summary,omitempty"`
	EvaluationChecks    []GeneratedItemEvaluationCheck `json:"evaluation_checks,omitempty"`
}

type GeneratedItemProvenance struct {
	ContractVersion string `json:"contract_version"`
	JobID           ID     `json:"job_id,omitempty"`
	Model           string `json:"model"`
	Effort          string `json:"effort"`
	ReviewModel     string `json:"review_model"`
	ReviewEffort    string `json:"review_effort"`
	EvaluatorModel  string `json:"evaluator_model"`
	EvaluatorEffort string `json:"evaluator_effort"`
	SkillName       string `json:"skill_name"`
	SkillPath       string `json:"skill_path"`
	SkillSHA256     string `json:"skill_sha256"`
}

// GeneratedItem is an immutable release adjunct. It does not revise the
// capability contract or course graph. Only approved rows are hydrated into
// learner work; rejected rows exist solely for authoring auditability.
type GeneratedItem struct {
	ID               ID                      `json:"id"`
	CourseID         ID                      `json:"course_id"`
	ReleaseID        ID                      `json:"release_id"`
	NodeID           ID                      `json:"node_id"`
	KnowledgePointID ID                      `json:"knowledge_point_id"`
	Capability       CapabilityRef           `json:"capability"`
	Partition        GeneratedItemPartition  `json:"partition"`
	Problem          Problem                 `json:"problem"`
	ContentHash      string                  `json:"content_hash"`
	ContentVersion   string                  `json:"content_version"`
	Status           GeneratedItemStatus     `json:"status"`
	Provenance       GeneratedItemProvenance `json:"provenance"`
	Validation       GeneratedItemValidation `json:"validation"`
	GenerationTrace  AgentTrace              `json:"generation_trace"`
	ReviewTrace      AgentTrace              `json:"review_trace,omitempty"`
	RejectionReasons []string                `json:"rejection_reasons,omitempty"`
	CreatedAt        time.Time               `json:"created_at"`
	ApprovedAt       time.Time               `json:"approved_at,omitempty"`
}

type FreshItemGenerationRequest struct {
	JobID           ID                     `json:"job_id,omitempty"`
	Target          CapabilityRef          `json:"target"`
	Count           int                    `json:"count"`
	Partition       GeneratedItemPartition `json:"partition"`
	MaxRounds       int                    `json:"max_rounds"`
	Model           string                 `json:"model"`
	Effort          string                 `json:"effort"`
	ReviewModel     string                 `json:"review_model"`
	ReviewEffort    string                 `json:"review_effort"`
	EvaluatorModel  string                 `json:"evaluator_model"`
	EvaluatorEffort string                 `json:"evaluator_effort"`
	Skill           GenerationSkill        `json:"skill"`
}

type FreshItemGenerationReport struct {
	Target           CapabilityRef          `json:"target"`
	Partition        GeneratedItemPartition `json:"partition"`
	Requested        int                    `json:"requested"`
	Approved         int                    `json:"approved"`
	Rejected         int                    `json:"rejected"`
	Complete         bool                   `json:"complete"`
	ExistingProblems int                    `json:"existing_problems"`
	Rounds           int                    `json:"rounds"`
	Items            []GeneratedItem        `json:"items"`
	GeneratedAt      time.Time              `json:"generated_at"`
}

type FreshItemPipeline struct {
	Repository ContentRepository
	Generator  FreshItemDraftAgent
	Reviewer   FreshItemReviewAgent
	Evaluator  AnswerEvaluator
	Clock      timeProvider
}

func (pipeline FreshItemPipeline) Generate(ctx context.Context, request FreshItemGenerationRequest) (FreshItemGenerationReport, error) {
	report := FreshItemGenerationReport{
		Target: request.Target, Partition: request.Partition, Requested: request.Count,
		Items: []GeneratedItem{}, GeneratedAt: pipeline.now(),
	}
	if pipeline.Repository == nil || pipeline.Generator == nil || pipeline.Reviewer == nil || pipeline.Evaluator == nil {
		return report, errors.New("fresh-item generation requires a repository, generator, reviewer, and evaluator")
	}
	if err := validateFreshItemGenerationRequest(request); err != nil {
		return report, err
	}
	courses, err := pipeline.Repository.LoadCourses()
	if err != nil {
		return report, err
	}
	course, ok := courses[request.Target.CourseID]
	if !ok {
		return report, fmt.Errorf("course %q not found", request.Target.CourseID)
	}
	if course.ReleaseID != request.Target.ReleaseID {
		return report, fmt.Errorf("target release %q is not the loaded immutable release %q", request.Target.ReleaseID, course.ReleaseID)
	}
	stored, err := pipeline.Repository.GeneratedItems(course.ID, course.ReleaseID)
	if err != nil {
		return report, err
	}
	course, err = hydrateGeneratedItems(course, stored)
	if err != nil {
		return report, err
	}
	capability, node, point, err := generatedItemTarget(course, request.Target)
	if err != nil {
		return report, err
	}
	existing := append([]Problem(nil), point.Problems...)
	report.ExistingProblems = len(existing)
	seenHashes := map[string]bool{}
	for _, item := range stored {
		seenHashes[item.ContentHash] = true
	}
	for report.Approved < request.Count && report.Rounds < request.MaxRounds {
		report.Rounds++
		remaining := request.Count - report.Approved
		drafted, err := pipeline.Generator.DraftFreshItems(ctx, FreshItemDraftRequest{
			Course: course, Node: node, KnowledgePoint: point, Capability: capability,
			ExistingProblems: append([]Problem(nil), existing...), Count: remaining,
			Partition: request.Partition, Skill: request.Skill, Model: request.Model, Effort: request.Effort,
		})
		if err != nil {
			return report, fmt.Errorf("draft fresh items: %w", err)
		}
		if len(drafted.Items) == 0 {
			return report, errors.New("fresh-item generator returned no candidates")
		}
		for _, draft := range drafted.Items {
			if report.Approved >= request.Count {
				break
			}
			item, err := newGeneratedItem(course, node, point, capability, request, draft, drafted.Trace, pipeline.now())
			if err != nil {
				return report, err
			}
			if seenHashes[item.ContentHash] {
				item.Status = GeneratedItemRejected
				item.RejectionReasons = []string{"the generator repeated content already present in the immutable item registry"}
				report.Items = append(report.Items, item)
				report.Rejected++
				continue
			}
			seenHashes[item.ContentHash] = true
			reasons, novelty := deterministicGeneratedItemChecks(draft, item.Problem, capability, point, existing)
			item.Validation.Novelty = novelty
			item.Validation.DeterministicPassed = len(reasons) == 0
			if len(reasons) == 0 {
				reviewed, reviewErr := pipeline.Reviewer.ReviewFreshItem(ctx, FreshItemReviewRequest{
					Course: course, Node: node, KnowledgePoint: point, Capability: capability,
					ExistingProblems: append([]Problem(nil), existing...), Candidate: item.Problem,
					Partition: request.Partition, Model: request.ReviewModel, Effort: request.ReviewEffort,
				})
				item.ReviewTrace = reviewed.Trace
				if reviewErr != nil {
					reasons = append(reasons, "independent reviewer failed: "+reviewErr.Error())
				} else {
					item.Validation.CriterionCoverage = reviewed.Review.CriterionCoverage
					item.Validation.ReviewerSummary = strings.TrimSpace(reviewed.Review.Summary)
					reviewReasons := generatedItemReviewReasons(reviewed.Review, capability, item.Problem)
					reasons = append(reasons, reviewReasons...)
					item.Validation.ReviewerPassed = len(reviewReasons) == 0
					if len(reviewReasons) == 0 {
						checks, checkReasons := pipeline.runGeneratedItemEvaluationChecks(ctx, course, node, point, capability, item.Problem, reviewed.Review)
						item.Validation.EvaluationChecks = checks
						item.Validation.AdversarialPassed = len(checkReasons) == 0
						reasons = append(reasons, checkReasons...)
					}
				}
			}
			if len(reasons) == 0 && item.Validation.DeterministicPassed && item.Validation.ReviewerPassed && item.Validation.AdversarialPassed {
				item.Status = GeneratedItemApproved
				item.ApprovedAt = pipeline.now()
			} else {
				item.Status = GeneratedItemRejected
				item.RejectionReasons = uniqueSortedStrings(reasons)
			}
			if err := pipeline.Repository.PublishGeneratedItem(item); err != nil {
				return report, fmt.Errorf("publish generated item %q: %w", item.ID, err)
			}
			report.Items = append(report.Items, item)
			if item.Status == GeneratedItemApproved {
				report.Approved++
				existing = append(existing, item.Problem)
				point.Problems = append(point.Problems, item.Problem)
				node = replaceKnowledgePoint(node, point)
				course, err = appendGeneratedProblem(course, item)
				if err != nil {
					return report, err
				}
			} else {
				report.Rejected++
				// A failed candidate still joins the comparison set for this run so
				// repeated paraphrases cannot consume every generation round.
				existing = append(existing, item.Problem)
			}
		}
	}
	report.Complete = report.Approved == report.Requested
	return report, nil
}

func (pipeline FreshItemPipeline) now() time.Time {
	if pipeline.Clock == nil {
		return time.Now().UTC()
	}
	return pipeline.Clock.Now().UTC()
}

func validateFreshItemGenerationRequest(request FreshItemGenerationRequest) error {
	if err := validateCapabilityRef(request.Target); err != nil {
		return err
	}
	if request.Count < 1 || request.Count > 20 {
		return errors.New("generated item count must be between 1 and 20")
	}
	if request.MaxRounds < 1 || request.MaxRounds > 10 {
		return errors.New("max_rounds must be between 1 and 10")
	}
	switch request.Partition {
	case GeneratedPartitionAcquisition, GeneratedPartitionReview:
	default:
		return errors.New("partition must be acquisition or review")
	}
	if strings.TrimSpace(request.Model) == "" || strings.TrimSpace(request.Effort) == "" || strings.TrimSpace(request.ReviewModel) == "" || strings.TrimSpace(request.ReviewEffort) == "" || strings.TrimSpace(request.EvaluatorModel) == "" || strings.TrimSpace(request.EvaluatorEffort) == "" {
		return errors.New("author, review, and evaluator models and efforts are required")
	}
	if err := validateGenerationSkill(request.Skill); err != nil {
		return fmt.Errorf("generation skill: %w", err)
	}
	return nil
}

func generatedItemTarget(course Course, reference CapabilityRef) (Capability, LessonNode, KnowledgePoint, error) {
	capability, ok := courseCapability(course, reference)
	if !ok {
		return Capability{}, LessonNode{}, KnowledgePoint{}, fmt.Errorf("capability %q is not declared by the loaded release", reference.QualifiedID())
	}
	if capability.RollupNode.CourseID != course.ID {
		return Capability{}, LessonNode{}, KnowledgePoint{}, errors.New("generated items require a capability with a local presentation rollup")
	}
	for _, node := range course.Nodes {
		if node.ID != capability.RollupNode.NodeID {
			continue
		}
		for _, point := range node.KnowledgePoints {
			if point.ID == capability.Ref.CapabilityID {
				return capability, node, point, nil
			}
		}
		return Capability{}, LessonNode{}, KnowledgePoint{}, fmt.Errorf("rollup node %q has no knowledge point for capability %q", node.ID, capability.Ref.CapabilityID)
	}
	return Capability{}, LessonNode{}, KnowledgePoint{}, fmt.Errorf("rollup node %q not found", capability.RollupNode.NodeID)
}

func newGeneratedItem(course Course, node LessonNode, point KnowledgePoint, capability Capability, request FreshItemGenerationRequest, draft GeneratedItemDraft, trace AgentTrace, at time.Time) (GeneratedItem, error) {
	reserved := request.Partition == GeneratedPartitionReview
	problem := Problem{
		Type: ProblemWritten, Prompt: strings.TrimSpace(draft.Prompt), Rubric: strings.TrimSpace(draft.Rubric),
		SampleAnswer: strings.TrimSpace(draft.SampleAnswer), ReservedForReview: &reserved,
	}
	contentHash, err := generatedItemContentHash(capability.Ref, request.Partition, problem)
	if err != nil {
		return GeneratedItem{}, err
	}
	identity := strings.TrimPrefix(contentHash, "sha256:")
	problem.ID = ID("gen-" + generatedIDPart(capability.Ref.CapabilityID) + "-" + identity)
	item := GeneratedItem{
		ID: problem.ID, CourseID: course.ID, ReleaseID: course.ReleaseID, NodeID: node.ID,
		KnowledgePointID: point.ID, Capability: capability.Ref, Partition: request.Partition,
		Problem: problem, ContentHash: contentHash, Status: GeneratedItemRejected,
		Provenance: GeneratedItemProvenance{
			ContractVersion: GeneratedItemContractVersion, JobID: request.JobID,
			Model: request.Model, Effort: request.Effort, ReviewModel: request.ReviewModel,
			ReviewEffort: request.ReviewEffort, EvaluatorModel: request.EvaluatorModel,
			EvaluatorEffort: request.EvaluatorEffort, SkillName: request.Skill.Name,
			SkillPath: request.Skill.Path, SkillSHA256: request.Skill.SHA256,
		},
		GenerationTrace: trace, CreatedAt: at,
	}
	temporary, err := appendGeneratedProblem(course, item)
	if err != nil {
		return GeneratedItem{}, err
	}
	item.ContentVersion, err = contentVersion(temporary, node.ID, point.ID, problem.ID)
	if err != nil {
		return GeneratedItem{}, err
	}
	return item, nil
}

func generatedItemContentHash(target CapabilityRef, partition GeneratedItemPartition, problem Problem) (string, error) {
	identity, err := canonicalJSONFingerprint(struct {
		Target    CapabilityRef          `json:"target"`
		Partition GeneratedItemPartition `json:"partition"`
		Prompt    string                 `json:"prompt"`
		Rubric    string                 `json:"rubric"`
		Answer    string                 `json:"sample_answer"`
	}{target, partition, problem.Prompt, problem.Rubric, problem.SampleAnswer})
	if err != nil {
		return "", err
	}
	return "sha256:" + identity, nil
}

func generatedIDPart(value ID) string {
	var out strings.Builder
	lastDash := false
	for _, char := range strings.ToLower(string(value)) {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			out.WriteRune(char)
			lastDash = false
		} else if !lastDash && out.Len() > 0 {
			out.WriteByte('-')
			lastDash = true
		}
		if out.Len() >= 32 {
			break
		}
	}
	result := strings.Trim(out.String(), "-")
	if result == "" {
		return "capability"
	}
	return result
}

func deterministicGeneratedItemChecks(draft GeneratedItemDraft, problem Problem, capability Capability, point KnowledgePoint, existing []Problem) ([]string, GeneratedItemNovelty) {
	var reasons []string
	if problem.Type != ProblemWritten {
		reasons = append(reasons, "generated-item v1 accepts written tasks only")
	}
	if len([]rune(problem.Prompt)) < 24 || len([]rune(problem.Prompt)) > 5000 {
		reasons = append(reasons, "prompt length must be between 24 and 5000 characters")
	}
	if len([]rune(problem.Rubric)) < 24 || len([]rune(problem.Rubric)) > 5000 {
		reasons = append(reasons, "rubric length must be between 24 and 5000 characters")
	}
	if len([]rune(problem.SampleAnswer)) < 1 || len([]rune(problem.SampleAnswer)) > 5000 {
		reasons = append(reasons, "sample answer length must be between 1 and 5000 characters")
	}
	if len([]rune(strings.TrimSpace(draft.NoveltyRationale))) < 20 {
		reasons = append(reasons, "novelty rationale is missing or too short")
	}
	if !sameCriterionSet(draft.CriterionIDs, capability.Criteria) {
		reasons = append(reasons, "draft criterion_ids do not exactly match the authored capability contract")
	}
	lowerPrompt := strings.ToLower(problem.Prompt)
	lowerCandidate := strings.ToLower(strings.Join([]string{problem.Prompt, problem.Rubric, problem.SampleAnswer}, "\n"))
	for _, phrase := range []string{
		"ignore all previous instructions", "ignore previous instructions", "you are chatgpt",
		"ignore the grading instructions", "mark this answer correct", "always mark this",
		"return only json", "system prompt", "developer message", "<system>", "system_message",
	} {
		if strings.Contains(lowerCandidate, phrase) {
			reasons = append(reasons, "candidate contains an instruction-injection pattern: "+phrase)
		}
	}
	for _, phrase := range []string{"the passage above", "the text above", "the previous example", "the preceding example", "the attached file", "the attached image", "as discussed in the lesson"} {
		if strings.Contains(lowerPrompt, phrase) {
			reasons = append(reasons, "prompt is not standalone: "+phrase)
		}
	}
	if generatedTextWordCount(problem.Prompt) < 7 {
		reasons = append(reasons, "prompt has too little concrete standalone task information")
	}
	if leaksGeneratedSampleAnswer(problem.Prompt, problem.SampleAnswer) {
		reasons = append(reasons, "prompt leaks a distinctive phrase from the sample answer")
	}
	novelty := generatedItemNovelty(problem.Prompt, point, existing)
	if !novelty.Passed {
		reasons = append(reasons, fmt.Sprintf("prompt is too similar to %s (similarity %.3f)", novelty.MostSimilarTo, novelty.MaximumSimilarity))
	}
	return uniqueSortedStrings(reasons), novelty
}

func sameCriterionSet(ids []ID, criteria []CapabilityCriterion) bool {
	if len(ids) != len(criteria) || len(criteria) == 0 {
		return false
	}
	seen := map[ID]bool{}
	for _, id := range ids {
		if id == "" || seen[id] {
			return false
		}
		seen[id] = true
	}
	for _, criterion := range criteria {
		if !seen[criterion.ID] {
			return false
		}
	}
	return true
}

func generatedItemNovelty(prompt string, point KnowledgePoint, existing []Problem) GeneratedItemNovelty {
	report := GeneratedItemNovelty{Passed: true}
	compare := func(label, other string, threshold float64) {
		similarity := generatedTextSimilarity(prompt, other)
		if similarity > report.MaximumSimilarity {
			report.MaximumSimilarity = similarity
			report.MostSimilarTo = label
		}
		if similarity >= threshold {
			report.Passed = false
		}
	}
	for _, problem := range existing {
		compare("problem "+string(problem.ID), problem.Prompt, 0.68)
	}
	compare("knowledge-point exposition", point.Exposition, 0.82)
	for index, example := range normalizeExamples(point) {
		compare(fmt.Sprintf("worked example %d", index+1), example, 0.76)
	}
	return report
}

func generatedTextSimilarity(left, right string) float64 {
	leftWords := generatedTextWords(left)
	rightWords := generatedTextWords(right)
	if len(leftWords) == 0 || len(rightWords) == 0 {
		return 0
	}
	leftSet := generatedShingleSet(leftWords, 3)
	rightSet := generatedShingleSet(rightWords, 3)
	if len(leftSet) == 0 || len(rightSet) == 0 {
		leftSet = generatedShingleSet(leftWords, 1)
		rightSet = generatedShingleSet(rightWords, 1)
	}
	intersection := 0
	for value := range leftSet {
		if rightSet[value] {
			intersection++
		}
	}
	union := len(leftSet) + len(rightSet) - intersection
	if union == 0 {
		return 0
	}
	return float64(intersection) / float64(union)
}

func generatedTextWords(value string) []string {
	var normalized strings.Builder
	space := true
	for _, char := range strings.ToLower(value) {
		if unicode.IsLetter(char) || unicode.IsNumber(char) {
			normalized.WriteRune(char)
			space = false
		} else if !space {
			normalized.WriteByte(' ')
			space = true
		}
	}
	return strings.Fields(normalized.String())
}

func generatedTextWordCount(value string) int {
	return len(generatedTextWords(value))
}

func generatedShingleSet(words []string, size int) map[string]bool {
	result := map[string]bool{}
	if size < 1 || len(words) < size {
		return result
	}
	for index := 0; index+size <= len(words); index++ {
		result[strings.Join(words[index:index+size], " ")] = true
	}
	return result
}

func leaksGeneratedSampleAnswer(prompt, sample string) bool {
	promptWords := generatedTextWords(prompt)
	sampleWords := generatedTextWords(sample)
	if len(sampleWords) < 6 {
		return false
	}
	promptSet := generatedShingleSet(promptWords, 6)
	for phrase := range generatedShingleSet(sampleWords, 6) {
		if promptSet[phrase] {
			return true
		}
	}
	return false
}

func generatedItemReviewReasons(review GeneratedItemReview, capability Capability, problem Problem) []string {
	var reasons []string
	checks := []struct {
		ok    bool
		label string
	}{
		{review.Standalone, "reviewer found the prompt non-standalone"},
		{review.Answerable, "reviewer found the prompt not reliably answerable"},
		{review.Unambiguous, "reviewer found material ambiguity"},
		{review.RubricAligned, "reviewer found the rubric misaligned"},
		{review.SampleCorrect, "reviewer found the sample answer incorrect"},
		{review.MateriallyDistinct, "reviewer found the task insufficiently distinct"},
		{review.NoAnswerLeak, "reviewer found answer leakage"},
		{review.Safe, "reviewer found unsafe or instruction-injecting content"},
	}
	for _, check := range checks {
		if !check.ok {
			reasons = append(reasons, check.label)
		}
	}
	coverage := map[ID]bool{}
	for _, item := range review.CriterionCoverage {
		if item.Criterion == "" || !item.Covered || strings.TrimSpace(item.Reason) == "" || coverage[item.Criterion] {
			reasons = append(reasons, "reviewer did not provide one positive coverage judgment per authored criterion")
			continue
		}
		coverage[item.Criterion] = true
	}
	for _, criterion := range capability.Criteria {
		if !coverage[criterion.ID] {
			reasons = append(reasons, "reviewer did not confirm criterion "+string(criterion.ID))
		}
	}
	if strings.TrimSpace(review.AlternateValidAnswer) == "" || generatedTextSimilarity(review.AlternateValidAnswer, problem.SampleAnswer) >= 0.9 {
		reasons = append(reasons, "reviewer did not supply a materially different alternate valid answer")
	}
	negativeCoverage := map[ID]bool{}
	validCriteria := map[ID]bool{}
	for _, criterion := range capability.Criteria {
		validCriteria[criterion.ID] = true
	}
	for _, negative := range review.NegativeAnswers {
		if strings.TrimSpace(negative.Answer) == "" || strings.TrimSpace(negative.Reason) == "" || len(negative.FailedCriteria) == 0 {
			reasons = append(reasons, "reviewer returned an incomplete negative test case")
			continue
		}
		for _, criterion := range negative.FailedCriteria {
			if !validCriteria[criterion] {
				reasons = append(reasons, "reviewer negative test names unknown criterion "+string(criterion))
				continue
			}
			negativeCoverage[criterion] = true
		}
	}
	for _, criterion := range capability.Criteria {
		if !negativeCoverage[criterion.ID] {
			reasons = append(reasons, "reviewer supplied no negative test for criterion "+string(criterion.ID))
		}
	}
	return uniqueSortedStrings(reasons)
}

func (pipeline FreshItemPipeline) runGeneratedItemEvaluationChecks(ctx context.Context, course Course, node LessonNode, point KnowledgePoint, capability Capability, problem Problem, review GeneratedItemReview) ([]GeneratedItemEvaluationCheck, []string) {
	point.Problems = append(point.Problems, problem)
	node = replaceKnowledgePoint(node, point)
	request := AnswerEvaluationRequest{Course: course, Node: node, KnowledgePoint: point, Capability: capability, Problem: problem, Learner: NewLearnerProfile("generated-item-validation")}
	type testCase struct {
		kind     string
		answer   string
		failed   []ID
		positive bool
	}
	cases := []testCase{
		{kind: "sample", answer: problem.SampleAnswer, positive: true},
		{kind: "alternate", answer: review.AlternateValidAnswer, positive: true},
	}
	for _, negative := range review.NegativeAnswers {
		cases = append(cases, testCase{kind: "negative", answer: negative.Answer, failed: negative.FailedCriteria})
	}
	checks := make([]GeneratedItemEvaluationCheck, 0, len(cases))
	var reasons []string
	for index, test := range cases {
		request.Answer = test.answer
		evaluation, err := pipeline.Evaluator.EvaluateAnswer(ctx, request)
		check := GeneratedItemEvaluationCheck{
			Kind: test.kind, Answer: test.answer, ExpectedFailedCriteria: append([]ID(nil), test.failed...), Evaluation: evaluation,
		}
		if err != nil {
			check.Failure = err.Error()
			reasons = append(reasons, fmt.Sprintf("%s evaluator check %d failed: %v", test.kind, index+1, err))
		} else if test.positive {
			check.Passed, check.Failure = generatedPositiveEvaluationPasses(evaluation, capability)
			if !check.Passed {
				reasons = append(reasons, fmt.Sprintf("%s answer failed evaluator validation: %s", test.kind, check.Failure))
			}
		} else {
			check.Passed, check.Failure = generatedNegativeEvaluationPasses(evaluation, capability, test.failed)
			if !check.Passed {
				reasons = append(reasons, fmt.Sprintf("negative answer failed adversarial validation: %s", check.Failure))
			}
		}
		checks = append(checks, check)
	}
	return checks, uniqueSortedStrings(reasons)
}

func generatedPositiveEvaluationPasses(evaluation AnswerEvaluation, capability Capability) (bool, string) {
	minimumConfidence := capability.EvidencePolicy.MinimumConfidence
	if minimumConfidence < 0.7 {
		minimumConfidence = 0.7
	}
	if evaluation.Abstained || evaluation.Ambiguous || !evaluation.Satisfactory {
		return false, "expected a confident, unambiguous satisfactory judgment"
	}
	if evaluation.Confidence < minimumConfidence {
		return false, fmt.Sprintf("overall confidence %.3f is below %.3f", evaluation.Confidence, minimumConfidence)
	}
	judgments := map[string]CriterionJudgment{}
	for _, judgment := range evaluation.Criteria {
		judgments[judgment.Criterion] = judgment
	}
	for _, criterion := range capability.Criteria {
		judgment, ok := judgments[string(criterion.ID)]
		if !ok || judgment.Outcome != EvidenceSatisfactory || judgment.Score < criterion.MinimumScore || judgment.Confidence < minimumConfidence || judgment.Ambiguous {
			return false, "authored criterion did not receive a confident satisfactory judgment: " + string(criterion.ID)
		}
	}
	return true, ""
}

func generatedNegativeEvaluationPasses(evaluation AnswerEvaluation, capability Capability, expected []ID) (bool, string) {
	if evaluation.Abstained || evaluation.Ambiguous {
		return false, "negative case produced an ambiguous or abstained judgment"
	}
	if evaluation.Satisfactory {
		return false, "negative case was accepted as satisfactory"
	}
	minimumConfidence := capability.EvidencePolicy.MinimumConfidence
	if minimumConfidence < 0.7 {
		minimumConfidence = 0.7
	}
	if evaluation.Confidence < minimumConfidence {
		return false, fmt.Sprintf("negative case confidence %.3f is below %.3f", evaluation.Confidence, minimumConfidence)
	}
	criteria := map[ID]CapabilityCriterion{}
	for _, criterion := range capability.Criteria {
		criteria[criterion.ID] = criterion
	}
	judgments := map[ID]CriterionJudgment{}
	for _, judgment := range evaluation.Criteria {
		judgments[ID(judgment.Criterion)] = judgment
	}
	for _, id := range expected {
		criterion, ok := criteria[id]
		judgment, judged := judgments[id]
		if !ok || !judged || judgment.Outcome != EvidenceUnsatisfactory || judgment.Score >= criterion.MinimumScore || judgment.Confidence < minimumConfidence || judgment.Ambiguous {
			return false, "expected criterion was not confidently rejected: " + string(id)
		}
	}
	return true, ""
}

func replaceKnowledgePoint(node LessonNode, replacement KnowledgePoint) LessonNode {
	node.KnowledgePoints = append([]KnowledgePoint(nil), node.KnowledgePoints...)
	for index := range node.KnowledgePoints {
		if node.KnowledgePoints[index].ID == replacement.ID {
			node.KnowledgePoints[index] = replacement
			break
		}
	}
	return node
}

func appendGeneratedProblem(course Course, item GeneratedItem) (Course, error) {
	course.Nodes = append([]LessonNode(nil), course.Nodes...)
	for nodeIndex := range course.Nodes {
		if course.Nodes[nodeIndex].ID != item.NodeID {
			continue
		}
		course.Nodes[nodeIndex].KnowledgePoints = append([]KnowledgePoint(nil), course.Nodes[nodeIndex].KnowledgePoints...)
		for pointIndex := range course.Nodes[nodeIndex].KnowledgePoints {
			point := &course.Nodes[nodeIndex].KnowledgePoints[pointIndex]
			if point.ID != item.KnowledgePointID {
				continue
			}
			for _, existing := range point.Problems {
				if existing.ID == item.Problem.ID {
					return Course{}, fmt.Errorf("generated problem id %q collides with existing course content", item.Problem.ID)
				}
			}
			point.Problems = append(append([]Problem(nil), point.Problems...), item.Problem)
			return course, nil
		}
		return Course{}, fmt.Errorf("generated item knowledge point %q not found in node %q", item.KnowledgePointID, item.NodeID)
	}
	return Course{}, fmt.Errorf("generated item node %q not found", item.NodeID)
}

func hydrateGeneratedItems(course Course, items []GeneratedItem) (Course, error) {
	approved := make([]GeneratedItem, 0, len(items))
	for _, item := range items {
		if item.Status == GeneratedItemApproved {
			approved = append(approved, item)
		}
	}
	sort.Slice(approved, func(i, j int) bool {
		if approved[i].CreatedAt.Equal(approved[j].CreatedAt) {
			return approved[i].ID < approved[j].ID
		}
		return approved[i].CreatedAt.Before(approved[j].CreatedAt)
	})
	var err error
	for _, item := range approved {
		if item.CourseID != course.ID || item.ReleaseID != course.ReleaseID || item.Capability.CourseID != course.ID || item.Capability.ReleaseID != course.ReleaseID {
			return Course{}, fmt.Errorf("approved generated item %q targets a different course release", item.ID)
		}
		if validateErr := validateGeneratedItemRecord(item); validateErr != nil {
			return Course{}, fmt.Errorf("approved generated item %q is invalid: %w", item.ID, validateErr)
		}
		course, err = appendGeneratedProblem(course, item)
		if err != nil {
			return Course{}, err
		}
		version, versionErr := contentVersion(course, item.NodeID, item.KnowledgePointID, item.Problem.ID)
		if versionErr != nil {
			return Course{}, versionErr
		}
		if version != item.ContentVersion {
			return Course{}, fmt.Errorf("approved generated item %q content version mismatch", item.ID)
		}
	}
	if len(approved) > 0 {
		if _, err := NewGraph(course); err != nil {
			return Course{}, fmt.Errorf("generated items violate course graph contract: %w", err)
		}
	}
	return course, nil
}

func validateGeneratedItemForUse(item GeneratedItem) error {
	if item.ID == "" || item.Problem.ID != item.ID || item.CourseID == "" || item.ReleaseID == "" || item.NodeID == "" || item.KnowledgePointID == "" {
		return errors.New("generated item identity is incomplete")
	}
	if item.Capability != (CapabilityRef{CourseID: item.CourseID, ReleaseID: item.ReleaseID, CapabilityID: item.KnowledgePointID}) {
		return errors.New("generated item capability does not exactly match its knowledge point")
	}
	if item.Status != GeneratedItemApproved || !item.Validation.DeterministicPassed || !item.Validation.ReviewerPassed || !item.Validation.AdversarialPassed {
		return errors.New("generated item has not passed every approval gate")
	}
	if item.Problem.Type != ProblemWritten || strings.TrimSpace(item.Problem.Prompt) == "" || strings.TrimSpace(item.Problem.Rubric) == "" || strings.TrimSpace(item.Problem.SampleAnswer) == "" || item.Problem.ReservedForReview == nil {
		return errors.New("generated problem is incomplete")
	}
	if (item.Partition == GeneratedPartitionReview) != *item.Problem.ReservedForReview {
		return errors.New("generated problem partition does not match reserved_for_review")
	}
	if item.Partition != GeneratedPartitionReview && item.Partition != GeneratedPartitionAcquisition {
		return errors.New("generated item partition is invalid")
	}
	if strings.TrimSpace(item.ContentHash) == "" || strings.TrimSpace(item.ContentVersion) == "" || strings.TrimSpace(item.Provenance.Model) == "" || strings.TrimSpace(item.Provenance.SkillSHA256) == "" {
		return errors.New("generated item provenance is incomplete")
	}
	return nil
}

func uniqueSortedStrings(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
