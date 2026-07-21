package arisstudy

import (
	"bytes"
	"context"
	cryptorand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultOpenAIBaseURL       = "https://api.openai.com/v1"
	defaultOpenAIMaxRetries    = 2
	defaultOpenAIToolRounds    = 8
	defaultOpenAIRetryDelay    = 500 * time.Millisecond
	defaultOpenAIClientTimeout = 10 * time.Minute
	maxOpenAIErrorBodyBytes    = 4 * 1024 * 1024
)

type OpenAIResponsesConfig struct {
	APIKey       string
	BaseURL      string
	Organization string
	Project      string
	HTTPClient   *http.Client
	// MaxRetries defaults to two when zero. Use a negative value to disable
	// retries entirely.
	MaxRetries     int
	RetryBaseDelay time.Duration
	// MaxToolRounds defaults to eight when zero.
	MaxToolRounds int
	Logger        Logger
}

// OpenAIResponsesBackend calls POST /v1/responses directly. Keeping the HTTP
// transport behind LLMBackend avoids coupling the learning domain to one SDK
// while still preserving the complete Responses output-item/tool-call flow.
type OpenAIResponsesBackend struct {
	apiKey         string
	endpoint       string
	organization   string
	project        string
	httpClient     *http.Client
	maxRetries     int
	retryBaseDelay time.Duration
	maxToolRounds  int
	logger         Logger
}

func NewOpenAIResponsesBackend(config OpenAIResponsesConfig) (*OpenAIResponsesBackend, error) {
	apiKey := strings.TrimSpace(config.APIKey)
	if apiKey == "" {
		return nil, errors.New("OPENAI_API_KEY is required for the openai LLM provider")
	}
	baseURL := strings.TrimSpace(config.BaseURL)
	if baseURL == "" {
		baseURL = DefaultOpenAIBaseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid OpenAI base URL %q", baseURL)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return nil, fmt.Errorf("OpenAI base URL must use http or https, got %q", parsed.Scheme)
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("OpenAI base URL may not contain credentials, a query, or a fragment")
	}
	endpoint := strings.TrimRight(baseURL, "/")
	if !strings.HasSuffix(endpoint, "/responses") {
		endpoint += "/responses"
	}
	client := config.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: defaultOpenAIClientTimeout}
	}
	maxRetries := config.MaxRetries
	if maxRetries == 0 {
		maxRetries = defaultOpenAIMaxRetries
	} else if maxRetries < 0 {
		maxRetries = 0
	}
	retryDelay := config.RetryBaseDelay
	if retryDelay <= 0 {
		retryDelay = defaultOpenAIRetryDelay
	}
	maxToolRounds := config.MaxToolRounds
	if maxToolRounds == 0 {
		maxToolRounds = defaultOpenAIToolRounds
	} else if maxToolRounds < 0 {
		return nil, errors.New("OpenAI max tool rounds cannot be negative")
	}
	return &OpenAIResponsesBackend{
		apiKey: apiKey, endpoint: endpoint,
		organization: strings.TrimSpace(config.Organization), project: strings.TrimSpace(config.Project),
		httpClient: client, maxRetries: maxRetries, retryBaseDelay: retryDelay,
		maxToolRounds: maxToolRounds, logger: config.Logger,
	}, nil
}

func (backend *OpenAIResponsesBackend) Provider() string { return LLMProviderOpenAIResponses }

