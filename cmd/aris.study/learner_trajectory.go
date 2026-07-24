package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"aris.study/pkg/arisstudy"
)

const learnerTrajectoryVersion = 1
const learnerTrajectoryAuthToken = "embedded-trajectory-system-admin-token-v1"

type learnerTrajectory struct {
	Version     int                     `json:"version"`
	Name        string                  `json:"name"`
	Description string                  `json:"description,omitempty"`
	LearnerID   string                  `json:"learner_id"`
	CourseID    string                  `json:"course_id"`
	Steps       []learnerTrajectoryStep `json:"steps"`
}

type learnerTrajectoryStep struct {
	ID                     string   `json:"id,omitempty"`
	Action                 string   `json:"action"`
	Repeat                 int      `json:"repeat,omitempty"`
	MaxQuestions           int      `json:"max_questions,omitempty"`
	MaxItems               int      `json:"max_items,omitempty"`
	MaxWorkItems           int      `json:"max_work_items,omitempty"`
	NodeID                 string   `json:"node_id,omitempty"`
	WrongAttempts          int      `json:"wrong_attempts,omitempty"`
	PreludeWrongAttempts   int      `json:"prelude_wrong_attempts,omitempty"`
	AnswerMode             string   `json:"answer_mode,omitempty"`
	LookedUp               bool     `json:"looked_up,omitempty"`
	DurationMS             int64    `json:"duration_ms,omitempty"`
	Question               string   `json:"question,omitempty"`
	Message                string   `json:"message,omitempty"`
	PageKind               string   `json:"page_kind,omitempty"`
	AssetID                string   `json:"asset_id,omitempty"`
	DiagnosticStatus       string   `json:"diagnostic_status,omitempty"`
	RemediationStatus      string   `json:"remediation_status,omitempty"`
	RemediationTarget      string   `json:"remediation_target,omitempty"`
	RemediationPrereqs     *int     `json:"remediation_prerequisite_count,omitempty"`
	RetestAttempts         *int     `json:"retest_attempts,omitempty"`
	ReviewNodeID           string   `json:"review_node_id,omitempty"`
	MinReadyCapabilities   int      `json:"min_ready_capabilities,omitempty"`
	MinPlacementHypotheses int      `json:"min_placement_hypotheses,omitempty"`
	MaxReadyCapabilities   *int     `json:"max_ready_capabilities,omitempty"`
	MinExperiencePoints    int      `json:"min_experience_points,omitempty"`
	MinRows                int      `json:"min_rows,omitempty"`
	MinExposures           int      `json:"min_exposures,omitempty"`
	EventTypes             []string `json:"event_types,omitempty"`
	SignalKinds            []string `json:"signal_kinds,omitempty"`
	FrontierIncludes       []string `json:"frontier_includes,omitempty"`
	ExpectedWorkType       string   `json:"expected_work_type,omitempty"`
	ExpectedNodeID         string   `json:"expected_node_id,omitempty"`
	ExpectedMediaAsset     string   `json:"expected_media_asset,omitempty"`
	ExpectedRemediation    *bool    `json:"expected_remediation,omitempty"`
}

type learnerTrajectoryReport struct {
	Version     int                           `json:"version"`
	Name        string                        `json:"name"`
	Description string                        `json:"description,omitempty"`
	LearnerID   string                        `json:"learner_id"`
	CourseID    string                        `json:"course_id"`
	API         string                        `json:"api"`
	Embedded    bool                          `json:"embedded"`
	DataDir     string                        `json:"data_dir,omitempty"`
	StartedAt   time.Time                     `json:"started_at"`
	CompletedAt time.Time                     `json:"completed_at"`
	Passed      bool                          `json:"passed"`
	Steps       []learnerTrajectoryStepResult `json:"steps"`
	Profile     *arisstudy.LearnerProfile     `json:"profile,omitempty"`
}

type learnerTrajectoryStepResult struct {
	ID         string `json:"id"`
	Action     string `json:"action"`
	Passed     bool   `json:"passed"`
	Summary    string `json:"summary,omitempty"`
	Error      string `json:"error,omitempty"`
	DurationMS int64  `json:"duration_ms"`
}

type learnerTrajectoryRunner struct {
	api               string
	handler           http.Handler
	trajectory        learnerTrajectory
	lastWork          arisstudy.WorkItem
	lastProfile       arisstudy.LearnerProfile
	lastCompletedNode arisstudy.ID
	lastReportID      arisstudy.ID
	authToken         string
	requestSequence   int
}

