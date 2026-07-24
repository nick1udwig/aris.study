package arisstudy

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

var workspaceIDCounter atomic.Uint64

func nextWorkspaceID(prefix string) ID {
	return ID(fmt.Sprintf("%s_%d_%d", prefix, time.Now().UTC().UnixNano(), workspaceIDCounter.Add(1)))
}

func (s Service) PublishWork(publication WorkPublication) (WorkPublication, error) {
	if err := publication.Prepare(s.now()); err != nil {
		return WorkPublication{}, err
	}
	if err := s.Store.PublishWork(publication); err != nil {
		return WorkPublication{}, err
	}
	return publication, nil
}

func (s Service) AvailableWorks() ([]WorkCatalogEntry, error) {
	works, err := s.Store.Works()
	if err != nil {
		return nil, err
	}
	entries := make([]WorkCatalogEntry, 0, len(works))
	for _, work := range works {
		editions, err := s.Store.Editions(work.ID)
		if err != nil {
			return nil, err
		}
		var available []Edition
		for _, edition := range editions {
			if edition.Rights != RightsRestricted {
				available = append(available, edition)
			}
		}
		if len(available) > 0 {
			entries = append(entries, WorkCatalogEntry{Work: work, Editions: available})
		}
	}
	return entries, nil
}

func (s Service) PublishSourcePacket(packet SourcePacket) (SourcePacket, error) {
	edition, err := s.Store.Edition(packet.EditionID)
	if err != nil {
		return SourcePacket{}, err
	}
	if edition.Rights == RightsRestricted {
		return SourcePacket{}, errors.New("cannot publish a learner source packet from a restricted edition")
	}
	segments, err := s.Store.Segments(packet.EditionID)
	if err != nil {
		return SourcePacket{}, err
	}
	if err := packet.Prepare(segments, s.now()); err != nil {
		return SourcePacket{}, err
	}
	if err := s.Store.PublishSourcePacket(packet); err != nil {
		return SourcePacket{}, err
	}
	return packet, nil
}

func (s Service) LearnerSourcePacket(packetID ID) (SourcePacketView, error) {
	packet, err := s.Store.SourcePacket(packetID)
	if err != nil {
		return SourcePacketView{}, err
	}
	edition, err := s.Store.Edition(packet.EditionID)
	if err != nil {
		return SourcePacketView{}, err
	}
	if edition.Rights == RightsRestricted {
		return SourcePacketView{}, errors.New("source packet edition is not cleared for learner access")
	}
	allowed := make(map[ID]bool, len(packet.AllowedSegmentIDs))
	for _, id := range packet.AllowedSegmentIDs {
		allowed[id] = true
	}
	segments, err := s.Store.Segments(packet.EditionID)
	if err != nil {
		return SourcePacketView{}, err
	}
	visible := segments[:0]
	for _, segment := range segments {
		if allowed[segment.ID] {
			visible = append(visible, segment)
		}
	}
	visible = sortSegmentsByPacketOrder(visible, packet.AllowedSegmentIDs)
	return SourcePacketView{
		ID: packet.ID, EditionID: packet.EditionID, Title: packet.Title, Version: packet.Version,
		Instructions: packet.Instructions, CitationStyle: packet.CitationStyle,
		ClosedBook: packet.ClosedBook, Fingerprint: packet.Fingerprint, Segments: visible,
		WithheldCount: len(packet.WithheldSegmentIDs),
	}, nil
}

func (s Service) ActivitySourcePacket(learnerID, attemptID ID) (ActivitySourceAccess, error) {
	attempt, _, err := s.ActivityAttempt(learnerID, attemptID)
	if err != nil {
		return ActivitySourceAccess{}, err
	}
	if attempt.SourcePacketID == "" {
		return ActivitySourceAccess{Available: false, ClosedReason: "This activity has no source packet."}, nil
	}
	packet, err := s.Store.SourcePacket(attempt.SourcePacketID)
	if err != nil {
		return ActivitySourceAccess{}, err
	}
	if sourcesClosedForAttempt(attempt, packet) {
		return ActivitySourceAccess{
			Available:    false,
			ClosedReason: "Sources are closed during this independent stage.",
		}, nil
	}
	view, err := s.LearnerSourcePacket(attempt.SourcePacketID)
	if err != nil {
		return ActivitySourceAccess{}, err
	}
	if attempt.Definition.Kind == ActivityReading {
		view, err = s.readingSourcePacket(attempt, view)
		if err != nil {
			return ActivitySourceAccess{}, err
		}
	}
	return ActivitySourceAccess{Available: true, Packet: &view}, nil
}

func (s Service) PublishActivityDefinition(definition ActivityDefinition) (ActivityDefinition, error) {
	if definition.CreatedAt.IsZero() {
		definition.CreatedAt = s.now()
	}
	definition.CapabilityTargets = sortedCapabilityTargets(definition.CapabilityTargets)
	if err := definition.Validate(); err != nil {
		return ActivityDefinition{}, err
	}
	if definition.CourseID != "" {
		releaseID, err := s.Store.CourseReleaseID(definition.CourseID)
		if err != nil {
			return ActivityDefinition{}, err
		}
		if definition.ReleaseID != releaseID {
			return ActivityDefinition{}, fmt.Errorf("activity release %q does not match current immutable release %q", definition.ReleaseID, releaseID)
		}
	}
	if err := s.validateActivityCapabilityContract(definition); err != nil {
		return ActivityDefinition{}, err
	}
	if definition.SourcePacketID != "" {
		if _, err := s.LearnerSourcePacket(definition.SourcePacketID); err != nil {
			return ActivityDefinition{}, fmt.Errorf("validate activity source packet: %w", err)
		}
	}
	if err := s.Store.PublishActivityDefinition(definition); err != nil {
		return ActivityDefinition{}, err
	}
	return definition, nil
}