func (backend *OpenAIResponsesBackend) Generate(ctx context.Context, request LLMRequest) (LLMResponse, error) {
	if backend == nil {
		return LLMResponse{}, errors.New("OpenAI Responses backend is nil")
	}
	if err := validateLLMRequest(request); err != nil {
		return LLMResponse{}, err
	}
	prompt := request.Prompt
	if request.Workspace != nil {
		var err error
		prompt, err = promptWithContextFiles(prompt, request.Workspace.Files)
		if err != nil {
			return LLMResponse{}, err
		}
	}
	tools, handlers, err := openAITools(request.Tools)
	if err != nil {
		return LLMResponse{}, err
	}
	metadata, err := validOpenAIMetadata(request.Metadata)
	if err != nil {
		return LLMResponse{}, err
	}
	if len(request.SafetyIdentifier) > 64 {
		return LLMResponse{}, errors.New("OpenAI safety identifier exceeds 64 characters")
	}
	input := []any{map[string]any{
		"role":    "user",
		"content": []any{map[string]any{"type": "input_text", "text": prompt}},
	}}
	var aggregate LLMUsage
	for round := 0; round <= backend.maxToolRounds; round++ {
		payload := map[string]any{
			"model":   request.Model,
			"input":   input,
			"store":   false,
			"include": []string{"reasoning.encrypted_content"},
		}
		if effort := normalizedLLMEffort(request.Effort); effort != "" {
			payload["reasoning"] = map[string]any{"effort": effort}
		}
		if request.OutputSchema != nil {
			payload["text"] = map[string]any{"format": map[string]any{
				"type": "json_schema", "name": openAISchemaName(request.OutputSchemaName),
				"strict": true, "schema": request.OutputSchema,
			}}
		}
		if len(tools) > 0 {
			payload["tools"] = tools
			payload["tool_choice"] = "auto"
			payload["parallel_tool_calls"] = false
		}
		if len(metadata) > 0 {
			payload["metadata"] = metadata
		}
		if request.SafetyIdentifier != "" {
			payload["safety_identifier"] = request.SafetyIdentifier
		}
		backend.logger.Debugf("openai responses: starting model=%s effort=%s round=%d prompt_bytes=%d tools=%d",
			request.Model, normalizedLLMEffort(request.Effort), round+1, len(prompt), len(tools))
		roundStarted := time.Now()
		response, requestID, err := backend.createResponse(ctx, payload)
		if err != nil {
			return LLMResponse{}, err
		}
		aggregate = addLLMUsage(aggregate, response.Usage.llmUsage())
		if response.Error != nil {
			return LLMResponse{}, fmt.Errorf("OpenAI response %s failed: %s", response.ID, strings.TrimSpace(response.Error.Message))
		}
		if response.Status != "completed" {
			details := strings.TrimSpace(string(response.IncompleteDetails))
			if details == "" || details == "null" {
				details = "no incomplete details"
			}
			return LLMResponse{}, fmt.Errorf("OpenAI response %s ended with status %q: %s", response.ID, response.Status, details)
		}
		text, refusal, calls, err := parseOpenAIOutput(response.Output)
		if err != nil {
			return LLMResponse{}, fmt.Errorf("parse OpenAI response %s: %w", response.ID, err)
		}
		backend.logger.Debugf("openai responses: completed model=%s response=%s request=%s round=%d duration=%s calls=%d input_tokens=%d output_tokens=%d",
			response.Model, response.ID, requestID, round+1, time.Since(roundStarted), len(calls), response.Usage.InputTokens, response.Usage.OutputTokens)
		if len(calls) == 0 {
			if refusal != "" {
				return LLMResponse{}, &LLMRefusalError{
					Provider: backend.Provider(), ResponseID: response.ID, Reason: refusal,
				}
			}
			if strings.TrimSpace(text) != "" {
				return LLMResponse{
					Provider: backend.Provider(), Model: response.Model, ID: response.ID,
					RequestID: requestID, Text: text, Usage: aggregate,
				}, nil
			}
			return LLMResponse{}, fmt.Errorf("OpenAI response %s returned no text or function calls", response.ID)
		}
		if round == backend.maxToolRounds {
			return LLMResponse{}, fmt.Errorf("OpenAI response exceeded %d tool/continuation rounds", backend.maxToolRounds)
		}
		for _, item := range response.Output {
			input = append(input, item)
		}
		for _, call := range calls {
			output := ""
			handler, found := handlers[call.Name]
			if !found {
				output = fmt.Sprintf("Tool call failed: tool %q is not registered", call.Name)
			} else {
				arguments := json.RawMessage(call.Arguments)
				if len(bytes.TrimSpace(arguments)) == 0 {
					arguments = json.RawMessage(`{}`)
				}
				output, err = handler(ctx, arguments)
				if err != nil {
					if ctx.Err() != nil {
						return LLMResponse{}, ctx.Err()
					}
					output = "Tool call failed: " + err.Error()
				}
			}
			input = append(input, map[string]any{
				"type": "function_call_output", "call_id": call.CallID, "output": output,
			})
		}
	}
	return LLMResponse{}, errors.New("OpenAI response loop ended unexpectedly")
}

