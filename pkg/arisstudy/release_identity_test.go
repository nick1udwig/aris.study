package arisstudy

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestDurableWorkIsPinnedToItsCourseRelease(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{items: []QueueItem{{Type: QueueLesson, NodeID: "active-learning"}}})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", Seed: 17, MaxItems: 1,
	})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	if queue.ReleaseID != "tmaw@test" {
		t.Fatalf("queue release = %q, want tmaw@test", queue.ReleaseID)
	}
	session, err := store.Session(queue.SessionID)
	if err != nil {
		t.Fatalf("Session() error = %v", err)
	}
	if session.ReleaseID != queue.ReleaseID {
		t.Fatalf("session release = %q, queue release = %q", session.ReleaseID, queue.ReleaseID)
	}

	writeTestCourse(
		t,
		filepath.Join(store.CourseRoot, "tmaw-test-fixture.json"),
		MathAcademyWayCourse(),
		"tmaw@next",
	)
	staleCompletion, err := NewEvent(EventLessonCompleted, "learner", "tmaw", queue.SessionID, "active-learning", LessonCompletedPayload{
		ReleaseID: "tmaw@test", Correct: 1, Total: 1,
	})
	if err != nil {
		t.Fatalf("NewEvent(stale completion) error = %v", err)
	}
	if err := store.AppendEvent(staleCompletion); !errors.Is(err, ErrCourseReleaseChanged) {
		t.Fatalf("AppendEvent(stale completion) error = %v, want ErrCourseReleaseChanged", err)
	}
	nextCourse, err := service.Course("tmaw")
	if err != nil {
		t.Fatalf("Course(next release) error = %v", err)
	}
	if _, err := ReplayLearner("learner", map[ID]Course{"tmaw": nextCourse}, []Event{staleCompletion}); !errors.Is(err, ErrCourseReleaseChanged) {
		t.Fatalf("ReplayLearner(stale completion) error = %v, want ErrCourseReleaseChanged", err)
	}

	if _, err := service.RecentQueue("learner", "tmaw"); !errors.Is(err, ErrCourseReleaseChanged) {
		t.Fatalf("RecentQueue(stale release) error = %v, want ErrCourseReleaseChanged", err)
	}
	if _, err := service.PlanQueue(context.Background(), PlanQueueOptions{
		LearnerID: "learner", CourseID: "tmaw", SessionID: queue.SessionID, Seed: queue.Seed, MaxItems: 1,
	}); !errors.Is(err, ErrCourseReleaseChanged) {
		t.Fatalf("PlanQueue(stale session) error = %v, want ErrCourseReleaseChanged", err)
	}
	if _, err := service.SubmitAnswer(context.Background(), AnswerSubmission{
		LearnerID:        "learner",
		CourseID:         "tmaw",
		SessionID:        queue.SessionID,
		QueueID:          queue.ID,
		NodeID:           "active-learning",
		KnowledgePointID: "active-learning-core",
		ProblemID:        "active-learning-core-mc1",
		Answer:           "B",
	}); !errors.Is(err, ErrCourseReleaseChanged) {
		t.Fatalf("SubmitAnswer(stale queue) error = %v, want ErrCourseReleaseChanged", err)
	}
	observations, err := store.EvidenceObservations(EvidenceFilter{
		LearnerID: "learner", CourseID: "tmaw", ReleaseID: "tmaw@next",
	})
	if err != nil {
		t.Fatalf("EvidenceObservations() error = %v", err)
	}
	if len(observations) != 0 {
		t.Fatalf("stale answer created new-release evidence: %+v", observations)
	}

	work, err := service.NextWorkItem("learner", "tmaw")
	if err != nil {
		t.Fatalf("NextWorkItem(after deployment) error = %v", err)
	}
	if work.Queue.ID == queue.ID || work.Queue.ReleaseID != "tmaw@next" {
		t.Fatalf("replacement queue = %+v, want a new queue pinned to tmaw@next", work.Queue)
	}
	if len(work.Activities) == 0 || work.Activities[0].Version != "tmaw@next" {
		t.Fatalf("replacement work activities = %+v, want tmaw@next", work.Activities)
	}
	replacementSession, err := store.Session(work.Queue.SessionID)
	if err != nil {
		t.Fatalf("Session(replacement) error = %v", err)
	}
	if replacementSession.ReleaseID != "tmaw@next" {
		t.Fatalf("replacement session release = %q, want tmaw@next", replacementSession.ReleaseID)
	}
}

func TestProblemFreshnessIsScopedToCourseRelease(t *testing.T) {
	store := newTestStore(t)
	if _, err := NewService(store, stubPlanner{}).CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	at := time.Date(2026, 7, 21, 12, 0, 0, 0, time.UTC)
	for index, releaseID := range []ID{"tmaw@old", "tmaw@next"} {
		reference := CapabilityRef{CourseID: "tmaw", ReleaseID: releaseID, CapabilityID: "active-learning-core"}
		evidence := validTestEvidence(reference)
		evidence.ActivityID = "active-learning-core-mc1"
		event, err := NewEvent(EventProblemAnswered, "learner", "tmaw", "session", "active-learning", ProblemAnsweredPayload{
			ReleaseID:        releaseID,
			KnowledgePointID: reference.CapabilityID,
			ProblemID:        evidence.ActivityID,
			Answer:           "B",
			Satisfactory:     true,
			Evaluator:        "test",
			Evidence:         []EvidenceObservationPayload{evidence},
		})
		if err != nil {
			t.Fatalf("NewEvent(%s) error = %v", releaseID, err)
		}
		event.At = at.Add(time.Duration(index) * time.Minute)
		if err := store.AppendEvent(event); err != nil {
			t.Fatalf("AppendEvent(%s) error = %v", releaseID, err)
		}
	}
	for _, releaseID := range []ID{"tmaw@old", "tmaw@next"} {
		observations, err := store.EvidenceObservations(EvidenceFilter{
			LearnerID: "learner", CourseID: "tmaw", ReleaseID: releaseID,
		})
		if err != nil {
			t.Fatalf("EvidenceObservations(%s) error = %v", releaseID, err)
		}
		if len(observations) != 1 || !observations[0].Fresh {
			t.Fatalf("observations for %s = %+v, want one fresh observation", releaseID, observations)
		}
	}
}
