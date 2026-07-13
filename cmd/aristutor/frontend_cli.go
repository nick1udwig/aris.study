package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"aristutor/pkg/aristutor"
)

// The commands in this file mirror the learner frontend's API surface. They
// intentionally stay thin: a human, script, or agent should exercise the same
// HTTP handlers and validation as the browser rather than a CLI-only shortcut.

func runtimeConfig(args []string) error {
	return getJSON(args, "/runtime-config")
}

func catalog(args []string) error {
	return getJSON(args, "/catalog")
}

func startDiagnostic(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aristutor diagnostic <learner-id> <course-id> [--max N]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("diagnostic", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	maxQuestions := fs.Int("max", 6, "maximum diagnostic questions")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]int{"max_questions": *maxQuestions})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, learnerCoursePath(learnerID, courseID, "diagnostic"), body)
}

func updateProgress(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aristutor progress <learner-id> <course-id> --queue id --node id --screen N [--session id]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("progress", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	queueID := fs.String("queue", "", "active queue id")
	nodeID := fs.String("node", "", "active node id")
	sessionID := fs.String("session", "", "session id")
	screenIndex := fs.Int("screen", 0, "screen index")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if *queueID == "" || *nodeID == "" {
		return errors.New("progress requires --queue and --node")
	}
	body, err := json.Marshal(aristutor.WorkProgressUpdate{
		SessionID: aristutor.ID(*sessionID), QueueID: aristutor.ID(*queueID),
		NodeID: aristutor.ID(*nodeID), ScreenIndex: *screenIndex,
	})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, learnerCoursePath(learnerID, courseID, "progress"), body)
}

func debugSkipProblem(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aristutor debug-skip-problem <learner-id> <course-id> --queue id --node id --kp id --problem id [--session id]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("debug-skip-problem", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	queueID := fs.String("queue", "", "active queue id")
	nodeID := fs.String("node", "", "active node id")
	kpID := fs.String("kp", "", "knowledge point id")
	problemID := fs.String("problem", "", "problem id")
	sessionID := fs.String("session", "", "session id")
	durationMS := fs.Int64("duration-ms", 0, "time spent on the problem in milliseconds")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if *queueID == "" || *nodeID == "" || *kpID == "" || *problemID == "" {
		return errors.New("debug-skip-problem requires --queue, --node, --kp, and --problem")
	}
	body, err := json.Marshal(aristutor.AnswerSubmission{
		SessionID: aristutor.ID(*sessionID), QueueID: aristutor.ID(*queueID), NodeID: aristutor.ID(*nodeID),
		KnowledgePointID: aristutor.ID(*kpID), ProblemID: aristutor.ID(*problemID), DurationMS: *durationMS,
	})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, learnerCoursePath(learnerID, courseID, "debug-skip-problem"), body)
}

func askGeneral(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: aristutor ask-general <learner-id> --question text")
	}
	learnerID := args[0]
	fs := flag.NewFlagSet("ask-general", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	questionValue := fs.String("question", "", "question text, or '-' to read stdin")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	question, err := textOrStdin(*questionValue)
	if err != nil {
		return err
	}
	if strings.TrimSpace(question) == "" {
		return errors.New("ask-general requires --question text, or --question - with stdin")
	}
	body, err := json.Marshal(aristutor.TutorQuestion{Question: question})
	if err != nil {
		return err
	}
	data, err := requestBytes(http.MethodPost, *api, "/learners/"+url.PathEscape(learnerID)+"/ask", body)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	var answer aristutor.TutorAnswer
	if err := json.Unmarshal(data, &answer); err != nil {
		return err
	}
	fmt.Printf("tutor: %s\n", answer.Answer)
	return nil
}

func reportPage(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aristutor report-page <learner-id> <course-id> --node id --kind lesson|example|problem --message text [--kp id] [--problem id]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("report-page", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	queueID := fs.String("queue", "", "queue id")
	nodeID := fs.String("node", "", "node id")
	kpID := fs.String("kp", "", "knowledge point id")
	problemID := fs.String("problem", "", "problem id")
	sessionID := fs.String("session", "", "session id")
	screenIndex := fs.Int("screen", 0, "screen index")
	pageKind := fs.String("kind", "", "page kind: lesson, example, or problem")
	messageValue := fs.String("message", "", "report message, or '-' to read stdin")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	message, err := textOrStdin(*messageValue)
	if err != nil {
		return err
	}
	if *nodeID == "" || *pageKind == "" || strings.TrimSpace(message) == "" {
		return errors.New("report-page requires --node, --kind, and --message")
	}
	body, err := json.Marshal(aristutor.PageReport{
		SessionID: aristutor.ID(*sessionID), QueueID: aristutor.ID(*queueID), NodeID: aristutor.ID(*nodeID),
		KnowledgePointID: aristutor.ID(*kpID), ProblemID: aristutor.ID(*problemID), ScreenIndex: *screenIndex,
		PageKind: *pageKind, Message: message,
	})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, learnerCoursePath(learnerID, courseID, "report"), body)
}

func debugNode(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aristutor debug-node <course-id> <node-id> [--api URL]")
	}
	courseID, nodeID := args[0], args[1]
	fs := flag.NewFlagSet("debug-node", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	query := url.Values{"course": {courseID}, "node": {nodeID}}
	return requestJSON(http.MethodGet, *api, "/debug/node?"+query.Encode(), nil)
}

func startDebugReview(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: aristutor debug-review <learner-id> <course-id> <node-id> [--api URL]")
	}
	learnerID, courseID, nodeID := args[0], args[1], args[2]
	fs := flag.NewFlagSet("debug-review", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	if err := fs.Parse(args[3:]); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]string{"node_id": nodeID})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, learnerCoursePath(learnerID, courseID, "debug-review"), body)
}

func fetchMedia(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aristutor media <course-id> <asset-id> [--out file|-] [--api URL]")
	}
	courseID, assetID := args[0], args[1]
	fs := flag.NewFlagSet("media", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	out := fs.String("out", "-", "output file, or '-' for stdout")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	path := "/courses/" + url.PathEscape(courseID) + "/media/" + url.PathEscape(assetID)
	data, err := requestBytes(http.MethodGet, *api, path, nil)
	if err != nil {
		return err
	}
	if *out == "-" {
		_, err = os.Stdout.Write(data)
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %d bytes to %s\n", len(data), *out)
	return nil
}

func learnerCoursePath(learnerID, courseID, action string) string {
	return "/learners/" + url.PathEscape(learnerID) + "/courses/" + url.PathEscape(courseID) + "/" + action
}

func textOrStdin(value string) (string, error) {
	if value != "-" {
		return value, nil
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