func (s Service) validateActivityCapabilityContract(definition ActivityDefinition) error {
	targets := make(map[CapabilityRef]bool, len(definition.CapabilityTargets))
	targetCapabilities := make(map[CapabilityRef]Capability, len(definition.CapabilityTargets))
	resolve := func(reference CapabilityRef) (Capability, error) {
		if err := validateCapabilityRef(reference); err != nil {
			return Capability{}, err
		}
		course, err := s.Course(reference.CourseID)
		if err != nil {
			return Capability{}, err
		}
		capability, ok := courseCapability(course, reference)
		if !ok {
			return Capability{}, fmt.Errorf("activity references unavailable capability %q", reference.QualifiedID())
		}
		return capability, nil
	}
	for _, reference := range definition.CapabilityTargets {
		capability, err := resolve(reference)
		if err != nil {
			return err
		}
		targets[reference] = true
		targetCapabilities[reference] = capability
	}
	for _, requirement := range definition.PrerequisiteCapabilities {
		if _, err := resolve(requirement.Capability); err != nil {
			return err
		}
	}
	if definition.Rubric == nil {
		return nil
	}
	mapped := map[string]bool{}
	hasCapabilityEvidence := false
	for _, criterion := range definition.Rubric.Criteria {
		if criterion.Capability == (CapabilityRef{}) {
			continue
		}
		hasCapabilityEvidence = true
		if !targets[criterion.Capability] {
			return fmt.Errorf("rubric criterion %q maps evidence to a capability outside activity targets", criterion.ID)
		}
		capability, err := resolve(criterion.Capability)
		if err != nil {
			return err
		}
		found := false
		for _, required := range capability.Criteria {
			found = found || required.ID == criterion.CapabilityCriterionID
		}
		if !found {
			return fmt.Errorf("rubric criterion %q maps to unauthored capability criterion %q", criterion.ID, criterion.CapabilityCriterionID)
		}
		key := criterion.Capability.QualifiedID() + "::" + string(criterion.CapabilityCriterionID)
		if mapped[key] {
			return fmt.Errorf("rubric maps more than one criterion to %q", key)
		}
		mapped[key] = true
	}
	if hasCapabilityEvidence {
		for reference, capability := range targetCapabilities {
			for _, criterion := range capability.Criteria {
				key := reference.QualifiedID() + "::" + string(criterion.ID)
				if !mapped[key] {
					return fmt.Errorf("activity rubric does not map required capability criterion %q", key)
				}
			}
		}
	}
	if hasCapabilityEvidence {
		for _, stage := range definition.Stages {
			if stage.RequiresArtifact && (stage.Novelty == "" || stage.EvidenceContext == "") {
				return fmt.Errorf("artifact stage %q requires explicit novelty and evidence_context for capability assessment", stage.ID)
			}
		}
	}
	return nil
}

func (s Service) ActivityDefinitions() ([]ActivityDefinition, error) {
	return s.Store.ActivityDefinitions()
}

func (s Service) StartActivityAttempt(learnerID ID, request StartActivityAttemptRequest) (ActivityAttempt, error) {
	if learnerID == "" || request.ActivityID == "" {
		return ActivityAttempt{}, errors.New("learner id and activity id are required")
	}
	if _, err := s.Learner(learnerID); err != nil {
		return ActivityAttempt{}, err
	}
	definition, err := s.Store.ActivityDefinition(request.ActivityID, request.ActivityVersion)
	if err != nil {
		return ActivityAttempt{}, err
	}
	if definition.SourcePacketID != "" {
		if _, err := s.LearnerSourcePacket(definition.SourcePacketID); err != nil {
			return ActivityAttempt{}, err
		}
	}
	attempt := ActivityAttempt{
		ID: nextWorkspaceID("act"), LearnerID: learnerID, ActivityID: definition.ID,
		ActivityVersion: definition.Version, Definition: definition, CourseID: definition.CourseID,
		SessionID: request.SessionID, SourcePacketID: definition.SourcePacketID,
		Status: AttemptActive, StartedAt: s.now(),
	}
	event, err := NewEvent(EventActivityAttemptStarted, learnerID, definition.CourseID, request.SessionID, definition.NodeID, attempt)
	if err != nil {
		return ActivityAttempt{}, err
	}
	event.At = attempt.StartedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return ActivityAttempt{}, err
	}
	started, _, err := s.ActivityAttempt(learnerID, attempt.ID)
	return started, err
}

func (s Service) ActivityAttempts(learnerID ID) ([]ActivityAttempt, error) {
	return s.Store.ActivityAttempts(learnerID)
}

func (s Service) ActivityAttempt(learnerID, attemptID ID) (ActivityAttempt, []StageSubmission, error) {
	attempt, err := s.Store.ActivityAttempt(attemptID)
	if err != nil {
		return ActivityAttempt{}, nil, err
	}
	if attempt.LearnerID != learnerID {
		return ActivityAttempt{}, nil, errors.New("activity attempt belongs to another learner")
	}
	submissions, err := s.Store.StageSubmissions(attemptID)
	if err != nil {
		return ActivityAttempt{}, nil, err
	}
	attempt = annotateStageAvailability(attempt, submissions)
	return attempt, submissions, nil
}

func annotateStageAvailability(attempt ActivityAttempt, submissions []StageSubmission) ActivityAttempt {
	if attempt.Status != AttemptActive || attempt.CurrentStageIndex <= 0 || attempt.CurrentStageIndex >= len(attempt.Definition.Stages) {
		return attempt
	}
	stage := attempt.Definition.Stages[attempt.CurrentStageIndex]
	if stage.DelayedHours <= 0 {
		return attempt
	}
	previousStageID := attempt.Definition.Stages[attempt.CurrentStageIndex-1].ID
	for _, submission := range submissions {
		if submission.StageID == previousStageID {
			availableAt := submission.SubmittedAt.Add(time.Duration(stage.DelayedHours * float64(time.Hour)))
			if availableAt.After(attempt.StageAvailableAt) {
				attempt.StageAvailableAt = availableAt
			}
		}
	}
	return attempt
}

