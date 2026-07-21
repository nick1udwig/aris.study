package arisstudy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type CodexAppServerPlanner struct {
	Bin    string
	Model  string
	Effort string
	CWD    string
	Logger Logger
}

const (
	DefaultQueuePlannerModel  = "gpt-5.6-sol"
	DefaultQueuePlannerEffort = "xhigh"
	DefaultCodexMaxToolCalls  = 8
	codexSafetyMetadataKey    = "aris_study_safety_identifier"
)

func (p CodexAppServerPlanner) PlanQueue(ctx context.Context, req PlanRequest) (LessonQueue, error) {
	return (LLMPlanner{
		Backend: CodexAppServerBackend{Bin: p.Bin, CWD: p.CWD, Logger: p.Logger},
		Model:   p.Model, Effort: p.Effort, Logger: p.Logger,
	}).PlanQueue(ctx, req)
}

// CodexAppServerBackend implements the provider-neutral model boundary using a
// fresh, ephemeral, read-only Codex app-server thread for each request.
type CodexAppServerBackend struct {
	Bin          string
	CWD          string
	MaxToolCalls int
	Logger       Logger
}

func (backend CodexAppServerBackend) Provider() string { return LLMProviderCodexAppServer }

func (backend CodexAppServerBackend) Generate(ctx context.Context, request LLMRequest) (LLMResponse, error) {
	if err := validateLLMRequest(request); err != nil {
		return LLMResponse{}, err
	}
	maxToolCalls, err := normalizedCodexMaxToolCalls(backend.MaxToolCalls)
	if err != nil {
		return LLMResponse{}, err
	}
	metadata, err := codexRequestMetadata(request)
	if err != nil {
		return LLMResponse{}, err
	}
	bin := strings.TrimSpace(backend.Bin)
	if bin == "" {
		bin = "codex"
	}
	cwd := backend.CWD
	prompt := request.Prompt
	if request.Workspace != nil {
		if strings.TrimSpace(request.Workspace.Directory) != "" {
			cwd = request.Workspace.Directory
		} else {
			var err error
			prompt, err = promptWithContextFiles(prompt, request.Workspace.Files)
			if err != nil {
				return LLMResponse{}, err
			}
		}
	}
	effort := normalizedCodexEffort(request.Effort)
	backend.Logger.Debugf("codex app-server: starting model=%s effort=%s prompt_bytes=%d tools=%d", request.Model, effort, len(prompt), len(request.Tools))
	started := time.Now()
	client := NewCodexAppServerClient(bin, cwd)
	if err := client.Start(ctx); err != nil {
		return LLMResponse{}, err
	}
	processStarted := time.Now()
	defer client.Close()
	if err := client.Initialize(ctx); err != nil {
		return LLMResponse{}, err
	}
	initialized := time.Now()
	threadID, err := client.StartThread(ctx, request.Model, request.Tools...)
	if err != nil {
		return LLMResponse{}, err
	}
	threadStarted := time.Now()
	text, err := client.StartTurnAndCollect(ctx, threadID, prompt, CodexTurnOptions{
		Effort: effort, OutputSchema: request.OutputSchema,
		ResponsesAPIMetadata: metadata, MaxToolCalls: maxToolCalls,
	})
	if err != nil {
		return LLMResponse{}, err
	}
	backend.Logger.Debugf("codex app-server: completed model=%s thread=%s duration=%s process_start=%s initialize=%s thread_start=%s model_turn=%s output_bytes=%d",
		request.Model, threadID, time.Since(started), processStarted.Sub(started), initialized.Sub(processStarted),
		threadStarted.Sub(initialized), time.Since(threadStarted), len(text))
	return LLMResponse{
		Provider: backend.Provider(), Model: request.Model, ID: threadID, Text: text,
	}, nil
}

type CodexAppServerClient struct {
	bin          string
	cwd          string
	cmd          *exec.Cmd
	stdin        *bufio.Writer
	stdout       *bufio.Scanner
	stderr       bytes.Buffer
	nextID       int
	mu           sync.Mutex
	dynamicTools map[string]map[string]CodexDynamicTool
}

type CodexTurnOptions struct {
	Effort               string
	OutputSchema         any
	ResponsesAPIMetadata map[string]string
	MaxToolCalls         int
}

// CodexDynamicTool is retained as a compatibility alias. New integrations use
// the provider-neutral LLMTool directly.
type CodexDynamicTool = LLMTool

func NewCodexAppServerClient(bin, cwd string) *CodexAppServerClient {
	return &CodexAppServerClient{bin: bin, cwd: cwd}
}

