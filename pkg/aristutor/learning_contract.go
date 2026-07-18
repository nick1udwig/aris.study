package aristutor

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

func DefaultLearningContract() LearningContract {
	return LearningContract{
		Version: 1, PolicyVersion: LearningContractPolicyVersion,
		WeeklyMinutes: 120, DefaultSessionMinutes: 20, Goals: []LearningGoal{},
	}
}

func effectiveLearningContract(contract LearningContract) LearningContract {
	defaults := DefaultLearningContract()
	if contract.Version <= 0 {
		contract.Version = defaults.Version
	}
	if contract.PolicyVersion == "" {
		contract.PolicyVersion = defaults.PolicyVersion
	}
	if contract.WeeklyMinutes <= 0 {
		contract.WeeklyMinutes = defaults.WeeklyMinutes
	}
	if contract.DefaultSessionMinutes <= 0 {
		contract.DefaultSessionMinutes = defaults.DefaultSessionMinutes
	}
	if contract.Goals == nil {
		contract.Goals = []LearningGoal{}
	}
	return contract
}

func (s Service) UpdateLearningContract(learnerID ID, update LearningContractUpdate) (LearningContract, error) {
	if learnerID == "" {
		return LearningContract{}, errors.New("learner id is required")
	}
	profile, err := s.Learner(learnerID)
	if err != nil {
		return LearningContract{}, err
	}
	contract, err := s.validatedLearningContract(update)
	if err != nil {
		return LearningContract{}, err
	}
	current := effectiveLearningContract(profile.LearningContract)
	contract.Version = current.Version + 1
	contract.PolicyVersion = LearningContractPolicyVersion
	contract.UpdatedAt = s.now()
	event, err := NewEvent(EventLearningContractUpdated, learnerID, "", "", "", LearningContractUpdatedPayload{Contract: contract})
	if err != nil {
		return LearningContract{}, err
	}
	event.At = contract.UpdatedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return LearningContract{}, err
	}
	return contract, nil
}

func (s Service) validatedLearningContract(update LearningContractUpdate) (LearningContract, error) {
	if update.WeeklyMinutes < 30 || update.WeeklyMinutes > 7*24*60 {
		return LearningContract{}, errors.New("weekly_minutes must be between 30 and 10080")
	}
	if update.DefaultSessionMinutes < 5 || update.DefaultSessionMinutes > 240 {
		return LearningContract{}, errors.New("default_session_minutes must be between 5 and 240")
	}
	if len(update.Goals) > 20 {
		return LearningContract{}, errors.New("a learning contract supports at most 20 goals")
	}
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return LearningContract{}, err
	}
	capabilities := map[string]bool{}
	for courseID := range courses {
		courseCapabilities, capabilityErr := s.Capabilities(courseID)
		if capabilityErr != nil {
			return LearningContract{}, capabilityErr
		}
		for _, capability := range courseCapabilities {
			capabilities[capability.Ref.QualifiedID()] = true
		}
	}
	goals := make([]LearningGoal, 0, len(update.Goals))
	seenGoalIDs := map[ID]bool{}
	for index, input := range update.Goals {
		goal := input
		goal.Title = strings.TrimSpace(goal.Title)
		goal.Motivation = strings.TrimSpace(goal.Motivation)
		if goal.Title == "" {
			return LearningContract{}, fmt.Errorf("goal %d requires a title", index+1)
		}
		if goal.ID == "" {
			goal.ID = ID(fmt.Sprintf("goal_%d", index+1))
		}
		if seenGoalIDs[goal.ID] {
			return LearningContract{}, fmt.Errorf("duplicate goal id %q", goal.ID)
		}
		seenGoalIDs[goal.ID] = true
		if goal.Priority == 0 {
			goal.Priority = 3
		}
		if goal.Priority < 1 || goal.Priority > 5 {
			return LearningContract{}, fmt.Errorf("goal %q priority must be between 1 and 5", goal.ID)
		}
		goal.CourseIDs = uniqueSortedIDs(goal.CourseIDs)
		for _, courseID := range goal.CourseIDs {
			if _, ok := courses[courseID]; !ok {
				return LearningContract{}, fmt.Errorf("goal %q references unknown course %q", goal.ID, courseID)
			}
		}
		seenCapabilities := map[string]bool{}
		var targets []CapabilityRef
		for _, reference := range goal.TargetCapabilities {
			if err := validateCapabilityRef(reference); err != nil {
				return LearningContract{}, fmt.Errorf("goal %q: %w", goal.ID, err)
			}
			qualified := reference.QualifiedID()
			if !capabilities[qualified] {
				return LearningContract{}, fmt.Errorf("goal %q references unavailable capability %q", goal.ID, qualified)
			}
			if !seenCapabilities[qualified] {
				seenCapabilities[qualified] = true
				targets = append(targets, reference)
			}
		}
		sort.Slice(targets, func(i, j int) bool { return targets[i].QualifiedID() < targets[j].QualifiedID() })
		goal.TargetCapabilities = targets
		if len(goal.CourseIDs) == 0 && len(goal.TargetCapabilities) == 0 {
			return LearningContract{}, fmt.Errorf("goal %q requires a course or target capability", goal.ID)
		}
		if !goal.Deadline.IsZero() {
			goal.Deadline = goal.Deadline.UTC()
		}
		goals = append(goals, goal)
	}
	return LearningContract{
		WeeklyMinutes: update.WeeklyMinutes, DefaultSessionMinutes: update.DefaultSessionMinutes,
		Goals: goals, PreferredModalities: normalizedLimitedStrings(update.PreferredModalities, 12),
		Constraints: normalizedLimitedStrings(update.Constraints, 20),
	}, nil
}

func normalizedLimitedStrings(values []string, limit int) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
		if len(out) == limit {
			break
		}
	}
	return out
}

func uniqueSortedIDs(values []ID) []ID {
	seen := map[ID]bool{}
	out := make([]ID, 0, len(values))
	for _, value := range values {
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	sortIDs(out)
	return out
}
