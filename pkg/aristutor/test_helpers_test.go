package aristutor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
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

func appendTestCapabilityEvidence(
	t *testing.T,
	store Store,
	learnerID, courseID, releaseID, sessionID, nodeID, capabilityID ID,
	at time.Time,
) {
	t.Helper()
	observation := EvidenceObservationPayload{
		Capability: CapabilityRef{CourseID: courseID, ReleaseID: releaseID, CapabilityID: capabilityID},
		RollupNode: NodeRef{CourseID: courseID, NodeID: nodeID},
		Criterion:  "correctness", Outcome: EvidenceSatisfactory, Score: 1,
		ActivityID: ID("test:" + string(capabilityID)), ActivityVersion: string(releaseID),
		ContentVersion: string(releaseID), Independent: true, Novelty: NoveltyAcquisition, Fresh: true,
		Assessor: "test", AssessorConfidence: 1, PolicyVersion: evidencePolicyVersion, Eligible: true,
	}
	event, err := NewEvent(EventProblemAnswered, learnerID, courseID, sessionID, nodeID, ProblemAnsweredPayload{
		KnowledgePointID: capabilityID, ProblemID: observation.ActivityID,
		Satisfactory: true, Evidence: []EvidenceObservationPayload{observation},
	})
	if err != nil {
		t.Fatal(err)
	}
	event.At = at
	if err := store.AppendEvent(event); err != nil {
		t.Fatal(err)
	}
}

func newTestStore(t *testing.T) Store {
	t.Helper()
	dataRoot := t.TempDir()
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "tmaw-test-fixture.json"), MathAcademyWayCourse())
	return NewStoreWithCourseRoot(dataRoot, courseRoot)
}

func writeTestCourse(t *testing.T, path string, course Course, releaseIDs ...ID) {
	t.Helper()
	releaseID := ID(string(course.ID) + "@test")
	if len(releaseIDs) > 1 {
		t.Fatalf("writeTestCourse accepts at most one release id, got %d", len(releaseIDs))
	}
	if len(releaseIDs) == 1 {
		releaseID = releaseIDs[0]
	}
	course = finalizeTestCourse(course, releaseID)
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

func finalizeTestCourse(course Course, releaseID ID) Course {
	course.SchemaVersion = CourseSchemaVersion
	course.ReleaseID = releaseID
	course.Capabilities = nil
	course.Activities = nil
	for _, node := range course.Nodes {
		targets := make([]CapabilityRef, 0, len(node.KnowledgePoints))
		minutes := 2
		for _, knowledgePoint := range node.KnowledgePoints {
			ref := CapabilityRef{CourseID: course.ID, ReleaseID: releaseID, CapabilityID: knowledgePoint.ID}
			course.Capabilities = append(course.Capabilities, Capability{
				Ref: ref, Type: CapabilityKnowledgePoint, Title: knowledgePoint.Title,
				RollupNode: NodeRef{CourseID: course.ID, NodeID: node.ID},
			})
			targets = append(targets, ref)
			minutes += 2 + len(knowledgePoint.Problems)*2
		}
		course.Activities = append(course.Activities, ActivityDefinition{
			ID: lessonActivityID(course.ID, node.ID), Version: string(releaseID),
			Kind: ActivityLesson, Title: node.Title, Instructions: node.Summary,
			CourseID: course.ID, ReleaseID: releaseID, NodeID: node.ID,
			CapabilityTargets: targets,
			Stages: []ActivityStage{{
				ID: "practice", Kind: StageAttempt, Title: node.Title,
				EstimatedMinutes: minutes, Novelty: NoveltyAcquisition, Required: true,
			}},
			Support: SupportPolicy{
				MaxAssistanceLevel: 3, AllowedKinds: []string{"hint", "explanation", "example"},
			},
			EstimatedMinutes: minutes,
		})
	}
	return course
}
