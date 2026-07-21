package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"aris.study/pkg/arisstudy"
)

const defaultAPI = "http://127.0.0.1:8080"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		printUsage()
		return nil
	case "serve":
		return serve(args[1:])
	case "dev-serve":
		return devServe(args[1:])
	case "version":
		fmt.Println("aris.study 0.1.0")
		return nil
	case "codex-smoke":
		return codexSmoke()
	case "runtime-config":
		return runtimeConfig(args[1:])
	case "catalog":
		return catalog(args[1:])
	case "courses":
		return courses(args[1:])
	case "course":
		if len(args) < 2 {
			return fmt.Errorf("usage: aris.study course <course-id>")
		}
		return getJSON(args[2:], "/courses/"+args[1])
	case "add-course":
		return addCourse(args[1:])
	case "export-course":
		return exportCourse(args[1:])
	case "validate-course":
		return validateCourse(args[1:])
	case "validate-work":
		return validateWork(args[1:])
	case "add-work":
		return addWork(args[1:])
	case "validate-catalog":
		return validateCatalog(args[1:])
	case "generate-items":
		return generateItems(args[1:])
	case "compare-courses":
		return compareCourses(args[1:])
	case "tutor-harness":
		return tutorHarness(args[1:])
	case "learner-trajectory", "trajectory":
		return learnerTrajectoryCommand(args[1:])
	case "create-learner":
		return createLearner(args[1:])
	case "profile", "status":
		if len(args) < 2 {
			return fmt.Errorf("usage: aris.study status <learner-id>")
		}
		return status(args[2:], args[1])
	case "frontier":
		if len(args) < 3 {
			return fmt.Errorf("usage: aris.study frontier <learner-id> <course-id>")
		}
		return getJSON(args[3:], fmt.Sprintf("/learners/%s/courses/%s/frontier", args[1], args[2]))
	case "reviews":
		if len(args) < 3 {
			return fmt.Errorf("usage: aris.study reviews <learner-id> <course-id>")
		}
		return getJSON(args[3:], fmt.Sprintf("/learners/%s/courses/%s/reviews", args[1], args[2]))
	case "generate-queue":
		return generateQueue(args[1:])
	case "queue":
		fmt.Fprintln(os.Stderr, "queue was renamed to generate-queue")
		return generateQueue(args[1:])
	case "recent":
		if len(args) < 3 {
			return fmt.Errorf("usage: aris.study recent <learner-id> <course-id>")
		}
		return recent(args[3:], args[1], args[2])
	case "next":
		return next(args[1:])
	case "diagnostic", "start-diagnostic":
		return startDiagnostic(args[1:])
	case "progress":
		return updateProgress(args[1:])
	case "answer":
		return answer(args[1:])
	case "debug-skip", "debug-skip-problem":
		return debugSkipProblem(args[1:])
	case "ask":
		return ask(args[1:])
	case "ask-general":
		return askGeneral(args[1:])
	case "report", "report-page":
		return reportPage(args[1:])
	case "debug-node":
		return debugNode(args[1:])
	case "debug-review", "start-debug-review":
		return startDebugReview(args[1:])
	case "media":
		return fetchMedia(args[1:])
	case "finish":
		return finish(args[1:])
	case "work":
		return work(args[1:])
	case "work-one":
		return workOne(args[1:])
	case "work-one-question":
		return workOneQuestion(args[1:])
	case "events":
		if len(args) < 2 {
			return getJSON(args[1:], "/events")
		}
		return getJSON(args[2:], "/learners/"+args[1]+"/events")
	case "content-analytics":
		return contentAnalytics(args[1:])
	case "content-signals":
		return contentSignals(args[1:])
	case "content-report":
		return changeContentReport(args[1:])
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func contentAnalytics(args []string) error {
	fs := flag.NewFlagSet("content-analytics", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	course := fs.String("course", "", "course id")
	node := fs.String("node", "", "node id")
	kp := fs.String("kp", "", "knowledge point id")
	problem := fs.String("problem", "", "problem id")
	version := fs.String("version", "", "content version fingerprint")
	minExposures := fs.Int("min-exposures", 0, "minimum learner exposures")
	limit := fs.Int("limit", 200, "maximum rows")
	if err := fs.Parse(args); err != nil {
		return err
	}
	values := url.Values{}
	setQueryValue(values, "course", *course)
	setQueryValue(values, "node", *node)
	setQueryValue(values, "knowledge_point", *kp)
	setQueryValue(values, "problem", *problem)
	setQueryValue(values, "content_version", *version)
	values.Set("min_exposures", fmt.Sprint(*minExposures))
	values.Set("limit", fmt.Sprint(*limit))
	return requestJSON(http.MethodGet, *api, "/analytics/content?"+values.Encode(), nil)
}

func contentSignals(args []string) error {
	fs := flag.NewFlagSet("content-signals", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	kind := fs.String("kind", "", "tutor_chat or reported_error")
	course := fs.String("course", "", "course id")
	status := fs.String("status", "", "report status")
	version := fs.String("version", "", "content version fingerprint")
	limit := fs.Int("limit", 100, "maximum rows")
	if err := fs.Parse(args); err != nil {
		return err
	}
	values := url.Values{}
	setQueryValue(values, "kind", *kind)
	setQueryValue(values, "course", *course)
	setQueryValue(values, "status", *status)
	setQueryValue(values, "content_version", *version)
	values.Set("limit", fmt.Sprint(*limit))
	return requestJSON(http.MethodGet, *api, "/analytics/signals?"+values.Encode(), nil)
}

func changeContentReport(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: aris.study content-report <report-id> --status resolved --resolution text")
	}
	reportID := args[0]
	fs := flag.NewFlagSet("content-report", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	status := fs.String("status", "", "open, investigating, resolved, or dismissed")
	resolution := fs.String("resolution", "", "resolution note")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]string{"status": *status, "resolution": *resolution})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPatch, *api, "/content-reports/"+url.PathEscape(reportID), body)
}

