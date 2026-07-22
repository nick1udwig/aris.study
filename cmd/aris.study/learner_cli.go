package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"aris.study/pkg/arisstudy"
)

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