func (c *CodexAppServerClient) Start(ctx context.Context) error {
	c.cmd = exec.CommandContext(ctx, c.bin, "app-server")
	if c.cwd != "" {
		c.cmd.Dir = c.cwd
	}
	in, err := c.cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := c.cmd.StdoutPipe()
	if err != nil {
		return err
	}
	c.cmd.Stderr = &c.stderr
	if err := c.cmd.Start(); err != nil {
		return err
	}
	c.stdin = bufio.NewWriter(in)
	c.stdout = bufio.NewScanner(out)
	c.stdout.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	return nil
}

func (c *CodexAppServerClient) Close() {
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
		_, _ = c.cmd.Process.Wait()
	}
}

func (c *CodexAppServerClient) Initialize(ctx context.Context) error {
	_, err := c.call(ctx, "initialize", map[string]any{
		"clientInfo": map[string]any{
			"name":    "aris.study",
			"title":   "aris.study",
			"version": "0.1.0",
		},
		"capabilities": map[string]any{
			"experimentalApi": true,
		},
	})
	if err != nil {
		return err
	}
	return c.notify("initialized", map[string]any{})
}

func (c *CodexAppServerClient) StartThread(ctx context.Context, model string, dynamicTools ...CodexDynamicTool) (string, error) {
	params := map[string]any{
		"model":          model,
		"ephemeral":      true,
		"approvalPolicy": "never",
		"sandbox":        "read-only",
		"environments":   []any{},
	}
	if c.cwd != "" {
		params["cwd"] = c.cwd
	}
	toolSpecs, toolsByName, err := codexDynamicToolSpecs(dynamicTools)
	if err != nil {
		return "", err
	}
	if len(toolSpecs) > 0 {
		params["dynamicTools"] = toolSpecs
	}
	result, err := c.call(ctx, "thread/start", params)
	if err != nil {
		return "", err
	}
	var decoded struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
	}
	if err := json.Unmarshal(result, &decoded); err != nil {
		return "", err
	}
	if decoded.Thread.ID == "" {
		return "", errors.New("codex app-server thread/start returned no thread id")
	}
	if len(toolsByName) > 0 {
		if c.dynamicTools == nil {
			c.dynamicTools = map[string]map[string]CodexDynamicTool{}
		}
		c.dynamicTools[decoded.Thread.ID] = toolsByName
	}
	return decoded.Thread.ID, nil
}

func codexDynamicToolSpecs(tools []CodexDynamicTool) ([]map[string]any, map[string]CodexDynamicTool, error) {
	if len(tools) == 0 {
		return nil, nil, nil
	}
	specs := make([]map[string]any, 0, len(tools))
	byName := make(map[string]CodexDynamicTool, len(tools))
	for _, tool := range tools {
		name := strings.TrimSpace(tool.Name)
		if name == "" {
			return nil, nil, errors.New("codex dynamic tool name is required")
		}
		if strings.TrimSpace(tool.Description) == "" {
			return nil, nil, fmt.Errorf("codex dynamic tool %q description is required", name)
		}
		if tool.Handler == nil {
			return nil, nil, fmt.Errorf("codex dynamic tool %q handler is required", name)
		}
		if _, duplicate := byName[name]; duplicate {
			return nil, nil, fmt.Errorf("duplicate codex dynamic tool %q", name)
		}
		tool.Name = name
		if tool.InputSchema == nil {
			tool.InputSchema = map[string]any{
				"type":                 "object",
				"properties":           map[string]any{},
				"additionalProperties": false,
			}
		}
		byName[name] = tool
		specs = append(specs, map[string]any{
			"type":        "function",
			"name":        name,
			"description": tool.Description,
			"inputSchema": tool.InputSchema,
		})
	}
	return specs, byName, nil
}

func (c *CodexAppServerClient) StartTurnAndCollect(ctx context.Context, threadID, prompt string, opts CodexTurnOptions) (string, error) {
	maxToolCalls, err := normalizedCodexMaxToolCalls(opts.MaxToolCalls)
	if err != nil {
		return "", err
	}
	id := c.next()
	params := map[string]any{
		"threadId": threadID,
		"input": []map[string]string{
			{"type": "text", "text": prompt},
		},
		"effort": normalizedCodexEffort(opts.Effort),
	}
	if opts.OutputSchema != nil {
		params["outputSchema"] = opts.OutputSchema
	}
	if len(opts.ResponsesAPIMetadata) > 0 {
		params["responsesapiClientMetadata"] = opts.ResponsesAPIMetadata
	}
	if err := c.send(map[string]any{
		"method": "turn/start",
		"id":     id,
		"params": params,
	}); err != nil {
		return "", err
	}
	return c.collectTurn(ctx, id, maxToolCalls)
}

