package arisstudy

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQueueUnavailableControlFlowUsesErrorIdentity(t *testing.T) {
	err := errorsNoAvailableWork("course")
	if !errors.Is(err, ErrQueueUnavailable) || !isQueueUnavailableError(err) {
		t.Fatalf("errorsNoAvailableWork() = %v, want typed queue-unavailable identity", err)
	}
	if isQueueUnavailableError(errors.New("copy says no queue or actionable remaining items")) {
		t.Fatal("human-readable error prose still controls queue generation")
	}
}

func TestWriteErrorReturnsMachineReadableCodeAndStatus(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeError(recorder, errorsNoAvailableWork("course"))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("writeError() status = %d, want %d", recorder.Code, http.StatusConflict)
	}
	var payload httpErrorPayload
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Code != "queue_unavailable" || payload.Error == "" {
		t.Fatalf("writeError() payload = %+v", payload)
	}

	recorder = httptest.NewRecorder()
	writeAuthError(recorder, http.StatusUnauthorized, ErrUnauthenticated)
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Code != "unauthenticated" {
		t.Fatalf("writeAuthError() payload = %+v", payload)
	}

	recorder = httptest.NewRecorder()
	writeAuthError(recorder, http.StatusConflict, ErrIdempotencyConflict)
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Code != "idempotency_key_conflict" {
		t.Fatalf("idempotency error payload = %+v", payload)
	}
}
