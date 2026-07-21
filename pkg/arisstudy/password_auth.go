package arisstudy

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	SessionCookieName      = "aris_study_session"
	defaultSessionDuration = 7 * 24 * time.Hour
	argonMemoryKiB         = 64 * 1024
	argonIterations        = 3
	argonParallelism       = 4
	argonSaltBytes         = 16
	argonKeyBytes          = 32
	maximumLoginFailures   = 5
	loginFailureWindow     = 15 * time.Minute
	maximumPasswordHashes  = 2
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrLoginRateLimited   = errors.New("too many login attempts; try again later")
	ErrLoginBusy          = errors.New("login service is busy; try again shortly")
	ErrAccountExists      = errors.New("an account with that username already exists")
)

// A syntactically valid dummy hash keeps an unknown username on the same
// memory-hard verification path as a real account. The key intentionally does
// not match the all-zero client digest used for the comparison.
const dummyArgon2idHash = "$argon2id$v=19$m=65536,t=3,p=4$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

type AuthSession struct {
	Token              string
	Username           string
	Principal          Principal
	OnboardingRequired bool
	ExpiresAt          time.Time
}

type SessionAuthenticator struct {
	store         Store
	secureCookies bool
	duration      time.Duration
	limiter       *loginRateLimiter
	hashSlots     chan struct{}
}

func NewSessionAuthenticator(store Store, secureCookies bool) *SessionAuthenticator {
	return &SessionAuthenticator{
		store:         store,
		secureCookies: secureCookies,
		duration:      defaultSessionDuration,
		limiter:       &loginRateLimiter{failures: map[string]loginFailures{}},
		hashSlots:     make(chan struct{}, maximumPasswordHashes),
	}
}

func (authenticator *SessionAuthenticator) Authenticate(request *http.Request) (Principal, error) {
	account, err := authenticator.accountForRequest(request)
	if err != nil {
		return Principal{}, err
	}
	principal := principalForAccount(account)
	if err := principal.Validate(); err != nil {
		return Principal{}, ErrUnauthenticated
	}
	return principal, nil
}

func (authenticator *SessionAuthenticator) accountForRequest(request *http.Request) (userAccountRecord, error) {
	if authenticator == nil {
		return userAccountRecord{}, ErrUnauthenticated
	}
	cookie, err := request.Cookie(SessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return userAccountRecord{}, ErrUnauthenticated
	}
	return authenticator.store.accountForAuthSession(hashToken(cookie.Value), time.Now().UTC())
}

