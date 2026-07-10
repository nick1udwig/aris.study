package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
	case "export-course":
		return exportCourse(args[1:])
	case "validate-course":
		return validateCourse(args[1:])
	case "compare-courses":
		return compareCourses(args[1:])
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
	case "generate-queue":
		return generateQueue(args[1:])
	case "queue":
		fmt.Fprintln(os.Stderr, "queue was renamed to generate-queue")
		return generateQueue(args[1:])
	case "recent":
		if len(args) < 3 {
			return fmt.Errorf("usage: aristutor recent <learner-id> <course-id>")
		}
		return recent(args[3:], args[1], args[2])
	case "next":
		return next(args[1:])
	case "answer":
		return answer(args[1:])
	case "ask":
		return ask(args[1:])
	case "finish":
		return finish(args[1:])
	case "work":
		return work(args[1:])
	case "work-one":
		return workOne(args[1:])
	case "work-one-question":
		return workOneQuestion(args[1:])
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
	logLevel := fs.String("log-level", "info", "log level: debug, info, warn, error")
	if err := fs.Parse(args); err != nil {
		return err
	}
	level, err := aristutor.ParseLogLevel(*logLevel)
	if err != nil {
		return err
	}
	logger := aristutor.NewLogger(level, os.Stderr)
	store := aristutor.NewStore(*data)
	planner := aristutor.CodexAppServerPlanner{Bin: *codexBin, Model: *model, Logger: logger}
	service := aristutor.NewService(store, planner)
	service.Evaluator = aristutor.CodexAppServerEvaluator{Bin: *codexBin, Model: *model, Logger: logger}
	service.Tutor = aristutor.CodexAppServerTutor{Bin: *codexBin, Model: *model, Logger: logger}
	service.Logger = logger
	logger.Infof("aristutor backend listening addr=http://%s data=%s log_level=%s", *addr, *data, *logLevel)
	logger.Infof("planner: codex app-server bin=%s model=%s", *codexBin, *model)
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

func exportCourse(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: aristutor export-course <course-id> [--out course.json] [--data dir]")
	}
	courseID := aristutor.ID(args[0])
	fs := flag.NewFlagSet("export-course", flag.ExitOnError)
	dataDir := fs.String("data", ".aristutor", "data directory for local JSON courses")
	out := fs.String("out", "", "output file; stdout when omitted")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	store := aristutor.NewStore(*dataDir)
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
		return fmt.Errorf("usage: aristutor validate-course --file course.json")
	}
	course, err := aristutor.LoadCourseFile(*file)
	if err != nil {
		return err
	}
	printCourseStats("course", course)
	return nil
}

func compareCourses(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aristutor compare-courses <baseline.json> <candidate.json>")
	}
	left, err := aristutor.LoadCourseFile(args[0])
	if err != nil {
		return fmt.Errorf("load baseline: %w", err)
	}
	right, err := aristutor.LoadCourseFile(args[1])
	if err != nil {
		return fmt.Errorf("load candidate: %w", err)
	}
	printCourseStats("baseline", left)
	printCourseStats("candidate", right)
	fmt.Println()
	printIDDiff("nodes only in baseline", nodeIDs(left), nodeIDs(right))
	printIDDiff("nodes only in candidate", nodeIDs(right), nodeIDs(left))
	printEdgeDiff("edges only in baseline", left.Edges, right.Edges)
	printEdgeDiff("edges only in candidate", right.Edges, left.Edges)
	return nil
}

