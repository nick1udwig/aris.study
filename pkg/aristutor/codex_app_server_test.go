package aristutor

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
		Effort:       "max",
		OutputSchema: map[string]any{"type": "object"},
	})
	if err != nil {
		t.Fatalf("StartTurnAndCollect() error = %v", err)
	}
	if answer != "authoritative answer" {
		t.Fatalf("StartTurnAndCollect() = %q, want completed message", answer)
	}

	var request struct {
		Params struct {
			Effort       string         `json:"effort"`
			OutputSchema map[string]any `json:"outputSchema"`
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

func appServerClientWithMessages(messages ...string) (*CodexAppServerClient, *bytes.Buffer) {
	stream := strings.Join(messages, "\n") + "\n"
	sent := &bytes.Buffer{}
	return &CodexAppServerClient{
		stdin:  bufio.NewWriter(sent),
		stdout: bufio.NewScanner(strings.NewReader(stream)),
	}, sent
}
