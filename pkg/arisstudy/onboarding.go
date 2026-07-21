package arisstudy

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	onboardingGoalID            ID = "goal-onboarding"
	maximumOnboardingGoalRunes     = 160
	maximumRequestedCourses        = 8
	maximumRequestedCourseRunes    = 160
	maximumOnboardingAttempts      = 3
)

// CompleteOnboarding records the first-login interview and, when the learner
// chose courses, turns their answer into an immediately useful learning goal.
// The planning revision makes concurrent completions collapse to one durable
// event instead of racing to overwrite the learner projection.
func (s Service) CompleteOnboarding(learnerID ID, request CompleteOnboardingRequest) (CompleteOnboardingResult, error) {
	if learnerID == "" {
		return CompleteOnboardingResult{}, errors.New("learner id is required")
	}
	existing, err := s.Learner(learnerID)
	if err != nil {
		return CompleteOnboardingResult{}, err
	}
	if learnerOnboardingCompleted(existing.Onboarding) {
		return onboardingResult(existing), nil
	}
	goal := strings.TrimSpace(request.Goal)
	if goal == "" {
		return CompleteOnboardingResult{}, errors.New("an onboarding goal is required")
	}
	if utf8.RuneCountInString(goal) > maximumOnboardingGoalRunes {
		return CompleteOnboardingResult{}, fmt.Errorf("onboarding goal must be at most %d characters", maximumOnboardingGoalRunes)
	}
	requestedCourses, err := validateRequestedCourses(request.RequestedCourses)
	if err != nil {
		return CompleteOnboardingResult{}, err
	}

	for attempt := 0; attempt < maximumOnboardingAttempts; attempt++ {
		profile, planningRevision, err := s.Store.LearnerWithPlanningVersion(learnerID)
		if err != nil {
			return CompleteOnboardingResult{}, err
		}
		if learnerOnboardingCompleted(profile.Onboarding) {
			return onboardingResult(profile), nil
		}

		courses, err := s.Store.LoadCourses()
		if err != nil {
			return CompleteOnboardingResult{}, err
		}
		courseIDs := uniqueSortedIDs(request.CourseIDs)
		for _, courseID := range courseIDs {
			if _, exists := courses[courseID]; !exists {
				return CompleteOnboardingResult{}, fmt.Errorf("onboarding references unknown course %q", courseID)
			}
		}

		current := effectiveLearningContract(profile.LearningContract)
		goals := make([]LearningGoal, 0, len(current.Goals)+1)
		for _, existing := range current.Goals {
			if existing.ID != onboardingGoalID {
				goals = append(goals, existing)
			}
		}
		if len(courseIDs) > 0 {
			goals = append(goals, LearningGoal{
				ID: onboardingGoalID, Title: goal, CourseIDs: courseIDs, Priority: 4,
			})
		}
		contract, err := s.validatedLearningContract(LearningContractUpdate{
			WeeklyMinutes: current.WeeklyMinutes, DefaultSessionMinutes: current.DefaultSessionMinutes,
			Goals: goals, PreferredModalities: current.PreferredModalities, Constraints: current.Constraints,
		})
		if err != nil {
			return CompleteOnboardingResult{}, err
		}
		now := s.now()
		contract.Version = current.Version + 1
		contract.PolicyVersion = LearningContractPolicyVersion
		contract.UpdatedAt = now
		onboarding := LearnerOnboarding{
			Version: LearnerOnboardingVersion, Completed: true, Goal: goal, CourseIDs: courseIDs,
			RequestedCourses: requestedCourses, CompletedAt: now,
		}
		interests := onboardingInterests(profile.Interests, goal, courseIDs, requestedCourses, courses)
		event, err := NewEvent(EventOnboardingCompleted, learnerID, "", "", "", OnboardingCompletedPayload{
			Onboarding: onboarding, Contract: contract, Interests: interests,
		})
		if err != nil {
			return CompleteOnboardingResult{}, err
		}
		event.At = now
		appended, err := s.Store.AppendEventIfPlanningVersion(event, planningRevision)
		if err != nil {
			return CompleteOnboardingResult{}, err
		}
		if appended {
			return CompleteOnboardingResult{Onboarding: onboarding, LearningContract: contract, Interests: interests}, nil
		}
	}
	return CompleteOnboardingResult{}, errors.New("learner changed while onboarding was being completed; try again")
}

func learnerOnboardingCompleted(onboarding LearnerOnboarding) bool {
	return onboarding.Completed || !onboarding.CompletedAt.IsZero()
}

func onboardingResult(profile LearnerProfile) CompleteOnboardingResult {
	return CompleteOnboardingResult{
		Onboarding: profile.Onboarding, LearningContract: effectiveLearningContract(profile.LearningContract),
		Interests: append([]string(nil), profile.Interests...),
	}
}

func validateRequestedCourses(values []string) ([]string, error) {
	seen := map[string]bool{}
	requested := make([]string, 0, len(values))
	for _, input := range values {
		value := strings.TrimSpace(input)
		key := strings.ToLower(value)
		if value == "" || seen[key] {
			continue
		}
		if utf8.RuneCountInString(value) > maximumRequestedCourseRunes {
			return nil, fmt.Errorf("requested course must be at most %d characters", maximumRequestedCourseRunes)
		}
		seen[key] = true
		requested = append(requested, value)
		if len(requested) > maximumRequestedCourses {
			return nil, fmt.Errorf("onboarding supports at most %d requested courses", maximumRequestedCourses)
		}
	}
	return requested, nil
}

func onboardingInterests(existing []string, goal string, courseIDs []ID, requested []string, courses map[ID]Course) []string {
	values := append([]string(nil), existing...)
	values = append(values, goal)
	for _, courseID := range courseIDs {
		values = append(values, courses[courseID].Title)
	}
	values = append(values, requested...)
	return normalizedLimitedStrings(values, 32)
}
