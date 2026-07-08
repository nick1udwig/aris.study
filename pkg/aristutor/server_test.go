package aristutor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestFinishEndpointGeneratesNextQueueInBackground(t *testing.T) {
	store := NewStore(t.TempDir())
	planner := &sequencePlanner{items: [][]QueueItem{
		{{Type: QueueLesson, NodeID: "active-learning", Reason: "initial root"}},
		{{Type: QueueLesson, NodeID: "direct-instruction", Reason: "next root"}},
	}}
	service := NewService(store, planner)
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatalf("CreateLearner() error = %v", err)
	}
	queue, err := service.PlanQueue(context.Background(), PlanQueueOptions{LearnerID: "learner", CourseID: "tmaw", Seed: 3, MaxItems: 1})
	if err != nil {
		t.Fatalf("PlanQueue() error = %v", err)
	}
	body, err := json.Marshal(map[string]any{
		"session_id": queue.SessionID,
		"item":       queue.Items[0],
		"correct":    1,
		"total":      1,
	})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/learners/learner/courses/tmaw/finish", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	NewHTTPHandler(service).ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("finish status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		recent, err := service.RecentQueue("learner", "tmaw")
		if err == nil && recent.ID != queue.ID && len(recent.Items) == 1 && recent.Items[0].NodeID == "direct-instruction" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	recent, err := service.RecentQueue("learner", "tmaw")
	if err != nil {
		t.Fatalf("RecentQueue() error = %v", err)
	}
	t.Fatalf("recent queue = %+v, want regenerated direct-instruction queue", recent)
}

type sequencePlanner struct {
	mu    sync.Mutex
	calls int
	items [][]QueueItem
}

func (p *sequencePlanner) PlanQueue(_ context.Context, req PlanRequest) (LessonQueue, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	index := p.calls
	p.calls++
	if index >= len(p.items) {
		index = len(p.items) - 1
	}
	return LessonQueue{
		ID:        ID(fmt.Sprintf("queue_sequence_%d", index)),
		CourseID:  req.Course.ID,
		SessionID: req.SessionID,
		Seed:      req.Seed,
		CreatedAt: req.RequestedAt,
		Items:     p.items[index],
		AgentTrace: AgentTrace{
			Provider: "sequence-stub",
			At:       req.RequestedAt,
		},
	}, nil
}
