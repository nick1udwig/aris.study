package aristutor

import (
	"fmt"
	"math"
	"sort"
	"time"
)

func (s Service) SessionDebrief(learnerID, sessionID ID) (SessionDebrief, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return SessionDebrief{}, err
	}
	if sessionID == "" {
		if value, ok := learner.Metadata["last_session_id"].(string); ok {
			sessionID = ID(value)
		}
	}
	if sessionID == "" {
		return SessionDebrief{}, fmt.Errorf("session id is required and no recent session exists")
	}
	events, err := s.Store.EventsForLearner(learnerID)
	if err != nil {
		return SessionDebrief{}, err
	}
	debrief := SessionDebrief{LearnerID: learnerID, SessionID: sessionID, Capabilities: []CapabilityRef{}}
	capabilities := map[string]CapabilityRef{}
	var durationMS int64
	for _, event := range events {
		if event.SessionID != sessionID {
			continue
		}
		if debrief.StartedAt.IsZero() || event.At.Before(debrief.StartedAt) {
			debrief.StartedAt = event.At
		}
		if debrief.EndedAt.IsZero() || event.At.After(debrief.EndedAt) {
			debrief.EndedAt = event.At
		}
		if event.CourseID != "" {
			debrief.CourseID = event.CourseID
		}
		if event.Type == EventSessionStarted {
			if raw, ok := event.Payload["started_at"].(string); ok {
				if startedAt, parseErr := time.Parse(time.RFC3339Nano, raw); parseErr == nil {
					debrief.StartedAt = startedAt
				}
			}
		}
		if event.Type != EventProblemAnswered {
			continue
		}
		var payload ProblemAnsweredPayload
		if err := decodePayload(event.Payload, &payload); err != nil {
			return SessionDebrief{}, err
		}
		debrief.Attempts++
		durationMS += payload.DurationMS
		if payload.Satisfactory {
			debrief.Satisfactory++
		}
		for _, observation := range payload.Evidence {
			capabilities[observation.Capability.QualifiedID()] = observation.Capability
			if !observation.Eligible {
				continue
			}
			if observation.Independent {
				debrief.IndependentEvidence++
			} else {
				debrief.AssistedEvidence++
			}
		}
	}
	if debrief.StartedAt.IsZero() {
		return SessionDebrief{}, fmt.Errorf("session %q was not found for learner %q", sessionID, learnerID)
	}
	debrief.ActiveMinutes = int(math.Ceil(float64(durationMS) / float64(time.Minute/time.Millisecond)))
	debrief.ActiveMinutes = maxInt(debrief.ActiveMinutes, debrief.Attempts)
	for _, reference := range capabilities {
		debrief.Capabilities = append(debrief.Capabilities, reference)
	}
	sort.Slice(debrief.Capabilities, func(i, j int) bool {
		return debrief.Capabilities[i].QualifiedID() < debrief.Capabilities[j].QualifiedID()
	})
	if debrief.IndependentEvidence > 0 {
		debrief.Wins = append(debrief.Wins, fmt.Sprintf("%d independent criterion judgment(s) can support capability projections.", debrief.IndependentEvidence))
	}
	if debrief.Satisfactory > 0 {
		debrief.Wins = append(debrief.Wins, fmt.Sprintf("%d of %d submitted task(s) were satisfactory.", debrief.Satisfactory, debrief.Attempts))
	}
	if debrief.AssistedEvidence > 0 {
		debrief.FollowUps = append(debrief.FollowUps, "Assisted success will return as a fresh no-help confirmation before certification.")
	}
	if debrief.Satisfactory < debrief.Attempts {
		debrief.FollowUps = append(debrief.FollowUps, "Unsatisfactory evidence remains localized to its capability and may trigger targeted remediation.")
	}
	debrief.Summary = fmt.Sprintf(
		"You completed %d task attempt(s), producing %d independent and %d assisted criterion observation(s).",
		debrief.Attempts, debrief.IndependentEvidence, debrief.AssistedEvidence,
	)
	plan, planErr := s.Today(learnerID, 0)
	if planErr == nil && len(plan.Items) > 0 {
		next := plan.Items[0]
		debrief.Next = &next
	}
	return debrief, nil
}

