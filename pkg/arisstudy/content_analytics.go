package arisstudy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const legacyContentVersion = "legacy"

func contentContextKey(knowledgePointID, problemID ID) string {
	if problemID != "" {
		return "problem\x00" + string(knowledgePointID) + "\x00" + string(problemID)
	}
	if knowledgePointID != "" {
		return "knowledge_point\x00" + string(knowledgePointID)
	}
	return "node"
}

func servedContentMetadataKey(courseID, queueID, nodeID ID, contextKey string) string {
	return fmt.Sprintf("served_content\x00%s\x00%s\x00%s\x00%s", courseID, queueID, nodeID, contextKey)
}

func workSelectionMetadataKey(courseID, queueID, nodeID ID) string {
	return fmt.Sprintf("work_selection\x00%s\x00%s\x00%s", courseID, queueID, nodeID)
}

func clearWorkSelections(profile *LearnerProfile, courseID ID) {
	prefix := fmt.Sprintf("work_selection\x00%s\x00", courseID)
	for key := range profile.Metadata {
		if strings.HasPrefix(key, prefix) {
			delete(profile.Metadata, key)
		}
	}
}

func selectedProblemsFromNode(node LessonNode) []CompletedProblem {
	selected := make([]CompletedProblem, 0, problemCount(node))
	for _, knowledgePoint := range node.KnowledgePoints {
		for _, problem := range knowledgePoint.Problems {
			selected = append(selected, CompletedProblem{
				KnowledgePointID: knowledgePoint.ID,
				ProblemID:        problem.ID,
			})
		}
	}
	return selected
}

func sameProblemSelection(left, right []CompletedProblem) bool {
	if len(left) != len(right) {
		return false
	}
	counts := make(map[CompletedProblem]int, len(left))
	for _, selected := range left {
		counts[selected]++
	}
	for _, selected := range right {
		if counts[selected] == 0 {
			return false
		}
		counts[selected]--
	}
	return true
}

func workSelectionFromProfile(profile LearnerProfile, courseID, queueID, nodeID ID) ([]CompletedProblem, bool) {
	if queueID == "" {
		return nil, false
	}
	raw := stringFromAny(profile.Metadata[workSelectionMetadataKey(courseID, queueID, nodeID)])
	if raw == "" {
		return nil, false
	}
	var selected []CompletedProblem
	if err := json.Unmarshal([]byte(raw), &selected); err != nil {
		return nil, false
	}
	if selected == nil {
		selected = []CompletedProblem{}
	}
	return selected, true
}

func clearServedContent(profile *LearnerProfile, courseID, queueID ID, currentQueue bool) {
	coursePrefix := fmt.Sprintf("served_content\x00%s\x00", courseID)
	queuePrefix := fmt.Sprintf("%s%s\x00", coursePrefix, queueID)
	for key := range profile.Metadata {
		if !strings.HasPrefix(key, coursePrefix) {
			continue
		}
		if currentQueue {
			if strings.HasPrefix(key, queuePrefix) {
				delete(profile.Metadata, key)
			}
			continue
		}
		if !strings.HasPrefix(key, queuePrefix) {
			delete(profile.Metadata, key)
		}
	}
}

type contentMetricKey struct {
	courseID         ID
	nodeID           ID
	knowledgePointID ID
	problemID        ID
	version          string
}

type contentExposure struct {
	firstSuccess bool
	succeeded    bool
	attempts     int
}

type contentAccumulator struct {
	learners    map[ID]bool
	exposures   map[string]*contentExposure
	durationMS  int64
	timed       int
	hints       int
	tutorChats  int
	reports     int
	openReports int
	firstSeenAt time.Time
	lastSeenAt  time.Time
}