func (c *CodexAppServerClient) collectTurn(ctx context.Context, requestID, maxToolCalls int) (string, error) {
	var deltas strings.Builder
	var completedMessage string
	var finalMessage string
	var turnError string
	toolCalls := 0
	for c.stdout.Scan() {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		var msg map[string]json.RawMessage
		if err := json.Unmarshal(c.stdout.Bytes(), &msg); err != nil {
			continue
		}
		var method string
		if raw, ok := msg["method"]; ok {
			_ = json.Unmarshal(raw, &method)
		}
		if method == "item/tool/call" {
			toolCalls++
			if toolCalls > maxToolCalls {
				return "", fmt.Errorf("codex app-server turn exceeded %d dynamic tool calls", maxToolCalls)
			}
			if err := c.handleDynamicToolCall(ctx, msg); err != nil {
				return "", err
			}
			continue
		}
		if rawID, ok := msg["id"]; ok {
			var responseID int
			_ = json.Unmarshal(rawID, &responseID)
			if responseID == requestID {
				if rawErr, ok := msg["error"]; ok {
					return "", fmt.Errorf("codex app-server turn/start error: %s", string(rawErr))
				}
			}
		}
		switch method {
		case "item/agentMessage/delta":
			var params struct {
				Delta string `json:"delta"`
			}
			if err := json.Unmarshal(msg["params"], &params); err == nil {
				deltas.WriteString(params.Delta)
			}
		case "item/completed":
			message, phase := completedAgentMessage(msg["params"])
			if message != "" {
				completedMessage = message
				if phase == "final_answer" {
					finalMessage = message
				}
			}
		case "error":
			if message := appServerErrorMessage(msg["params"]); message != "" {
				turnError = message
			}
		case "turn/completed":
			status, message, items := completedTurn(msg["params"])
			if message != "" {
				turnError = message
			}
			for _, item := range items {
				if item.Text == "" {
					continue
				}
				completedMessage = item.Text
				if item.Phase == "final_answer" {
					finalMessage = item.Text
				}
			}
			if status != "completed" {
				if turnError == "" {
					turnError = fmt.Sprintf("turn ended with status %q", status)
				}
				return "", fmt.Errorf("codex app-server turn failed: %s", turnError)
			}
			if finalMessage != "" {
				return finalMessage, nil
			}
			if completedMessage != "" {
				return completedMessage, nil
			}
			return deltas.String(), nil
		}
	}
	if err := c.stdout.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("codex app-server stream ended before turn/completed: %s", strings.TrimSpace(c.stderr.String()))
}

func (c *CodexAppServerClient) handleDynamicToolCall(ctx context.Context, msg map[string]json.RawMessage) error {
	rawID, ok := msg["id"]
	if !ok {
		return errors.New("codex app-server dynamic tool call returned no request id")
	}
	var params struct {
		Arguments json.RawMessage `json:"arguments"`
		ThreadID  string          `json:"threadId"`
		Tool      string          `json:"tool"`
	}
	if err := json.Unmarshal(msg["params"], &params); err != nil {
		return c.sendDynamicToolResponse(rawID, "", fmt.Errorf("invalid dynamic tool call: %w", err))
	}
	tool, found := c.dynamicTools[params.ThreadID][params.Tool]
	if !found {
		return c.sendDynamicToolResponse(rawID, "", fmt.Errorf("dynamic tool %q is not registered for thread", params.Tool))
	}
	output, err := tool.Handler(ctx, params.Arguments)
	return c.sendDynamicToolResponse(rawID, output, err)
}

func (c *CodexAppServerClient) sendDynamicToolResponse(rawID json.RawMessage, output string, toolErr error) error {
	success := toolErr == nil
	if toolErr != nil {
		output = "Tool call failed: " + toolErr.Error()
	}
	return c.send(map[string]any{
		"id": rawID,
		"result": map[string]any{
			"success": success,
			"contentItems": []map[string]string{
				{"type": "inputText", "text": output},
			},
		},
	})
}

type completedTurnItem struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	Phase string `json:"phase"`
}

func completedAgentMessage(raw json.RawMessage) (string, string) {
	var params struct {
		Item completedTurnItem `json:"item"`
	}
	if err := json.Unmarshal(raw, &params); err != nil || params.Item.Type != "agentMessage" {
		return "", ""
	}
	return params.Item.Text, params.Item.Phase
}

