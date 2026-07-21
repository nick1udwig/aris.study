package arisstudy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestCodexTurnUsesSupportedEffortAndCompletedMessage(t *testing.T) {
	client, sent := appServerClientWithMessages(
		`{"id":1,"result":{"turn":{"status":"inProgress"}}}`,
		`{"method":"item/completed","params":{"item":{"type":"agentMessage","text":"authoritative answer","phase":"final_answer"}}}`,
		`{"method":"turn/completed","params":{"turn":{"status":"completed","items":[],"error":null}}}`,
	)

	answer, err := client.StartTurnAndCollect(context.Background(), "thread", "question", CodexTurnOptions{
		Effort:               "max",
		OutputSchema:         map[string]any{"type": "object"},
		ResponsesAPIMetadata: map[string]string{"component": "test"},
	})
	if err != nil {
		t.Fatalf("StartTurnAndCollect() error = %v", err)
	}
	if answer != "authoritative answer" {
		t.Fatalf("StartTurnAndCollect() = %q, want completed message", answer)
	}

	var request struct {
		Params struct {
			Effort               string            `json:"effort"`
			OutputSchema         map[string]any    `json:"outputSchema"`
			ResponsesAPIMetadata map[string]string `json:"responsesapiClientMetadata"`
		} `json:"params"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(sent.Bytes()), &request); err != nil {
		t.Fatalf("turn request JSON error = %v", err)
	}
	if request.Params.Effort != "xhigh" {
		t.Fatalf("turn effort = %q, want xhigh", request.Params.Effort)
	}
	if request.Params.OutputSchema["type"] != "object" {
		t.Fatalf("turn outputSchema = %#v, want object schema", request.Params.OutputSchema)
	}
	if request.Params.ResponsesAPIMetadata["component"] != "test" {
		t.Fatalf("turn metadata = %#v, want application component", request.Params.ResponsesAPIMetadata)
	}
}

func TestCodexTurnPrefersCompletedFinalMessageOverDeltas(t *testing.T) {
	client, _ := appServerClientWithMessages(
		`{"id":1,"result":{"turn":{"status":"inProgress"}}}`,
		`{"method":"item/agentMessage/delta","params":{"delta":"partial"}}`,
		`{"method":"item/completed","params":{"item":{"type":"agentMessage","text":"final text","phase":"final_answer"}}}`,
		`{"method":"turn/completed","params":{"turn":{"status":"completed","items":[],"error":null}}}`,
	)
	answer, err := client.StartTurnAndCollect(context.Background(), "thread", "question", CodexTurnOptions{})
	if err != nil {
		t.Fatalf("StartTurnAndCollect() error = %v", err)
	}
	if answer != "final text" {
		t.Fatalf("StartTurnAndCollect() = %q, want authoritative final text", answer)
	}
}

func TestCodexTurnSurfacesFailedTurnError(t *testing.T) {
	client, _ := appServerClientWithMessages(
		`{"id":1,"result":{"turn":{"status":"inProgress"}}}`,
		`{"method":"error","params":{"error":{"message":"Invalid value: 'max'. Use 'xhigh'."},"willRetry":false}}`,
		`{"method":"turn/completed","params":{"turn":{"status":"failed","items":[],"error":{"message":"Invalid value: 'max'. Use 'xhigh'."}}}}`,
	)
	_, err := client.StartTurnAndCollect(context.Background(), "thread", "question", CodexTurnOptions{})
	if err == nil || !strings.Contains(err.Error(), "Invalid value: 'max'") {
		t.Fatalf("StartTurnAndCollect() error = %v, want the app-server turn failure", err)
	}
}

func TestCodexThreadDynamicToolIsLazyAndHandlesCall(t *testing.T) {
	client, sent := appServerClientWithMessages(
		`{"id":1,"result":{"thread":{"id":"thread"}}}`,
		`{"id":2,"result":{"turn":{"status":"inProgress"}}}`,
		`{"id":"tool-request","method":"item/tool/call","params":{"arguments":{"view":"profile"},"callId":"call","threadId":"thread","tool":"inspect_learning_context","turnId":"turn"}}`,
		`{"method":"item/completed","params":{"item":{"type":"agentMessage","text":"state-aware answer","phase":"final_answer"}}}`,
		`{"method":"turn/completed","params":{"turn":{"status":"completed","items":[],"error":null}}}`,
	)
	toolCalls := 0
	threadID, err := client.StartThread(context.Background(), "model", CodexDynamicTool{
		Name:        TutorContextToolName,
		Description: "Read one targeted learning-context view.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"view": map[string]any{"type": "string"},
			},
			"required":             []string{"view"},
			"additionalProperties": false,
		},
		Handler: func(_ context.Context, arguments json.RawMessage) (string, error) {
			toolCalls++
			if !strings.Contains(string(arguments), `"view":"profile"`) {
				t.Fatalf("dynamic tool arguments = %s, want profile view", arguments)
			}
			return `{"view":"profile","data":{"metadata":{"full_state_only":"sentinel"}}}`, nil
		},
	})
	if err != nil {
		t.Fatalf("StartThread() error = %v", err)
	}
	if threadID != "thread" {
		t.Fatalf("StartThread() = %q, want thread", threadID)
	}
	if toolCalls != 0 {
		t.Fatalf("dynamic tool calls before turn = %d, want lazy tool", toolCalls)
	}
	if strings.Contains(sent.String(), "full_state_only") {
		t.Fatal("thread registration eagerly serialized dynamic tool state")
	}
	answer, err := client.StartTurnAndCollect(context.Background(), threadID, "question", CodexTurnOptions{})
	if err != nil {
		t.Fatalf("StartTurnAndCollect() error = %v", err)
	}
	if answer != "state-aware answer" || toolCalls != 1 {
		t.Fatalf("turn answer = %q tool calls = %d, want answer and one tool call", answer, toolCalls)
	}

	messages := bytes.Split(bytes.TrimSpace(sent.Bytes()), []byte("\n"))
	if len(messages) != 3 {
		t.Fatalf("client messages = %d, want thread, turn, and tool response: %s", len(messages), sent.String())
	}
	var threadRequest struct {
		Params struct {
			DynamicTools []struct {
				Type        string         `json:"type"`
				Name        string         `json:"name"`
				InputSchema map[string]any `json:"inputSchema"`
			} `json:"dynamicTools"`
		} `json:"params"`
	}
	if err := json.Unmarshal(messages[0], &threadRequest); err != nil {
		t.Fatalf("thread request JSON error = %v", err)
	}
	if len(threadRequest.Params.DynamicTools) != 1 || threadRequest.Params.DynamicTools[0].Type != "function" ||
		threadRequest.Params.DynamicTools[0].Name != TutorContextToolName || threadRequest.Params.DynamicTools[0].InputSchema["additionalProperties"] != false {
		t.Fatalf("thread dynamic tools = %#v, want the learning-context function", threadRequest.Params.DynamicTools)
	}
	var toolResponse struct {
		ID     string `json:"id"`
		Result struct {
			Success      bool `json:"success"`
			ContentItems []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"contentItems"`
		} `json:"result"`
	}
	if err := json.Unmarshal(messages[2], &toolResponse); err != nil {
		t.Fatalf("tool response JSON error = %v", err)
	}
	if toolResponse.ID != "tool-request" || !toolResponse.Result.Success || len(toolResponse.Result.ContentItems) != 1 ||
		!strings.Contains(toolResponse.Result.ContentItems[0].Text, "full_state_only") {
		t.Fatalf("tool response = %#v, want complete successful state response", toolResponse)
	}
}

