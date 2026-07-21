package arisstudy

import (
	"strings"
	"testing"
)

func TestParseStructuredJSONRequiresExactlyOneJSONValue(t *testing.T) {
	var decoded struct {
		Message string `json:"message"`
	}
	if err := parseStructuredJSON(`{"message":"a brace } inside a string"}`, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Message != "a brace } inside a string" {
		t.Fatalf("decoded message = %q", decoded.Message)
	}
	for _, raw := range []string{
		`preface {"message":"guessed"}`,
		`{"message":"first"} {"message":"second"}`,
		"```json\n{\"message\":\"wrapped\"}\n```",
	} {
		if err := parseStructuredJSON(raw, &decoded); err == nil {
			t.Fatalf("parseStructuredJSON(%q) accepted non-contract output", raw)
		}
	}
}

func TestValidateLLMRequestAppliesProviderNeutralTraceLimits(t *testing.T) {
	request := LLMRequest{Model: "model", Prompt: "prompt", SafetyIdentifier: strings.Repeat("x", 65)}
	if err := validateLLMRequest(request); err == nil || !strings.Contains(err.Error(), "safety identifier") {
		t.Fatalf("oversized safety identifier error = %v", err)
	}
	request.SafetyIdentifier = ""
	request.Metadata = map[string]string{strings.Repeat("k", 65): "value"}
	if err := validateLLMRequest(request); err == nil || !strings.Contains(err.Error(), "metadata key") {
		t.Fatalf("oversized metadata key error = %v", err)
	}
}
