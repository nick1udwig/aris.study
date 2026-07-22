package main

import (
	"bufio"
	"encoding/json"
	"errors"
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
	var responseError *httpResponseError
	return errors.As(err, &responseError) &&
		(responseError.Code == "queue_unavailable" || responseError.Code == "course_release_changed")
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