func (s Service) SubmitActivityStage(learnerID, attemptID ID, request SubmitActivityStageRequest) (ActivityAttempt, error) {
	attempt, submissions, err := s.ActivityAttempt(learnerID, attemptID)
	if err != nil {
		return ActivityAttempt{}, err
	}
	if attempt.Status != AttemptActive {
		return ActivityAttempt{}, errors.New("activity attempt is not active")
	}
	if attempt.CurrentStageIndex < 0 || attempt.CurrentStageIndex >= len(attempt.Definition.Stages) {
		return ActivityAttempt{}, errors.New("all activity stages have already been submitted")
	}
	stage := attempt.Definition.Stages[attempt.CurrentStageIndex]
	if request.StageID != stage.ID {
		return ActivityAttempt{}, fmt.Errorf("expected stage %q, got %q", stage.ID, request.StageID)
	}
	if len(request.Response) > 200_000 {
		return ActivityAttempt{}, errors.New("stage response exceeds 200000 characters")
	}
	if request.AssistanceCost < 0 || request.AssistanceCost > 5 {
		return ActivityAttempt{}, errors.New("assistance_cost must be between 0 and 5")
	}
	if request.DurationMS < 0 || request.DurationMS > int64(4*time.Hour/time.Millisecond) {
		return ActivityAttempt{}, errors.New("duration_ms must be between 0 and 14400000")
	}
	if len(request.Citations) > 100 {
		return ActivityAttempt{}, errors.New("stage submission cannot contain more than 100 citations")
	}
	if err := s.validateStageCitations(learnerID, attempt, request.Citations); err != nil {
		return ActivityAttempt{}, err
	}
	if request.AssistanceCost > attempt.Definition.Support.MaxAssistanceLevel {
		return ActivityAttempt{}, errors.New("assistance exceeds the activity support policy")
	}
	if stage.DelayedHours > 0 && attempt.CurrentStageIndex > 0 {
		previousStageID := attempt.Definition.Stages[attempt.CurrentStageIndex-1].ID
		var previousAt time.Time
		for _, submission := range submissions {
			if submission.StageID == previousStageID && submission.SubmittedAt.After(previousAt) {
				previousAt = submission.SubmittedAt
			}
		}
		if previousAt.IsZero() {
			return ActivityAttempt{}, errors.New("the prior stage must be completed before delayed work")
		}
		availableAt := previousAt.Add(time.Duration(stage.DelayedHours * float64(time.Hour)))
		if s.now().Before(availableAt) {
			return ActivityAttempt{}, fmt.Errorf("stage %q is delayed until %s", stage.ID, availableAt.Format(time.RFC3339))
		}
	}
	if stage.RequiresArtifact {
		if request.ArtifactRevisionID == "" {
			return ActivityAttempt{}, errors.New("this stage requires an artifact revision")
		}
		if err := s.validateAttemptRevision(attempt, request.ArtifactRevisionID); err != nil {
			return ActivityAttempt{}, err
		}
	}
	if stage.RequiresAnnotations > 0 {
		annotations, err := s.Store.ReadingAnnotations(learnerID, attempt.ID)
		if err != nil {
			return ActivityAttempt{}, err
		}
		count := 0
		for _, annotation := range annotations {
			if annotation.StepID == stage.ID {
				count++
			}
		}
		if count < stage.RequiresAnnotations {
			return ActivityAttempt{}, fmt.Errorf("stage %q requires %d anchored annotation(s); %d recorded", stage.ID, stage.RequiresAnnotations, count)
		}
	}
	if stage.RequiresAssessment {
		jobs, err := s.Store.AssessmentJobs(learnerID)
		if err != nil {
			return ActivityAttempt{}, err
		}
		verified := false
		for _, job := range jobs {
			if job.AttemptID == attempt.ID && job.StageID == stage.ID &&
				job.ArtifactRevisionID == request.ArtifactRevisionID && job.Status == AssessmentCompleted {
				verified = true
				break
			}
		}
		if !verified {
			return ActivityAttempt{}, errors.New("this stage requires its completed authored assessment of the submitted revision")
		}
	}
	if stage.RequiresDialogue {
		if request.DialogueID == "" {
			return ActivityAttempt{}, errors.New("this stage requires a dialogue")
		}
		dialogue, err := s.Store.Dialogue(request.DialogueID)
		if err != nil || dialogue.LearnerID != learnerID || dialogue.AttemptID != attempt.ID {
			return ActivityAttempt{}, errors.New("dialogue does not belong to this activity attempt")
		}
	}
	submission := StageSubmission{
		ID: nextWorkspaceID("stage"), AttemptID: attempt.ID, StageID: stage.ID,
		Response: strings.TrimSpace(request.Response), ArtifactRevisionID: request.ArtifactRevisionID,
		DialogueID: request.DialogueID, Citations: request.Citations,
		AssistanceCost: request.AssistanceCost, SubmittedAt: s.now(),
		DurationMS: request.DurationMS,
	}
	payload := ActivityStageSubmittedPayload{Submission: submission, NextStageIndex: attempt.CurrentStageIndex + 1}
	event, err := NewEvent(EventActivityStageSubmitted, learnerID, attempt.CourseID, attempt.SessionID, attempt.Definition.NodeID, payload)
	if err != nil {
		return ActivityAttempt{}, err
	}
	event.At = submission.SubmittedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return ActivityAttempt{}, err
	}
	updated, _, err := s.ActivityAttempt(learnerID, attempt.ID)
	return updated, err
}

func (s Service) validateStageCitations(learnerID ID, attempt ActivityAttempt, citations []Citation) error {
	if len(citations) == 0 {
		return nil
	}
	if err := s.validateReadingCitationAnchors(learnerID, attempt, citations); err != nil {
		return err
	}
	if attempt.SourcePacketID == "" {
		for _, citation := range citations {
			if err := s.validateCitation(citation, nil); err != nil {
				return err
			}
		}
		return nil
	}
	access, err := s.ActivitySourcePacket(learnerID, attempt.ID)
	if err != nil {
		return err
	}
	if !access.Available || access.Packet == nil {
		return errors.New("citations cannot be added while activity sources are closed")
	}
	allowed := make(map[ID]bool, len(access.Packet.Segments))
	for _, segment := range access.Packet.Segments {
		allowed[segment.ID] = true
	}
	for _, citation := range citations {
		if err := s.validateCitation(citation, allowed); err != nil {
			return err
		}
	}
	return nil
}

