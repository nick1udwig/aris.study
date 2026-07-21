package arisstudy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGenericActivitySourceArtifactDialogueAndAssessmentLifecycle(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}

	publication, err := service.PublishWork(testWorkPublication())
	if err != nil {
		t.Fatalf("PublishWork() error = %v", err)
	}
	if publication.Edition.ContentHash == "" || publication.Segments[0].ContentHash == "" {
		t.Fatalf("publication hashes were not frozen: %+v", publication)
	}
	if _, err := service.PublishWork(testWorkPublication()); err == nil {
		t.Fatal("republishing immutable work unexpectedly succeeded")
	}
	packet, err := service.PublishSourcePacket(SourcePacket{
		ID: "packet-short", EditionID: "edition-1", Title: "A short passage", Version: "v1",
		CitationStyle: "stable locator", AllowedSegmentIDs: []ID{"segment-1"},
		WithheldSegmentIDs: []ID{"segment-2"},
	})
	if err != nil {
		t.Fatalf("PublishSourcePacket() error = %v", err)
	}
	view, err := service.LearnerSourcePacket(packet.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Segments) != 1 || view.Segments[0].ID != "segment-1" || view.WithheldCount != 1 {
		t.Fatalf("learner packet leaked or omitted source boundaries: %+v", view)
	}
	viewJSON, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	encoded := string(viewJSON)
	if strings.Contains(encoded, "withheld text") || strings.Contains(encoded, "segment-2") {
		t.Fatalf("learner packet leaked withheld material: %s", encoded)
	}

	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "source-analysis", Version: "v1", Kind: ActivitySourceResponse,
		Title: "Analyze the passage", CourseID: "tmaw", ReleaseID: reference.ReleaseID,
		NodeID: "active-learning", CapabilityTargets: []CapabilityRef{reference},
		SourcePacketID: packet.ID, EstimatedMinutes: 12,
		Stages: []ActivityStage{{
			ID: "initial", Kind: StageAttempt, Title: "Initial response", EstimatedMinutes: 12,
			RequiresArtifact: true, Independent: true, Novelty: NoveltyAcquisition,
			EvidenceContext: EvidenceContextAuthentic, Required: true,
		}},
		Support: SupportPolicy{MaxAssistanceLevel: 2},
		Rubric: &StructuredRubric{
			ID: "analysis-rubric", Version: "v1", Title: "Passage analysis",
			Criteria: []RubricCriterion{{
				ID: "analysis", Title: "Analysis", Description: "Makes a warranted textual claim",
				Weight: 1, Capability: reference, CapabilityCriterionID: "correctness",
				Levels: []RubricLevel{{Score: 0, Label: "unsupported", Description: "No textual warrant"},
					{Score: 1, Label: "warranted", Description: "Claim is supported by the passage"}},
			}},
		},
	})
	if err != nil {
		t.Fatalf("PublishActivityDefinition() error = %v", err)
	}
	if learnerFacingActivity(definition).Rubric != nil {
		t.Fatal("hidden rubric was returned to the learner")
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: definition.ID, ActivityVersion: definition.Version})
	if err != nil {
		t.Fatalf("StartActivityAttempt() error = %v", err)
	}
	citation := Citation{EditionID: "edition-1", SegmentID: "segment-1", Locator: "§1"}
	artifact, err := service.CreateArtifact("learner", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "essay", Title: "Initial analysis", StageID: "initial",
		Body: "The passage turns observation into a testable claim.", Citations: []Citation{citation},
	})
	if err != nil {
		t.Fatalf("CreateArtifact() error = %v", err)
	}
	if _, err := service.CreateArtifact("learner", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "essay", Title: "Leak", Body: "Uses hidden text.",
		Citations: []Citation{{EditionID: "edition-1", SegmentID: "segment-2", Locator: "§2"}},
	}); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("withheld citation error = %v", err)
	}
	revised, err := service.ReviseArtifact("learner", artifact.Artifact.ID, ReviseArtifactRequest{
		ParentRevisionID: artifact.Artifact.CurrentRevisionID, StageID: "initial",
		Body: "The passage turns close observation into a falsifiable claim.", Citations: []Citation{citation},
	})
	if err != nil {
		t.Fatalf("ReviseArtifact() error = %v", err)
	}
	if len(revised.Revisions) != 2 || revised.Revisions[1].ParentRevisionID != revised.Revisions[0].ID ||
		revised.Revisions[0].Body == revised.Revisions[1].Body {
		t.Fatalf("artifact lineage = %+v", revised)
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
		StageID: "initial", ArtifactRevisionID: revised.Artifact.CurrentRevisionID,
	})
	if err != nil || attempt.CurrentStageIndex != 1 {
		t.Fatalf("SubmitActivityStage() = %+v, %v", attempt, err)
	}
	invalidCompletion, err := NewEvent(EventActivityAttemptCompleted, "learner", attempt.CourseID,
		attempt.SessionID, attempt.Definition.NodeID, ActivityAttemptCompletedPayload{
			AttemptID: attempt.ID,
			AssessmentJobs: []AssessmentJob{{
				ID: "invalid-final-assessment", LearnerID: "learner", AttemptID: "another-attempt",
				ArtifactRevisionID: revised.Artifact.CurrentRevisionID, StageID: "initial",
				Kind: assessmentKindFormative, Rubric: *attempt.Definition.Rubric,
				Status: AssessmentQueued, CreatedAt: now,
			}},
		})
	if err != nil {
		t.Fatal(err)
	}
	invalidCompletion.At = now
	if err := store.AppendEvent(invalidCompletion); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("invalid atomic completion error = %v", err)
	}
	stillActive, err := store.ActivityAttempt(attempt.ID)
	if err != nil || stillActive.Status != AttemptActive {
		t.Fatalf("failed finalization changed attempt = %+v, %v", stillActive, err)
	}
	attempt, err = service.CompleteActivityAttempt("learner", attempt.ID)
	if err != nil || attempt.Status != AttemptCompleted {
		t.Fatalf("CompleteActivityAttempt() = %+v, %v", attempt, err)
	}
	retried, err := service.CompleteActivityAttempt("learner", attempt.ID)
	if err != nil || retried.Status != AttemptCompleted || retried.ID != attempt.ID {
		t.Fatalf("idempotent CompleteActivityAttempt() = %+v, %v", retried, err)
	}

	dialogue, err := service.StartDialogue("learner", StartDialogueRequest{AttemptID: attempt.ID, Mode: "socratic"})
	if err != nil {
		t.Fatal(err)
	}
	dialogue, err = service.AddDialogueTurn("learner", dialogue.ID, AddDialogueTurnRequest{
		Role: DialogueLearner, Content: "What makes this claim falsifiable?", Citations: []Citation{citation},
	})
	if err != nil || len(dialogue.Turns) != 1 {
		t.Fatalf("AddDialogueTurn() = %+v, %v", dialogue, err)
	}

	job, err := service.QueueAssessment("learner", QueueAssessmentRequest{
		AttemptID: attempt.ID, ArtifactRevisionID: revised.Artifact.CurrentRevisionID, Kind: "blind",
	})
	if err != nil || job.Status != AssessmentQueued {
		t.Fatalf("QueueAssessment() = %+v, %v", job, err)
	}
	claimed, ok, err := store.ClaimNextAssessmentJob("worker-1", now.Add(time.Minute))
	if err != nil || !ok || claimed.ID != job.ID || claimed.Status != AssessmentRunning {
		t.Fatalf("ClaimNextAssessmentJob() = %+v, %t, %v", claimed, ok, err)
	}
	if _, ok, err := store.ClaimNextAssessmentJob("worker-2", now.Add(time.Minute)); err != nil || ok {
		t.Fatalf("second claim = %t, %v, want no job", ok, err)
	}
	completed, err := service.CompleteAssessment(job.ID, AssessmentResult{
		OverallScore: 1, Confidence: .94, Summary: "The claim is warranted.",
		Criteria: []CriterionAssessment{{CriterionID: "analysis", Outcome: EvidenceSatisfactory,
			Score: 1, Confidence: .94, Feedback: "Specific and supported.", Evidence: []Citation{citation}}},
		Assessor: "test-blind-assessor", PolicyVersion: "assessment-v1",
	})
	if err != nil || completed.Status != AssessmentCompleted {
		t.Fatalf("CompleteAssessment() = %+v, %v", completed, err)
	}
	observations, err := service.Evidence("learner", EvidenceFilter{ActivityID: definition.ID})
	if err != nil || len(observations) != 1 || observations[0].ActivityVersion != stageEvidenceActivityVersion(definition.Version, "initial") {
		t.Fatalf("activity evidence = %+v, %v", observations, err)
	}
}

