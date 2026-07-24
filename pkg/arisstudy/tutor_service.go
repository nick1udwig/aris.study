package arisstudy

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func (s Service) AskTutor(ctx context.Context, question TutorQuestion) (TutorAnswer, error) {
	if s.Tutor == nil {
		return TutorAnswer{}, errors.New("tutor is not configured")
	}
	if strings.TrimSpace(question.Question) == "" {
		return TutorAnswer{}, errors.New("question is required")
	}
	if question.NodeID == "" {
		return TutorAnswer{}, errors.New("node_id is required; ask is only available on lesson screens")
	}
	question.Conversation = normalizedTutorConversation(question.Conversation)
	course, err := s.Course(question.CourseID)
	if err != nil {
		return TutorAnswer{}, err
	}
	learner, err := s.Learner(question.LearnerID)
	if err != nil {
		return TutorAnswer{}, err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return TutorAnswer{}, err
	}
	node, ok := graph.Nodes[question.NodeID]
	if !ok {
		return TutorAnswer{}, fmt.Errorf("node %q not found", question.NodeID)
	}
	if question.KnowledgePointID != "" {
		found := false
		for _, knowledgePoint := range node.KnowledgePoints {
			if knowledgePoint.ID == question.KnowledgePointID {
				found = true
				break
			}
		}
		if !found {
			return TutorAnswer{}, fmt.Errorf("knowledge point %q not found in node %q", question.KnowledgePointID, question.NodeID)
		}
	}
	if question.ProblemID != "" {
		if question.KnowledgePointID == "" {
			return TutorAnswer{}, errors.New("knowledge_point_id is required when problem_id is provided")
		}
		if _, _, _, err := findProblem(course, question.NodeID, question.KnowledgePointID, question.ProblemID); err != nil {
			return TutorAnswer{}, err
		}
	}
	version, err := s.actionContentVersion(learner, course, question.QueueID, question.NodeID, question.KnowledgePointID, question.ProblemID)
	if err != nil {
		return TutorAnswer{}, err
	}
	if screenIndex, ok := storedWorkScreen(learner, question.CourseID, question.QueueID, question.NodeID); ok {
		question.ScreenIndex = screenIndex
	}
	if question.QueueID != "" {
		if queue, active := learner.Queues[question.CourseID]; active && queue.ID == question.QueueID && (question.SessionID == "" || queue.SessionID == question.SessionID) {
			items := queueItemsForNode(queue, question.NodeID)
			if len(items) > 0 {
				node = problemsForActiveQueueItem(node, items[0], learner, question.CourseID, queue)
				if bet, activeBet := activeLessonBet(learner, question.CourseID, queue.ID, question.NodeID); activeBet && items[0].Type == QueueLesson {
					node = problemsForSelectedProblems(node, bet.SelectedProblems)
				}
			}
		}
	}
	isProblem, err := isProblemScreen(node, question.ScreenIndex)
	if err != nil {
		return TutorAnswer{}, err
	}
	if isProblem {
		return TutorAnswer{}, errors.New("ask is only available on lesson screens")
	}
	page, err := tutorLessonPage(node, question.ScreenIndex)
	if err != nil {
		return TutorAnswer{}, err
	}
	node = lessonOnlyNode(node)
	s.Logger.Debugf("tutor question start learner=%s course=%s node=%s screen=%d", question.LearnerID, question.CourseID, question.NodeID, question.ScreenIndex)
	answer, err := s.Tutor.AskTutor(ctx, TutorRequest{
		Course:        course,
		Node:          node,
		LessonPage:    page,
		Learner:       learner,
		Question:      question,
		Introspection: newServiceTutorContextReader(s, question.LearnerID),
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	event, err := NewEvent(EventTutorAsked, question.LearnerID, question.CourseID, question.SessionID, question.NodeID, TutorAskedPayload{
		QueueID:          question.QueueID,
		KnowledgePointID: question.KnowledgePointID,
		ProblemID:        question.ProblemID,
		Question:         question.Question,
		Answer:           answer.Answer,
		ScreenIndex:      question.ScreenIndex,
		Tutor:            answer.Tutor,
		ContentVersion:   version,
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return TutorAnswer{}, err
	}
	if question.QueueID != "" {
		if _, assistanceErr := s.RecordAssistance(AssistanceRequest{
			LearnerID: question.LearnerID, CourseID: question.CourseID,
			SessionID: question.SessionID, QueueID: question.QueueID, NodeID: question.NodeID,
			KnowledgePointID: question.KnowledgePointID, ProblemID: question.ProblemID,
			Kind: AssistanceTutorDialogue, Level: 2, Target: "lesson understanding",
			ContentRevealed: true,
		}, "tutor:"+answer.Tutor); assistanceErr != nil {
			s.Logger.Errorf("record tutor assistance learner=%s queue=%s node=%s error=%v", question.LearnerID, question.QueueID, question.NodeID, assistanceErr)
		}
	}
	supplyItem := QueueItem{Type: QueueLesson, NodeID: question.NodeID}
	if queue, ok := learner.Queues[question.CourseID]; ok && (question.QueueID == "" || queue.ID == question.QueueID) {
		for _, candidate := range queue.Items {
			if candidate.NodeID == question.NodeID {
				supplyItem = candidate
				break
			}
		}
	}
	statuses, supplyErr := s.EnsureFreshItemSupply(question.LearnerID, question.CourseID, supplyItem, FreshItemTriggerTutor)
	if supplyErr != nil {
		s.Logger.Errorf("tutor fresh-item supply scheduling failed learner=%s node=%s error=%v", question.LearnerID, question.NodeID, supplyErr)
	} else {
		answer.ContentSupply = statuses
	}
	s.Logger.Debugf("event appended type=%s learner=%s course=%s node=%s tutor=%s", event.Type, question.LearnerID, question.CourseID, question.NodeID, answer.Tutor)
	return answer, nil
}

func (s Service) AskGeneralTutor(ctx context.Context, question TutorQuestion) (TutorAnswer, error) {
	if s.Tutor == nil {
		return TutorAnswer{}, errors.New("tutor is not configured")
	}
	if strings.TrimSpace(question.Question) == "" {
		return TutorAnswer{}, errors.New("question is required")
	}
	if question.LearnerID == "" {
		return TutorAnswer{}, errors.New("learner_id is required")
	}
	question.Conversation = normalizedTutorConversation(question.Conversation)
	courses, err := s.CourseCatalog()
	if err != nil {
		return TutorAnswer{}, err
	}
	if question.GoalCourseID != "" {
		knownCourse := false
		for _, course := range courses {
			if course.ID == question.GoalCourseID {
				knownCourse = true
				break
			}
		}
		if !knownCourse {
			return TutorAnswer{}, fmt.Errorf("goal_course_id references unknown course %q", question.GoalCourseID)
		}
	}
	learner, err := s.Learner(question.LearnerID)
	if err != nil {
		return TutorAnswer{}, err
	}
	s.Logger.Debugf("general tutor question start learner=%s courses=%d", question.LearnerID, len(courses))
	answer, err := s.Tutor.AskTutor(ctx, TutorRequest{
		Courses:       courses,
		Learner:       learner,
		Question:      question,
		Introspection: newServiceTutorContextReader(s, question.LearnerID),
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	goalApplied := false
	if answer.GoalDecision != nil {
		decision := *answer.GoalDecision
		intent := TutorGoalIntent(strings.ToLower(strings.TrimSpace(string(decision.Intent))))
		operation := strings.ToLower(strings.TrimSpace(decision.Action.Operation))
		switch intent {
		case TutorGoalIntentStatus:
			if operation != "" && operation != "none" {
				s.Logger.Warnf("ignored goal action on status intent learner=%s operation=%s", question.LearnerID, operation)
			}
			answer.Answer = tutorGoalStatusAnswer(learner.LearningContract, question.GoalCourseID)
		case TutorGoalIntentSave, TutorGoalIntentRevise, TutorGoalIntentRemove:
			if decisionErr := validateTutorGoalMutationDecision(question.Question, decision); decisionErr != nil {
				s.Logger.Warnf("rejected tutor goal decision learner=%s intent=%s error=%v", question.LearnerID, intent, decisionErr)
				answer.Answer = "I understood that as a request to change your learning goal, but I couldn’t validate the requested action. Nothing was changed."
				break
			}
			contract, changed, updateErr := s.applyTutorGoalAction(question.LearnerID, question.GoalCourseID, decision.Action)
			if updateErr != nil {
				return TutorAnswer{}, updateErr
			}
			if changed {
				answer.LearningContract = &contract
				answer.Answer = tutorGoalActionConfirmation(decision)
				goalApplied = true
			}
		default:
			if operation != "" && operation != "none" {
				s.Logger.Warnf("ignored goal action without mutation intent learner=%s intent=%s operation=%s", question.LearnerID, intent, operation)
				answer.Answer = "I haven’t changed your learning goal."
			}
		}
	}
	payload := TutorAskedPayload{
		Question: question.Question,
		Answer:   answer.Answer,
		Tutor:    answer.Tutor,
	}
	if answer.GoalDecision != nil {
		payload.GoalIntent = strings.ToLower(strings.TrimSpace(string(answer.GoalDecision.Intent)))
		payload.GoalEvidence = strings.TrimSpace(answer.GoalDecision.Evidence)
		payload.GoalOperation = strings.ToLower(strings.TrimSpace(answer.GoalDecision.Action.Operation))
		payload.GoalApplied = goalApplied
	}
	event, err := NewEvent(EventTutorAsked, question.LearnerID, "", "", "", payload)
	if err != nil {
		return TutorAnswer{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return TutorAnswer{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s tutor=%s scope=general", event.Type, question.LearnerID, answer.Tutor)
	return answer, nil
}

func normalizedTutorConversation(turns []TutorConversationTurn) []TutorConversationTurn {
	if len(turns) > 12 {
		turns = turns[len(turns)-12:]
	}
	normalized := make([]TutorConversationTurn, 0, len(turns))
	for _, turn := range turns {
		role := strings.ToLower(strings.TrimSpace(turn.Role))
		switch role {
		case "learner", "user":
			role = "learner"
		case "tutor", "assistant":
			role = "tutor"
		default:
			continue
		}
		content := strings.TrimSpace(turn.Content)
		if content == "" {
			continue
		}
		runes := []rune(content)
		if len(runes) > 4000 {
			content = string(runes[:4000])
		}
		normalized = append(normalized, TutorConversationTurn{Role: role, Content: content})
	}
	return normalized
}

func validateTutorGoalMutationDecision(question string, decision TutorGoalDecision) error {
	intent := TutorGoalIntent(strings.ToLower(strings.TrimSpace(string(decision.Intent))))
	operation := strings.ToLower(strings.TrimSpace(decision.Action.Operation))
	switch intent {
	case TutorGoalIntentSave, TutorGoalIntentRevise:
		if operation != "upsert" {
			return fmt.Errorf("intent %q requires an upsert action", intent)
		}
	case TutorGoalIntentRemove:
		if operation != "remove" {
			return fmt.Errorf("intent %q requires a remove action", intent)
		}
	default:
		return fmt.Errorf("intent %q is not a goal mutation", intent)
	}
	evidence := strings.TrimSpace(decision.Evidence)
	if evidence == "" {
		return errors.New("goal mutation requires evidence from the latest learner message")
	}
	if !strings.Contains(strings.ToLower(question), strings.ToLower(evidence)) {
		return errors.New("goal mutation evidence is not an exact span of the latest learner message")
	}
	return nil
}

func tutorGoalActionConfirmation(decision TutorGoalDecision) string {
	switch TutorGoalIntent(strings.ToLower(strings.TrimSpace(string(decision.Intent)))) {
	case TutorGoalIntentSave:
		return fmt.Sprintf("Done — I saved your learning goal: %s", strings.TrimSpace(decision.Action.Title))
	case TutorGoalIntentRevise:
		return fmt.Sprintf("Done — I updated your learning goal: %s", strings.TrimSpace(decision.Action.Title))
	case TutorGoalIntentRemove:
		return "Done — I removed that learning goal."
	default:
		return "Done — I updated your learning goals."
	}
}

func tutorGoalStatusAnswer(contract LearningContract, preferredCourseID ID) string {
	contract = effectiveLearningContract(contract)
	goals := make([]LearningGoal, 0, len(contract.Goals))
	for _, goal := range contract.Goals {
		if preferredCourseID == "" || idInSlice(goal.CourseIDs, preferredCourseID) {
			goals = append(goals, goal)
		}
	}
	if len(goals) == 0 {
		if preferredCourseID != "" {
			return "No — it isn’t saved yet. I don’t see a learning goal for this course."
		}
		return "No — you don’t have a saved learning goal yet."
	}
	if len(goals) == 1 {
		if preferredCourseID != "" {
			return fmt.Sprintf("Yes — it’s saved. Your learning goal for this course is: %s", goals[0].Title)
		}
		return fmt.Sprintf("Yes — it’s saved. Your learning goal is: %s", goals[0].Title)
	}
	var answer strings.Builder
	fmt.Fprintf(&answer, "You have %d saved learning goals:", len(goals))
	for _, goal := range goals {
		fmt.Fprintf(&answer, "\n- %s", goal.Title)
	}
	return answer.String()
}

func (s Service) ReportPage(report PageReport) error {
	_, err := s.ReportPageWithID(report)
	return err
}

func (s Service) ReportPageWithID(report PageReport) (ID, error) {
	report.Message = strings.TrimSpace(report.Message)
	report.PageKind = strings.ToLower(strings.TrimSpace(report.PageKind))
	if report.LearnerID == "" || report.CourseID == "" || report.NodeID == "" {
		return "", errors.New("learner_id, course_id, and node_id are required")
	}
	if report.Message == "" {
		return "", errors.New("report message is required")
	}
	if report.ScreenIndex < 0 {
		return "", errors.New("screen_index cannot be negative")
	}
	if len(report.Message) > 4000 {
		return "", errors.New("report message must be at most 4000 characters")
	}
	switch report.PageKind {
	case "lesson", "example", "problem":
	default:
		return "", errors.New("page_kind must be lesson, example, or problem")
	}
	course, err := s.Course(report.CourseID)
	if err != nil {
		return "", err
	}
	learner, err := s.Learner(report.LearnerID)
	if err != nil {
		return "", err
	}
	report.ContentVersion, err = s.actionContentVersion(
		learner, course, report.QueueID, report.NodeID, report.KnowledgePointID, report.ProblemID,
	)
	if err != nil {
		return "", err
	}
	graph, err := NewGraph(course)
	if err != nil {
		return "", err
	}
	node, ok := graph.Nodes[report.NodeID]
	if !ok {
		return "", fmt.Errorf("node %q not found", report.NodeID)
	}
	if report.KnowledgePointID != "" {
		found := false
		for _, knowledgePoint := range node.KnowledgePoints {
			if knowledgePoint.ID == report.KnowledgePointID {
				found = true
				break
			}
		}
		if !found {
			return "", fmt.Errorf("knowledge point %q not found in node %q", report.KnowledgePointID, report.NodeID)
		}
	}
	if report.ProblemID != "" {
		if report.KnowledgePointID == "" {
			return "", errors.New("knowledge_point_id is required when problem_id is provided")
		}
		if _, _, _, err := findProblem(course, report.NodeID, report.KnowledgePointID, report.ProblemID); err != nil {
			return "", err
		}
	}
	if report.PageKind == "problem" && report.ProblemID == "" {
		return "", errors.New("problem_id is required for a problem page report")
	}
	event, err := NewEvent(EventPageReported, report.LearnerID, report.CourseID, report.SessionID, report.NodeID, report)
	if err != nil {
		return "", err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return "", err
	}
	s.Logger.Errorf(
		"learner page report learner=%s course=%s session=%s queue=%s node=%s knowledge_point=%s problem=%s screen=%d page_kind=%s message=%q",
		report.LearnerID,
		report.CourseID,
		report.SessionID,
		report.QueueID,
		report.NodeID,
		report.KnowledgePointID,
		report.ProblemID,
		report.ScreenIndex,
		report.PageKind,
		report.Message,
	)
	return ID("report_" + string(event.ID)), nil
}
