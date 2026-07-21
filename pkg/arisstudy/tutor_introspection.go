package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const TutorContextToolName = "inspect_learning_context"

type TutorContextView string

const (
	TutorContextProfile        TutorContextView = "profile"
	TutorContextCourseHistory  TutorContextView = "course_history"
	TutorContextFrontier       TutorContextView = "frontier"
	TutorContextCourseProgress TutorContextView = "course_progress"
	TutorContextPlanning       TutorContextView = "planning"
	TutorContextRecentEvents   TutorContextView = "recent_events"
	TutorContextCatalog        TutorContextView = "catalog"
	TutorContextCourseContent  TutorContextView = "course_content"
)

type TutorProfileSection string

const (
	TutorProfileSummary          TutorProfileSection = "summary"
	TutorProfileIdentity         TutorProfileSection = "identity"
	TutorProfileLearningContract TutorProfileSection = "learning_contract"
	TutorProfileCapabilities     TutorProfileSection = "capabilities"
	TutorProfileActivityProgress TutorProfileSection = "activity_progress"
	TutorProfileCurrentWork      TutorProfileSection = "current_work"
	TutorProfileNotes            TutorProfileSection = "notes"
	TutorProfileDiagnostics      TutorProfileSection = "diagnostics"
	TutorProfileRewards          TutorProfileSection = "rewards"
	TutorProfileMetadata         TutorProfileSection = "metadata"
	TutorProfileFull             TutorProfileSection = "full"
)

// TutorContextQuery selects one bounded, read-only projection. Learner identity
// is deliberately absent: the reader is already scoped to the authenticated
// learner that opened the tutor turn.
type TutorContextQuery struct {
	View             TutorContextView    `json:"view"`
	ProfileSection   TutorProfileSection `json:"profile_section,omitempty"`
	CourseID         ID                  `json:"course_id,omitempty"`
	NodeIDs          []ID                `json:"node_ids,omitempty"`
	Statuses         []string            `json:"statuses,omitempty"`
	EventTypes       []EventType         `json:"event_types,omitempty"`
	IncludePayload   bool                `json:"include_payload,omitempty"`
	Offset           int                 `json:"offset,omitempty"`
	Limit            int                 `json:"limit,omitempty"`
	RequestedMinutes int                 `json:"requested_minutes,omitempty"`
}

type TutorContextReader interface {
	ReadTutorContext(context.Context, TutorContextQuery) (TutorContextResult, error)
}

type TutorContextResult struct {
	View        TutorContextView  `json:"view"`
	GeneratedAt time.Time         `json:"generated_at"`
	Data        any               `json:"data"`
	Page        *TutorContextPage `json:"page,omitempty"`
}

type TutorContextPage struct {
	Offset     int  `json:"offset"`
	Limit      int  `json:"limit"`
	Returned   int  `json:"returned"`
	Total      int  `json:"total"`
	NextOffset *int `json:"next_offset,omitempty"`
}

type tutorCourseReference struct {
	ID              ID     `json:"id"`
	ReleaseID       ID     `json:"release_id,omitempty"`
	Title           string `json:"title"`
	Description     string `json:"description,omitempty"`
	Source          string `json:"source,omitempty"`
	NodeCount       int    `json:"node_count"`
	CapabilityCount int    `json:"capability_count"`
}

type tutorProfileSummaryData struct {
	LearnerID             ID               `json:"learner_id"`
	Interests             []string         `json:"interests,omitempty"`
	Constraints           []string         `json:"constraints,omitempty"`
	LearningContract      LearningContract `json:"learning_contract"`
	Rewards               RewardState      `json:"rewards"`
	ActiveCourseIDs       []ID             `json:"active_course_ids"`
	CapabilityCount       int              `json:"capability_count"`
	PlacementCount        int              `json:"placement_count"`
	ActivityProgressCount int              `json:"activity_progress_count"`
	OpenRemediationCount  int              `json:"open_remediation_count"`
	CompletedProblemCount int              `json:"completed_problem_count"`
}