func completedTurn(raw json.RawMessage) (string, string, []completedTurnItem) {
	var params struct {
		Turn struct {
			Status string `json:"status"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
			Items []completedTurnItem `json:"items"`
		} `json:"turn"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return "", fmt.Sprintf("invalid turn/completed payload: %v", err), nil
	}
	message := ""
	if params.Turn.Error != nil {
		message = params.Turn.Error.Message
	}
	return params.Turn.Status, message, params.Turn.Items
}

func appServerErrorMessage(raw json.RawMessage) string {
	var params struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return ""
	}
	return params.Error.Message
}

func normalizedCodexEffort(effort string) string {
	effort = strings.ToLower(strings.TrimSpace(effort))
	switch effort {
	case "", "max":
		return "xhigh"
	default:
		return effort
	}
}

func normalizedCodexMaxToolCalls(value int) (int, error) {
	if value == 0 {
		return DefaultCodexMaxToolCalls, nil
	}
	if value < 0 {
		return 0, errors.New("Codex max tool calls cannot be negative")
	}
	return value, nil
}

func codexRequestMetadata(request LLMRequest) (map[string]string, error) {
	metadata, err := validatedLLMMetadata(request.Metadata)
	if err != nil {
		return nil, err
	}
	if request.SafetyIdentifier == "" {
		return metadata, nil
	}
	if _, exists := metadata[codexSafetyMetadataKey]; exists {
		return nil, fmt.Errorf("LLM metadata key %q is reserved by the Codex backend", codexSafetyMetadataKey)
	}
	if metadata == nil {
		metadata = map[string]string{}
	}
	metadata[codexSafetyMetadataKey] = request.SafetyIdentifier
	return metadata, nil
}

func plannerOutputSchema(maxItems int) map[string]any {
	capabilityRef := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"course_id":     map[string]any{"type": "string"},
			"release_id":    map[string]any{"type": "string"},
			"capability_id": map[string]any{"type": "string"},
		},
		"required": []string{"course_id", "release_id", "capability_id"},
	}
	items := map[string]any{
		"type":     "array",
		"minItems": 1,
		"items": map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"type":      map[string]any{"type": "string", "enum": []string{string(QueueLesson), string(QueueReview)}},
				"node_id":   map[string]any{"type": "string"},
				"reason":    map[string]any{"type": "string"},
				"review_of": map[string]any{"type": "array", "items": capabilityRef},
			},
			"required": []string{"type", "node_id", "reason", "review_of"},
		},
	}
	if maxItems > 0 {
		items["maxItems"] = maxItems
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"items":     items,
			"rationale": map[string]any{"type": "string"},
		},
		"required": []string{"items", "rationale"},
	}
}

func (c *CodexAppServerClient) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := c.next()
	if err := c.send(map[string]any{"method": method, "id": id, "params": params}); err != nil {
		return nil, err
	}
	for c.stdout.Scan() {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		var msg map[string]json.RawMessage
		if err := json.Unmarshal(c.stdout.Bytes(), &msg); err != nil {
			continue
		}
		rawID, ok := msg["id"]
		if !ok {
			continue
		}
		var responseID int
		if err := json.Unmarshal(rawID, &responseID); err != nil || responseID != id {
			continue
		}
		if rawErr, ok := msg["error"]; ok {
			return nil, fmt.Errorf("codex app-server %s error: %s", method, string(rawErr))
		}
		return msg["result"], nil
	}
	if err := c.stdout.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("codex app-server stream ended waiting for %s: %s", method, strings.TrimSpace(c.stderr.String()))
}

func (c *CodexAppServerClient) notify(method string, params any) error {
	return c.send(map[string]any{"method": method, "params": params})
}

func (c *CodexAppServerClient) send(msg any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return err
	}
	return c.stdin.Flush()
}

func (c *CodexAppServerClient) next() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	return c.nextID
}

func parsePlannerItems(raw string) ([]QueueItem, error) {
	type response struct {
		Items []QueueItem `json:"items"`
	}
	candidate := strings.TrimSpace(raw)
	start := strings.Index(candidate, "{")
	end := strings.LastIndex(candidate, "}")
	if start < 0 || end < start {
		return nil, errors.New("planner response did not contain JSON")
	}
	var decoded response
	if err := json.Unmarshal([]byte(candidate[start:end+1]), &decoded); err != nil {
		return nil, err
	}
	if len(decoded.Items) == 0 {
		return nil, errors.New("planner returned an empty queue")
	}
	for i := range decoded.Items {
		decoded.Items[i].AgentRank = i + 1
	}
	return decoded.Items, nil
}
