package arisstudy

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestLearningStudyIsPreregisteredDeterministicAndWithdrawable(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	study := validLearningStudy(now)
	published, err := service.PublishLearningStudy(study)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.PublishLearningStudy(study); err == nil || !strings.Contains(err.Error(), "immutable") {
		t.Fatalf("duplicate study publication was not rejected: %v", err)
	}
	if _, err := service.AssignLearningStudy("learner", study.ID, StudyAssignmentRequest{Version: study.Version}); err == nil || !strings.Contains(err.Error(), "consent") {
		t.Fatalf("assignment without consent = %v", err)
	}

	before, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	participation, err := service.AssignLearningStudy("learner", study.ID, StudyAssignmentRequest{Version: study.Version, Consent: true})
	if err != nil {
		t.Fatal(err)
	}
	wantVariant := deterministicStudyVariant(published, "learner")
	if participation.Assignment.VariantID != wantVariant.ID || participation.Treatment != wantVariant.Treatment {
		t.Fatalf("deterministic participation = %+v, want %+v", participation, wantVariant)
	}
	repeated, err := service.AssignLearningStudy("learner", study.ID, StudyAssignmentRequest{Version: study.Version, Consent: true})
	if err != nil || repeated.Assignment != participation.Assignment {
		t.Fatalf("stable reassignment = %+v, %v", repeated, err)
	}
	after, err := service.Learner("learner")
	if err != nil {
		t.Fatal(err)
	}
	if len(after.CapabilityState) != len(before.CapabilityState) || len(after.ActivityProgress) != len(before.ActivityProgress) {
		t.Fatal("presentation study changed knowledge or activity projections")
	}

	withdrawn, err := service.WithdrawLearningStudy("learner", study.ID, study.Version)
	if err != nil || withdrawn.WithdrawnAt.IsZero() {
		t.Fatalf("withdrawal = %+v, %v", withdrawn, err)
	}
	if _, err := service.AssignLearningStudy("learner", study.ID, StudyAssignmentRequest{Version: study.Version, Consent: true}); err == nil || !strings.Contains(err.Error(), "withdrew") {
		t.Fatalf("withdrawn learner was re-enrolled: %v", err)
	}
}

func TestLearningStudyRejectsMasteryLikeUntypedConfiguration(t *testing.T) {
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	study := validLearningStudy(now)
	data, err := json.Marshal(study)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	document["mastery_threshold"] = .2
	encoded, _ := json.Marshal(document)
	var decoded LearningStudy
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&decoded); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("untyped mastery manipulation was accepted: %v", err)
	}

	study = validLearningStudy(now)
	study.ConsentRequired = false
	if err := study.Prepare(now); err == nil || !strings.Contains(err.Error(), "consent") {
		t.Fatalf("study without consent was accepted: %v", err)
	}
}

func TestLearningStudyWithholdsSequentialLooksAndReportsAggregateLearningOutcome(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	study := validLearningStudy(now)
	study.MaximumSampleSize = 20
	study.EndsAt = now.Add(24 * time.Hour)
	if _, err := service.PublishLearningStudy(study); err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 19; index++ {
		learnerID := ID("study-learner-" + string(rune('a'+index)))
		if _, err := service.CreateLearner(learnerID); err != nil {
			t.Fatal(err)
		}
		if _, err := service.AssignLearningStudy(learnerID, study.ID, StudyAssignmentRequest{Version: study.Version, Consent: true}); err != nil {
			t.Fatal(err)
		}
	}
	collecting, err := service.LearningStudyResult(study.ID, study.Version)
	if err != nil {
		t.Fatal(err)
	}
	if !collecting.MetricWithheld || collecting.Status != StudyCollecting || collecting.TreatmentEffect != nil {
		t.Fatalf("sequential result was exposed: %+v", collecting)
	}

	learnerID := ID("study-learner-t")
	if _, err := service.CreateLearner(learnerID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AssignLearningStudy(learnerID, study.ID, StudyAssignmentRequest{Version: study.Version, Consent: true}); err != nil {
		t.Fatal(err)
	}
	assignments, err := store.AssignmentsForStudy(study.ID, study.Version)
	if err != nil {
		t.Fatal(err)
	}
	variantCounts := map[ID]int{}
	for index, assignment := range assignments {
		variantCounts[assignment.VariantID]++
		observation := validTestEvidence(CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"})
		observation.RollupNode = NodeRef{CourseID: "tmaw", NodeID: "active-learning"}
		observation.ActivityID = ID("study-problem-" + string(rune('a'+index)))
		observation.Eligible = assignment.VariantID == study.TreatmentVariantID || index%2 == 0
		event, err := NewEvent(EventProblemAnswered, assignment.LearnerID, "tmaw", "study-session", "active-learning", ProblemAnsweredPayload{
			KnowledgePointID: "active-learning-core", ProblemID: observation.ActivityID,
			Satisfactory: true, DurationMS: int64(time.Hour / time.Millisecond),
			ContentVersion: "study-content-v1", Evidence: []EvidenceObservationPayload{observation},
		})
		if err != nil {
			t.Fatal(err)
		}
		event.ID = ID("study-outcome-" + string(rune('a'+index)))
		event.At = now.Add(time.Minute)
		if err := store.AppendEvent(event); err != nil {
			t.Fatal(err)
		}
	}
	if variantCounts[study.ControlVariantID] == 0 || variantCounts[study.TreatmentVariantID] == 0 {
		t.Fatalf("test allocation did not cover both variants: %+v", variantCounts)
	}
	service.Clock = fixedTestClock{at: now.Add(2 * time.Minute)}
	result, err := service.LearningStudyResult(study.ID, study.Version)
	if err != nil {
		t.Fatal(err)
	}
	if result.MetricWithheld || result.Status != StudyAnalysisReady || result.TreatmentEffect == nil || result.Noninferior == nil || !*result.Noninferior {
		t.Fatalf("aggregate result = %+v", result)
	}
	if _, err := service.CreateLearner("over-cap"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AssignLearningStudy("over-cap", study.ID, StudyAssignmentRequest{Version: study.Version, Consent: true}); err == nil || !strings.Contains(err.Error(), "maximum") {
		t.Fatalf("study exceeded maximum sample: %v", err)
	}
}

func validLearningStudy(now time.Time) LearningStudy {
	return LearningStudy{
		ID: "explanation-study", Version: "v1", Title: "Explanation ordering",
		Hypothesis:    "A retrieval-first explanation will improve eligible evidence without reducing delayed transfer.",
		AnalysisPlan:  "Compare the preregistered treatment and control by intention to treat after the minimum sample is reached.",
		PrimaryMetric: StudyEligibleEvidenceRate,
		Variants: []StudyVariant{
			{ID: "control", Label: "Current explanation", Weight: 1},
			{ID: "retrieval-first", Label: "Retrieval-first explanation", Weight: 1,
				Treatment: PresentationTreatment{ExplanationStyle: "retrieval_first"}},
		},
		ControlVariantID: "control", TreatmentVariantID: "retrieval-first",
		AllocationSalt: "fixed-test-salt-2026", MinimumSampleSize: 20, MaximumSampleSize: 200,
		NoninferiorityMargin: .03, ConsentRequired: true,
		StartsAt: now.Add(-time.Hour), EndsAt: now.Add(30 * 24 * time.Hour),
	}
}