// ContentAnalytics aggregates outcomes by immutable content fingerprint. A
// prompt revision therefore creates a new row instead of changing the meaning
// of the historical row that preceded it.
func (s Store) ContentAnalytics(filter ContentAnalyticsFilter) ([]ContentMetric, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	accumulators := map[contentMetricKey]*contentAccumulator{}
	get := func(key contentMetricKey) *contentAccumulator {
		key.version = displayContentVersion(key.version)
		accumulator := accumulators[key]
		if accumulator == nil {
			accumulator = &contentAccumulator{learners: map[ID]bool{}, exposures: map[string]*contentExposure{}}
			accumulators[key] = accumulator
		}
		return accumulator
	}
	touch := func(accumulator *contentAccumulator, at time.Time) {
		if accumulator.firstSeenAt.IsZero() || at.Before(accumulator.firstSeenAt) {
			accumulator.firstSeenAt = at
		}
		if at.After(accumulator.lastSeenAt) {
			accumulator.lastSeenAt = at
		}
	}

	conditions, args := contentAnalyticsConditions(filter)
	rows, err := db.Query(`
		SELECT id, learner_id, course_id, session_id, queue_id, node_id,
			knowledge_point_id, problem_id, satisfactory, hint, duration_ms,
			content_version, created_at
		FROM problem_attempts
		WHERE evaluator <> 'debug-skip' AND `+strings.Join(conditions, " AND ")+`
		ORDER BY created_at, id`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var attemptID, learnerID, courseID, sessionID, queueID, nodeID, kpID, problemID ID
		var satisfactory int
		var hint, version, createdAt string
		var durationMS int64
		if err := rows.Scan(
			&attemptID, &learnerID, &courseID, &sessionID, &queueID, &nodeID,
			&kpID, &problemID, &satisfactory, &hint, &durationMS, &version, &createdAt,
		); err != nil {
			rows.Close()
			return nil, err
		}
		at, err := parseSQLTime(createdAt)
		if err != nil {
			rows.Close()
			return nil, err
		}
		key := contentMetricKey{courseID: courseID, nodeID: nodeID, knowledgePointID: kpID, problemID: problemID, version: version}
		accumulator := get(key)
		accumulator.learners[learnerID] = true
		exposureID := contentExposureID(learnerID, sessionID, queueID, attemptID)
		if queueID != "" || sessionID != "" {
			baseID := exposureID
			for sequence := 2; ; sequence++ {
				existing := accumulator.exposures[exposureID]
				if existing == nil || !existing.succeeded {
					break
				}
				exposureID = fmt.Sprintf("%s#%d", baseID, sequence)
			}
		}
		exposure := accumulator.exposures[exposureID]
		if exposure == nil {
			exposure = &contentExposure{firstSuccess: satisfactory != 0}
			accumulator.exposures[exposureID] = exposure
		}
		exposure.attempts++
		if satisfactory != 0 {
			exposure.succeeded = true
		}
		if strings.TrimSpace(hint) != "" {
			accumulator.hints++
		}
		if durationMS > 0 {
			accumulator.durationMS += durationMS
			accumulator.timed++
		}
		touch(accumulator, at)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	rows, err = db.Query(`
		SELECT learner_id, course_id, node_id, knowledge_point_id, problem_id,
			content_version, created_at
		FROM tutor_chats
		WHERE `+strings.Join(conditions, " AND ")+`
		ORDER BY created_at`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var learnerID, courseID, nodeID, kpID, problemID ID
		var version, createdAt string
		if err := rows.Scan(&learnerID, &courseID, &nodeID, &kpID, &problemID, &version, &createdAt); err != nil {
			rows.Close()
			return nil, err
		}
		at, err := parseSQLTime(createdAt)
		if err != nil {
			rows.Close()
			return nil, err
		}
		accumulator := get(contentMetricKey{courseID: courseID, nodeID: nodeID, knowledgePointID: kpID, problemID: problemID, version: version})
		accumulator.learners[learnerID] = true
		accumulator.tutorChats++
		touch(accumulator, at)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	rows, err = db.Query(`
		SELECT learner_id, course_id, node_id, knowledge_point_id, problem_id,
			content_version, status, created_at
		FROM content_reports
		WHERE `+strings.Join(conditions, " AND ")+`
		ORDER BY created_at`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var learnerID, courseID, nodeID, kpID, problemID ID
		var version, status, createdAt string
		if err := rows.Scan(&learnerID, &courseID, &nodeID, &kpID, &problemID, &version, &status, &createdAt); err != nil {
			rows.Close()
			return nil, err
		}
		at, err := parseSQLTime(createdAt)
		if err != nil {
			rows.Close()
			return nil, err
		}
		accumulator := get(contentMetricKey{courseID: courseID, nodeID: nodeID, knowledgePointID: kpID, problemID: problemID, version: version})
		accumulator.learners[learnerID] = true
		accumulator.reports++
		if status == "open" || status == "investigating" {
			accumulator.openReports++
		}
		touch(accumulator, at)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	metrics := make([]ContentMetric, 0, len(accumulators))
	for key, accumulator := range accumulators {
		metric := ContentMetric{
			CourseID: key.courseID, NodeID: key.nodeID, KnowledgePointID: key.knowledgePointID,
			ProblemID: key.problemID, ContentVersion: key.version, Learners: len(accumulator.learners),
			Exposures: len(accumulator.exposures), TutorChats: accumulator.tutorChats,
			Reports: accumulator.reports, OpenReports: accumulator.openReports,
			FirstSeenAt: accumulator.firstSeenAt, LastSeenAt: accumulator.lastSeenAt,
		}
		firstSuccesses, eventualSuccesses := 0, 0
		for _, exposure := range accumulator.exposures {
			metric.Attempts += exposure.attempts
			if exposure.firstSuccess {
				firstSuccesses++
			}
			if exposure.succeeded {
				eventualSuccesses++
			}
		}
		if metric.Exposures > 0 {
			metric.FirstAttemptSuccessRate = float64(firstSuccesses) / float64(metric.Exposures)
			metric.EventualSuccessRate = float64(eventualSuccesses) / float64(metric.Exposures)
			metric.AverageAttempts = float64(metric.Attempts) / float64(metric.Exposures)
		}
		if metric.Attempts > 0 {
			metric.HintRate = float64(accumulator.hints) / float64(metric.Attempts)
		}
		if accumulator.timed > 0 {
			metric.AverageDurationMS = accumulator.durationMS / int64(accumulator.timed)
		}
		metric.ReviewReasons = contentReviewReasons(metric)
		metric.NeedsReview = len(metric.ReviewReasons) > 0
		if metric.Exposures >= filter.MinExposures {
			metrics = append(metrics, metric)
		}
	}
	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].NeedsReview != metrics[j].NeedsReview {
			return metrics[i].NeedsReview
		}
		if metrics[i].OpenReports != metrics[j].OpenReports {
			return metrics[i].OpenReports > metrics[j].OpenReports
		}
		if metrics[i].Exposures != metrics[j].Exposures {
			return metrics[i].Exposures > metrics[j].Exposures
		}
		left := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%s", metrics[i].CourseID, metrics[i].NodeID, metrics[i].KnowledgePointID, metrics[i].ProblemID, metrics[i].ContentVersion)
		right := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%s", metrics[j].CourseID, metrics[j].NodeID, metrics[j].KnowledgePointID, metrics[j].ProblemID, metrics[j].ContentVersion)
		return left < right
	})
	limit := filter.Limit
	if limit <= 0 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}
	if len(metrics) > limit {
		metrics = metrics[:limit]
	}
	return metrics, nil
}

