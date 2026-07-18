package aristutor

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCapabilitiesAreQualifiedByImmutableCourseRelease(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})

	capabilities, err := service.Capabilities("tmaw")
	if err != nil {
		t.Fatalf("Capabilities() error = %v", err)
	}
	if len(capabilities) == 0 {
		t.Fatal("Capabilities() returned no capabilities")
	}
	for _, capability := range capabilities {
		if capability.Ref.CourseID != "tmaw" || capability.Ref.ReleaseID != "tmaw@development" || capability.Ref.CapabilityID == "" {
			t.Fatalf("capability ref = %+v, want release-qualified tmaw capability", capability.Ref)
		}
		if capability.RollupNode.CourseID != "tmaw" || capability.RollupNode.NodeID == "" {
			t.Fatalf("rollup node = %+v, want qualified node", capability.RollupNode)
		}
	}
}

func TestAnswerAppendsImmutableEvidenceAndProjectsCapability(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 41, MaxItems: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.NextWorkItem("learner", "tmaw"); err != nil {
		t.Fatal(err)
	}
	result, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", QueueID: queue.ID,
		NodeID: "active-learning", KnowledgePointID: "active-learning-core",
		ProblemID: "active-learning-core-mc1", Answer: "B", DurationMS: 9_000,
	})
	if err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	if !result.Satisfactory || len(result.Criteria) != 1 {
		t.Fatalf("evaluation = %+v, want satisfactory criterion judgment", result)
	}
	stats, err := store.ProblemAttemptStats("learner", "tmaw", queue.SessionID, queue.ID, "active-learning")
	if err != nil || stats.Attempts != 1 {
		t.Fatalf("canonical active-session attempt stats = %+v, error=%v", stats, err)
	}

	observations, err := service.Evidence("learner", EvidenceFilter{CourseID: "tmaw"})
	if err != nil {
		t.Fatal(err)
	}
	if len(observations) != 1 {
		t.Fatalf("observations = %+v, want one", observations)
	}
	observation := observations[0]
	if observation.Capability.ReleaseID != "tmaw@development" || observation.Criterion != "correctness" ||
		observation.ActivityID != "active-learning-core-mc1" || observation.ActivityVersion == "" || observation.ContentVersion == "" {
		t.Fatalf("observation identity/version = %+v", observation)
	}
	if !observation.Eligible || !observation.Independent || !observation.Fresh || observation.AssistanceCost != 0 ||
		observation.Novelty != NoveltyAcquisition || observation.LatencyMS != 9_000 || observation.PolicyVersion != evidencePolicyVersion {
		t.Fatalf("observation learning context = %+v", observation)
	}

	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	key := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@development", CapabilityID: "active-learning-core"}.QualifiedID()
	mastery := profile.CapabilityMastery[key]
	if mastery.EvidenceCount != 1 || mastery.EligibleEvidenceCount != 1 || !mastery.Certified || mastery.Durable {
		t.Fatalf("capability mastery = %+v, want acquired but not yet durable", mastery)
	}
	nodeMastery := profile.Mastery["active-learning"]
	if nodeMastery.ProjectionVersion != evidencePolicyVersion || len(nodeMastery.EvidenceIDs) != 1 ||
		len(nodeMastery.CapabilityIDs) != 1 || nodeMastery.CapabilityIDs[0] != key {
		t.Fatalf("node evidence links = %+v", nodeMastery)
	}

	events, err := store.EventsForLearner("learner")
	if err != nil {
		t.Fatal(err)
	}
	courses, err := store.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := ReplayLearner("learner", courses, events)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.CapabilityMastery, profile.CapabilityMastery) ||
		!reflect.DeepEqual(replayed.Mastery["active-learning"].EvidenceIDs, nodeMastery.EvidenceIDs) {
		t.Fatalf("replayed projection differs:\nloaded=%+v\nreplayed=%+v", profile.CapabilityMastery, replayed.CapabilityMastery)
	}
}

func TestAssistedSuccessRequiresCleanConfirmationAndDelayedRetrieval(t *testing.T) {
	profile := NewLearnerProfile("learner")
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	observation := validTestEvidence(reference)
	observation.Independent = false
	observation.AssistanceCost = 3
	applyTestEvidenceEvent(t, &profile, "assisted", base, observation)

	record := profile.CapabilityMastery[reference.QualifiedID()]
	if !record.NeedsCleanConfirmation || record.Certified || record.Criteria["correctness"].CoachedEstimate != 1 {
		t.Fatalf("assisted projection = %+v, want coached success without certification", record)
	}

	confirmation := validTestEvidence(reference)
	confirmation.ActivityID = "fresh-confirmation"
	applyTestEvidenceEvent(t, &profile, "confirmation", base.Add(2*time.Hour), confirmation)
	record = profile.CapabilityMastery[reference.QualifiedID()]
	if record.NeedsCleanConfirmation || !record.Certified || record.Durable || record.Independence != 1 {
		t.Fatalf("clean confirmation projection = %+v", record)
	}

	retrieval := validTestEvidence(reference)
	retrieval.ActivityID = "delayed-retrieval"
	retrieval.Novelty = NoveltyRetrieval
	retrieval.RetrievalDelayHours = 72
	applyTestEvidenceEvent(t, &profile, "retrieval", base.Add(74*time.Hour), retrieval)
	record = profile.CapabilityMastery[reference.QualifiedID()]
	if record.Retention < 0.99 || !record.Durable || record.NextReviewAt.Before(base.Add(7*24*time.Hour)) {
		t.Fatalf("delayed retrieval projection = %+v, want durable spaced evidence", record)
	}
}

