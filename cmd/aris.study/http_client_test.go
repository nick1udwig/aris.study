package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestBytesPreservesStructuredAPIErrorCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"copy may change","code":"queue_unavailable"}`))
	}))
	defer server.Close()

	_, err := requestBytes(http.MethodGet, server.URL, "/queue", nil)
	var responseError *httpResponseError
	if !errors.As(err, &responseError) {
		t.Fatalf("request error = %T %v, want *httpResponseError", err, err)
	}
	if responseError.StatusCode != http.StatusConflict || responseError.Code != "queue_unavailable" ||
		responseError.Message != "copy may change" {
		t.Fatalf("response error = %+v", responseError)
	}
	if !canAutoQueue(err) {
		t.Fatal("typed queue_unavailable error did not enable queue recovery")
	}
}

func TestAutoQueueDoesNotInspectHumanReadableErrorText(t *testing.T) {
	err := &httpResponseError{
		Status: "409 Conflict", StatusCode: http.StatusConflict,
		Message: "no queue and no actionable remaining items",
	}
	if canAutoQueue(err) {
		t.Fatal("message-only error enabled queue recovery")
	}
}
