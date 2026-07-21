package arisstudy

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

const ReadingRecommendationPolicyVersion = "reading-next-work-v1"

func (s Service) PublishReadingGuide(guide ReadingGuide) (ReadingGuide, error) {
	work, err := s.Store.Work(guide.WorkID)
	if err != nil {
		return ReadingGuide{}, err
	}
	edition, err := s.Store.Edition(guide.EditionID)
	if err != nil {
		return ReadingGuide{}, err
	}
	if edition.WorkID != work.ID {
		return ReadingGuide{}, errors.New("reading guide edition does not belong to its work")
	}
	segments, err := s.Store.Segments(edition.ID)
	if err != nil {
		return ReadingGuide{}, err
	}
	packet, err := s.Store.SourcePacket(guide.SourcePacketID)
	if err != nil {
		return ReadingGuide{}, err
	}
	definition, err := guide.Prepare(WorkPublication{Work: work, Edition: edition, Segments: segments}, packet, s.now())
	if err != nil {
		return ReadingGuide{}, err
	}
	if err := s.validateReadingGuidePlacement(guide); err != nil {
		return ReadingGuide{}, err
	}
	if err := definition.Validate(); err != nil {
		return ReadingGuide{}, err
	}
	if err := s.validateActivityCapabilityContract(definition); err != nil {
		return ReadingGuide{}, err
	}
	if err := s.Store.PublishReadingGuide(guide, definition); err != nil {
		return ReadingGuide{}, err
	}
	return guide, nil
}

func (s Service) validateReadingGuidePlacement(guide ReadingGuide) error {
	if guide.CourseID != "" {
		releaseID, err := s.Store.CourseReleaseID(guide.CourseID)
		if err != nil {
			return err
		}
		if guide.ReleaseID != releaseID {
			return fmt.Errorf("reading guide release %q does not match current immutable release %q", guide.ReleaseID, releaseID)
		}
		course, err := s.Course(guide.CourseID)
		if err != nil {
			return err
		}
		foundNode := false
		for _, node := range course.Nodes {
			if node.ID == guide.NodeID {
				foundNode = true
				break
			}
		}
		if !foundNode {
			return fmt.Errorf("reading guide node %q is not in course %q", guide.NodeID, guide.CourseID)
		}
	} else if guide.ReleaseID != "" || guide.NodeID != "" {
		return errors.New("reading guide course, release, and node placement must be supplied together")
	}

	refs := append(append([]CapabilityRef(nil), guide.CapabilityTargets...), guide.PrerequisiteCapabilities...)
	for _, criterion := range guide.Rubric.Criteria {
		if criterion.Capability.CourseID != "" {
			refs = append(refs, criterion.Capability)
		}
	}
	if len(refs) == 0 {
		return nil
	}
	if guide.CourseID == "" || guide.NodeID == "" {
		return errors.New("a reading guide with capability evidence requires course and node placement")
	}
	known, err := s.availableCapabilityRefs()
	if err != nil {
		return err
	}
	for _, reference := range refs {
		if err := validateCapabilityRef(reference); err != nil {
			return err
		}
		if !known[reference.QualifiedID()] {
			return fmt.Errorf("reading guide references unavailable capability %q", reference.QualifiedID())
		}
	}
	return nil
}

func (s Service) availableCapabilityRefs() (map[string]bool, error) {
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for courseID := range courses {
		capabilities, capabilityErr := s.Capabilities(courseID)
		if capabilityErr != nil {
			return nil, capabilityErr
		}
		for _, capability := range capabilities {
			known[capability.Ref.QualifiedID()] = true
		}
	}
	return known, nil
}

func (s Service) ReadingGuides() ([]ReadingGuide, error) {
	return s.Store.ReadingGuides()
}

