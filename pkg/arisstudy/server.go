package arisstudy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultShutdownTimeout   = 5 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
	defaultReadTimeout       = 30 * time.Second
	defaultWriteTimeout      = 15 * time.Minute
	defaultIdleTimeout       = 2 * time.Minute
	defaultMaxHeaderBytes    = 64 << 10
)

func NewHTTPHandler(service Service) http.Handler {
	return newHTTPHandler(service, "")
}

func NewHTTPHandlerWithFrontend(service Service, frontendDir string) http.Handler {
	return newHTTPHandler(service, frontendDir)
}

func newHTTPHandler(service Service, frontendDir string) http.Handler {
	routeFactory := func(routeService Service) http.Handler {
		return newHTTPRoutes(routeService, frontendDir)
	}
	mux := routeFactory(service)
	api := httpAPI{service: service, routeFactory: routeFactory}
	return api.logRequests(api.securityHeaders(api.protect(mux)))
}

func newHTTPRoutes(service Service, frontendDir string) http.Handler {
	mux := http.NewServeMux()
	api := httpAPI{service: service}
	mux.HandleFunc("/healthz", api.health)
	mux.HandleFunc("/runtime-config", api.runtimeConfig)
	mux.HandleFunc("/auth/login", api.login)
	mux.HandleFunc("/auth/register", api.register)
	mux.HandleFunc("/auth/session", api.authSession)
	mux.HandleFunc("/auth/logout", api.logout)
	mux.HandleFunc("/billing/status", api.billingStatus)
	mux.HandleFunc("/billing/checkout", api.billingCheckout)
	mux.HandleFunc("/billing/portal", api.billingPortal)
	mux.HandleFunc("/billing/webhook", api.billingWebhook)
	mux.HandleFunc("/debug/node", api.debugNode)
	mux.HandleFunc("/catalog", api.catalog)
	mux.HandleFunc("/courses", api.courses)
	mux.HandleFunc("/courses/", api.course)
	mux.HandleFunc("/works", api.works)
	mux.HandleFunc("/works/", api.work)
	mux.HandleFunc("/source-packets/", api.sourcePacket)
	mux.HandleFunc("/activities", api.activities)
	mux.HandleFunc("/reading-guides", api.readingGuides)
	mux.HandleFunc("/learners/", api.learners)
	mux.HandleFunc("/events", api.events)
	mux.HandleFunc("/analytics/content", api.contentAnalytics)
	mux.HandleFunc("/analytics/signals", api.contentSignals)
	mux.HandleFunc("/content-reports/", api.contentReport)
	mux.HandleFunc("/remediations/", api.remediationResolution)
	mux.HandleFunc("/admin/courses", api.adminCourses)
	mux.HandleFunc("/admin/courses/", api.adminCourse)
	mux.HandleFunc("/admin/learners", api.adminLearners)
	mux.HandleFunc("/admin/works", api.adminWorks)
	mux.HandleFunc("/admin/source-packets", api.adminSourcePackets)
	mux.HandleFunc("/admin/activities", api.adminActivities)
	mux.HandleFunc("/admin/reading-guides", api.adminReadingGuides)
	mux.HandleFunc("/admin/calibration", api.adminCalibration)
	mux.HandleFunc("/admin/assessment-evaluation", api.adminAssessmentEvaluation)
	mux.HandleFunc("/admin/calibration-cases", api.adminCalibrationCases)
	mux.HandleFunc("/admin/calibration-cases/", api.adminCalibrationCase)
	mux.HandleFunc("/admin/assessments/", api.adminAssessment)
	mux.HandleFunc("/admin/studies", api.adminStudies)
	mux.HandleFunc("/admin/studies/", api.adminStudy)
	mux.HandleFunc("/admin/launch-readiness", api.adminLaunchReadiness)
	mux.HandleFunc("/admin/fresh-item-jobs", api.adminFreshItemJobs)
	mux.HandleFunc("/admin/fresh-item-jobs/", api.adminFreshItemJob)
	if strings.TrimSpace(frontendDir) != "" {
		registerFrontendVendor(mux, frontendDir)
		mux.Handle("/", revalidatingFrontend(http.FileServer(http.Dir(frontendDir))))
	}
	return mux
}

