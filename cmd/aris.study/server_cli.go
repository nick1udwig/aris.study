package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"aris.study/pkg/arisstudy"
)

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	llmFlags := addLLMProviderFlags(fs)
	addr := fs.String("addr", "127.0.0.1:8080", "HTTP listen address")
	data := fs.String("data", ".aris.study", "local operator-data directory (legacy import and development artifacts)")
	coursesDir := fs.String("courses", arisstudy.DefaultCourseRoot, "course graph directory")
	greatWorksDir := fs.String("great-works", arisstudy.DefaultGreatWorksRoot, "Great Works reading bundle directory; empty disables authored bundle discovery")
	codexBin := fs.String("codex-bin", "codex", "codex executable")
	model := fs.String("model", arisstudy.DefaultQueuePlannerModel, "model for queue population")
	effort := fs.String("effort", arisstudy.DefaultQueuePlannerEffort, "reasoning effort for queue population")
	tutorModel := fs.String("tutor-model", arisstudy.DefaultTutorModel, "model for tutor chat and written-answer evaluation")
	tutorEffort := fs.String("tutor-effort", arisstudy.DefaultTutorEffort, "reasoning effort for tutor chat and written-answer evaluation")
	readingFeedbackEffort := fs.String("reading-feedback-effort", arisstudy.DefaultReadingFeedbackEffort, "reasoning effort for formative reading feedback")
	freshItemRuntime := fs.Bool("fresh-item-runtime", false, "enable asynchronous runtime problem-bank replenishment")
	freshItemModel := fs.String("fresh-item-model", arisstudy.DefaultFreshItemModel, "model for runtime item authoring")
	freshItemEffort := fs.String("fresh-item-effort", arisstudy.DefaultFreshItemEffort, "reasoning effort for runtime item authoring")
	freshItemReviewModel := fs.String("fresh-item-review-model", "", "independent review model; defaults to --fresh-item-model")
	freshItemReviewEffort := fs.String("fresh-item-review-effort", "", "independent review effort; defaults to --fresh-item-effort")
	freshItemEvaluatorModel := fs.String("fresh-item-evaluator-model", "", "answer-check model; defaults to --fresh-item-review-model")
	freshItemEvaluatorEffort := fs.String("fresh-item-evaluator-effort", arisstudy.DefaultTutorEffort, "reasoning effort for runtime answer checks")
	freshItemSkill := fs.String("fresh-item-skill", "course-graph-builder", "skill name, directory, or SKILL.md for runtime item authoring")
	freshItemCWD := fs.String("fresh-item-cwd", arisstudy.DefaultContentWorkspace, "working directory for runtime skill resolution and local model backends")
	freshItemMinimum := fs.Int("fresh-item-minimum", 2, "enqueue when fewer unexposed items remain in a capability partition")
	freshItemBatch := fs.Int("fresh-item-batch", 2, "approved items requested per runtime replenishment job")
	freshItemMaxRounds := fs.Int("fresh-item-max-rounds", 3, "authoring rounds per runtime job attempt")
	freshItemMaxAttempts := fs.Int("fresh-item-max-attempts", 3, "leased worker attempts before a runtime job fails")
	freshItemTimeout := fs.Duration("fresh-item-timeout", 45*time.Minute, "timeout for one runtime generation attempt")
	logLevel := fs.String("log-level", "info", "log level: debug, info, warn, error")
	debugUI := fs.Bool("debug-ui", false, "enable learner-facing debug tools and raw course data")
	graphViewer := fs.Bool("graph-viewer", false, "run the development course graph viewer")
	webDir := fs.String("web-dir", "frontends/learn", "learner frontend directory; empty disables web serving")
	authConfig := fs.String("auth-config", "", "static bearer-token configuration file (required)")
	secureCookies := fs.Bool("secure-cookies", false, "use __Host- Secure login cookies; required for non-loopback serving behind HTTPS")
	environment := fs.String("environment", "development", "deployment environment: development, staging, or production")
	billingMode := fs.String("billing-mode", "", "billing mode: bypass, test, or live; defaults to bypass outside production and live in production")
	publicURL := fs.String("public-url", "", "browser-facing application URL used for Stripe redirects; required for staging and production Stripe modes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := validateServeSecurity(*addr, *secureCookies, *debugUI); err != nil {
		return err
	}
	level, err := arisstudy.ParseLogLevel(*logLevel)
	if err != nil {
		return err
	}
	logger := arisstudy.NewLogger(level, os.Stderr)
	if strings.TrimSpace(*authConfig) == "" {
		return errors.New("--auth-config is required; copy auth.example.json and replace its tokens")
	}
	authenticator, err := arisstudy.LoadStaticTokenAuthenticator(*authConfig)
	if err != nil {
		return fmt.Errorf("load auth config: %w", err)
	}
	backend, err := llmFlags.backend(*codexBin, "", logger)
	if err != nil {
		return fmt.Errorf("configure LLM backend: %w", err)
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	requireDatabaseTLS := strings.EqualFold(strings.TrimSpace(*environment), string(arisstudy.EnvironmentStaging)) ||
		strings.EqualFold(strings.TrimSpace(*environment), string(arisstudy.EnvironmentProduction))
	if err := arisstudy.ValidatePostgresDatabaseURL(databaseURL, requireDatabaseTLS); err != nil {
		return fmt.Errorf("configure PostgreSQL: %w", err)
	}
	store := arisstudy.NewPostgresStore(databaseURL, *data, *coursesDir)
	if err := store.Ensure(); err != nil {
		return fmt.Errorf("initialize PostgreSQL store: %w", err)
	}
	defer store.Close()
	sessions := arisstudy.NewSessionAuthenticator(store, *secureCookies)
	billingConfig := arisstudy.BillingConfig{
		Environment:   arisstudy.DeploymentEnvironment(*environment),
		Mode:          arisstudy.BillingMode(*billingMode),
		PublicURL:     resolvedBillingPublicURL(*environment, *publicURL, *addr),
		StripeAPIKey:  os.Getenv("STRIPE_SECRET_KEY"),
		PriceID:       os.Getenv("STRIPE_PRICE_ID"),
		WebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
	}
	billingContext, cancelBilling := context.WithTimeout(context.Background(), 20*time.Second)
	billing, err := arisstudy.NewBillingManager(billingContext, store, billingConfig)
	cancelBilling()
	if err != nil {
		return fmt.Errorf("configure billing: %w", err)
	}
	planner := arisstudy.LLMPlanner{Backend: backend, Model: *model, Effort: *effort, Logger: logger}
	service := arisstudy.NewService(store, planner)
	service.Sessions = sessions
	service.Billing = billing
	service.Authenticator = arisstudy.CompositeAuthenticator{sessions, authenticator}
	service.Evaluator = arisstudy.LLMAnswerEvaluator{Backend: backend, Model: *tutorModel, Effort: *tutorEffort, Logger: logger}
	service.Tutor = arisstudy.LLMTutor{
		Backend: backend, Model: *tutorModel, Effort: *tutorEffort,
		ReadingFeedbackEffort: *readingFeedbackEffort, Logger: logger,
	}
	freshItemAgent := arisstudy.LLMFreshItemAgent{
		Backend: backend, Model: *freshItemModel, Effort: *freshItemEffort, CWD: *freshItemCWD, Logger: logger,
	}
	service.Scaffolder = arisstudy.LLMProblemScaffolder{
		Backend: backend, Model: *freshItemModel, Effort: *freshItemEffort, CWD: *freshItemCWD, Logger: logger,
	}
	service.StudioGuide = arisstudy.LLMStudioGuide{Backend: backend, Model: *tutorModel, Effort: *tutorEffort, Logger: logger}
	service.ActivityAssessor = arisstudy.LLMActivityAssessor{Backend: backend, Model: *tutorModel, Effort: *tutorEffort, Logger: logger}
	if *freshItemRuntime {
		skill, skillErr := arisstudy.LoadGenerationSkill(*freshItemCWD, *freshItemSkill)
		if skillErr != nil {
			return fmt.Errorf("load runtime generation skill: %w", skillErr)
		}
		reviewModel := strings.TrimSpace(*freshItemReviewModel)
		if reviewModel == "" {
			reviewModel = strings.TrimSpace(*freshItemModel)
		}
		reviewEffort := strings.TrimSpace(*freshItemReviewEffort)
		if reviewEffort == "" {
			reviewEffort = strings.TrimSpace(*freshItemEffort)
		}
		evaluatorModel := strings.TrimSpace(*freshItemEvaluatorModel)
		if evaluatorModel == "" {
			evaluatorModel = reviewModel
		}
		runtime := arisstudy.FreshItemRuntime{
			Generator: freshItemAgent, Reviewer: freshItemAgent,
			EvaluatorFactory: func(model, effort string) arisstudy.AnswerEvaluator {
				return arisstudy.LLMAnswerEvaluator{Backend: backend, Model: model, Effort: effort, CWD: *freshItemCWD, Logger: logger}
			},
			Model: *freshItemModel, Effort: *freshItemEffort,
			ReviewModel: reviewModel, ReviewEffort: reviewEffort,
			EvaluatorModel: evaluatorModel, EvaluatorEffort: *freshItemEvaluatorEffort,
			Skill: skill, MinimumFreshItems: *freshItemMinimum, BatchSize: *freshItemBatch,
			MaxRounds: *freshItemMaxRounds, MaxAttempts: *freshItemMaxAttempts,
			JobTimeout: *freshItemTimeout, LeaseDuration: *freshItemTimeout + 15*time.Minute,
		}
		if runtimeErr := runtime.Validate(); runtimeErr != nil {
			return fmt.Errorf("configure runtime fresh-item generation: %w", runtimeErr)
		}
		service.FreshItems = &runtime
		logger.Infof("runtime fresh-item generation enabled author=%s/%s reviewer=%s/%s evaluator=%s/%s skill=%s@%s minimum=%d batch=%d",
			*freshItemModel, *freshItemEffort, reviewModel, reviewEffort, evaluatorModel,
			*freshItemEvaluatorEffort, skill.Name, skill.SHA256, *freshItemMinimum, *freshItemBatch)
	}
	service.Logger = logger
	service.DebugUI = *debugUI
	readingBundles, err := installReadingBundles(service, *greatWorksDir)
	if err != nil {
		return err
	}
	logger.Infof("Great Works library available root=%s authored_bundles=%d", *greatWorksDir, len(readingBundles))
	if *debugUI || *graphViewer {
		backendURL := "http://" + *addr
		viewer, viewerDone, err := startDevelopmentGraphViewer(backendURL)
		if err != nil {
			return err
		}
		defer stopDevelopmentProcess(viewer, viewerDone)
		service.GraphViewerURL = developmentGraphViewerURL
		logger.Infof("graph viewer: %s (backend %s)", developmentGraphViewerURL, backendURL)
	}
	logger.Infof("aris.study backend listening addr=http://%s database=postgresql courses=%s log_level=%s", *addr, *coursesDir, *logLevel)
	logger.Infof("LLM provider=%s planner_model=%s planner_effort=%s tutor_evaluator_model=%s tutor_evaluator_effort=%s", backend.Provider(), *model, *effort, *tutorModel, *tutorEffort)
	logger.Infof("debug UI enabled=%t", *debugUI)
	logger.Infof("authentication enabled cookie_secure=%t operational_config=%s", *secureCookies, *authConfig)
	logger.Infof("billing environment=%s mode=%s introductory_price=USD_10_per_month", billing.Environment(), billing.Mode())
	if !*secureCookies {
		logger.Warnf("session cookies are not Secure; use this setting only for loopback HTTP development")
	}
	if *webDir != "" {
		logger.Infof("frontend: http://%s directory=%s", *addr, *webDir)
	}
	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	return arisstudy.RunHTTP(ctx, *addr, service, *webDir)
}

