package arisstudy

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCapabilitiesAreQualifiedAndCarryAuthoredEvidenceContracts(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	capabilities, err := service.Capabilities("tmaw")
	if err != nil {
		t.Fatal(err)
	}
	if len(capabilities) == 0 {
		t.Fatal("no capabilities")
	}
	for _, capability := range capabilities {
		if capability.Ref.CourseID != "tmaw" || capability.Ref.ReleaseID != "tmaw@test" || capability.Ref.CapabilityID == "" {
			t.Fatalf("unqualified capability: %+v", capability.Ref)
		}
		if len(capability.Criteria) == 0 || validateCapabilityEvidencePolicy(capability.EvidencePolicy) != nil {
			t.Fatalf("missing evidence contract: %+v", capability)
		}
	}
}

func TestAnswerAppendsImmutableEvidenceAndProjectsOnlyCapabilityState(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 41, MaxItems: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.NextWorkItem("learner", "tmaw"); err != nil {
		t.Fatal(err)
	}
	result, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID: "learner", CourseID: "tmaw", QueueID: queue.ID, NodeID: "active-learning",
		KnowledgePointID: "active-learning-core", ProblemID: "active-learning-core-mc1", Answer: "B", DurationMS: 9_000,
	})
	if err != nil || !result.Satisfactory || len(result.Criteria) != 1 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	observations, err := service.Evidence("learner", EvidenceFilter{CourseID: "tmaw"})
	if err != nil || len(observations) != 1 {
		t.Fatalf("observations=%+v err=%v", observations, err)
	}
	observation := observations[0]
	if !observation.Eligible || !observation.Independent || !observation.Fresh || observation.Context != EvidenceContextScaffolded ||
		len(observation.RequiredCriteria) != 1 || observation.EvidencePolicy.MinimumReadyObservations != 1 {
		t.Fatalf("observation contract/context = %+v", observation)
	}

	profile, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	state := profile.CapabilityState[reference.QualifiedID()]
	if state.EvidenceCount != 1 || !state.ReadyToLayer || state.Durable || state.IndependentlyConfirmed {
		t.Fatalf("capability state = %+v", state)
	}
	if len(profile.ActivityProgress) != 0 {
		t.Fatalf("answer alone completed an activity: %+v", profile.ActivityProgress)
	}

	events, _ := store.EventsForLearner("learner")
	courses, _ := store.LoadCourses()
	replayed, err := ReplayLearner("learner", courses, events)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.CapabilityState, profile.CapabilityState) {
		t.Fatalf("replay differs:\nloaded=%+v\nreplayed=%+v", profile.CapabilityState, replayed.CapabilityState)
	}
}

func TestAssistedSuccessNeedsCleanWorkAndUnprimedEvidenceConfirmsDurability(t *testing.T) {
	profile := NewLearnerProfile("learner")
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	assisted := validTestEvidence(reference)
	assisted.Independent = false
	assisted.AssistanceCost = 3
	applyTestEvidenceEvent(t, &profile, "assisted", base, assisted)
	state := profile.CapabilityState[reference.QualifiedID()]
	if !state.NeedsCleanConfirmation || state.ReadyToLayer || state.Criteria["correctness"].CoachedEstimate != 1 {
		t.Fatalf("assisted state = %+v", state)
	}

	clean := validTestEvidence(reference)
	clean.ActivityID = "fresh-confirmation"
	applyTestEvidenceEvent(t, &profile, "clean", base.Add(2*time.Hour), clean)
	state = profile.CapabilityState[reference.QualifiedID()]
	if state.NeedsCleanConfirmation || !state.ReadyToLayer || state.IndependentlyConfirmed || state.Durable {
		t.Fatalf("clean acquisition state = %+v", state)
	}

	retrieval := validTestEvidence(reference)
	retrieval.ActivityID = "delayed-retrieval"
	retrieval.Novelty = NoveltyRetrieval
	retrieval.Context = EvidenceContextUnprimed
	retrieval.RetrievalDelayHours = 72
	applyTestEvidenceEvent(t, &profile, "retrieval", base.Add(74*time.Hour), retrieval)
	state = profile.CapabilityState[reference.QualifiedID()]
	if state.Retention < 0.99 || !state.IndependentlyConfirmed || !state.Durable || state.NextReviewAt.Before(base.Add(5*24*time.Hour)) {
		t.Fatalf("retrieval state = %+v", state)
	}
}