func learnerTrajectoryCommand(args []string) error {
	fs := flag.NewFlagSet("learner-trajectory", flag.ExitOnError)
	file := fs.String("file", "", "learner trajectory JSON file")
	api := fs.String("api", "", "existing backend API; an embedded deterministic debug backend is used when omitted")
	dataDir := fs.String("data", "", "embedded backend data directory; a temporary directory is used when omitted")
	coursesDir := fs.String("courses", arisstudy.DefaultCourseRoot, "course graph directory for the embedded backend")
	learnerOverride := fs.String("learner", "", "override learner_id from the trajectory")
	jsonOut := fs.String("json-out", "", "write a machine-readable run report")
	keepData := fs.Bool("keep-data", false, "retain an automatically created embedded data directory")
	validateOnly := fs.Bool("validate-only", false, "validate the trajectory without running it")
	quiet := fs.Bool("quiet", false, "suppress per-step output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*file) == "" {
		return errors.New("usage: aris.study learner-trajectory --file trajectory.json [--api URL]")
	}
	trajectory, err := loadLearnerTrajectory(*file)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*learnerOverride) != "" {
		trajectory.LearnerID = strings.TrimSpace(*learnerOverride)
	}
	if err := trajectory.validate(); err != nil {
		return err
	}
	if *validateOnly {
		fmt.Printf("valid learner trajectory: %s (%d steps)\n", trajectory.Name, len(trajectory.Steps))
		return nil
	}

	resolvedAPI := strings.TrimRight(strings.TrimSpace(*api), "/")
	resolvedDataDir := strings.TrimSpace(*dataDir)
	embedded := resolvedAPI == ""
	authToken := strings.TrimSpace(os.Getenv("ARIS_STUDY_TOKEN"))
	removeData := false
	var handler http.Handler
	if embedded {
		if resolvedDataDir == "" {
			resolvedDataDir, err = os.MkdirTemp("", "aris-study-learner-trajectory-")
			if err != nil {
				return err
			}
			removeData = !*keepData
		}
		handler, err = startTrajectoryHandler(resolvedDataDir, *coursesDir)
		if err != nil {
			if removeData {
				_ = os.RemoveAll(resolvedDataDir)
			}
			return err
		}
		resolvedAPI = "embedded://trajectory"
		authToken = learnerTrajectoryAuthToken
	}
	if removeData {
		defer os.RemoveAll(resolvedDataDir)
	}

	runner := learnerTrajectoryRunner{api: resolvedAPI, handler: handler, trajectory: trajectory, authToken: authToken}
	report, runErr := runner.run(!*quiet)
	report.Embedded = embedded
	if embedded {
		report.DataDir = resolvedDataDir
	}
	if *jsonOut != "" {
		if err := writeLearnerTrajectoryReport(*jsonOut, report); err != nil {
			return err
		}
		if !*quiet {
			fmt.Printf("wrote trajectory report %s\n", *jsonOut)
		}
	}
	if *keepData && embedded && !*quiet {
		fmt.Printf("retained trajectory data %s\n", resolvedDataDir)
	}
	return runErr
}

func loadLearnerTrajectory(path string) (learnerTrajectory, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return learnerTrajectory{}, fmt.Errorf("read learner trajectory: %w", err)
	}
	var trajectory learnerTrajectory
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&trajectory); err != nil {
		return learnerTrajectory{}, fmt.Errorf("decode learner trajectory: %w", err)
	}
	return trajectory, nil
}

func (trajectory learnerTrajectory) validate() error {
	if trajectory.Version != learnerTrajectoryVersion {
		return fmt.Errorf("learner trajectory version = %d, want %d", trajectory.Version, learnerTrajectoryVersion)
	}
	if strings.TrimSpace(trajectory.Name) == "" || strings.TrimSpace(trajectory.LearnerID) == "" || strings.TrimSpace(trajectory.CourseID) == "" {
		return errors.New("learner trajectory requires name, learner_id, and course_id")
	}
	if len(trajectory.Steps) == 0 {
		return errors.New("learner trajectory requires at least one step")
	}
	validActions := map[string]bool{
		"runtime_config": true, "catalog": true, "create_learner": true, "generate_queue": true,
		"start_diagnostic": true, "complete_next": true, "complete_until": true,
		"ask_course": true, "ask_general": true, "report_current": true,
		"debug_node": true, "debug_review": true, "fetch_media": true,
		"assert_frontier": true, "assert_profile": true, "assert_events": true, "assert_analytics": true, "assert_signals": true,
	}
	seen := map[string]bool{}
	for index, step := range trajectory.Steps {
		if !validActions[step.Action] {
			return fmt.Errorf("step %d has unknown action %q", index+1, step.Action)
		}
		id := step.ID
		if id == "" {
			id = fmt.Sprintf("step-%02d", index+1)
		}
		if seen[id] {
			return fmt.Errorf("duplicate trajectory step id %q", id)
		}
		seen[id] = true
		if step.WrongAttempts < 0 || step.PreludeWrongAttempts < 0 || step.Repeat < 0 || step.MaxWorkItems < 0 {
			return fmt.Errorf("step %q has a negative count", id)
		}
		if step.AnswerMode != "" && step.AnswerMode != "answer" && step.AnswerMode != "debug_skip" {
			return fmt.Errorf("step %q answer_mode = %q, want answer or debug_skip", id, step.AnswerMode)
		}
		if step.ExpectedWorkType != "" && step.ExpectedWorkType != string(arisstudy.QueueLesson) &&
			step.ExpectedWorkType != string(arisstudy.QueueReview) && step.ExpectedWorkType != string(arisstudy.QueueRemedy) &&
			step.ExpectedWorkType != string(arisstudy.QueueRetest) && step.ExpectedWorkType != string(arisstudy.QueueDiagnostic) {
			return fmt.Errorf("step %q expected_work_type = %q", id, step.ExpectedWorkType)
		}
		if step.Action == "complete_until" && strings.TrimSpace(step.NodeID) == "" {
			return fmt.Errorf("step %q complete_until requires node_id", id)
		}
		if (step.Action == "ask_course" || step.Action == "ask_general") && strings.TrimSpace(step.Question) == "" {
			return fmt.Errorf("step %q %s requires question", id, step.Action)
		}
		if step.Action == "report_current" && strings.TrimSpace(step.Message) == "" {
			return fmt.Errorf("step %q report_current requires message", id)
		}
	}
	return nil
}

