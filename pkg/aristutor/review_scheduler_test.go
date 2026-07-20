package aristutor

import (
	"testing"
	"time"
)

func TestCapabilityReviewClockStartsAfterEligibleAcquisition(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@v1", CapabilityID: "topic"}
	learnedAt := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	applyTestEvidenceEvent(t, &profile, "acquisition", learnedAt, validTestEvidence(reference))

	state := profile.CapabilityState[reference.QualifiedID()]
	if state.ReviewIntervalHours != 24 || !state.NextReviewAt.Equal(learnedAt.Add(24*time.Hour)) {
		t.Fatalf("initial capability review clock = %+v, want 24-hour interval", state)
	}
}

func TestCapabilityReviewClockExpandsAfterSuccessfulSpacedRetrieval(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@v1", CapabilityID: "topic"}
	learnedAt := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	applyTestEvidenceEvent(t, &profile, "acquisition", learnedAt, validTestEvidence(reference))
	initial := profile.CapabilityState[reference.QualifiedID()]

	retrieval := validTestEvidence(reference)
	retrieval.Novelty = NoveltyRetrieval
	retrieval.Context = EvidenceContextUnprimed
	retrieval.RetrievalDelayHours = 24
	applyTestEvidenceEvent(t, &profile, "retrieval", initial.NextReviewAt, retrieval)
	after := profile.CapabilityState[reference.QualifiedID()]

	if after.ReviewIntervalHours <= initial.ReviewIntervalHours || !after.NextReviewAt.After(initial.NextReviewAt.Add(24*time.Hour)) {
		t.Fatalf("successful retrieval clock = %+v, want expanded interval", after)
	}
	if after.SuccessfulReviews != initial.SuccessfulReviews+1 || !after.IndependentlyConfirmed {
		t.Fatalf("successful retrieval state = %+v, want a confirmed spaced repetition", after)
	}
}

func TestCapabilityReviewClockContractsAfterFailedUnprimedRetrieval(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@v1", CapabilityID: "topic"}
	at := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	applyTestEvidenceEvent(t, &profile, "acquisition", at, validTestEvidence(reference))
	reviewedAt := profile.CapabilityState[reference.QualifiedID()].NextReviewAt

	failure := validTestEvidence(reference)
	failure.Novelty = NoveltyRetrieval
	failure.Context = EvidenceContextUnprimed
	failure.Outcome = EvidenceUnsatisfactory
	failure.Score = 0
	failure.RetrievalDelayHours = 24
	applyTestEvidenceEvent(t, &profile, "failure", reviewedAt, failure)
	after := profile.CapabilityState[reference.QualifiedID()]

	if after.ReviewIntervalHours != 24 || !after.NextReviewAt.Equal(reviewedAt.Add(24*time.Hour)) {
		t.Fatalf("failed retrieval clock = %+v, want a next-day recovery interval", after)
	}
	if after.ReviewLapses != 1 || !after.RecoveryRequired || after.ReadyToLayer {
		t.Fatalf("failed unprimed retrieval state = %+v, want a readiness lapse requiring recovery", after)
	}
}

func TestEarlyRetrievalAndTransferDoNotCountAsSpacedRepetitions(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@v1", CapabilityID: "topic"}
	learnedAt := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	applyTestEvidenceEvent(t, &profile, "acquisition", learnedAt, validTestEvidence(reference))
	initial := profile.CapabilityState[reference.QualifiedID()]

	for index, novelty := range []NoveltyClass{NoveltyRetrieval, NoveltyTransfer, NoveltyTransfer} {
		early := validTestEvidence(reference)
		early.ActivityID = ID("early-" + itoa(index))
		early.Novelty = novelty
		early.Context = EvidenceContextAuthentic
		early.RetrievalDelayHours = float64(index + 1)
		applyTestEvidenceEvent(t, &profile, "early-"+itoa(index), learnedAt.Add(time.Duration(index+1)*time.Hour), early)
	}
	after := profile.CapabilityState[reference.QualifiedID()]

	if after.SuccessfulReviews != initial.SuccessfulReviews || after.ReviewIntervalHours != initial.ReviewIntervalHours ||
		!after.NextReviewAt.Equal(initial.NextReviewAt) || !after.LastReviewedAt.Equal(initial.LastReviewedAt) {
		t.Fatalf("massed evidence changed the repetition clock: before=%+v after=%+v", initial, after)
	}
	if after.TransferEvidenceCount == 0 || after.RetentionEvidenceCount == 0 {
		t.Fatalf("early evidence did not update capability dimensions: %+v", after)
	}
}

