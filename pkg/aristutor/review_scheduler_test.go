package aristutor

import (
	"math"
	"testing"
	"time"
)

func TestReviewSchedulerExpandsAfterSuccessfulSpacedRetrieval(t *testing.T) {
	profile := NewLearnerProfile("learner")
	learnedAt := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	scheduleInitialReview(&profile, "topic", learnedAt, 1)
	initial := profile.Reviews["topic"]
	if initial.IntervalHours != 24 || !initial.DueAt.Equal(learnedAt.Add(24*time.Hour)) {
		t.Fatalf("initial review = %+v, want 24-hour interval", initial)
	}

	scheduleExplicitReview(&profile, "topic", initial.DueAt, 1, false, true)
	after := profile.Reviews["topic"]
	if after.IntervalHours <= initial.IntervalHours || !after.DueAt.After(initial.DueAt.Add(24*time.Hour)) {
		t.Fatalf("successful review = %+v, want expanded interval", after)
	}
	if after.SuccessfulReps != initial.SuccessfulReps+1 {
		t.Fatalf("successful reps = %d, want %d", after.SuccessfulReps, initial.SuccessfulReps+1)
	}
}

func TestReviewSchedulerContractsAfterFailureOrLookup(t *testing.T) {
	profile := NewLearnerProfile("learner")
	at := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	scheduleInitialReview(&profile, "topic", at, 1)
	before := profile.Reviews["topic"]
	reviewedAt := before.DueAt
	scheduleExplicitReview(&profile, "topic", reviewedAt, 1, true, false)
	after := profile.Reviews["topic"]
	if !after.DueAt.Equal(reviewedAt.Add(reviewRetryDelay)) {
		t.Fatalf("failed due_at = %s, want retry at %s", after.DueAt, reviewedAt.Add(reviewRetryDelay))
	}
	if after.IntervalHours >= before.IntervalHours || after.Lapses != 1 || !after.LastLookedUp {
		t.Fatalf("failed review = %+v, want contracted looked-up lapse", after)
	}
}

func TestImplicitReviewCreditIsDiscountedWhenEarly(t *testing.T) {
	start := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	original := ReviewRecord{
		NodeID:         "topic",
		IntervalHours:  100,
		EaseFactor:     2,
		LastReviewedAt: start,
		DueAt:          start.Add(100 * time.Hour),
	}
	early := original
	onTime := original
	applyImplicitReviewCredit(&early, "topic", start.Add(10*time.Hour), 0.5)
	applyImplicitReviewCredit(&onTime, "topic", start.Add(100*time.Hour), 0.5)
	if !(early.ImplicitReps > 0 && early.ImplicitReps < onTime.ImplicitReps) {
		t.Fatalf("implicit credits early=%f on_time=%f, want early discount", early.ImplicitReps, onTime.ImplicitReps)
	}
	if math.Abs(early.ImplicitReps-0.05) > 0.0001 || math.Abs(onTime.ImplicitReps-0.5) > 0.0001 {
		t.Fatalf("implicit credits early=%f on_time=%f, want 0.05 and 0.5", early.ImplicitReps, onTime.ImplicitReps)
	}
	if !early.LastReviewedAt.Equal(start) || !onTime.LastReviewedAt.Equal(start) {
		t.Fatalf("partial implicit practice reset full-review anchors: early=%s on_time=%s", early.LastReviewedAt, onTime.LastReviewedAt)
	}
	if want := addHours(original.DueAt, early.IntervalHours-original.IntervalHours); !early.DueAt.Equal(want) {
		t.Fatalf("early due_at = %s, want proportional extension %s", early.DueAt, want)
	}
	if want := addHours(original.DueAt, onTime.IntervalHours-original.IntervalHours); !onTime.DueAt.Equal(want) {
		t.Fatalf("on-time due_at = %s, want proportional extension %s", onTime.DueAt, want)
	}
	if onTime.DueAt.Sub(start.Add(100*time.Hour)) >= time.Duration(onTime.IntervalHours*float64(time.Hour)) {
		t.Fatalf("partial practice restarted a full interval: review=%+v", onTime)
	}

	full := original
	fullAt := start.Add(100 * time.Hour)
	applyImplicitReviewCredit(&full, "topic", fullAt, 1)
	if !full.LastReviewedAt.Equal(fullAt) || !full.DueAt.Equal(addHours(fullAt, full.IntervalHours)) || full.SuccessfulReps != 1 {
		t.Fatalf("full encompassing practice = %+v, want a complete implicit repetition", full)
	}
}

func TestReviewUsesAttemptEfficiencyAndTrailingRecovery(t *testing.T) {
	at := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	base := NewLearnerProfile("learner")
	base.Mastery["topic"] = MasteryRecord{IsMastered: true}
	base.Reviews["topic"] = ReviewRecord{
		NodeID:         "topic",
		SuccessfulReps: 1,
		EffectiveReps:  1,
		IntervalHours:  24,
		EaseFactor:     2.2,
		LastReviewedAt: at.Add(-24 * time.Hour),
	}

	recovered := base
	recovered.Mastery = map[ID]MasteryRecord{"topic": base.Mastery["topic"]}
	recovered.Reviews = map[ID]ReviewRecord{"topic": base.Reviews["topic"]}
	applyReview(&recovered, nil, "course", "topic", at, ReviewCompletedPayload{
		Correct:              3,
		Total:                3,
		Attempts:             5,
		Mistakes:             2,
		TrailingSatisfactory: 2,
	})
	if recovered.Reviews["topic"].Lapses != 0 || math.Abs(recovered.Reviews["topic"].LastScore-0.6) > 0.0001 {
		t.Fatalf("recovered review = %+v, want passing 0.6 efficiency with trailing recovery", recovered.Reviews["topic"])
	}

	struggling := base
	struggling.Mastery = map[ID]MasteryRecord{"topic": base.Mastery["topic"]}
	struggling.Reviews = map[ID]ReviewRecord{"topic": base.Reviews["topic"]}
	applyReview(&struggling, nil, "course", "topic", at, ReviewCompletedPayload{
		Correct:              3,
		Total:                3,
		Attempts:             5,
		Mistakes:             2,
		TrailingSatisfactory: 1,
	})
	if struggling.Reviews["topic"].Lapses != 1 {
		t.Fatalf("struggling review = %+v, want lapse without trailing recovery", struggling.Reviews["topic"])
	}
}
