package arisstudy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestArgon2idPasswordHashRoundTrip(t *testing.T) {
	clientHash := clientPasswordHashForTest("correct horse battery staple")
	input, err := decodeClientPasswordHash(clientHash)
	if err != nil {
		t.Fatal(err)
	}
	first, err := hashArgon2id(input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := hashArgon2id(input)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("independent password hashes reused a salt")
	}
	if !strings.HasPrefix(first, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatalf("password hash = %q, want configured Argon2id PHC string", first)
	}
	matched, err := verifyArgon2id(input, first)
	if err != nil || !matched {
		t.Fatalf("verify correct password = %t, %v", matched, err)
	}
	wrong, err := decodeClientPasswordHash(clientPasswordHashForTest("not the password"))
	if err != nil {
		t.Fatal(err)
	}
	matched, err = verifyArgon2id(wrong, first)
	if err != nil || matched {
		t.Fatalf("verify wrong password = %t, %v", matched, err)
	}
}

func TestPasswordLoginCreatesAndRevokesSecureCookieSession(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, true)
	service.Sessions = sessions
	service.Authenticator = CompositeAuthenticator{sessions, testAuthenticator(t)}
	handler := NewHTTPHandler(service)
	clientHash := clientPasswordHashForTest("bookcase-river-orchard")

	registrationBody, err := json.Marshal(loginRequest{Username: "learner", PasswordHash: clientHash})
	if err != nil {
		t.Fatal(err)
	}
	contentAdminRegistration := httptest.NewRecorder()
	contentAdminRequest := authenticatedRequest(
		http.MethodPost, "/admin/learners", bytes.NewBuffer(registrationBody), testContentAdminToken, "content-register-learner",
	)
	handler.ServeHTTP(contentAdminRegistration, contentAdminRequest)
	if contentAdminRegistration.Code != http.StatusForbidden {
		t.Fatalf("content-admin registration = %d, want %d", contentAdminRegistration.Code, http.StatusForbidden)
	}
	registration := httptest.NewRecorder()
	registrationRequest := authenticatedRequest(
		http.MethodPost, "/admin/learners", bytes.NewBuffer(registrationBody), testSystemToken, "register-learner",
	)
	handler.ServeHTTP(registration, registrationRequest)
	if registration.Code != http.StatusCreated {
		t.Fatalf("registration = %d %s", registration.Code, registration.Body.String())
	}

	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	var storedHash string
	var onboardingRequired bool
	if err := db.QueryRow(`SELECT password_hash, onboarding_required FROM user_accounts WHERE username = 'learner'`).Scan(&storedHash, &onboardingRequired); err != nil {
		t.Fatal(err)
	}
	if storedHash == clientHash || !strings.HasPrefix(storedHash, "$argon2id$") {
		t.Fatalf("stored password hash = %q, want a server-side Argon2id hash", storedHash)
	}
	if !onboardingRequired {
		t.Fatal("new password account was not marked for first-login onboarding")
	}

	wrong := httptest.NewRecorder()
	wrongRequest := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
		"username":"learner","password_hash":"`+clientPasswordHashForTest("wrong")+`"}`))
	wrongRequest.Host = "learn.example.test"
	wrongRequest.Header.Set("Origin", "https://learn.example.test")
	handler.ServeHTTP(wrong, wrongRequest)
	if wrong.Code != http.StatusUnauthorized || strings.Contains(wrong.Body.String(), "learner") {
		t.Fatalf("wrong login = %d %q", wrong.Code, wrong.Body.String())
	}

	login := httptest.NewRecorder()
	loginRequest := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{
		"username":"learner","password_hash":"`+clientHash+`"}`))
	loginRequest.Host = "learn.example.test"
	loginRequest.Header.Set("Origin", "https://learn.example.test")
	handler.ServeHTTP(login, loginRequest)
	if login.Code != http.StatusOK {
		t.Fatalf("login = %d %s", login.Code, login.Body.String())
	}
	if !strings.Contains(login.Body.String(), `"onboarding_required":true`) {
		t.Fatalf("new-account login did not request onboarding: %s", login.Body.String())
	}
	var sessionCookie *http.Cookie
	for _, cookie := range login.Result().Cookies() {
		if cookie.Name == SecureSessionCookieName {
			sessionCookie = cookie
			break
		}
	}
	if sessionCookie == nil {
		t.Fatal("login did not set a session cookie")
	}
	if !sessionCookie.HttpOnly || !sessionCookie.Secure || sessionCookie.SameSite != http.SameSiteStrictMode || sessionCookie.Path != "/" || sessionCookie.Domain != "" || sessionCookie.MaxAge <= 0 {
		t.Fatalf("session cookie flags = %+v", sessionCookie)
	}
	if got := login.Header().Get("Strict-Transport-Security"); got != "max-age=31536000" {
		t.Fatalf("Strict-Transport-Security = %q", got)
	}
	if len(sessionCookie.Value) < 40 {
		t.Fatalf("session token length = %d, want at least 256 bits of encoded entropy", len(sessionCookie.Value))
	}
	var storedTokens int
	if err := db.QueryRow(`SELECT COUNT(*) FROM auth_sessions WHERE token_sha256 = ?`, hashToken(sessionCookie.Value)).Scan(&storedTokens); err != nil {
		t.Fatal(err)
	}
	if storedTokens != 1 {
		t.Fatalf("stored session token digests = %d, want 1", storedTokens)
	}
	var plaintextTokens int
	if err := db.QueryRow(`SELECT COUNT(*) FROM auth_sessions WHERE token_sha256 = ?`, sessionCookie.Value).Scan(&plaintextTokens); err != nil {
		t.Fatal(err)
	}
	if plaintextTokens != 0 {
		t.Fatal("session token was stored in plaintext")
	}
	legacyCookieRequest := httptest.NewRequest(http.MethodGet, "/learners/learner", nil)
	legacyCookieRequest.AddCookie(&http.Cookie{Name: SessionCookieName, Value: sessionCookie.Value})
	if _, err := sessions.Authenticate(legacyCookieRequest); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("legacy cookie authenticated secure session: %v", err)
	}
	duplicateCookieRequest := httptest.NewRequest(http.MethodGet, "/learners/learner", nil)
	duplicateCookieRequest.AddCookie(sessionCookie)
	duplicateCookieRequest.AddCookie(sessionCookie)
	if _, err := sessions.Authenticate(duplicateCookieRequest); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("duplicate cookies authenticated session: %v", err)
	}
	missingOrigin := httptest.NewRecorder()
	missingOriginRequest := httptest.NewRequest(http.MethodPost, "/learners/learner/courses/tmaw/plan", nil)
	missingOriginRequest.AddCookie(sessionCookie)
	missingOriginRequest.Header.Set("Idempotency-Key", "missing-origin")
	handler.ServeHTTP(missingOrigin, missingOriginRequest)
	if missingOrigin.Code != http.StatusForbidden {
		t.Fatalf("cookie mutation without provenance = %d, want %d", missingOrigin.Code, http.StatusForbidden)
	}
	if _, err := service.CompleteOnboarding("learner", CompleteOnboardingRequest{Goal: "Build a lasting learning practice"}); err != nil {
		t.Fatalf("CompleteOnboarding() error = %v", err)
	}
	account, err := store.userAccount("learner")
	if err != nil {
		t.Fatal(err)
	}
	if account.OnboardingRequired {
		t.Fatal("completed onboarding did not clear the account requirement")
	}
	sessionStatus := httptest.NewRecorder()
	sessionStatusRequest := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	sessionStatusRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(sessionStatus, sessionStatusRequest)
	if sessionStatus.Code != http.StatusOK || !strings.Contains(sessionStatus.Body.String(), `"onboarding_required":false`) {
		t.Fatalf("session after onboarding = %d %s", sessionStatus.Code, sessionStatus.Body.String())
	}

	owned := httptest.NewRecorder()
	ownedRequest := httptest.NewRequest(http.MethodGet, "/learners/learner", nil)
	ownedRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(owned, ownedRequest)
	if owned.Code != http.StatusOK {
		t.Fatalf("cookie-authenticated learner request = %d %s", owned.Code, owned.Body.String())
	}
	if got := owned.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("cookie-authenticated Cache-Control = %q, want no-store", got)
	}

	logout := httptest.NewRecorder()
	logoutRequest := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	logoutRequest.AddCookie(sessionCookie)
	logoutRequest.Host = "learn.example.test"
	logoutRequest.Header.Set("Origin", "https://learn.example.test")
	handler.ServeHTTP(logout, logoutRequest)
	if logout.Code != http.StatusNoContent {
		t.Fatalf("logout = %d %s", logout.Code, logout.Body.String())
	}

	revoked := httptest.NewRecorder()
	revokedRequest := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	revokedRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(revoked, revokedRequest)
	if revoked.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session = %d, want %d", revoked.Code, http.StatusUnauthorized)
	}
}

