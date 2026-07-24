package main

import (
	"flag"
	"strings"
	"testing"

	"aris.study/pkg/arisstudy"
)

func TestLLMProviderFlagsBuildCodexAndOpenAIBackends(t *testing.T) {
	t.Run("codex default", func(t *testing.T) {
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		flags := addLLMProviderFlags(fs)
		if err := fs.Parse([]string{"--codex-max-tool-calls", "3"}); err != nil {
			t.Fatal(err)
		}
		backend, err := flags.backend("codex-test", "/tmp", arisstudy.Logger{})
		if err != nil {
			t.Fatal(err)
		}
		if backend.Provider() != arisstudy.LLMProviderCodexAppServer {
			t.Fatalf("provider = %q", backend.Provider())
		}
		codexBackend, ok := backend.(arisstudy.CodexAppServerBackend)
		if !ok || codexBackend.MaxToolCalls != 3 {
			t.Fatalf("Codex backend = %#v, want a three-call bound", backend)
		}
	})

	t.Run("openai from environment", func(t *testing.T) {
		t.Setenv("OPENAI_API_KEY", "test-key")
		t.Setenv("OPENAI_BASE_URL", "https://gateway.example/v1")
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		flags := addLLMProviderFlags(fs)
		if err := fs.Parse([]string{"--llm-provider", "openai", "--openai-max-retries", "4"}); err != nil {
			t.Fatal(err)
		}
		backend, err := flags.backend("", "", arisstudy.Logger{})
		if err != nil {
			t.Fatal(err)
		}
		if backend.Provider() != arisstudy.LLMProviderOpenAIResponses {
			t.Fatalf("provider = %q", backend.Provider())
		}
	})
}

func TestCodexProviderRejectsUnboundedToolConfiguration(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	flags := addLLMProviderFlags(fs)
	if err := fs.Parse([]string{"--codex-max-tool-calls", "0"}); err != nil {
		t.Fatal(err)
	}
	_, err := flags.backend("codex-test", "/tmp", arisstudy.Logger{})
	if err == nil || !strings.Contains(err.Error(), "at least 1") {
		t.Fatalf("unbounded Codex configuration error = %v", err)
	}
}

func TestOpenAIProviderRequiresEnvironmentAPIKey(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	flags := addLLMProviderFlags(fs)
	if err := fs.Parse([]string{"--llm-provider", "openai"}); err != nil {
		t.Fatal(err)
	}
	_, err := flags.backend("", "", arisstudy.Logger{})
	if err == nil || !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Fatalf("missing key error = %v", err)
	}
}