func (s Service) AskReadingTutor(ctx context.Context, learnerID, attemptID ID, question TutorQuestion) (TutorAnswer, error) {
	if s.Tutor == nil {
		return TutorAnswer{}, errors.New("tutor is not configured")
	}
	if learnerID == "" || attemptID == "" {
		return TutorAnswer{}, errors.New("learner_id and attempt_id are required")
	}
	if strings.TrimSpace(question.Question) == "" {
		return TutorAnswer{}, errors.New("question is required")
	}
	requestKind := strings.ToLower(strings.TrimSpace(question.RequestKind))
	if requestKind == "" {
		requestKind = "question"
	}
	if requestKind != "question" && requestKind != "feedback" {
		return TutorAnswer{}, errors.New("reading tutor request_kind must be question or feedback")
	}
	question.Response = strings.TrimSpace(question.Response)
	if requestKind == "feedback" && question.Response == "" {
		return TutorAnswer{}, errors.New("a checkpoint response is required for reading feedback")
	}
	if len([]rune(question.Response)) > 20_000 {
		return TutorAnswer{}, errors.New("reading feedback response exceeds 20000 characters")
	}

	attempt, _, err := s.ActivityAttempt(learnerID, attemptID)
	if err != nil {
		return TutorAnswer{}, err
	}
	if attempt.Definition.Kind != ActivityReading || attempt.Status != AttemptActive ||
		attempt.CurrentStageIndex < 0 || attempt.CurrentStageIndex >= len(attempt.Definition.Stages) {
		return TutorAnswer{}, errors.New("reading tutor requires an active guided-reading stage")
	}
	stage := attempt.Definition.Stages[attempt.CurrentStageIndex]
	questionAllowed := requestKind == "question" && !stage.Independent && !stage.ClosedBook && (stage.Kind == StageOrient || stage.Kind == StageAttempt)
	feedbackAllowed := requestKind == "feedback" && !stage.ClosedBook && (stage.Kind == StageAttempt || stage.Kind == StageReflect)
	if !questionAllowed && !feedbackAllowed {
		return TutorAnswer{}, errors.New("reading tutor pauses during independent responses")
	}
	if question.StageID != "" && question.StageID != stage.ID {
		return TutorAnswer{}, fmt.Errorf("reading tutor expected stage %q, got %q", stage.ID, question.StageID)
	}
	guide, err := s.Store.ReadingGuideByActivity(attempt.ActivityID, attempt.ActivityVersion)
	if err != nil {
		return TutorAnswer{}, err
	}
	if attempt.CurrentStageIndex >= len(guide.Steps) {
		return TutorAnswer{}, errors.New("reading guide has no current step")
	}
	step := guide.Steps[attempt.CurrentStageIndex]
	access, err := s.ActivitySourcePacket(learnerID, attempt.ID)
	if err != nil {
		return TutorAnswer{}, err
	}
	if !access.Available || access.Packet == nil {
		return TutorAnswer{}, errors.New("reading tutor cannot access text during this stage")
	}
	if len(question.Citations) > 100 {
		return TutorAnswer{}, errors.New("reading feedback cannot include more than 100 citations")
	}
	if len(question.Citations) > 0 {
		if requestKind != "feedback" {
			return TutorAnswer{}, errors.New("reading citations are only accepted with feedback requests")
		}
		if err := s.validateStageCitations(learnerID, attempt, question.Citations); err != nil {
			return TutorAnswer{}, err
		}
	}

	pageIndex := question.PageIndex
	var page *TutorReadingPage
	if question.SegmentID != "" {
		found := false
		for index, segment := range access.Packet.Segments {
			if segment.ID != question.SegmentID {
				continue
			}
			found = true
			pageIndex = index
			page = &TutorReadingPage{SegmentID: segment.ID, Locator: segment.StableLocator, Title: segment.Title, Body: segment.Body}
			break
		}
		if !found {
			return TutorAnswer{}, fmt.Errorf("reading page %q is not visible in the current stage", question.SegmentID)
		}
	} else if len(access.Packet.Segments) > 0 {
		if pageIndex < 0 || pageIndex >= len(access.Packet.Segments) {
			pageIndex = len(access.Packet.Segments) - 1
		}
		segment := access.Packet.Segments[pageIndex]
		page = &TutorReadingPage{SegmentID: segment.ID, Locator: segment.StableLocator, Title: segment.Title, Body: segment.Body}
	}

	selectedAnnotations := map[ID]bool{}
	citedSegments := map[ID]bool{}
	for _, citation := range question.Citations {
		citedSegments[citation.SegmentID] = true
		if citation.AnnotationID != "" {
			selectedAnnotations[citation.AnnotationID] = true
		}
	}
	var citedPages []TutorReadingPage
	for _, segment := range access.Packet.Segments {
		if citedSegments[segment.ID] {
			citedPages = append(citedPages, TutorReadingPage{
				SegmentID: segment.ID, Locator: segment.StableLocator, Title: segment.Title, Body: segment.Body,
			})
		}
	}
	var readingAnnotations []TutorReadingAnnotation
	annotations, annotationErr := s.Store.ReadingAnnotations(learnerID, attempt.ID)
	if annotationErr != nil {
		return TutorAnswer{}, annotationErr
	}
	visibleSegments := make(map[ID]Segment, len(access.Packet.Segments))
	for _, segment := range access.Packet.Segments {
		visibleSegments[segment.ID] = segment
	}
	for _, annotation := range annotations {
		segment, visible := visibleSegments[annotation.SegmentID]
		if !visible {
			continue
		}
		selected := selectedAnnotations[annotation.ID]
		currentPageAnnotation := len(selectedAnnotations) == 0 && page != nil &&
			annotation.StepID == step.ID && annotation.SegmentID == page.SegmentID
		if !selected && !currentPageAnnotation {
			continue
		}
		pageRunes := []rune(segment.Body)
		if annotation.StartOffset < 0 || annotation.EndOffset > len(pageRunes) || annotation.EndOffset <= annotation.StartOffset {
			continue
		}
		readingAnnotations = append(readingAnnotations, TutorReadingAnnotation{
			AnnotationID: annotation.ID, SegmentID: annotation.SegmentID, Locator: annotation.Locator,
			StartOffset: annotation.StartOffset, EndOffset: annotation.EndOffset,
			Kind: annotation.Kind, Quote: string(pageRunes[annotation.StartOffset:annotation.EndOffset]), Body: annotation.Body,
		})
	}

	learner, err := s.Learner(learnerID)
	if err != nil {
		return TutorAnswer{}, err
	}
	var course Course
	if attempt.CourseID != "" {
		course, err = s.Course(attempt.CourseID)
		if err != nil {
			return TutorAnswer{}, err
		}
	}
	question.LearnerID = learnerID
	question.CourseID = attempt.CourseID
	question.AttemptID = attempt.ID
	question.SessionID = attempt.SessionID
	question.StageID = stage.ID
	question.PageIndex = pageIndex
	question.RequestKind = requestKind
	question.Conversation = normalizedTutorConversation(question.Conversation)
	reading := &TutorReadingContext{
		AttemptID: attempt.ID, ActivityID: attempt.ActivityID, ActivityVersion: attempt.ActivityVersion,
		ActivityTitle: attempt.Definition.Title, GuideID: guide.ID, GuideVersion: guide.Version,
		Step: step, PageIndex: pageIndex, VisiblePages: len(access.Packet.Segments),
		WithheldPages: access.Packet.WithheldCount, Page: page, CitedPages: citedPages,
		Citations: append([]Citation(nil), question.Citations...), Annotations: readingAnnotations,
	}
	s.Logger.Debugf("reading tutor question start learner=%s attempt=%s stage=%s page=%d kind=%s", learnerID, attempt.ID, stage.ID, pageIndex, requestKind)
	answer, err := s.Tutor.AskTutor(ctx, TutorRequest{
		Course: course, Reading: reading, Learner: learner, Question: question,
		Introspection: newServiceTutorContextReader(s, learnerID),
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	event, err := NewEvent(EventTutorAsked, learnerID, attempt.CourseID, attempt.SessionID, attempt.Definition.NodeID, TutorAskedPayload{
		Question: question.Question, Answer: answer.Answer, ScreenIndex: pageIndex, Tutor: answer.Tutor,
	})
	if err != nil {
		return TutorAnswer{}, err
	}
	if err := s.Store.AppendEvent(event); err != nil {
		return TutorAnswer{}, err
	}
	s.Logger.Debugf("event appended type=%s learner=%s attempt=%s stage=%s tutor=%s", event.Type, learnerID, attempt.ID, stage.ID, answer.Tutor)
	return answer, nil
}

func (s Service) readingSourcePacket(attempt ActivityAttempt, view SourcePacketView) (SourcePacketView, error) {
	guide, err := s.Store.ReadingGuideByActivity(attempt.ActivityID, attempt.ActivityVersion)
	if err != nil {
		return SourcePacketView{}, err
	}
	allowed := map[ID]bool{}
	if attempt.CurrentStageIndex >= len(guide.Steps) {
		for _, step := range guide.Steps {
			if step.Phase == ReadingDuring {
				for _, segmentID := range step.SegmentIDs {
					allowed[segmentID] = true
				}
			}
		}
	} else {
		for index, step := range guide.Steps {
			if index > attempt.CurrentStageIndex {
				break
			}
			if step.Phase == ReadingDuring {
				for _, segmentID := range step.SegmentIDs {
					allowed[segmentID] = true
				}
			}
		}
	}
	visible := make([]Segment, 0, len(allowed))
	for _, segment := range view.Segments {
		if allowed[segment.ID] {
			visible = append(visible, segment)
		}
	}
	view.WithheldCount += len(view.Segments) - len(visible)
	view.Segments = visible
	return view, nil
}

func (s Service) AddReadingAnnotation(learnerID, attemptID ID, request AddReadingAnnotationRequest) (ReadingAnnotation, error) {
	attempt, _, err := s.ActivityAttempt(learnerID, attemptID)
	if err != nil {
		return ReadingAnnotation{}, err
	}
	if attempt.Definition.Kind != ActivityReading || attempt.Status != AttemptActive ||
		attempt.CurrentStageIndex < 0 || attempt.CurrentStageIndex >= len(attempt.Definition.Stages) {
		return ReadingAnnotation{}, errors.New("annotations require an active reading stage")
	}
	stage := attempt.Definition.Stages[attempt.CurrentStageIndex]
	if stage.Kind != StageAttempt {
		return ReadingAnnotation{}, errors.New("annotations can only be added while reading the assigned segments")
	}
	guide, err := s.Store.ReadingGuideByActivity(attempt.ActivityID, attempt.ActivityVersion)
	if err != nil {
		return ReadingAnnotation{}, err
	}
	step := guide.Steps[attempt.CurrentStageIndex]
	segmentAllowed := false
	for _, segmentID := range step.SegmentIDs {
		if segmentID == request.SegmentID {
			segmentAllowed = true
			break
		}
	}
	if !segmentAllowed {
		return ReadingAnnotation{}, errors.New("annotation segment is not visible in the current reading step")
	}
	segment, err := s.Store.Segment(request.SegmentID)
	if err != nil {
		return ReadingAnnotation{}, err
	}
	if segment.EditionID != guide.EditionID {
		return ReadingAnnotation{}, errors.New("annotation segment does not belong to the guide edition")
	}
	if !utf8.ValidString(segment.Body) {
		return ReadingAnnotation{}, errors.New("annotation source is not valid UTF-8")
	}
	runes := []rune(segment.Body)
	if request.StartOffset < 0 || request.EndOffset <= request.StartOffset || request.EndOffset > len(runes) {
		return ReadingAnnotation{}, fmt.Errorf("annotation offsets must select text between 0 and %d", len(runes))
	}
	switch request.Kind {
	case AnnotationMarginalia, AnnotationQuestion, AnnotationClaim, AnnotationEvidence, AnnotationVocabulary:
	default:
		return ReadingAnnotation{}, errors.New("unsupported reading annotation kind")
	}
	body := strings.TrimSpace(request.Body)
	if body == "" || len(body) > 10_000 {
		return ReadingAnnotation{}, errors.New("annotation body must contain 1 to 10000 characters")
	}
	annotation := ReadingAnnotation{
		ID: nextWorkspaceID("annotation"), LearnerID: learnerID, AttemptID: attempt.ID,
		StepID: stage.ID, EditionID: guide.EditionID, SegmentID: segment.ID,
		Locator: segment.StableLocator, StartOffset: request.StartOffset, EndOffset: request.EndOffset,
		QuoteHash: textDigest(string(runes[request.StartOffset:request.EndOffset])),
		Kind:      request.Kind, Body: body, CreatedAt: s.now(),
	}
	event, err := NewEvent(EventReadingAnnotationAdded, learnerID, attempt.CourseID,
		attempt.SessionID, attempt.Definition.NodeID, ReadingAnnotationAddedPayload{Annotation: annotation})
	if err != nil {
		return ReadingAnnotation{}, err
	}
	event.At = annotation.CreatedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return ReadingAnnotation{}, err
	}
	return annotation, nil
}

func (s Service) ReadingAnnotations(learnerID, attemptID ID) ([]ReadingAnnotation, error) {
	attempt, _, err := s.ActivityAttempt(learnerID, attemptID)
	if err != nil {
		return nil, err
	}
	if attempt.Definition.Kind != ActivityReading {
		return nil, errors.New("activity attempt is not a reading guide")
	}
	return s.Store.ReadingAnnotations(learnerID, attemptID)
}

func (s Service) validateReadingAssessmentRequest(attempt ActivityAttempt, revisionID ID, kind string) error {
	guide, err := s.Store.ReadingGuideByActivity(attempt.ActivityID, attempt.ActivityVersion)
	if err != nil {
		return err
	}
	revision, err := s.Store.ArtifactRevision(revisionID)
	if err != nil {
		return err
	}
	var step *ReadingGuideStep
	for index := range guide.Steps {
		if guide.Steps[index].ID == revision.StageID {
			step = &guide.Steps[index]
			break
		}
	}
	if step == nil || !step.Assess || (step.Phase != ReadingAfter && step.Phase != ReadingDelayed) {
		return errors.New("reading assessment requires an authored after-reading or delayed-retrieval artifact")
	}
	expectedKind := "reading_after"
	if step.Phase == ReadingDelayed {
		expectedKind = "reading_delayed"
	}
	if kind != expectedKind {
		return fmt.Errorf("reading step %q requires assessment kind %q", step.ID, expectedKind)
	}
	submissions, err := s.Store.StageSubmissions(attempt.ID)
	if err != nil {
		return err
	}
	submitted := false
	var afterRevision ID
	for _, submission := range submissions {
		if submission.StageID == step.ID && submission.ArtifactRevisionID == revisionID {
			submitted = true
		}
		for _, candidate := range guide.Steps {
			if candidate.Phase == ReadingAfter && submission.StageID == candidate.ID {
				afterRevision = submission.ArtifactRevisionID
			}
		}
	}
	if !submitted {
		return errors.New("reading artifact must be submitted for its guide step before assessment")
	}
	if step.Phase == ReadingDelayed && afterRevision != "" {
		after, afterErr := s.Store.ArtifactRevision(afterRevision)
		if afterErr != nil {
			return afterErr
		}
		if revision.ArtifactID == after.ArtifactID || revision.ParentRevisionID != "" {
			return errors.New("delayed reading retrieval requires a new independent artifact, not a revision of the after-reading response")
		}
	}
	jobs, err := s.Store.AssessmentJobs(attempt.LearnerID)
	if err != nil {
		return err
	}
	for _, job := range jobs {
		if job.AttemptID == attempt.ID && job.ArtifactRevisionID == revisionID && job.Kind == kind && job.Status != AssessmentFailed {
			return errors.New("this reading artifact already has an assessment job")
		}
	}
	return nil
}

func (s Service) validateReadingAssessmentsQueued(attempt ActivityAttempt, submissions []StageSubmission) error {
	guide, err := s.Store.ReadingGuideByActivity(attempt.ActivityID, attempt.ActivityVersion)
	if err != nil {
		return err
	}
	jobs, err := s.Store.AssessmentJobs(attempt.LearnerID)
	if err != nil {
		return err
	}
	for _, step := range guide.Steps {
		if !step.Assess {
			continue
		}
		var revisionID ID
		for _, submission := range submissions {
			if submission.StageID == step.ID {
				revisionID = submission.ArtifactRevisionID
			}
		}
		expectedKind := "reading_after"
		if step.Phase == ReadingDelayed {
			expectedKind = "reading_delayed"
		}
		queued := false
		for _, job := range jobs {
			if job.AttemptID == attempt.ID && job.ArtifactRevisionID == revisionID &&
				job.Kind == expectedKind && job.Status != AssessmentFailed {
				queued = true
				break
			}
		}
		if revisionID == "" || !queued {
			return fmt.Errorf("reading step %q must be queued for source-aware assessment before completion", step.ID)
		}
	}
	return nil
}

func (s Service) ReadingRecommendations(learnerID ID) (ReadingRecommendationSet, error) {
	learner, err := s.Learner(learnerID)
	if err != nil {
		return ReadingRecommendationSet{}, err
	}
	guides, err := s.Store.ReadingGuides()
	if err != nil {
		return ReadingRecommendationSet{}, err
	}
	attempts, err := s.Store.ActivityAttempts(learnerID)
	if err != nil {
		return ReadingRecommendationSet{}, err
	}
	completed := map[string]bool{}
	for _, attempt := range attempts {
		if attempt.Status == AttemptCompleted {
			completed[string(attempt.ActivityID)+"@"+attempt.ActivityVersion] = true
		}
	}
	latest := map[ID]ReadingGuide{}
	for _, guide := range guides {
		prior, ok := latest[guide.ID]
		if !ok || guide.CreatedAt.After(prior.CreatedAt) ||
			(guide.CreatedAt.Equal(prior.CreatedAt) && guide.Version > prior.Version) {
			latest[guide.ID] = guide
		}
	}
	established := 0
	for _, record := range learner.CapabilityState {
		if record.ReadyToLayer || record.IndependentlyConfirmed {
			established++
		}
	}
	targetDifficulty := readingMinInt(5, 1+established/4)
	interestSet := normalizedStringSet(append(append([]string(nil), learner.Interests...), learner.LearningContract.PreferredModalities...))
	var candidates []ReadingRecommendation
	for _, guide := range latest {
		isCompleted := completed[string(guide.ActivityID)+"@"+guide.ActivityVersion]
		if isCompleted {
			continue
		}
		ready := true
		var missing []string
		for _, prerequisite := range guide.PrerequisiteCapabilities {
			record := learner.CapabilityState[prerequisite.QualifiedID()]
			if !capabilityStateSatisfies(record, CapabilityReadyToLayer) {
				ready = false
				missing = append(missing, prerequisite.QualifiedID())
			}
		}
		score := 5.0
		why := []string{"not yet completed"}
		readiness := "ready now"
		if ready {
			score += 3
			why = append(why, "prerequisites are established")
		} else {
			readiness = "build first: " + strings.Join(missing, ", ")
			score -= 4
		}
		goalTitle := ""
		goalPriority := 0
		for _, goal := range learner.LearningContract.Goals {
			if readingGuideServesGoal(guide, goal) && goal.Priority > goalPriority {
				goalTitle, goalPriority = goal.Title, goal.Priority
			}
		}
		if goalTitle != "" {
			score += float64(goalPriority)
			why = append(why, "advances your goal “"+goalTitle+"”")
		}
		matches := 0
		for _, theme := range guide.Themes {
			if interestSet[theme] {
				matches++
			}
		}
		if matches > 0 {
			score += float64(matches) * 1.5
			why = append(why, "matches "+fmt.Sprint(matches)+" stated interest(s)")
		}
		difficultyGap := absInt(guide.Difficulty - targetDifficulty)
		score -= float64(difficultyGap) * .75
		if difficultyGap == 0 {
			why = append(why, "fits your present challenge level")
		}
		minutes := 0
		for _, step := range guide.Steps {
			minutes += step.EstimatedMinutes
		}
		candidates = append(candidates, ReadingRecommendation{
			Guide: guide, Score: roundPolicyScore(score), Why: strings.Join(why, "; ") + ".",
			Readiness: readiness, GoalServed: goalTitle, EstimatedMinutes: minutes,
		})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score != candidates[j].Score {
			return candidates[i].Score > candidates[j].Score
		}
		if candidates[i].Guide.Title != candidates[j].Guide.Title {
			return candidates[i].Guide.Title < candidates[j].Guide.Title
		}
		return candidates[i].Guide.ID < candidates[j].Guide.ID
	})
	result := ReadingRecommendationSet{
		PolicyVersion: ReadingRecommendationPolicyVersion,
		Explanation:   "Recommendations combine prerequisite readiness, your learning contract, interests, challenge fit, and completed reading history.",
	}
	for _, candidate := range candidates {
		if result.Recommended == nil && candidate.Readiness == "ready now" {
			chosen := candidate
			result.Recommended = &chosen
			continue
		}
		if len(result.Alternatives) < 4 {
			result.Alternatives = append(result.Alternatives, candidate)
		}
	}
	if result.Recommended == nil && len(candidates) > 0 {
		result.Explanation += " No unread work is ready yet; the alternatives name the capabilities to establish first."
	}
	return result, nil
}

func readingGuideServesGoal(guide ReadingGuide, goal LearningGoal) bool {
	for _, courseID := range goal.CourseIDs {
		if courseID == guide.CourseID {
			return true
		}
	}
	for _, target := range goal.TargetCapabilities {
		for _, guideTarget := range guide.CapabilityTargets {
			if target.QualifiedID() == guideTarget.QualifiedID() {
				return true
			}
		}
	}
	return false
}

func normalizedStringSet(values []string) map[string]bool {
	result := map[string]bool{}
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value != "" {
			result[value] = true
		}
	}
	return result
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func readingMinInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}
