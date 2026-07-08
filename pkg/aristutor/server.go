package aristutor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const defaultShutdownTimeout = 5 * time.Second

func NewHTTPHandler(service Service) http.Handler {
	mux := http.NewServeMux()
	api := httpAPI{service: service}
	mux.HandleFunc("/healthz", api.health)
	mux.HandleFunc("/courses", api.courses)
	mux.HandleFunc("/courses/", api.course)
	mux.HandleFunc("/learners/", api.learners)
	mux.HandleFunc("/events", api.events)
	return api.logRequests(mux)
}

type httpAPI struct {
	service Service
}

func (api httpAPI) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (api httpAPI) courses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		courses, err := api.service.Courses()
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, courses)
	case http.MethodPost:
		var course Course
		if err := readJSON(r, &course); err != nil {
			writeError(w, err)
			return
		}
		if err := api.service.SaveCourse(course); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, course)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) course(w http.ResponseWriter, r *http.Request) {
	id := ID(strings.TrimPrefix(r.URL.Path, "/courses/"))
	if id == "" {
		writeError(w, errors.New("course id is required"))
		return
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	course, err := api.service.Course(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, course)
}

func (api httpAPI) learners(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/learners/"))
	if len(parts) == 0 {
		writeError(w, errors.New("learner id is required"))
		return
	}
	learnerID := ID(parts[0])
	if len(parts) == 1 {
		api.learner(w, r, learnerID)
		return
	}
	if len(parts) == 2 && parts[1] == "events" {
		api.learnerEvents(w, r, learnerID)
		return
	}
	if len(parts) < 3 || parts[1] != "courses" {
		writeError(w, fmt.Errorf("unknown learner route %q", r.URL.Path))
		return
	}
	courseID := ID(parts[2])
	if len(parts) == 4 {
		switch parts[3] {
		case "frontier":
			api.frontier(w, r, learnerID, courseID)
		case "reviews":
			api.reviews(w, r, learnerID, courseID)
		case "queue", "generate-queue":
			api.queue(w, r, learnerID, courseID)
		case "recent":
			api.recent(w, r, learnerID, courseID)
		case "next":
			api.next(w, r, learnerID, courseID)
		case "progress":
			api.progress(w, r, learnerID, courseID)
		case "answer":
			api.answer(w, r, learnerID, courseID)
		case "ask":
			api.ask(w, r, learnerID, courseID)
		case "finish":
			api.finish(w, r, learnerID, courseID)
		case "complete":
			api.complete(w, r, learnerID, courseID)
		case "fail":
			api.fail(w, r, learnerID, courseID)
		case "review":
			api.review(w, r, learnerID, courseID)
		default:
			writeError(w, fmt.Errorf("unknown learner course route %q", parts[3]))
		}
		return
	}
	writeError(w, fmt.Errorf("unknown learner route %q", r.URL.Path))
}

func (api httpAPI) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &loggingResponseWriter{ResponseWriter: w, status: http.StatusOK}
		api.service.Logger.Debugf("http start method=%s path=%s remote=%s", r.Method, r.URL.RequestURI(), r.RemoteAddr)
		next.ServeHTTP(recorder, r)
		api.service.Logger.Debugf("http done method=%s path=%s status=%d bytes=%d duration=%s", r.Method, r.URL.RequestURI(), recorder.status, recorder.bytes, time.Since(start))
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *loggingResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *loggingResponseWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	w.bytes += n
	return n, err
}

func (api httpAPI) learner(w http.ResponseWriter, r *http.Request, learnerID ID) {
	switch r.Method {
	case http.MethodPost:
		profile, err := api.service.CreateLearner(learnerID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, profile)
	case http.MethodGet:
		profile, err := api.service.Learner(learnerID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, profile)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) frontier(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	frontier, err := api.service.Frontier(learnerID, courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"frontier": frontier})
}

func (api httpAPI) reviews(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	reviews, err := api.service.DueReviews(learnerID, courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"due_reviews": reviews})
}

func (api httpAPI) queue(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var opts PlanQueueOptions
	if r.Body != nil && r.ContentLength != 0 {
		if err := readJSON(r, &opts); err != nil {
			writeError(w, err)
			return
		}
	}
	opts.LearnerID = learnerID
	opts.CourseID = courseID
	queue, err := api.service.PlanQueue(r.Context(), opts)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, queue)
}