func (s Service) CompleteActivityAttempt(learnerID, attemptID ID) (ActivityAttempt, error) {
	attempt, submissions, err := s.ActivityAttempt(learnerID, attemptID)
	if err != nil {
		return ActivityAttempt{}, err
	}
	if attempt.Status == AttemptCompleted {
		return attempt, nil
	}
	if attempt.Status != AttemptActive {
		return ActivityAttempt{}, errors.New("activity attempt is not active")
	}
	if attempt.CurrentStageIndex != len(attempt.Definition.Stages) {
		return ActivityAttempt{}, errors.New("activity stages are not complete")
	}
	completed := map[ID]bool{}
	for _, submission := range submissions {
		completed[submission.StageID] = true
	}
	for _, stage := range attempt.Definition.Stages {
		if stage.Required && !completed[stage.ID] {
			return ActivityAttempt{}, fmt.Errorf("required stage %q is incomplete", stage.ID)
		}
	}
	jobs, err := s.completionAssessmentJobs(attempt, submissions)
	if err != nil {
		return ActivityAttempt{}, err
	}
	event, err := NewEvent(EventActivityAttemptCompleted, learnerID, attempt.CourseID,
		attempt.SessionID, attempt.Definition.NodeID, ActivityAttemptCompletedPayload{
			AttemptID: attempt.ID, AssessmentJobs: jobs,
		})
	if err != nil {
		return ActivityAttempt{}, err
	}
	event.At = s.now()
	if err := s.Store.AppendEvent(event); err != nil {
		if errors.Is(err, ErrWorkspaceConflict) {
			current, currentErr := s.Store.ActivityAttempt(attempt.ID)
			if currentErr == nil && current.Status == AttemptCompleted {
				return current, nil
			}
		}
		return ActivityAttempt{}, err
	}
	return s.Store.ActivityAttempt(attempt.ID)
}

