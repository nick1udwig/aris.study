package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestOpenAIResponsesBackendSendsStructuredStatelessRequestAndTrace(t *testing.T) {
	var requestPayload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v1/responses" {
			t.Errorf("request path = %q, want /v1/responses", request.URL.Path)
		}
		if request.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("authorization header = %q", request.Header.Get("Authorization"))
		}
		if request.Header.Get("OpenAI-Organization") != "org-test" || request.Header.Get("OpenAI-Project") != "proj-test" {
			t.Errorf("OpenAI scope headers = %q/%q", request.Header.Get("OpenAI-Organization"), request.Header.Get("OpenAI-Project"))
		}
		if err := json.NewDecoder(request.Body).Decode(&requestPayload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		response.Header().Set("Content-Type", "application/json")
		response.Header().Set("x-request-id", "req_test")
		_, _ = response.Write([]byte(`{
			"id":"resp_test","model":"gpt-test","status":"completed","error":null,"incomplete_details":null,
			"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"{\"answer\":\"grounded\"}"}]}],
			"usage":{"input_tokens":17,"output_tokens":5,"total_tokens":22,"output_tokens_details":{"reasoning_tokens":2}}
		}`))
	}))
	defer server.Close()

	backend, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{
		APIKey: "test-key", BaseURL: server.URL + "/v1", Organization: "org-test", Project: "proj-test",
		HTTPClient: server.Client(), MaxRetries: -1,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := backend.Generate(context.Background(), LLMRequest{
		Model: "gpt-test", Effort: "high", Prompt: "Return the requested object.",
		OutputSchemaName: "test answer", OutputSchema: map[string]any{
			"type": "object", "additionalProperties": false,
			"properties": map[string]any{"answer": map[string]any{"type": "string"}},
			"required":   []string{"answer"},
		},
		Workspace: &LLMWorkspace{
			Directory: "/must/not/be/read/by/remote/provider",
			Files:     []LLMContextFile{{Path: "references/policy.md", Data: []byte("workspace-policy-sentinel")}},
		},
		SafetyIdentifier: "aris_study_hash", Metadata: map[string]string{"component": "test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Provider != LLMProviderOpenAIResponses || result.ID != "resp_test" || result.RequestID != "req_test" || result.Text != `{"answer":"grounded"}` {
		t.Fatalf("result = %+v", result)
	}
	if result.Usage.InputTokens != 17 || result.Usage.OutputTokens != 5 || result.Usage.ReasoningTokens != 2 || result.Usage.TotalTokens != 22 {
		t.Fatalf("usage = %+v", result.Usage)
	}
	if requestPayload["model"] != "gpt-test" || requestPayload["store"] != false || requestPayload["safety_identifier"] != "aris_study_hash" {
		t.Fatalf("request basics = %#v", requestPayload)
	}
	metadata, ok := requestPayload["metadata"].(map[string]any)
	if !ok || metadata["component"] != "test" {
		t.Fatalf("request metadata = %#v", requestPayload["metadata"])
	}
	reasoning, ok := requestPayload["reasoning"].(map[string]any)
	if !ok || reasoning["effort"] != "high" {
		t.Fatalf("reasoning = %#v", requestPayload["reasoning"])
	}
	textConfig, ok := requestPayload["text"].(map[string]any)
	if !ok {
		t.Fatalf("text config = %#v", requestPayload["text"])
	}
	format, ok := textConfig["format"].(map[string]any)
	if !ok || format["type"] != "json_schema" || format["name"] != "test_answer" || format["strict"] != true {
		t.Fatalf("structured output format = %#v", textConfig)
	}
	include, _ := requestPayload["include"].([]any)
	if len(include) != 1 || include[0] != "reasoning.encrypted_content" {
		t.Fatalf("include = %#v", requestPayload["include"])
	}
	encodedInput, _ := json.Marshal(requestPayload["input"])
	if !strings.Contains(string(encodedInput), "workspace-policy-sentinel") || strings.Contains(string(encodedInput), "/must/not/be/read") {
		t.Fatalf("remote workspace input = %s", encodedInput)
	}
}

func TestOpenAIResponsesBackendRunsStatelessFunctionCallLoop(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		call := calls.Add(1)
		var payload struct {
			Input []json.RawMessage `json:"input"`
			Tools []struct {
				Type       string         `json:"type"`
				Name       string         `json:"name"`
				Parameters map[string]any `json:"parameters"`
				Strict     bool           `json:"strict"`
			} `json:"tools"`
			ParallelToolCalls bool `json:"parallel_tool_calls"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		response.Header().Set("Content-Type", "application/json")
		response.Header().Set("x-request-id", "req_tool")
		if call == 1 {
			if len(payload.Tools) != 1 || payload.Tools[0].Type != "function" || payload.Tools[0].Name != TutorContextToolName || payload.Tools[0].Strict || payload.ParallelToolCalls {
				t.Errorf("tool request = %+v parallel=%t", payload.Tools, payload.ParallelToolCalls)
			}
			_, _ = response.Write([]byte(`{
				"id":"resp_tool_1","model":"gpt-test","status":"completed","error":null,"incomplete_details":null,
				"output":[
					{"id":"rs_1","type":"reasoning","encrypted_content":"encrypted-sentinel","summary":[]},
					{"id":"fc_1","type":"function_call","call_id":"call_1","name":"inspect_learning_context","arguments":"{\"view\":\"profile\"}","status":"completed"}
				],
				"usage":{"input_tokens":10,"output_tokens":3,"total_tokens":13,"output_tokens_details":{"reasoning_tokens":2}}
			}`))
			return
		}
		if len(payload.Input) != 4 {
			t.Errorf("continued input items = %d, want user, reasoning, function call, and output", len(payload.Input))
		}
		continued, _ := json.Marshal(payload.Input)
		if !strings.Contains(string(continued), "encrypted-sentinel") || !strings.Contains(string(continued), "context-result-sentinel") || !strings.Contains(string(continued), `"call_id":"call_1"`) {
			t.Errorf("continued input = %s", continued)
		}
		_, _ = response.Write([]byte(`{
			"id":"resp_tool_2","model":"gpt-test","status":"completed","error":null,"incomplete_details":null,
			"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"state-aware answer"}]}],
			"usage":{"input_tokens":20,"output_tokens":4,"total_tokens":24,"output_tokens_details":{"reasoning_tokens":1}}
		}`))
	}))
	defer server.Close()

	backend, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{
		APIKey: "test-key", BaseURL: server.URL, HTTPClient: server.Client(), MaxRetries: -1,
	})
	if err != nil {
		t.Fatal(err)
	}
	toolCalls := 0
	result, err := backend.Generate(context.Background(), LLMRequest{
		Model: "gpt-test", Prompt: "Use context when needed.",
		Tools: []LLMTool{{
			Name: TutorContextToolName, Description: "Read learning context.",
			InputSchema: map[string]any{
				"type": "object", "properties": map[string]any{"view": map[string]any{"type": "string"}},
				"required": []string{"view"}, "additionalProperties": false,
			},
			Handler: func(_ context.Context, arguments json.RawMessage) (string, error) {
				toolCalls++
				if !strings.Contains(string(arguments), `"view":"profile"`) {
					t.Fatalf("tool arguments = %s", arguments)
				}
				return `{"data":"context-result-sentinel"}`, nil
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || toolCalls != 1 || result.Text != "state-aware answer" || result.ID != "resp_tool_2" {
		t.Fatalf("HTTP calls=%d tool calls=%d result=%+v", calls.Load(), toolCalls, result)
	}
	if result.Usage.InputTokens != 30 || result.Usage.OutputTokens != 7 || result.Usage.ReasoningTokens != 3 || result.Usage.TotalTokens != 37 {
		t.Fatalf("aggregate usage = %+v", result.Usage)
	}
}

func TestOpenAIResponsesBackendRetriesTransientErrorsOnly(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		call := calls.Add(1)
		response.Header().Set("Content-Type", "application/json")
		if call == 1 {
			response.Header().Set("retry-after-ms", "0")
			response.Header().Set("x-request-id", "req_rate_limited")
			response.WriteHeader(http.StatusTooManyRequests)
			_, _ = response.Write([]byte(`{"error":{"message":"slow down","type":"rate_limit_error","code":"rate_limit"}}`))
			return
		}
		_, _ = response.Write([]byte(`{
			"id":"resp_retry","model":"gpt-test","status":"completed","error":null,"incomplete_details":null,
			"output":[{"type":"message","content":[{"type":"output_text","text":"ok"}]}],
			"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2,"output_tokens_details":{"reasoning_tokens":0}}
		}`))
	}))
	defer server.Close()
	backend, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{
		APIKey: "test-key", BaseURL: server.URL, HTTPClient: server.Client(), MaxRetries: 1, RetryBaseDelay: time.Nanosecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := backend.Generate(context.Background(), LLMRequest{Model: "gpt-test", Prompt: "hello"})
	if err != nil || result.Text != "ok" || calls.Load() != 2 {
		t.Fatalf("result=%+v calls=%d error=%v", result, calls.Load(), err)
	}
}

func TestOpenAIResponsesBackendSurfacesNonRetryableErrorAndRefusal(t *testing.T) {
	t.Run("authentication", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			response.Header().Set("Content-Type", "application/json")
			response.Header().Set("x-request-id", "req_auth")
			response.WriteHeader(http.StatusUnauthorized)
			_, _ = response.Write([]byte(`{"error":{"message":"invalid credentials","type":"invalid_request_error","code":"invalid_api_key"}}`))
		}))
		defer server.Close()
		backend, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{
			APIKey: "secret-not-in-errors", BaseURL: server.URL, HTTPClient: server.Client(), MaxRetries: 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = backend.Generate(context.Background(), LLMRequest{Model: "gpt-test", Prompt: "hello"})
		var apiErr *OpenAIAPIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized || apiErr.RequestID != "req_auth" || calls.Load() != 1 {
			t.Fatalf("error=%v typed=%+v calls=%d", err, apiErr, calls.Load())
		}
		if strings.Contains(err.Error(), "secret-not-in-errors") {
			t.Fatal("API key leaked into error")
		}
	})

	t.Run("exhausted quota", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			response.Header().Set("Content-Type", "application/json")
			response.WriteHeader(http.StatusTooManyRequests)
			_, _ = response.Write([]byte(`{"error":{"message":"quota exhausted","type":"insufficient_quota","code":"insufficient_quota"}}`))
		}))
		defer server.Close()
		backend, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{
			APIKey: "test-key", BaseURL: server.URL, HTTPClient: server.Client(), MaxRetries: 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = backend.Generate(context.Background(), LLMRequest{Model: "gpt-test", Prompt: "hello"})
		var apiErr *OpenAIAPIError
		if !errors.As(err, &apiErr) || apiErr.Code != "insufficient_quota" || calls.Load() != 1 {
			t.Fatalf("error=%v typed=%+v calls=%d", err, apiErr, calls.Load())
		}
	})

	t.Run("refusal", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			response.Header().Set("Content-Type", "application/json")
			_, _ = response.Write([]byte(`{
				"id":"resp_refusal","model":"gpt-test","status":"completed","error":null,"incomplete_details":null,
				"output":[{"type":"message","content":[{"type":"refusal","refusal":"cannot comply"}]}],
				"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2,"output_tokens_details":{"reasoning_tokens":0}}
			}`))
		}))
		defer server.Close()
		backend, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{APIKey: "test-key", BaseURL: server.URL, HTTPClient: server.Client(), MaxRetries: -1})
		if err != nil {
			t.Fatal(err)
		}
		_, err = backend.Generate(context.Background(), LLMRequest{Model: "gpt-test", Prompt: "hello"})
		var refusal *LLMRefusalError
		if !errors.As(err, &refusal) || refusal.ResponseID != "resp_refusal" || refusal.Reason != "cannot comply" {
			t.Fatalf("refusal error = %v (%+v)", err, refusal)
		}
	})

	t.Run("empty completed response", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			response.Header().Set("Content-Type", "application/json")
			_, _ = response.Write([]byte(`{
				"id":"resp_empty","model":"gpt-test","status":"completed","error":null,"incomplete_details":null,
				"output":[],"usage":{"input_tokens":1,"output_tokens":0,"total_tokens":1,"output_tokens_details":{"reasoning_tokens":0}}
			}`))
		}))
		defer server.Close()
		backend, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{
			APIKey: "test-key", BaseURL: server.URL, HTTPClient: server.Client(), MaxRetries: -1,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = backend.Generate(context.Background(), LLMRequest{Model: "gpt-test", Prompt: "hello"})
		if err == nil || !strings.Contains(err.Error(), "no text or function calls") || calls.Load() != 1 {
			t.Fatalf("error=%v calls=%d", err, calls.Load())
		}
	})
}

func TestNewOpenAIResponsesBackendRequiresAPIKey(t *testing.T) {
	_, err := NewOpenAIResponsesBackend(OpenAIResponsesConfig{})
	if err == nil || !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Fatalf("missing key error = %v", err)
	}
}
