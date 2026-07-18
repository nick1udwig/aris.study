package aristutor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

const authorizedTestToken = "aristutor-test-system-token"

var authorizedTestRequestSequence atomic.Uint64

func newAuthorizedTestHandler(t *testing.T, service Service) http.Handler {
	t.Helper()
	authenticator, err := NewStaticTokenAuthenticator([]StaticTokenEntry{{
		Token: authorizedTestToken,
		Principal: Principal{
			ID: "test-system", Role: RoleSystemAdmin, TenantID: "test",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	service.Authenticator = authenticator
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		request.Header.Set("Authorization", "Bearer "+authorizedTestToken)
		if isMutation(request.Method) && request.Header.Get("Idempotency-Key") == "" {
			request.Header.Set("Idempotency-Key", fmt.Sprintf("test-%d", authorizedTestRequestSequence.Add(1)))
		}
		NewHTTPHandler(service).ServeHTTP(writer, request)
	})
}

func newTestStore(t *testing.T) Store {
	t.Helper()
	dataRoot := t.TempDir()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw-test-fixture.json"), MathAcademyWayCourse())
	return NewStoreWithCourseRoot(dataRoot, courseRoot)
}

func writeTestCourse(t *testing.T, path string, course Course) {
	t.Helper()
	data, err := json.MarshalIndent(course, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