func contentAnalyticsConditions(filter ContentAnalyticsFilter) ([]string, []any) {
	conditions := []string{"1 = 1"}
	args := []any{}
	add := func(column string, value any) {
		conditions = append(conditions, column+" = ?")
		args = append(args, value)
	}
	if filter.TenantID != "" {
		conditions = append(conditions, "learner_id IN (SELECT id FROM learners WHERE tenant_id = ?)")
		args = append(args, filter.TenantID)
	}
	if filter.CourseID != "" {
		add("course_id", filter.CourseID)
	}
	if filter.NodeID != "" {
		add("node_id", filter.NodeID)
	}
	if filter.KnowledgePointID != "" {
		add("knowledge_point_id", filter.KnowledgePointID)
	}
	if filter.ProblemID != "" {
		add("problem_id", filter.ProblemID)
	}
	if filter.ContentVersion != "" {
		version := filter.ContentVersion
		if version == legacyContentVersion {
			version = ""
		}
		add("content_version", version)
	}
	return conditions, args
}

func contentExposureID(learnerID, sessionID, queueID, attemptID ID) string {
	if queueID != "" {
		return "queue:" + string(learnerID) + "\x00" + string(queueID)
	}
	if sessionID != "" {
		return "session:" + string(learnerID) + "\x00" + string(sessionID)
	}
	return "attempt:" + string(attemptID)
}