func TestLessonWorkUsesAuthoredActivityWithoutChangingScreens(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", MaxItems: 1}); err != nil {
		t.Fatal(err)
	}
	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if len(work.Activities) != 1 || work.Activities[0].Kind != ActivityLesson ||
		work.Activities[0].NodeID != work.Node.ID || work.Activities[0].Version != "tmaw@test" {
		t.Fatalf("authored lesson activity = %+v", work.Activities)
	}
	if len(work.Node.KnowledgePoints) == 0 || len(work.Node.KnowledgePoints[0].Problems) == 0 {
		t.Fatalf("lesson work screens changed: %+v", work.Node)
	}
}

func TestActivitySourcePacketIsEnforcedClosedBookAtTheServiceBoundary(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.PublishWork(testWorkPublication()); err != nil {
		t.Fatal(err)
	}
	packet, err := service.PublishSourcePacket(SourcePacket{
		ID: "closed-packet", EditionID: "edition-1", Title: "Closed packet", Version: "v1",
		ClosedBook: true, AllowedSegmentIDs: []ID{"segment-1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "closed-activity", Version: "v1", Kind: ActivitySourceResponse, Title: "Closed response",
		SourcePacketID: packet.ID, EstimatedMinutes: 10, Support: SupportPolicy{MaxAssistanceLevel: 1},
		Stages: []ActivityStage{
			{ID: "read", Kind: StageOrient, Title: "Read", Required: true},
			{ID: "recall", Kind: StageTransfer, Title: "Recall", Independent: true, ClosedBook: true, Required: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{ActivityID: definition.ID, ActivityVersion: definition.Version})
	if err != nil {
		t.Fatal(err)
	}
	access, err := service.ActivitySourcePacket("learner", attempt.ID)
	if err != nil || !access.Available || access.Packet == nil || len(access.Packet.Segments) != 1 {
		t.Fatalf("source access before independent stage = %+v, %v", access, err)
	}
	attempt, err = service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{StageID: "read", Response: "I read the packet."})
	if err != nil {
		t.Fatal(err)
	}
	access, err = service.ActivitySourcePacket("learner", attempt.ID)
	if err != nil || access.Available || access.Packet != nil || !strings.Contains(access.ClosedReason, "closed") {
		t.Fatalf("source access during independent stage = %+v, %v", access, err)
	}
	_, err = service.CreateArtifact("learner", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "response", Title: "Improper citation", Body: "Recall.",
		Citations: []Citation{{EditionID: "edition-1", SegmentID: "segment-1", Locator: "§1"}},
	})
	if err == nil || !strings.Contains(err.Error(), "closed-book") {
		t.Fatalf("closed-book citation error = %v", err)
	}
}

func TestConcurrentStageSubmissionsCommitExactlyOneTransition(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "concurrent-stage", Version: "v1", Kind: ActivityDialogue, Title: "Concurrent stage",
		EstimatedMinutes: 5, Support: SupportPolicy{MaxAssistanceLevel: 5},
		Stages: []ActivityStage{{ID: "work", Kind: StageAttempt, Title: "Work", Required: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{
		ActivityID: definition.ID, ActivityVersion: definition.Version,
	})
	if err != nil {
		t.Fatal(err)
	}
	ready := make(chan struct{}, 2)
	release := make(chan struct{})
	service.Store = &workspaceAppendBarrierRepository{
		Repository: store, EventType: EventActivityStageSubmitted, Ready: ready, Release: release,
	}
	errorsBySubmission := make(chan error, 2)
	for _, cost := range []int{2, 3} {
		go func(cost int) {
			_, err := service.SubmitActivityStage("learner", attempt.ID, SubmitActivityStageRequest{
				StageID: "work", Response: "concurrent response", AssistanceCost: cost,
			})
			errorsBySubmission <- err
		}(cost)
	}
	<-ready
	<-ready
	close(release)
	assertOneWorkspaceCommit(t, errorsBySubmission)

	stored, err := store.ActivityAttempt(attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	submissions, err := store.StageSubmissions(attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.CurrentStageIndex != 1 || len(submissions) != 1 || stored.AssistanceCost != submissions[0].AssistanceCost {
		t.Fatalf("concurrent stage projection = attempt %+v submissions %+v", stored, submissions)
	}
	stageEvents := 0
	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if event.Type == EventActivityStageSubmitted {
			stageEvents++
		}
	}
	if stageEvents != 1 {
		t.Fatalf("committed stage events = %d, want 1", stageEvents)
	}
}

func TestConcurrentArtifactRevisionsCannotForkCurrentLineage(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	definition, err := service.PublishActivityDefinition(ActivityDefinition{
		ID: "concurrent-revision", Version: "v1", Kind: ActivitySourceResponse, Title: "Concurrent revision",
		EstimatedMinutes: 5, Support: SupportPolicy{MaxAssistanceLevel: 1},
		Stages: []ActivityStage{{ID: "work", Kind: StageAttempt, Title: "Work", RequiresArtifact: true, Required: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.StartActivityAttempt("learner", StartActivityAttemptRequest{
		ActivityID: definition.ID, ActivityVersion: definition.Version,
	})
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := service.CreateArtifact("learner", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "response", Title: "Response", StageID: "work", Body: "initial",
	})
	if err != nil {
		t.Fatal(err)
	}
	parentID := artifact.Artifact.CurrentRevisionID
	ready := make(chan struct{}, 2)
	release := make(chan struct{})
	service.Store = &workspaceAppendBarrierRepository{
		Repository: store, EventType: EventArtifactRevisionCreated, Ready: ready, Release: release,
	}
	errorsByRevision := make(chan error, 2)
	for _, body := range []string{"revision from tab A", "revision from tab B"} {
		go func(body string) {
			_, err := service.ReviseArtifact("learner", artifact.Artifact.ID, ReviseArtifactRequest{
				ParentRevisionID: parentID, StageID: "work", Body: body,
			})
			errorsByRevision <- err
		}(body)
	}
	<-ready
	<-ready
	close(release)
	assertOneWorkspaceCommit(t, errorsByRevision)

	stored, err := store.Artifact(artifact.Artifact.ID)
	if err != nil {
		t.Fatal(err)
	}
	children := 0
	for _, revision := range stored.Revisions {
		if revision.ParentRevisionID == parentID {
			children++
			if revision.ID != stored.Artifact.CurrentRevisionID {
				t.Fatalf("committed child %q is not current revision %q", revision.ID, stored.Artifact.CurrentRevisionID)
			}
		}
	}
	if len(stored.Revisions) != 2 || children != 1 {
		t.Fatalf("artifact lineage forked: %+v", stored)
	}
}

type workspaceAppendBarrierRepository struct {
	Repository
	EventType EventType
	Ready     chan<- struct{}
	Release   <-chan struct{}
}

func (repository *workspaceAppendBarrierRepository) AppendEvent(event Event) error {
	if event.Type == repository.EventType {
		repository.Ready <- struct{}{}
		<-repository.Release
	}
	return repository.Repository.AppendEvent(event)
}

func assertOneWorkspaceCommit(t *testing.T, results <-chan error) {
	t.Helper()
	succeeded := 0
	conflicted := 0
	for range 2 {
		err := <-results
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrWorkspaceConflict):
			conflicted++
		default:
			t.Fatalf("concurrent workspace operation error = %v", err)
		}
	}
	if succeeded != 1 || conflicted != 1 {
		t.Fatalf("concurrent workspace results: succeeded=%d conflicted=%d", succeeded, conflicted)
	}
}

func TestWorkspaceHTTPOnlyReturnsAllowedSourcesAndLearnerRubric(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.PublishWork(testWorkPublication()); err != nil {
		t.Fatal(err)
	}
	packet, err := service.PublishSourcePacket(SourcePacket{
		ID: "packet-http", EditionID: "edition-1", Title: "HTTP packet", Version: "v1",
		AllowedSegmentIDs: []ID{"segment-1"}, WithheldSegmentIDs: []ID{"segment-2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	_, err = service.PublishActivityDefinition(ActivityDefinition{
		ID: "http-activity", Version: "v1", Kind: ActivitySourceResponse, Title: "HTTP activity",
		CourseID: "tmaw", ReleaseID: reference.ReleaseID, NodeID: "active-learning",
		CapabilityTargets: []CapabilityRef{reference}, SourcePacketID: packet.ID, EstimatedMinutes: 5,
		Stages:  []ActivityStage{{ID: "attempt", Kind: StageAttempt, Title: "Attempt", Required: true}},
		Support: SupportPolicy{MaxAssistanceLevel: 1, RevealRubric: false},
		Rubric: &StructuredRubric{ID: "hidden", Version: "v1", Title: "Hidden", Criteria: []RubricCriterion{{
			ID: "analysis", Title: "Analysis", Description: "Analyze", Weight: 1,
			Levels: []RubricLevel{{Score: 0, Description: "Missing"}, {Score: 1, Description: "Present"}},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := newAuthorizedTestHandler(t, service)
	for _, check := range []struct {
		path    string
		want    string
		notWant []string
	}{
		{path: "/source-packets/packet-http", want: "visible text", notWant: []string{"withheld text", "segment-2"}},
		{path: "/activities", want: "http-activity", notWant: []string{"\"rubric\"", "Hidden"}},
	} {
		request := httptest.NewRequest(http.MethodGet, check.path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), check.want) {
			t.Fatalf("GET %s = %d %s", check.path, response.Code, response.Body.String())
		}
		for _, forbidden := range check.notWant {
			if strings.Contains(response.Body.String(), forbidden) {
				t.Fatalf("GET %s leaked %q: %s", check.path, forbidden, response.Body.String())
			}
		}
	}

	body, _ := json.Marshal(StartActivityAttemptRequest{ActivityID: "http-activity", ActivityVersion: "v1"})
	request := httptest.NewRequest(http.MethodPost, "/learners/learner/activity-attempts", bytes.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated || strings.Contains(response.Body.String(), "\"rubric\"") {
		t.Fatalf("POST activity attempt = %d %s", response.Code, response.Body.String())
	}
}

func testWorkPublication() WorkPublication {
	return WorkPublication{
		Work:    Work{ID: "work-1", Title: "Test Work", Creator: "Author", Kind: "essay", Subjects: []string{"inquiry"}},
		Edition: Edition{ID: "edition-1", Title: "Test Edition", Rights: RightsPublicDomain, Version: "v1"},
		Segments: []Segment{
			{ID: "segment-1", Ordinal: 1, StableLocator: "§1", Title: "Visible", Body: "visible text"},
			{ID: "segment-2", Ordinal: 2, StableLocator: "§2", Title: "Withheld", Body: "withheld text", SpoilerLevel: 1},
		},
	}
}