func TestIneligibleAmbiguousAndAbstainedEvidenceCannotAdvanceCapability(t *testing.T) {
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	profile := NewLearnerProfile("learner")
	ineligible := validTestEvidence(reference)
	ineligible.Eligible = false
	applyTestEvidenceEvent(t, &profile, "ineligible", base, ineligible)
	state := profile.CapabilityState[reference.QualifiedID()]
	if state.EvidenceCount != 1 || state.EligibleEvidenceCount != 0 || state.ReadyToLayer {
		t.Fatalf("ineligible state = %+v", state)
	}
	ambiguous := validTestEvidence(reference)
	ambiguous.Outcome, ambiguous.Ambiguous = EvidenceAmbiguous, true
	applyTestEvidenceEvent(t, &profile, "ambiguous", base.Add(time.Hour), ambiguous)
	state = profile.CapabilityState[reference.QualifiedID()]
	if state.ReadyToLayer || !state.NeedsCleanConfirmation {
		t.Fatalf("ambiguous state = %+v", state)
	}
	abstained := validTestEvidence(reference)
	abstained.Outcome, abstained.Abstained = EvidenceAbstained, true
	applyTestEvidenceEvent(t, &profile, "abstained", base.Add(2*time.Hour), abstained)
	state = profile.CapabilityState[reference.QualifiedID()]
	if state.ReadyToLayer || state.Criteria["correctness"].LastOutcome != EvidenceAbstained {
		t.Fatalf("abstained state = %+v", state)
	}
}

func TestCapabilityStateSolelyOwnsReviewEligibility(t *testing.T) {
	course := curriculumTestCourse("course", "node")
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	profile := NewLearnerProfile("learner")
	reference := curriculumCapabilityRef(course, "node")
	setTestCapabilityState(&profile, course, reference.CapabilityID, now.Add(-24*time.Hour), func(state *CapabilityState) {
		state.ReadyToLayer = false
		state.NextReviewAt = now.Add(-time.Hour)
	})
	if due := graph.DueReviewIDs(profile, now); len(due) != 0 {
		t.Fatalf("unready capability became review work: %v", due)
	}
	state := profile.CapabilityState[reference.QualifiedID()]
	state.ReadyToLayer = true
	profile.CapabilityState[reference.QualifiedID()] = state
	if due := graph.DueReviewIDs(profile, now); len(due) != 1 || due[0] != "node" {
		t.Fatalf("due = %v", due)
	}
}

func TestPlacementHypothesisSchedulesConfirmationWithoutCreatingCapabilityState(t *testing.T) {
	course := curriculumTestCourse("course", "node")
	graph, err := NewGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	profile := NewLearnerProfile("learner")
	reference := curriculumCapabilityRef(course, "node")
	capability := graph.Capabilities[reference]
	profile.PlacementHypotheses[reference.QualifiedID()] = PlacementHypothesis{
		Capability: reference, RollupNode: capability.RollupNode, SourceNode: capability.RollupNode,
		Basis: PlacementDiagnosticDirect, Confidence: 0.8, GrantedAt: now.Add(-24 * time.Hour), ConfirmBy: now,
	}
	if len(profile.CapabilityState) != 0 || !capabilitySatisfied(profile, reference, CapabilityReadyToLayer) {
		t.Fatalf("placement did not remain a separate provisional gate: %+v", profile)
	}
	if due := graph.DueCapabilityRefs(profile, now); len(due) != 1 || due[0] != reference {
		t.Fatalf("placement confirmation due = %v", due)
	}
	if state := nodeLearningState(course, "node", profile); !state.ReadyToLayer || !state.ConditionalReady {
		t.Fatalf("node placement rollup = %+v", state)
	}
}

