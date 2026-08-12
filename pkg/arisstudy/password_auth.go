package arisstudy

import (
	"crypto/rand"
	"crypto/sha256"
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
	SessionCookieName           = "aris_study_session"
	SecureSessionCookieName     = "__Host-aris_study_session"
	defaultSessionDuration      = 7 * 24 * time.Hour
	argonMemoryKiB              = 64 * 1024
	argonIterations             = 3
	argonParallelism            = 4
	argonSaltBytes              = 16
	argonKeyBytes               = 32
	maximumLoginFailures        = 5
	maximumAccountLoginFailures = 10
	maximumAddressLoginFailures = 50
	maximumAddressRegistrations = 50
	maximumTrackedLoginFailures = 10_000
	loginFailureWindow          = 15 * time.Minute
	maximumPasswordHashes       = 2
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
	store               Store
	secureCookies       bool
	duration            time.Duration
	limiter             *loginRateLimiter
	accountLimiter      *loginRateLimiter
	addressLimiter      *loginRateLimiter
	registrationLimiter *loginRateLimiter
	registrationMu      sync.Mutex
	hashSlots           chan struct{}
}

func NewSessionAuthenticator(store Store, secureCookies bool) *SessionAuthenticator {
	return &SessionAuthenticator{
		store:               store,
		secureCookies:       secureCookies,
		duration:            defaultSessionDuration,
		limiter:             newLoginRateLimiter(maximumLoginFailures),
		accountLimiter:      newLoginRateLimiter(maximumAccountLoginFailures),
		addressLimiter:      newLoginRateLimiter(maximumAddressLoginFailures),
		registrationLimiter: newLoginRateLimiter(maximumAddressRegistrations),
		hashSlots:           make(chan struct{}, maximumPasswordHashes),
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
	token, err := authenticator.sessionToken(request)
	if err != nil {
		return userAccountRecord{}, ErrUnauthenticated
	}
	return authenticator.store.accountForAuthSession(hashToken(token), time.Now().UTC())
}

func (authenticator *SessionAuthenticator) Login(username, clientPasswordHash, remoteAddress string, at time.Time) (AuthSession, error) {
	if authenticator == nil {
		return AuthSession{}, ErrUnauthenticated
	}
	username = strings.TrimSpace(username)
	limitKey := loginLimitKey(username, remoteAddress)
	accountLimitKey := loginAccountLimitKey(username)
	addressLimitKey := loginAddressLimitKey(remoteAddress)
	pairAllowed := authenticator.limiter.allowed(limitKey, at)
	accountAllowed := authenticator.accountLimiter.allowed(accountLimitKey, at)
	addressAllowed := authenticator.addressLimiter.allowed(addressLimitKey, at)
	if !pairAllowed || !accountAllowed || !addressAllowed {
		return AuthSession{}, ErrLoginRateLimited
	}
	if !authenticator.acquireHashSlot() {
		return AuthSession{}, ErrLoginBusy
	}
	defer authenticator.releaseHashSlot()

	passwordInput, passwordInputErr := decodeClientPasswordHash(clientPasswordHash)
	accountErr := ErrInvalidCredentials
	var account userAccountRecord
	if validateUsername(username) == nil {
		account, accountErr = authenticator.store.userAccount(username)
	}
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
		authenticator.accountLimiter.failed(accountLimitKey, at)
		authenticator.addressLimiter.failed(addressLimitKey, at)
		return AuthSession{}, ErrInvalidCredentials
	}

	authenticator.limiter.succeeded(limitKey)
	authenticator.accountLimiter.succeeded(accountLimitKey)
	return authenticator.issueSession(account, at)
}