// revalidatingFrontend prevents a development browser from combining source
// files from different revisions. Stable /src URLs are intentional while the
// Go server serves the unbuilt learner app, so every navigation must validate
// them instead of relying on heuristic freshness from Last-Modified.
func revalidatingFrontend(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func registerFrontendVendor(mux *http.ServeMux, frontendDir string) {
	packageDir := filepath.Clean(frontendDir)
	if filepath.Base(packageDir) == "dist" {
		packageDir = filepath.Dir(packageDir)
	}
	nodeModules := filepath.Clean(filepath.Join(packageDir, "..", "..", "node_modules"))
	for _, packageName := range []string{"@noble/hashes", "dompurify", "katex", "marked", "marked-katex-extension"} {
		urlPrefix := "/vendor/" + packageName + "/"
		root := filepath.Join(nodeModules, packageName)
		mux.Handle(urlPrefix, http.StripPrefix(urlPrefix, http.FileServer(http.Dir(root))))
	}
}

type httpAPI struct {
	service      Service
	routeFactory func(Service) http.Handler
}

func (api httpAPI) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (api httpAPI) runtimeConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	config := map[string]any{
		"debug_ui": api.service.DebugUI, "authentication_required": true,
		"fresh_item_runtime": api.service.FreshItems != nil,
	}
	billing := bypassBillingStatus()
	if api.service.Billing != nil {
		billing.Environment = api.service.Billing.config.Environment
		billing.Mode = api.service.Billing.config.Mode
	}
	config["billing"] = map[string]any{
		"environment": billing.Environment, "mode": billing.Mode,
		"introductory_price": billing.IntroductoryPrice,
	}
	if graphViewerURL := strings.TrimSpace(api.service.GraphViewerURL); graphViewerURL != "" {
		config["graph_viewer_url"] = graphViewerURL
	}
	writeJSON(w, http.StatusOK, config)
}

type loginRequest struct {
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"`
}

type authenticatedLearnerResponse struct {
	Username           string                 `json:"username"`
	LearnerID          ID                     `json:"learner_id"`
	OnboardingRequired bool                   `json:"onboarding_required"`
	Billing            *BillingStatusResponse `json:"billing,omitempty"`
}