func displayContentVersion(version string) string {
	if strings.TrimSpace(version) == "" {
		return legacyContentVersion
	}
	return version
}

func contentReviewReasons(metric ContentMetric) []string {
	var reasons []string
	if metric.OpenReports > 0 {
		reasons = append(reasons, fmt.Sprintf("%d unresolved learner report(s)", metric.OpenReports))
	}
	if metric.Exposures >= 5 && metric.FirstAttemptSuccessRate < 0.35 {
		reasons = append(reasons, "first-attempt success below 35%")
	}
	if metric.Exposures >= 5 && metric.EventualSuccessRate < 0.70 {
		reasons = append(reasons, "eventual success below 70%")
	}
	if metric.Exposures >= 5 && metric.AverageAttempts > 2.5 {
		reasons = append(reasons, "more than 2.5 attempts per exposure")
	}
	if metric.Exposures >= 5 && float64(metric.TutorChats)/float64(metric.Exposures) > 0.40 {
		reasons = append(reasons, "tutor help requested in more than 40% of exposures")
	}
	return reasons
}

func (s Service) ContentAnalytics(filter ContentAnalyticsFilter) ([]ContentMetric, error) {
	if filter.MinExposures < 0 {
		return nil, errors.New("min_exposures cannot be negative")
	}
	return s.Store.ContentAnalytics(filter)
}

func (s Service) ContentSignals(filter ContentSignalFilter) ([]ContentSignal, error) {
	return s.Store.ContentSignals(filter)
}

func (s Service) ChangeContentReportStatus(reportID ID, status, resolution string) error {
	status = strings.ToLower(strings.TrimSpace(status))
	resolution = strings.TrimSpace(resolution)
	if reportID == "" {
		return errors.New("report id is required")
	}
	switch status {
	case "open", "investigating":
		if resolution != "" {
			return errors.New("resolution is only accepted for resolved or dismissed reports")
		}
	case "resolved", "dismissed":
		if resolution == "" {
			return fmt.Errorf("resolution is required when status is %s", status)
		}
	default:
		return errors.New("status must be open, investigating, resolved, or dismissed")
	}
	event, err := NewEvent(EventContentReportStatusChanged, "", "", "", "", ContentReportStatusChangedPayload{
		ReportID: reportID, Status: status, Resolution: resolution,
	})
	if err != nil {
		return err
	}
	return s.Store.AppendEvent(event)
}

func validContentReportTransition(from, to string) bool {
	if from == to {
		return true
	}
	switch from {
	case "open":
		return to == "investigating" || to == "resolved" || to == "dismissed"
	case "investigating":
		return to == "open" || to == "resolved" || to == "dismissed"
	case "resolved", "dismissed":
		return to == "open"
	default:
		return false
	}
}