func (authenticator *SessionAuthenticator) Login(username, clientPasswordHash, remoteAddress string, at time.Time) (AuthSession, error) {
	if authenticator == nil {
		return AuthSession{}, ErrUnauthenticated
	}
	username = strings.TrimSpace(username)
	limitKey := loginLimitKey(username, remoteAddress)
	if !authenticator.limiter.allowed(limitKey, at) {
		return AuthSession{}, ErrLoginRateLimited
	}
	if !authenticator.acquireHashSlot() {
		return AuthSession{}, ErrLoginBusy
	}
	defer authenticator.releaseHashSlot()

	passwordInput, passwordInputErr := decodeClientPasswordHash(clientPasswordHash)
	account, accountErr := authenticator.store.userAccount(username)
	encodedHash := dummyArgon2idHash
	if accountErr == nil {
		encodedHash = account.PasswordHash
	} else if !errors.Is(accountErr, ErrInvalidCredentials) {
		return AuthSession{}, accountErr
	}
	if passwordInputErr != nil {
		passwordInput = make([]byte, 32)
	}
	matched, verifyErr := verifyArgon2id(passwordInput, encodedHash)
	if verifyErr != nil && accountErr == nil {
		return AuthSession{}, fmt.Errorf("verify stored password hash: %w", verifyErr)
	}
	if passwordInputErr != nil || accountErr != nil || verifyErr != nil || !matched {
		authenticator.limiter.failed(limitKey, at)
		return AuthSession{}, ErrInvalidCredentials
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return AuthSession{}, fmt.Errorf("generate authentication session: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	expiresAt := at.Add(authenticator.duration)
	if err := authenticator.store.createAuthSession(hashToken(token), account.Username, at, expiresAt); err != nil {
		return AuthSession{}, err
	}
	authenticator.limiter.succeeded(limitKey)
	return AuthSession{
		Token: token, Username: account.Username, Principal: principalForAccount(account),
		OnboardingRequired: account.OnboardingRequired, ExpiresAt: expiresAt,
	}, nil
}

func (authenticator *SessionAuthenticator) Revoke(request *http.Request) error {
	if authenticator == nil {
		return nil
	}
	cookie, err := request.Cookie(SessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return nil
	}
	return authenticator.store.deleteAuthSession(hashToken(cookie.Value))
}

func (authenticator *SessionAuthenticator) Cookie(session AuthSession) *http.Cookie {
	return &http.Cookie{
		Name: SessionCookieName, Value: session.Token, Path: "/",
		Expires: session.ExpiresAt, MaxAge: int(authenticator.duration.Seconds()),
		HttpOnly: true, Secure: authenticator.secureCookies, SameSite: http.SameSiteStrictMode,
	}
}

func (authenticator *SessionAuthenticator) ExpiredCookie() *http.Cookie {
	return &http.Cookie{
		Name: SessionCookieName, Value: "", Path: "/", Expires: time.Unix(1, 0), MaxAge: -1,
		HttpOnly: true, Secure: authenticator != nil && authenticator.secureCookies, SameSite: http.SameSiteStrictMode,
	}
}

func (authenticator *SessionAuthenticator) RegisterLearner(service Service, username, clientPasswordHash string) (LearnerProfile, error) {
	username = strings.TrimSpace(username)
	if err := validateUsername(username); err != nil {
		return LearnerProfile{}, err
	}
	passwordInput, err := decodeClientPasswordHash(clientPasswordHash)
	if err != nil {
		return LearnerProfile{}, err
	}
	exists, err := authenticator.store.userAccountExists(username)
	if err != nil {
		return LearnerProfile{}, err
	}
	if exists {
		return LearnerProfile{}, ErrAccountExists
	}
	if !authenticator.acquireHashSlot() {
		return LearnerProfile{}, ErrLoginBusy
	}
	defer authenticator.releaseHashSlot()
	passwordHash, err := hashArgon2id(passwordInput)
	if err != nil {
		return LearnerProfile{}, err
	}
	learnerID := ID(username)
	learnerExists, err := authenticator.store.learnerExists(learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	var profile LearnerProfile
	if learnerExists {
		profile, err = service.Learner(learnerID)
	} else {
		profile, err = service.CreateLearner(learnerID)
	}
	if err != nil {
		return LearnerProfile{}, err
	}
	onboardingRequired := !learnerOnboardingCompleted(profile.Onboarding)
	if err := authenticator.store.createUserAccount(username, profile.LearnerID, passwordHash, onboardingRequired, service.now()); err != nil {
		return LearnerProfile{}, err
	}
	return profile, nil
}

func (authenticator *SessionAuthenticator) acquireHashSlot() bool {
	select {
	case authenticator.hashSlots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (authenticator *SessionAuthenticator) releaseHashSlot() {
	<-authenticator.hashSlots
}

func principalForAccount(account userAccountRecord) Principal {
	return Principal{
		ID: ID("account:" + account.Username), Role: RoleLearner,
		TenantID: account.TenantID, LearnerID: account.LearnerID,
	}
}

func validateUsername(username string) error {
	if username == "" || len(username) > 80 {
		return errors.New("username must contain between 1 and 80 characters")
	}
	for _, character := range username {
		if (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') || character == '.' || character == '_' || character == '-' {
			continue
		}
		return errors.New("username may contain only letters, numbers, '.', '_', and '-'")
	}
	return nil
}

func decodeClientPasswordHash(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if len(value) != 64 {
		return nil, errors.New("password_hash must be a 64-character SHA-256 hex digest")
	}
	decoded, err := hex.DecodeString(value)
	if err != nil || len(decoded) != 32 {
		return nil, errors.New("password_hash must be a 64-character SHA-256 hex digest")
	}
	return decoded, nil
}

func hashArgon2id(passwordInput []byte) (string, error) {
	salt := make([]byte, argonSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	key := argon2.IDKey(passwordInput, salt, argonIterations, argonMemoryKiB, argonParallelism, argonKeyBytes)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonIterations, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key),
	), nil
}

func verifyArgon2id(passwordInput []byte, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errors.New("invalid Argon2id hash format")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errors.New("unsupported Argon2id version")
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false, errors.New("invalid Argon2id parameters")
	}
	if memory < 7*1024 || memory > 1024*1024 || iterations < 1 || iterations > 10 || parallelism < 1 || parallelism > 16 {
		return false, errors.New("unsafe Argon2id parameters")
	}
	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil || len(salt) < 16 || len(salt) > 64 {
		return false, errors.New("invalid Argon2id salt")
	}
	want, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(want) < 16 || len(want) > 64 {
		return false, errors.New("invalid Argon2id key")
	}
	got := argon2.IDKey(passwordInput, salt, iterations, memory, parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

type loginFailures struct {
	count      int
	windowEnds time.Time
}

type loginRateLimiter struct {
	mu       sync.Mutex
	failures map[string]loginFailures
}

func (limiter *loginRateLimiter) allowed(key string, at time.Time) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	failure := limiter.failures[key]
	if !failure.windowEnds.After(at) {
		delete(limiter.failures, key)
		return true
	}
	return failure.count < maximumLoginFailures
}

func (limiter *loginRateLimiter) failed(key string, at time.Time) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	failure := limiter.failures[key]
	if !failure.windowEnds.After(at) {
		failure = loginFailures{windowEnds: at.Add(loginFailureWindow)}
	}
	failure.count++
	limiter.failures[key] = failure
}

func (limiter *loginRateLimiter) succeeded(key string) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	delete(limiter.failures, key)
}

func loginLimitKey(username, remoteAddress string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddress))
	if err != nil {
		host = strings.TrimSpace(remoteAddress)
	}
	return strings.ToLower(strings.TrimSpace(username)) + "\x00" + host
}