func (authenticator *SessionAuthenticator) issueSession(account userAccountRecord, at time.Time) (AuthSession, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return AuthSession{}, fmt.Errorf("generate authentication session: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	expiresAt := at.Add(authenticator.duration)
	if err := authenticator.store.createAuthSession(hashToken(token), account.Username, at, expiresAt); err != nil {
		return AuthSession{}, err
	}
	return AuthSession{
		Token: token, Username: account.Username, Principal: principalForAccount(account),
		OnboardingRequired: account.OnboardingRequired, ExpiresAt: expiresAt,
	}, nil
}

func (authenticator *SessionAuthenticator) Revoke(request *http.Request) error {
	if authenticator == nil {
		return nil
	}
	token, err := authenticator.sessionToken(request)
	if err != nil {
		return nil
	}
	return authenticator.store.deleteAuthSession(hashToken(token))
}

func (authenticator *SessionAuthenticator) Cookie(session AuthSession) *http.Cookie {
	return &http.Cookie{
		Name: authenticator.cookieName(), Value: session.Token, Path: "/",
		Expires: session.ExpiresAt, MaxAge: int(authenticator.duration.Seconds()),
		HttpOnly: true, Secure: authenticator.secureCookies, SameSite: http.SameSiteStrictMode,
	}
}

func (authenticator *SessionAuthenticator) ExpiredCookie() *http.Cookie {
	return &http.Cookie{
		Name: authenticator.cookieName(), Value: "", Path: "/", Expires: time.Unix(1, 0), MaxAge: -1,
		HttpOnly: true, Secure: authenticator != nil && authenticator.secureCookies, SameSite: http.SameSiteStrictMode,
	}
}

func (authenticator *SessionAuthenticator) cookieName() string {
	if authenticator != nil && authenticator.secureCookies {
		return SecureSessionCookieName
	}
	return SessionCookieName
}

func (authenticator *SessionAuthenticator) sessionToken(request *http.Request) (string, error) {
	if authenticator == nil || request == nil {
		return "", ErrUnauthenticated
	}
	name := authenticator.cookieName()
	var token string
	count := 0
	for _, cookie := range request.Cookies() {
		if cookie.Name == name {
			count++
			token = cookie.Value
		}
	}
	if count != 1 || token == "" || token != strings.TrimSpace(token) {
		return "", ErrUnauthenticated
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(decoded) != 32 {
		return "", ErrUnauthenticated
	}
	return token, nil
}

func (authenticator *SessionAuthenticator) RegisterLearner(service Service, username, clientPasswordHash string) (LearnerProfile, error) {
	return authenticator.registerLearner(service, username, clientPasswordHash, true)
}

func (authenticator *SessionAuthenticator) registerLearner(service Service, username, clientPasswordHash string, allowExistingLearner bool) (LearnerProfile, error) {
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
	learnerID := ID(username)
	learnerExists, err := authenticator.store.learnerExists(learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	if learnerExists && !allowExistingLearner {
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

	// Serialize the final existence check and account creation within one
	// process. The database uniqueness constraint remains the cross-process
	// authority for usernames.
	authenticator.registrationMu.Lock()
	defer authenticator.registrationMu.Unlock()
	exists, err = authenticator.store.userAccountExists(username)
	if err != nil {
		return LearnerProfile{}, err
	}
	if exists {
		return LearnerProfile{}, ErrAccountExists
	}
	learnerExists, err = authenticator.store.learnerExists(learnerID)
	if err != nil {
		return LearnerProfile{}, err
	}
	if learnerExists && !allowExistingLearner {
		return LearnerProfile{}, ErrAccountExists
	}
	var profile LearnerProfile
	accountCreated := false
	if learnerExists {
		profile, err = service.Learner(learnerID)
	} else if !allowExistingLearner {
		var event Event
		event, err = NewEvent(EventLearnerCreated, learnerID, "", "", "", LearnerCreatedPayload{TenantID: DefaultTenantID})
		if err == nil {
			err = authenticator.store.createPublicLearnerAccount(event, username, passwordHash, true, service.now())
		}
		if err == nil {
			service.Logger.Debugf("public learner registration committed learner=%s event=%s", learnerID, event.ID)
			profile, err = service.Learner(learnerID)
			accountCreated = true
		}
	} else {
		profile, err = service.CreateLearner(learnerID)
	}
	if err != nil {
		return LearnerProfile{}, err
	}
	onboardingRequired := !learnerOnboardingCompleted(profile.Onboarding)
	if !accountCreated {
		if err := authenticator.store.createUserAccount(username, profile.LearnerID, passwordHash, onboardingRequired, service.now()); err != nil {
			return LearnerProfile{}, err
		}
	}
	return profile, nil
}

func (authenticator *SessionAuthenticator) RegisterLearnerSession(service Service, username, clientPasswordHash, remoteAddress string, at time.Time) (LearnerProfile, AuthSession, error) {
	if authenticator == nil {
		return LearnerProfile{}, AuthSession{}, ErrUnauthenticated
	}
	limitKey := loginAddressLimitKey(remoteAddress)
	if !authenticator.registrationLimiter.allowed(limitKey, at) {
		return LearnerProfile{}, AuthSession{}, ErrLoginRateLimited
	}
	// Registration attempts are intentionally counted whether they succeed or
	// fail, which bounds public account and Argon2 work from one address.
	authenticator.registrationLimiter.failed(limitKey, at)
	profile, err := authenticator.registerLearner(service, username, clientPasswordHash, false)
	if err != nil {
		return LearnerProfile{}, AuthSession{}, err
	}
	account, err := authenticator.store.userAccount(strings.TrimSpace(username))
	if err != nil {
		return LearnerProfile{}, AuthSession{}, err
	}
	session, err := authenticator.issueSession(account, at)
	if err != nil {
		return LearnerProfile{}, AuthSession{}, err
	}
	return profile, session, nil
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
	mu              sync.Mutex
	failures        map[string]loginFailures
	maximumFailures int
	maximumEntries  int
}

func newLoginRateLimiter(maximumFailures int) *loginRateLimiter {
	return &loginRateLimiter{
		failures: map[string]loginFailures{}, maximumFailures: maximumFailures,
		maximumEntries: maximumTrackedLoginFailures,
	}
}

func (limiter *loginRateLimiter) allowed(key string, at time.Time) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	failure := limiter.failures[key]
	if !failure.windowEnds.After(at) {
		delete(limiter.failures, key)
		return true
	}
	return failure.count < limiter.maximumFailures
}

func (limiter *loginRateLimiter) failed(key string, at time.Time) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	if limiter.failures == nil {
		limiter.failures = map[string]loginFailures{}
	}
	failure := limiter.failures[key]
	if !failure.windowEnds.After(at) {
		limiter.makeRoom(at, key)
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

func (limiter *loginRateLimiter) makeRoom(at time.Time, incoming string) {
	if _, exists := limiter.failures[incoming]; exists || limiter.maximumEntries <= 0 || len(limiter.failures) < limiter.maximumEntries {
		return
	}
	for key, failure := range limiter.failures {
		if !failure.windowEnds.After(at) {
			delete(limiter.failures, key)
		}
	}
	if len(limiter.failures) < limiter.maximumEntries {
		return
	}
	var oldestKey string
	var oldestEnd time.Time
	for key, failure := range limiter.failures {
		if oldestKey == "" || failure.windowEnds.Before(oldestEnd) {
			oldestKey = key
			oldestEnd = failure.windowEnds
		}
	}
	delete(limiter.failures, oldestKey)
}

func loginLimitKey(username, remoteAddress string) string {
	return loginAccountLimitKey(username) + "\x00" + loginRemoteHost(remoteAddress)
}

func loginAccountLimitKey(username string) string {
	usernameDigest := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(username))))
	return "account:" + hex.EncodeToString(usernameDigest[:])
}

func loginAddressLimitKey(remoteAddress string) string {
	return "address:" + loginRemoteHost(remoteAddress)
}

func loginRemoteHost(remoteAddress string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddress))
	if err != nil {
		host = strings.TrimSpace(remoteAddress)
	}
	return strings.ToLower(strings.TrimSpace(host))
}