func TestPasswordLoginRejectsCrossOriginRequestsAndRateLimitsFailures(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	service.Sessions = sessions
	service.Authenticator = sessions
	if _, err := sessions.RegisterLearner(service, "learner", clientPasswordHashForTest("password")); err != nil {
		t.Fatal(err)
	}
	handler := NewHTTPHandler(service)

	crossOrigin := httptest.NewRecorder()
	crossOriginRequest := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{}`))
	crossOriginRequest.Host = "learn.example.test"
	crossOriginRequest.Header.Set("Origin", "https://attacker.example.test")
	handler.ServeHTTP(crossOrigin, crossOriginRequest)
	if crossOrigin.Code != http.StatusForbidden {
		t.Fatalf("cross-origin login = %d, want %d", crossOrigin.Code, http.StatusForbidden)
	}

	headerless := httptest.NewRecorder()
	headerlessRequest := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{}`))
	headerlessRequest.Host = "learn.example.test"
	handler.ServeHTTP(headerless, headerlessRequest)
	if headerless.Code != http.StatusForbidden {
		t.Fatalf("headerless login = %d, want %d", headerless.Code, http.StatusForbidden)
	}

	sameSite := httptest.NewRecorder()
	sameSiteRequest := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{}`))
	sameSiteRequest.Host = "learn.example.test"
	sameSiteRequest.Header.Set("Origin", "http://learn.example.test/path")
	sameSiteRequest.Header.Set("Sec-Fetch-Site", "same-site")
	handler.ServeHTTP(sameSite, sameSiteRequest)
	if sameSite.Code != http.StatusForbidden {
		t.Fatalf("same-site login = %d, want %d", sameSite.Code, http.StatusForbidden)
	}

	limitKey := loginLimitKey("learner", "192.0.2.4:1234")
	now := time.Now().UTC()
	for attempt := 0; attempt < maximumLoginFailures; attempt++ {
		sessions.limiter.failed(limitKey, now)
	}
	if sessions.limiter.allowed(limitKey, now) {
		t.Fatal("login limiter allowed another attempt after the failure limit")
	}
	sessions.hashSlots <- struct{}{}
	sessions.hashSlots <- struct{}{}
	if _, err := sessions.Login("another-learner", clientPasswordHashForTest("password"), "192.0.2.5:1234", now); !errors.Is(err, ErrLoginBusy) {
		t.Fatalf("saturated login error = %v, want %v", err, ErrLoginBusy)
	}
	<-sessions.hashSlots
	<-sessions.hashSlots
}

func TestLoginRateLimitingCoversAddressSprayAndBoundsState(t *testing.T) {
	store := newTestStore(t)
	sessions := NewSessionAuthenticator(store, false)
	now := time.Now().UTC()
	remoteAddress := "192.0.2.9:1234"
	for attempt := 0; attempt < maximumAddressLoginFailures; attempt++ {
		sessions.addressLimiter.failed(loginAddressLimitKey(remoteAddress), now)
	}
	if _, err := sessions.Login("a-new-name", clientPasswordHashForTest("password"), remoteAddress, now); !errors.Is(err, ErrLoginRateLimited) {
		t.Fatalf("address-wide spray error = %v, want %v", err, ErrLoginRateLimited)
	}
	account := "distributed-target"
	for attempt := 0; attempt < maximumAccountLoginFailures; attempt++ {
		sessions.accountLimiter.failed(loginAccountLimitKey(account), now)
	}
	if _, err := sessions.Login(account, clientPasswordHashForTest("password"), "198.51.100.12:1234", now); !errors.Is(err, ErrLoginRateLimited) {
		t.Fatalf("account-wide distributed attack error = %v, want %v", err, ErrLoginRateLimited)
	}

	limiter := newLoginRateLimiter(maximumLoginFailures)
	limiter.maximumEntries = 3
	for _, key := range []string{"one", "two", "three", "four"} {
		limiter.failed(key, now)
	}
	if got := len(limiter.failures); got > limiter.maximumEntries {
		t.Fatalf("tracked limiter entries = %d, maximum = %d", got, limiter.maximumEntries)
	}
}

func TestRegisterLearnerAddsLoginToExistingProfileWithoutChangingTenant(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearnerInTenant("existing", "school-one"); err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionAuthenticator(store, false)
	profile, err := sessions.RegisterLearner(service, "existing", clientPasswordHashForTest("password"))
	if err != nil {
		t.Fatal(err)
	}
	if profile.TenantID != "school-one" {
		t.Fatalf("registered existing learner tenant = %q, want school-one", profile.TenantID)
	}
	authenticated, err := sessions.Login("existing", clientPasswordHashForTest("password"), "192.0.2.8:1234", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if authenticated.Principal.TenantID != "school-one" || authenticated.Principal.LearnerID != "existing" {
		t.Fatalf("authenticated principal = %+v", authenticated.Principal)
	}
}

func TestPublicRegistrationCannotClaimExistingLearnerProfile(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearnerInTenant("existing", "school-one"); err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionAuthenticator(store, false)
	_, _, err := sessions.RegisterLearnerSession(
		service, "existing", clientPasswordHashForTest("password"), "192.0.2.8:1234", time.Now().UTC(),
	)
	if !errors.Is(err, ErrAccountExists) {
		t.Fatalf("public registration error = %v, want %v", err, ErrAccountExists)
	}
	if exists, err := store.userAccountExists("existing"); err != nil || exists {
		t.Fatalf("existing learner login account exists=%t, error=%v", exists, err)
	}
	profile, err := service.Learner("existing")
	if err != nil {
		t.Fatal(err)
	}
	if profile.TenantID != "school-one" {
		t.Fatalf("existing learner tenant = %q, want school-one", profile.TenantID)
	}
}

func TestPublicRegistrationRollsBackLearnerWhenAccountWriteFails(t *testing.T) {
	store := newTestStore(t)
	db, err := store.database()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TRIGGER fail_public_account
		BEFORE INSERT ON user_accounts
		BEGIN
			SELECT RAISE(ABORT, 'injected public account failure');
		END`); err != nil {
		t.Fatal(err)
	}
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	_, _, err = sessions.RegisterLearnerSession(
		service, "retryable", clientPasswordHashForTest("password"), "192.0.2.8:1234", time.Now().UTC(),
	)
	if err == nil {
		t.Fatal("registration unexpectedly succeeded through failing account trigger")
	}
	if exists, err := store.learnerExists("retryable"); err != nil || exists {
		t.Fatalf("rolled-back learner exists=%t, error=%v", exists, err)
	}
	events, err := store.EventsForLearner("retryable")
	if err != nil || len(events) != 0 {
		t.Fatalf("rolled-back learner events=%+v, error=%v", events, err)
	}
	if _, err := db.Exec(`DROP TRIGGER fail_public_account`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := sessions.RegisterLearnerSession(
		service, "retryable", clientPasswordHashForTest("password"), "192.0.2.8:1234", time.Now().UTC(),
	); err != nil {
		t.Fatalf("retry registration: %v", err)
	}
}

func clientPasswordHashForTest(password string) string {
	digest := sha256.Sum256([]byte(password))
	return hex.EncodeToString(digest[:])
}
