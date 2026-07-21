package arisstudy

import (
	"fmt"
	"strings"
	"time"
)

func (s Service) todayActivityCandidates(learner LearnerProfile, contract LearningContract, courses map[ID]Course, enrolled map[ID]bool, now time.Time) ([]rankedTodayCandidate, error) {
	attempts, err := s.Store.ActivityAttempts(learner.LearnerID)
	if err != nil {
		return nil, err
	}
	attempted := map[string]ActivityAttemptStatus{}
	var ranked []rankedTodayCandidate
	for _, stored := range attempts {
		key := activityIdentity(stored.ActivityID, stored.ActivityVersion)
		if _, exists := attempted[key]; !exists || stored.Status == AttemptActive {
			attempted[key] = stored.Status
		}
		if stored.Status != AttemptActive {
			continue
		}
		attempt, _, attemptErr := s.ActivityAttempt(learner.LearnerID, stored.ID)
		if attemptErr != nil {
			return nil, attemptErr
		}
		if !attempt.StageAvailableAt.IsZero() && attempt.StageAvailableAt.After(now) {
			continue
		}
		candidate := todayActivityCandidate(attempt.Definition, contract, courses, now)
		candidate.ID = ID(fmt.Sprintf("today|activity|resume|%s", attempt.ID))
		candidate.AttemptID = attempt.ID
		candidate.Resume = true
		candidate.HardConstraint = true
		candidate.StageAvailableAt = attempt.StageAvailableAt
		candidate.EstimatedMinutes = remainingActivityMinutes(attempt)
		candidate.ExpectedDurableGain = roundPolicyScore(1.5 + activityGoalWeight(contract, attempt.Definition, now))
		candidate.ValuePerMinute = roundPolicyScore(candidate.ExpectedDurableGain / float64(candidate.EstimatedMinutes))
		candidate.PrerequisiteStatus = "The activity is already active; its authored stage boundary remains in force."
		candidate.WhyNow = "Resume this bounded activity before changing context; its sources, drafts, assistance boundary, and next evidence step are preserved."
		if !attempt.StageAvailableAt.IsZero() {
			candidate.ExpectedDurableGain = roundPolicyScore(candidate.ExpectedDurableGain + .7)
			candidate.ValuePerMinute = roundPolicyScore(candidate.ExpectedDurableGain / float64(candidate.EstimatedMinutes))
			candidate.WhyNow = "The spacing interval has elapsed. Retrieve now while the delayed evidence window is useful, without reopening withheld sources."
			candidate.PrerequisiteStatus = "Prior stages are complete and the authored retrieval delay has elapsed."
		}
		ranked = append(ranked, rankedTodayCandidate{candidate: candidate, class: 0, dueAt: attempt.StageAvailableAt})
	}

	definitions, err := s.Store.ActivityDefinitions()
	if err != nil {
		return nil, err
	}
	latest := map[ID]ActivityDefinition{}
	for _, definition := range definitions {
		prior, exists := latest[definition.ID]
		if !exists || definition.CreatedAt.After(prior.CreatedAt) ||
			(definition.CreatedAt.Equal(prior.CreatedAt) && definition.Version > prior.Version) {
			latest[definition.ID] = definition
		}
	}
	readingReady := map[string]ReadingRecommendation{}
	recommendations, recommendationErr := s.ReadingRecommendations(learner.LearnerID)
	if recommendationErr != nil {
		return nil, recommendationErr
	}
	if recommendations.Recommended != nil && recommendations.Recommended.Readiness == "ready now" {
		readingReady[activityIdentity(recommendations.Recommended.Guide.ActivityID, recommendations.Recommended.Guide.ActivityVersion)] = *recommendations.Recommended
	}
	for _, recommendation := range recommendations.Alternatives {
		if recommendation.Readiness == "ready now" {
			readingReady[activityIdentity(recommendation.Guide.ActivityID, recommendation.Guide.ActivityVersion)] = recommendation
		}
	}

	ids := make([]ID, 0, len(latest))
	for id := range latest {
		ids = append(ids, id)
	}
	sortIDs(ids)
	for _, id := range ids {
		definition := latest[id]
		if definition.Kind == ActivityLesson {
			continue
		}
		if !activityServesEnrolledCourse(definition, enrolled) {
			continue
		}
		key := activityIdentity(definition.ID, definition.Version)
		if status := attempted[key]; status == AttemptActive || status == AttemptCompleted {
			continue
		}
		readingRecommendation, isReadyReading := readingReady[key]
		if definition.Kind == ActivityReading && !isReadyReading {
			continue
		}
		candidate := todayActivityCandidate(definition, contract, courses, now)
		candidate.ID = ID(fmt.Sprintf("today|activity|new|%s|%s", definition.ID, definition.Version))
		candidate.EstimatedMinutes = maxInt(5, definition.EstimatedMinutes)
		gain := 1.0 + activityGoalWeight(contract, definition, now)
		switch definition.Kind {
		case ActivityStudio:
			gain += .35
			candidate.WhyNow = "A goal-aligned Studio cycle will create, critique, independently assess, and later transfer an artifact rather than stopping at explanation."
		case ActivityReading:
			gain += readingRecommendation.Score / 10
			candidate.WhyNow = readingRecommendation.Why
			candidate.PrerequisiteStatus = readingRecommendation.Readiness
			if readingRecommendation.GoalServed != "" {
				candidate.GoalServed = readingRecommendation.GoalServed
			}
		default:
			candidate.WhyNow = "This bounded workspace targets your current goals with a preserved artifact and explicit evidence boundary."
		}
		candidate.ExpectedDurableGain = roundPolicyScore(gain)
		candidate.ValuePerMinute = roundPolicyScore(gain / float64(candidate.EstimatedMinutes))
		ranked = append(ranked, rankedTodayCandidate{candidate: candidate, class: 3})
	}
	return ranked, nil
}

