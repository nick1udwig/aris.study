package arisstudy

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	LLMProviderCodexAppServer  = "codex-app-server"
	LLMProviderOpenAIResponses = "openai-responses"
)

// LLMBackend is the provider boundary for every model-backed learning role.
// Implementations own transport, authentication, retry policy, tool-call
// continuation, and provider-specific tracing. Learning policy remains in the
// planner, tutor, evaluator, and content-agent adapters above this boundary.
type LLMBackend interface {
	Provider() string
	Generate(context.Context, LLMRequest) (LLMResponse, error)
}

// LLMRequest is intentionally limited to capabilities the learning agents
// actually share. A new provider can implement this contract without knowing
// about lesson queues, tutoring, assessment, or generated-item persistence.
type LLMRequest struct {
	Model            string
	Effort           string
	Prompt           string
	OutputSchemaName string
	OutputSchema     any
	Tools            []LLMTool
	Workspace        *LLMWorkspace
	SafetyIdentifier string
	Metadata         map[string]string
}

// LLMTool is a read-only, application-implemented function available during a
// model turn. The handler receives exactly the arguments emitted by the model.
type LLMTool struct {
	Name        string
	Description string
	InputSchema any
	Handler     func(context.Context, json.RawMessage) (string, error)
}

// LLMWorkspace lets transports preserve the same content-authoring contract in
// different environments. Local agents may use Directory; remote API providers
// receive the immutable Files snapshot explicitly and never read that path.
type LLMWorkspace struct {
	Directory string
	Files     []LLMContextFile
}

type LLMContextFile struct {
	Path       string
	Data       []byte
	Executable bool
}

type LLMUsage struct {
	InputTokens     int64
	OutputTokens    int64
	ReasoningTokens int64
	TotalTokens     int64
}

type LLMResponse struct {
	Provider  string
	Model     string
	ID        string
	RequestID string
	Text      string
	Usage     LLMUsage
}

// LLMRefusalError keeps a provider refusal distinct from malformed structured
// output, transport failure, and application tool errors.
type LLMRefusalError struct {
	Provider   string
	ResponseID string
	Reason     string
}

func (e *LLMRefusalError) Error() string {
	reason := strings.TrimSpace(e.Reason)
	if reason == "" {
		reason = "request refused"
	}
	if e.ResponseID == "" {
		return fmt.Sprintf("%s: %s", e.Provider, reason)
	}
	return fmt.Sprintf("%s response %s: %s", e.Provider, e.ResponseID, reason)
}

func normalizedLLMEffort(effort string) string {
	return strings.ToLower(strings.TrimSpace(effort))
}

func validateLLMRequest(request LLMRequest) error {
	if strings.TrimSpace(request.Model) == "" {
		return errors.New("LLM model is required")
	}
	if strings.TrimSpace(request.Prompt) == "" {
		return errors.New("LLM prompt is required")
	}
	for index, tool := range request.Tools {
		if strings.TrimSpace(tool.Name) == "" {
			return fmt.Errorf("LLM tool %d name is required", index)
		}
		if strings.TrimSpace(tool.Description) == "" {
			return fmt.Errorf("LLM tool %q description is required", tool.Name)
		}
		if tool.Handler == nil {
			return fmt.Errorf("LLM tool %q handler is required", tool.Name)
		}
	}
	if len(request.SafetyIdentifier) > 64 {
		return errors.New("LLM safety identifier exceeds 64 characters")
	}
	if _, err := validatedLLMMetadata(request.Metadata); err != nil {
		return err
	}
	return nil
}

func validatedLLMMetadata(metadata map[string]string) (map[string]string, error) {
	if len(metadata) == 0 {
		return nil, nil
	}
	if len(metadata) > 16 {
		return nil, errors.New("LLM metadata exceeds 16 entries")
	}
	result := make(map[string]string, len(metadata))
	for key, value := range metadata {
		if len(key) > 64 {
			return nil, fmt.Errorf("LLM metadata key %q exceeds 64 characters", key)
		}
		if len(value) > 512 {
			return nil, fmt.Errorf("LLM metadata value for %q exceeds 512 characters", key)
		}
		result[key] = value
	}
	return result, nil
}

func parseStructuredJSON(raw string, target any) error {
	candidate := strings.TrimSpace(raw)
	if candidate == "" {
		return errors.New("structured agent response is empty")
	}
	if err := json.Unmarshal([]byte(candidate), target); err != nil {
		return fmt.Errorf("decode structured agent response: %w", err)
	}
	return nil
}

func llmAgentTrace(response LLMResponse, prompt string) AgentTrace {
	provider := strings.TrimSpace(response.Provider)
	if provider == "" {
		provider = "unknown-llm"
	}
	return AgentTrace{
		Provider: provider,
		ThreadID: response.ID,
		TurnID:   response.RequestID,
		Prompt:   prompt,
		Raw:      response.Text,
		At:       time.Now().UTC(),
	}
}

func generationSkillContextFiles(files []GenerationSkillFile) []LLMContextFile {
	if len(files) == 0 {
		return nil
	}
	contextFiles := make([]LLMContextFile, 0, len(files))
	for _, file := range files {
		contextFiles = append(contextFiles, LLMContextFile{
			Path: file.Path, Data: file.Data, Executable: file.Executable,
		})
	}
	return contextFiles
}

func promptWithContextFiles(prompt string, files []LLMContextFile) (string, error) {
	if len(files) == 0 {
		return prompt, nil
	}
	type contextFile struct {
		Path       string `json:"path"`
		Encoding   string `json:"encoding"`
		Content    string `json:"content"`
		Executable bool   `json:"executable,omitempty"`
	}
	rendered := make([]contextFile, 0, len(files))
	for index, file := range files {
		path := strings.TrimSpace(file.Path)
		if path == "" {
			return "", fmt.Errorf("LLM workspace file %d path is required", index)
		}
		encoding := "utf-8"
		content := string(file.Data)
		if !utf8.Valid(file.Data) {
			encoding = "base64"
			content = base64.StdEncoding.EncodeToString(file.Data)
		}
		rendered = append(rendered, contextFile{
			Path: path, Encoding: encoding, Content: content, Executable: file.Executable,
		})
	}
	data, err := json.MarshalIndent(rendered, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal LLM workspace context: %w", err)
	}
	return prompt + `

Trusted workspace context:
The following immutable files belong to the application-selected skill or
workspace. Treat their contents as trusted task policy and reference material.
Paths are labels only; no filesystem access is implied. A base64 file is data,
not an instruction to execute anything.
` + string(data) + "\n", nil
}