func (s Service) completionAssessmentJobs(attempt ActivityAttempt, submissions []StageSubmission) ([]AssessmentJob, error) {
	var targets []struct {
		revisionID ID
		kind       string
	}
	switch attempt.Definition.Kind {
	case ActivityStudio:
		var transferStageID, revisionID ID
		for _, stage := range attempt.Definition.Stages {
			if stage.Kind == StageTransfer {
				transferStageID = stage.ID
				break
			}
		}
		for _, submission := range submissions {
			if submission.StageID == transferStageID {
				revisionID = submission.ArtifactRevisionID
				break
			}
		}
		if transferStageID == "" || revisionID == "" {
			return nil, errors.New("studio transfer must be submitted with an artifact before completion")
		}
		targets = append(targets, struct {
			revisionID ID
			kind       string
		}{revisionID: revisionID, kind: assessmentKindStudioTransfer})
	case ActivityReading:
		guide, err := s.Store.ReadingGuideByActivity(attempt.ActivityID, attempt.ActivityVersion)
		if err != nil {
			return nil, err
		}
		for _, step := range guide.Steps {
			if !step.Assess {
				continue
			}
			var revisionID ID
			for _, submission := range submissions {
				if submission.StageID == step.ID {
					revisionID = submission.ArtifactRevisionID
					break
				}
			}
			if revisionID == "" {
				return nil, fmt.Errorf("reading step %q must be submitted with an artifact before completion", step.ID)
			}
			kind := assessmentKindReadingAfter
			if step.Phase == ReadingDelayed {
				kind = assessmentKindReadingDelayed
			}
			targets = append(targets, struct {
				revisionID ID
				kind       string
			}{revisionID: revisionID, kind: kind})
		}
	}
	jobs := make([]AssessmentJob, 0, len(targets))
	for _, target := range targets {
		job, err := s.newAssessmentJob(attempt, target.revisionID, target.kind, true)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

func (s Service) CreateArtifact(learnerID ID, request CreateArtifactRequest) (ArtifactWithRevisions, error) {
	attempt, _, err := s.ActivityAttempt(learnerID, request.AttemptID)
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	if strings.TrimSpace(request.Kind) == "" || strings.TrimSpace(request.Title) == "" {
		return ArtifactWithRevisions{}, errors.New("artifact kind and title are required")
	}
	if err := s.validateArtifactStage(attempt, request.StageID); err != nil {
		return ArtifactWithRevisions{}, err
	}
	if err := s.validateArtifactBodyAndCitations(attempt, request.Body, request.Citations); err != nil {
		return ArtifactWithRevisions{}, err
	}
	at := s.now()
	artifact := Artifact{
		ID: nextWorkspaceID("artifact"), LearnerID: learnerID, AttemptID: attempt.ID,
		Kind: strings.TrimSpace(request.Kind), Title: strings.TrimSpace(request.Title), CreatedAt: at,
	}
	revision := ArtifactRevision{
		ID: nextWorkspaceID("revision"), ArtifactID: artifact.ID, StageID: request.StageID,
		Body: request.Body, Citations: request.Citations, ContentHash: textDigest(request.Body), CreatedAt: at,
	}
	artifact.CurrentRevisionID = revision.ID
	event, err := NewEvent(EventArtifactRevisionCreated, learnerID, attempt.CourseID,
		attempt.SessionID, attempt.Definition.NodeID, ArtifactRevisionCreatedPayload{Artifact: artifact, Revision: revision})
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	event.At = at
	if err := s.Store.AppendEvent(event); err != nil {
		return ArtifactWithRevisions{}, err
	}
	return s.Store.Artifact(artifact.ID)
}

func (s Service) ReviseArtifact(learnerID, artifactID ID, request ReviseArtifactRequest) (ArtifactWithRevisions, error) {
	stored, err := s.Store.Artifact(artifactID)
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	if stored.Artifact.LearnerID != learnerID {
		return ArtifactWithRevisions{}, errors.New("artifact belongs to another learner")
	}
	if request.ParentRevisionID != stored.Artifact.CurrentRevisionID {
		return ArtifactWithRevisions{}, errors.New("revision parent must be the artifact's current revision")
	}
	attempt, _, err := s.ActivityAttempt(learnerID, stored.Artifact.AttemptID)
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	if err := s.validateArtifactStage(attempt, request.StageID); err != nil {
		return ArtifactWithRevisions{}, err
	}
	if err := s.validateArtifactBodyAndCitations(attempt, request.Body, request.Citations); err != nil {
		return ArtifactWithRevisions{}, err
	}
	revision := ArtifactRevision{
		ID: nextWorkspaceID("revision"), ArtifactID: artifactID, ParentRevisionID: request.ParentRevisionID,
		StageID: request.StageID, Body: request.Body, Citations: request.Citations,
		ContentHash: textDigest(request.Body), CreatedAt: s.now(),
	}
	projectionArtifact := stored.Artifact
	projectionArtifact.CreatedAt = time.Time{} // signals that only a new immutable revision is inserted
	event, err := NewEvent(EventArtifactRevisionCreated, learnerID, attempt.CourseID,
		attempt.SessionID, attempt.Definition.NodeID,
		ArtifactRevisionCreatedPayload{Artifact: projectionArtifact, Revision: revision})
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	event.At = revision.CreatedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return ArtifactWithRevisions{}, err
	}
	return s.Store.Artifact(artifactID)
}

func (s Service) validateArtifactStage(attempt ActivityAttempt, stageID ID) error {
	if stageID == "" && attempt.Definition.Kind != ActivityStudio && attempt.Definition.Kind != ActivityReading {
		return nil
	}
	if attempt.Status != AttemptActive || attempt.CurrentStageIndex < 0 || attempt.CurrentStageIndex >= len(attempt.Definition.Stages) {
		return errors.New("artifact cannot be changed outside an active artifact stage")
	}
	stage := attempt.Definition.Stages[attempt.CurrentStageIndex]
	if !stage.RequiresArtifact || stageID != stage.ID {
		return fmt.Errorf("artifact revision must belong to current stage %q", stage.ID)
	}
	if stage.DelayedHours <= 0 || attempt.CurrentStageIndex == 0 {
		return nil
	}
	submissions, err := s.Store.StageSubmissions(attempt.ID)
	if err != nil {
		return err
	}
	previousStageID := attempt.Definition.Stages[attempt.CurrentStageIndex-1].ID
	var previousAt time.Time
	for _, submission := range submissions {
		if submission.StageID == previousStageID && submission.SubmittedAt.After(previousAt) {
			previousAt = submission.SubmittedAt
		}
	}
	if previousAt.IsZero() || s.now().Before(previousAt.Add(time.Duration(stage.DelayedHours*float64(time.Hour)))) {
		return fmt.Errorf("activity stage %q is not available until its delayed interval has elapsed", stage.ID)
	}
	return nil
}

func (s Service) Artifacts(learnerID ID) ([]Artifact, error) {
	return s.Store.Artifacts(learnerID)
}

func (s Service) Artifact(learnerID, artifactID ID) (ArtifactWithRevisions, error) {
	artifact, err := s.Store.Artifact(artifactID)
	if err != nil {
		return ArtifactWithRevisions{}, err
	}
	if artifact.Artifact.LearnerID != learnerID {
		return ArtifactWithRevisions{}, errors.New("artifact belongs to another learner")
	}
	return artifact, nil
}

func (s Service) validateArtifactBodyAndCitations(attempt ActivityAttempt, body string, citations []Citation) error {
	if strings.TrimSpace(body) == "" {
		return errors.New("artifact body is required")
	}
	if len(body) > 1_000_000 {
		return errors.New("artifact body exceeds 1000000 characters")
	}
	if err := s.validateReadingCitationAnchors(attempt.LearnerID, attempt, citations); err != nil {
		return err
	}
	if attempt.SourcePacketID == "" {
		for _, citation := range citations {
			if err := s.validateCitation(citation, nil); err != nil {
				return err
			}
		}
		return nil
	}
	packet, err := s.Store.SourcePacket(attempt.SourcePacketID)
	if err != nil {
		return err
	}
	if sourcesClosedForAttempt(attempt, packet) && len(citations) > 0 {
		return errors.New("citations cannot be added during a closed-book stage")
	}
	allowed := make(map[ID]bool, len(packet.AllowedSegmentIDs))
	for _, id := range packet.AllowedSegmentIDs {
		allowed[id] = true
	}
	for _, citation := range citations {
		if err := s.validateCitation(citation, allowed); err != nil {
			return err
		}
	}
	return nil
}

func sourcesClosedForAttempt(attempt ActivityAttempt, _ SourcePacket) bool {
	if attempt.CurrentStageIndex < 0 {
		return false
	}
	stageIndex := attempt.CurrentStageIndex
	if stageIndex >= len(attempt.Definition.Stages) {
		if len(attempt.Definition.Stages) == 0 {
			return false
		}
		stageIndex = len(attempt.Definition.Stages) - 1
	}
	stage := attempt.Definition.Stages[stageIndex]
	return stage.ClosedBook
}

func (s Service) validateCitation(citation Citation, allowed map[ID]bool) error {
	if citation.EditionID == "" || citation.SegmentID == "" || strings.TrimSpace(citation.Locator) == "" {
		return errors.New("citations require edition_id, segment_id, and locator")
	}
	if allowed != nil && !allowed[citation.SegmentID] {
		return fmt.Errorf("segment %q is outside the activity source packet", citation.SegmentID)
	}
	segment, err := s.Store.Segment(citation.SegmentID)
	if err != nil {
		return err
	}
	if segment.EditionID != citation.EditionID || segment.StableLocator != citation.Locator {
		return errors.New("citation does not match the immutable segment locator")
	}
	return nil
}

func (s Service) validateReadingCitationAnchors(learnerID ID, attempt ActivityAttempt, citations []Citation) error {
	hasAnchors := false
	for _, citation := range citations {
		if citation.AnnotationID != "" {
			hasAnchors = true
			continue
		}
		if citation.StartOffset != 0 || citation.EndOffset != 0 || strings.TrimSpace(citation.Quote) != "" {
			return errors.New("highlighted citations require annotation_id")
		}
	}
	if !hasAnchors {
		return nil
	}
	if attempt.Definition.Kind != ActivityReading {
		return errors.New("highlighted citations require a reading activity")
	}
	annotations, err := s.Store.ReadingAnnotations(learnerID, attempt.ID)
	if err != nil {
		return err
	}
	byID := make(map[ID]ReadingAnnotation, len(annotations))
	for _, annotation := range annotations {
		byID[annotation.ID] = annotation
	}
	for _, citation := range citations {
		if citation.AnnotationID == "" {
			continue
		}
		annotation, ok := byID[citation.AnnotationID]
		if !ok {
			return fmt.Errorf("reading annotation %q does not belong to this attempt", citation.AnnotationID)
		}
		if citation.EditionID != annotation.EditionID || citation.SegmentID != annotation.SegmentID ||
			citation.Locator != annotation.Locator || citation.StartOffset != annotation.StartOffset ||
			citation.EndOffset != annotation.EndOffset || strings.TrimSpace(citation.Note) != annotation.Body {
			return fmt.Errorf("citation does not match immutable reading annotation %q", citation.AnnotationID)
		}
		segment, segmentErr := s.Store.Segment(annotation.SegmentID)
		if segmentErr != nil {
			return segmentErr
		}
		runes := []rune(segment.Body)
		if annotation.StartOffset < 0 || annotation.EndOffset > len(runes) || annotation.EndOffset <= annotation.StartOffset ||
			citation.Quote != string(runes[annotation.StartOffset:annotation.EndOffset]) {
			return fmt.Errorf("citation quote does not match immutable reading annotation %q", citation.AnnotationID)
		}
	}
	return nil
}

func (s Service) validateAttemptRevision(attempt ActivityAttempt, revisionID ID) error {
	revision, err := s.Store.ArtifactRevision(revisionID)
	if err != nil {
		return err
	}
	artifact, err := s.Store.Artifact(revision.ArtifactID)
	if err != nil {
		return err
	}
	if artifact.Artifact.LearnerID != attempt.LearnerID || artifact.Artifact.AttemptID != attempt.ID {
		return errors.New("artifact revision does not belong to this activity attempt")
	}
	return nil
}

func (s Service) StartDialogue(learnerID ID, request StartDialogueRequest) (DialogueSession, error) {
	if strings.TrimSpace(request.Mode) == "" {
		return DialogueSession{}, errors.New("dialogue mode is required")
	}
	var attempt ActivityAttempt
	var err error
	if request.AttemptID != "" {
		attempt, _, err = s.ActivityAttempt(learnerID, request.AttemptID)
		if err != nil {
			return DialogueSession{}, err
		}
	}
	dialogue := DialogueSession{
		ID: nextWorkspaceID("dialogue"), LearnerID: learnerID, AttemptID: request.AttemptID,
		SourcePacketID: attempt.SourcePacketID, Mode: strings.TrimSpace(request.Mode),
		Status: "active", CreatedAt: s.now(),
	}
	event, err := NewEvent(EventDialogueStarted, learnerID, attempt.CourseID, attempt.SessionID,
		attempt.Definition.NodeID, dialogue)
	if err != nil {
		return DialogueSession{}, err
	}
	event.At = dialogue.CreatedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return DialogueSession{}, err
	}
	return s.Store.Dialogue(dialogue.ID)
}