func writeLearnerTrajectoryReport(path string, report learnerTrajectoryReport) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func (runner *learnerTrajectoryRunner) run(verbose bool) (learnerTrajectoryReport, error) {
	report := learnerTrajectoryReport{
		Version: learnerTrajectoryVersion, Name: runner.trajectory.Name, Description: runner.trajectory.Description,
		LearnerID: runner.trajectory.LearnerID, CourseID: runner.trajectory.CourseID,
		API: runner.api, StartedAt: time.Now().UTC(),
	}
	if verbose {
		fmt.Printf("trajectory: %s\nlearner: %s  course: %s\n", report.Name, report.LearnerID, report.CourseID)
	}
	for index, step := range runner.trajectory.Steps {
		if step.ID == "" {
			step.ID = fmt.Sprintf("step-%02d", index+1)
		}
		started := time.Now()
		summary, err := runner.runStep(step)
		result := learnerTrajectoryStepResult{
			ID: step.ID, Action: step.Action, Passed: err == nil, Summary: summary,
			DurationMS: time.Since(started).Milliseconds(),
		}
		if err != nil {
			result.Error = err.Error()
		}
		report.Steps = append(report.Steps, result)
		if verbose {
			mark := "PASS"
			if err != nil {
				mark = "FAIL"
			}
			fmt.Printf("[%s] %02d %-18s %s", mark, index+1, step.Action, step.ID)
			if summary != "" {
				fmt.Printf(" — %s", summary)
			}
			if err != nil {
				fmt.Printf(" — %v", err)
			}
			fmt.Println()
		}
		if err != nil {
			report.CompletedAt = time.Now().UTC()
			report.Passed = false
			return report, fmt.Errorf("trajectory %q failed at %s: %w", runner.trajectory.Name, step.ID, err)
		}
	}
	profile, err := runner.profile()
	if err == nil {
		runner.lastProfile = profile
		report.Profile = &profile
	}
	report.CompletedAt = time.Now().UTC()
	report.Passed = true
	if verbose {
		fmt.Printf("trajectory passed: %d steps\n", len(report.Steps))
	}
	return report, nil
}

