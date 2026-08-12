package arisstudy

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type principalContextKey struct{}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok
}

func (api httpAPI) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if isPublicRequest(request) {
			next.ServeHTTP(writer, request)
			return
		}
		writer.Header().Set("Cache-Control", "no-store")
		if !requestFetchMetadataAllowed(request) {
			writeAuthError(writer, http.StatusForbidden, errors.New("browser request site is not allowed"))
			return
		}
		if isMutation(request.Method) && !requestOriginAllowed(request) {
			writeAuthError(writer, http.StatusForbidden, errors.New("request origin is not allowed"))
			return
		}
		if api.service.Authenticator == nil {
			writeAuthError(writer, http.StatusUnauthorized, ErrUnauthenticated)
			return
		}
		principal, err := api.service.Authenticator.Authenticate(request)
		if err != nil {
			writeAuthError(writer, http.StatusUnauthorized, ErrUnauthenticated)
			return
		}
		if err := principal.Validate(); err != nil {
			writeAuthError(writer, http.StatusUnauthorized, ErrUnauthenticated)
			return
		}
		if !api.authorized(principal, request) {
			writeAuthError(writer, http.StatusForbidden, errors.New("principal is not authorized for this resource"))
			return
		}
		request = request.WithContext(context.WithValue(request.Context(), principalContextKey{}, principal))
		if principal.Role == RoleLearner && !isBillingSelfServiceRequest(request.URL.Path) {
			billing, billingErr := api.billingForLearner(principal.LearnerID)
			if billingErr != nil {
				api.service.Logger.Errorf("enforce subscription access learner=%s error=%v", principal.LearnerID, billingErr)
				writeAuthError(writer, http.StatusInternalServerError, errors.New("could not verify subscription access"))
				return
			}
			if !billing.AccessGranted {
				writeAuthError(writer, http.StatusPaymentRequired, ErrSubscriptionRequired)
				return
			}
		}
		if !isMutation(request.Method) {
			next.ServeHTTP(writer, request)
			return
		}
		api.serveIdempotently(writer, request, principal)
	})
}

func isPublicRequest(request *http.Request) bool {
	switch request.URL.Path {
	case "/auth/login", "/auth/register", "/auth/logout", "/auth/session", "/billing/webhook":
		return true
	}
	if request.Method == http.MethodGet || request.Method == http.MethodHead {
		switch {
		case request.URL.Path == "/healthz", request.URL.Path == "/runtime-config":
			return true
		case request.URL.Path == "/", strings.HasPrefix(request.URL.Path, "/vendor/"):
			return true
		case !isAPIRoute(request.URL.Path):
			return true
		}
	}
	return false
}

