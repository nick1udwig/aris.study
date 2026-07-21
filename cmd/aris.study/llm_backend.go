package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"aris.study/pkg/arisstudy"
)

type llmProviderFlags struct {
	provider            *string
	openAIBaseURL       *string
	openAIOrganization  *string
	openAIProject       *string
	openAIMaxRetries    *int
	openAITimeout       *time.Duration
	openAIMaxToolRounds *int
}

func addLLMProviderFlags(fs *flag.FlagSet) llmProviderFlags {
	return llmProviderFlags{
		provider: fs.String("llm-provider", "codex", "LLM provider: codex or openai"),
		openAIBaseURL: fs.String("openai-base-url", environmentOrDefault("OPENAI_BASE_URL", arisstudy.DefaultOpenAIBaseURL),
			"OpenAI API base URL; defaults to OPENAI_BASE_URL or the public v1 API"),
		openAIOrganization: fs.String("openai-organization", strings.TrimSpace(os.Getenv("OPENAI_ORG_ID")),
			"optional OpenAI organization; defaults to OPENAI_ORG_ID"),
		openAIProject: fs.String("openai-project", strings.TrimSpace(os.Getenv("OPENAI_PROJECT_ID")),
			"optional OpenAI project; defaults to OPENAI_PROJECT_ID"),
		openAIMaxRetries:    fs.Int("openai-max-retries", 2, "maximum retries for transient OpenAI API failures"),
		openAITimeout:       fs.Duration("openai-timeout", 10*time.Minute, "timeout for one OpenAI Responses HTTP request"),
		openAIMaxToolRounds: fs.Int("openai-max-tool-rounds", 8, "maximum application-side OpenAI function-call continuations"),
	}
}

func (flags llmProviderFlags) backend(codexBin, cwd string, logger arisstudy.Logger) (arisstudy.LLMBackend, error) {
	provider := strings.ToLower(strings.TrimSpace(*flags.provider))
	switch provider {
	case "codex", arisstudy.LLMProviderCodexAppServer:
		return arisstudy.CodexAppServerBackend{Bin: codexBin, CWD: cwd, Logger: logger}, nil
	case "openai", arisstudy.LLMProviderOpenAIResponses:
		apiKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
		maxRetries := *flags.openAIMaxRetries
		if maxRetries == 0 {
			// The library's zero value selects its safe default; the CLI's explicit
			// zero means the operator wants no retries.
			maxRetries = -1
		}
		return arisstudy.NewOpenAIResponsesBackend(arisstudy.OpenAIResponsesConfig{
			APIKey: apiKey, BaseURL: *flags.openAIBaseURL,
			Organization: *flags.openAIOrganization, Project: *flags.openAIProject,
			HTTPClient: &http.Client{Timeout: *flags.openAITimeout},
			MaxRetries: maxRetries, MaxToolRounds: *flags.openAIMaxToolRounds,
			Logger: logger,
		})
	default:
		return nil, fmt.Errorf("unknown LLM provider %q; use codex or openai", provider)
	}
}

func environmentOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