func (api httpAPI) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	requireHTTPS := api.service.Sessions != nil && api.service.Sessions.secureCookies
	if !requestLoginOriginAllowed(r, requireHTTPS) {
		writeAuthError(w, http.StatusForbidden, errors.New("request origin is not allowed"))
		return
	}
	if api.service.Sessions == nil {
		writeAuthError(w, http.StatusServiceUnavailable, errors.New("password login is unavailable"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var input loginRequest
	if err := readJSON(r, &input); err != nil {
		writeAuthError(w, http.StatusBadRequest, errors.New("username and password_hash are required"))
		return
	}
	session, err := api.service.Sessions.Login(input.Username, input.PasswordHash, r.RemoteAddr, api.service.now())
	if err != nil {
		if errors.Is(err, ErrLoginBusy) {
			w.Header().Set("Retry-After", "1")
			writeAuthError(w, http.StatusServiceUnavailable, ErrLoginBusy)
			return
		}
		if errors.Is(err, ErrLoginRateLimited) {
			w.Header().Set("Retry-After", strconv.Itoa(int(loginFailureWindow/time.Second)))
			writeAuthError(w, http.StatusTooManyRequests, ErrLoginRateLimited)
			return
		}
		if !errors.Is(err, ErrInvalidCredentials) {
			api.service.Logger.Errorf("password login failed: %v", err)
		}
		writeAuthError(w, http.StatusUnauthorized, ErrInvalidCredentials)
		return
	}
	http.SetCookie(w, api.service.Sessions.Cookie(session))
	billing, err := api.billingForLearner(session.Principal.LearnerID)
	if err != nil {
		api.service.Logger.Errorf("load billing status after login: %v", err)
		writeAuthError(w, http.StatusInternalServerError, errors.New("could not load billing status"))
		return
	}
	writeJSON(w, http.StatusOK, authenticatedLearnerResponse{
		Username: session.Username, LearnerID: session.Principal.LearnerID,
		OnboardingRequired: session.OnboardingRequired,
		Billing:            &billing,
	})
}

func (api httpAPI) authSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !requestFetchMetadataAllowed(r) {
		writeAuthError(w, http.StatusForbidden, errors.New("browser request site is not allowed"))
		return
	}
	if api.service.Sessions == nil {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	account, err := api.service.Sessions.accountForRequest(r)
	if err != nil {
		if !errors.Is(err, ErrUnauthenticated) {
			api.service.Logger.Errorf("load authentication session: %v", err)
			writeAuthError(w, http.StatusInternalServerError, errors.New("could not load authentication session"))
			return
		}
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	principal := principalForAccount(account)
	if err := principal.Validate(); err != nil {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	billing, err := api.billingForLearner(account.LearnerID)
	if err != nil {
		api.service.Logger.Errorf("load authentication billing status: %v", err)
		writeAuthError(w, http.StatusInternalServerError, errors.New("could not load billing status"))
		return
	}
	writeJSON(w, http.StatusOK, authenticatedLearnerResponse{
		Username: account.Username, LearnerID: account.LearnerID,
		OnboardingRequired: account.OnboardingRequired,
		Billing:            &billing,
	})
}

func (api httpAPI) logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !requestOriginAllowed(r) {
		writeAuthError(w, http.StatusForbidden, errors.New("request origin is not allowed"))
		return
	}
	if api.service.Sessions != nil {
		if err := api.service.Sessions.Revoke(r); err != nil {
			api.service.Logger.Errorf("revoke authentication session: %v", err)
			writeAuthError(w, http.StatusInternalServerError, errors.New("could not end authentication session"))
			return
		}
		http.SetCookie(w, api.service.Sessions.ExpiredCookie())
	}
	w.WriteHeader(http.StatusNoContent)
}

func (api httpAPI) debugNode(w http.ResponseWriter, r *http.Request) {
	if !api.service.DebugUI {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	courseID := ID(strings.TrimSpace(r.URL.Query().Get("course")))
	nodeID := ID(strings.TrimSpace(r.URL.Query().Get("node")))
	if courseID == "" || nodeID == "" {
		writeError(w, errors.New("course and node are required"))
		return
	}
	course, err := api.service.Course(courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	graph, err := NewGraph(course)
	if err != nil {
		writeError(w, err)
		return
	}
	node, ok := graph.Nodes[nodeID]
	if !ok {
		writeError(w, fmt.Errorf("node %q not found", nodeID))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"course_id": courseID, "media_assets": course.MediaAssets, "node": node})
}

func (api httpAPI) catalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	courses, err := api.service.CourseCatalog()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, courses)
}

func (api httpAPI) courses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		courses, err := api.service.Courses()
		if err != nil {
			writeError(w, err)
			return
		}
		for index := range courses {
			courses[index] = learnerFacingCourse(courses[index])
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
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/courses/"))
	if len(parts) == 0 {
		writeError(w, errors.New("course id is required"))
		return
	}
	if len(parts) == 3 && parts[1] == "media" {
		api.courseMedia(w, r, ID(parts[0]), ID(parts[2]))
		return
	}
	if len(parts) == 2 && parts[1] == "capabilities" {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		capabilities, err := api.service.Capabilities(ID(parts[0]))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"capabilities": capabilities})
		return
	}
	if len(parts) != 1 {
		http.NotFound(w, r)
		return
	}
	id := ID(parts[0])
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	course, err := api.service.Course(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, learnerFacingCourse(course))
}

func (api httpAPI) adminCourses(w http.ResponseWriter, r *http.Request) {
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

func (api httpAPI) adminCourse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/admin/courses/"))
	if len(parts) != 1 {
		http.NotFound(w, r)
		return
	}
	course, err := api.service.Course(ID(parts[0]))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, course)
}