func writeCourseJSON(course aristutor.Course, out string) error {
	if _, err := aristutor.NewGraph(course); err != nil {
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

func printCourseStats(label string, course aristutor.Course) {
	graph, err := aristutor.NewGraph(course)
	if err != nil {
		fmt.Printf("%s: invalid: %v\n", label, err)
		return
	}
	problemTypes := map[aristutor.ProblemType]int{}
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
	edgeCounts := map[aristutor.EdgeKind]int{}
	for _, edge := range course.Edges {
		edgeCounts[edge.Kind]++
	}
	fmt.Printf("%s: %s %q nodes=%d knowledge_points=%d problems=%d edges=%d roots=%s\n",
		label, course.ID, course.Title, len(course.Nodes), knowledgePoints, problems, len(course.Edges), joinIDs(graph.Roots()))
	fmt.Printf("  problem_types: multiple_choice=%d written=%d other=%d\n",
		problemTypes[aristutor.ProblemMultipleChoice], problemTypes[aristutor.ProblemWritten], problems-problemTypes[aristutor.ProblemMultipleChoice]-problemTypes[aristutor.ProblemWritten])
	fmt.Printf("  edge_types: prerequisite=%d association=%d encompassing=%d other=%d\n",
		edgeCounts[aristutor.EdgePrerequisite], edgeCounts[aristutor.EdgeAssociation], edgeCounts[aristutor.EdgeEncompassing], len(course.Edges)-edgeCounts[aristutor.EdgePrerequisite]-edgeCounts[aristutor.EdgeAssociation]-edgeCounts[aristutor.EdgeEncompassing])
}

func nodeIDs(course aristutor.Course) []aristutor.ID {
	ids := make([]aristutor.ID, 0, len(course.Nodes))
	for _, node := range course.Nodes {
		ids = append(ids, node.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func printIDDiff(label string, left, right []aristutor.ID) {
	rightSet := map[aristutor.ID]bool{}
	for _, id := range right {
		rightSet[id] = true
	}
	var out []aristutor.ID
	for _, id := range left {
		if !rightSet[id] {
			out = append(out, id)
		}
	}
	fmt.Printf("%s: %s\n", label, joinIDs(out))
}

func printEdgeDiff(label string, left, right []aristutor.Edge) {
	rightSet := map[string]bool{}
	for _, edge := range right {
		rightSet[edgeKey(edge)] = true
	}
	var out []string
	for _, edge := range left {
		key := edgeKey(edge)
		if !rightSet[key] {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	if len(out) == 0 {
		fmt.Printf("%s: (none)\n", label)
		return
	}
	fmt.Printf("%s:\n", label)
	for _, edge := range out {
		fmt.Printf("  %s\n", edge)
	}
}

func edgeKey(edge aristutor.Edge) string {
	return fmt.Sprintf("%s -> %s [%s]", edge.From, edge.To, edge.Kind)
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

func generateQueue(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aristutor generate-queue <learner-id> <course-id> [--seed N] [--max N]")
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
	body, err := json.Marshal(aristutor.PlanQueueOptions{Seed: *seed, MaxItems: *maxItems})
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
		return fmt.Errorf("usage: aristutor next <learner-id> <course-id>")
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
		return fmt.Errorf("usage: aristutor answer <learner-id> <course-id> --node id --kp id --problem id --answer text [--session id] [--queue id]")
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
	submission := aristutor.AnswerSubmission{
		SessionID:        aristutor.ID(*sessionID),
		QueueID:          aristutor.ID(*queueID),
		NodeID:           aristutor.ID(*nodeID),
		KnowledgePointID: aristutor.ID(*kpID),
		ProblemID:        aristutor.ID(*problemID),
		Answer:           answer,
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
		return fmt.Errorf("usage: aristutor ask <learner-id> <course-id> --node id --question text [--screen N]")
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
	answer, err := askTutor(*api, learnerID, courseID, aristutor.TutorQuestion{
		SessionID:   aristutor.ID(*sessionID),
		QueueID:     aristutor.ID(*queueID),
		NodeID:      aristutor.ID(*nodeID),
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
		return fmt.Errorf("usage: aristutor finish <learner-id> <course-id> <node-id> [--type lesson|review|remedy] --correct N --total N")
	}
	learnerID, courseID, nodeID := args[0], args[1], args[2]
	fs := flag.NewFlagSet("finish", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	itemType := fs.String("type", string(aristutor.QueueLesson), "queue item type: lesson, review, remedy")
	correct := fs.Int("correct", 1, "correct answers")
	total := fs.Int("total", 1, "total answers")
	sessionID := fs.String("session", "", "session id")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args[3:]); err != nil {
		return err
	}
	item := aristutor.QueueItem{Type: aristutor.QueueItemType(*itemType), NodeID: aristutor.ID(nodeID)}
	profile, data, err := finishWorkItem(*api, learnerID, courseID, aristutor.ID(*sessionID), item, *correct, *total)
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
		return fmt.Errorf("usage: aristutor work <learner-id> <course-id> [--seed N] [--max N]")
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
		return fmt.Errorf("usage: aristutor work-one <learner-id> <course-id> [answer]")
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
		return fmt.Errorf("usage: aristutor work-one-question <learner-id> <course-id> <question>")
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
		return fmt.Errorf("usage: aristutor work-one-question <learner-id> <course-id> <question>")
	}
	item, err := loadWorkItem(*api, learnerID, courseID, *seed, *maxItems, *autoQueue, false)
	if err != nil {
		return err
	}
	return runWorkOneQuestion(*api, learnerID, courseID, item, questionText)
}

func loadWorkItem(api, learnerID, courseID string, seed int64, maxItems int, autoQueue, printPlan bool) (aristutor.WorkItem, error) {
	item, _, err := fetchNextWorkItem(api, learnerID, courseID)
	if err != nil && autoQueue && canAutoQueue(err) {
		queue, _, planErr := planQueue(api, learnerID, courseID, seed, maxItems)
		if planErr != nil {
			return aristutor.WorkItem{}, planErr
		}
		if printPlan {
			fmt.Printf("planned queue: %s session=%s seed=%d items=%d\n", queue.ID, queue.SessionID, queue.Seed, len(queue.Items))
		}
		item, _, err = fetchNextWorkItem(api, learnerID, courseID)
	}
	return item, err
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

func planQueue(api, learnerID, courseID string, seed int64, maxItems int) (aristutor.LessonQueue, []byte, error) {
	body, err := json.Marshal(aristutor.PlanQueueOptions{Seed: seed, MaxItems: maxItems})
	if err != nil {
		return aristutor.LessonQueue{}, nil, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/generate-queue", learnerID, courseID), body)
	if err != nil {
		return aristutor.LessonQueue{}, nil, err
	}
	var queue aristutor.LessonQueue
	if err := json.Unmarshal(data, &queue); err != nil {
		return aristutor.LessonQueue{}, nil, err
	}
	return queue, data, nil
}

func fetchNextWorkItem(api, learnerID, courseID string) (aristutor.WorkItem, []byte, error) {
	data, err := requestBytes(http.MethodGet, api, fmt.Sprintf("/learners/%s/courses/%s/next", learnerID, courseID), nil)
	if err != nil {
		return aristutor.WorkItem{}, nil, err
	}
	var item aristutor.WorkItem
	if err := json.Unmarshal(data, &item); err != nil {
		return aristutor.WorkItem{}, nil, err
	}
	return item, data, nil
}

func submitAnswer(api, learnerID, courseID string, submission aristutor.AnswerSubmission) (aristutor.AnswerEvaluation, []byte, error) {
	body, err := json.Marshal(submission)
	if err != nil {
		return aristutor.AnswerEvaluation{}, nil, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/answer", learnerID, courseID), body)
	if err != nil {
		return aristutor.AnswerEvaluation{}, nil, err
	}
	var evaluation aristutor.AnswerEvaluation
	if err := json.Unmarshal(data, &evaluation); err != nil {
		return aristutor.AnswerEvaluation{}, nil, err
	}
	return evaluation, data, nil
}

func finishWorkItem(api, learnerID, courseID string, sessionID aristutor.ID, item aristutor.QueueItem, correct, total int) (aristutor.LearnerProfile, []byte, error) {
	body, err := json.Marshal(map[string]any{
		"session_id": sessionID,
		"item":       item,
		"correct":    correct,
		"total":      total,
	})
	if err != nil {
		return aristutor.LearnerProfile{}, nil, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/finish", learnerID, courseID), body)
	if err != nil {
		return aristutor.LearnerProfile{}, nil, err
	}
	var profile aristutor.LearnerProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return aristutor.LearnerProfile{}, nil, err
	}
	return profile, data, nil
}

func recordWorkProgress(api, learnerID, courseID string, update aristutor.WorkProgressUpdate) error {
	body, err := json.Marshal(update)
	if err != nil {
		return err
	}
	_, err = requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/progress", learnerID, courseID), body)
	return err
}

func askTutor(api, learnerID, courseID string, question aristutor.TutorQuestion) (aristutor.TutorAnswer, error) {
	body, err := json.Marshal(question)
	if err != nil {
		return aristutor.TutorAnswer{}, err
	}
	data, err := requestBytes(http.MethodPost, api, fmt.Sprintf("/learners/%s/courses/%s/ask", learnerID, courseID), body)
	if err != nil {
		return aristutor.TutorAnswer{}, err
	}
	var answer aristutor.TutorAnswer
	if err := json.Unmarshal(data, &answer); err != nil {
		return aristutor.TutorAnswer{}, err
	}
	return answer, nil
}

func printWorkItem(work aristutor.WorkItem) {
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
	workScreenProblem workScreenKind = "problem"
)

type workScreen struct {
	kind          workScreenKind
	kpIndex       int
	problemIndex  int
	problemNumber int
}

func runWorkItem(api, learnerID, courseID string, work aristutor.WorkItem, reader *bufio.Reader) error {
	screens := buildWorkScreens(work.Node)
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
			printWorkHelp(screen.kind)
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
		case "n", "next":
			if screen.kind == workScreenProblem && !workProblemCompleted(work, screen) {
				fmt.Println("answer this problem satisfactorily before moving on")
				continue
			}
			nextIndex := screenIndex + 1
			if nextIndex >= len(screens) {
				return finishCurrentWorkItem(api, learnerID, courseID, work, totalProblems)
			}
			screenIndex = nextIndex
			if err := saveWorkScreen(api, learnerID, courseID, work, screenIndex); err != nil {
				return err
			}
		case "a", "?", "ask":
			if screen.kind == workScreenProblem {
				fmt.Println("ask is only available on lesson screens; go back to the lesson screen for clarification")
				continue
			}
			if err := runTutorAsk(api, learnerID, courseID, work, screenIndex, reader); err != nil {
				return err
			}
		default:
			if screen.kind != workScreenProblem {
				fmt.Println("use next, back, ask, or quit")
				continue
			}
			kp := work.Node.KnowledgePoints[screen.kpIndex]
			problem := kp.Problems[screen.problemIndex]
			evaluation, _, err := submitAnswer(api, learnerID, courseID, aristutor.AnswerSubmission{
				SessionID:        work.Queue.SessionID,
				QueueID:          work.Queue.ID,
				NodeID:           work.Item.NodeID,
				KnowledgePointID: kp.ID,
				ProblemID:        problem.ID,
				Answer:           input,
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
				return finishCurrentWorkItem(api, learnerID, courseID, work, totalProblems)
			}
			screenIndex = nextIndex
			if err := saveWorkScreen(api, learnerID, courseID, work, screenIndex); err != nil {
				return err
			}
		}
	}
}

func runWorkOne(api, learnerID, courseID string, work aristutor.WorkItem, answerText string) error {
	screens := buildWorkScreens(work.Node)
	if len(screens) == 0 {
		return finishCurrentWorkItem(api, learnerID, courseID, work, 0)
	}
	screenIndex := currentScreenIndex(work, len(screens))
	screen := screens[screenIndex]
	totalProblems := countProblemScreens(screens)
	if screen.kind == workScreenLesson {
		if strings.TrimSpace(answerText) != "" {
			return fmt.Errorf("current work screen is a lesson; call work-one without an answer, then answer on the next problem screen")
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
	evaluation, _, err := submitAnswer(api, learnerID, courseID, aristutor.AnswerSubmission{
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

func runWorkOneQuestion(api, learnerID, courseID string, work aristutor.WorkItem, questionText string) error {
	screens := buildWorkScreens(work.Node)
	screenIndex := 0
	if len(screens) > 0 {
		screenIndex = currentScreenIndex(work, len(screens))
		if screens[screenIndex].kind == workScreenProblem {
			return fmt.Errorf("ask is only available on lesson screens; use work and go back to the lesson screen for clarification")
		}
	}
	answer, err := askTutor(api, learnerID, courseID, aristutor.TutorQuestion{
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

func currentScreenIndex(work aristutor.WorkItem, screenCount int) int {
	screenIndex := work.Position.ScreenIndex
	if screenIndex < 0 || screenIndex >= screenCount {
		return 0
	}
	return screenIndex
}

func buildWorkScreens(node aristutor.LessonNode) []workScreen {
	var screens []workScreen
	problemNumber := 0
	for kpIndex, kp := range node.KnowledgePoints {
		screens = append(screens, workScreen{kind: workScreenLesson, kpIndex: kpIndex})
		for problemIndex := range kp.Problems {
			problemNumber++
			screens = append(screens, workScreen{kind: workScreenProblem, kpIndex: kpIndex, problemIndex: problemIndex, problemNumber: problemNumber})
		}
	}
	return screens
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

func workProblemCompleted(work aristutor.WorkItem, screen workScreen) bool {
	if screen.kind != workScreenProblem {
		return false
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	problem := kp.Problems[screen.problemIndex]
	return problemCompleted(work.Position, kp.ID, problem.ID)
}

func problemCompleted(position aristutor.WorkPosition, kpID, problemID aristutor.ID) bool {
	for _, completed := range position.CompletedProblems {
		if completed.KnowledgePointID == kpID && completed.ProblemID == problemID {
			return true
		}
	}
	return false
}

func markWorkProblemCompleted(work *aristutor.WorkItem, kpID, problemID aristutor.ID) {
	if problemCompleted(work.Position, kpID, problemID) {
		return
	}
	work.Position.CompletedProblems = append(work.Position.CompletedProblems, aristutor.CompletedProblem{
		KnowledgePointID: kpID,
		ProblemID:        problemID,
	})
}

func printWorkScreen(work aristutor.WorkItem, index, total int, screen workScreen) {
	fmt.Printf("\n[%d/%d] queue=%s session=%s item=%s %s\n", index+1, total, work.Queue.ID, work.Queue.SessionID, work.Item.Type, work.Item.NodeID)
	fmt.Printf("%s\n", work.Node.Title)
	if work.Node.Summary != "" {
		fmt.Printf("%s\n", work.Node.Summary)
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	switch screen.kind {
	case workScreenLesson:
		fmt.Printf("\n%s\n\n%s\n\nExample:\n%s\n", kp.Title, kp.Exposition, kp.Example)
		fmt.Println("\nCommands: n/next, b/back, a/?/ask, q/quit")
	case workScreenProblem:
		fmt.Printf("\n%s\n\n", kp.Title)
		printProblem(screen.problemNumber, kp.Problems[screen.problemIndex])
		if workProblemCompleted(work, screen) {
			fmt.Println("\nCompleted. Commands: n/next, b/back, q/quit")
			return
		}
		fmt.Println("\nEnter an answer, or use: b/back, q/quit")
	}
}

func printWorkOneScreen(work aristutor.WorkItem, index, total int, screen workScreen) {
	fmt.Printf("[%d/%d] %s %s\n", index+1, total, work.Item.Type, work.Item.NodeID)
	fmt.Printf("%s\n", work.Node.Title)
	if work.Node.Summary != "" {
		fmt.Printf("%s\n", work.Node.Summary)
	}
	kp := work.Node.KnowledgePoints[screen.kpIndex]
	switch screen.kind {
	case workScreenLesson:
		fmt.Printf("\n%s\n\n%s\n\nExample:\n%s\n", kp.Title, kp.Exposition, kp.Example)
	case workScreenProblem:
		fmt.Printf("\n%s\n\n", kp.Title)
		printProblem(screen.problemNumber, kp.Problems[screen.problemIndex])
		if workProblemCompleted(work, screen) {
			fmt.Println("\nCompleted.")
		}
	}
}

func printWorkHelp(kind workScreenKind) {
	if kind == workScreenProblem {
		fmt.Println("Enter an answer to submit it. Commands: n/next if completed, b/back, q/quit. Ask is only available on lesson screens.")
		return
	}
	fmt.Println("Commands: n/next advances, b/back returns to the previous screen, a/?/ask queries the tutor, q/quit exits and saves position.")
}

func saveWorkScreen(api, learnerID, courseID string, work aristutor.WorkItem, screenIndex int) error {
	return recordWorkProgress(api, learnerID, courseID, aristutor.WorkProgressUpdate{
		SessionID:   work.Queue.SessionID,
		QueueID:     work.Queue.ID,
		NodeID:      work.Item.NodeID,
		ScreenIndex: screenIndex,
	})
}

func runTutorAsk(api, learnerID, courseID string, work aristutor.WorkItem, screenIndex int, reader *bufio.Reader) error {
	fmt.Print("ask> ")
	questionText, err := readAnswer(reader)
	if err != nil {
		return err
	}
	if strings.TrimSpace(questionText) == "" {
		fmt.Println("empty question")
		return nil
	}
	answer, err := askTutor(api, learnerID, courseID, aristutor.TutorQuestion{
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

func finishCurrentWorkItem(api, learnerID, courseID string, work aristutor.WorkItem, totalProblems int) error {
	profile, _, err := finishWorkItem(api, learnerID, courseID, work.Queue.SessionID, work.Item, totalProblems, totalProblems)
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

func printProblem(index int, problem aristutor.Problem) {
	fmt.Printf("Problem %d [%s]: %s\n", index, problem.Type, problem.Prompt)
	for _, choice := range problem.Choices {
		fmt.Printf("  %s. %s\n", choice.ID, choice.Text)
	}
}

func printEvaluation(evaluation aristutor.AnswerEvaluation) {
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
  export-course <id> --out f
  validate-course --file f
  compare-courses baseline.json candidate.json

learner:
  create-learner <id>   create/log a learner
  status <id>           show learner profile
  recent <id> <course>  show most recent queue
  work <id> <course>    progress through the next queue item interactively
  work-one <id> <course> [answer]
  work-one-question <id> <course> <question>
  events [id]           show action log

debug/workflow:
  frontier <id> <course>
  reviews <id> <course>
  generate-queue <id> <course> [--seed N] [--max N]
  next <id> <course>
  answer <id> <course> --node id --kp id --problem id --answer text [--queue id]
  ask <id> <course> --node id --question text [--screen N]
  finish <id> <course> <node> [--type lesson] --correct N --total N
  complete <id> <course> <node> --correct N --total N
  fail <id> <course> <node> [--kp id]
  review <id> <course> <node> --correct N --total N [--looked-up]

All endpoint-backed commands accept --api, defaulting to http://127.0.0.1:8080.
`)
}
