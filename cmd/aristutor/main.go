package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"aristutor/pkg/aristutor"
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
	case "serve":
		return serve(args[1:])
	case "version":
		fmt.Println("aristutor 0.1.0")
		return nil
	case "codex-smoke":
		return codexSmoke()
	case "courses":
		return courses(args[1:])
	case "course":
		if len(args) < 2 {
			return fmt.Errorf("usage: aristutor course <course-id>")
		}
		return getJSON(args[2:], "/courses/"+args[1])
	case "add-course":
		return addCourse(args[1:])
	case "create-learner":
		if len(args) < 2 {
			return fmt.Errorf("usage: aristutor create-learner <learner-id>")
		}
		return postJSON(args[2:], "/learners/"+args[1], nil)
	case "profile", "status":
		if len(args) < 2 {
			return fmt.Errorf("usage: aristutor status <learner-id>")
		}
		return status(args[2:], args[1])
	case "frontier":
		if len(args) < 3 {
			return fmt.Errorf("usage: aristutor frontier <learner-id> <course-id>")
		}
		return getJSON(args[3:], fmt.Sprintf("/learners/%s/courses/%s/frontier", args[1], args[2]))
	case "reviews":
		if len(args) < 3 {
			return fmt.Errorf("usage: aristutor reviews <learner-id> <course-id>")
		}
		return getJSON(args[3:], fmt.Sprintf("/learners/%s/courses/%s/reviews", args[1], args[2]))
	case "queue":
		return queue(args[1:])
	case "recent":
		if len(args) < 3 {
			return fmt.Errorf("usage: aristutor recent <learner-id> <course-id>")
		}
		return recent(args[3:], args[1], args[2])
	case "complete":
		return complete(args[1:])
	case "fail":
		return fail(args[1:])
	case "review":
		return review(args[1:])
	case "events":
		if len(args) < 2 {
			return getJSON(args[1:], "/events")
		}
		return getJSON(args[2:], "/learners/"+args[1]+"/events")
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "HTTP listen address")
	data := fs.String("data", ".aristutor", "data directory")
	codexBin := fs.String("codex-bin", "codex", "codex executable")
	model := fs.String("model", "gpt-5.4", "Codex model")
	if err := fs.Parse(args); err != nil {
		return err
	}
	store := aristutor.NewStore(*data)
	planner := aristutor.CodexAppServerPlanner{Bin: *codexBin, Model: *model}
	service := aristutor.NewService(store, planner)
	fmt.Printf("aristutor backend listening on http://%s\n", *addr)
	fmt.Printf("planner: codex app-server via %s model=%s\n", *codexBin, *model)
	return aristutor.RunHTTP(context.Background(), *addr, service)
}

func codexSmoke() error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := aristutor.NewCodexAppServerClient("codex", "")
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
		return fmt.Errorf("usage: aristutor add-course --file <course.json>")
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, "/courses", data)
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
	var courses []aristutor.Course
	if err := json.Unmarshal(data, &courses); err != nil {
		return err
	}
	for _, course := range courses {
		fmt.Printf("%s\t%s\tnodes=%d\tedges=%d\n", course.ID, course.Title, len(course.Nodes), len(course.Edges))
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
	var profile aristutor.LearnerProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return err
	}
	printProfile(profile)
	return nil
}

func printProfile(profile aristutor.LearnerProfile) {
	fmt.Printf("learner: %s\n", profile.LearnerID)
	fmt.Printf("mastered: %s\n", joinIDs(masteredIDs(profile)))
	inProgress := inProgressRecords(profile)
	if len(inProgress) > 0 {
		fmt.Println("in_progress:")
		for _, item := range inProgress {
			fmt.Printf("  %s attempts=%d correct=%d", item.id, item.record.Attempts, item.record.Correct)
			if item.record.LastFailure != nil {
				fmt.Printf(" last_failure=%s", item.record.LastFailure.Format(time.RFC3339))
			}
			fmt.Println()
		}
	}
	fmt.Printf("reviews: %d scheduled\n", len(profile.Reviews))
	if len(profile.Reviews) > 0 {
		var ids []string
		for id := range profile.Reviews {
			ids = append(ids, string(id))
		}
		sort.Strings(ids)
		for _, id := range ids {
			review := profile.Reviews[aristutor.ID(id)]
			fmt.Printf("  %s due=%s reps=%d implicit=%.2f\n", id, review.DueAt.Format(time.RFC3339), review.SuccessfulReps, review.ImplicitReps)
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
			q := profile.Queues[aristutor.ID(id)]
			fmt.Printf("  %s session=%s seed=%d items=%d planner=%s\n", id, q.SessionID, q.Seed, len(q.Items), q.AgentTrace.Provider)
		}
	}
}