func TestOnlyFirstSuccessInDueWindowAdvancesReviewClock(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@v1", CapabilityID: "topic"}
	learnedAt := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	applyTestEvidenceEvent(t, &profile, "acquisition", learnedAt, validTestEvidence(reference))
	dueAt := profile.CapabilityState[reference.QualifiedID()].NextReviewAt

	for index := 0; index < 3; index++ {
		retrieval := validTestEvidence(reference)
		retrieval.ActivityID = ID("review-problem-" + itoa(index))
		retrieval.Novelty = NoveltyRetrieval
		retrieval.Context = EvidenceContextUnprimed
		retrieval.RetrievalDelayHours = 24
		applyTestEvidenceEvent(t, &profile, "review-problem-"+itoa(index), dueAt.Add(time.Duration(index)*time.Minute), retrieval)
	}
	after := profile.CapabilityState[reference.QualifiedID()]

	if after.SuccessfulReviews != 1 || after.ReviewIntervalHours != 60 || !after.LastReviewedAt.Equal(dueAt) {
		t.Fatalf("same-window review evidence advanced more than once: %+v", after)
	}
}

func TestAssistedAcquisitionSchedulesCleanConfirmationForNextDay(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@v1", CapabilityID: "topic"}
	at := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	assisted := validTestEvidence(reference)
	assisted.Independent = false
	assisted.AssistanceCost = 2
	applyTestEvidenceEvent(t, &profile, "assisted", at, assisted)
	after := profile.CapabilityState[reference.QualifiedID()]

	if !after.NeedsCleanConfirmation || after.ReadyToLayer || after.ReviewIntervalHours != 24 ||
		!after.NextReviewAt.Equal(at.Add(24*time.Hour)) {
		t.Fatalf("assisted acquisition state = %+v, want next-day clean confirmation", after)
	}
}

func TestReviewSummaryCannotManufactureCapabilityEvidenceOrChangeItsClock(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "course@v1", CapabilityID: "topic"}
	at := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	applyTestEvidenceEvent(t, &profile, "acquisition", at, validTestEvidence(reference))
	before := profile.CapabilityState[reference.QualifiedID()]

	applyReview(&profile, "course", "node", at.Add(24*time.Hour), ReviewCompletedPayload{
		Correct: 3, Total: 3, Attempts: 3, TrailingSatisfactory: 2,
	})
	after := profile.CapabilityState[reference.QualifiedID()]

	if after.EvidenceCount != before.EvidenceCount || after.SuccessfulReviews != before.SuccessfulReviews ||
		after.ReviewIntervalHours != before.ReviewIntervalHours || !after.NextReviewAt.Equal(before.NextReviewAt) {
		t.Fatalf("review summary changed knowledge state: before=%+v after=%+v", before, after)
	}
}

func TestReviewPerformanceScoreAccountsForAttemptEfficiency(t *testing.T) {
	if got := reviewPerformanceScore(3, 3, 5); got != 0.6 {
		t.Fatalf("reviewPerformanceScore(3,3,5) = %v, want 0.6", got)
	}
	if got := reviewPerformanceScore(3, 3, 3); got != 1 {
		t.Fatalf("reviewPerformanceScore(3,3,3) = %v, want 1", got)
	}
}