func contentVersion(course Course, nodeID, knowledgePointID, problemID ID) (string, error) {
	var node *LessonNode
	for index := range course.Nodes {
		if course.Nodes[index].ID == nodeID {
			node = &course.Nodes[index]
			break
		}
	}
	if node == nil {
		return "", fmt.Errorf("node %q not found", nodeID)
	}
	var payload any
	if problemID != "" {
		_, knowledgePoint, problem, err := findProblem(course, nodeID, knowledgePointID, problemID)
		if err != nil {
			return "", err
		}
		payload = struct {
			CourseID            ID      `json:"course_id"`
			NodeID              ID      `json:"node_id"`
			KnowledgePointTitle string  `json:"knowledge_point_title"`
			Problem             Problem `json:"problem"`
		}{course.ID, nodeID, knowledgePoint.Title, problem}
	} else if knowledgePointID != "" {
		for _, knowledgePoint := range node.KnowledgePoints {
			if knowledgePoint.ID == knowledgePointID {
				// A knowledge-point context is the instructional presentation.
				// Problems are independently versioned so appending an immutable
				// generated case cannot invalidate a lesson already in progress.
				knowledgePoint.Problems = nil
				payload = struct {
					CourseID ID             `json:"course_id"`
					NodeID   ID             `json:"node_id"`
					Point    KnowledgePoint `json:"knowledge_point"`
				}{course.ID, nodeID, knowledgePoint}
				break
			}
		}
		if payload == nil {
			return "", fmt.Errorf("knowledge point %q not found in node %q", knowledgePointID, nodeID)
		}
	} else {
		lesson := *node
		lesson.KnowledgePoints = append([]KnowledgePoint(nil), node.KnowledgePoints...)
		for index := range lesson.KnowledgePoints {
			lesson.KnowledgePoints[index].Problems = nil
		}
		payload = struct {
			CourseID ID         `json:"course_id"`
			Node     LessonNode `json:"node"`
		}{course.ID, lesson}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return "sha256:" + hex.EncodeToString(digest[:]), nil
}

type versionedMediaAsset struct {
	Asset      MediaAsset `json:"asset"`
	FileSHA256 string     `json:"file_sha256"`
}

type cachedMediaDigest struct {
	size       int64
	modifiedAt int64
	digest     string
}

type contentVersionCache struct {
	mu    sync.Mutex
	files map[string]cachedMediaDigest
}

// servedContentVersion extends the graph-content fingerprint with the bytes of
// every media asset in scope. Replacing an interactive plot or image in place
// therefore creates a new analytics version even when its asset ID is stable.
func (s Service) servedContentVersion(course Course, nodeID, knowledgePointID, problemID ID) (string, error) {
	base, err := contentVersion(course, nodeID, knowledgePointID, problemID)
	if err != nil {
		return "", err
	}
	assetIDs, err := contentMediaAssetIDs(course, nodeID, knowledgePointID, problemID)
	if err != nil {
		return "", err
	}
	if len(assetIDs) == 0 {
		return base, nil
	}
	media := make([]versionedMediaAsset, 0, len(assetIDs))
	for _, assetID := range assetIDs {
		resolved, err := s.Store.ResolveMediaAsset(course.ID, assetID)
		if err != nil {
			return "", err
		}
		fileDigest, err := mediaFileDigest(s.contentVersions, resolved.Path)
		if err != nil {
			return "", err
		}
		media = append(media, versionedMediaAsset{Asset: resolved.Asset, FileSHA256: fileDigest})
	}
	encoded, err := json.Marshal(struct {
		Base  string                `json:"base"`
		Media []versionedMediaAsset `json:"media"`
	}{base, media})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return "sha256:" + hex.EncodeToString(digest[:]), nil
}

func (s Service) recordContentServed(learnerID ID, work WorkItem) (WorkItem, error) {
	course, err := s.Course(work.Queue.CourseID)
	if err != nil {
		return WorkItem{}, err
	}
	if err := validateQueueRelease(work.Queue, course); err != nil {
		return WorkItem{}, err
	}
	versions := map[string]string{}
	add := func(knowledgePointID, problemID ID) error {
		version, err := s.servedContentVersion(course, work.Item.NodeID, knowledgePointID, problemID)
		if err != nil {
			return err
		}
		versions[contentContextKey(knowledgePointID, problemID)] = version
		return nil
	}
	if err := add("", ""); err != nil {
		return WorkItem{}, err
	}
	for _, knowledgePoint := range work.Node.KnowledgePoints {
		if err := add(knowledgePoint.ID, ""); err != nil {
			return WorkItem{}, err
		}
		for _, problem := range knowledgePoint.Problems {
			if err := add(knowledgePoint.ID, problem.ID); err != nil {
				return WorkItem{}, err
			}
		}
	}
	payload := ContentServedPayload{QueueID: work.Queue.ID, Versions: versions}
	// A lesson bet is a temporary view over the ordinary queue item. It must
	// never replace the problem set frozen for the surrounding attempt.
	if work.LessonBet == nil {
		payload.FreezeSelection = true
		payload.SelectedProblems = selectedProblemsFromNode(work.Node)
	}
	event, err := NewEvent(EventContentServed, learnerID, work.Queue.CourseID, work.Queue.SessionID, work.Item.NodeID, payload)
	if err != nil {
		return WorkItem{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return WorkItem{}, err
	}
	if payload.FreezeSelection {
		profile, err := s.Learner(learnerID)
		if err != nil {
			return WorkItem{}, err
		}
		frozen, ok := workSelectionFromProfile(profile, work.Queue.CourseID, work.Queue.ID, work.Item.NodeID)
		if !ok {
			return WorkItem{}, errors.New("work selection changed while content was being served; reload the active queue")
		}
		if !sameProblemSelection(payload.SelectedProblems, frozen) {
			// A concurrent request won the first-serve race. Return and version
			// the canonical frozen set rather than showing work the answer gate
			// would reject.
			currentCourse, err := s.Course(work.Queue.CourseID)
			if err != nil {
				return WorkItem{}, err
			}
			graph, err := NewGraph(currentCourse)
			if err != nil {
				return WorkItem{}, err
			}
			node, exists := graph.Nodes[work.Item.NodeID]
			if !exists {
				return WorkItem{}, fmt.Errorf("node %q not found", work.Item.NodeID)
			}
			work.Node = sanitizeNodeForWork(problemsForSelectedProblems(node, frozen))
			if !sameProblemSelection(selectedProblemsFromNode(work.Node), frozen) {
				return WorkItem{}, errors.New("frozen work selection is no longer available in this course release")
			}
			work.MediaAssets = mediaAssetsForNode(currentCourse, work.Node)
			return s.recordContentServed(learnerID, work)
		}
	}
	work.ContentVersions = versions
	assistance, err := s.Store.AssistanceForAttempt(
		learnerID, work.Queue.CourseID, work.Queue.SessionID, work.Queue.ID, work.Item.NodeID,
	)
	if err != nil {
		return WorkItem{}, err
	}
	work.LookedUp, work.AssistanceCost = assistanceSummary(assistance)
	return work, nil
}

func servedContentVersionFromProfile(profile LearnerProfile, courseID, queueID, nodeID, knowledgePointID, problemID ID) (string, bool) {
	if queueID == "" {
		return "", false
	}
	value := stringFromAny(profile.Metadata[servedContentMetadataKey(
		courseID, queueID, nodeID, contentContextKey(knowledgePointID, problemID),
	)])
	return value, value != ""
}

func (s Service) actionContentVersion(profile LearnerProfile, course Course, queueID, nodeID, knowledgePointID, problemID ID) (string, error) {
	if queueID != "" {
		queue, ok := profile.Queues[course.ID]
		if !ok || queue.ID != queueID {
			return "", errors.New("content action does not belong to the active queue")
		}
		if err := validateQueueRelease(queue, course); err != nil {
			return "", err
		}
		if len(queueItemsForNode(queue, nodeID)) == 0 {
			return "", errors.New("content action node is not in the active queue")
		}
	}
	current, err := s.servedContentVersion(course, nodeID, knowledgePointID, problemID)
	if err != nil {
		return "", err
	}
	served, ok := servedContentVersionFromProfile(profile, course.ID, queueID, nodeID, knowledgePointID, problemID)
	if ok && served != current {
		return "", errors.New("course content changed after this page was served; reload the work item before continuing")
	}
	if ok {
		return served, nil
	}
	return current, nil
}

func mediaFileDigest(cache *contentVersionCache, path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if cache != nil {
		cache.mu.Lock()
		cached, ok := cache.files[path]
		cache.mu.Unlock()
		if ok && cached.size == info.Size() && cached.modifiedAt == info.ModTime().UnixNano() {
			return cached.digest, nil
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	_, copyErr := io.Copy(digest, file)
	closeErr := file.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	value := hex.EncodeToString(digest.Sum(nil))
	if cache != nil {
		cache.mu.Lock()
		if cache.files == nil {
			cache.files = map[string]cachedMediaDigest{}
		}
		cache.files[path] = cachedMediaDigest{size: info.Size(), modifiedAt: info.ModTime().UnixNano(), digest: value}
		cache.mu.Unlock()
	}
	return value, nil
}

func contentMediaAssetIDs(course Course, nodeID, knowledgePointID, problemID ID) ([]ID, error) {
	var node *LessonNode
	for index := range course.Nodes {
		if course.Nodes[index].ID == nodeID {
			node = &course.Nodes[index]
			break
		}
	}
	if node == nil {
		return nil, fmt.Errorf("node %q not found", nodeID)
	}
	assetIDs := map[ID]bool{}
	add := func(references []MediaReference) {
		for _, reference := range references {
			assetIDs[reference.AssetID] = true
		}
	}
	if problemID != "" {
		_, _, problem, err := findProblem(course, nodeID, knowledgePointID, problemID)
		if err != nil {
			return nil, err
		}
		add(problem.Media)
	} else if knowledgePointID != "" {
		found := false
		add(node.Media)
		for _, knowledgePoint := range node.KnowledgePoints {
			if knowledgePoint.ID != knowledgePointID {
				continue
			}
			found = true
			add(knowledgePoint.Media)
			for _, example := range knowledgePoint.ExampleMedia {
				add(example.Media)
			}
		}
		if !found {
			return nil, fmt.Errorf("knowledge point %q not found in node %q", knowledgePointID, nodeID)
		}
	} else {
		add(node.Media)
		for _, knowledgePoint := range node.KnowledgePoints {
			add(knowledgePoint.Media)
			for _, example := range knowledgePoint.ExampleMedia {
				add(example.Media)
			}
		}
	}
	assets := make(map[ID]MediaAsset, len(course.MediaAssets))
	for _, asset := range course.MediaAssets {
		assets[asset.ID] = asset
	}
	for changed := true; changed; {
		changed = false
		for assetID := range assetIDs {
			asset, ok := assets[assetID]
			if !ok {
				return nil, fmt.Errorf("media asset %q not found in course %q", assetID, course.ID)
			}
			for _, related := range []ID{asset.PosterAssetID, asset.FallbackAssetID} {
				if related != "" && !assetIDs[related] {
					assetIDs[related] = true
					changed = true
				}
			}
		}
	}
	ids := make([]ID, 0, len(assetIDs))
	for assetID := range assetIDs {
		ids = append(ids, assetID)
	}
	sortIDs(ids)
	return ids, nil
}

// Compile-time checks make an accidental analytics API omission visible near
// the implementation rather than later in an HTTP handler.
var _ interface {
	ContentAnalytics(ContentAnalyticsFilter) ([]ContentMetric, error)
	ContentSignals(ContentSignalFilter) ([]ContentSignal, error)
} = Store{}