func queue(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aristutor queue <learner-id> <course-id> [--seed N] [--max N]")
	}
	learnerID, courseID := args[0], args[1]
	fs := flag.NewFlagSet("queue", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	seed := fs.Int64("seed", 0, "session seed; generated and logged when omitted")
	maxItems := fs.Int("max", 5, "maximum queue items")
	raw := fs.Bool("json", false, "print raw JSON including agent trace")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	body, err := json.Marshal(aristutor.PlanQueueOptions{Seed: *seed, MaxItems: *maxItems})
	if err != nil {
		return err
	}
	data, err := requestBytes(http.MethodPost, *api, fmt.Sprintf("/learners/%s/courses/%s/queue", learnerID, courseID), body)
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

func complete(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: aristutor complete <learner-id> <course-id> <node-id> --correct N --total N")
	}
	learnerID, courseID, nodeID := args[0], args[1], args[2]
	fs := flag.NewFlagSet("complete", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	correct := fs.Int("correct", 1, "correct answers")
	total := fs.Int("total", 1, "total answers")
	sessionID := fs.String("session", "", "session id")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[3:]); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"node_id": nodeID, "correct": *correct, "total": *total, "session_id": *sessionID})
	if err != nil {
		return err
	}
	data, err := requestBytes(http.MethodPost, *api, fmt.Sprintf("/learners/%s/courses/%s/complete", learnerID, courseID), body)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	var profile aristutor.LearnerProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return err
	}
	printProfile(profile)
	return nil
}

func fail(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: aristutor fail <learner-id> <course-id> <node-id> [--kp id] [--reason text]")
	}
	learnerID, courseID, nodeID := args[0], args[1], args[2]
	fs := flag.NewFlagSet("fail", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	kpID := fs.String("kp", "", "knowledge point id")
	reason := fs.String("reason", "", "failure note")
	sessionID := fs.String("session", "", "session id")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[3:]); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"node_id": nodeID, "knowledge_point_id": *kpID, "reason": *reason, "session_id": *sessionID})
	if err != nil {
		return err
	}
	data, err := requestBytes(http.MethodPost, *api, fmt.Sprintf("/learners/%s/courses/%s/fail", learnerID, courseID), body)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	var profile aristutor.LearnerProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return err
	}
	printProfile(profile)
	return nil
}

func review(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: aristutor review <learner-id> <course-id> <node-id> --correct N --total N [--looked-up]")
	}
	learnerID, courseID, nodeID := args[0], args[1], args[2]
	fs := flag.NewFlagSet("review", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	correct := fs.Int("correct", 1, "correct answers")
	total := fs.Int("total", 1, "total answers")
	lookedUp := fs.Bool("looked-up", false, "learner used reference material")
	sessionID := fs.String("session", "", "session id")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[3:]); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"node_id": nodeID, "correct": *correct, "total": *total, "looked_up": *lookedUp, "session_id": *sessionID})
	if err != nil {
		return err
	}
	data, err := requestBytes(http.MethodPost, *api, fmt.Sprintf("/learners/%s/courses/%s/review", learnerID, courseID), body)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	var profile aristutor.LearnerProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return err
	}
	printProfile(profile)
	return nil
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
	var queue aristutor.LessonQueue
	if err := json.Unmarshal(data, &queue); err != nil {
		return err
	}
	fmt.Printf("queue: %s course=%s session=%s seed=%d planner=%s\n", queue.ID, queue.CourseID, queue.SessionID, queue.Seed, queue.AgentTrace.Provider)
	for i, item := range queue.Items {
		fmt.Printf("%d. %s %s", i+1, item.Type, item.NodeID)
		if len(item.ReviewOf) > 0 {
			fmt.Printf(" review_of=%s", joinIDs(item.ReviewOf))
		}
		if item.Reason != "" {
			fmt.Printf(" - %s", item.Reason)
		}
		fmt.Println()
	}
	return nil
}

func masteredIDs(profile aristutor.LearnerProfile) []aristutor.ID {
	var ids []aristutor.ID
	for id, record := range profile.Mastery {
		if record.IsMastered {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

type inProgressRecord struct {
	id     aristutor.ID
	record aristutor.MasteryRecord
}

func inProgressRecords(profile aristutor.LearnerProfile) []inProgressRecord {
	var records []inProgressRecord
	for id, record := range profile.Mastery {
		if !record.IsMastered && record.Attempts > 0 {
			records = append(records, inProgressRecord{id: id, record: record})
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].id < records[j].id })
	return records
}

func joinIDs(ids []aristutor.ID) string {
	if len(ids) == 0 {
		return "(none)"
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = string(id)
	}
	return strings.Join(parts, ",")
}

func printUsage() {
	fmt.Print(`usage: aristutor <command>

backend:
  serve                 run backend HTTP server with Codex app-server planner
  codex-smoke           start codex app-server over stdio and initialize it

course:
  courses               list courses
  course <id>           show a course graph
  add-course --file f   add a JSON course

learner:
  create-learner <id>   create/log a learner
  status <id>           show learner profile
  recent <id> <course>  show most recent queue
  events [id]           show action log

debug/workflow:
  frontier <id> <course>
  reviews <id> <course>
  queue <id> <course> [--seed N] [--max N]
  complete <id> <course> <node> --correct N --total N
  fail <id> <course> <node> [--kp id]
  review <id> <course> <node> --correct N --total N [--looked-up]

All endpoint-backed commands accept --api, defaulting to http://127.0.0.1:8080.
`)
}