func TestCodexTurnBoundsDynamicToolCalls(t *testing.T) {
	client, sent := appServerClientWithMessages(
		`{"id":1,"result":{"thread":{"id":"thread"}}}`,
		`{"id":2,"result":{"turn":{"status":"inProgress"}}}`,
		`{"id":"tool-1","method":"item/tool/call","params":{"arguments":{},"threadId":"thread","tool":"inspect","turnId":"turn"}}`,
		`{"id":"tool-2","method":"item/tool/call","params":{"arguments":{},"threadId":"thread","tool":"inspect","turnId":"turn"}}`,
	)
	toolCalls := 0
	threadID, err := client.StartThread(context.Background(), "model", CodexDynamicTool{
		Name: "inspect", Description: "Read bounded context.",
		Handler: func(context.Context, json.RawMessage) (string, error) {
			toolCalls++
			return `{}`, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.StartTurnAndCollect(context.Background(), threadID, "question", CodexTurnOptions{MaxToolCalls: 1})
	if err == nil || !strings.Contains(err.Error(), "exceeded 1 dynamic tool calls") {
		t.Fatalf("bounded turn error = %v", err)
	}
	if toolCalls != 1 {
		t.Fatalf("tool calls = %d, want only the bounded first call", toolCalls)
	}
	if messages := bytes.Split(bytes.TrimSpace(sent.Bytes()), []byte("\n")); len(messages) != 3 {
		t.Fatalf("client messages = %d, want thread, turn, and one tool response", len(messages))
	}
}

func TestCodexRequestCarriesValidatedSafetyAndApplicationMetadata(t *testing.T) {
	requestMetadata := map[string]string{"component": "tutor"}
	metadata, err := codexRequestMetadata(LLMRequest{
		SafetyIdentifier: "stable-learner-hash",
		Metadata:         requestMetadata,
	})
	if err != nil {
		t.Fatal(err)
	}
	if metadata["component"] != "tutor" || metadata[codexSafetyMetadataKey] != "stable-learner-hash" {
		t.Fatalf("Codex request metadata = %#v", metadata)
	}
	if _, mutated := requestMetadata[codexSafetyMetadataKey]; mutated {
		t.Fatal("Codex metadata preparation mutated the caller's map")
	}
	_, err = codexRequestMetadata(LLMRequest{
		SafetyIdentifier: "hash",
		Metadata:         map[string]string{codexSafetyMetadataKey: "spoofed"},
	})
	if err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("reserved metadata error = %v", err)
	}
}

func appServerClientWithMessages(messages ...string) (*CodexAppServerClient, *bytes.Buffer) {
	stream := strings.Join(messages, "\n") + "\n"
	sent := &bytes.Buffer{}
	return &CodexAppServerClient{
		stdin:  bufio.NewWriter(sent),
		stdout: bufio.NewScanner(strings.NewReader(stream)),
	}, sent
}