func TestEvidenceValidationRejectsEvaluatorInventedOrDuplicateCriteriaAtomically(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	first := validTestEvidence(reference)
	second := first
	event, _ := NewEvent(EventProblemAnswered, "learner", "course", "session", "node", ProblemAnsweredPayload{
		KnowledgePointID: "capability", ProblemID: "problem", Evidence: []EvidenceObservationPayload{first, second},
	})
	err := ApplyEvent(&profile, nil, event)
	if err == nil || !strings.Contains(err.Error(), "duplicate criterion") {
		t.Fatalf("error = %v", err)
	}
	if len(profile.CapabilityState) != 0 {
		t.Fatalf("state mutated: %+v", profile.CapabilityState)
	}
}

func TestMultiCriterionAttemptProjectsAsOneCapabilityEvidenceBundle(t *testing.T) {
	profile := NewLearnerProfile("learner")
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	criteria := []CapabilityCriterion{
		{ID: "correctness", Title: "Correctness", Description: "Gets the result right.", MinimumScore: 0.7},
		{ID: "reasoning", Title: "Reasoning", Description: "Justifies the result.", MinimumScore: 0.7},
	}
	correctness := validTestEvidence(reference)
	correctness.RequiredCriteria = criteria
	reasoning := correctness
	reasoning.Criterion = "reasoning"
	reasoning.Score = 0.9
	applyTestEvidenceBundleEvent(t, &profile, "acquisition", base, correctness, reasoning)

	state := profile.CapabilityState[reference.QualifiedID()]
	if state.EvidenceCount != 1 || state.EligibleEvidenceCount != 1 || state.AcquisitionEvidenceCount != 1 {
		t.Fatalf("capability attempt was counted per criterion: %+v", state)
	}
	if state.Criteria["correctness"].EvidenceCount != 1 || state.Criteria["reasoning"].EvidenceCount != 1 ||
		state.ReviewIntervalHours != 24 || !state.ReadyToLayer {
		t.Fatalf("multi-criterion acquisition state = %+v", state)
	}

	correctness.ActivityID = "delayed-retrieval"
	correctness.Novelty = NoveltyRetrieval
	correctness.Context = EvidenceContextUnprimed
	correctness.RetrievalDelayHours = 72
	reasoning = correctness
	reasoning.Criterion = "reasoning"
	reasoning.Score = 0.9
	applyTestEvidenceBundleEvent(t, &profile, "retrieval", base.Add(72*time.Hour), correctness, reasoning)

	state = profile.CapabilityState[reference.QualifiedID()]
	if state.EvidenceCount != 2 || state.EligibleEvidenceCount != 2 || state.AcquisitionEvidenceCount != 2 ||
		state.RetentionEvidenceCount != 1 || state.SuccessfulReviews != 1 || state.ReviewIntervalHours != 60 {
		t.Fatalf("retrieval bundle advanced capability dimensions more than once: %+v", state)
	}
	if state.Criteria["correctness"].EvidenceCount != 2 || state.Criteria["reasoning"].EvidenceCount != 2 ||
		!state.IndependentlyConfirmed || !state.Durable {
		t.Fatalf("multi-criterion retrieval state = %+v", state)
	}
}

