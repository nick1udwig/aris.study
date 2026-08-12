package main

import (
	"fmt"
	"os"
)

type commandHandler func([]string) error

var commandRegistry = map[string]commandHandler{
	"serve":              serve,
	"dev-serve":          devServe,
	"version":            versionCommand,
	"codex-smoke":        func([]string) error { return codexSmoke() },
	"runtime-config":     runtimeConfig,
	"migrate-postgres":   migratePostgres,
	"catalog":            catalog,
	"courses":            courses,
	"course":             courseCommand,
	"add-course":         addCourse,
	"export-course":      exportCourse,
	"validate-course":    validateCourse,
	"validate-work":      validateWork,
	"add-work":           addWork,
	"validate-catalog":   validateCatalog,
	"generate-items":     generateItems,
	"compare-courses":    compareCourses,
	"tutor-harness":      tutorHarness,
	"learner-trajectory": learnerTrajectoryCommand,
	"trajectory":         learnerTrajectoryCommand,
	"create-learner":     createLearner,
	"profile":            statusCommand,
	"status":             statusCommand,
	"frontier":           frontierCommand,
	"reviews":            reviewsCommand,
	"generate-queue":     generateQueue,
	"queue":              legacyQueueCommand,
	"recent":             recentCommand,
	"next":               next,
	"diagnostic":         startDiagnostic,
	"start-diagnostic":   startDiagnostic,
	"progress":           updateProgress,
	"answer":             answer,
	"debug-skip":         debugSkipProblem,
	"debug-skip-problem": debugSkipProblem,
	"ask":                ask,
	"ask-general":        askGeneral,
	"report":             reportPage,
	"report-page":        reportPage,
	"debug-node":         debugNode,
	"debug-review":       startDebugReview,
	"start-debug-review": startDebugReview,
	"media":              fetchMedia,
	"finish":             finish,
	"work":               work,
	"work-one":           workOne,
	"work-one-question":  workOneQuestion,
	"events":             eventsCommand,
	"content-analytics":  contentAnalytics,
	"content-signals":    contentSignals,
	"content-report":     changeContentReport,
}

func run(args []string) error {
	return dispatchCommand(commandRegistry, args)
}

func dispatchCommand(registry map[string]commandHandler, args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}
	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printUsage()
		return nil
	}
	handler, ok := registry[args[0]]
	if !ok {
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}
	return handler(args[1:])
}

func versionCommand([]string) error {
	fmt.Println("aris.study 0.1.0")
	return nil
}

func courseCommand(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: aris.study course <course-id>")
	}
	return getJSON(args[1:], "/courses/"+args[0])
}

func statusCommand(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: aris.study status <learner-id>")
	}
	return status(args[1:], args[0])
}

func frontierCommand(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study frontier <learner-id> <course-id>")
	}
	return getJSON(args[2:], fmt.Sprintf("/learners/%s/courses/%s/frontier", args[0], args[1]))
}

func reviewsCommand(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study reviews <learner-id> <course-id>")
	}
	return getJSON(args[2:], fmt.Sprintf("/learners/%s/courses/%s/reviews", args[0], args[1]))
}

func legacyQueueCommand(args []string) error {
	fmt.Fprintln(os.Stderr, "queue was renamed to generate-queue")
	return generateQueue(args)
}

func recentCommand(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study recent <learner-id> <course-id>")
	}
	return recent(args[2:], args[0], args[1])
}

func eventsCommand(args []string) error {
	if len(args) == 0 {
		return getJSON(args, "/events")
	}
	return getJSON(args[1:], "/learners/"+args[0]+"/events")
}