func (runner *learnerTrajectoryRunner) runStep(step learnerTrajectoryStep) (string, error) {
	switch step.Action {
	case "runtime_config":
		var config struct {
			DebugUI bool `json:"debug_ui"`
		}
		if err := runner.doJSON(http.MethodGet, "/runtime-config", nil, &config); err != nil {
			return "", err
		}
		if !config.DebugUI {
			return "", errors.New("debug_ui is false; trajectory debugging features require a debug backend")
		}
		return "debug_ui=true", nil
	case "catalog":
		var courses []arisstudy.Course
		if err := runner.doJSON(http.MethodGet, "/catalog", nil, &courses); err != nil {
			return "", err
		}
		for _, course := range courses {
			if course.ID == arisstudy.ID(runner.trajectory.CourseID) {
				return fmt.Sprintf("found %s among %d courses", course.ID, len(courses)), nil
			}
		}
		return "", fmt.Errorf("course %q is absent from catalog", runner.trajectory.CourseID)
	case "create_learner":
		var profile arisstudy.LearnerProfile
		if err := runner.doJSON(http.MethodPost, runner.learnerPath(""), nil, &profile); err != nil {
			return "", err
		}
		runner.lastProfile = profile
		return "learner created", nil
	case "generate_queue":
		maxItems := step.MaxItems
		if maxItems <= 0 {
			maxItems = 5
		}
		var queue arisstudy.LessonQueue
		if err := runner.doJSON(http.MethodPost, runner.coursePath("generate-queue"), arisstudy.PlanQueueOptions{MaxItems: maxItems, Seed: 424242}, &queue); err != nil {
			return "", err
		}
		if len(queue.Items) == 0 {
			return "", errors.New("generated queue is empty")
		}
		return fmt.Sprintf("queue=%s items=%d provider=%s", queue.ID, len(queue.Items), queue.AgentTrace.Provider), nil
	case "start_diagnostic":
		maxQuestions := step.MaxQuestions
		if maxQuestions <= 0 {
			maxQuestions = 6
		}
		var queue arisstudy.LessonQueue
		if err := runner.doJSON(http.MethodPost, runner.coursePath("diagnostic"), map[string]int{"max_questions": maxQuestions}, &queue); err != nil {
			return "", err
		}
		return fmt.Sprintf("diagnostic queue=%s max_questions=%d", queue.ID, maxQuestions), nil
	case "complete_next":
		repeat := step.Repeat
		if repeat <= 0 {
			repeat = 1
		}
		var summaries []string
		for iteration := 0; iteration < repeat; iteration++ {
			work, err := runner.nextWork()
			if err != nil {
				return strings.Join(summaries, "; "), err
			}
			if err := assertTrajectoryWork(step, work); err != nil {
				return strings.Join(summaries, "; "), err
			}
			work, profile, attempts, err := runner.completeWork(work, step.WrongAttempts, step.LookedUp, step.AnswerMode, step.DurationMS)
			if err != nil {
				return strings.Join(summaries, "; "), err
			}
			runner.lastProfile = profile
			runner.lastCompletedNode = work.Item.NodeID
			summaries = append(summaries, fmt.Sprintf("%s:%s attempts=%d", work.Item.Type, work.Item.NodeID, attempts))
		}
		return strings.Join(summaries, "; "), nil
	case "complete_until":
		target := arisstudy.ID(runner.resolveNodeID(step.NodeID))
		limit := step.MaxWorkItems
		if limit <= 0 {
			limit = 100
		}
		visited := make([]string, 0, limit)
		for completed := 0; completed < limit; completed++ {
			work, err := runner.nextWork()
			if err != nil {
				return "", err
			}
			wrongAttempts := step.PreludeWrongAttempts
			if work.Item.NodeID == target {
				wrongAttempts = step.WrongAttempts
				if err := assertTrajectoryWork(step, work); err != nil {
					return "path=" + strings.Join(visited, ","), err
				}
			}
			finished, profile, attempts, err := runner.completeWork(work, wrongAttempts, step.LookedUp && work.Item.NodeID == target, step.AnswerMode, step.DurationMS)
			if err != nil {
				return "", err
			}
			runner.lastWork = finished
			runner.lastProfile = profile
			runner.lastCompletedNode = finished.Item.NodeID
			visited = append(visited, string(finished.Item.NodeID))
			if finished.Item.NodeID == target {
				return fmt.Sprintf("reached %s after %d item(s), target attempts=%d, path=%s", target, completed+1, attempts, strings.Join(visited, ",")), nil
			}
		}
		return "path=" + strings.Join(visited, ","), fmt.Errorf("did not encounter node %q within %d work items", target, limit)
	case "ask_course":
		work, err := runner.nextWork()
		if err != nil {
			return "", err
		}
		var answer arisstudy.TutorAnswer
		question := arisstudy.TutorQuestion{
			SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
			ScreenIndex: work.Position.ScreenIndex, Question: step.Question,
		}
		if err := runner.doJSON(http.MethodPost, runner.coursePath("ask"), question, &answer); err != nil {
			return "", err
		}
		return fmt.Sprintf("node=%s tutor=%s", work.Item.NodeID, answer.Tutor), nil
	case "ask_general":
		var answer arisstudy.TutorAnswer
		if err := runner.doJSON(http.MethodPost, runner.learnerPath("ask"), arisstudy.TutorQuestion{Question: step.Question}, &answer); err != nil {
			return "", err
		}
		return fmt.Sprintf("tutor=%s", answer.Tutor), nil
	case "report_current":
		work, err := runner.nextWork()
		if err != nil {
			return "", err
		}
		report := currentTrajectoryReport(work, step)
		var receipt struct {
			ID     arisstudy.ID `json:"id"`
			Status string       `json:"status"`
		}
		if err := runner.doJSON(http.MethodPost, runner.coursePath("report"), report, &receipt); err != nil {
			return "", err
		}
		runner.lastReportID = receipt.ID
		return fmt.Sprintf("report=%s status=%s", receipt.ID, receipt.Status), nil
	case "debug_node":
		nodeID := runner.resolveNodeID(step.NodeID)
		if nodeID == "" {
			work, err := runner.nextWork()
			if err != nil {
				return "", err
			}
			nodeID = string(work.Item.NodeID)
		}
		var raw trajectoryDebugNode
		if err := runner.debugNode(nodeID, &raw); err != nil {
			return "", err
		}
		return fmt.Sprintf("node=%s knowledge_points=%d media_assets=%d", raw.Node.ID, len(raw.Node.KnowledgePoints), len(raw.MediaAssets)), nil
	case "debug_review":
		nodeID := runner.resolveNodeID(step.NodeID)
		if nodeID == "" {
			return "", errors.New("debug_review requires node_id or a previously completed node")
		}
		var queue arisstudy.LessonQueue
		if err := runner.doJSON(http.MethodPost, runner.coursePath("debug-review"), map[string]string{"node_id": nodeID}, &queue); err != nil {
			return "", err
		}
		return fmt.Sprintf("forced review of %s queue=%s", nodeID, queue.ID), nil
	case "fetch_media":
		assetID := runner.resolveAssetID(step.AssetID)
		if assetID == "" {
			return "", errors.New("fetch_media requires asset_id, or the course must have a media asset for $first")
		}
		path := "/courses/" + url.PathEscape(runner.trajectory.CourseID) + "/media/" + url.PathEscape(assetID)
		data, err := runner.doBytes(http.MethodGet, path, nil)
		if err != nil {
			return "", err
		}
		if len(data) == 0 {
			return "", fmt.Errorf("media asset %q is empty", assetID)
		}
		return fmt.Sprintf("asset=%s bytes=%d", assetID, len(data)), nil
	case "assert_frontier":
		var response struct {
			Frontier []arisstudy.ID `json:"frontier"`
		}
		if err := runner.doJSON(http.MethodGet, runner.coursePath("frontier"), nil, &response); err != nil {
			return "", err
		}
		present := map[arisstudy.ID]bool{}
		for _, nodeID := range response.Frontier {
			present[nodeID] = true
		}
		for _, required := range step.FrontierIncludes {
			nodeID := arisstudy.ID(runner.resolveNodeID(required))
			if !present[nodeID] {
				return "", fmt.Errorf("node %q is absent from frontier %v", nodeID, response.Frontier)
			}
		}
		return fmt.Sprintf("frontier=%s", joinIDs(response.Frontier)), nil
	case "assert_profile":
		profile, err := runner.profile()
		if err != nil {
			return "", err
		}
		runner.lastProfile = profile
		if err := runner.assertProfile(step, profile); err != nil {
			return "", err
		}
		return fmt.Sprintf("ready_capabilities=%d placement_hypotheses=%d xp=%d remediations=%d", readyCapabilityCount(profile), placementHypothesisCount(profile), profile.Rewards.ExperiencePoints, len(profile.Remediations)), nil
	case "assert_events":
		var events []arisstudy.Event
		if err := runner.doJSON(http.MethodGet, runner.learnerPath("events"), nil, &events); err != nil {
			return "", err
		}
		present := map[string]bool{}
		for _, event := range events {
			present[string(event.Type)] = true
		}
		for _, eventType := range step.EventTypes {
			if !present[eventType] {
				return "", fmt.Errorf("event type %q was not recorded", eventType)
			}
		}
		return fmt.Sprintf("events=%d required_types=%d", len(events), len(step.EventTypes)), nil
	case "assert_analytics":
		query := url.Values{"course": {runner.trajectory.CourseID}}
		query.Set("min_exposures", fmt.Sprint(step.MinExposures))
		var response struct {
			Metrics []arisstudy.ContentMetric `json:"metrics"`
		}
		if err := runner.doJSON(http.MethodGet, "/analytics/content?"+query.Encode(), nil, &response); err != nil {
			return "", err
		}
		minimum := step.MinRows
		if minimum <= 0 {
			minimum = 1
		}
		if len(response.Metrics) < minimum {
			return "", fmt.Errorf("analytics rows = %d, want at least %d", len(response.Metrics), minimum)
		}
		return fmt.Sprintf("analytics_rows=%d", len(response.Metrics)), nil
	case "assert_signals":
		query := url.Values{"course": {runner.trajectory.CourseID}}
		var response struct {
			Signals []arisstudy.ContentSignal `json:"signals"`
		}
		if err := runner.doJSON(http.MethodGet, "/analytics/signals?"+query.Encode(), nil, &response); err != nil {
			return "", err
		}
		present := map[string]bool{}
		for _, signal := range response.Signals {
			present[string(signal.Kind)] = true
		}
		for _, kind := range step.SignalKinds {
			if !present[kind] {
				return "", fmt.Errorf("content signal kind %q was not recorded", kind)
			}
		}
		return fmt.Sprintf("signals=%d required_kinds=%d", len(response.Signals), len(step.SignalKinds)), nil
	default:
		return "", fmt.Errorf("unsupported action %q", step.Action)
	}
}

