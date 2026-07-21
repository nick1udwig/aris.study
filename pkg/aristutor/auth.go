package aristutor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type Role string

const (
	RoleLearner      Role = "learner"
	RoleEducator     Role = "educator"
	RoleContentAdmin Role = "content_admin"
	RoleSystemAdmin  Role = "system_admin"
)

const DefaultTenantID ID = "default"

// Principal is authenticated server-side identity. LearnerID is required for
// learner principals and is never inferred from a request body.
type Principal struct {
	ID        ID   `json:"id"`
	Role      Role `json:"role"`
	TenantID  ID   `json:"tenant_id"`
	LearnerID ID   `json:"learner_id,omitempty"`
}

func (principal Principal) Validate() error {
	if principal.ID == "" {
		return errors.New("principal id is required")
	}
	if principal.TenantID == "" {
		return errors.New("principal tenant_id is required")
	}
	switch principal.Role {
	case RoleLearner:
		if principal.LearnerID == "" {
			return errors.New("learner principal requires learner_id")
		}
	case RoleEducator, RoleContentAdmin, RoleSystemAdmin:
	default:
		return fmt.Errorf("unsupported principal role %q", principal.Role)
	}
	return nil
}

type Authenticator interface {
	Authenticate(*http.Request) (Principal, error)
}

// CompositeAuthenticator lets browser sessions and operational bearer tokens
// share the existing authorization boundary without treating either as a
// fallback identity.
type CompositeAuthenticator []Authenticator

func (authenticators CompositeAuthenticator) Authenticate(request *http.Request) (Principal, error) {
	for _, authenticator := range authenticators {
		if authenticator == nil {
			continue
		}
		principal, err := authenticator.Authenticate(request)
		if err == nil {
			return principal, nil
		}
	}
	return Principal{}, ErrUnauthenticated
}

var ErrUnauthenticated = errors.New("authentication required")

type StaticTokenEntry struct {
	Token       string    `json:"token,omitempty"`
	TokenSHA256 string    `json:"token_sha256,omitempty"`
	Principal   Principal `json:"principal"`
}

type StaticAuthConfig struct {
	Tokens []StaticTokenEntry `json:"tokens"`
}

// StaticTokenAuthenticator stores only token digests in memory. Config files
// may provide a plaintext token for local deployments or a precomputed digest.
type StaticTokenAuthenticator struct {
	principals map[string]Principal
}

func NewStaticTokenAuthenticator(entries []StaticTokenEntry) (StaticTokenAuthenticator, error) {
	authenticator := StaticTokenAuthenticator{principals: map[string]Principal{}}
	if len(entries) == 0 {
		return authenticator, errors.New("at least one authentication token is required")
	}
	for index, entry := range entries {
		if err := entry.Principal.Validate(); err != nil {
			return StaticTokenAuthenticator{}, fmt.Errorf("token %d principal: %w", index, err)
		}
		digest := strings.ToLower(strings.TrimSpace(entry.TokenSHA256))
		if strings.TrimSpace(entry.Token) != "" {
			if digest != "" {
				return StaticTokenAuthenticator{}, fmt.Errorf("token %d must set token or token_sha256, not both", index)
			}
			digest = hashToken(entry.Token)
		}
		if len(digest) != sha256.Size*2 {
			return StaticTokenAuthenticator{}, fmt.Errorf("token %d has an invalid SHA-256 digest", index)
		}
		if _, err := hex.DecodeString(digest); err != nil {
			return StaticTokenAuthenticator{}, fmt.Errorf("token %d has an invalid SHA-256 digest", index)
		}
		if _, duplicate := authenticator.principals[digest]; duplicate {
			return StaticTokenAuthenticator{}, fmt.Errorf("token %d duplicates an earlier token", index)
		}
		authenticator.principals[digest] = entry.Principal
	}
	return authenticator, nil
}

func LoadStaticTokenAuthenticator(path string) (StaticTokenAuthenticator, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return StaticTokenAuthenticator{}, err
	}
	var config StaticAuthConfig
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return StaticTokenAuthenticator{}, fmt.Errorf("decode auth config: %w", err)
	}
	return NewStaticTokenAuthenticator(config.Tokens)
}

func (authenticator StaticTokenAuthenticator) Authenticate(request *http.Request) (Principal, error) {
	header := strings.TrimSpace(request.Header.Get("Authorization"))
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(strings.TrimSpace(scheme), "Bearer") || strings.TrimSpace(token) == "" {
		return Principal{}, ErrUnauthenticated
	}
	principal, ok := authenticator.principals[hashToken(strings.TrimSpace(token))]
	if !ok {
		return Principal{}, ErrUnauthenticated
	}
	return principal, nil
}

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
