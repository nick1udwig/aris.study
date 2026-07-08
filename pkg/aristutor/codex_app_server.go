package aristutor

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
	CWD    string
	Logger Logger
}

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
		model = "gpt-5.4"
	}
	p.Logger.Debugf("planner: starting codex app-server model=%s prompt_bytes=%d frontier=%v due_reviews=%v", model, len(prompt), req.Frontier, req.DueReviews)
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
	raw, err := client.StartTurnAndCollect(ctx, threadID, prompt)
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
	bin    string
	cwd    string
	cmd    *exec.Cmd
	stdin  *bufio.Writer
	stdout *bufio.Scanner
	stderr bytes.Buffer
	nextID int
	mu     sync.Mutex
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
			"name":    "aristutor",
			"title":   "Aristutor",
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

func (c *CodexAppServerClient) StartThread(ctx context.Context, model string) (string, error) {
	result, err := c.call(ctx, "thread/start", map[string]any{"model": model})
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
	return decoded.Thread.ID, nil
}

func (c *CodexAppServerClient) StartTurnAndCollect(ctx context.Context, threadID, prompt string) (string, error) {
	id := c.next()
	if err := c.send(map[string]any{
		"method": "turn/start",
		"id":     id,
		"params": map[string]any{
			"threadId": threadID,
			"input": []map[string]string{
				{"type": "text", "text": prompt},
			},
		},
	}); err != nil {
		return "", err
	}
	var b strings.Builder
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
		if rawID, ok := msg["id"]; ok {
			var responseID int
			_ = json.Unmarshal(rawID, &responseID)
			if responseID == id {
				if rawErr, ok := msg["error"]; ok {
					return "", fmt.Errorf("codex app-server turn/start error: %s", string(rawErr))
				}
			}
		}
		var method string
		if raw, ok := msg["method"]; ok {
			_ = json.Unmarshal(raw, &method)
		}
		switch method {
		case "item/agentMessage/delta":
			var params struct {
				Delta string `json:"delta"`
			}
			if err := json.Unmarshal(msg["params"], &params); err == nil {
				b.WriteString(params.Delta)
			}
		case "turn/completed":
			return b.String(), nil
		}
	}
	if err := c.stdout.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("codex app-server stream ended before turn/completed: %s", strings.TrimSpace(c.stderr.String()))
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