func (runner *learnerTrajectoryRunner) completeWork(work arisstudy.WorkItem, wrongAttempts int, lookedUp bool, answerMode string, durationMS int64) (arisstudy.WorkItem, arisstudy.LearnerProfile, int, error) {
	var raw trajectoryDebugNode
	if err := runner.debugNode(string(work.Item.NodeID), &raw); err != nil {
		return work, arisstudy.LearnerProfile{}, 0, err
	}
	screens := buildWorkScreens(work.Node, work.Item.Type != arisstudy.QueueLesson)
	if durationMS <= 0 {
		durationMS = 2500
	}
	if answerMode == "" {
		answerMode = "answer"
	}
	if lookedUp {
		var recorded arisstudy.AssistanceEvent
		if err := runner.doJSON(
			http.MethodPost,
			runner.coursePath("assistance"),
			arisstudy.AssistanceRequest{
				SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
				Kind: arisstudy.AssistanceReferenceOpened, Level: 3,
				Target: "trajectory reference panel", ContentRevealed: true,
			},
			&recorded,
		); err != nil {
			return work, arisstudy.LearnerProfile{}, 0, err
		}
	}
	attempts := 0
	firstProblem := true
	for screenIndex, screen := range screens {
		if screen.kind != workScreenProblem {
			if screenIndex+1 < len(screens) {
				if err := runner.progress(work, screenIndex+1); err != nil {
					return work, arisstudy.LearnerProfile{}, attempts, err
				}
			}
			continue
		}
		kp := work.Node.KnowledgePoints[screen.kpIndex]
		problem := kp.Problems[screen.problemIndex]
		if problemCompleted(work.Position, kp.ID, problem.ID) {
			firstProblem = false
			continue
		}
		rawProblem, ok := findTrajectoryProblem(raw.Node, kp.ID, problem.ID)
		if !ok {
			return work, arisstudy.LearnerProfile{}, attempts, fmt.Errorf("debug node omitted problem %s/%s", kp.ID, problem.ID)
		}
		if firstProblem {
			for wrong := 0; wrong < wrongAttempts; wrong++ {
				evaluation, err := runner.answer(work, kp.ID, problem.ID, trajectoryWrongAnswer(rawProblem), durationMS)
				attempts++
				if err != nil {
					return work, arisstudy.LearnerProfile{}, attempts, err
				}
				if evaluation.Satisfactory {
					return work, arisstudy.LearnerProfile{}, attempts, fmt.Errorf("deliberately wrong answer for problem %q was accepted", problem.ID)
				}
			}
		}
		var evaluation arisstudy.AnswerEvaluation
		var err error
		if answerMode == "debug_skip" {
			evaluation, err = runner.debugSkip(work, kp.ID, problem.ID, durationMS)
		} else {
			answer := trajectoryCorrectAnswer(rawProblem)
			if answer == "" {
				return work, arisstudy.LearnerProfile{}, attempts, fmt.Errorf("problem %q has no correct_answer or sample_answer; use answer_mode=debug_skip", problem.ID)
			}
			evaluation, err = runner.answer(work, kp.ID, problem.ID, answer, durationMS)
		}
		attempts++
		if err != nil {
			return work, arisstudy.LearnerProfile{}, attempts, err
		}
		if !evaluation.Satisfactory {
			return work, arisstudy.LearnerProfile{}, attempts, fmt.Errorf("correct trajectory answer for problem %q was rejected: %s", problem.ID, evaluation.Feedback)
		}
		markWorkProblemCompleted(&work, kp.ID, problem.ID)
		if screenIndex+1 < len(screens) {
			if err := runner.progress(work, screenIndex+1); err != nil {
				return work, arisstudy.LearnerProfile{}, attempts, err
			}
		}
		firstProblem = false
	}
	var profile arisstudy.LearnerProfile
	payload := map[string]any{
		"session_id": work.Queue.SessionID, "item": work.Item,
		"correct": countProblemScreens(screens), "total": countProblemScreens(screens), "looked_up": lookedUp,
	}
	if err := runner.doJSON(http.MethodPost, runner.coursePath("finish"), payload, &profile); err != nil {
		return work, arisstudy.LearnerProfile{}, attempts, err
	}
	return work, profile, attempts, nil
}