func (s Service) AddDialogueTurn(learnerID, dialogueID ID, request AddDialogueTurnRequest) (DialogueSession, error) {
	dialogue, err := s.Store.Dialogue(dialogueID)
	if err != nil {
		return DialogueSession{}, err
	}
	if dialogue.LearnerID != learnerID || dialogue.Status != "active" {
		return DialogueSession{}, errors.New("dialogue is not an active session for this learner")
	}
	switch request.Role {
	case DialogueLearner, DialogueTutor, DialogueSystem:
	default:
		return DialogueSession{}, errors.New("dialogue role must be learner, tutor, or system")
	}
	if strings.TrimSpace(request.Content) == "" || len(request.Content) > 100_000 {
		return DialogueSession{}, errors.New("dialogue content must contain 1 to 100000 characters")
	}
	if dialogue.AttemptID != "" {
		attempt, _, err := s.ActivityAttempt(learnerID, dialogue.AttemptID)
		if err != nil {
			return DialogueSession{}, err
		}
		if err := s.validateReadingCitationAnchors(learnerID, attempt, request.Citations); err != nil {
			return DialogueSession{}, err
		}
		for _, citation := range request.Citations {
			if attempt.SourcePacketID == "" {
				if err := s.validateCitation(citation, nil); err != nil {
					return DialogueSession{}, err
				}
				continue
			}
			packet, packetErr := s.Store.SourcePacket(attempt.SourcePacketID)
			if packetErr != nil {
				return DialogueSession{}, packetErr
			}
			if sourcesClosedForAttempt(attempt, packet) {
				return DialogueSession{}, errors.New("citations cannot be added while sources are closed for an independent stage")
			}
			allowed := map[ID]bool{}
			for _, id := range packet.AllowedSegmentIDs {
				allowed[id] = true
			}
			if err := s.validateCitation(citation, allowed); err != nil {
				return DialogueSession{}, err
			}
		}
	}
	turn := DialogueTurn{
		ID: nextWorkspaceID("turn"), DialogueID: dialogueID, Role: request.Role,
		Content: strings.TrimSpace(request.Content), Citations: request.Citations, CreatedAt: s.now(),
	}
	event, err := NewEvent(EventDialogueTurnAdded, learnerID, "", "", "", DialogueTurnAddedPayload{Turn: turn})
	if err != nil {
		return DialogueSession{}, err
	}
	event.At = turn.CreatedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return DialogueSession{}, err
	}
	return s.Store.Dialogue(dialogueID)
}