func (api httpAPI) recent(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	queue, err := api.service.RecentQueue(learnerID, courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, queue)
}

func (api httpAPI) next(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	item, err := api.service.NextWorkItem(learnerID, courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (api httpAPI) progress(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var update WorkProgressUpdate
	if err := readJSON(r, &update); err != nil {
		writeError(w, err)
		return
	}
	update.LearnerID = learnerID
	update.CourseID = courseID
	if err := api.service.RecordWorkProgress(update); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (api httpAPI) answer(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var submission AnswerSubmission
	if err := readJSON(r, &submission); err != nil {
		writeError(w, err)
		return
	}
	submission.LearnerID = learnerID
	submission.CourseID = courseID
	result, err := api.service.SubmitAnswer(r.Context(), submission)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) ask(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var question TutorQuestion
	if err := readJSON(r, &question); err != nil {
		writeError(w, err)
		return
	}
	question.LearnerID = learnerID
	question.CourseID = courseID
	answer, err := api.service.AskTutor(r.Context(), question)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (api httpAPI) finish(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		SessionID ID        `json:"session_id,omitempty"`
		Item      QueueItem `json:"item"`
		Correct   int       `json:"correct"`
		Total     int       `json:"total"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	profile, err := api.service.FinishQueueItem(learnerID, courseID, payload.SessionID, payload.Item, payload.Correct, payload.Total)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
	api.generateQueueIfNeededAsync(learnerID, courseID)
}

func (api httpAPI) generateQueueIfNeededAsync(learnerID, courseID ID) {
	needed, err := api.service.QueueNeedsGeneration(learnerID, courseID)
	if err != nil {
		api.service.Logger.Warnf("background queue check failed learner=%s course=%s error=%v", learnerID, courseID, err)
		return
	}
	if !needed {
		return
	}
	api.service.Logger.Debugf("background queue generation scheduled learner=%s course=%s", learnerID, courseID)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		_, err := api.service.PlanQueue(ctx, PlanQueueOptions{LearnerID: learnerID, CourseID: courseID, MaxItems: 5})
		if err != nil {
			api.service.Logger.Warnf("background queue generation failed learner=%s course=%s error=%v", learnerID, courseID, err)
			return
		}
		api.service.Logger.Debugf("background queue generation completed learner=%s course=%s", learnerID, courseID)
	}()
}

func (api httpAPI) complete(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		SessionID ID  `json:"session_id,omitempty"`
		NodeID    ID  `json:"node_id"`
		Correct   int `json:"correct"`
		Total     int `json:"total"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	profile, err := api.service.RecordLessonCompleted(learnerID, courseID, payload.SessionID, payload.NodeID, payload.Correct, payload.Total)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (api httpAPI) fail(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		SessionID        ID     `json:"session_id,omitempty"`
		NodeID           ID     `json:"node_id"`
		KnowledgePointID ID     `json:"knowledge_point_id,omitempty"`
		Reason           string `json:"reason,omitempty"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	profile, err := api.service.RecordLessonFailed(learnerID, courseID, payload.SessionID, payload.NodeID, payload.KnowledgePointID, payload.Reason)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (api httpAPI) review(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		SessionID ID   `json:"session_id,omitempty"`
		NodeID    ID   `json:"node_id"`
		Correct   int  `json:"correct"`
		Total     int  `json:"total"`
		LookedUp  bool `json:"looked_up,omitempty"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	profile, err := api.service.RecordReviewCompleted(learnerID, courseID, payload.SessionID, payload.NodeID, payload.Correct, payload.Total, payload.LookedUp)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (api httpAPI) events(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	events, err := api.service.Events(ID(r.URL.Query().Get("learner")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (api httpAPI) learnerEvents(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	events, err := api.service.Events(learnerID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func RunHTTP(ctx context.Context, addr string, service Service) error {
	server := &http.Server{Addr: addr, Handler: NewHTTPHandler(service)}
	errc := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
			return
		}
		errc <- nil
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), defaultShutdownTimeout)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		return <-errc
	case err := <-errc:
		return err
	}
}

func readJSON(r *http.Request, out any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.UseNumber()
	return decoder.Decode(out)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}

func splitPath(path string) []string {
	raw := strings.Split(strings.Trim(path, "/"), "/")
	var parts []string
	for _, part := range raw {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}