type openAIResponseEnvelope struct {
	ID                string                   `json:"id"`
	Model             string                   `json:"model"`
	Status            string                   `json:"status"`
	Error             *openAIResponseBodyError `json:"error"`
	IncompleteDetails json.RawMessage          `json:"incomplete_details"`
	Output            []json.RawMessage        `json:"output"`
	Usage             openAIResponseUsage      `json:"usage"`
}

type openAIResponseBodyError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

type openAIResponseUsage struct {
	InputTokens   int64 `json:"input_tokens"`
	OutputTokens  int64 `json:"output_tokens"`
	TotalTokens   int64 `json:"total_tokens"`
	OutputDetails struct {
		ReasoningTokens int64 `json:"reasoning_tokens"`
	} `json:"output_tokens_details"`
}

func (usage openAIResponseUsage) llmUsage() LLMUsage {
	return LLMUsage{
		InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens,
		ReasoningTokens: usage.OutputDetails.ReasoningTokens, TotalTokens: usage.TotalTokens,
	}
}

type openAIFunctionCall struct {
	CallID    string
	Name      string
	Arguments string
}

func parseOpenAIOutput(output []json.RawMessage) (string, string, []openAIFunctionCall, error) {
	var text strings.Builder
	var refusal strings.Builder
	var calls []openAIFunctionCall
	for _, raw := range output {
		var item struct {
			Type      string `json:"type"`
			CallID    string `json:"call_id"`
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
			Content   []struct {
				Type    string `json:"type"`
				Text    string `json:"text"`
				Refusal string `json:"refusal"`
			} `json:"content"`
		}
		if err := json.Unmarshal(raw, &item); err != nil {
			return "", "", nil, err
		}
		switch item.Type {
		case "message":
			for _, part := range item.Content {
				switch part.Type {
				case "output_text":
					text.WriteString(part.Text)
				case "refusal":
					refusal.WriteString(part.Refusal)
				}
			}
		case "function_call":
			if item.CallID == "" || item.Name == "" {
				return "", "", nil, errors.New("function call is missing call_id or name")
			}
			calls = append(calls, openAIFunctionCall{
				CallID: item.CallID, Name: item.Name, Arguments: item.Arguments,
			})
		}
	}
	return text.String(), refusal.String(), calls, nil
}

func openAITools(tools []LLMTool) ([]map[string]any, map[string]func(context.Context, json.RawMessage) (string, error), error) {
	if len(tools) == 0 {
		return nil, nil, nil
	}
	specs := make([]map[string]any, 0, len(tools))
	handlers := make(map[string]func(context.Context, json.RawMessage) (string, error), len(tools))
	for _, tool := range tools {
		name := strings.TrimSpace(tool.Name)
		if _, duplicate := handlers[name]; duplicate {
			return nil, nil, fmt.Errorf("duplicate LLM tool %q", name)
		}
		parameters := tool.InputSchema
		if parameters == nil {
			parameters = map[string]any{
				"type": "object", "properties": map[string]any{}, "additionalProperties": false,
			}
		}
		specs = append(specs, map[string]any{
			"type": "function", "name": name, "description": tool.Description,
			"parameters": parameters, "strict": false,
		})
		handlers[name] = tool.Handler
	}
	return specs, handlers, nil
}

