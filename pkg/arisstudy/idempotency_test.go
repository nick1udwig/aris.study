package arisstudy

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStalePendingIdempotencyClaimCanBeFencedAndRecovered(t *testing.T) {
	store := newTestStore(t)
	scope := "principal|POST|/resource"
	key := "stale-operation"
	requestHash := strings.Repeat("a", 64)
	startedAt := time.Date(2026, 7, 21, 12, 0, 0, 0, time.UTC)

	if _, claimed, err := store.ClaimIdempotency(scope, key, requestHash, "original-claim", startedAt); err != nil || !claimed {
		t.Fatalf("initial claim = %t, %v", claimed, err)
	}
	if _, claimed, err := store.ClaimIdempotency(
		scope, key, requestHash, "early-retry", startedAt.Add(idempotencyPendingLease-time.Second),
	); !errors.Is(err, ErrIdempotencyPending) || claimed {
		t.Fatalf("early retry = %t, %v; want pending", claimed, err)
	}
	if _, claimed, err := store.ClaimIdempotency(
		scope, key, requestHash, "recovery-claim", startedAt.Add(idempotencyPendingLease),
	); err != nil || !claimed {
		t.Fatalf("stale recovery claim = %t, %v", claimed, err)
	}

	result := IdempotencyResult{StatusCode: http.StatusNoContent, Completed: true}
	if err := store.CompleteIdempotency(
		scope, key, requestHash, "original-claim", result, startedAt.Add(idempotencyPendingLease),
	); !errors.Is(err, ErrIdempotencyClaimLost) {
		t.Fatalf("old claimant completion error = %v, want claim lost", err)
	}
	if err := store.CompleteIdempotency(
		scope, key, requestHash, "recovery-claim", result, startedAt.Add(idempotencyPendingLease),
	); err != nil {
		t.Fatalf("recovery claimant completion error = %v", err)
	}
	replayed, claimed, err := store.ClaimIdempotency(
		scope, key, requestHash, "later-retry", startedAt.Add(2*idempotencyPendingLease),
	)
	if err != nil || claimed || replayed.StatusCode != http.StatusNoContent || !replayed.Completed {
		t.Fatalf("completed replay = %+v claimed=%t error=%v", replayed, claimed, err)
	}
}

func TestCommittedEventBlocksConcurrentExecutionAndRecoversWhenSealed(t *testing.T) {
	store := newTestStore(t)
	scope := "principal|POST|/learners/learner"
	key := "create-learner"
	requestHash := strings.Repeat("b", 64)
	claimToken := "active-claim"
	at := time.Date(2026, 7, 21, 13, 0, 0, 0, time.UTC)
	if _, claimed, err := store.ClaimIdempotency(scope, key, requestHash, claimToken, at); err != nil || !claimed {
		t.Fatalf("claim = %t, %v", claimed, err)
	}
	event, err := NewEvent(EventLearnerCreated, "learner", "", "", "", LearnerCreatedPayload{TenantID: "school"})
	if err != nil {
		t.Fatal(err)
	}
	operation := IdempotencyOperation{
		ID: idempotencyOperationID(scope, key), Scope: scope, Key: key,
		RequestHash: requestHash, ClaimToken: claimToken,
	}
	if err := store.AppendEventForIdempotency(event, operation); err != nil {
		t.Fatal(err)
	}
	if _, claimed, err := store.ClaimIdempotency(scope, key, requestHash, "concurrent", at.Add(time.Second)); !errors.Is(err, ErrIdempotencyPending) || claimed {
		t.Fatalf("concurrent retry = %t, %v; want pending", claimed, err)
	}
	if err := store.SealIdempotency(scope, key, requestHash, claimToken, at.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	recovery, claimed, err := store.ClaimIdempotency(scope, key, requestHash, "recovery", at.Add(3*time.Second))
	if err != nil || claimed || recovery.StatusCode != http.StatusConflict || recovery.Completed {
		t.Fatalf("sealed recovery = %+v claimed=%t error=%v", recovery, claimed, err)
	}
}

func TestIdempotencyOperationCanProjectOnlyOneProblemAttempt(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	scope := "learner|POST|/courses/course/answers"
	key := "answer-once"
	requestHash := strings.Repeat("d", 64)
	claimToken := "answer-claim"
	if _, claimed, err := store.ClaimIdempotency(scope, key, requestHash, claimToken, time.Now().UTC()); err != nil || !claimed {
		t.Fatalf("claim = %t, %v", claimed, err)
	}
	operation := IdempotencyOperation{
		ID: idempotencyOperationID(scope, key), Scope: scope, Key: key,
		RequestHash: requestHash, ClaimToken: claimToken,
	}
	observation := validTestEvidence(CapabilityRef{
		CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability",
	})
	makeAnswer := func(id ID) Event {
		event, err := NewEvent(EventProblemAnswered, "learner", "course", "session", "node", ProblemAnsweredPayload{
			KnowledgePointID: "capability", ProblemID: "problem", Answer: "answer",
			Satisfactory: true, Evidence: []EvidenceObservationPayload{observation},
		})
		if err != nil {
			t.Fatal(err)
		}
		event.ID = id
		return event
	}
	if err := store.AppendEventForIdempotency(makeAnswer("evt_answer_once"), operation); err != nil {
		t.Fatal(err)
	}
	if err := store.AppendEventForIdempotency(makeAnswer("evt_answer_duplicate"), operation); err == nil {
		t.Fatal("second problem attempt for one idempotency operation succeeded")
	}
	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	var attempts int
	if err := db.QueryRow(`SELECT COUNT(*) FROM problem_attempts WHERE operation_id = ?`, operation.ID).Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if attempts != 1 {
		t.Fatalf("problem attempts for operation = %d, want 1", attempts)
	}
}

func TestStaleCommittedRecoveryFencesTheOriginalClaim(t *testing.T) {
	store := newTestStore(t)
	scope := "principal|POST|/learners/learner/notes"
	key := "add-note"
	requestHash := strings.Repeat("c", 64)
	claimToken := "original-claim"
	at := time.Now().UTC()
	if _, claimed, err := store.ClaimIdempotency(scope, key, requestHash, claimToken, at); err != nil || !claimed {
		t.Fatalf("claim = %t, %v", claimed, err)
	}
	operation := IdempotencyOperation{
		ID: idempotencyOperationID(scope, key), Scope: scope, Key: key,
		RequestHash: requestHash, ClaimToken: claimToken,
	}
	first, err := NewEvent(EventNoteAdded, "learner", "", "", "node", NoteAddedPayload{Content: "first"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AppendEventForIdempotency(first, operation); err != nil {
		t.Fatal(err)
	}
	if recovery, claimed, err := store.ClaimIdempotency(
		scope, key, requestHash, "recovery", at.Add(idempotencyPendingLease+time.Minute),
	); err != nil || claimed || recovery.StatusCode != http.StatusConflict {
		t.Fatalf("stale committed recovery = %+v claimed=%t error=%v", recovery, claimed, err)
	}
	second, err := NewEvent(EventNoteAdded, "learner", "", "", "node", NoteAddedPayload{Content: "late"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AppendEventForIdempotency(second, operation); !errors.Is(err, ErrIdempotencyClaimLost) {
		t.Fatalf("late original append error = %v, want claim lost", err)
	}
	events, err := store.EventsForLearner("learner")
	if err != nil || len(events) != 1 {
		t.Fatalf("events after fenced append = %+v error=%v", events, err)
	}
}