func (runner *learnerTrajectoryRunner) nextWork() (arisstudy.WorkItem, error) {
	var work arisstudy.WorkItem
	if err := runner.doJSON(http.MethodPost, runner.coursePath("next"), nil, &work); err != nil {
		return arisstudy.WorkItem{}, err
	}
	runner.lastWork = work
	return work, nil
}

func (runner *learnerTrajectoryRunner) progress(work arisstudy.WorkItem, screenIndex int) error {
	return runner.doJSON(http.MethodPost, runner.coursePath("progress"), arisstudy.WorkProgressUpdate{
		SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID, ScreenIndex: screenIndex,
	}, nil)
}

func (runner *learnerTrajectoryRunner) answer(work arisstudy.WorkItem, kpID, problemID arisstudy.ID, answer string, durationMS int64) (arisstudy.AnswerEvaluation, error) {
	var evaluation arisstudy.AnswerEvaluation
	err := runner.doJSON(http.MethodPost, runner.coursePath("answer"), arisstudy.AnswerSubmission{
		SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
		KnowledgePointID: kpID, ProblemID: problemID, Answer: answer, DurationMS: durationMS,
	}, &evaluation)
	return evaluation, err
}

func (runner *learnerTrajectoryRunner) debugSkip(work arisstudy.WorkItem, kpID, problemID arisstudy.ID, durationMS int64) (arisstudy.AnswerEvaluation, error) {
	var evaluation arisstudy.AnswerEvaluation
	err := runner.doJSON(http.MethodPost, runner.coursePath("debug-skip-problem"), arisstudy.AnswerSubmission{
		SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
		KnowledgePointID: kpID, ProblemID: problemID, DurationMS: durationMS,
	}, &evaluation)
	return evaluation, err
}

func (runner *learnerTrajectoryRunner) debugNode(nodeID string, result *trajectoryDebugNode) error {
	query := url.Values{"course": {runner.trajectory.CourseID}, "node": {nodeID}}
	return runner.doJSON(http.MethodGet, "/debug/node?"+query.Encode(), nil, result)
}

func (runner *learnerTrajectoryRunner) profile() (arisstudy.LearnerProfile, error) {
	var profile arisstudy.LearnerProfile
	err := runner.doJSON(http.MethodGet, runner.learnerPath(""), nil, &profile)
	return profile, err
}

func (runner *learnerTrajectoryRunner) assertProfile(step learnerTrajectoryStep, profile arisstudy.LearnerProfile) error {
	if readyCapabilityCount(profile) < step.MinReadyCapabilities {
		return fmt.Errorf("ready capabilities = %d, want at least %d", readyCapabilityCount(profile), step.MinReadyCapabilities)
	}
	if step.MaxReadyCapabilities != nil && readyCapabilityCount(profile) > *step.MaxReadyCapabilities {
		return fmt.Errorf("ready capabilities = %d, want at most %d", readyCapabilityCount(profile), *step.MaxReadyCapabilities)
	}
	if placementHypothesisCount(profile) < step.MinPlacementHypotheses {
		return fmt.Errorf("placement hypotheses = %d, want at least %d", placementHypothesisCount(profile), step.MinPlacementHypotheses)
	}
	if profile.Rewards.ExperiencePoints < step.MinExperiencePoints {
		return fmt.Errorf("experience points = %d, want at least %d", profile.Rewards.ExperiencePoints, step.MinExperiencePoints)
	}
	if step.DiagnosticStatus != "" {
		diagnostic := profile.Diagnostics[arisstudy.ID(runner.trajectory.CourseID)]
		if diagnostic.Status != step.DiagnosticStatus {
			return fmt.Errorf("diagnostic status = %q, want %q", diagnostic.Status, step.DiagnosticStatus)
		}
	}
	if step.ReviewNodeID != "" {
		nodeID := arisstudy.ID(runner.resolveNodeID(step.ReviewNodeID))
		scheduled := false
		for _, state := range profile.CapabilityState {
			if state.RollupNode.NodeID == nodeID && !state.NextReviewAt.IsZero() {
				scheduled = true
				break
			}
		}
		for _, hypothesis := range profile.PlacementHypotheses {
			if hypothesis.RollupNode.NodeID == nodeID && !hypothesis.ConfirmBy.IsZero() {
				scheduled = true
				break
			}
		}
		if !scheduled {
			return fmt.Errorf("review for node %q is not scheduled", nodeID)
		}
	}
	if step.RemediationStatus != "" {
		target := arisstudy.ID(runner.resolveNodeID(step.RemediationTarget))
		found := false
		for _, remediation := range profile.Remediations {
			if target != "" && remediation.Target.NodeID != target {
				continue
			}
			found = true
			if string(remediation.Status) != step.RemediationStatus {
				return fmt.Errorf("remediation status for %s = %q, want %q", remediation.Target.NodeID, remediation.Status, step.RemediationStatus)
			}
			if step.RemediationPrereqs != nil && len(remediation.Prerequisites) != *step.RemediationPrereqs {
				return fmt.Errorf("remediation prerequisites for %s = %d, want %d", remediation.Target.NodeID, len(remediation.Prerequisites), *step.RemediationPrereqs)
			}
			if step.RetestAttempts != nil && remediation.RetestAttempts != *step.RetestAttempts {
				return fmt.Errorf("remediation retest attempts for %s = %d, want %d", remediation.Target.NodeID, remediation.RetestAttempts, *step.RetestAttempts)
			}
		}
		if !found {
			return fmt.Errorf("no remediation found for target %q", target)
		}
	}
	return nil
}