func TestEvidenceValidationRejectsPartialCriterionBundleAtomically(t *testing.T) {
	profile := NewLearnerProfile("learner")
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	partial := validTestEvidence(reference)
	partial.RequiredCriteria = []CapabilityCriterion{
		{ID: "correctness", Title: "Correctness", Description: "Gets the result right.", MinimumScore: 0.7},
		{ID: "reasoning", Title: "Reasoning", Description: "Justifies the result.", MinimumScore: 0.7},
	}
	event, _ := NewEvent(EventActivityAssessed, "learner", "course", "session", "node", ActivityAssessedPayload{
		Evidence: []EvidenceObservationPayload{partial},
	})
	err := ApplyEvent(&profile, nil, event)
	if err == nil || !strings.Contains(err.Error(), "incomplete evidence bundle") {
		t.Fatalf("error = %v", err)
	}
	if len(profile.CapabilityState) != 0 {
		t.Fatalf("state mutated: %+v", profile.CapabilityState)
	}
}

func TestSatisfactoryLabelBelowAuthoredCriterionThresholdDoesNotQualify(t *testing.T) {
	profile := NewLearnerProfile("learner")
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	low := validTestEvidence(reference)
	low.Score = 0.6
	applyTestEvidenceEvent(t, &profile, "low", base, low)
	state := profile.CapabilityState[reference.QualifiedID()]
	criterion := state.Criteria["correctness"]
	if criterion.ReadyEvidenceCount != 0 || criterion.ConfirmationEvidenceCount != 0 || state.ReadyToLayer {
		t.Fatalf("below-contract score qualified as evidence: %+v", state)
	}
	if state.ReviewLapses != 1 || state.ReviewIntervalHours != 0.75 {
		t.Fatalf("below-contract score expanded review spacing: %+v", state)
	}
}

func TestTwoFreshSuccessesCanRecoverFromOneEarlierMiss(t *testing.T) {
	profile := NewLearnerProfile("learner")
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "capability"}
	policy := testEvidencePolicy()
	policy.MinimumReadyObservations = 2
	failure := validTestEvidence(reference)
	failure.EvidencePolicy = policy
	failure.Outcome = EvidenceUnsatisfactory
	failure.Score = 0
	applyTestEvidenceEvent(t, &profile, "miss", base, failure)
	for index := 1; index <= 2; index++ {
		success := validTestEvidence(reference)
		success.EvidencePolicy = policy
		success.ActivityID = ID("fresh-" + itoa(index))
		applyTestEvidenceEvent(t, &profile, "success-"+itoa(index), base.Add(time.Duration(index)*time.Hour), success)
	}
	state := profile.CapabilityState[reference.QualifiedID()]
	if !state.ReadyToLayer || state.Acquisition < policy.MinimumAcquisition ||
		state.Criteria["correctness"].IndependentEstimate < 0.7 {
		t.Fatalf("two clean successes did not recover current capability strength: %+v", state)
	}
}

func TestPartialEncompassingEvidenceExtendsExistingClockWithoutCertifying(t *testing.T) {
	profile := NewLearnerProfile("learner")
	base := time.Date(2026, 7, 17, 9, 0, 0, 0, time.UTC)
	reference := CapabilityRef{CourseID: "course", ReleaseID: "release-v1", CapabilityID: "component"}
	direct := validTestEvidence(reference)
	applyTestEvidenceEvent(t, &profile, "direct", base, direct)
	before := profile.CapabilityState[reference.QualifiedID()]

	partial := validTestEvidence(reference)
	partial.ActivityID = "richer-task"
	partial.Novelty = NoveltyTransfer
	partial.Context = EvidenceContextAuthentic
	partial.CoverageWeight = 0.5
	applyTestEvidenceEvent(t, &profile, "partial", base.Add(12*time.Hour), partial)
	after := profile.CapabilityState[reference.QualifiedID()]

	if !after.NextReviewAt.After(before.NextReviewAt) {
		t.Fatalf("partial practice due = %v, want later than %v", after.NextReviewAt, before.NextReviewAt)
	}
	if after.IndependentlyConfirmed || after.Durable || after.SuccessfulReviews != before.SuccessfulReviews ||
		after.Criteria["correctness"].ConfirmationEvidenceCount != before.Criteria["correctness"].ConfirmationEvidenceCount {
		t.Fatalf("partial practice certified the capability: before=%+v after=%+v", before, after)
	}
}