func resolvedBillingPublicURL(environment, configured, addr string) string {
	configured = strings.TrimSpace(configured)
	if configured != "" {
		return configured
	}
	if strings.EqualFold(strings.TrimSpace(environment), string(arisstudy.EnvironmentDevelopment)) {
		return "http://" + strings.TrimSpace(addr)
	}
	return ""
}

func validateServeSecurity(addr string, secureCookies, debugUI bool) error {
	host, _, err := net.SplitHostPort(strings.TrimSpace(addr))
	if err != nil {
		return fmt.Errorf("invalid --addr %q: %w", addr, err)
	}
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	addressHost := host
	if zone := strings.LastIndex(addressHost, "%"); zone >= 0 {
		addressHost = addressHost[:zone]
	}
	loopback := host == "localhost"
	if ip := net.ParseIP(addressHost); ip != nil {
		loopback = ip.IsLoopback()
	}
	if debugUI && !loopback {
		return errors.New("--debug-ui exposes hidden answers and is restricted to a loopback --addr")
	}
	if !secureCookies && !loopback {
		return errors.New("non-loopback serving requires --secure-cookies; insecure session cookies are allowed only on loopback")
	}
	return nil
}

func tutorHarness(args []string) error {
	fs := flag.NewFlagSet("tutor-harness", flag.ExitOnError)
	llmFlags := addLLMProviderFlags(fs)
	trajectoryPath := fs.String("trajectory", "", "trajectory JSON file")
	modelsValue := fs.String("models", arisstudy.DefaultTutorModel, "comma-separated model IDs")
	effort := fs.String("effort", arisstudy.DefaultTutorEffort, "model reasoning effort")
	coursesDir := fs.String("courses", arisstudy.DefaultCourseRoot, "course graph directory")
	codexBin := fs.String("codex-bin", "codex", "codex executable")
	cwd := fs.String("cwd", "", "working directory for local model backends")
	out := fs.String("out", "tutor-comparison.html", "self-contained HTML report")
	jsonOut := fs.String("json-out", "", "machine-readable report; defaults beside HTML")
	timeout := fs.Duration("timeout", 30*time.Minute, "overall harness timeout")
	validateOnly := fs.Bool("validate-only", false, "validate trajectory and course references without calling a model")
	logLevel := fs.String("log-level", "info", "log level: debug, info, warn, error")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*trajectoryPath) == "" {
		return errors.New("usage: aris.study tutor-harness --trajectory trajectory.json --models model-a,model-b")
	}
	level, err := arisstudy.ParseLogLevel(*logLevel)
	if err != nil {
		return err
	}
	logger := arisstudy.NewLogger(level, os.Stderr)
	trajectory, err := arisstudy.LoadTutorTrajectory(*trajectoryPath)
	if err != nil {
		return fmt.Errorf("load tutor trajectory: %w", err)
	}
	store := arisstudy.NewStoreWithCourseRoot(".aris.study", *coursesDir)
	courses, err := store.LoadCourses()
	if err != nil {
		return err
	}
	course, ok := courses[trajectory.CourseID]
	if !ok {
		return fmt.Errorf("course %q not found beneath %s", trajectory.CourseID, *coursesDir)
	}
	if *validateOnly {
		if err := trajectory.Validate(course); err != nil {
			return err
		}
		fmt.Printf("valid tutor trajectory: %s (%d steps)\n", trajectory.Name, len(trajectory.Steps))
		return nil
	}
	backend, err := llmFlags.backend(*codexBin, *cwd, logger)
	if err != nil {
		return fmt.Errorf("configure LLM backend: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	report, err := arisstudy.RunTutorHarness(ctx, arisstudy.TutorHarnessConfig{
		Bin:        *codexBin,
		Backend:    backend,
		Models:     strings.Split(*modelsValue, ","),
		Effort:     *effort,
		CWD:        *cwd,
		Course:     course,
		Trajectory: trajectory,
		Logger:     logger,
	})
	if err != nil {
		return err
	}
	htmlReport, err := arisstudy.RenderTutorHarnessHTML(report)
	if err != nil {
		return err
	}
	jsonReport, err := arisstudy.MarshalTutorHarnessReport(report)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, htmlReport, 0o644); err != nil {
		return err
	}
	resolvedJSONOut := strings.TrimSpace(*jsonOut)
	if resolvedJSONOut == "" {
		extension := filepath.Ext(*out)
		resolvedJSONOut = strings.TrimSuffix(*out, extension) + ".json"
	}
	if err := os.WriteFile(resolvedJSONOut, append(jsonReport, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote tutor comparison %s\nwrote raw report %s\n", *out, resolvedJSONOut)
	return nil
}

func codexSmoke() error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := arisstudy.NewCodexAppServerClient("codex", "")
	if err := client.Start(ctx); err != nil {
		return err
	}
	defer client.Close()
	if err := client.Initialize(ctx); err != nil {
		return err
	}
	fmt.Println("codex app-server initialized")
	return nil
}