type tutorQueueSummary struct {
	ID        ID          `json:"id"`
	CourseID  ID          `json:"course_id"`
	SessionID ID          `json:"session_id,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
	Items     []QueueItem `json:"items"`
}

type tutorCourseHistoryData struct {
	CatalogCourseCount int                       `json:"catalog_course_count"`
	StudiedCourseCount int                       `json:"studied_course_count"`
	Courses            []tutorCourseHistoryEntry `json:"courses"`
}

type tutorCourseHistoryEntry struct {
	Course                 tutorCourseReference `json:"course"`
	Studied                bool                 `json:"studied"`
	FirstStudiedAt         time.Time            `json:"first_studied_at,omitempty"`
	LastStudiedAt          time.Time            `json:"last_studied_at,omitempty"`
	LastActionAt           time.Time            `json:"last_action_at,omitempty"`
	EventCount             int                  `json:"event_count"`
	Sessions               int                  `json:"sessions"`
	ProblemAttempts        int                  `json:"problem_attempts"`
	SatisfactoryProblems   int                  `json:"satisfactory_problems"`
	SatisfactoryRate       float64              `json:"satisfactory_rate,omitempty"`
	LessonCompletions      int                  `json:"lesson_completions"`
	LessonFailures         int                  `json:"lesson_failures"`
	ReviewCompletions      int                  `json:"review_completions"`
	ReviewCorrect          int                  `json:"review_correct"`
	ReviewTotal            int                  `json:"review_total"`
	ActivityAttempts       int                  `json:"activity_attempts"`
	ActivityCompletions    int                  `json:"activity_completions"`
	ActivityFailures       int                  `json:"activity_failures"`
	CompletedProblems      int                  `json:"completed_problems"`
	EvidenceCount          int                  `json:"evidence_count"`
	CapabilityStatusCounts map[string]int       `json:"capability_status_counts"`
	FrontierCount          int                  `json:"frontier_count"`
	ActiveQueueItemCount   int                  `json:"active_queue_item_count"`
	DiagnosticStatus       string               `json:"diagnostic_status,omitempty"`
}

type tutorFrontierData struct {
	Course          tutorCourseReference `json:"course"`
	Frontier        []tutorFrontierNode  `json:"frontier"`
	DueCapabilities []tutorDueCapability `json:"due_capabilities"`
	ActiveQueue     *tutorQueueSummary   `json:"active_queue,omitempty"`
}

type tutorFrontierNode struct {
	Ref          NodeRef         `json:"ref"`
	Title        string          `json:"title"`
	Summary      string          `json:"summary,omitempty"`
	Tags         []string        `json:"tags,omitempty"`
	Capabilities []CapabilityRef `json:"capabilities"`
}

type tutorDueCapability struct {
	Ref          CapabilityRef `json:"ref"`
	Title        string        `json:"title"`
	Status       string        `json:"status"`
	NextReviewAt time.Time     `json:"next_review_at,omitempty"`
}

type tutorCourseProgressData struct {
	Course tutorCourseReference `json:"course"`
	Nodes  []KnowledgeMapNode   `json:"nodes"`
}

type tutorPlanningData struct {
	LearningContract LearningContract    `json:"learning_contract"`
	ActiveQueues     []tutorQueueSummary `json:"active_queues"`
	Today            *TodayPlan          `json:"today,omitempty"`
	WeeklyOutlook    *WeeklyOutlook      `json:"weekly_outlook,omitempty"`
	SnapshotOnly     bool                `json:"snapshot_only,omitempty"`
}

type tutorCatalogData struct {
	Courses []tutorCourseReference `json:"courses"`
}

type tutorCourseContentData struct {
	Course tutorCourseReference `json:"course"`
	Nodes  []LessonNode         `json:"nodes"`
}

type tutorRecentEventsData struct {
	Events []tutorEventRecord `json:"events"`
}

type tutorEventRecord struct {
	ID               ID        `json:"id"`
	Type             EventType `json:"type"`
	At               time.Time `json:"at"`
	CourseID         ID        `json:"course_id,omitempty"`
	SessionID        ID        `json:"session_id,omitempty"`
	NodeID           ID        `json:"node_id,omitempty"`
	Details          jsonMap   `json:"details,omitempty"`
	Payload          jsonMap   `json:"payload,omitempty"`
	PayloadBytes     int       `json:"payload_bytes,omitempty"`
	PayloadTruncated bool      `json:"payload_truncated,omitempty"`
}

type serviceTutorContextReader struct {
	service   Service
	learnerID ID
}

func newServiceTutorContextReader(service Service, learnerID ID) TutorContextReader {
	return serviceTutorContextReader{service: service, learnerID: learnerID}
}

func (reader serviceTutorContextReader) ReadTutorContext(ctx context.Context, query TutorContextQuery) (TutorContextResult, error) {
	if err := ctx.Err(); err != nil {
		return TutorContextResult{}, err
	}
	query, err := normalizeTutorContextQuery(query)
	if err != nil {
		return TutorContextResult{}, err
	}
	if query.View == TutorContextPlanning {
		return reader.readPlanning(query)
	}
	if query.View == TutorContextRecentEvents {
		if projected, ok := learnerProjectionFor(reader.service.Store); ok {
			page, pageErr := projected.LearnerEventsPage(reader.learnerID, learnerEventQuery{
				CourseID: query.CourseID, EventTypes: query.EventTypes, Offset: query.Offset, Limit: query.Limit,
			})
			if pageErr != nil {
				return TutorContextResult{}, pageErr
			}
			return tutorRecentEventsResult(reader.service.now(), query, page), nil
		}
	}
	snapshot := tutorContextSnapshot{now: reader.service.now()}
	switch query.View {
	case TutorContextProfile:
		snapshot.learner, err = reader.service.Learner(reader.learnerID)
	case TutorContextCourseHistory:
		snapshot.learner, err = reader.service.Learner(reader.learnerID)
		if err == nil {
			snapshot.courses, snapshot.curriculum, err = reader.service.curriculum()
		}
		if err == nil {
			if projected, ok := learnerProjectionFor(reader.service.Store); ok {
				snapshot.courseActivity, err = projected.LearnerCourseActivities(reader.learnerID)
			} else {
				snapshot.events, err = reader.service.Store.EventsForLearner(reader.learnerID)
				snapshot.courseActivity = summarizeLearnerCourseActivity(snapshot.events)
			}
		}
	case TutorContextFrontier, TutorContextCourseProgress:
		snapshot.learner, err = reader.service.Learner(reader.learnerID)
		if err == nil {
			snapshot.courses, snapshot.curriculum, err = reader.service.curriculum()
		}
	case TutorContextRecentEvents:
		snapshot.events, err = reader.service.Store.EventsForLearner(reader.learnerID)
	case TutorContextCatalog, TutorContextCourseContent:
		snapshot.courses, snapshot.curriculum, err = reader.service.curriculum()
	default:
		err = fmt.Errorf("unsupported tutor context view %q", query.View)
	}
	if err != nil {
		return TutorContextResult{}, err
	}
	return snapshot.readNormalized(query)
}

func (reader serviceTutorContextReader) readPlanning(query TutorContextQuery) (TutorContextResult, error) {
	learner, err := reader.service.Learner(reader.learnerID)
	if err != nil {
		return TutorContextResult{}, err
	}
	today, err := reader.service.Today(reader.learnerID, query.RequestedMinutes)
	if err != nil {
		return TutorContextResult{}, err
	}
	outlook, err := reader.service.WeeklyOutlook(reader.learnerID)
	if err != nil {
		return TutorContextResult{}, err
	}
	return TutorContextResult{
		View: TutorContextPlanning, GeneratedAt: reader.service.now(),
		Data: tutorPlanningData{
			LearningContract: learner.LearningContract,
			ActiveQueues:     tutorQueueSummaries(learner),
			Today:            &today,
			WeeklyOutlook:    &outlook,
		},
	}, nil
}

type snapshotTutorContextReader struct {
	snapshot tutorContextSnapshot
	err      error
}

func newSnapshotTutorContextReader(learner LearnerProfile, courses []Course, events []Event, now time.Time) TutorContextReader {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	courseMap := make(map[ID]Course, len(courses))
	for _, course := range courses {
		courseMap[course.ID] = course
	}
	filteredEvents := make([]Event, 0, len(events))
	for _, event := range events {
		if event.LearnerID == learner.LearnerID {
			filteredEvents = append(filteredEvents, event)
		}
	}
	curriculum, err := NewCurriculumGraph(courseMap)
	return snapshotTutorContextReader{
		snapshot: tutorContextSnapshot{
			learner: learner, courses: courseMap, curriculum: curriculum, events: filteredEvents,
			courseActivity: summarizeLearnerCourseActivity(filteredEvents), now: now.UTC(),
		},
		err: err,
	}
}

func (reader snapshotTutorContextReader) ReadTutorContext(ctx context.Context, query TutorContextQuery) (TutorContextResult, error) {
	if err := ctx.Err(); err != nil {
		return TutorContextResult{}, err
	}
	query, err := normalizeTutorContextQuery(query)
	if err != nil {
		return TutorContextResult{}, err
	}
	if reader.err != nil && (query.View == TutorContextFrontier || query.View == TutorContextCourseProgress || query.View == TutorContextCourseHistory) {
		return TutorContextResult{}, reader.err
	}
	if query.View == TutorContextPlanning {
		return TutorContextResult{
			View: TutorContextPlanning, GeneratedAt: reader.snapshot.now,
			Data: tutorPlanningData{
				LearningContract: reader.snapshot.learner.LearningContract,
				ActiveQueues:     tutorQueueSummaries(reader.snapshot.learner),
				SnapshotOnly:     true,
			},
		}, nil
	}
	return reader.snapshot.readNormalized(query)
}

type tutorContextSnapshot struct {
	learner        LearnerProfile
	courses        map[ID]Course
	curriculum     *CurriculumGraph
	events         []Event
	courseActivity map[ID]learnerCourseActivity
	now            time.Time
}

func (snapshot tutorContextSnapshot) readNormalized(query TutorContextQuery) (TutorContextResult, error) {
	result := TutorContextResult{View: query.View, GeneratedAt: snapshot.now}
	var err error
	switch query.View {
	case TutorContextProfile:
		result.Data, err = tutorProfileSectionData(snapshot.learner, query.ProfileSection)
	case TutorContextCourseHistory:
		result.Data, result.Page, err = snapshot.courseHistory(query)
	case TutorContextFrontier:
		result.Data, err = snapshot.frontier(query.CourseID)
	case TutorContextCourseProgress:
		result.Data, result.Page, err = snapshot.courseProgress(query)
	case TutorContextRecentEvents:
		result.Data, result.Page = snapshot.recentEvents(query)
	case TutorContextCatalog:
		result.Data, result.Page = snapshot.catalog(query)
	case TutorContextCourseContent:
		result.Data, result.Page, err = snapshot.courseContent(query)
	default:
		err = fmt.Errorf("unsupported tutor context view %q", query.View)
	}
	return result, err
}

func normalizeTutorContextQuery(query TutorContextQuery) (TutorContextQuery, error) {
	validViews := map[TutorContextView]bool{
		TutorContextProfile: true, TutorContextCourseHistory: true, TutorContextFrontier: true,
		TutorContextCourseProgress: true, TutorContextPlanning: true, TutorContextRecentEvents: true,
		TutorContextCatalog: true, TutorContextCourseContent: true,
	}
	if !validViews[query.View] {
		return query, fmt.Errorf("view must be one of profile, course_history, frontier, course_progress, planning, recent_events, catalog, or course_content")
	}
	if query.Offset < 0 {
		return query, errors.New("offset cannot be negative")
	}
	if len(query.NodeIDs) > 5 {
		return query, errors.New("node_ids cannot contain more than 5 nodes")
	}
	if len(query.Statuses) > 20 {
		return query, errors.New("statuses cannot contain more than 20 values")
	}
	if len(query.EventTypes) > 20 {
		return query, errors.New("event_types cannot contain more than 20 values")
	}
	if query.RequestedMinutes != 0 && (query.RequestedMinutes < 5 || query.RequestedMinutes > 240) {
		return query, errors.New("requested_minutes must be between 5 and 240")
	}
	if query.View == TutorContextProfile {
		if query.ProfileSection == "" {
			query.ProfileSection = TutorProfileSummary
		}
		validSections := map[TutorProfileSection]bool{
			TutorProfileSummary: true, TutorProfileIdentity: true, TutorProfileLearningContract: true,
			TutorProfileCapabilities: true, TutorProfileActivityProgress: true, TutorProfileCurrentWork: true,
			TutorProfileNotes: true, TutorProfileDiagnostics: true, TutorProfileRewards: true,
			TutorProfileMetadata: true, TutorProfileFull: true,
		}
		if !validSections[query.ProfileSection] {
			return query, fmt.Errorf("unsupported profile_section %q", query.ProfileSection)
		}
	}
	if (query.View == TutorContextFrontier || query.View == TutorContextCourseProgress || query.View == TutorContextCourseContent) && query.CourseID == "" {
		return query, fmt.Errorf("course_id is required for %s", query.View)
	}
	defaultLimit, maxLimit := 20, 50
	if query.View == TutorContextCourseContent {
		defaultLimit, maxLimit = 3, 5
	}
	if query.IncludePayload && query.View == TutorContextRecentEvents {
		maxLimit = 10
	}
	if query.Limit <= 0 {
		query.Limit = defaultLimit
	}
	if query.Limit > maxLimit {
		query.Limit = maxLimit
	}
	return query, nil
}

func tutorProfileSectionData(profile LearnerProfile, section TutorProfileSection) (any, error) {
	switch section {
	case TutorProfileSummary:
		activeCourses := make([]ID, 0, len(profile.Queues))
		for courseID := range profile.Queues {
			activeCourses = append(activeCourses, courseID)
		}
		sortIDs(activeCourses)
		openRemediations := 0
		for _, remediation := range profile.Remediations {
			if remediationIsUnresolved(remediation.Status) {
				openRemediations++
			}
		}
		return tutorProfileSummaryData{
			LearnerID: profile.LearnerID, Interests: profile.Interests, Constraints: profile.Constraints,
			LearningContract: profile.LearningContract, Rewards: profile.Rewards, ActiveCourseIDs: activeCourses,
			CapabilityCount: len(profile.CapabilityState), PlacementCount: len(profile.PlacementHypotheses),
			ActivityProgressCount: len(profile.ActivityProgress), OpenRemediationCount: openRemediations,
			CompletedProblemCount: len(profile.ProblemCompletions),
		}, nil
	case TutorProfileIdentity:
		return map[string]any{
			"learner_id": profile.LearnerID, "tenant_id": profile.TenantID,
			"interests": profile.Interests, "constraints": profile.Constraints,
		}, nil
	case TutorProfileLearningContract:
		return profile.LearningContract, nil
	case TutorProfileCapabilities:
		return map[string]any{
			"capability_state": profile.CapabilityState, "placement_hypotheses": profile.PlacementHypotheses,
		}, nil
	case TutorProfileActivityProgress:
		return profile.ActivityProgress, nil
	case TutorProfileCurrentWork:
		return map[string]any{
			"active_queues": tutorQueueSummaries(profile), "lesson_bets": profile.LessonBets,
			"remediations": profile.Remediations, "problem_completions": profile.ProblemCompletions,
		}, nil
	case TutorProfileNotes:
		return profile.Notes, nil
	case TutorProfileDiagnostics:
		return profile.Diagnostics, nil
	case TutorProfileRewards:
		return profile.Rewards, nil
	case TutorProfileMetadata:
		return profile.Metadata, nil
	case TutorProfileFull:
		return profile, nil
	default:
		return nil, fmt.Errorf("unsupported profile_section %q", section)
	}
}

func tutorQueueSummaries(profile LearnerProfile) []tutorQueueSummary {
	courseIDs := make([]ID, 0, len(profile.Queues))
	for courseID := range profile.Queues {
		courseIDs = append(courseIDs, courseID)
	}
	sortIDs(courseIDs)
	out := make([]tutorQueueSummary, 0, len(courseIDs))
	for _, courseID := range courseIDs {
		queue := profile.Queues[courseID]
		out = append(out, tutorQueueSummary{
			ID: queue.ID, CourseID: courseID, SessionID: queue.SessionID, CreatedAt: queue.CreatedAt,
			Items: append([]QueueItem(nil), queue.Items...),
		})
	}
	return out
}

func compactTutorCourse(course Course) tutorCourseReference {
	return tutorCourseReference{
		ID: course.ID, ReleaseID: course.ReleaseID, Title: course.Title, Description: course.Description,
		Source: course.Source, NodeCount: len(course.Nodes), CapabilityCount: len(course.Capabilities),
	}
}

func compactTutorCourses(courses []Course) []tutorCourseReference {
	out := make([]tutorCourseReference, 0, len(courses))
	for _, course := range courses {
		out = append(out, compactTutorCourse(course))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (snapshot tutorContextSnapshot) catalog(query TutorContextQuery) (tutorCatalogData, *TutorContextPage) {
	refs := make([]tutorCourseReference, 0, len(snapshot.courses))
	for _, course := range snapshot.courses {
		if query.CourseID != "" && course.ID != query.CourseID {
			continue
		}
		refs = append(refs, compactTutorCourse(course))
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].ID < refs[j].ID })
	pageRefs, page := paginateTutorValues(refs, query.Offset, query.Limit)
	return tutorCatalogData{Courses: pageRefs}, page
}

func (snapshot tutorContextSnapshot) courseContent(query TutorContextQuery) (tutorCourseContentData, *TutorContextPage, error) {
	course, ok := snapshot.courses[query.CourseID]
	if !ok {
		return tutorCourseContentData{}, nil, fmt.Errorf("course %q not found", query.CourseID)
	}
	nodeFilter := idSet(query.NodeIDs)
	nodes := make([]LessonNode, 0, len(course.Nodes))
	for _, node := range course.Nodes {
		if len(nodeFilter) > 0 && !nodeFilter[node.ID] {
			continue
		}
		nodes = append(nodes, lessonOnlyNode(node))
	}
	pageNodes, page := paginateTutorValues(nodes, query.Offset, query.Limit)
	return tutorCourseContentData{Course: compactTutorCourse(course), Nodes: pageNodes}, page, nil
}

func (snapshot tutorContextSnapshot) courseHistory(query TutorContextQuery) (tutorCourseHistoryData, *TutorContextPage, error) {
	if snapshot.curriculum == nil {
		return tutorCourseHistoryData{}, nil, errors.New("curriculum is unavailable")
	}
	if query.CourseID != "" {
		if _, ok := snapshot.courses[query.CourseID]; !ok {
			return tutorCourseHistoryData{}, nil, fmt.Errorf("course %q not found", query.CourseID)
		}
	}
	entries := make([]tutorCourseHistoryEntry, 0, len(snapshot.courses))
	studiedCount := 0
	for _, course := range snapshot.courses {
		entry := snapshot.courseHistoryEntry(course)
		if entry.Studied {
			studiedCount++
		}
		if query.CourseID != "" {
			if course.ID == query.CourseID {
				entries = append(entries, entry)
			}
			continue
		}
		if entry.Studied {
			entries = append(entries, entry)
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].LastStudiedAt.Equal(entries[j].LastStudiedAt) {
			return entries[i].Course.ID < entries[j].Course.ID
		}
		return entries[i].LastStudiedAt.After(entries[j].LastStudiedAt)
	})
	pageEntries, page := paginateTutorValues(entries, query.Offset, query.Limit)
	return tutorCourseHistoryData{
		CatalogCourseCount: len(snapshot.courses), StudiedCourseCount: studiedCount, Courses: pageEntries,
	}, page, nil
}

func (snapshot tutorContextSnapshot) courseHistoryEntry(course Course) tutorCourseHistoryEntry {
	entry := tutorCourseHistoryEntry{
		Course: compactTutorCourse(course), CapabilityStatusCounts: map[string]int{},
		FrontierCount: len(snapshot.curriculum.KnowledgeFrontier(snapshot.learner, course.ID)),
	}
	if queue, ok := snapshot.learner.Queues[course.ID]; ok {
		entry.ActiveQueueItemCount = len(queue.Items)
	}
	if diagnostic, ok := snapshot.learner.Diagnostics[course.ID]; ok {
		entry.DiagnosticStatus = diagnostic.Status
		entry.Studied = diagnostic.QuestionsAnswered > 0
	}
	for _, capability := range course.Capabilities {
		state := snapshot.learner.CapabilityState[capability.Ref.QualifiedID()]
		_, conditionallyPlaced := activePlacementHypothesis(snapshot.learner, capability.Ref)
		entry.CapabilityStatusCounts[capabilityMapStatus(state, conditionallyPlaced, snapshot.now)]++
		entry.EvidenceCount += state.EvidenceCount
		if state.EvidenceCount > 0 {
			entry.Studied = true
		}
		entry.LastStudiedAt = laterTime(entry.LastStudiedAt, state.LastObservedAt)
	}
	for _, progress := range snapshot.learner.ActivityProgress {
		if progress.CourseID != course.ID {
			continue
		}
		entry.ActivityAttempts += progress.Attempts
		entry.ActivityCompletions += progress.Completions
		entry.ActivityFailures += progress.Failures
		entry.LastStudiedAt = laterTime(entry.LastStudiedAt, progress.LastAttemptAt)
		entry.Studied = entry.Studied || progress.Attempts > 0
	}
	for _, completion := range snapshot.learner.ProblemCompletions {
		if completion.CourseID == course.ID {
			entry.CompletedProblems++
			entry.Studied = true
		}
	}
	activity := snapshot.courseActivity[course.ID]
	entry.FirstStudiedAt = activity.FirstStudiedAt
	entry.LastStudiedAt = laterTime(entry.LastStudiedAt, activity.LastStudiedAt)
	entry.LastActionAt = activity.LastActionAt
	entry.EventCount = activity.EventCount
	entry.Sessions = activity.Sessions
	entry.ProblemAttempts = activity.ProblemAttempts
	entry.SatisfactoryProblems = activity.SatisfactoryProblems
	entry.LessonCompletions = activity.LessonCompletions
	entry.LessonFailures = activity.LessonFailures
	entry.ReviewCompletions = activity.ReviewCompletions
	entry.ReviewCorrect = activity.ReviewCorrect
	entry.ReviewTotal = activity.ReviewTotal
	entry.Studied = entry.Studied || !activity.FirstStudiedAt.IsZero()
	if entry.ProblemAttempts > 0 {
		entry.SatisfactoryRate = float64(entry.SatisfactoryProblems) / float64(entry.ProblemAttempts)
	}
	return entry
}

func tutorLearningActivityEvent(eventType EventType) bool {
	switch eventType {
	case EventSessionStarted, EventContentServed, EventWorkProgressed, EventLessonBetStarted,
		EventProblemAnswered, EventLessonCompleted, EventLessonFailed, EventReviewCompleted,
		EventDiagnosticStarted, EventDiagnosticAnswered, EventDiagnosticCancelled,
		EventRemediationStarted, EventRemediationResolved, EventActivityAttemptStarted,
		EventActivityStageSubmitted, EventActivityAttemptCompleted, EventActivityAssessed:
		return true
	default:
		return false
	}
}

func summarizeLearnerCourseActivity(events []Event) map[ID]learnerCourseActivity {
	summaries := map[ID]learnerCourseActivity{}
	for _, event := range events {
		if event.LearnerID == "" || event.CourseID == "" {
			continue
		}
		summary := summaries[event.CourseID]
		summary.CourseID = event.CourseID
		summary.EventCount++
		summary.LastActionAt = laterTime(summary.LastActionAt, event.At)
		if tutorLearningActivityEvent(event.Type) {
			if summary.FirstStudiedAt.IsZero() || event.At.Before(summary.FirstStudiedAt) {
				summary.FirstStudiedAt = event.At
			}
			summary.LastStudiedAt = laterTime(summary.LastStudiedAt, event.At)
		}
		switch event.Type {
		case EventSessionStarted:
			summary.Sessions++
		case EventProblemAnswered:
			var payload ProblemAnsweredPayload
			if decodePayload(event.Payload, &payload) == nil {
				summary.ProblemAttempts++
				if payload.Satisfactory {
					summary.SatisfactoryProblems++
				}
			}
		case EventLessonCompleted:
			summary.LessonCompletions++
		case EventLessonFailed:
			summary.LessonFailures++
		case EventReviewCompleted:
			var payload ReviewCompletedPayload
			if decodePayload(event.Payload, &payload) == nil {
				summary.ReviewCompletions++
				summary.ReviewCorrect += payload.Correct
				summary.ReviewTotal += payload.Total
			}
		}
		summaries[event.CourseID] = summary
	}
	return summaries
}

func (snapshot tutorContextSnapshot) frontier(courseID ID) (tutorFrontierData, error) {
	if snapshot.curriculum == nil {
		return tutorFrontierData{}, errors.New("curriculum is unavailable")
	}
	course, ok := snapshot.courses[courseID]
	if !ok {
		return tutorFrontierData{}, fmt.Errorf("course %q not found", courseID)
	}
	frontierIDs := snapshot.curriculum.KnowledgeFrontier(snapshot.learner, courseID)
	sortIDs(frontierIDs)
	nodesByID := make(map[ID]LessonNode, len(course.Nodes))
	for _, node := range course.Nodes {
		nodesByID[node.ID] = node
	}
	data := tutorFrontierData{Course: compactTutorCourse(course), Frontier: []tutorFrontierNode{}, DueCapabilities: []tutorDueCapability{}}
	for _, nodeID := range frontierIDs {
		node := nodesByID[nodeID]
		definition, err := lessonActivityForNode(course, nodeID)
		if err != nil {
			return tutorFrontierData{}, err
		}
		data.Frontier = append(data.Frontier, tutorFrontierNode{
			Ref: NodeRef{CourseID: courseID, NodeID: nodeID}, Title: node.Title, Summary: node.Summary,
			Tags: append([]string(nil), node.Tags...), Capabilities: append([]CapabilityRef(nil), definition.CapabilityTargets...),
		})
	}
	capabilityByRef := map[CapabilityRef]Capability{}
	for _, capability := range course.Capabilities {
		capabilityByRef[capability.Ref] = capability
	}
	due := snapshot.curriculum.DueCapabilityRefs(snapshot.learner, courseID, snapshot.now)
	for _, reference := range due {
		state := snapshot.learner.CapabilityState[reference.QualifiedID()]
		_, placed := activePlacementHypothesis(snapshot.learner, reference)
		data.DueCapabilities = append(data.DueCapabilities, tutorDueCapability{
			Ref: reference, Title: capabilityByRef[reference].Title,
			Status: capabilityMapStatus(state, placed, snapshot.now), NextReviewAt: capabilityNextReviewAt(snapshot.learner, reference),
		})
	}
	if queue, active := snapshot.learner.Queues[courseID]; active {
		summary := tutorQueueSummary{ID: queue.ID, CourseID: courseID, SessionID: queue.SessionID, CreatedAt: queue.CreatedAt, Items: append([]QueueItem(nil), queue.Items...)}
		data.ActiveQueue = &summary
	}
	return data, nil
}

func (snapshot tutorContextSnapshot) courseProgress(query TutorContextQuery) (tutorCourseProgressData, *TutorContextPage, error) {
	if snapshot.curriculum == nil {
		return tutorCourseProgressData{}, nil, errors.New("curriculum is unavailable")
	}
	course, ok := snapshot.courses[query.CourseID]
	if !ok {
		return tutorCourseProgressData{}, nil, fmt.Errorf("course %q not found", query.CourseID)
	}
	knowledgeMap, err := learnerKnowledgeMapFrom(snapshot.learner.LearnerID, snapshot.learner, snapshot.courses, snapshot.curriculum, snapshot.now)
	if err != nil {
		return tutorCourseProgressData{}, nil, err
	}
	var mapped KnowledgeMapCourse
	for _, candidate := range knowledgeMap.Courses {
		if candidate.CourseID == query.CourseID {
			mapped = candidate
			break
		}
	}
	statusFilter := stringSet(query.Statuses)
	nodeFilter := idSet(query.NodeIDs)
	nodes := make([]KnowledgeMapNode, 0, len(mapped.Nodes))
	for _, node := range mapped.Nodes {
		if len(statusFilter) > 0 && !statusFilter[node.Status] {
			continue
		}
		if len(nodeFilter) > 0 && !nodeFilter[node.Ref.NodeID] {
			continue
		}
		nodes = append(nodes, node)
	}
	pageNodes, page := paginateTutorValues(nodes, query.Offset, query.Limit)
	return tutorCourseProgressData{Course: compactTutorCourse(course), Nodes: pageNodes}, page, nil
}

func (snapshot tutorContextSnapshot) recentEvents(query TutorContextQuery) (tutorRecentEventsData, *TutorContextPage) {
	typeFilter := make(map[EventType]bool, len(query.EventTypes))
	for _, eventType := range query.EventTypes {
		typeFilter[eventType] = true
	}
	events := append([]Event(nil), snapshot.events...)
	sort.Slice(events, func(i, j int) bool {
		if events[i].At.Equal(events[j].At) {
			return events[i].ID > events[j].ID
		}
		return events[i].At.After(events[j].At)
	})
	filtered := make([]Event, 0, len(events))
	for _, event := range events {
		if query.CourseID != "" && event.CourseID != query.CourseID {
			continue
		}
		if len(typeFilter) > 0 && !typeFilter[event.Type] {
			continue
		}
		filtered = append(filtered, event)
	}
	pageEvents, page := paginateTutorValues(filtered, query.Offset, query.Limit)
	return tutorRecentEventsData{Events: tutorEventRecords(pageEvents, query.IncludePayload)}, page
}

func tutorRecentEventsResult(now time.Time, query TutorContextQuery, projected learnerEventPage) TutorContextResult {
	page := &TutorContextPage{
		Offset: query.Offset, Limit: query.Limit, Returned: len(projected.Events), Total: projected.Total,
	}
	if next := query.Offset + len(projected.Events); next < projected.Total {
		page.NextOffset = &next
	}
	return TutorContextResult{
		View: TutorContextRecentEvents, GeneratedAt: now,
		Data: tutorRecentEventsData{Events: tutorEventRecords(projected.Events, query.IncludePayload)}, Page: page,
	}
}

func tutorEventRecords(events []Event, includePayload bool) []tutorEventRecord {
	records := make([]tutorEventRecord, 0, len(events))
	for _, event := range events {
		record := tutorEventRecord{
			ID: event.ID, Type: event.Type, At: event.At, CourseID: event.CourseID,
			SessionID: event.SessionID, NodeID: event.NodeID, Details: tutorEventDetails(event.Payload),
		}
		if includePayload {
			encoded, _ := json.Marshal(event.Payload)
			record.PayloadBytes = len(encoded)
			if len(encoded) <= 32*1024 {
				record.Payload = event.Payload
			} else {
				record.PayloadTruncated = true
			}
		}
		records = append(records, record)
	}
	return records
}

func tutorEventDetails(payload jsonMap) jsonMap {
	if len(payload) == 0 {
		return nil
	}
	keys := []string{
		"queue_id", "knowledge_point_id", "problem_id", "satisfactory", "evaluator", "duration_ms",
		"content_version", "practice_mode", "correct", "total", "attempts", "mistakes", "looked_up",
		"screen_index", "reason", "remediation_id", "status", "kind", "target", "operation",
		"questions_answered", "max_questions", "next_action", "resolution_kind",
	}
	details := jsonMap{}
	for _, key := range keys {
		if value, ok := payload[key]; ok {
			details[key] = value
		}
	}
	if len(details) == 0 {
		return nil
	}
	return details
}

func paginateTutorValues[T any](values []T, offset, limit int) ([]T, *TutorContextPage) {
	total := len(values)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := &TutorContextPage{Offset: offset, Limit: limit, Returned: end - offset, Total: total}
	if end < total {
		next := end
		page.NextOffset = &next
	}
	return values[offset:end], page
}

func idSet(values []ID) map[ID]bool {
	out := make(map[ID]bool, len(values))
	for _, value := range values {
		if value != "" {
			out[value] = true
		}
	}
	return out
}

func stringSet(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			out[value] = true
		}
	}
	return out
}

func laterTime(left, right time.Time) time.Time {
	if right.After(left) {
		return right
	}
	return left
}