func validOpenAIMetadata(metadata map[string]string) (map[string]string, error) {
	if len(metadata) == 0 {
		return nil, nil
	}
	if len(metadata) > 16 {
		return nil, errors.New("OpenAI metadata exceeds 16 entries")
	}
	result := make(map[string]string, len(metadata))
	for key, value := range metadata {
		if len(key) > 64 {
			return nil, fmt.Errorf("OpenAI metadata key %q exceeds 64 characters", key)
		}
		if len(value) > 512 {
			return nil, fmt.Errorf("OpenAI metadata value for %q exceeds 512 characters", key)
		}
		result[key] = value
	}
	return result, nil
}

func openAISchemaName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "aris_study_response"
	}
	var name strings.Builder
	for _, character := range value {
		if (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') || character == '_' || character == '-' {
			name.WriteRune(character)
		} else {
			name.WriteByte('_')
		}
		if name.Len() == 64 {
			break
		}
	}
	if name.Len() == 0 {
		return "aris_study_response"
	}
	return name.String()
}

// OpenAIAPIError is safe to surface operationally: it contains the provider's
// structured error and request ID, never the API key or Authorization header.
type OpenAIAPIError struct {
	StatusCode int
	RequestID  string
	Type       string
	Code       string
	Param      string
	Message    string
}

func (e *OpenAIAPIError) Error() string {
	label := fmt.Sprintf("OpenAI API returned HTTP %d", e.StatusCode)
	if e.RequestID != "" {
		label += " (request " + e.RequestID + ")"
	}
	if strings.TrimSpace(e.Message) != "" {
		label += ": " + strings.TrimSpace(e.Message)
	}
	return label
}

func (backend *OpenAIResponsesBackend) createResponse(ctx context.Context, payload map[string]any) (openAIResponseEnvelope, string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return openAIResponseEnvelope{}, "", fmt.Errorf("marshal OpenAI request: %w", err)
	}
	var lastErr error
	for attempt := 0; attempt <= backend.maxRetries; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, backend.endpoint, bytes.NewReader(body))
		if err != nil {
			return openAIResponseEnvelope{}, "", err
		}
		request.Header.Set("Authorization", "Bearer "+backend.apiKey)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("User-Agent", "aris.study/0.1")
		if backend.organization != "" {
			request.Header.Set("OpenAI-Organization", backend.organization)
		}
		if backend.project != "" {
			request.Header.Set("OpenAI-Project", backend.project)
		}
		response, doErr := backend.httpClient.Do(request)
		if doErr != nil {
			if ctx.Err() != nil {
				return openAIResponseEnvelope{}, "", ctx.Err()
			}
			lastErr = fmt.Errorf("OpenAI API request failed: %w", doErr)
			if attempt == backend.maxRetries {
				return openAIResponseEnvelope{}, "", lastErr
			}
			delay := backend.retryDelay(attempt, nil)
			backend.logger.Warnf("openai responses: transient network failure attempt=%d/%d retry_in=%s error=%v",
				attempt+1, backend.maxRetries+1, delay, doErr)
			if err := waitForRetry(ctx, delay); err != nil {
				return openAIResponseEnvelope{}, "", err
			}
			continue
		}
		requestID := response.Header.Get("x-request-id")
		responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, maxOpenAIErrorBodyBytes+1))
		closeErr := response.Body.Close()
		if readErr != nil {
			return openAIResponseEnvelope{}, requestID, fmt.Errorf("read OpenAI API response: %w", readErr)
		}
		if closeErr != nil {
			return openAIResponseEnvelope{}, requestID, fmt.Errorf("close OpenAI API response: %w", closeErr)
		}
		if len(responseBody) > maxOpenAIErrorBodyBytes {
			return openAIResponseEnvelope{}, requestID, errors.New("OpenAI API response exceeded the maximum accepted size")
		}
		if response.StatusCode >= 200 && response.StatusCode < 300 {
			var decoded openAIResponseEnvelope
			if err := json.Unmarshal(responseBody, &decoded); err != nil {
				return openAIResponseEnvelope{}, requestID, fmt.Errorf("decode OpenAI API response: %w", err)
			}
			return decoded, requestID, nil
		}
		apiErr := decodeOpenAIAPIError(response.StatusCode, requestID, responseBody)
		lastErr = apiErr
		if attempt == backend.maxRetries || !retryableOpenAIError(response.StatusCode, apiErr) {
			return openAIResponseEnvelope{}, requestID, apiErr
		}
		delay := backend.retryDelay(attempt, response.Header)
		backend.logger.Warnf("openai responses: transient API failure status=%d request=%s attempt=%d/%d retry_in=%s",
			response.StatusCode, requestID, attempt+1, backend.maxRetries+1, delay)
		if err := waitForRetry(ctx, delay); err != nil {
			return openAIResponseEnvelope{}, requestID, err
		}
	}
	return openAIResponseEnvelope{}, "", lastErr
}