func (s Service) WeeklyOutlook(learnerID ID) (WeeklyOutlook, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return WeeklyOutlook{}, err
	}
	contract := effectiveLearningContract(learner.LearningContract)
	now := s.now()
	used, err := s.studyMinutesSince(learnerID, now.Add(-7*24*time.Hour))
	if err != nil {
		return WeeklyOutlook{}, err
	}
	remaining := maxInt(0, contract.WeeklyMinutes-used)
	outlook := WeeklyOutlook{
		LearnerID: learnerID, GeneratedAt: now, WeeklyMinutes: contract.WeeklyMinutes,
		UsedMinutes: used, RemainingMinutes: remaining, Upcoming: []OutlookDay{},
	}
	if contract.DefaultSessionMinutes > 0 {
		outlook.SuggestedSessions = int(math.Ceil(float64(remaining) / float64(contract.DefaultSessionMinutes)))
	}
	dueByDate := map[string]int{}
	seenCapabilityNodes := map[string]bool{}
	nodeCourses := map[ID]ID{}
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return WeeklyOutlook{}, err
	}
	for courseID, course := range courses {
		for _, node := range course.Nodes {
			nodeCourses[node.ID] = courseID
		}
	}
	for _, record := range learner.CapabilityMastery {
		if record.EligibleEvidenceCount == 0 {
			continue
		}
		seenCapabilityNodes[nodeRefKey(record.RollupNode)] = true
		if record.NextReviewAt.IsZero() || record.NextReviewAt.After(now.Add(7*24*time.Hour)) {
			continue
		}
		date := record.NextReviewAt.UTC().Format("2006-01-02")
		if record.NextReviewAt.Before(now) {
			date = now.UTC().Format("2006-01-02")
		}
		dueByDate[date]++
	}
	for nodeID, review := range learner.Reviews {
		if review.DueAt.IsZero() || review.DueAt.After(now.Add(7*24*time.Hour)) {
			continue
		}
		courseID := nodeCourses[nodeID]
		if seenCapabilityNodes[nodeRefKey(NodeRef{CourseID: courseID, NodeID: nodeID})] {
			continue
		}
		date := review.DueAt.UTC().Format("2006-01-02")
		if review.DueAt.Before(now) {
			date = now.UTC().Format("2006-01-02")
		}
		dueByDate[date]++
	}
	for date, count := range dueByDate {
		outlook.Upcoming = append(outlook.Upcoming, OutlookDay{Date: date, DueCapabilities: count, EstimatedMinutes: count * 5})
	}
	sort.Slice(outlook.Upcoming, func(i, j int) bool { return outlook.Upcoming[i].Date < outlook.Upcoming[j].Date })
	for _, goal := range contract.Goals {
		if !goal.Deadline.IsZero() {
			outlook.GoalDeadlines = append(outlook.GoalDeadlines, goal)
		}
	}
	sort.Slice(outlook.GoalDeadlines, func(i, j int) bool {
		return outlook.GoalDeadlines[i].Deadline.Before(outlook.GoalDeadlines[j].Deadline)
	})
	plan, planErr := s.Today(learnerID, contract.DefaultSessionMinutes)
	if planErr == nil {
		outlook.RecommendedFocus = append(outlook.RecommendedFocus, plan.Items...)
		if len(outlook.RecommendedFocus) > 3 {
			outlook.RecommendedFocus = outlook.RecommendedFocus[:3]
		}
	}
	outlook.Explanation = fmt.Sprintf(
		"You have %d of %d rolling weekly minutes remaining. Suggested sessions preserve upcoming retrieval while advancing the highest-priority goals.",
		remaining, contract.WeeklyMinutes,
	)
	return outlook, nil
}
