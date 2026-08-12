package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"aris.study/pkg/arisstudy"
)

func generateItems(args []string) error {
	fs := flag.NewFlagSet("generate-items", flag.ContinueOnError)
	llmFlags := addLLMProviderFlags(fs)
	dataRoot := fs.String("data", ".aris.study", "content-adjunct database directory")
	coursesRoot := fs.String("courses", arisstudy.DefaultCourseRoot, "course graph directory")
	courseID := fs.String("course", "", "exact target course id")
	releaseID := fs.String("release", "", "exact immutable target release id")
	capabilityID := fs.String("capability", "", "exact target capability id")
	count := fs.Int("count", 2, "number of approved fresh items required")
	partitionValue := fs.String("partition", string(arisstudy.GeneratedPartitionReview), "item partition: acquisition or review")
	maxRounds := fs.Int("max-rounds", 3, "maximum authoring rounds before failing incomplete")
	codexBin := fs.String("codex-bin", "codex", "codex executable")
	model := fs.String("model", arisstudy.DefaultFreshItemModel, "model for item authoring")
	reviewModel := fs.String("review-model", "", "model for independent item review; defaults to --model")
	evaluatorModel := fs.String("evaluator-model", "", "model for positive/negative answer checks; defaults to --review-model")
	effort := fs.String("effort", arisstudy.DefaultFreshItemEffort, "reasoning effort for item authoring")
	reviewEffort := fs.String("review-effort", "", "reasoning effort for item review; defaults to --effort")
	evaluatorEffort := fs.String("evaluator-effort", "medium", "reasoning effort for answer checks")
	skillValue := fs.String("skill", "course-graph-builder", "skill name, directory, or SKILL.md used for authoring")
	cwd := fs.String("cwd", arisstudy.DefaultContentWorkspace, "working directory for skill resolution and local model backends")
	timeout := fs.Duration("timeout", 45*time.Minute, "overall generation and validation timeout")
	jsonOut := fs.String("json-out", "-", "generation report path; '-' writes stdout")
	logLevel := fs.String("log-level", "info", "log level: debug, info, warn, error")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*courseID) == "" || strings.TrimSpace(*releaseID) == "" || strings.TrimSpace(*capabilityID) == "" {
		return errors.New("usage: aris.study generate-items --course ID --release ID --capability ID --model MODEL --skill SKILL [options]")
	}
	partition := arisstudy.GeneratedItemPartition(strings.ToLower(strings.TrimSpace(*partitionValue)))
	resolvedReviewModel := strings.TrimSpace(*reviewModel)
	if resolvedReviewModel == "" {
		resolvedReviewModel = strings.TrimSpace(*model)
	}
	resolvedEvaluatorModel := strings.TrimSpace(*evaluatorModel)
	if resolvedEvaluatorModel == "" {
		resolvedEvaluatorModel = resolvedReviewModel
	}
	resolvedReviewEffort := strings.TrimSpace(*reviewEffort)
	if resolvedReviewEffort == "" {
		resolvedReviewEffort = strings.TrimSpace(*effort)
	}
	level, err := arisstudy.ParseLogLevel(*logLevel)
	if err != nil {
		return err
	}
	logger := arisstudy.NewLogger(level, os.Stderr)
	backend, err := llmFlags.backend(*codexBin, "", logger)
	if err != nil {
		return fmt.Errorf("configure LLM backend: %w", err)
	}
	skill, err := arisstudy.LoadGenerationSkill(*cwd, *skillValue)
	if err != nil {
		return fmt.Errorf("load generation skill: %w", err)
	}
	store := arisstudy.NewStoreWithCourseRoot(*dataRoot, *coursesRoot)
	if databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL")); databaseURL != "" {
		if err := arisstudy.ValidatePostgresDatabaseURL(databaseURL, false); err != nil {
			return fmt.Errorf("configure PostgreSQL: %w", err)
		}
		store = arisstudy.NewPostgresStore(databaseURL, *dataRoot, *coursesRoot)
	}
	if err := store.Ensure(); err != nil {
		return fmt.Errorf("initialize generated-item store: %w", err)
	}
	defer store.Close()
	agent := arisstudy.LLMFreshItemAgent{
		Backend: backend, Model: *model, ReviewModel: resolvedReviewModel,
		Effort: *effort, ReviewEffort: resolvedReviewEffort, CWD: *cwd, Logger: logger,
	}
	pipeline := arisstudy.FreshItemPipeline{
		Repository: store, Generator: agent, Reviewer: agent,
		Evaluator: arisstudy.LLMAnswerEvaluator{
			Backend: backend, Model: resolvedEvaluatorModel, Effort: *evaluatorEffort, CWD: *cwd, Logger: logger,
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	report, generationErr := pipeline.Generate(ctx, arisstudy.FreshItemGenerationRequest{
		Target: arisstudy.CapabilityRef{
			CourseID: arisstudy.ID(*courseID), ReleaseID: arisstudy.ID(*releaseID), CapabilityID: arisstudy.ID(*capabilityID),
		},
		Count: *count, Partition: partition, MaxRounds: *maxRounds,
		Model: *model, Effort: *effort, ReviewModel: resolvedReviewModel, ReviewEffort: resolvedReviewEffort,
		EvaluatorModel: resolvedEvaluatorModel, EvaluatorEffort: *evaluatorEffort,
		Skill: skill,
	})
	encoded, marshalErr := json.MarshalIndent(report, "", "  ")
	if marshalErr != nil {
		return marshalErr
	}
	encoded = append(encoded, '\n')
	if strings.TrimSpace(*jsonOut) == "-" {
		if _, err := os.Stdout.Write(encoded); err != nil {
			return err
		}
	} else if err := os.WriteFile(*jsonOut, encoded, 0o600); err != nil {
		return err
	}
	if generationErr != nil {
		return generationErr
	}
	if !report.Complete {
		return fmt.Errorf("fresh-item generation approved %d of %d requested items after %d rounds; rejected drafts remain auditable", report.Approved, report.Requested, report.Rounds)
	}
	logger.Infof("approved %d fresh %s item(s) for %s with model=%s review_model=%s skill=%s@%s", report.Approved, report.Partition, report.Target.QualifiedID(), *model, resolvedReviewModel, skill.Name, skill.SHA256)
	return nil
}