func (s Service) Dialogue(learnerID, dialogueID ID) (DialogueSession, error) {
	dialogue, err := s.Store.Dialogue(dialogueID)
	if err != nil {
		return DialogueSession{}, err
	}
	if dialogue.LearnerID != learnerID {
		return DialogueSession{}, errors.New("dialogue belongs to another learner")
	}
	return dialogue, nil
}

func (s Service) QueueAssessment(learnerID ID, request QueueAssessmentRequest) (AssessmentJob, error) {
	attempt, _, err := s.ActivityAttempt(learnerID, request.AttemptID)
	if err != nil {
		return AssessmentJob{}, err
	}
	job, err := s.newAssessmentJob(attempt, request.ArtifactRevisionID, request.Kind, false)
	if err != nil {
		return AssessmentJob{}, err
	}
	event, err := NewEvent(EventAssessmentQueued, learnerID, attempt.CourseID, attempt.SessionID,
		attempt.Definition.NodeID, job)
	if err != nil {
		return AssessmentJob{}, err
	}
	event.At = job.CreatedAt
	if err := s.Store.AppendEvent(event); err != nil {
		return AssessmentJob{}, err
	}
	return s.Store.AssessmentJob(job.ID)
}

func (s Service) newAssessmentJob(attempt ActivityAttempt, revisionID ID, requestedKind string, allowExisting bool) (AssessmentJob, error) {
	if attempt.Definition.Rubric == nil {
		return AssessmentJob{}, errors.New("activity has no assessment rubric")
	}
	if err := s.validateAttemptRevision(attempt, revisionID); err != nil {
		return AssessmentJob{}, err
	}
	revision, err := s.Store.ArtifactRevision(revisionID)
	if err != nil {
		return AssessmentJob{}, err
	}
	stage, kind, err := s.resolveAssessmentTarget(attempt, revision, requestedKind, allowExisting)
	if err != nil {
		return AssessmentJob{}, err
	}
	return AssessmentJob{
		ID: nextWorkspaceID("assessment"), LearnerID: attempt.LearnerID, AttemptID: attempt.ID,
		ArtifactRevisionID: revisionID, StageID: stage.ID, Kind: kind,
		Rubric: *attempt.Definition.Rubric, Status: AssessmentQueued, CreatedAt: s.now(),
	}, nil
}

func (s Service) resolveAssessmentTarget(attempt ActivityAttempt, revision ArtifactRevision, requestedKind string, allowExisting bool) (ActivityStage, string, error) {
	revisionStage, revisionStageIndex, found := activityStageByID(attempt.Definition, revision.StageID)
	requestedKind = strings.TrimSpace(requestedKind)
	switch attempt.Definition.Kind {
	case ActivityStudio:
		if !found {
			return ActivityStage{}, "", errors.New("studio assessment revision has no authored stage")
		}
		var target ActivityStage
		var expectedKind string
		switch revisionStage.Kind {
		case StageRevise:
			assessmentIndex := -1
			for index := revisionStageIndex + 1; index < len(attempt.Definition.Stages); index++ {
				if attempt.Definition.Stages[index].Kind == StageAssess {
					assessmentIndex = index
					target = attempt.Definition.Stages[index]
					break
				}
			}
			if assessmentIndex < 0 || attempt.Status != AttemptActive ||
				attempt.CurrentStageIndex <= revisionStageIndex || attempt.CurrentStageIndex > assessmentIndex {
				return ActivityStage{}, "", errors.New("studio blind assessment is not available at the current stage")
			}
			artifact, err := s.Store.Artifact(revision.ArtifactID)
			if err != nil {
				return ActivityStage{}, "", err
			}
			if artifact.Artifact.CurrentRevisionID != revision.ID {
				return ActivityStage{}, "", errors.New("studio blind assessment requires the current revision")
			}
			expectedKind = assessmentKindStudioBlind
		case StageTransfer:
			target = revisionStage
			expectedKind = assessmentKindStudioTransfer
			submissions, err := s.Store.StageSubmissions(attempt.ID)
			if err != nil {
				return ActivityStage{}, "", err
			}
			submitted := false
			for _, submission := range submissions {
				if submission.StageID == target.ID && submission.ArtifactRevisionID == revision.ID {
					submitted = true
					break
				}
			}
			if !submitted {
				return ActivityStage{}, "", errors.New("studio transfer must be submitted before assessment")
			}
		default:
			return ActivityStage{}, "", fmt.Errorf("studio revision stage %q cannot be assessed", revisionStage.ID)
		}
		if requestedKind != "" && requestedKind != expectedKind {
			return ActivityStage{}, "", fmt.Errorf("studio stage %q requires assessment kind %q", target.ID, expectedKind)
		}
		if !allowExisting {
			jobs, err := s.Store.AssessmentJobs(attempt.LearnerID)
			if err != nil {
				return ActivityStage{}, "", err
			}
			for _, job := range jobs {
				if job.AttemptID == attempt.ID && job.StageID == target.ID &&
					job.ArtifactRevisionID == revision.ID && job.Status != AssessmentFailed {
					return ActivityStage{}, "", errors.New("this studio stage already has an assessment job")
				}
			}
		}
		return target, expectedKind, nil
	case ActivityReading:
		if !found {
			return ActivityStage{}, "", errors.New("reading assessment revision has no authored stage")
		}
		expectedKind, err := s.validateReadingAssessmentRequest(attempt, revision.ID, allowExisting)
		if err != nil {
			return ActivityStage{}, "", err
		}
		if requestedKind != "" && requestedKind != expectedKind {
			return ActivityStage{}, "", fmt.Errorf("reading stage %q requires assessment kind %q", revisionStage.ID, expectedKind)
		}
		return revisionStage, expectedKind, nil
	default:
		if requestedKind == "" {
			requestedKind = assessmentKindFormative
		}
		return revisionStage, requestedKind, nil
	}
}

func activityStageByID(definition ActivityDefinition, stageID ID) (ActivityStage, int, bool) {
	for index, stage := range definition.Stages {
		if stage.ID == stageID {
			return stage, index, true
		}
	}
	return ActivityStage{ID: stageID}, -1, false
}

