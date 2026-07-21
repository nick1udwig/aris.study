package arisstudy

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const testOperationalToken = "operational-token-000000000000000000000001"

func TestStaticTokenAuthenticatorRejectsWeakOrAmbiguousSecrets(t *testing.T) {
	principal := Principal{ID: "system", Role: RoleSystemAdmin, TenantID: "system"}
	for name, entry := range map[string]StaticTokenEntry{
		"blank":           {Principal: principal},
		"short plaintext": {Token: "too-short", Principal: principal},
		"whitespace":      {Token: " " + testOperationalToken, Principal: principal},
		"internal space":  {Token: "operational token 000000000000000000001", Principal: principal},
		"both forms":      {Token: testOperationalToken, TokenSHA256: hashToken(testOperationalToken), Principal: principal},
		"bad digest":      {TokenSHA256: strings.Repeat("a", 63), Principal: principal},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewStaticTokenAuthenticator([]StaticTokenEntry{entry}); err == nil {
				t.Fatal("NewStaticTokenAuthenticator() accepted an unsafe token entry")
			}
		})
	}
}

func TestStaticTokenAuthenticatorAcceptsPlaintextAndDigestTokens(t *testing.T) {
	plainPrincipal := Principal{ID: "plain", Role: RoleContentAdmin, TenantID: "school"}
	digestPrincipal := Principal{ID: "digest", Role: RoleSystemAdmin, TenantID: "system"}
	digestToken := "digest-token-000000000000000000000000001"
	authenticator, err := NewStaticTokenAuthenticator([]StaticTokenEntry{
		{Token: testOperationalToken, Principal: plainPrincipal},
		{TokenSHA256: hashToken(digestToken), Principal: digestPrincipal},
	})
	if err != nil {
		t.Fatal(err)
	}
	for token, want := range map[string]Principal{testOperationalToken: plainPrincipal, digestToken: digestPrincipal} {
		request := httptest.NewRequest(http.MethodGet, "/events", nil)
		request.Header.Set("Authorization", "Bearer "+token)
		got, err := authenticator.Authenticate(request)
		if err != nil || got != want {
			t.Fatalf("Authenticate(%q) = %+v, %v, want %+v", token, got, err, want)
		}
	}
	for _, header := range []string{"", "Basic " + testOperationalToken, "Bearer", "Bearer " + testOperationalToken + " extra", "Bearer wrong-token"} {
		request := httptest.NewRequest(http.MethodGet, "/events", nil)
		request.Header.Set("Authorization", header)
		if _, err := authenticator.Authenticate(request); !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("Authenticate(%q) error = %v, want %v", header, err, ErrUnauthenticated)
		}
	}
}

func TestLoadStaticTokenAuthenticatorRejectsTrailingJSON(t *testing.T) {
	path := t.TempDir() + "/auth.json"
	config := `{"tokens":[{"token":"` + testOperationalToken + `","principal":{"id":"system","role":"system_admin","tenant_id":"system"}}]} {}`
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadStaticTokenAuthenticator(path); err == nil || !strings.Contains(err.Error(), "trailing JSON") {
		t.Fatalf("LoadStaticTokenAuthenticator() error = %v, want trailing JSON rejection", err)
	}
}