func activityServesEnrolledCourse(definition ActivityDefinition, enrolled map[ID]bool) bool {
	if enrolled[definition.CourseID] {
		return true
	}
	for _, target := range definition.CapabilityTargets {
		if enrolled[target.CourseID] {
			return true
		}
	}
	return false
}

func todayActivityCandidate(definition ActivityDefinition, contract LearningContract, courses map[ID]Course, now time.Time) TodayCandidate {
	goalIDs, goalTitle, _ := matchingGoalsForActivity(contract, definition, now)
	courseTitle := "Learning workspaces"
	if course, exists := courses[definition.CourseID]; exists {
		courseTitle = course.Title
	}
	return TodayCandidate{
		Surface: "activity", CourseID: definition.CourseID, CourseTitle: courseTitle,
		NodeID: definition.NodeID, NodeTitle: definition.Title,
		ActivityID: definition.ID, ActivityVersion: definition.Version, ActivityKind: definition.Kind,
		TargetCapabilities: definition.CapabilityTargets, GoalIDs: goalIDs, GoalServed: goalTitle,
		PrerequisiteStatus: "The activity's authored eligibility and source boundaries are satisfied.",
	}
}

func matchingGoalsForActivity(contract LearningContract, definition ActivityDefinition, now time.Time) ([]ID, string, float64) {
	targets := map[string]bool{}
	for _, target := range definition.CapabilityTargets {
		targets[target.QualifiedID()] = true
	}
	var ids []ID
	var titles []string
	weight := 0.0
	for _, goal := range contract.Goals {
		matches := idInSlice(goal.CourseIDs, definition.CourseID)
		for _, target := range goal.TargetCapabilities {
			if targets[target.QualifiedID()] {
				matches = true
			}
		}
		if !matches {
			continue
		}
		ids = append(ids, goal.ID)
		titles = append(titles, goal.Title)
		weight += .12 * float64(goal.Priority)
		if !goal.Deadline.IsZero() {
			days := goal.Deadline.Sub(now).Hours() / 24
			if days <= 7 {
				weight += .35
			} else if days <= 30 {
				weight += .15
			}
		}
	}
	return ids, strings.Join(titles, "; "), weight
}

func activityGoalWeight(contract LearningContract, definition ActivityDefinition, now time.Time) float64 {
	_, _, weight := matchingGoalsForActivity(contract, definition, now)
	return weight
}

func remainingActivityMinutes(attempt ActivityAttempt) int {
	if attempt.CurrentStageIndex < 0 || attempt.CurrentStageIndex >= len(attempt.Definition.Stages) {
		return 5
	}
	minutes := attempt.Definition.Stages[attempt.CurrentStageIndex].EstimatedMinutes
	if minutes <= 0 {
		minutes = 5
	}
	return maxInt(5, minInt(240, minutes))
}

func activityIdentity(id ID, version string) string {
	return string(id) + "@" + version
}