func (runner *learnerTrajectoryRunner) resolveNodeID(value string) string {
	switch value {
	case "", "$last_completed", "$last_work":
		if value == "$last_work" && runner.lastWork.Item.NodeID != "" {
			return string(runner.lastWork.Item.NodeID)
		}
		if runner.lastCompletedNode != "" {
			return string(runner.lastCompletedNode)
		}
		return string(runner.lastWork.Item.NodeID)
	default:
		return value
	}
}

func (runner *learnerTrajectoryRunner) resolveAssetID(value string) string {
	if value != "" && value != "$first" {
		return value
	}
	var course arisstudy.Course
	path := "/courses/" + url.PathEscape(runner.trajectory.CourseID)
	if err := runner.doJSON(http.MethodGet, path, nil, &course); err != nil || len(course.MediaAssets) == 0 {
		return ""
	}
	return string(course.MediaAssets[0].ID)
}

func (runner *learnerTrajectoryRunner) learnerPath(action string) string {
	path := "/learners/" + url.PathEscape(runner.trajectory.LearnerID)
	if action != "" {
		path += "/" + action
	}
	return path
}

func (runner *learnerTrajectoryRunner) coursePath(action string) string {
	return runner.learnerPath("courses/" + url.PathEscape(runner.trajectory.CourseID) + "/" + action)
}

func (runner *learnerTrajectoryRunner) doJSON(method, path string, input, output any) error {
	var body []byte
	var err error
	if input != nil {
		body, err = json.Marshal(input)
		if err != nil {
			return err
		}
	}
	data, err := runner.doBytes(method, path, body)
	if err != nil {
		return err
	}
	if output == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, output); err != nil {
		return fmt.Errorf("decode %s %s response: %w", method, path, err)
	}
	return nil
}

func (runner *learnerTrajectoryRunner) doBytes(method, path string, body []byte) ([]byte, error) {
	if runner.handler == nil {
		return requestBytes(method, runner.api, path, body)
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	authToken := runner.authToken
	if authToken == "" {
		authToken = learnerTrajectoryAuthToken
	}
	if authToken != "" {
		request.Header.Set("Authorization", "Bearer "+authToken)
	}
	if method != http.MethodGet && method != http.MethodHead {
		runner.requestSequence++
		request.Header.Set("Idempotency-Key", fmt.Sprintf("trajectory-%d", runner.requestSequence))
	}
	recorder := httptest.NewRecorder()
	runner.handler.ServeHTTP(recorder, request)
	response := recorder.Result()
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("%s: %s", response.Status, bytes.TrimSpace(data))
	}
	return data, nil
}

type trajectoryDebugNode struct {
	CourseID    arisstudy.ID           `json:"course_id"`
	MediaAssets []arisstudy.MediaAsset `json:"media_assets"`
	Node        arisstudy.LessonNode   `json:"node"`
}

func currentTrajectoryReport(work arisstudy.WorkItem, step learnerTrajectoryStep) arisstudy.PageReport {
	pageKind := step.PageKind
	if pageKind == "" {
		pageKind = "lesson"
	}
	report := arisstudy.PageReport{
		SessionID: work.Queue.SessionID, QueueID: work.Queue.ID, NodeID: work.Item.NodeID,
		ScreenIndex: work.Position.ScreenIndex, PageKind: pageKind, Message: step.Message,
	}
	if len(work.Node.KnowledgePoints) == 0 {
		return report
	}
	screens := buildWorkScreens(work.Node, work.Item.Type != arisstudy.QueueLesson)
	for screenIndex, screen := range screens {
		if string(screen.kind) != pageKind {
			continue
		}
		kp := work.Node.KnowledgePoints[screen.kpIndex]
		report.KnowledgePointID = kp.ID
		report.ScreenIndex = screenIndex
		if screen.kind == workScreenProblem {
			report.ProblemID = kp.Problems[screen.problemIndex].ID
		}
		return report
	}
	return report
}