func TestIneligibleAmbiguousAndAbstainedEvidenceCannotCertify(t *testing.T) {
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}

	profile := NewLearnerProfile("learner")
	ineligible := validTestEvidence(reference)
	ineligible.Eligible = false
	applyTestEvidenceEvent(t, &profile, "ineligible", base, ineligible)
	record := profile.CapabilityMastery[reference.QualifiedID()]
	if record.EvidenceCount != 1 || record.EligibleEvidenceCount != 0 || record.Certified ||
		record.Criteria["correctness"].IndependentEstimate != 0 {
		t.Fatalf("ineligible projection = %+v", record)
	}

	ambiguous := validTestEvidence(reference)
	ambiguous.Outcome = EvidenceAmbiguous
	ambiguous.Ambiguous = true
	applyTestEvidenceEvent(t, &profile, "ambiguous", base.Add(time.Hour), ambiguous)
	record = profile.CapabilityMastery[reference.QualifiedID()]
	if record.Certified || !record.NeedsCleanConfirmation {
		t.Fatalf("ambiguous projection = %+v", record)
	}

	abstained := validTestEvidence(reference)
	abstained.Outcome = EvidenceAbstained
	abstained.Abstained = true
	applyTestEvidenceEvent(t, &profile, "abstained", base.Add(2*time.Hour), abstained)
	record = profile.CapabilityMastery[reference.QualifiedID()]
	if record.Certified || !record.NeedsCleanConfirmation || record.Criteria["correctness"].LastOutcome != EvidenceAbstained {
		t.Fatalf("abstained projection = %+v", record)
	}
}

func TestCapabilityProjectionOwnsReviewEligibilityAfterMigration(t *testing.T) {
	course := Course{ID: "course", Nodes: []LessonNode{{
		ID: "node", KnowledgePoints: []KnowledgePoint{{ID: "capability", Problems: []Problem{
			{ID: "p1", Type: ProblemMultipleChoice, Choices: []Choice{{ID: "A", Text: "A"}}, CorrectAnswer: "A", ReservedForReview: boolPointer(false)},
			{ID: "p2", Type: ProblemMultipleChoice, Choices: []Choice{{ID: "A", Text: "A"}}, CorrectAnswer: "A", ReservedForReview: boolPointer(true)},
		}}},
	}}}
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	profile := NewLearnerProfile("learner")
	profile.Mastery["node"] = MasteryRecord{IsMastered: true}
	profile.Reviews["node"] = ReviewRecord{NodeID: "node", DueAt: now.Add(-time.Hour), IntervalHours: 24}
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	profile.CapabilityMastery[reference.QualifiedID()] = CapabilityMasteryRecord{
		Capability: reference, RollupNode: NodeRef{CourseID: "course", NodeID: "node"},
		EligibleEvidenceCount: 1, NextReviewAt: now.Add(time.Hour),
	}
	if due := graph.DueReviewIDs(profile, now); len(due) != 0 {
		t.Fatalf("due = %v, want capability clock to suppress stale legacy due date", due)
	}
	record := profile.CapabilityMastery[reference.QualifiedID()]
	record.Certified = true
	record.NextReviewAt = now.Add(-time.Minute)
	profile.CapabilityMastery[reference.QualifiedID()] = record
	if due := graph.DueReviewIDs(profile, now); len(due) != 1 || due[0] != "node" {
		t.Fatalf("due = %v, want capability-driven review", due)
	}
}

func TestEvidenceValidationRejectsMalformedAndDuplicateObservationsAtomically(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	first := validTestEvidence(reference)
	second := first
	second.ActivityID = "another-activity"
	event, err := NewEvent(EventProblemAnswered, "learner", "course", "session", "node", ProblemAnsweredPayload{
		KnowledgePointID: "capability", ProblemID: "problem", Evidence: []EvidenceObservationPayload{first, second},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = ApplyEvent(&profile, nil, event)
	if err == nil || !strings.Contains(err.Error(), "duplicate criterion") {
		t.Fatalf("ApplyEvent() error = %v, want duplicate criterion rejection", err)
	}
	if len(profile.CapabilityMastery) != 0 || len(profile.Mastery) != 0 || len(profile.Metadata) != 0 {
		t.Fatalf("profile mutated after rejected evidence: %+v", profile)
	}
}

func validTestEvidence(reference CapabilityRef) EvidenceObservationPayload {
	return EvidenceObservationPayload{
		Capability: reference, RollupNode: NodeRef{CourseID: reference.CourseID, NodeID: "node"},
		Criterion: "correctness", Outcome: EvidenceSatisfactory, Score: 1,
		ActivityID: "activity", ActivityVersion: "activity-v1", ContentVersion: "content-v1",
		Independent: true, Novelty: NoveltyAcquisition, Fresh: true,
		Assessor: "test", AssessorConfidence: 1, PolicyVersion: evidencePolicyVersion, Eligible: true,
	}
}

func applyTestEvidenceEvent(t *testing.T, profile *LearnerProfile, suffix string, at time.Time, observation EvidenceObservationPayload) {
	t.Helper()
	event, err := NewEvent(EventProblemAnswered, profile.LearnerID, observation.RollupNode.CourseID, "session", observation.RollupNode.NodeID, ProblemAnsweredPayload{
		KnowledgePointID: observation.Capability.CapabilityID, ProblemID: observation.ActivityID,
		Satisfactory: observation.Outcome == EvidenceSatisfactory, Evidence: []EvidenceObservationPayload{observation},
	})
	if err != nil {
		t.Fatal(err)
	}
	event.ID = ID("evt_" + suffix)
	event.At = at
	if err := ApplyEvent(profile, nil, event); err != nil {
		t.Fatalf("ApplyEvent(%s) error = %v", suffix, err)
	}
}