func decodeOpenAIAPIError(status int, requestID string, body []byte) *OpenAIAPIError {
	var envelope struct {
		Error struct {
			Message string          `json:"message"`
			Type    string          `json:"type"`
			Code    json.RawMessage `json:"code"`
			Param   json.RawMessage `json:"param"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &envelope)
	message := strings.TrimSpace(envelope.Error.Message)
	if message == "" {
		message = strings.TrimSpace(http.StatusText(status))
	}
	return &OpenAIAPIError{
		StatusCode: status, RequestID: requestID, Type: envelope.Error.Type,
		Code: jsonScalarString(envelope.Error.Code), Param: jsonScalarString(envelope.Error.Param), Message: message,
	}
}

func jsonScalarString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return strings.TrimSpace(string(raw))
}

func retryableOpenAIError(status int, apiErr *OpenAIAPIError) bool {
	if status == http.StatusTooManyRequests && apiErr != nil {
		switch strings.ToLower(strings.TrimSpace(apiErr.Code)) {
		case "insufficient_quota", "billing_hard_limit_reached":
			return false
		}
	}
	return status == http.StatusRequestTimeout || status == http.StatusConflict || status == http.StatusTooManyRequests || status >= 500
}

func (backend *OpenAIResponsesBackend) retryDelay(attempt int, headers http.Header) time.Duration {
	if headers != nil {
		if value := strings.TrimSpace(headers.Get("retry-after-ms")); value != "" {
			if milliseconds, err := strconv.ParseFloat(value, 64); err == nil && milliseconds >= 0 {
				return cappedRetryDelay(time.Duration(milliseconds * float64(time.Millisecond)))
			}
		}
		if value := strings.TrimSpace(headers.Get("Retry-After")); value != "" {
			if seconds, err := strconv.ParseFloat(value, 64); err == nil && seconds >= 0 {
				return cappedRetryDelay(time.Duration(seconds * float64(time.Second)))
			}
			if at, err := http.ParseTime(value); err == nil {
				return cappedRetryDelay(time.Until(at))
			}
		}
	}
	delay := backend.retryBaseDelay
	for index := 0; index < attempt && delay < 8*time.Second; index++ {
		delay *= 2
	}
	if delay > 8*time.Second {
		delay = 8 * time.Second
	}
	return jitterRetryDelay(delay)
}

func cappedRetryDelay(delay time.Duration) time.Duration {
	if delay < 0 {
		return 0
	}
	if delay > time.Minute {
		return time.Minute
	}
	return delay
}

func jitterRetryDelay(delay time.Duration) time.Duration {
	if delay <= 0 {
		return 0
	}
	var random [2]byte
	if _, err := cryptorand.Read(random[:]); err != nil {
		return delay
	}
	// Jitter within [0.75, 1.25] to avoid synchronized retries.
	fraction := float64(binary.BigEndian.Uint16(random[:])) / 65535
	factor := 0.75 + (0.5 * fraction)
	return time.Duration(float64(delay) * factor)
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func addLLMUsage(left, right LLMUsage) LLMUsage {
	left.InputTokens += right.InputTokens
	left.OutputTokens += right.OutputTokens
	left.ReasoningTokens += right.ReasoningTokens
	left.TotalTokens += right.TotalTokens
	return left
}