func assertTrajectoryWork(step learnerTrajectoryStep, work arisstudy.WorkItem) error {
	if step.ExpectedWorkType != "" && string(work.Item.Type) != step.ExpectedWorkType {
		return fmt.Errorf("work type = %q, want %q", work.Item.Type, step.ExpectedWorkType)
	}
	if step.ExpectedNodeID != "" && string(work.Item.NodeID) != step.ExpectedNodeID {
		return fmt.Errorf("work node = %q, want %q", work.Item.NodeID, step.ExpectedNodeID)
	}
	if step.ExpectedRemediation != nil {
		actual := work.Item.RemediationID != ""
		if actual != *step.ExpectedRemediation {
			return fmt.Errorf("work remediation = %t, want %t (item=%+v)", actual, *step.ExpectedRemediation, work.Item)
		}
	}
	if step.ExpectedMediaAsset != "" {
		assetID := arisstudy.ID(step.ExpectedMediaAsset)
		found := false
		for _, asset := range work.MediaAssets {
			if asset.ID == assetID {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("work item %s did not include media asset %q", work.Item.NodeID, assetID)
		}
	}
	return nil
}

func findTrajectoryProblem(node arisstudy.LessonNode, kpID, problemID arisstudy.ID) (arisstudy.Problem, bool) {
	for _, kp := range node.KnowledgePoints {
		if kp.ID != kpID {
			continue
		}
		for _, problem := range kp.Problems {
			if problem.ID == problemID {
				return problem, true
			}
		}
	}
	return arisstudy.Problem{}, false
}

func trajectoryCorrectAnswer(problem arisstudy.Problem) string {
	if strings.TrimSpace(problem.CorrectAnswer) != "" {
		return problem.CorrectAnswer
	}
	return problem.SampleAnswer
}

func trajectoryWrongAnswer(problem arisstudy.Problem) string {
	if problem.Type == arisstudy.ProblemMultipleChoice {
		for _, choice := range problem.Choices {
			if !strings.EqualFold(strings.TrimSpace(choice.ID), strings.TrimSpace(problem.CorrectAnswer)) {
				return choice.ID
			}
		}
	}
	return "trajectory deliberately incorrect answer"
}

func readyCapabilityCount(profile arisstudy.LearnerProfile) int {
	count := 0
	for _, record := range profile.CapabilityState {
		if record.ReadyToLayer {
			count++
		}
	}
	return count
}

func placementHypothesisCount(profile arisstudy.LearnerProfile) int {
	return len(profile.PlacementHypotheses)
}

func startTrajectoryHandler(dataDir, coursesDir string) (http.Handler, error) {
	store := arisstudy.NewStoreWithCourseRoot(dataDir, coursesDir)
	if _, err := store.LoadCourses(); err != nil {
		return nil, err
	}
	service := arisstudy.NewService(store, deterministicTrajectoryPlanner{})
	service.Evaluator = deterministicTrajectoryEvaluator{}
	service.Tutor = deterministicTrajectoryTutor{}
	service.DebugUI = true
	service.Logger = arisstudy.NewLogger(arisstudy.LogError, io.Discard)
	authenticator, err := arisstudy.NewStaticTokenAuthenticator([]arisstudy.StaticTokenEntry{{
		Token: learnerTrajectoryAuthToken,
		Principal: arisstudy.Principal{
			ID: "trajectory-admin", Role: arisstudy.RoleSystemAdmin, TenantID: "trajectory",
		},
	}})
	if err != nil {
		return nil, err
	}
	service.Authenticator = authenticator
	return arisstudy.NewHTTPHandler(service), nil
}

type deterministicTrajectoryPlanner struct{}

func (deterministicTrajectoryPlanner) PlanQueue(_ context.Context, request arisstudy.PlanRequest) (arisstudy.LessonQueue, error) {
	maxItems := request.MaxItems
	if maxItems < 0 {
		maxItems = 0
	}
	excluded := map[arisstudy.ID]bool{}
	for _, nodeID := range request.ExcludeNodes {
		excluded[nodeID] = true
	}
	var items []arisstudy.QueueItem
	appendItem := func(item arisstudy.QueueItem) {
		if len(items) >= maxItems || excluded[item.NodeID] {
			return
		}
		excluded[item.NodeID] = true
		item.AgentRank = len(items) + 1
		items = append(items, item)
	}
	for _, reference := range request.DueCapabilities {
		for _, capability := range request.Course.Capabilities {
			if capability.Ref == reference {
				appendItem(arisstudy.QueueItem{
					Type: arisstudy.QueueReview, NodeID: capability.RollupNode.NodeID,
					ReviewOf: []arisstudy.CapabilityRef{reference}, Reason: "deterministic trajectory due capability retrieval",
				})
				break
			}
		}
	}
	frontier := map[arisstudy.ID]bool{}
	for _, nodeID := range request.Frontier {
		frontier[nodeID] = true
	}
	// Author order is stable and usually encodes the intended narrative path.
	// Using it avoids test behavior depending on map or graph traversal order.
	for _, node := range request.Course.Nodes {
		if frontier[node.ID] {
			appendItem(arisstudy.QueueItem{Type: arisstudy.QueueLesson, NodeID: node.ID, Reason: "deterministic trajectory frontier lesson"})
		}
	}
	return arisstudy.LessonQueue{
		CourseID: request.Course.ID, SessionID: request.SessionID, Seed: request.Seed, Items: items,
		AgentTrace: arisstudy.AgentTrace{Provider: "deterministic-trajectory", At: request.RequestedAt},
	}, nil
}

type deterministicTrajectoryEvaluator struct{}

func (deterministicTrajectoryEvaluator) EvaluateAnswer(_ context.Context, request arisstudy.AnswerEvaluationRequest) (arisstudy.AnswerEvaluation, error) {
	answer := strings.TrimSpace(request.Answer)
	want := strings.TrimSpace(trajectoryCorrectAnswer(request.Problem))
	satisfactory := want != "" && answer == want
	result := arisstudy.AnswerEvaluation{
		Satisfactory: satisfactory, Evaluator: "deterministic-trajectory", Confidence: 1,
	}
	for _, criterion := range request.Capability.Criteria {
		outcome, score := arisstudy.EvidenceUnsatisfactory, 0.0
		if satisfactory {
			outcome, score = arisstudy.EvidenceSatisfactory, 1
		}
		result.Criteria = append(result.Criteria, arisstudy.CriterionJudgment{
			Criterion: string(criterion.ID), Outcome: outcome, Score: score,
			Feedback: "Deterministic trajectory criterion judgment.", Confidence: 1,
		})
	}
	if satisfactory {
		result.Feedback = "Accepted by the deterministic trajectory evaluator."
	} else {
		result.Feedback = "Deliberate trajectory miss."
		result.Hint = "Retry using the course content."
	}
	return result, nil
}

type deterministicTrajectoryTutor struct{}

func (deterministicTrajectoryTutor) AskTutor(_ context.Context, request arisstudy.TutorRequest) (arisstudy.TutorAnswer, error) {
	topic := request.Node.Title
	if topic == "" {
		titles := make([]string, 0, len(request.Courses))
		for _, course := range request.Courses {
			titles = append(titles, course.Title)
		}
		sort.Strings(titles)
		topic = strings.Join(titles, ", ")
	}
	return arisstudy.TutorAnswer{
		Answer: fmt.Sprintf("Trajectory tutor response grounded in %s.", topic),
		Tutor:  "deterministic-trajectory",
	}, nil
}