func setQueryValue(values url.Values, name, value string) {
	if strings.TrimSpace(value) != "" {
		values.Set(name, value)
	}
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	llmFlags := addLLMProviderFlags(fs)
	addr := fs.String("addr", "127.0.0.1:8080", "HTTP listen address")
	data := fs.String("data", ".aris.study", "data directory")
	coursesDir := fs.String("courses", "course-graphs", "course graph directory")
	greatWorksDir := fs.String("great-works", "great-works", "Great Works reading bundle directory; empty disables authored bundle discovery")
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
	freshItemCWD := fs.String("fresh-item-cwd", ".", "working directory for runtime skill resolution and local model backends")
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
	store := arisstudy.NewStoreWithCourseRoot(*data, *coursesDir)
	sessions := arisstudy.NewSessionAuthenticator(store, *secureCookies)
	planner := arisstudy.LLMPlanner{Backend: backend, Model: *model, Effort: *effort, Logger: logger}
	service := arisstudy.NewService(store, planner)
	service.Sessions = sessions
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
	if err := service.EnsureExampleLibrary(); err != nil {
		return fmt.Errorf("install built-in example library: %w", err)
	}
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
	logger.Infof("aris.study backend listening addr=http://%s data=%s courses=%s log_level=%s", *addr, *data, *coursesDir, *logLevel)
	logger.Infof("LLM provider=%s planner_model=%s planner_effort=%s tutor_evaluator_model=%s tutor_evaluator_effort=%s", backend.Provider(), *model, *effort, *tutorModel, *tutorEffort)
	logger.Infof("debug UI enabled=%t", *debugUI)
	logger.Infof("authentication enabled cookie_secure=%t operational_config=%s", *secureCookies, *authConfig)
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
	coursesDir := fs.String("courses", "course-graphs", "course graph directory")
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

func addCourse(args []string) error {
	fs := flag.NewFlagSet("add-course", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	file := fs.String("file", "", "course JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("usage: aris.study add-course --file <course.json>")
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, "/courses", data)
}

func exportCourse(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: aris.study export-course <course-id> [--out course.json] [--data dir]")
	}
	courseID := arisstudy.ID(args[0])
	fs := flag.NewFlagSet("export-course", flag.ExitOnError)
	dataDir := fs.String("data", ".aris.study", "data directory for local JSON courses")
	coursesDir := fs.String("courses", "course-graphs", "course graph directory")
	out := fs.String("out", "", "output file; stdout when omitted")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	store := arisstudy.NewStoreWithCourseRoot(*dataDir, *coursesDir)
	courses, err := store.LoadCourses()
	if err != nil {
		return err
	}
	course, ok := courses[courseID]
	if !ok {
		return fmt.Errorf("course %q not found", courseID)
	}
	return writeCourseJSON(course, *out)
}

func validateCourse(args []string) error {
	fs := flag.NewFlagSet("validate-course", flag.ExitOnError)
	file := fs.String("file", "", "course JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("usage: aris.study validate-course --file course.json")
	}
	course, err := arisstudy.LoadCourseFile(*file)
	if err != nil {
		return err
	}
	printCourseStats("course", course)
	return nil
}

func validateCatalog(args []string) error {
	fs := flag.NewFlagSet("validate-catalog", flag.ExitOnError)
	coursesDir := fs.String("courses", "course-graphs", "course graph directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	courses, err := arisstudy.LoadCourseCatalog(*coursesDir)
	if err != nil {
		return err
	}
	nodes, internalEdges, crossCourseEdges := 0, 0, 0
	for _, course := range courses {
		nodes += len(course.Nodes)
		for _, edge := range course.CapabilityEdges {
			if edge.From.CourseID == edge.To.CourseID {
				internalEdges++
			} else {
				crossCourseEdges++
			}
		}
	}
	fmt.Printf("valid course catalog: %d course(s), %d node(s), %d internal capability edge(s), %d cross-course capability edge(s)\n", len(courses), nodes, internalEdges, crossCourseEdges)
	if _, statErr := os.Stat(arisstudy.CatalogManifestPath(*coursesDir)); statErr == nil {
		manifest, manifestErr := arisstudy.LoadCourseCatalogManifest(*coursesDir)
		if manifestErr != nil {
			return manifestErr
		}
		published, alpha := 0, 0
		for _, release := range manifest.Releases {
			switch release.Status {
			case arisstudy.CourseReleasePublished:
				published++
			case arisstudy.CourseReleaseAlpha:
				alpha++
			}
		}
		fmt.Printf("release manifest: %d published, %d alpha; canonical builder %s\n", published, alpha, manifest.CanonicalBuilder)
	}
	return nil
}

func compareCourses(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study compare-courses <baseline.json> <candidate.json>")
	}
	left, err := arisstudy.LoadCourseFile(args[0])
	if err != nil {
		return fmt.Errorf("load baseline: %w", err)
	}
	right, err := arisstudy.LoadCourseFile(args[1])
	if err != nil {
		return fmt.Errorf("load candidate: %w", err)
	}
	printCourseStats("baseline", left)
	printCourseStats("candidate", right)
	fmt.Println()
	printIDDiff("nodes only in baseline", nodeIDs(left), nodeIDs(right))
	printIDDiff("nodes only in candidate", nodeIDs(right), nodeIDs(left))
	printCapabilityEdgeDiff("capability edges only in baseline", left.CapabilityEdges, right.CapabilityEdges)
	printCapabilityEdgeDiff("capability edges only in candidate", right.CapabilityEdges, left.CapabilityEdges)
	return nil
}

func writeCourseJSON(course arisstudy.Course, out string) error {
	if _, err := arisstudy.NewGraph(course); err != nil {
		return err
	}
	data, err := json.MarshalIndent(course, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if out == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	dir := filepath.Dir(out)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(out, data, 0o644)
}

func printCourseStats(label string, course arisstudy.Course) {
	graph, err := arisstudy.NewGraph(course)
	if err != nil {
		fmt.Printf("%s: invalid: %v\n", label, err)
		return
	}
	problemTypes := map[arisstudy.ProblemType]int{}
	knowledgePoints := 0
	problems := 0
	for _, node := range course.Nodes {
		knowledgePoints += len(node.KnowledgePoints)
		for _, kp := range node.KnowledgePoints {
			problems += len(kp.Problems)
			for _, problem := range kp.Problems {
				problemTypes[problem.Type]++
			}
		}
	}
	edgeCounts := map[arisstudy.EdgeKind]int{}
	for _, edge := range course.CapabilityEdges {
		edgeCounts[edge.Kind]++
	}
	crossCourseEdges := 0
	for _, edge := range course.CapabilityEdges {
		if edge.From.CourseID != edge.To.CourseID {
			crossCourseEdges++
		}
	}
	fmt.Printf("%s: %s %q nodes=%d capabilities=%d knowledge_points=%d problems=%d capability_edges=%d cross_course_edges=%d roots=%s\n",
		label, course.ID, course.Title, len(course.Nodes), len(course.Capabilities), knowledgePoints, problems, len(course.CapabilityEdges), crossCourseEdges, joinIDs(graph.Roots()))
	fmt.Printf("  problem_types: multiple_choice=%d written=%d other=%d\n",
		problemTypes[arisstudy.ProblemMultipleChoice], problemTypes[arisstudy.ProblemWritten], problems-problemTypes[arisstudy.ProblemMultipleChoice]-problemTypes[arisstudy.ProblemWritten])
	fmt.Printf("  edge_types: prerequisite=%d association=%d encompassing=%d other=%d\n",
		edgeCounts[arisstudy.EdgePrerequisite], edgeCounts[arisstudy.EdgeAssociation], edgeCounts[arisstudy.EdgeEncompassing], len(course.CapabilityEdges)-edgeCounts[arisstudy.EdgePrerequisite]-edgeCounts[arisstudy.EdgeAssociation]-edgeCounts[arisstudy.EdgeEncompassing])
}

func printCapabilityEdgeDiff(label string, left, right []arisstudy.CapabilityEdge) {
	rightSet := map[string]bool{}
	for _, edge := range right {
		rightSet[capabilityEdgeLabel(edge)] = true
	}
	var out []string
	for _, edge := range left {
		key := capabilityEdgeLabel(edge)
		if !rightSet[key] {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	fmt.Printf("%s: %s\n", label, strings.Join(out, ", "))
}

func capabilityEdgeLabel(edge arisstudy.CapabilityEdge) string {
	return fmt.Sprintf("%s -> %s [%s:%s]", edge.From.QualifiedID(), edge.To.QualifiedID(), edge.Kind, edge.MinimumLevel)
}

func nodeIDs(course arisstudy.Course) []arisstudy.ID {
	ids := make([]arisstudy.ID, 0, len(course.Nodes))
	for _, node := range course.Nodes {
		ids = append(ids, node.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func printIDDiff(label string, left, right []arisstudy.ID) {
	rightSet := map[arisstudy.ID]bool{}
	for _, id := range right {
		rightSet[id] = true
	}
	var out []arisstudy.ID
	for _, id := range left {
		if !rightSet[id] {
			out = append(out, id)
		}
	}
	fmt.Printf("%s: %s\n", label, joinIDs(out))
}

func courses(args []string) error {
	fs := flag.NewFlagSet("courses", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	data, err := requestBytes(http.MethodGet, *api, "/courses", nil)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	var courses []arisstudy.Course
	if err := json.Unmarshal(data, &courses); err != nil {
		return err
	}
	for _, course := range courses {
		fmt.Printf("%s\t%s\tnodes=%d\tcapability_edges=%d\n", course.ID, course.Title, len(course.Nodes), len(course.CapabilityEdges))
	}
	return nil
}

func status(args []string, learnerID string) error {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	data, err := requestBytes(http.MethodGet, *api, "/learners/"+learnerID, nil)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	var profile arisstudy.LearnerProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return err
	}
	printProfile(profile)
	return nil
}

func printProfile(profile arisstudy.LearnerProfile) {
	fmt.Printf("learner: %s\n", profile.LearnerID)
	fmt.Printf("ready_to_layer: %s\n", joinIDs(readyCapabilityIDs(profile)))
	fmt.Printf("conditional_placement: %s\n", joinIDs(placementHypothesisIDs(profile)))
	fmt.Printf("rewards: xp=%d streak=%d longest=%d", profile.Rewards.ExperiencePoints, profile.Rewards.CurrentStreak, profile.Rewards.LongestStreak)
	if profile.Rewards.LastPracticeDate != "" {
		fmt.Printf(" last_practice=%s", profile.Rewards.LastPracticeDate)
	}
	fmt.Println()
	if len(profile.Diagnostics) > 0 {
		fmt.Println("diagnostics:")
		courseIDs := make([]string, 0, len(profile.Diagnostics))
		for courseID := range profile.Diagnostics {
			courseIDs = append(courseIDs, string(courseID))
		}
		sort.Strings(courseIDs)
		for _, courseID := range courseIDs {
			diagnostic := profile.Diagnostics[arisstudy.ID(courseID)]
			fmt.Printf("  %s status=%s answered=%d/%d tested=%d passed=%d\n",
				courseID, diagnostic.Status, diagnostic.QuestionsAnswered, diagnostic.MaxQuestions,
				len(diagnostic.Tested), trueCount(diagnostic.Passed))
		}
	}
	inProgress := inProgressRecords(profile)
	if len(inProgress) > 0 {
		fmt.Println("in_progress:")
		for _, item := range inProgress {
			fmt.Printf("  %s evidence=%d confidence=%.2f acquisition=%.2f\n", item.id, item.record.EvidenceCount, item.record.Confidence, item.record.Acquisition)
		}
	}
	scheduled := 0
	for _, state := range profile.CapabilityState {
		if !state.NextReviewAt.IsZero() {
			scheduled++
		}
	}
	fmt.Printf("capability_reviews: %d scheduled\n", scheduled)
	if scheduled > 0 {
		var ids []string
		for id, state := range profile.CapabilityState {
			if !state.NextReviewAt.IsZero() {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		for _, id := range ids {
			state := profile.CapabilityState[id]
			fmt.Printf("  %s due=%s reviews=%d lapses=%d\n", id, state.NextReviewAt.Format(time.RFC3339), state.SuccessfulReviews, state.ReviewLapses)
		}
	}
	if len(profile.Queues) > 0 {
		fmt.Println("queues:")
		var ids []string
		for id := range profile.Queues {
			ids = append(ids, string(id))
		}
		sort.Strings(ids)
		for _, id := range ids {
			q := profile.Queues[arisstudy.ID(id)]
			fmt.Printf("  %s session=%s seed=%d items=%d planner=%s\n", id, q.SessionID, q.Seed, len(q.Items), q.AgentTrace.Provider)
		}
	}
	if len(profile.Remediations) > 0 {
		fmt.Println("remediations:")
		var ids []string
		for id := range profile.Remediations {
			ids = append(ids, string(id))
		}
		sort.Strings(ids)
		for _, id := range ids {
			remediation := profile.Remediations[arisstudy.ID(id)]
			completed := 0
			for _, done := range remediation.CompletedPrerequisites {
				if done {
					completed++
				}
			}
			fmt.Printf("  %s status=%s target=%s/%s prerequisites=%d/%d retests=%d outcome=%q\n",
				id, remediation.Status, remediation.Target.CourseID, remediation.Target.NodeID,
				completed, len(remediation.Prerequisites), remediation.RetestAttempts, remediation.LastOutcome)
		}
	}
}

func trueCount(values map[arisstudy.ID]bool) int {
	count := 0
	for _, value := range values {
		if value {
			count++
		}
	}
	return count
}

func generateQueue(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study generate-queue <learner-id> <course-id> [--seed N] [--max N]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("generate-queue", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	seed := fs.Int64("seed", 0, "session seed; generated and logged when omitted")
	maxItems := fs.Int("max", 5, "maximum queue items")
	raw := fs.Bool("json", false, "print raw JSON including agent trace")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	body, err := json.Marshal(arisstudy.PlanQueueOptions{Seed: *seed, MaxItems: *maxItems})
	if err != nil {
		return err
	}
	data, err := requestBytes(http.MethodPost, *api, fmt.Sprintf("/learners/%s/courses/%s/generate-queue", learnerID, courseID), body)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	return printQueue(data)
}

func recent(args []string, learnerID, courseID string) error {
	fs := flag.NewFlagSet("recent", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	raw := fs.Bool("json", false, "print raw JSON including agent trace")
	if err := fs.Parse(args); err != nil {
		return err
	}
	data, err := requestBytes(http.MethodGet, *api, fmt.Sprintf("/learners/%s/courses/%s/recent", learnerID, courseID), nil)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	return printQueue(data)
}

func next(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study next <learner-id> <course-id>")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("next", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	item, data, err := fetchNextWorkItem(*api, learnerID, courseID)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	printWorkItem(item)
	return nil
}

func answer(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study answer <learner-id> <course-id> --node id --kp id --problem id --answer text [--session id] [--queue id]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("answer", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	queueID := fs.String("queue", "", "queue id for current work item")
	nodeID := fs.String("node", "", "lesson node id")
	kpID := fs.String("kp", "", "knowledge point id")
	problemID := fs.String("problem", "", "problem id")
	answerText := fs.String("answer", "", "answer text, or '-' to read stdin")
	sessionID := fs.String("session", "", "session id")
	durationMS := fs.Int64("duration-ms", 0, "time spent on the problem in milliseconds")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if *nodeID == "" || *kpID == "" || *problemID == "" {
		return fmt.Errorf("answer requires --node, --kp, and --problem")
	}
	answer := *answerText
	if answer == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		answer = string(data)
	}
	if strings.TrimSpace(answer) == "" {
		return fmt.Errorf("answer requires --answer text, or --answer - with stdin")
	}
	submission := arisstudy.AnswerSubmission{
		SessionID:        arisstudy.ID(*sessionID),
		QueueID:          arisstudy.ID(*queueID),
		NodeID:           arisstudy.ID(*nodeID),
		KnowledgePointID: arisstudy.ID(*kpID),
		ProblemID:        arisstudy.ID(*problemID),
		Answer:           answer,
		DurationMS:       *durationMS,
	}
	evaluation, data, err := submitAnswer(*api, learnerID, courseID, submission)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	printEvaluation(evaluation)
	return nil
}

func ask(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study ask <learner-id> <course-id> --node id --question text [--screen N]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	nodeID := fs.String("node", "", "lesson node id")
	queueID := fs.String("queue", "", "queue id")
	sessionID := fs.String("session", "", "session id")
	screenIndex := fs.Int("screen", 0, "current work screen index")
	questionText := fs.String("question", "", "question text, or '-' to read stdin")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	question := *questionText
	if question == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		question = string(data)
	}
	if strings.TrimSpace(question) == "" {
		return fmt.Errorf("ask requires --question text, or --question - with stdin")
	}
	if *nodeID == "" {
		return fmt.Errorf("ask requires --node id; ask is only available on lesson screens")
	}
	answer, err := askTutor(*api, learnerID, courseID, arisstudy.TutorQuestion{
		SessionID:   arisstudy.ID(*sessionID),
		QueueID:     arisstudy.ID(*queueID),
		NodeID:      arisstudy.ID(*nodeID),
		ScreenIndex: *screenIndex,
		Question:    question,
	})
	if err != nil {
		return err
	}
	if *raw {
		data, err := json.Marshal(answer)
		if err != nil {
			return err
		}
		return printJSON(data)
	}
	fmt.Printf("tutor: %s\n", answer.Answer)
	return nil
}

func finish(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: aris.study finish <learner-id> <course-id> <node-id> [--type lesson|review|remedy|retest] --correct N --total N")
	}
	learnerID, courseID, nodeID := args[0], args[1], args[2]
	fs := flag.NewFlagSet("finish", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	itemType := fs.String("type", string(arisstudy.QueueLesson), "queue item type: lesson, review, remedy, retest")
	correct := fs.Int("correct", 1, "correct answers")
	total := fs.Int("total", 1, "total answers")
	sessionID := fs.String("session", "", "session id")
	lookedUp := fs.Bool("looked-up", false, "learner used reference material")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[3:]); err != nil {
		return err
	}
	item := arisstudy.QueueItem{Type: arisstudy.QueueItemType(*itemType), NodeID: arisstudy.ID(nodeID)}
	profile, data, err := finishWorkItemWithLookup(*api, learnerID, courseID, arisstudy.ID(*sessionID), item, *correct, *total, *lookedUp)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	printProfile(profile)
	return nil
}

func work(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study work <learner-id> <course-id> [--seed N] [--max N]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("work", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	seed := fs.Int64("seed", 0, "session seed used if a queue must be planned")
	maxItems := fs.Int("max", 5, "maximum queue items if a queue must be planned")
	autoQueue := fs.Bool("auto-queue", true, "plan a queue when none is actionable")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	item, err := loadWorkItem(*api, learnerID, courseID, *seed, *maxItems, *autoQueue, true)
	if err != nil {
		return err
	}
	return runWorkItem(*api, learnerID, courseID, item, bufio.NewReader(os.Stdin))
}

func workOne(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study work-one <learner-id> <course-id> [answer]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("work-one", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	seed := fs.Int64("seed", 0, "session seed used if a queue must be planned")
	maxItems := fs.Int("max", 5, "maximum queue items if a queue must be planned")
	autoQueue := fs.Bool("auto-queue", true, "plan a queue when none is actionable")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	answerText := strings.Join(fs.Args(), " ")
	item, err := loadWorkItem(*api, learnerID, courseID, *seed, *maxItems, *autoQueue, false)
	if err != nil {
		return err
	}
	return runWorkOne(*api, learnerID, courseID, item, answerText)
}

func workOneQuestion(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: aris.study work-one-question <learner-id> <course-id> <question>")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("work-one-question", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	seed := fs.Int64("seed", 0, "session seed used if a queue must be planned")
	maxItems := fs.Int("max", 5, "maximum queue items if a queue must be planned")
	autoQueue := fs.Bool("auto-queue", true, "plan a queue when none is actionable")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	questionText := strings.Join(fs.Args(), " ")
	if strings.TrimSpace(questionText) == "" {
		return fmt.Errorf("usage: aris.study work-one-question <learner-id> <course-id> <question>")
	}
	item, err := loadWorkItem(*api, learnerID, courseID, *seed, *maxItems, *autoQueue, false)
	if err != nil {
		return err
	}
	return runWorkOneQuestion(*api, learnerID, courseID, item, questionText)
}

func loadWorkItem(api, learnerID, courseID string, seed int64, maxItems int, autoQueue, printPlan bool) (arisstudy.WorkItem, error) {
	item, _, err := fetchNextWorkItem(api, learnerID, courseID)
	if err != nil && autoQueue && canAutoQueue(err) {
		queue, _, planErr := planQueue(api, learnerID, courseID, seed, maxItems)
		if planErr != nil {
			return arisstudy.WorkItem{}, planErr
		}
		if printPlan {
			fmt.Printf("planned queue: %s session=%s seed=%d items=%d\n", queue.ID, queue.SessionID, queue.Seed, len(queue.Items))
		}
		item, _, err = fetchNextWorkItem(api, learnerID, courseID)
	}
	return item, err
}

func getJSON(args []string, path string) error {
	fs := flag.NewFlagSet("get", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return requestJSON(http.MethodGet, *api, path, nil)
}

func postJSON(args []string, path string, body []byte) error {
	fs := flag.NewFlagSet("post", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, path, body)
}

func createLearner(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aris.study create-learner <username> <password-or-sha256> [--raw-password] [--api URL]")
	}
	fs := flag.NewFlagSet("create-learner", flag.ContinueOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	rawPassword := fs.Bool("raw-password", false, "SHA-256 hash the password before sending it")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: aris.study create-learner <username> <password-or-sha256> [--raw-password] [--api URL]")
	}
	passwordHash := args[1]
	if *rawPassword {
		digest := sha256.Sum256([]byte(passwordHash))
		passwordHash = hex.EncodeToString(digest[:])
	}
	payload, err := json.Marshal(map[string]string{
		"username": args[0], "password_hash": passwordHash,
	})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, "/admin/learners", payload)
}

func requestJSON(method, api, path string, body []byte) error {
	data, err := requestBytes(method, api, path, body)
	if err != nil {
		return err
	}
	return printJSON(data)
}

func requestBytes(method, api, path string, body []byte) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, api+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token := strings.TrimSpace(os.Getenv("ARIS_STUDY_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if method != http.MethodGet && method != http.MethodHead {
		keyBytes := make([]byte, 16)
		if _, err := rand.Read(keyBytes); err != nil {
			return nil, fmt.Errorf("generate idempotency key: %w", err)
		}
		req.Header.Set("Idempotency-Key", hex.EncodeToString(keyBytes))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("%s: %s", resp.Status, bytes.TrimSpace(data))
	}
	return data, nil
}

func printJSON(data []byte) error {
	var pretty bytes.Buffer
	if json.Valid(data) {
		if err := json.Indent(&pretty, data, "", "  "); err == nil {
			fmt.Println(pretty.String())
			return nil
		}
	}
	fmt.Print(string(data))
	return nil
}

func printQueue(data []byte) error {
	var queue arisstudy.LessonQueue
	if err := json.Unmarshal(data, &queue); err != nil {
		return err
	}
	fmt.Printf("queue: %s course=%s session=%s seed=%d planner=%s\n", queue.ID, queue.CourseID, queue.SessionID, queue.Seed, queue.AgentTrace.Provider)
	for i, item := range queue.Items {
		fmt.Printf("%d. %s %s", i+1, item.Type, item.NodeID)
		if len(item.ReviewOf) > 0 {
			fmt.Printf(" review_of=%s", joinCapabilityRefs(item.ReviewOf))
		}
		if item.Reason != "" {
			fmt.Printf(" - %s", item.Reason)
		}
		fmt.Println()
	}
	return nil
}

func planQueue(api, learnerID, courseID string, seed int64, maxItems int) (arisstudy.LessonQueue, []byte, error) {
	body, err := json.Marshal(arisstudy.PlanQueueOptions{Seed: seed, MaxItems: maxItems})
	if err != nil {
		return arisstudy.LessonQueue{}, nil, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/generate-queue", learnerID, courseID), body)
	if err != nil {
		return arisstudy.LessonQueue{}, nil, err
	}
	var queue arisstudy.LessonQueue
	if err := json.Unmarshal(data, &queue); err != nil {
		return arisstudy.LessonQueue{}, nil, err
	}
	return queue, data, nil
}

func fetchNextWorkItem(api, learnerID, courseID string) (arisstudy.WorkItem, []byte, error) {
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/next", learnerID, courseID), nil)
	if err != nil {
		return arisstudy.WorkItem{}, nil, err
	}
	var item arisstudy.WorkItem
	if err := json.Unmarshal(data, &item); err != nil {
		return arisstudy.WorkItem{}, nil, err
	}
	return item, data, nil
}

func submitAnswer(api, learnerID, courseID string, submission arisstudy.AnswerSubmission) (arisstudy.AnswerEvaluation, []byte, error) {
	body, err := json.Marshal(submission)
	if err != nil {
		return arisstudy.AnswerEvaluation{}, nil, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/answer", learnerID, courseID), body)
	if err != nil {
		return arisstudy.AnswerEvaluation{}, nil, err
	}
	var evaluation arisstudy.AnswerEvaluation
	if err := json.Unmarshal(data, &evaluation); err != nil {
		return arisstudy.AnswerEvaluation{}, nil, err
	}
	return evaluation, data, nil
}

func finishWorkItem(api, learnerID, courseID string, sessionID arisstudy.ID, item arisstudy.QueueItem, correct, total int) (arisstudy.LearnerProfile, []byte, error) {
	return finishWorkItemWithLookup(api, learnerID, courseID, sessionID, item, correct, total, false)
}

func finishWorkItemWithLookup(api, learnerID, courseID string, sessionID arisstudy.ID, item arisstudy.QueueItem, correct, total int, lookedUp bool) (arisstudy.LearnerProfile, []byte, error) {
	body, err := json.Marshal(map[string]any{
		"session_id": sessionID,
		"item":       item,
		"correct":    correct,
		"total":      total,
		"looked_up":  lookedUp,
	})
	if err != nil {
		return arisstudy.LearnerProfile{}, nil, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/finish", learnerID, courseID), body)
	if err != nil {
		return arisstudy.LearnerProfile{}, nil, err
	}
	var profile arisstudy.LearnerProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return arisstudy.LearnerProfile{}, nil, err
	}
	return profile, data, nil
}

func recordWorkProgress(api, learnerID, courseID string, update arisstudy.WorkProgressUpdate) error {
	body, err := json.Marshal(update)
	if err != nil {
		return err
	}
	_, err = requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/progress", learnerID, courseID), body)
	return err
}

func askTutor(api, learnerID, courseID string, question arisstudy.TutorQuestion) (arisstudy.TutorAnswer, error) {
	body, err := json.Marshal(question)
	if err != nil {
		return arisstudy.TutorAnswer{}, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/ask", learnerID, courseID), body)
	if err != nil {
		return arisstudy.TutorAnswer{}, err
	}
	var answer arisstudy.TutorAnswer
	if err := json.Unmarshal(data, &answer); err != nil {
		return arisstudy.TutorAnswer{}, err
	}
	return answer, nil
}

func printWorkItem(work arisstudy.WorkItem) {
	fmt.Printf("queue: %s course=%s session=%s seed=%d\n", work.Queue.ID, work.Queue.CourseID, work.Queue.SessionID, work.Queue.Seed)
	fmt.Printf("item: %s %s", work.Item.Type, work.Item.NodeID)
	if work.Item.Reason != "" {
		fmt.Printf(" - %s", work.Item.Reason)
	}
	fmt.Println()
	fmt.Printf("\n%s\n", work.Node.Title)
	if work.Node.Summary != "" {
		fmt.Printf("%s\n", work.Node.Summary)
	}
	for i, kp := range work.Node.KnowledgePoints {
		fmt.Printf("\n%d. %s\n", i+1, kp.Title)
		fmt.Printf("Exposition: %s\n", kp.Exposition)
		fmt.Printf("Example: %s\n", kp.Example)
		for j, problem := range kp.Problems {
			printProblem(j+1, problem)
		}
	}
}

type workScreenKind string

const (
	workScreenLesson  workScreenKind = "lesson"
	workScreenExample workScreenKind = "example"
	workScreenProblem workScreenKind = "problem"
)

type workScreen struct {
	kind          workScreenKind
	kpIndex       int
	exampleIndex  int
	problemIndex  int
	problemNumber int
}

func runWorkItem(api, learnerID, courseID string, work arisstudy.WorkItem, reader *bufio.Reader) error {
	screens := buildWorkScreens(work.Node, work.Item.Type != arisstudy.QueueLesson)
	if len(screens) == 0 {
		profile, _, err := finishWorkItem(api, learnerID, courseID, work.Queue.SessionID, work.Item, 0, 0)
		if err != nil {
			return err
		}
		fmt.Printf("finished: %s %s satisfactory=0/0\n", work.Item.Type, work.Item.NodeID)
		printProfile(profile)
		return nil
	}
	screenIndex := work.Position.ScreenIndex
	if screenIndex < 0 || screenIndex >= len(screens) {
		screenIndex = 0
	}
	totalProblems := countProblemScreens(screens)
	lookedUp := false
	screenStartedAt := time.Now()
	for {
		screen := screens[screenIndex]
		printWorkScreen(work, screenIndex, len(screens), screen)
		fmt.Print("command> ")
		input, err := readAnswer(reader)
		if err != nil {
			return err
		}
		command := strings.TrimSpace(input)
		switch command {
		case "", "help":
			printWorkHelp(screen.kind, work.Item.Type)
		case "q", "quit", "exit", ":quit":
			fmt.Println("saved position; exiting work")
			return nil
		case "b", "back":
			if screenIndex == 0 {
				fmt.Println("already at first screen")
				continue
			}
			screenIndex--
			if err := saveWorkScreen(api, learnerID, courseID, work, screenIndex); err != nil {
				return err
			}
			screenStartedAt = time.Now()
		case "n", "next":
			if screen.kind == workScreenProblem && !workProblemCompleted(work, screen) {
				fmt.Println("answer this problem satisfactorily before moving on")
				continue
			}
			nextIndex := screenIndex + 1
			if nextIndex >= len(screens) {
				return finishCurrentWorkItemWithLookup(api, learnerID, courseID, work, totalProblems, lookedUp)
			}
			screenIndex = nextIndex
			if err := saveWorkScreen(api, learnerID, courseID, work, screenIndex); err != nil {
				return err
			}
			screenStartedAt = time.Now()
		case "a", "?", "ask":
			if screen.kind == workScreenProblem {
				fmt.Println("ask is only available on lesson screens; go back to the lesson screen for clarification")
				continue
			}
			if err := runTutorAsk(api, learnerID, courseID, work, screenIndex, reader); err != nil {
				return err
			}
		case "ref", "reference":
			if screen.kind != workScreenProblem || (work.Item.Type != arisstudy.QueueReview && work.Item.Type != arisstudy.QueueRemedy) {
				fmt.Println("reference is available on review and remediation problem screens")
				continue
			}
			lookedUp = true
			printWorkReference(work.Node.KnowledgePoints[screen.kpIndex])
		case "r", "report":
			if err := runWorkReport(api, learnerID, courseID, work, screenIndex, screen, reader); err != nil {
				return err
			}
		case "skip", "debug-skip":
			if screen.kind != workScreenProblem {
				fmt.Println("debug skip is only available on problem screens")
				continue
			}
			if workProblemCompleted(work, screen) {
				fmt.Println("problem is already complete")
				continue
			}
			kp := work.Node.KnowledgePoints[screen.kpIndex]
			problem := kp.Problems[screen.problemIndex]
			evaluation, err := submitDebugSkip(api, learnerID, courseID, arisstudy.AnswerSubmission{
				SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
				KnowledgePointID: kp.ID, ProblemID: problem.ID, DurationMS: maxDurationMS(screenStartedAt),
			})
			if err != nil {
				return err
			}
			printEvaluation(evaluation)
			markWorkProblemCompleted(&work, kp.ID, problem.ID)
			nextIndex := screenIndex + 1
			if nextIndex >= len(screens) {
				return finishCurrentWorkItemWithLookup(api, learnerID, courseID, work, totalProblems, lookedUp)
			}
			screenIndex = nextIndex
			if err := saveWorkScreen(api, learnerID, courseID, work, screenIndex); err != nil {
				return err
			}
			screenStartedAt = time.Now()
		default:
			if screen.kind != workScreenProblem {
				fmt.Println("use next, back, ask, or quit")
				continue
			}
			kp := work.Node.KnowledgePoints[screen.kpIndex]
			problem := kp.Problems[screen.problemIndex]
			evaluation, _, err := submitAnswer(api, learnerID, courseID, arisstudy.AnswerSubmission{
				SessionID:        work.Queue.SessionID,
				QueueID:          work.Queue.ID,
				NodeID:           work.Item.NodeID,
				KnowledgePointID: kp.ID,
				ProblemID:        problem.ID,
				Answer:           input,
				DurationMS:       maxDurationMS(screenStartedAt),
			})
			if err != nil {
				return err
			}
			printEvaluation(evaluation)
			if !evaluation.Satisfactory {
				continue
			}
			markWorkProblemCompleted(&work, kp.ID, problem.ID)
			nextIndex := screenIndex + 1
			if nextIndex >= len(screens) {
				return finishCurrentWorkItemWithLookup(api, learnerID, courseID, work, totalProblems, lookedUp)
			}
			screenIndex = nextIndex
			if err := saveWorkScreen(api, learnerID, courseID, work, screenIndex); err != nil {
				return err
			}
			screenStartedAt = time.Now()
		}
	}
}

func runWorkOne(api, learnerID, courseID string, work arisstudy.WorkItem, answerText string) error {
	screens := buildWorkScreens(work.Node, work.Item.Type != arisstudy.QueueLesson)
	if len(screens) == 0 {
		return finishCurrentWorkItem(api, learnerID, courseID, work, 0)
	}
	screenIndex := currentScreenIndex(work, len(screens))
	screen := screens[screenIndex]
	totalProblems := countProblemScreens(screens)
	if screen.kind != workScreenProblem {
		if strings.TrimSpace(answerText) != "" {
			return fmt.Errorf("current work screen is a lesson or example; call work-one without an answer, then answer on the next problem screen")
		}
		printWorkOneScreen(work, screenIndex, len(screens), screen)
		nextIndex := screenIndex + 1
		if nextIndex >= len(screens) {
			return finishCurrentWorkItem(api, learnerID, courseID, work, totalProblems)
		}
		return saveWorkScreen(api, learnerID, courseID, work, nextIndex)
	}
	if strings.TrimSpace(answerText) == "" {
		printWorkOneScreen(work, screenIndex, len(screens), screen)
		if workProblemCompleted(work, screen) {
			nextIndex := screenIndex + 1
			if nextIndex >= len(screens) {
				return finishCurrentWorkItem(api, learnerID, courseID, work, totalProblems)
			}
			return saveWorkScreen(api, learnerID, courseID, work, nextIndex)
		}
		return nil
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	problem := kp.Problems[screen.problemIndex]
	evaluation, _, err := submitAnswer(api, learnerID, courseID, arisstudy.AnswerSubmission{
		SessionID:        work.Queue.SessionID,
		QueueID:          work.Queue.ID,
		NodeID:           work.Item.NodeID,
		KnowledgePointID: kp.ID,
		ProblemID:        problem.ID,
		Answer:           answerText,
	})
	if err != nil {
		return err
	}
	printEvaluation(evaluation)
	if !evaluation.Satisfactory {
		return nil
	}
	markWorkProblemCompleted(&work, kp.ID, problem.ID)
	nextIndex := screenIndex + 1
	if nextIndex >= len(screens) {
		return finishCurrentWorkItem(api, learnerID, courseID, work, totalProblems)
	}
	return saveWorkScreen(api, learnerID, courseID, work, nextIndex)
}

func runWorkOneQuestion(api, learnerID, courseID string, work arisstudy.WorkItem, questionText string) error {
	screens := buildWorkScreens(work.Node, work.Item.Type != arisstudy.QueueLesson)
	screenIndex := 0
	if len(screens) > 0 {
		screenIndex = currentScreenIndex(work, len(screens))
		if screens[screenIndex].kind == workScreenProblem {
			return fmt.Errorf("ask is only available on lesson screens; use work and go back to the lesson screen for clarification")
		}
	}
	answer, err := askTutor(api, learnerID, courseID, arisstudy.TutorQuestion{
		SessionID:   work.Queue.SessionID,
		QueueID:     work.Queue.ID,
		NodeID:      work.Item.NodeID,
		ScreenIndex: screenIndex,
		Question:    questionText,
	})
	if err != nil {
		return err
	}
	fmt.Printf("tutor: %s\n", answer.Answer)
	return nil
}

func currentScreenIndex(work arisstudy.WorkItem, screenCount int) int {
	screenIndex := work.Position.ScreenIndex
	if screenIndex < 0 || screenIndex >= screenCount {
		return 0
	}
	return screenIndex
}

func buildWorkScreens(node arisstudy.LessonNode, retrievalOnly bool) []workScreen {
	var screens []workScreen
	problemNumber := 0
	for kpIndex, kp := range node.KnowledgePoints {
		if !retrievalOnly {
			screens = append(screens, workScreen{kind: workScreenLesson, kpIndex: kpIndex})
			for exampleIndex := range workExamples(kp) {
				screens = append(screens, workScreen{kind: workScreenExample, kpIndex: kpIndex, exampleIndex: exampleIndex})
			}
		}
		for problemIndex := range kp.Problems {
			problemNumber++
			screens = append(screens, workScreen{kind: workScreenProblem, kpIndex: kpIndex, problemIndex: problemIndex, problemNumber: problemNumber})
		}
	}
	return screens
}

func workExamples(kp arisstudy.KnowledgePoint) []string {
	candidates := make([]string, 0, 1+len(kp.Examples))
	candidates = append(candidates, kp.Example)
	candidates = append(candidates, kp.Examples...)
	seen := map[string]bool{}
	var examples []string
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		examples = append(examples, candidate)
	}
	return examples
}

func countProblemScreens(screens []workScreen) int {
	total := 0
	for _, screen := range screens {
		if screen.kind == workScreenProblem {
			total++
		}
	}
	return total
}

func workProblemCompleted(work arisstudy.WorkItem, screen workScreen) bool {
	if screen.kind != workScreenProblem {
		return false
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	problem := kp.Problems[screen.problemIndex]
	return problemCompleted(work.Position, kp.ID, problem.ID)
}

func problemCompleted(position arisstudy.WorkPosition, kpID, problemID arisstudy.ID) bool {
	for _, completed := range position.CompletedProblems {
		if completed.KnowledgePointID == kpID && completed.ProblemID == problemID {
			return true
		}
	}
	return false
}

func markWorkProblemCompleted(work *arisstudy.WorkItem, kpID, problemID arisstudy.ID) {
	if problemCompleted(work.Position, kpID, problemID) {
		return
	}
	work.Position.CompletedProblems = append(work.Position.CompletedProblems, arisstudy.CompletedProblem{
		KnowledgePointID: kpID,
		ProblemID:        problemID,
	})
}

func printWorkScreen(work arisstudy.WorkItem, index, total int, screen workScreen) {
	fmt.Printf("\n[%d/%d] queue=%s session=%s item=%s %s\n", index+1, total, work.Queue.ID, work.Queue.SessionID, work.Item.Type, work.Item.NodeID)
	fmt.Printf("%s\n", work.Node.Title)
	if work.Node.Summary != "" {
		fmt.Printf("%s\n", work.Node.Summary)
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	switch screen.kind {
	case workScreenLesson:
		fmt.Printf("\n%s\n\n%s\n", kp.Title, kp.Exposition)
		printWorkMedia(work, screen)
		fmt.Println("\nCommands: n/next, b/back, a/?/ask, r/report, q/quit")
	case workScreenExample:
		fmt.Printf("\n%s\n\nWorked example:\n%s\n", kp.Title, workExamples(kp)[screen.exampleIndex])
		printWorkMedia(work, screen)
		fmt.Println("\nCommands: n/next, b/back, a/?/ask, r/report, q/quit")
	case workScreenProblem:
		fmt.Printf("\n%s\n\n", kp.Title)
		printProblem(screen.problemNumber, kp.Problems[screen.problemIndex])
		printWorkMedia(work, screen)
		if workProblemCompleted(work, screen) {
			fmt.Println("\nCompleted. Commands: n/next, b/back, r/report, q/quit")
			return
		}
		if work.Item.Type == arisstudy.QueueReview || work.Item.Type == arisstudy.QueueRemedy {
			fmt.Println("\nEnter an answer, or use: ref/reference, skip/debug-skip, r/report, b/back, q/quit")
			return
		}
		fmt.Println("\nEnter an answer, or use: skip/debug-skip, r/report, b/back, q/quit")
	}
}

func printWorkOneScreen(work arisstudy.WorkItem, index, total int, screen workScreen) {
	fmt.Printf("[%d/%d] %s %s\n", index+1, total, work.Item.Type, work.Item.NodeID)
	fmt.Printf("%s\n", work.Node.Title)
	if work.Node.Summary != "" {
		fmt.Printf("%s\n", work.Node.Summary)
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	switch screen.kind {
	case workScreenLesson:
		fmt.Printf("\n%s\n\n%s\n", kp.Title, kp.Exposition)
		printWorkMedia(work, screen)
	case workScreenExample:
		fmt.Printf("\n%s\n\nWorked example:\n%s\n", kp.Title, workExamples(kp)[screen.exampleIndex])
		printWorkMedia(work, screen)
	case workScreenProblem:
		fmt.Printf("\n%s\n\n", kp.Title)
		printProblem(screen.problemNumber, kp.Problems[screen.problemIndex])
		printWorkMedia(work, screen)
		if workProblemCompleted(work, screen) {
			fmt.Println("\nCompleted.")
		}
	}
}

func printWorkHelp(kind workScreenKind, itemType arisstudy.QueueItemType) {
	if kind == workScreenProblem {
		reference := ""
		if itemType == arisstudy.QueueReview || itemType == arisstudy.QueueRemedy {
			reference = " ref/reference opens the source material and disables recall credit;"
		}
		fmt.Printf("Enter an answer to submit it. Commands:%s skip/debug-skip (debug servers), r/report, n/next if completed, b/back, q/quit. Tutor is paused on problem screens.\n", reference)
		return
	}
	fmt.Println("Commands: n/next advances, b/back returns to the previous screen, a/?/ask queries the tutor, r/report reports content, q/quit exits and saves position.")
}

func printWorkMedia(work arisstudy.WorkItem, screen workScreen) {
	for _, reference := range workScreenMedia(work, screen) {
		label := string(reference.AssetID)
		kind := "unknown"
		caption := reference.Caption
		for _, asset := range work.MediaAssets {
			if asset.ID != reference.AssetID {
				continue
			}
			kind = string(asset.Kind)
			if caption == "" {
				caption = asset.Caption
			}
			if caption == "" {
				caption = asset.Alt
			}
			break
		}
		if caption != "" {
			label += " — " + caption
		}
		fmt.Printf("\nMedia [%s]: %s\n  /courses/%s/media/%s\n", kind, label, work.Queue.CourseID, reference.AssetID)
	}
}

func workScreenMedia(work arisstudy.WorkItem, screen workScreen) []arisstudy.MediaReference {
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	switch screen.kind {
	case workScreenLesson:
		var references []arisstudy.MediaReference
		if screen.kpIndex == 0 {
			references = append(references, work.Node.Media...)
		}
		return append(references, kp.Media...)
	case workScreenExample:
		var references []arisstudy.MediaReference
		for _, group := range kp.ExampleMedia {
			if group.ExampleIndex == screen.exampleIndex {
				references = append(references, group.Media...)
			}
		}
		return references
	case workScreenProblem:
		return kp.Problems[screen.problemIndex].Media
	default:
		return nil
	}
}

func printWorkReference(kp arisstudy.KnowledgePoint) {
	fmt.Printf("\nReference opened; this review will not count as recalled.\n\n%s\n", kp.Exposition)
	for index, example := range workExamples(kp) {
		fmt.Printf("\nWorked example %d:\n%s\n", index+1, example)
	}
}

func saveWorkScreen(api, learnerID, courseID string, work arisstudy.WorkItem, screenIndex int) error {
	return recordWorkProgress(api, learnerID, courseID, arisstudy.WorkProgressUpdate{
		SessionID:   work.Queue.SessionID,
		QueueID:     work.Queue.ID,
		NodeID:      work.Item.NodeID,
		ScreenIndex: screenIndex,
	})
}

func runTutorAsk(api, learnerID, courseID string, work arisstudy.WorkItem, screenIndex int, reader *bufio.Reader) error {
	fmt.Print("ask> ")
	questionText, err := readAnswer(reader)
	if err != nil {
		return err
	}
	if strings.TrimSpace(questionText) == "" {
		fmt.Println("empty question")
		return nil
	}
	answer, err := askTutor(api, learnerID, courseID, arisstudy.TutorQuestion{
		SessionID:   work.Queue.SessionID,
		QueueID:     work.Queue.ID,
		NodeID:      work.Item.NodeID,
		ScreenIndex: screenIndex,
		Question:    questionText,
	})
	if err != nil {
		return err
	}
	fmt.Printf("\ntutor: %s\n", answer.Answer)
	return nil
}

func runWorkReport(api, learnerID, courseID string, work arisstudy.WorkItem, screenIndex int, screen workScreen, reader *bufio.Reader) error {
	fmt.Print("report> ")
	message, err := readAnswer(reader)
	if err != nil {
		return err
	}
	if strings.TrimSpace(message) == "" {
		fmt.Println("empty report")
		return nil
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	report := arisstudy.PageReport{
		SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
		KnowledgePointID: kp.ID, ScreenIndex: screenIndex, PageKind: string(screen.kind), Message: message,
	}
	if screen.kind == workScreenProblem {
		report.ProblemID = kp.Problems[screen.problemIndex].ID
	}
	body, err := json.Marshal(report)
	if err != nil {
		return err
	}
	data, err := requestBytes(http.MethodPost, api, learnerCoursePath(learnerID, courseID, "report"), body)
	if err != nil {
		return err
	}
	var receipt struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(data, &receipt); err != nil {
		return err
	}
	fmt.Printf("report %s: %s\n", receipt.ID, receipt.Status)
	return nil
}

func submitDebugSkip(api, learnerID, courseID string, submission arisstudy.AnswerSubmission) (arisstudy.AnswerEvaluation, error) {
	body, err := json.Marshal(submission)
	if err != nil {
		return arisstudy.AnswerEvaluation{}, err
	}
	data, err := requestBytes(http.MethodPost, api, learnerCoursePath(learnerID, courseID, "debug-skip-problem"), body)
	if err != nil {
		return arisstudy.AnswerEvaluation{}, err
	}
	var evaluation arisstudy.AnswerEvaluation
	if err := json.Unmarshal(data, &evaluation); err != nil {
		return arisstudy.AnswerEvaluation{}, err
	}
	return evaluation, nil
}

func maxDurationMS(startedAt time.Time) int64 {
	duration := time.Since(startedAt).Milliseconds()
	if duration < 1 {
		return 1
	}
	return duration
}

func finishCurrentWorkItem(api, learnerID, courseID string, work arisstudy.WorkItem, totalProblems int) error {
	return finishCurrentWorkItemWithLookup(api, learnerID, courseID, work, totalProblems, false)
}

func finishCurrentWorkItemWithLookup(api, learnerID, courseID string, work arisstudy.WorkItem, totalProblems int, lookedUp bool) error {
	profile, _, err := finishWorkItemWithLookup(api, learnerID, courseID, work.Queue.SessionID, work.Item, totalProblems, totalProblems, lookedUp)
	if err != nil {
		return err
	}
	fmt.Printf("\nfinished: %s %s satisfactory=%d/%d\n", work.Item.Type, work.Item.NodeID, totalProblems, totalProblems)
	printProfile(profile)
	return nil
}

func readAnswer(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	answer := strings.TrimSpace(line)
	if err == io.EOF && answer != "" {
		return answer, nil
	}
	if err != nil {
		return "", err
	}
	return answer, nil
}

func printProblem(index int, problem arisstudy.Problem) {
	fmt.Printf("Problem %d [%s]: %s\n", index, problem.Type, problem.Prompt)
	for _, choice := range problem.Choices {
		fmt.Printf("  %s. %s\n", choice.ID, choice.Text)
	}
}

func printEvaluation(evaluation arisstudy.AnswerEvaluation) {
	fmt.Printf("satisfactory: %t evaluator=%s\n", evaluation.Satisfactory, evaluation.Evaluator)
	if evaluation.Feedback != "" {
		fmt.Printf("feedback: %s\n", evaluation.Feedback)
	}
	if evaluation.Hint != "" {
		fmt.Printf("hint: %s\n", evaluation.Hint)
	}
}

func canAutoQueue(err error) bool {
	message := err.Error()
	return strings.Contains(message, "no queue") || strings.Contains(message, "no actionable")
}

func readyCapabilityIDs(profile arisstudy.LearnerProfile) []arisstudy.ID {
	var ids []arisstudy.ID
	for _, record := range profile.CapabilityState {
		if record.ReadyToLayer {
			ids = append(ids, record.Capability.CapabilityID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func placementHypothesisIDs(profile arisstudy.LearnerProfile) []arisstudy.ID {
	ids := make([]arisstudy.ID, 0, len(profile.PlacementHypotheses))
	for _, hypothesis := range profile.PlacementHypotheses {
		ids = append(ids, hypothesis.Capability.CapabilityID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

type inProgressRecord struct {
	id     arisstudy.ID
	record arisstudy.CapabilityState
}

func inProgressRecords(profile arisstudy.LearnerProfile) []inProgressRecord {
	var records []inProgressRecord
	for _, record := range profile.CapabilityState {
		if !record.ReadyToLayer && record.EvidenceCount > 0 {
			records = append(records, inProgressRecord{id: record.Capability.CapabilityID, record: record})
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].id < records[j].id })
	return records
}

func joinIDs(ids []arisstudy.ID) string {
	if len(ids) == 0 {
		return "(none)"
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = string(id)
	}
	return strings.Join(parts, ",")
}

func joinCapabilityRefs(references []arisstudy.CapabilityRef) string {
	parts := make([]string, len(references))
	for index, reference := range references {
		parts[index] = reference.QualifiedID()
	}
	return strings.Join(parts, ",")
}

func printUsage() {
	fmt.Print(`usage: aris.study <command>

backend:
  serve                 run backend HTTP server with a Codex or OpenAI LLM backend
  dev-serve             run learner/graph dev UIs and restart on Go/course changes
  codex-smoke           start codex app-server over stdio and initialize it
  runtime-config        show learner frontend runtime flags

course:
  catalog               show the learner-facing course catalog
  courses               list full debug course graphs
  course <id>           show a full course graph
  media <course> <asset> [--out file|-]
  add-course --file f
  export-course <id> --out f
  validate-course --file f
  validate-catalog --courses dir
  validate-work --file f    validate a Great Works reading bundle offline
  add-work --file f         publish a validated reading bundle (work, packets, guides)
  generate-items --course ID --release ID --capability ID --model MODEL --skill SKILL
  compare-courses baseline.json candidate.json
  tutor-harness --trajectory f --models model-a,model-b --out report.html
  learner-trajectory --file f [--api URL] [--json-out report.json]

learner:
  create-learner <username> <password-or-sha256> [--raw-password]
                        create a learner login (system admin; SHA-256 input by default)
  status <id>           show learner profile
  recent <id> <course>  show most recent queue
  work <id> <course>    progress through the next queue item interactively
  work-one <id> <course> [answer]
  work-one-question <id> <course> <question>
  ask-general <id> --question text
  events [id]           show action log

content operations:
  report-page <id> <course> --node id --kind lesson|example|problem --message text
  content-analytics [--course id] [--min-exposures N]
  content-signals [--kind reported_error] [--status open]
  content-report <id> --status resolved --resolution text

debug/workflow:
  frontier <id> <course>
  reviews <id> <course>
  generate-queue <id> <course> [--seed N] [--max N]
  diagnostic <id> <course> [--max N]
  next <id> <course>
  progress <id> <course> --queue id --node id --screen N
  answer <id> <course> --node id --kp id --problem id --answer text [--duration-ms N]
  debug-skip-problem <id> <course> --queue id --node id --kp id --problem id
  ask <id> <course> --node id --question text [--screen N]
  finish <id> <course> <node> [--type lesson] --correct N --total N [--looked-up]
  debug-node <course> <node>
  debug-review <id> <course> <node>

All endpoint-backed commands accept --api, defaulting to http://127.0.0.1:8080.
`)
}