func TestEncompassingEvidenceUsesAuthoredCriterionRoute(t *testing.T) {
	course := curriculumTestCourse("course", "component", "synthesis")
	course = withCurriculumTestEdges(course, []Edge{encompass("synthesis", "component", 1)})
	courseRoot := t.TempDir()
	writeTestCourse(t, filepath.Join(courseRoot, "course.json"), course)
	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	service := NewService(store, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	learner, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	sourceReference := curriculumCapabilityRef(course, "synthesis")
	targetReference := curriculumCapabilityRef(course, "component")
	source := validTestEvidence(sourceReference)
	source.RollupNode.NodeID = "synthesis"
	derived, err := service.encompassingEvidence(
		learner,
		[]QueueItem{{Type: QueueLesson, NodeID: "synthesis", ReviewOf: []CapabilityRef{targetReference}}},
		[]EvidenceObservationPayload{source},
		time.Date(2026, 7, 18, 9, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(derived) != 1 || derived[0].Capability != targetReference ||
		derived[0].Criterion != "correctness" || derived[0].CoverageWeight != 1 ||
		derived[0].Novelty != NoveltyTransfer || derived[0].Context != EvidenceContextAuthentic {
		t.Fatalf("derived encompassing evidence = %+v", derived)
	}
}

func TestDiagnosticProblemAnswerProducesNoCapabilityObservation(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	course, err := service.Course("tmaw")
	if err != nil {
		t.Fatal(err)
	}
	observations, err := service.answerEvidence(
		NewLearnerProfile("learner"),
		course,
		AnswerSubmission{LearnerID: "learner", CourseID: "tmaw", NodeID: "probe"},
		[]QueueItem{{Type: QueueDiagnostic, NodeID: "probe"}},
		AnswerEvaluation{Satisfactory: true}, "content", time.Now().UTC(), true,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(observations) != 0 {
		t.Fatalf("diagnostic answer created capability observations: %+v", observations)
	}
}

func validTestEvidence(reference CapabilityRef) EvidenceObservationPayload {
	return EvidenceObservationPayload{
		Capability: reference, RollupNode: NodeRef{CourseID: reference.CourseID, NodeID: "node"},
		Criterion: "correctness", Outcome: EvidenceSatisfactory, Score: 1,
		ActivityID: "activity", ActivityVersion: "activity-v1", ContentVersion: "content-v1",
		Independent: true, Novelty: NoveltyAcquisition, Context: EvidenceContextScaffolded, Fresh: true,
		Assessor: "test", AssessorConfidence: 1, CoverageWeight: 1, PolicyVersion: evidencePolicyVersion,
		RequiredCriteria: []CapabilityCriterion{{ID: "correctness", Title: "Correctness", Description: "Demonstrates the authored capability.", MinimumScore: 0.7}},
		EvidencePolicy:   testEvidencePolicy(), Eligible: true,
	}
}

func applyTestEvidenceEvent(t *testing.T, profile *LearnerProfile, suffix string, at time.Time, observation EvidenceObservationPayload) {
	t.Helper()
	applyTestEvidenceBundleEvent(t, profile, suffix, at, observation)
}

func applyTestEvidenceBundleEvent(t *testing.T, profile *LearnerProfile, suffix string, at time.Time, observations ...EvidenceObservationPayload) {
	t.Helper()
	observation := observations[0]
	event, _ := NewEvent(EventProblemAnswered, profile.LearnerID, observation.RollupNode.CourseID, "session", observation.RollupNode.NodeID, ProblemAnsweredPayload{
		KnowledgePointID: observation.Capability.CapabilityID, ProblemID: observation.ActivityID,
		Satisfactory: observation.Outcome == EvidenceSatisfactory, Evidence: observations,
	})
	event.ID, event.At = ID("evt_"+suffix), at
	if err := ApplyEvent(profile, nil, event); err != nil {
		t.Fatalf("ApplyEvent(%s): %v", suffix, err)
	}
}
