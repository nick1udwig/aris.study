package arisstudy

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestReadingGuideEnforcesSpoilersAnnotationsDelayedRetrievalAndFeedbackSeal(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	now := time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)
	service.Clock = fixedTestClock{at: now}
	assessor := &stubActivityAssessor{}
	service.ActivityAssessor = assessor
	if _, err := service.CreateLearner("reader"); err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	publication, packet, guide := publishReadingTestFixture(t, service, "odyssey", reference, "memory", 2, nil)

	attempt, err := service.StartActivityAttempt("reader", StartActivityAttemptRequest{
		ActivityID: guide.ActivityID, ActivityVersion: guide.ActivityVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	access, err := service.ActivitySourcePacket("reader", attempt.ID)
	if err != nil || !access.Available || access.Packet == nil || len(access.Packet.Segments) != 0 {
		t.Fatalf("before-reading source boundary = %+v, %v", access, err)
	}
	attempt, err = service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{StageID: "before", Response: "I predict a conflict about memory."})
	if err != nil {
		t.Fatal(err)
	}
	access, err = service.ActivitySourcePacket("reader", attempt.ID)
	if err != nil || len(access.Packet.Segments) != 1 || access.Packet.Segments[0].ID != "odyssey-s1" {
		t.Fatalf("first during-reading packet = %+v, %v", access, err)
	}
	if _, err := service.AddReadingAnnotation("reader", attempt.ID, AddReadingAnnotationRequest{
		SegmentID: "odyssey-s2", StartOffset: 0, EndOffset: 3, Kind: AnnotationClaim, Body: "future note",
	}); err == nil || !strings.Contains(err.Error(), "current reading step") {
		t.Fatalf("future-segment annotation error = %v", err)
	}
	if _, err := service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{StageID: "during-1"}); err == nil || !strings.Contains(err.Error(), "requires 1") {
		t.Fatalf("missing annotation gate error = %v", err)
	}
	annotation, err := service.AddReadingAnnotation("reader", attempt.ID, AddReadingAnnotationRequest{
		SegmentID: "odyssey-s1", StartOffset: 0, EndOffset: 6, Kind: AnnotationVocabulary, Body: "A memory term worth retrieving.",
	})
	if err != nil {
		t.Fatal(err)
	}
	wantQuoteHash := textDigest(string([]rune(publication.Segments[0].Body)[:6]))
	if annotation.Locator != "book-1" || annotation.QuoteHash != wantQuoteHash || annotation.StepID != "during-1" {
		t.Fatalf("anchored annotation = %+v", annotation)
	}
	if _, err := service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{
		StageID: "during-1", Response: "A future passage should not be citeable yet.",
		Citations: []Citation{{EditionID: publication.Edition.ID, SegmentID: "odyssey-s2", Locator: "book-2"}},
	}); err == nil || !strings.Contains(err.Error(), "outside the activity source packet") {
		t.Fatalf("future citation error = %v", err)
	}
	attempt, err = service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{
		StageID: "during-1", Response: "The opening frames memory as a duty.",
		Citations: []Citation{{EditionID: publication.Edition.ID, SegmentID: "odyssey-s1", Locator: "book-1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, submissions, err := service.ActivityAttempt("reader", attempt.ID)
	if err != nil || len(submissions) != 2 || len(submissions[1].Citations) != 1 || submissions[1].Citations[0].SegmentID != "odyssey-s1" {
		t.Fatalf("durable reading-stage citation = %+v, %v", submissions, err)
	}
	access, err = service.ActivitySourcePacket("reader", attempt.ID)
	if err != nil || len(access.Packet.Segments) != 2 || access.Packet.Segments[1].ID != "odyssey-s2" {
		t.Fatalf("second during-reading packet = %+v, %v", access, err)
	}
	annotateAndSubmitReadingStep(t, service, "reader", attempt.ID, "during-2", "odyssey-s2")
	attempt, _, err = service.ActivityAttempt("reader", attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	access, err = service.ActivitySourcePacket("reader", attempt.ID)
	if err != nil || len(access.Packet.Segments) != 3 || access.Packet.Segments[2].ID != "odyssey-s3" {
		t.Fatalf("third during-reading packet = %+v, %v", access, err)
	}
	annotateAndSubmitReadingStep(t, service, "reader", attempt.ID, "during-3", "odyssey-s3")
	attempt, _, err = service.ActivityAttempt("reader", attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	afterArtifact, err := service.CreateArtifact("reader", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "reading_response", Title: "Immediate interpretation", StageID: "after",
		Body:      "The three passages turn memory from private recollection into public responsibility.",
		Citations: []Citation{{EditionID: publication.Edition.ID, SegmentID: "odyssey-s2", Locator: "book-2"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err = service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{
		StageID: "after", ArtifactRevisionID: afterArtifact.Artifact.CurrentRevisionID,
	})
	if err != nil || attempt.CurrentStageIndex != len(guide.Steps)-1 {
		t.Fatalf("after-reading submission = %+v, %v", attempt, err)
	}
	afterJob, err := service.QueueAssessment("reader", QueueAssessmentRequest{
		AttemptID: attempt.ID, ArtifactRevisionID: afterArtifact.Artifact.CurrentRevisionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if afterJob.Kind != assessmentKindReadingAfter || afterJob.StageID != "after" {
		t.Fatalf("server-derived after-reading assessment target = %+v", afterJob)
	}
	afterJob, handled, err := service.RunNextAssessment(context.Background(), "reading-worker")
	if err != nil || !handled || afterJob.Status != AssessmentCompleted {
		t.Fatalf("after-reading assessment = %+v, %t, %v", afterJob, handled, err)
	}
	if visible := (httpAPI{service: service}).learnerFacingAssessment(afterJob); visible.Result != nil || !visible.FeedbackWithheld {
		t.Fatalf("after-reading feedback was not sealed = %+v", visible)
	}
	access, err = service.ActivitySourcePacket("reader", attempt.ID)
	if err != nil || access.Available || !strings.Contains(access.ClosedReason, "closed") {
		t.Fatalf("delayed source closure = %+v, %v", access, err)
	}
	if _, err := service.CreateArtifact("reader", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "reading_retrieval", Title: "Too early", StageID: "delayed", Body: "An early answer.",
	}); err == nil || !strings.Contains(err.Error(), "delayed interval") {
		t.Fatalf("early delayed artifact error = %v", err)
	}

	service.Clock = fixedTestClock{at: now.Add(73 * time.Hour)}
	delayedArtifact, err := service.CreateArtifact("reader", CreateArtifactRequest{
		AttemptID: attempt.ID, Kind: "reading_retrieval", Title: "Delayed reconstruction", StageID: "delayed",
		Body: "Without reopening the text: memory becomes an obligation to reconstruct what matters and test that account.",
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err = service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{
		StageID: "delayed", ArtifactRevisionID: delayedArtifact.Artifact.CurrentRevisionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if visible := (httpAPI{service: service}).learnerFacingAssessment(afterJob); visible.Result == nil || visible.FeedbackWithheld {
		t.Fatalf("feedback did not release after delayed retrieval = %+v", visible)
	}
	attempt, err = service.CompleteActivityAttempt("reader", attempt.ID)
	if err != nil || attempt.Status != AttemptCompleted {
		t.Fatalf("complete reading guide = %+v, %v", attempt, err)
	}
	jobs, err := service.AssessmentJobs("reader")
	if err != nil {
		t.Fatal(err)
	}
	var delayedJob AssessmentJob
	for _, job := range jobs {
		if job.AttemptID == attempt.ID && job.StageID == "delayed" {
			delayedJob = job
			break
		}
	}
	if delayedJob.Status != AssessmentQueued || delayedJob.Kind != assessmentKindReadingDelayed ||
		delayedJob.ArtifactRevisionID != delayedArtifact.Artifact.CurrentRevisionID {
		t.Fatalf("atomically queued delayed-reading assessment = %+v", delayedJob)
	}
	delayedJob, handled, err = service.RunNextAssessment(context.Background(), "reading-worker")
	if err != nil || !handled || delayedJob.Status != AssessmentCompleted {
		t.Fatalf("delayed assessment = %+v, %t, %v", delayedJob, handled, err)
	}
	if len(assessor.requests) != 2 || assessor.requests[0].SourcePacket == nil || len(assessor.requests[0].SourcePacket.Segments) != 3 ||
		assessor.requests[1].SourcePacket == nil || len(assessor.requests[1].SourcePacket.Segments) != 3 {
		t.Fatalf("source-aware assessor requests = %+v", assessor.requests)
	}
	observations, err := service.Evidence("reader", EvidenceFilter{ActivityID: guide.ActivityID})
	if err != nil || len(observations) != 2 {
		t.Fatalf("reading evidence = %+v, %v", observations, err)
	}
	var transfer EvidenceObservation
	for _, observation := range observations {
		if observation.Novelty == NoveltyTransfer {
			transfer = observation
		}
	}
	if !transfer.Independent || !transfer.Fresh || transfer.RetrievalDelayHours < 72 || !transfer.Eligible {
		t.Fatalf("delayed reading evidence = %+v", transfer)
	}
	profile, err := service.Learner("reader")
	if err != nil {
		t.Fatal(err)
	}
	capability := profile.CapabilityState[reference.QualifiedID()]
	if !capability.IndependentlyConfirmed || !capability.Durable {
		t.Fatalf("delayed fresh transfer did not project durable capability: %+v", capability)
	}
	annotations, err := service.ReadingAnnotations("reader", attempt.ID)
	if err != nil || len(annotations) != 3 {
		t.Fatalf("durable annotations = %+v, %v", annotations, err)
	}
	_ = packet
}

func TestReadingTutorUsesOnlyTheCurrentVisiblePageAndSupportsCheckpointFeedback(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	tutor := &stubTutor{answer: "Your explanation names the shift from private memory to duty. What phrase makes that shift public?"}
	service.Tutor = tutor
	if _, err := service.CreateLearner("reader"); err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	_, _, guide := publishReadingTestFixture(t, service, "tutored", reference, "memory", 2, nil)
	attempt, err := service.StartActivityAttempt("reader", StartActivityAttemptRequest{ActivityID: guide.ActivityID, ActivityVersion: guide.ActivityVersion})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err = service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{StageID: "before"})
	if err != nil {
		t.Fatal(err)
	}
	annotation, err := service.AddReadingAnnotation("reader", attempt.ID, AddReadingAnnotationRequest{
		SegmentID: "tutored-s1", StartOffset: 0, EndOffset: 5, Kind: AnnotationVocabulary, Body: "This term anchors the promise.",
	})
	if err != nil {
		t.Fatal(err)
	}
	citation := Citation{
		EditionID: annotation.EditionID, SegmentID: annotation.SegmentID, Locator: annotation.Locator,
		AnnotationID: annotation.ID, StartOffset: annotation.StartOffset, EndOffset: annotation.EndOffset,
		Quote: "μνήμη", Note: annotation.Body,
	}

	answer, err := service.AskReadingTutor(context.Background(), "reader", attempt.ID, TutorQuestion{
		StageID: "during-1", SegmentID: "tutored-s1", RequestKind: "feedback",
		Question: "Give me feedback on this checkpoint.", Response: "The opening makes memory a duty.",
		Citations:    []Citation{citation},
		Conversation: []TutorConversationTurn{{Role: "learner", Content: "What does the Greek term suggest here?"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if answer.Answer != tutor.answer || tutor.calls != 1 || tutor.last.Reading == nil {
		t.Fatalf("reading tutor answer = %+v request=%+v calls=%d", answer, tutor.last, tutor.calls)
	}
	reading := tutor.last.Reading
	if reading.Step.ID != "during-1" || reading.Page == nil || reading.Page.SegmentID != "tutored-s1" ||
		strings.Contains(reading.Page.Body, "public obligation") || reading.WithheldPages < 2 {
		t.Fatalf("bounded reading context = %+v", reading)
	}
	if len(reading.Annotations) != 1 || reading.Annotations[0].Quote != "μνήμη" || reading.Annotations[0].AnnotationID != annotation.ID ||
		len(reading.Citations) != 1 || reading.Citations[0].AnnotationID != annotation.ID || len(reading.CitedPages) != 1 ||
		tutor.last.Question.RequestKind != "feedback" || tutor.last.Question.Response == "" || len(tutor.last.Question.Conversation) != 1 {
		t.Fatalf("reading feedback context = %+v question=%+v", reading.Annotations, tutor.last.Question)
	}
	prompt, err := BuildTutorPrompt(tutor.last)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompt, "current guided-reading page") || strings.Contains(prompt, "The promise becomes a public obligation") {
		t.Fatalf("reading tutor prompt leaked or omitted page scope: %s", prompt)
	}
	tamperedCitation := citation
	tamperedCitation.Quote = "different text"
	if _, err := service.AskReadingTutor(context.Background(), "reader", attempt.ID, TutorQuestion{
		StageID: "during-1", RequestKind: "feedback", Question: "Check this citation.", Response: "A response.",
		Citations: []Citation{tamperedCitation},
	}); err == nil || !strings.Contains(err.Error(), "citation quote does not match") {
		t.Fatalf("tampered reading citation error = %v", err)
	}
	if tutor.calls != 1 {
		t.Fatalf("tampered citation reached tutor; calls=%d", tutor.calls)
	}

	if _, err := service.AskReadingTutor(context.Background(), "reader", attempt.ID, TutorQuestion{
		SegmentID: "tutored-s2", Question: "What happens next?",
	}); err == nil || !strings.Contains(err.Error(), "not visible") {
		t.Fatalf("future-page tutor error = %v", err)
	}
	if tutor.calls != 1 {
		t.Fatalf("future-page request reached tutor; calls=%d", tutor.calls)
	}

	attempt, err = service.SubmitActivityStage("reader", attempt.ID, SubmitActivityStageRequest{StageID: "during-1", Response: "The opening makes memory a duty.", Citations: []Citation{citation}})
	if err != nil {
		t.Fatal(err)
	}
	annotateAndSubmitReadingStep(t, service, "reader", attempt.ID, "during-2", "tutored-s2")
	annotateAndSubmitReadingStep(t, service, "reader", attempt.ID, "during-3", "tutored-s3")
	attempt, _, err = service.ActivityAttempt("reader", attempt.ID)
	if err != nil || attempt.Definition.Stages[attempt.CurrentStageIndex].Kind != StageReflect {
		t.Fatalf("after-reading stage = %+v, %v", attempt, err)
	}
	if _, err := service.AskReadingTutor(context.Background(), "reader", attempt.ID, TutorQuestion{
		StageID: "after", RequestKind: "feedback", Question: "Give me feedback on this final response.",
		Response: "Memory becomes a public duty.", Citations: []Citation{citation},
		Conversation: []TutorConversationTurn{
			{Role: "learner", Content: "Memory begins as a private promise."},
			{Role: "tutor", Content: "Name what changes in the later passage."},
		},
	}); err != nil {
		t.Fatalf("final reading feedback error = %v", err)
	}
	if tutor.calls != 2 || tutor.last.Reading.Step.ID != "after" || len(tutor.last.Reading.Annotations) != 1 ||
		len(tutor.last.Question.Conversation) != 2 {
		t.Fatalf("final reading feedback context = %+v question=%+v calls=%d", tutor.last.Reading, tutor.last.Question, tutor.calls)
	}
}

func TestReadingGuideValidationAndRecommendationsAreInspectable(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 17, 12, 0, 0, 0, time.UTC)}
	if _, err := service.CreateLearner("reader"); err != nil {
		t.Fatal(err)
	}
	reference := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "active-learning-core"}
	_, packet, ready := publishReadingTestFixture(t, service, "ready", reference, "retrieval", 1, nil)
	prerequisite := CapabilityRef{CourseID: "tmaw", ReleaseID: "tmaw@test", CapabilityID: "direct-instruction-core"}
	_, _, blocked := publishReadingTestFixture(t, service, "blocked", reference, "philosophy", 4, []CapabilityRef{prerequisite})
	if _, err := service.UpdateLearningContract("reader", LearningContractUpdate{
		WeeklyMinutes: 120, DefaultSessionMinutes: 30,
		Goals:               []LearningGoal{{ID: "read-goal", Title: "Understand learning science", CourseIDs: []ID{"tmaw"}, Priority: 5}},
		PreferredModalities: []string{"reading"},
	}); err != nil {
		t.Fatal(err)
	}
	recommendations, err := service.ReadingRecommendations("reader")
	if err != nil || recommendations.Recommended == nil {
		t.Fatalf("reading recommendations = %+v, %v", recommendations, err)
	}
	if recommendations.PolicyVersion != ReadingRecommendationPolicyVersion || recommendations.Recommended.Guide.ID != ready.ID ||
		recommendations.Recommended.GoalServed == "" || !strings.Contains(recommendations.Recommended.Why, "goal") {
		t.Fatalf("recommended work rationale = %+v", recommendations.Recommended)
	}
	if len(recommendations.Alternatives) != 1 || recommendations.Alternatives[0].Guide.ID != blocked.ID ||
		!strings.Contains(recommendations.Alternatives[0].Readiness, prerequisite.QualifiedID()) {
		t.Fatalf("blocked alternative rationale = %+v", recommendations.Alternatives)
	}

	invalid := ready
	invalid.ID = "spoiler-invalid"
	invalid.Version = "v2"
	invalid.Steps[2].SpoilerCeiling = 0
	publication := readingTestPublication("ready")
	publication.Work.CreatedAt = ready.CreatedAt
	publication.Edition.CreatedAt = ready.CreatedAt
	for index := range publication.Segments {
		publication.Segments[index].EditionID = publication.Edition.ID
	}
	if _, err := invalid.Prepare(publication, packet, service.now()); err == nil || !strings.Contains(err.Error(), "spoiler") {
		t.Fatalf("spoiler validation error = %v", err)
	}
}

func annotateAndSubmitReadingStep(t *testing.T, service Service, learnerID, attemptID, stepID, segmentID ID) {
	t.Helper()
	segment, err := service.Store.Segment(segmentID)
	if err != nil {
		t.Fatal(err)
	}
	end := len([]rune(segment.Body))
	if end > 8 {
		end = 8
	}
	if _, err := service.AddReadingAnnotation(learnerID, attemptID, AddReadingAnnotationRequest{
		SegmentID: segmentID, StartOffset: 0, EndOffset: end, Kind: AnnotationEvidence, Body: "This detail changes the developing interpretation.",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SubmitActivityStage(learnerID, attemptID, SubmitActivityStageRequest{StageID: stepID, Response: "I revised my account using the new detail."}); err != nil {
		t.Fatal(err)
	}
}

func publishReadingTestFixture(t *testing.T, service Service, prefix string, reference CapabilityRef, theme string, difficulty int, prerequisites []CapabilityRef) (WorkPublication, SourcePacket, ReadingGuide) {
	t.Helper()
	publication, err := service.PublishWork(readingTestPublication(prefix))
	if err != nil {
		t.Fatal(err)
	}
	packet, err := service.PublishSourcePacket(SourcePacket{
		ID: ID(prefix + "-packet"), EditionID: publication.Edition.ID, Title: publication.Work.Title,
		Version: "v1", CitationStyle: "stable locator",
		AllowedSegmentIDs: []ID{ID(prefix + "-s1"), ID(prefix + "-s2"), ID(prefix + "-s3")},
	})
	if err != nil {
		t.Fatal(err)
	}
	guide, err := service.PublishReadingGuide(ReadingGuide{
		ID: ID(prefix + "-guide"), Version: "v1", Title: "Read " + prefix,
		Description: "Build an interpretation in bounded passes, then retrieve it after a delay.",
		WorkID:      publication.Work.ID, EditionID: publication.Edition.ID, SourcePacketID: packet.ID,
		CourseID: "tmaw", ReleaseID: "tmaw@test", NodeID: "active-learning",
		CapabilityTargets: []CapabilityRef{reference}, PrerequisiteCapabilities: prerequisites,
		Themes: []string{theme}, Difficulty: difficulty,
		Steps: []ReadingGuideStep{
			{ID: "before", Phase: ReadingBefore, Title: "Before reading", Prompt: "Make a prediction from the title without opening the text.", EstimatedMinutes: 2},
			{ID: "during-1", Phase: ReadingDuring, Title: "First passage", Prompt: "Read only the opening and annotate a consequential phrase.", SegmentIDs: []ID{ID(prefix + "-s1")}, SpoilerCeiling: 0, AnnotationPrompts: []string{"What changes your prediction?"}, RequiredAnnotations: 1, EstimatedMinutes: 3},
			{ID: "during-2", Phase: ReadingDuring, Title: "Second passage", Prompt: "Revise the interpretation with the next passage.", SegmentIDs: []ID{ID(prefix + "-s2")}, SpoilerCeiling: 1, AnnotationPrompts: []string{"Which detail changes the claim?"}, RequiredAnnotations: 1, EstimatedMinutes: 3},
			{ID: "during-3", Phase: ReadingDuring, Title: "Third passage", Prompt: "Test the interpretation against the final passage.", SegmentIDs: []ID{ID(prefix + "-s3")}, SpoilerCeiling: 2, AnnotationPrompts: []string{"What resists your account?"}, RequiredAnnotations: 1, EstimatedMinutes: 3},
			{ID: "after", Phase: ReadingAfter, Title: "After reading", Prompt: "Write a source-grounded interpretation before seeing feedback.", EstimatedMinutes: 8, Assess: true},
			{ID: "delayed", Phase: ReadingDelayed, Title: "Delayed reconstruction", Prompt: "Without reopening the work, reconstruct and transfer its central idea.", EstimatedMinutes: 8, DelayedHours: 72, Assess: true},
		},
		Rubric: StructuredRubric{ID: ID(prefix + "-rubric"), Version: "v1", Title: "Interpretation rubric", Criteria: []RubricCriterion{{
			ID: "analysis", Title: "Analysis", Description: "Builds a warranted interpretation", Weight: 1,
			Capability: reference, CapabilityCriterionID: "correctness",
			Levels: []RubricLevel{{Score: 0, Description: "Unsupported summary"}, {Score: 1, Description: "Specific warranted interpretation"}},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return publication, packet, guide
}

func readingTestPublication(prefix string) WorkPublication {
	return WorkPublication{
		Work:    Work{ID: ID(prefix + "-work"), Title: "The " + prefix + " work", Creator: "Test Author", Kind: "great_work", Subjects: []string{"memory"}},
		Edition: Edition{ID: ID(prefix + "-edition"), Title: "Rights-cleared edition", Rights: RightsPublicDomain, RightsNote: "Public-domain test text", Version: "v1"},
		Segments: []Segment{
			{ID: ID(prefix + "-s1"), StableLocator: "book-1", Title: "Opening", Body: "μνήμη begins as a private promise.", SpoilerLevel: 0},
			{ID: ID(prefix + "-s2"), StableLocator: "book-2", Title: "Turn", Body: "The promise becomes a public obligation.", SpoilerLevel: 1},
			{ID: ID(prefix + "-s3"), StableLocator: "book-3", Title: "Resolution", Body: "Reconstruction, not repetition, preserves what matters.", SpoilerLevel: 2},
		},
	}
}