func isAPIRoute(path string) bool {
	for _, prefix := range []string{
		"/healthz", "/runtime-config", "/auth/", "/billing/", "/catalog", "/courses", "/learners/",
		"/events", "/analytics/", "/content-reports/", "/debug/", "/admin/",
		"/remediations/",
		"/activity-attempts", "/works", "/source-packets", "/activities", "/reading-guides", "/artifacts", "/dialogues", "/assessments",
	} {
		if path == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func (api httpAPI) authorized(principal Principal, request *http.Request) bool {
	path := request.URL.Path
	if principal.Role == RoleSystemAdmin {
		return true
	}
	if path == "/events" || path == "/admin/learners" || strings.HasPrefix(path, "/admin/learners/") {
		return false
	}
	if isBillingSelfServiceRequest(path) {
		return principal.Role == RoleLearner
	}
	if strings.HasPrefix(path, "/debug/") {
		return principal.Role == RoleContentAdmin || (api.service.DebugUI && principal.Role == RoleLearner)
	}
	if isLearnerDebugRoute(path) {
		if !api.service.DebugUI {
			return false
		}
		if principal.Role == RoleContentAdmin {
			parts := splitPath(strings.TrimPrefix(path, "/learners/"))
			return len(parts) > 0 && api.principalTenantOwnsLearner(principal, ID(parts[0]))
		}
		if principal.Role != RoleLearner {
			return false
		}
		// Continue through the ordinary learner-route checks below. Debug mode
		// enables the tool; it does not relax learner identity or tenant scope.
	}
	if strings.HasPrefix(path, "/admin/") || path == "/admin" ||
		strings.HasPrefix(path, "/content-reports/") || strings.HasPrefix(path, "/remediations/") {
		return principal.Role == RoleContentAdmin
	}
	if path == "/analytics/signals" {
		return false
	}
	if strings.HasPrefix(path, "/analytics/") {
		return principal.Role == RoleContentAdmin
	}
	if request.Method == http.MethodGet && isRawEditionSegmentsRoute(path) {
		return principal.Role == RoleEducator || principal.Role == RoleContentAdmin
	}
	if request.Method == http.MethodGet && (path == "/works" || strings.HasPrefix(path, "/works/") ||
		path == "/activities" || path == "/reading-guides") {
		return principal.Role == RoleLearner || principal.Role == RoleEducator || principal.Role == RoleContentAdmin
	}
	if request.Method == http.MethodGet && (path == "/catalog" || path == "/courses" || strings.HasPrefix(path, "/courses/")) {
		return principal.Role == RoleLearner || principal.Role == RoleEducator || principal.Role == RoleContentAdmin
	}
	if request.Method == http.MethodGet && strings.HasPrefix(path, "/source-packets/") {
		return principal.Role == RoleEducator || principal.Role == RoleContentAdmin
	}
	if path == "/courses" && request.Method == http.MethodPost {
		return principal.Role == RoleContentAdmin
	}
	if !strings.HasPrefix(path, "/learners/") {
		return false
	}
	parts := splitPath(strings.TrimPrefix(path, "/learners/"))
	if len(parts) == 0 {
		return false
	}
	learnerID := ID(parts[0])
	if len(parts) == 2 && parts[1] == "events" {
		return principal.Role == RoleEducator && request.Method == http.MethodGet && api.principalTenantOwnsLearner(principal, learnerID)
	}
	if principal.Role == RoleLearner {
		if principal.LearnerID != learnerID {
			return false
		}
		return api.principalTenantOwnsLearner(principal, learnerID)
	}
	if principal.Role == RoleEducator {
		return request.Method == http.MethodGet && api.principalTenantOwnsLearner(principal, learnerID)
	}
	return false
}

func isBillingSelfServiceRequest(path string) bool {
	switch path {
	case "/billing/status", "/billing/checkout", "/billing/portal":
		return true
	default:
		return false
	}
}

func isRawEditionSegmentsRoute(path string) bool {
	if !strings.HasPrefix(path, "/works/") {
		return false
	}
	parts := splitPath(strings.TrimPrefix(path, "/works/"))
	return len(parts) == 4 && parts[1] == "editions" && parts[3] == "segments"
}

// Browser mutations must prove a same-origin source. Bearer-token CLI clients
// omit browser provenance headers and cookies, so they remain usable without
// inventing an Origin header.
func requestOriginAllowed(request *http.Request) bool {
	if !requestFetchMetadataAllowed(request) {
		return false
	}
	requireHTTPS := request.TLS != nil || requestHasCookieNamed(request, SecureSessionCookieName)
	origins := request.Header.Values("Origin")
	if len(origins) > 0 {
		return len(origins) == 1 && requestSourceHostAllowed(origins[0], request.Host, true, requireHTTPS)
	}
	referers := request.Header.Values("Referer")
	if len(referers) > 0 {
		return len(referers) == 1 && requestSourceHostAllowed(referers[0], request.Host, false, requireHTTPS)
	}
	return !requestHasSessionCookie(request)
}

// Login requires explicit browser provenance because accepting a headerless
// browser POST would allow login CSRF. Unlike authenticated mutations, there
// is no bearer-token CLI fallback on this public endpoint.
func requestLoginOriginAllowed(request *http.Request, requireHTTPS bool) bool {
	if !requestFetchMetadataAllowed(request) {
		return false
	}
	origins := request.Header.Values("Origin")
	if len(origins) > 0 {
		return len(origins) == 1 && requestSourceHostAllowed(origins[0], request.Host, true, requireHTTPS)
	}
	referers := request.Header.Values("Referer")
	if len(referers) > 0 {
		return len(referers) == 1 && requestSourceHostAllowed(referers[0], request.Host, false, requireHTTPS)
	}
	return false
}

func requestFetchMetadataAllowed(request *http.Request) bool {
	values := request.Header.Values("Sec-Fetch-Site")
	if len(values) == 0 {
		return true
	}
	if len(values) != 1 {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(values[0])) {
	case "same-origin", "none":
		return true
	default:
		return false
	}
}

func requestSourceHostAllowed(raw, targetHost string, originOnly, requireHTTPS bool) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		parsed.User != nil || parsed.Opaque != "" || parsed.Fragment != "" {
		return false
	}
	if requireHTTPS && parsed.Scheme != "https" {
		return false
	}
	if originOnly && (parsed.Path != "" || parsed.RawPath != "" || parsed.RawQuery != "" || parsed.ForceQuery) {
		return false
	}
	return strings.EqualFold(parsed.Host, strings.TrimSpace(targetHost))
}

func requestHasSessionCookie(request *http.Request) bool {
	return requestHasCookieNamed(request, SessionCookieName) || requestHasCookieNamed(request, SecureSessionCookieName)
}

func requestHasCookieNamed(request *http.Request, name string) bool {
	for _, cookie := range request.Cookies() {
		if cookie.Name == name {
			return true
		}
	}
	return false
}

func isLearnerDebugRoute(path string) bool {
	if !strings.HasPrefix(path, "/learners/") {
		return false
	}
	parts := splitPath(strings.TrimPrefix(path, "/learners/"))
	if len(parts) != 4 || parts[1] != "courses" {
		return false
	}
	return parts[3] == "debug-skip-problem" || parts[3] == "debug-review"
}

func (api httpAPI) principalTenantOwnsLearner(principal Principal, learnerID ID) bool {
	profile, err := api.service.Learner(learnerID)
	if err != nil {
		return false
	}
	return profile.TenantID == principal.TenantID
}

func isMutation(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

const maximumIdempotentRequestBody = 8 << 20

func (api httpAPI) serveIdempotently(writer http.ResponseWriter, request *http.Request, principal Principal) {
	keys := request.Header.Values("Idempotency-Key")
	if len(keys) != 1 || strings.TrimSpace(keys[0]) == "" {
		writeAuthError(writer, http.StatusPreconditionRequired, errors.New("Idempotency-Key is required for mutations"))
		return
	}
	key := strings.TrimSpace(keys[0])
	if len(key) > 200 {
		writeAuthError(writer, http.StatusBadRequest, errors.New("Idempotency-Key must be at most 200 characters"))
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, maximumIdempotentRequestBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeAuthError(writer, http.StatusRequestEntityTooLarge, errors.New("request body exceeds 8388608 bytes"))
			return
		}
		writeAuthError(writer, http.StatusBadRequest, fmt.Errorf("read idempotent request: %w", err))
		return
	}
	request.Body = io.NopCloser(bytes.NewReader(body))
	digest := sha256.Sum256(append([]byte(request.Method+"\n"+request.URL.RequestURI()+"\n"), body...))
	requestHash := hex.EncodeToString(digest[:])
	identity, _ := json.Marshal(principal)
	identityDigest := sha256.Sum256(identity)
	scope := hex.EncodeToString(identityDigest[:]) + "|" + request.Method + "|" + request.URL.Path
	claimToken, err := newIdempotencyClaimToken()
	if err != nil {
		writeAuthError(writer, http.StatusInternalServerError, err)
		return
	}
	stored, claimed, err := api.service.Store.ClaimIdempotency(scope, key, requestHash, claimToken, api.service.now())
	if err != nil {
		status := http.StatusConflict
		if !errors.Is(err, ErrIdempotencyConflict) && !errors.Is(err, ErrIdempotencyPending) {
			status = http.StatusInternalServerError
		}
		writeAuthError(writer, status, err)
		return
	}
	if !claimed {
		copyReplayHeaders(writer.Header(), stored.Header)
		writer.Header().Set("Idempotent-Replayed", "true")
		writer.WriteHeader(stored.StatusCode)
		_, _ = writer.Write(stored.Body)
		return
	}

	capture := &idempotencyResponseWriter{header: make(http.Header), status: http.StatusOK}
	if api.routeFactory == nil {
		writeAuthError(writer, http.StatusInternalServerError, errors.New("idempotent route factory is unavailable"))
		return
	}
	operation := IdempotencyOperation{
		ID: idempotencyOperationID(scope, key), Scope: scope, Key: key,
		RequestHash: requestHash, ClaimToken: claimToken,
	}
	operationService := api.service
	operationService.Store = idempotencyEventRepository{Repository: api.service.Store, operation: operation}
	api.routeFactory(operationService).ServeHTTP(capture, request)
	if capture.status >= http.StatusInternalServerError {
		_ = api.service.Store.SealIdempotency(scope, key, requestHash, claimToken, api.service.now())
	} else {
		result := IdempotencyResult{
			StatusCode: capture.status,
			Header:     cloneHeader(capture.header),
			Body:       append([]byte(nil), capture.body.Bytes()...),
			Completed:  true,
		}
		if err := api.service.Store.CompleteIdempotency(scope, key, requestHash, claimToken, result, api.service.now()); err != nil {
			_ = api.service.Store.SealIdempotency(scope, key, requestHash, claimToken, api.service.now())
			api.service.Logger.Errorf("persist idempotent response scope=%s key=%s error=%v", scope, key, err)
			writeAuthError(writer, http.StatusInternalServerError, errors.New("could not persist idempotent response"))
			return
		}
	}
	copyReplayHeaders(writer.Header(), capture.header)
	writer.WriteHeader(capture.status)
	_, _ = writer.Write(capture.body.Bytes())
}

type idempotencyEventRepository struct {
	Repository
	operation IdempotencyOperation
}

func (repository idempotencyEventRepository) AppendEvent(event Event) error {
	return repository.Repository.AppendEventForIdempotency(event, repository.operation)
}

func (repository idempotencyEventRepository) AppendEventIfPlanningVersion(event Event, expected int64) (bool, error) {
	return repository.Repository.AppendEventIfPlanningVersionForIdempotency(event, expected, repository.operation)
}

func (repository idempotencyEventRepository) AppendEventIfAggregateVersion(event Event, expected int64) (bool, error) {
	return repository.Repository.AppendEventIfAggregateVersionForIdempotency(event, expected, repository.operation)
}

func serviceWithoutIdempotencyOperation(service Service) Service {
	if repository, ok := service.Store.(idempotencyEventRepository); ok {
		service.Store = repository.Repository
	}
	return service
}

func newIdempotencyClaimToken() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("generate idempotency claim token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func (api httpAPI) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("X-Frame-Options", "SAMEORIGIN")
		writer.Header().Set("Content-Security-Policy", "frame-ancestors 'self'; base-uri 'none'; object-src 'none'")
		writer.Header().Set("Referrer-Policy", "same-origin")
		writer.Header().Set("Permissions-Policy", "camera=(), geolocation=(), microphone=()")
		writer.Header().Add("Vary", "Origin")
		writer.Header().Add("Vary", "Sec-Fetch-Site")
		if api.service.Sessions != nil && api.service.Sessions.secureCookies {
			writer.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(writer, request)
	})
}

type idempotencyResponseWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
	wrote  bool
}

func (writer *idempotencyResponseWriter) Header() http.Header {
	return writer.header
}

func (writer *idempotencyResponseWriter) WriteHeader(status int) {
	if writer.wrote {
		return
	}
	writer.status = status
	writer.wrote = true
}

func (writer *idempotencyResponseWriter) Write(data []byte) (int, error) {
	if !writer.wrote {
		writer.WriteHeader(http.StatusOK)
	}
	return writer.body.Write(data)
}

func cloneHeader(header http.Header) map[string][]string {
	clone := make(map[string][]string, len(header))
	for name, values := range header {
		clone[name] = append([]string(nil), values...)
	}
	return clone
}

func writeAuthError(writer http.ResponseWriter, status int, err error) {
	writeJSONError(writer, status, err)
}
