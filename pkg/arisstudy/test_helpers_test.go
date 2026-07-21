package arisstudy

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

const authorizedTestToken = "aris-study-test-system-token-00000001"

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
		Context:  EvidenceContextScaffolded,
		Assessor: "test", AssessorConfidence: 1, PolicyVersion: evidencePolicyVersion,
		RequiredCriteria: []CapabilityCriterion{{ID: "correctness", Title: "Correctness", Description: "Demonstrates the authored capability.", MinimumScore: 0.7}},
		EvidencePolicy:   testEvidencePolicy(), Eligible: true,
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
	draftEdges := append([]CapabilityEdge(nil), course.CapabilityEdges...)
	course.Capabilities = nil
	course.CapabilityEdges = nil
	course.Activities = nil
	nodeCapability := map[ID]CapabilityRef{}
	for nodeIndex := range course.Nodes {
		node := &course.Nodes[nodeIndex]
		targets := make([]CapabilityRef, 0, len(node.KnowledgePoints))
		minutes := 2
		for knowledgePointIndex := range node.KnowledgePoints {
			knowledgePoint := &node.KnowledgePoints[knowledgePointIndex]
			if len(knowledgePoint.Problems) == 0 {
				continue
			}
			ref := CapabilityRef{CourseID: course.ID, ReleaseID: releaseID, CapabilityID: knowledgePoint.ID}
			course.Capabilities = append(course.Capabilities, Capability{
				Ref: ref, Type: CapabilityKnowledgePoint, Title: knowledgePoint.Title,
				RollupNode:     NodeRef{CourseID: course.ID, NodeID: node.ID},
				Criteria:       []CapabilityCriterion{{ID: "correctness", Title: "Correctness", Description: "Demonstrates the authored capability.", MinimumScore: 0.7}},
				EvidencePolicy: testEvidencePolicy(),
			})
			targets = append(targets, ref)
			if _, exists := nodeCapability[node.ID]; !exists {
				nodeCapability[node.ID] = ref
			}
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
	for nodeIndex := range course.Nodes {
		for knowledgePointIndex := range course.Nodes[nodeIndex].KnowledgePoints {
			knowledgePoint := &course.Nodes[nodeIndex].KnowledgePoints[knowledgePointIndex]
			for prerequisiteIndex, prerequisite := range knowledgePoint.KeyPrerequisites {
				if resolved, ok := nodeCapability[prerequisite.CapabilityID]; ok && prerequisite.ReleaseID == "" {
					knowledgePoint.KeyPrerequisites[prerequisiteIndex] = resolved
				}
			}
		}
	}
	for _, edge := range draftEdges {
		from, fromOK := nodeCapability[edge.From.CapabilityID]
		to, toOK := nodeCapability[edge.To.CapabilityID]
		if !fromOK {
			from = CapabilityRef{CourseID: edge.From.CourseID, ReleaseID: releaseID, CapabilityID: edge.From.CapabilityID}
		}
		if !toOK {
			to = CapabilityRef{CourseID: edge.To.CourseID, ReleaseID: releaseID, CapabilityID: edge.To.CapabilityID}
		}
		if edge.From.CourseID != course.ID {
			from = edge.From
		}
		if edge.To.CourseID != course.ID {
			to = edge.To
		}
		mappings := append([]CriterionMapping(nil), edge.CriterionMappings...)
		if edge.Kind == EdgeEncompassing && len(mappings) == 0 {
			mappings = []CriterionMapping{{FromCriterion: "correctness", ToCriterion: "correctness"}}
		}
		course.CapabilityEdges = append(course.CapabilityEdges, CapabilityEdge{
			From: from, To: to, Kind: edge.Kind, MinimumLevel: edge.MinimumLevel,
			Weight: edge.Weight, CriterionMappings: mappings, Metadata: edge.Metadata,
		})
	}
	return course
}

func testEvidencePolicy() CapabilityEvidencePolicy {
	return CapabilityEvidencePolicy{
		MinimumReadyObservations: 1, MinimumIndependentConfirmations: 1,
		MinimumAcquisition: 0.7, MinimumConfidence: 0.5, MinimumRetention: 0.65,
		MinimumTransfer: 0.75, MinimumFluency: 0.7,
	}
}

func testCapabilityReference(course Course, capabilityID ID) CapabilityRef {
	return CapabilityRef{CourseID: course.ID, ReleaseID: course.ReleaseID, CapabilityID: capabilityID}
}

func setTestCapabilityState(profile *LearnerProfile, course Course, capabilityID ID, at time.Time, configure func(*CapabilityState)) CapabilityRef {
	reference := testCapabilityReference(course, capabilityID)
	capability, ok := courseCapability(course, reference)
	if !ok {
		panic(fmt.Sprintf("test capability %q not found", reference.QualifiedID()))
	}
	state := newCapabilityStateFromDefinition(capability)
	state.EvidenceCount = 1
	state.EligibleEvidenceCount = 1
	state.AcquisitionEvidenceCount = 1
	state.IndependenceEvidenceCount = 1
	state.Acquisition = 1
	state.Independence = 1
	state.Confidence = 1
	state.LastObservedAt = at
	state.LastIndependentAt = at
	for _, criterion := range capability.Criteria {
		state.Criteria[string(criterion.ID)] = CriterionState{
			Criterion: string(criterion.ID), EvidenceCount: 1, EligibleEvidenceCount: 1,
			ReadyEvidenceCount: 1, IndependentEvidenceCount: 1,
			IndependentEstimate: 1, Confidence: 1, LastOutcome: EvidenceSatisfactory, LastObservedAt: at,
		}
	}
	state.ReadyToLayer = true
	if configure != nil {
		configure(&state)
	}
	if profile.CapabilityState == nil {
		profile.CapabilityState = map[string]CapabilityState{}
	}
	profile.CapabilityState[reference.QualifiedID()] = state
	return reference
}

func setTestNodeReady(profile *LearnerProfile, course Course, nodeID ID, at time.Time) {
	definition, err := lessonActivityForNode(course, nodeID)
	if err != nil {
		panic(err)
	}
	if len(definition.CapabilityTargets) == 0 {
		recordActivityAttempt(profile, definition, at, true, 0)
		return
	}
	for _, reference := range definition.CapabilityTargets {
		setTestCapabilityState(profile, course, reference.CapabilityID, at, nil)
	}
}