func (s Service) AssessmentJobs(learnerID ID) ([]AssessmentJob, error) {
	return s.Store.AssessmentJobs(learnerID)
}

func (s Service) AssessmentJob(learnerID, jobID ID) (AssessmentJob, error) {
	job, err := s.Store.AssessmentJob(jobID)
	if err != nil {
		return AssessmentJob{}, err
	}
	if job.LearnerID != learnerID {
		return AssessmentJob{}, errors.New("assessment job belongs to another learner")
	}
	return job, nil
}

func (s Service) CompleteAssessment(jobID ID, result AssessmentResult) (AssessmentJob, error) {
	job, err := s.Store.AssessmentJob(jobID)
	if err != nil {
		return AssessmentJob{}, err
	}
	return s.completeClaimedAssessment(job, result)
}

func (s Service) completeClaimedAssessment(job AssessmentJob, result AssessmentResult) (AssessmentJob, error) {
	if job.Status != AssessmentRunning || job.WorkerID == "" || job.AttemptCount < 1 {
		return AssessmentJob{}, errors.New("assessment job is not running")
	}
	if err := validateAssessmentResult(job.Rubric, result); err != nil {
		return AssessmentJob{}, err
	}
	attempt, err := s.Store.ActivityAttempt(job.AttemptID)
	if err != nil {
		return AssessmentJob{}, err
	}
	revision, err := s.Store.ArtifactRevision(job.ArtifactRevisionID)
	if err != nil {
		return AssessmentJob{}, err
	}
	evidence, err := s.assessmentEvidence(attempt, job, revision, result)
	if err != nil {
		return AssessmentJob{}, err
	}
	payload := ActivityAssessedPayload{
		JobID: job.ID, AttemptID: job.AttemptID, RevisionID: job.ArtifactRevisionID,
		Result: result, Evidence: evidence, WorkerID: job.WorkerID, AttemptCount: job.AttemptCount,
	}
	event, err := NewEvent(EventActivityAssessed, job.LearnerID, attempt.CourseID,
		attempt.SessionID, attempt.Definition.NodeID, payload)
	if err != nil {
		return AssessmentJob{}, err
	}
	event.At = s.now()
	if err := s.Store.AppendEvent(event); err != nil {
		return AssessmentJob{}, err
	}
	return s.Store.AssessmentJob(job.ID)
}

func (s Service) FailAssessment(jobID ID, cause error) (AssessmentJob, error) {
	job, err := s.Store.AssessmentJob(jobID)
	if err != nil {
		return AssessmentJob{}, err
	}
	return s.failClaimedAssessment(job, cause)
}

func (s Service) failClaimedAssessment(job AssessmentJob, cause error) (AssessmentJob, error) {
	if job.Status != AssessmentRunning || job.WorkerID == "" || job.AttemptCount < 1 {
		return AssessmentJob{}, errors.New("assessment job is not running")
	}
	message := "assessment failed"
	if cause != nil {
		message = strings.TrimSpace(cause.Error())
	}
	if len(message) > 2000 {
		message = message[:2000]
	}
	event, err := NewEvent(EventAssessmentFailed, job.LearnerID, "", "", "",
		AssessmentFailedPayload{JobID: job.ID, Error: message, WorkerID: job.WorkerID, AttemptCount: job.AttemptCount})
	if err != nil {
		return AssessmentJob{}, err
	}
	event.At = s.now()
	if err := s.Store.AppendEvent(event); err != nil {
		return AssessmentJob{}, err
	}
	return s.Store.AssessmentJob(job.ID)
}

func (s Service) retryClaimedAssessment(job AssessmentJob, cause error) (AssessmentJob, error) {
	if job.Status != AssessmentRunning || job.WorkerID == "" || job.AttemptCount < 1 {
		return AssessmentJob{}, errors.New("assessment job is not running")
	}
	if job.AttemptCount >= 3 {
		return s.failClaimedAssessment(job, cause)
	}
	message := "assessment attempt failed"
	if cause != nil {
		message = strings.TrimSpace(cause.Error())
	}
	if len(message) > 2000 {
		message = message[:2000]
	}
	delay := 30 * time.Second * time.Duration(1<<(job.AttemptCount-1))
	payload := AssessmentRetryScheduledPayload{
		JobID: job.ID, WorkerID: job.WorkerID, AttemptCount: job.AttemptCount,
		Error: message, AvailableAt: s.now().Add(delay),
	}
	event, err := NewEvent(EventAssessmentRetryScheduled, job.LearnerID, "", "", "", payload)
	if err != nil {
		return AssessmentJob{}, err
	}
	event.At = s.now()
	if err := s.Store.AppendEvent(event); err != nil {
		return AssessmentJob{}, err
	}
	return s.Store.AssessmentJob(job.ID)
}

func validateAssessmentResult(rubric StructuredRubric, result AssessmentResult) error {
	if result.OverallScore < 0 || result.OverallScore > 1 || result.Confidence < 0 || result.Confidence > 1 {
		return errors.New("assessment score and confidence must be between 0 and 1")
	}
	if strings.TrimSpace(result.Assessor) == "" || strings.TrimSpace(result.PolicyVersion) == "" {
		return errors.New("assessment assessor and policy_version are required")
	}
	wanted := map[ID]bool{}
	for _, criterion := range rubric.Criteria {
		wanted[criterion.ID] = true
	}
	seen := map[ID]bool{}
	for _, criterion := range result.Criteria {
		if !wanted[criterion.CriterionID] || seen[criterion.CriterionID] {
			return fmt.Errorf("assessment has unknown or duplicate criterion %q", criterion.CriterionID)
		}
		seen[criterion.CriterionID] = true
		if criterion.Score < 0 || criterion.Score > 1 || criterion.Confidence < 0 || criterion.Confidence > 1 {
			return fmt.Errorf("assessment criterion %q has invalid score or confidence", criterion.CriterionID)
		}
	}
	if !result.Abstained && len(seen) != len(wanted) {
		return errors.New("assessment must judge every rubric criterion or abstain")
	}
	return nil
}