func (api httpAPI) adminLearners(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if api.service.Sessions == nil {
		writeAuthError(w, http.StatusServiceUnavailable, errors.New("password accounts are unavailable"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var input loginRequest
	if err := readJSON(r, &input); err != nil {
		writeAuthError(w, http.StatusBadRequest, errors.New("username and password_hash are required"))
		return
	}
	profile, err := api.service.Sessions.RegisterLearner(api.service, input.Username, input.PasswordHash)
	if err != nil {
		if errors.Is(err, ErrLoginBusy) {
			w.Header().Set("Retry-After", "1")
			writeAuthError(w, http.StatusServiceUnavailable, err)
			return
		}
		if errors.Is(err, ErrAccountExists) {
			writeAuthError(w, http.StatusConflict, err)
			return
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, authenticatedLearnerResponse{
		Username: strings.TrimSpace(input.Username), LearnerID: profile.LearnerID,
	})
}

func (api httpAPI) courseMedia(w http.ResponseWriter, r *http.Request, courseID, assetID ID) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	resolved, err := api.service.CourseMediaAsset(courseID, assetID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var content io.ReadSeeker
	var modified time.Time
	if resolved.SHA256 != "" {
		content = bytes.NewReader(resolved.Data)
		w.Header().Set("ETag", `"sha256-`+resolved.SHA256+`"`)
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		file, openErr := os.Open(resolved.Path)
		if openErr != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, statErr := file.Stat()
		if statErr != nil {
			http.NotFound(w, r)
			return
		}
		content = file
		modified = info.ModTime()
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	if resolved.Asset.MIMEType != "" {
		if mediaType, _, err := mime.ParseMediaType(resolved.Asset.MIMEType); err == nil {
			w.Header().Set("Content-Type", mediaType)
		}
	} else if mediaType := mime.TypeByExtension(filepath.Ext(resolved.Path)); mediaType != "" {
		w.Header().Set("Content-Type", mediaType)
	}
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if resolved.Asset.Kind == MediaInteractive {
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; media-src data: blob:; connect-src 'none'; frame-ancestors 'self'; base-uri 'none'; object-src 'none'")
	}
	http.ServeContent(w, r, filepath.Base(resolved.Path), modified, content)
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
	if len(parts) == 2 {
		switch parts[1] {
		case "events":
			api.learnerEvents(w, r, learnerID)
		case "evidence":
			api.learnerEvidence(w, r, learnerID)
		case "learning-contract":
			api.learningContract(w, r, learnerID)
		case "onboarding":
			api.onboarding(w, r, learnerID)
		case "today":
			api.today(w, r, learnerID)
		case "knowledge-map":
			api.knowledgeMap(w, r, learnerID)
		case "debrief":
			api.sessionDebrief(w, r, learnerID)
		case "weekly-outlook":
			api.weeklyOutlook(w, r, learnerID)
		case "ask":
			api.generalAsk(w, r, learnerID)
		case "activity-attempts":
			api.activityAttempts(w, r, learnerID)
		case "artifacts":
			api.artifacts(w, r, learnerID)
		case "dialogues":
			api.dialogues(w, r, learnerID)
		case "assessments":
			api.assessments(w, r, learnerID)
		case "reading-recommendations":
			api.readingRecommendations(w, r, learnerID)
		case "search":
			api.catalogSearch(w, r, learnerID)
		case "studies":
			api.learnerStudies(w, r, learnerID)
		default:
			writeError(w, fmt.Errorf("unknown learner route %q", r.URL.Path))
		}
		return
	}
	if len(parts) == 3 && parts[1] == "today" && parts[2] == "start" {
		api.startToday(w, r, learnerID)
		return
	}
	if len(parts) == 4 && parts[1] == "studies" {
		switch parts[3] {
		case "assign":
			api.assignLearnerStudy(w, r, learnerID, ID(parts[2]))
		case "withdraw":
			api.withdrawLearnerStudy(w, r, learnerID, ID(parts[2]))
		default:
			writeError(w, fmt.Errorf("unknown study route %q", r.URL.Path))
		}
		return
	}
	if len(parts) >= 3 {
		switch parts[1] {
		case "activity-attempts":
			api.activityAttempt(w, r, learnerID, ID(parts[2]), parts[3:])
			return
		case "artifacts":
			api.artifact(w, r, learnerID, ID(parts[2]), parts[3:])
			return
		case "dialogues":
			api.dialogue(w, r, learnerID, ID(parts[2]), parts[3:])
			return
		case "assessments":
			api.assessment(w, r, learnerID, ID(parts[2]), parts[3:])
			return
		}
	}
	if len(parts) == 4 && parts[1] == "studio" && parts[3] == "intervene" {
		api.studioIntervention(w, r, learnerID, ID(parts[2]))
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
		case "bet":
			api.lessonBet(w, r, learnerID, courseID)
		case "answer":
			api.answer(w, r, learnerID, courseID)
		case "assistance":
			api.assistance(w, r, learnerID, courseID)
		case "scaffold":
			api.problemScaffold(w, r, learnerID, courseID)
		case "debug-skip-problem":
			api.debugSkipProblem(w, r, learnerID, courseID)
		case "ask":
			api.ask(w, r, learnerID, courseID)
		case "report":
			api.report(w, r, learnerID, courseID)
		case "debug-review":
			api.debugReview(w, r, learnerID, courseID)
		case "diagnostic":
			api.diagnostic(w, r, learnerID, courseID)
		case "placement-report":
			api.placementReport(w, r, learnerID, courseID)
		case "finish":
			api.finish(w, r, learnerID, courseID)
		default:
			writeError(w, fmt.Errorf("unknown learner course route %q", parts[3]))
		}
		return
	}
	writeError(w, fmt.Errorf("unknown learner route %q", r.URL.Path))
}

func (api httpAPI) learningContract(w http.ResponseWriter, r *http.Request, learnerID ID) {
	switch r.Method {
	case http.MethodGet:
		profile, err := api.service.Learner(learnerID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, effectiveLearningContract(profile.LearningContract))
	case http.MethodPut:
		var update LearningContractUpdate
		if err := readJSON(r, &update); err != nil {
			writeError(w, err)
			return
		}
		contract, err := api.service.UpdateLearningContract(learnerID, update)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, contract)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) onboarding(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request CompleteOnboardingRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	result, err := api.service.CompleteOnboarding(learnerID, request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) today(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	minutes, err := queryInt(r, "minutes")
	if err != nil {
		writeError(w, err)
		return
	}
	plan, err := api.service.Today(learnerID, minutes)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (api httpAPI) startToday(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request TodayStartRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	result, err := api.service.StartTodayItem(learnerID, request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (api httpAPI) knowledgeMap(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	result, err := api.service.LearnerKnowledgeMap(learnerID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) sessionDebrief(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	result, err := api.service.SessionDebrief(learnerID, ID(strings.TrimSpace(r.URL.Query().Get("session"))))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) weeklyOutlook(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	result, err := api.service.WeeklyOutlook(learnerID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) placementReport(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	result, err := api.service.PlacementReport(learnerID, courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) learnerEvidence(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		writeError(w, err)
		return
	}
	observations, err := api.service.Evidence(learnerID, EvidenceFilter{
		CourseID: ID(r.URL.Query().Get("course")), ReleaseID: ID(r.URL.Query().Get("release")),
		CapabilityID: ID(r.URL.Query().Get("capability")), ActivityID: ID(r.URL.Query().Get("activity")),
		Limit: limit,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"observations": observations})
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
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
			return
		}
		profile, err := api.service.CreateLearnerInTenant(learnerID, principal.TenantID)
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
	reviews, err := api.service.DueCapabilities(learnerID, courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"due_capabilities": reviews})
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
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	item, err := api.service.NextWorkItem(learnerID, courseID)
	if err != nil {
		writeError(w, err)
		return
	}
	item.Node = learnerFacingNode(item.Node)
	item.Queue.AgentTrace = AgentTrace{}
	writeJSON(w, http.StatusOK, item)
	api.replenishQueueIfLowAsync(learnerID, courseID)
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

func (api httpAPI) lessonBet(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request StartLessonBetRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	request.LearnerID = learnerID
	request.CourseID = courseID
	work, err := api.service.StartLessonBet(request)
	if err != nil {
		writeError(w, err)
		return
	}
	work.Node = learnerFacingNode(work.Node)
	work.Queue.AgentTrace = AgentTrace{}
	writeJSON(w, http.StatusCreated, work)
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
	if submission.QueueID == "" {
		writeError(w, errors.New("queue_id is required for an active attempt"))
		return
	}
	result, err := api.service.SubmitAnswer(r.Context(), submission)
	if err != nil {
		writeError(w, err)
		return
	}
	result.AgentTrace = AgentTrace{}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) debugSkipProblem(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if !api.service.DebugUI {
		http.NotFound(w, r)
		return
	}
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
	result, err := api.service.DebugSkipProblem(submission)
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
	if question.QueueID == "" {
		writeError(w, errors.New("queue_id is required for attempt-scoped tutoring"))
		return
	}
	answer, err := api.service.AskTutor(r.Context(), question)
	if err != nil {
		writeError(w, err)
		return
	}
	answer.AgentTrace = AgentTrace{}
	writeJSON(w, http.StatusOK, answer)
}

func (api httpAPI) assistance(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request AssistanceRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	request.LearnerID = learnerID
	request.CourseID = courseID
	event, err := api.service.RecordAssistance(request, string(principal.Role)+":"+string(principal.ID))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, event)
}

func (api httpAPI) problemScaffold(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request ProblemScaffoldRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	result, err := api.service.GenerateProblemScaffold(
		r.Context(), learnerID, courseID, request, string(principal.Role)+":"+string(principal.ID),
	)
	if err != nil {
		writeError(w, err)
		return
	}
	result.AgentTrace = AgentTrace{}
	writeJSON(w, http.StatusOK, result)
}

func (api httpAPI) generalAsk(w http.ResponseWriter, r *http.Request, learnerID ID) {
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
	question.CourseID = ""
	question.SessionID = ""
	question.QueueID = ""
	question.NodeID = ""
	question.KnowledgePointID = ""
	question.ProblemID = ""
	question.ScreenIndex = 0
	answer, err := api.service.AskGeneralTutor(r.Context(), question)
	if err != nil {
		writeError(w, err)
		return
	}
	answer.AgentTrace = AgentTrace{}
	writeJSON(w, http.StatusOK, answer)
}

func learnerFacingNode(node LessonNode) LessonNode {
	node.KnowledgePoints = append([]KnowledgePoint(nil), node.KnowledgePoints...)
	for knowledgePointIndex := range node.KnowledgePoints {
		node.KnowledgePoints[knowledgePointIndex].Problems = append([]Problem(nil), node.KnowledgePoints[knowledgePointIndex].Problems...)
		for problemIndex := range node.KnowledgePoints[knowledgePointIndex].Problems {
			problem := &node.KnowledgePoints[knowledgePointIndex].Problems[problemIndex]
			problem.CorrectAnswer = ""
			problem.Rubric = ""
			problem.SampleAnswer = ""
		}
	}
	return node
}

func learnerFacingCourse(course Course) Course {
	course.Nodes = append([]LessonNode(nil), course.Nodes...)
	for index := range course.Nodes {
		course.Nodes[index] = learnerFacingNode(course.Nodes[index])
	}
	return course
}

func (api httpAPI) report(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var report PageReport
	if err := readJSON(r, &report); err != nil {
		writeError(w, err)
		return
	}
	report.LearnerID = learnerID
	report.CourseID = courseID
	reportID, err := api.service.ReportPageWithID(report)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"id": string(reportID), "status": "reported"})
}

func (api httpAPI) debugReview(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if !api.service.DebugUI {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		NodeID ID `json:"node_id"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	queue, err := api.service.StartDebugReviewNow(learnerID, courseID, payload.NodeID)
	if err != nil {
		writeError(w, err)
		return
	}
	queue.AgentTrace = AgentTrace{}
	writeJSON(w, http.StatusCreated, queue)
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
		LookedUp  bool      `json:"looked_up,omitempty"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	profile, err := api.service.FinishQueueItemWithEvidence(learnerID, courseID, payload.SessionID, payload.Item, FinishEvidence{Correct: payload.Correct, Total: payload.Total, LookedUp: payload.LookedUp, RequireStoredEvidence: true})
	if err != nil {
		writeError(w, err)
		return
	}
	if remaining, remainingErr := api.service.QueueRemaining(learnerID, courseID); remainingErr != nil {
		api.service.Logger.Warnf("queue floor check failed learner=%s course=%s error=%v", learnerID, courseID, remainingErr)
	} else if remaining == 0 {
		if _, floorErr := api.service.EnsureQueueFloor(learnerID, courseID); floorErr != nil {
			api.service.Logger.Warnf("local queue floor failed learner=%s course=%s error=%v", learnerID, courseID, floorErr)
		}
	}
	writeJSON(w, http.StatusOK, profile)
	api.replenishQueueIfLowAsync(learnerID, courseID)
}

func (api httpAPI) diagnostic(w http.ResponseWriter, r *http.Request, learnerID, courseID ID) {
	if r.Method == http.MethodDelete {
		profile, err := api.service.CancelDiagnostic(learnerID, courseID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, profile)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		MaxQuestions int `json:"max_questions,omitempty"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	queue, err := api.service.StartDiagnostic(learnerID, courseID, payload.MaxQuestions)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, queue)
}

func (api httpAPI) replenishQueueIfLowAsync(learnerID, courseID ID) {
	service := serviceWithoutIdempotencyOperation(api.service)
	needed, err := service.QueueNeedsReplenishment(learnerID, courseID)
	if err != nil {
		service.Logger.Warnf("background queue check failed learner=%s course=%s error=%v", learnerID, courseID, err)
		return
	}
	if !needed || !service.BeginQueueReplenishment(learnerID, courseID) {
		return
	}
	service.Logger.Debugf("background queue replenishment scheduled learner=%s course=%s", learnerID, courseID)
	go func() {
		defer service.EndQueueReplenishment(learnerID, courseID)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		_, err := service.ReplenishQueue(ctx, PlanQueueOptions{LearnerID: learnerID, CourseID: courseID, MaxItems: 5})
		if isPlannerQueueValidationError(err) {
			service.Logger.Warnf("background planner returned an invalid queue; retrying learner=%s course=%s error=%v", learnerID, courseID, err)
			_, err = service.ReplenishQueue(ctx, PlanQueueOptions{LearnerID: learnerID, CourseID: courseID, MaxItems: 5})
		}
		if err != nil {
			if isPlannerQueueValidationError(err) {
				if _, floorErr := service.EnsureQueueFloor(learnerID, courseID); floorErr == nil {
					service.Logger.Warnf("background planner returned invalid queues twice; retaining local queue learner=%s course=%s error=%v", learnerID, courseID, err)
					return
				}
			}
			service.Logger.Warnf("background queue replenishment failed learner=%s course=%s error=%v", learnerID, courseID, err)
			return
		}
		service.Logger.Debugf("background queue replenishment completed learner=%s course=%s", learnerID, courseID)
	}()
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

func (api httpAPI) contentAnalytics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	minExposures, err := queryInt(r, "min_exposures")
	if err != nil {
		writeError(w, err)
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		writeError(w, err)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	tenantID := principal.TenantID
	if principal.Role == RoleSystemAdmin {
		tenantID = ID(strings.TrimSpace(r.URL.Query().Get("tenant")))
	}
	metrics, err := api.service.ContentAnalytics(ContentAnalyticsFilter{
		TenantID: tenantID,
		CourseID: ID(r.URL.Query().Get("course")), NodeID: ID(r.URL.Query().Get("node")),
		KnowledgePointID: ID(r.URL.Query().Get("knowledge_point")), ProblemID: ID(r.URL.Query().Get("problem")),
		ContentVersion: r.URL.Query().Get("content_version"), MinExposures: minExposures, Limit: limit,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"metrics": metrics})
}

func (api httpAPI) contentSignals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		writeError(w, err)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	tenantID := principal.TenantID
	if principal.Role == RoleSystemAdmin {
		tenantID = ID(strings.TrimSpace(r.URL.Query().Get("tenant")))
	}
	signals, err := api.service.ContentSignals(ContentSignalFilter{
		TenantID: tenantID,
		Kind:     ContentSignalKind(r.URL.Query().Get("kind")), CourseID: ID(r.URL.Query().Get("course")),
		NodeID: ID(r.URL.Query().Get("node")), KnowledgePointID: ID(r.URL.Query().Get("knowledge_point")),
		ProblemID: ID(r.URL.Query().Get("problem")), Status: r.URL.Query().Get("status"),
		ContentVersion: r.URL.Query().Get("content_version"), Limit: limit,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"signals": signals})
}

func (api httpAPI) contentReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/content-reports/"))
	if len(parts) != 1 {
		writeError(w, errors.New("content report id is required"))
		return
	}
	var payload struct {
		Status     string `json:"status"`
		Resolution string `json:"resolution,omitempty"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	if principal.Role != RoleSystemAdmin {
		signals, err := api.service.ContentSignals(ContentSignalFilter{
			ID: ID(parts[0]), TenantID: principal.TenantID, Kind: ContentSignalProblemError, Limit: 1,
		})
		if err != nil {
			writeError(w, err)
			return
		}
		if len(signals) != 1 {
			writeAuthError(w, http.StatusForbidden, errors.New("principal cannot change another tenant's content report"))
			return
		}
	}
	if err := api.service.ChangeContentReportStatus(ID(parts[0]), payload.Status, payload.Resolution); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": parts[0], "status": strings.ToLower(strings.TrimSpace(payload.Status))})
}

func (api httpAPI) remediationResolution(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/remediations/"))
	if len(parts) != 2 || parts[1] != "resolution" {
		http.NotFound(w, r)
		return
	}
	var request RemediationResolutionRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	profile, err := api.service.Learner(request.LearnerID)
	if err != nil {
		writeError(w, err)
		return
	}
	if principal.Role != RoleSystemAdmin && profile.TenantID != principal.TenantID {
		writeAuthError(w, http.StatusForbidden, errors.New("principal cannot adjudicate another tenant"))
		return
	}
	remediation, err := api.service.ResolveRemediation(ID(parts[0]), request, principal.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, remediation)
}

func queryInt(r *http.Request, name string) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return value, nil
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

func RunHTTP(ctx context.Context, addr string, service Service, frontendDirs ...string) error {
	if service.FreshItems != nil {
		if err := service.FreshItems.Validate(); err != nil {
			return fmt.Errorf("fresh-item runtime configuration: %w", err)
		}
	}
	handler := NewHTTPHandler(service)
	if len(frontendDirs) > 0 && strings.TrimSpace(frontendDirs[0]) != "" {
		handler = NewHTTPHandlerWithFrontend(service, frontendDirs[0])
	}
	server := &http.Server{
		Addr: addr, Handler: handler,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		ReadTimeout:       defaultReadTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
		MaxHeaderBytes:    defaultMaxHeaderBytes,
	}
	workerCtx, stopWorker := context.WithCancel(ctx)
	assessmentWorkerDone := make(chan error, 1)
	if service.ActivityAssessor != nil {
		go func() {
			assessmentWorkerDone <- service.RunAssessmentWorker(workerCtx, "http-assessment-worker", 500*time.Millisecond)
		}()
	} else {
		close(assessmentWorkerDone)
	}
	freshItemWorkerDone := make(chan error, 1)
	if service.FreshItems != nil {
		go func() {
			freshItemWorkerDone <- service.RunFreshItemWorker(workerCtx, "http-fresh-item-worker", 500*time.Millisecond)
		}()
	} else {
		close(freshItemWorkerDone)
	}
	defer func() {
		stopWorker()
		if service.ActivityAssessor != nil {
			<-assessmentWorkerDone
		}
		if service.FreshItems != nil {
			<-freshItemWorkerDone
		}
		service.WaitForQueueReplenishments()
	}()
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
		stopWorker()
		return <-errc
	case err := <-errc:
		return err
	}
}

func readJSON(r *http.Request, out any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("request body contains trailing JSON values")
		}
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	writeJSONError(w, serviceErrorStatus(err), err)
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
