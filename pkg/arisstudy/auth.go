package arisstudy

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

const (
	minimumStaticTokenBytes = 32
	maximumStaticTokenBytes = 1024
)

type staticTokenPrincipal struct {
	digest    [sha256.Size]byte
	principal Principal
}

// StaticTokenAuthenticator stores only token digests in memory. Config files
// may provide a plaintext token for local deployments or a precomputed digest.
type StaticTokenAuthenticator struct {
	entries []staticTokenPrincipal
}

func NewStaticTokenAuthenticator(entries []StaticTokenEntry) (StaticTokenAuthenticator, error) {
	authenticator := StaticTokenAuthenticator{entries: make([]staticTokenPrincipal, 0, len(entries))}
	if len(entries) == 0 {
		return authenticator, errors.New("at least one authentication token is required")
	}
	for index, entry := range entries {
		if err := entry.Principal.Validate(); err != nil {
			return StaticTokenAuthenticator{}, fmt.Errorf("token %d principal: %w", index, err)
		}
		var digest [sha256.Size]byte
		digestHex := strings.ToLower(strings.TrimSpace(entry.TokenSHA256))
		if entry.Token != "" {
			if digestHex != "" {
				return StaticTokenAuthenticator{}, fmt.Errorf("token %d must set token or token_sha256, not both", index)
			}
			if entry.Token != strings.TrimSpace(entry.Token) {
				return StaticTokenAuthenticator{}, fmt.Errorf("token %d must not have leading or trailing whitespace", index)
			}
			for _, character := range []byte(entry.Token) {
				if character < 0x21 || character > 0x7e {
					return StaticTokenAuthenticator{}, fmt.Errorf("token %d plaintext secret must use visible ASCII characters", index)
				}
			}
			if len(entry.Token) < minimumStaticTokenBytes || len(entry.Token) > maximumStaticTokenBytes {
				return StaticTokenAuthenticator{}, fmt.Errorf(
					"token %d plaintext secret must contain between %d and %d bytes",
					index, minimumStaticTokenBytes, maximumStaticTokenBytes,
				)
			}
			digest = sha256.Sum256([]byte(entry.Token))
		} else {
			if digestHex == "" {
				return StaticTokenAuthenticator{}, fmt.Errorf("token %d must set token or token_sha256", index)
			}
			decoded, err := hex.DecodeString(digestHex)
			if err != nil || len(decoded) != sha256.Size {
				return StaticTokenAuthenticator{}, fmt.Errorf("token %d has an invalid SHA-256 digest", index)
			}
			copy(digest[:], decoded)
		}
		for _, existing := range authenticator.entries {
			if subtle.ConstantTimeCompare(existing.digest[:], digest[:]) == 1 {
				return StaticTokenAuthenticator{}, fmt.Errorf("token %d duplicates an earlier token", index)
			}
		}
		authenticator.entries = append(authenticator.entries, staticTokenPrincipal{digest: digest, principal: entry.Principal})
	}
	return authenticator, nil
}

func LoadStaticTokenAuthenticator(path string) (StaticTokenAuthenticator, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return StaticTokenAuthenticator{}, err
	}
	var config StaticAuthConfig
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return StaticTokenAuthenticator{}, fmt.Errorf("decode auth config: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return StaticTokenAuthenticator{}, errors.New("decode auth config: trailing JSON values are not allowed")
		}
		return StaticTokenAuthenticator{}, fmt.Errorf("decode auth config: %w", err)
	}
	return NewStaticTokenAuthenticator(config.Tokens)
}

func (authenticator StaticTokenAuthenticator) Authenticate(request *http.Request) (Principal, error) {
	header := strings.TrimSpace(request.Header.Get("Authorization"))
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || len(parts[1]) > maximumStaticTokenBytes {
		return Principal{}, ErrUnauthenticated
	}
	digest := sha256.Sum256([]byte(parts[1]))
	var principal Principal
	found := 0
	for _, entry := range authenticator.entries {
		match := subtle.ConstantTimeCompare(entry.digest[:], digest[:])
		if match == 1 {
			principal = entry.principal
		}
		found |= match
	}
	if found != 1 {
		return Principal{}, ErrUnauthenticated
	}
	return principal, nil
}

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
