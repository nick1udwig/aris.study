package arisstudy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
		if !isMutation(request.Method) {
			next.ServeHTTP(writer, request)
			return
		}
		api.serveIdempotently(next, writer, request, principal)
	})
}

func isPublicRequest(request *http.Request) bool {
	switch request.URL.Path {
	case "/auth/login", "/auth/logout", "/auth/session":
		return true
	}
	if request.Method == http.MethodGet || request.Method == http.MethodHead {
		switch {
		case request.URL.Path == "/healthz", request.URL.Path == "/runtime-config", request.URL.Path == "/catalog":
			return true
		case request.URL.Path == "/courses", strings.HasPrefix(request.URL.Path, "/courses/"):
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
		"/healthz", "/runtime-config", "/auth/", "/catalog", "/courses", "/learners/",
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
	if path == "/admin/learners" {
		return false
	}
	if strings.HasPrefix(path, "/debug/") {
		return principal.Role == RoleContentAdmin || (api.service.DebugUI && principal.Role == RoleLearner)
	}
	if strings.Contains(path, "/debug-") {
		if principal.Role == RoleContentAdmin {
			return true
		}
		if !api.service.DebugUI || principal.Role != RoleLearner || !isLearnerDebugRoute(path) {
			return false
		}
		// Continue through the ordinary learner-route checks below. Debug mode
		// enables the tool; it does not relax learner identity or tenant scope.
	}
	if strings.HasPrefix(path, "/admin/") || path == "/admin" ||
		strings.HasPrefix(path, "/analytics/") || path == "/events" ||
		strings.HasPrefix(path, "/content-reports/") || strings.HasPrefix(path, "/remediations/") {
		return principal.Role == RoleContentAdmin
	}
	if request.Method == http.MethodGet && (path == "/works" || strings.HasPrefix(path, "/works/") ||
		path == "/activities" || path == "/reading-guides") {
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
		if len(parts) == 1 && request.Method == http.MethodPost {
			return true
		}
		return api.principalTenantOwnsLearner(principal, learnerID)
	}
	if principal.Role == RoleEducator {
		return request.Method == http.MethodGet && api.principalTenantOwnsLearner(principal, learnerID)
	}
	return false
}

// Requests without Origin are non-browser clients. Browsers that do provide
// Origin must match the request host, which complements SameSite cookies and
// blocks same-site cross-origin mutation attempts from sibling hosts.
func requestOriginAllowed(request *http.Request) bool {
	origin := strings.TrimSpace(request.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil {
		return false
	}
	return strings.EqualFold(parsed.Host, request.Host)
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

func (api httpAPI) serveIdempotently(next http.Handler, writer http.ResponseWriter, request *http.Request, principal Principal) {
	key := strings.TrimSpace(request.Header.Get("Idempotency-Key"))
	if key == "" {
		writeAuthError(writer, http.StatusPreconditionRequired, errors.New("Idempotency-Key is required for mutations"))
		return
	}
	body, err := io.ReadAll(io.LimitReader(request.Body, 8<<20))
	if err != nil {
		writeAuthError(writer, http.StatusBadRequest, fmt.Errorf("read idempotent request: %w", err))
		return
	}
	request.Body = io.NopCloser(bytes.NewReader(body))
	digest := sha256.Sum256(append([]byte(request.Method+"\n"+request.URL.RequestURI()+"\n"), body...))
	requestHash := hex.EncodeToString(digest[:])
	scope := string(principal.ID) + "|" + request.Method + "|" + request.URL.Path
	stored, claimed, err := api.service.Store.ClaimIdempotency(scope, key, requestHash, api.service.now())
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
	next.ServeHTTP(capture, request)
	if capture.status >= http.StatusInternalServerError {
		_ = api.service.Store.ReleaseIdempotency(scope, key, requestHash)
	} else {
		result := IdempotencyResult{
			StatusCode: capture.status,
			Header:     cloneHeader(capture.header),
			Body:       append([]byte(nil), capture.body.Bytes()...),
			Completed:  true,
		}
		if err := api.service.Store.CompleteIdempotency(scope, key, requestHash, result, api.service.now()); err != nil {
			_ = api.service.Store.ReleaseIdempotency(scope, key, requestHash)
			api.service.Logger.Errorf("persist idempotent response scope=%s key=%s error=%v", scope, key, err)
			writeAuthError(writer, http.StatusInternalServerError, errors.New("could not persist idempotent response"))
			return
		}
	}
	copyReplayHeaders(writer.Header(), capture.header)
	writer.WriteHeader(capture.status)
	_, _ = writer.Write(capture.body.Bytes())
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
	writeJSON(writer, status, map[string]string{"error": err.Error()})
}
