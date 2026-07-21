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
)

func (p CodexAppServerPlanner) PlanQueue(ctx context.Context, req PlanRequest) (LessonQueue, error) {
	prompt, err := BuildPlannerPrompt(req)
	if err != nil {
		return LessonQueue{}, err
	}
	bin := p.Bin
	if bin == "" {
		bin = "codex"
	}
	model := p.Model
	if model == "" {
		model = DefaultQueuePlannerModel
	}
	effort := p.Effort
	if strings.TrimSpace(effort) == "" {
		effort = DefaultQueuePlannerEffort
	}
	effort = normalizedCodexEffort(effort)
	p.Logger.Debugf("planner: starting codex app-server model=%s effort=%s prompt_bytes=%d frontier=%v due_capabilities=%v", model, effort, len(prompt), req.Frontier, req.DueCapabilities)
	client := NewCodexAppServerClient(bin, p.CWD)
	if err := client.Start(ctx); err != nil {
		return LessonQueue{}, err
	}
	defer client.Close()
	if err := client.Initialize(ctx); err != nil {
		return LessonQueue{}, err
	}
	threadID, err := client.StartThread(ctx, model)
	if err != nil {
		return LessonQueue{}, err
	}
	raw, err := client.StartTurnAndCollect(ctx, threadID, prompt, CodexTurnOptions{
		Effort:       effort,
		OutputSchema: plannerOutputSchema(req.MaxItems),
	})
	if err != nil {
		return LessonQueue{}, err
	}
	p.Logger.Debugf("planner: completed codex turn thread=%s raw_bytes=%d", threadID, len(raw))
	items, err := parsePlannerItems(raw)
	if err != nil {
		return LessonQueue{}, err
	}
	return LessonQueue{
		ID:        ID(fmt.Sprintf("queue_%d", time.Now().UnixNano())),
		CourseID:  req.Course.ID,
		SessionID: req.SessionID,
		Seed:      req.Seed,
		CreatedAt: time.Now().UTC(),
		Items:     items,
		AgentTrace: AgentTrace{
			Provider: "codex-app-server",
			ThreadID: threadID,
			Prompt:   prompt,
			Raw:      raw,
			At:       time.Now().UTC(),
		},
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
	Effort       string
	OutputSchema any
}

// CodexDynamicTool is a thread-scoped, client-implemented tool exposed through
// the app-server protocol. Tool results enter model context only when the model
// elects to call the tool.
type CodexDynamicTool struct {
	Name        string
	Description string
	InputSchema any
	Handler     func(context.Context, json.RawMessage) (string, error)
}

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
	if err := c.send(map[string]any{
		"method": "turn/start",
		"id":     id,
		"params": params,
	}); err != nil {
		return "", err
	}
	return c.collectTurn(ctx, id)
}

func (c *CodexAppServerClient) collectTurn(ctx context.Context, requestID int) (string, error) {
	var deltas strings.Builder
	var completedMessage string
	var finalMessage string
	var turnError string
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
		return nil, errors.New("codex planner response did not contain JSON")
	}
	var decoded response
	if err := json.Unmarshal([]byte(candidate[start:end+1]), &decoded); err != nil {
		return nil, err
	}
	if len(decoded.Items) == 0 {
		return nil, errors.New("codex planner returned an empty queue")
	}
	for i := range decoded.Items {
		decoded.Items[i].AgentRank = i + 1
	}
	return decoded.Items, nil
}
