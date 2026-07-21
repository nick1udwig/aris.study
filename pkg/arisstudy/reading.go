package arisstudy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type ReadingPhase string

const (
	ReadingBefore  ReadingPhase = "before"
	ReadingDuring  ReadingPhase = "during"
	ReadingAfter   ReadingPhase = "after"
	ReadingDelayed ReadingPhase = "delayed"
)

type ReadingGuideStep struct {
	ID                  ID           `json:"id"`
	Phase               ReadingPhase `json:"phase"`
	Title               string       `json:"title"`
	Prompt              string       `json:"prompt"`
	SegmentIDs          []ID         `json:"segment_ids,omitempty"`
	SpoilerCeiling      int          `json:"spoiler_ceiling,omitempty"`
	AnnotationPrompts   []string     `json:"annotation_prompts,omitempty"`
	RequiredAnnotations int          `json:"required_annotations,omitempty"`
	EstimatedMinutes    int          `json:"estimated_minutes"`
	DelayedHours        float64      `json:"delayed_hours,omitempty"`
	Assess              bool         `json:"assess,omitempty"`
}

type ReadingGuide struct {
	ID                       ID                 `json:"id"`
	Version                  string             `json:"version"`
	Title                    string             `json:"title"`
	Description              string             `json:"description,omitempty"`
	WorkID                   ID                 `json:"work_id"`
	EditionID                ID                 `json:"edition_id"`
	ActivityID               ID                 `json:"activity_id"`
	ActivityVersion          string             `json:"activity_version"`
	SourcePacketID           ID                 `json:"source_packet_id"`
	CourseID                 ID                 `json:"course_id,omitempty"`
	ReleaseID                ID                 `json:"release_id,omitempty"`
	NodeID                   ID                 `json:"node_id,omitempty"`
	CapabilityTargets        []CapabilityRef    `json:"capability_targets,omitempty"`
	PrerequisiteCapabilities []CapabilityRef    `json:"prerequisite_capabilities,omitempty"`
	Themes                   []string           `json:"themes,omitempty"`
	Difficulty               int                `json:"difficulty"`
	Steps                    []ReadingGuideStep `json:"steps"`
	Rubric                   StructuredRubric   `json:"rubric"`
	CreatedAt                time.Time          `json:"created_at"`
}

type ReadingAnnotationKind string

const (
	AnnotationMarginalia ReadingAnnotationKind = "marginalia"
	AnnotationQuestion   ReadingAnnotationKind = "question"
	AnnotationClaim      ReadingAnnotationKind = "claim"
	AnnotationEvidence   ReadingAnnotationKind = "evidence"
	AnnotationVocabulary ReadingAnnotationKind = "vocabulary"
)

type ReadingAnnotation struct {
	ID          ID                    `json:"id"`
	LearnerID   ID                    `json:"learner_id"`
	AttemptID   ID                    `json:"attempt_id"`
	StepID      ID                    `json:"step_id"`
	EditionID   ID                    `json:"edition_id"`
	SegmentID   ID                    `json:"segment_id"`
	Locator     string                `json:"locator"`
	StartOffset int                   `json:"start_offset"`
	EndOffset   int                   `json:"end_offset"`
	QuoteHash   string                `json:"quote_hash"`
	Kind        ReadingAnnotationKind `json:"kind"`
	Body        string                `json:"body"`
	CreatedAt   time.Time             `json:"created_at"`
}

type AddReadingAnnotationRequest struct {
	SegmentID   ID                    `json:"segment_id"`
	StartOffset int                   `json:"start_offset"`
	EndOffset   int                   `json:"end_offset"`
	Kind        ReadingAnnotationKind `json:"kind"`
	Body        string                `json:"body"`
}

type ReadingRecommendation struct {
	Guide            ReadingGuide `json:"guide"`
	Score            float64      `json:"score"`
	Why              string       `json:"why"`
	Readiness        string       `json:"readiness"`
	GoalServed       string       `json:"goal_served,omitempty"`
	EstimatedMinutes int          `json:"estimated_minutes"`
	Completed        bool         `json:"completed,omitempty"`
}

type ReadingRecommendationSet struct {
	PolicyVersion string                  `json:"policy_version"`
	Recommended   *ReadingRecommendation  `json:"recommended,omitempty"`
	Alternatives  []ReadingRecommendation `json:"alternatives,omitempty"`
	Explanation   string                  `json:"explanation"`
}

type ReadingAnnotationAddedPayload struct {
	Annotation ReadingAnnotation `json:"annotation"`
}

func (guide *ReadingGuide) Prepare(publication WorkPublication, packet SourcePacket, at time.Time) (ActivityDefinition, error) {
	if guide.ID == "" || strings.TrimSpace(guide.Version) == "" || strings.TrimSpace(guide.Title) == "" {
		return ActivityDefinition{}, errors.New("reading guide id, version, and title are required")
	}
	if guide.WorkID != publication.Work.ID || guide.EditionID != publication.Edition.ID ||
		guide.SourcePacketID != packet.ID || packet.EditionID != guide.EditionID {
		return ActivityDefinition{}, errors.New("reading guide work, edition, and source packet must identify one immutable publication")
	}
	if publication.Edition.Rights == RightsRestricted {
		return ActivityDefinition{}, errors.New("reading guide edition is not cleared for learner access")
	}
	if guide.Difficulty < 1 || guide.Difficulty > 5 {
		return ActivityDefinition{}, errors.New("reading guide difficulty must be between 1 and 5")
	}
	if len(guide.Steps) < 4 {
		return ActivityDefinition{}, errors.New("reading guide requires before, during, after, and delayed steps")
	}
	if err := guide.Rubric.Validate(); err != nil {
		return ActivityDefinition{}, err
	}
	packetSegments := map[ID]bool{}
	for _, id := range packet.AllowedSegmentIDs {
		packetSegments[id] = true
	}
	segmentByID := map[ID]Segment{}
	for _, segment := range publication.Segments {
		segmentByID[segment.ID] = segment
	}
	phaseRank := map[ReadingPhase]int{ReadingBefore: 0, ReadingDuring: 1, ReadingAfter: 2, ReadingDelayed: 3}
	lastRank := -1
	seenSteps := map[ID]bool{}
	phaseCounts := map[ReadingPhase]int{}
	seenSegments := map[ID]bool{}
	estimated := 0
	stages := make([]ActivityStage, 0, len(guide.Steps))
	for _, step := range guide.Steps {
		rank, ok := phaseRank[step.Phase]
		if !ok || rank < lastRank || step.ID == "" || seenSteps[step.ID] || strings.TrimSpace(step.Title) == "" || strings.TrimSpace(step.Prompt) == "" {
			return ActivityDefinition{}, fmt.Errorf("reading guide has invalid step %q or phase order", step.ID)
		}
		lastRank = rank
		phaseCounts[step.Phase]++
		seenSteps[step.ID] = true
		if step.EstimatedMinutes < 1 || step.EstimatedMinutes > 240 {
			return ActivityDefinition{}, fmt.Errorf("reading step %q has invalid estimated minutes", step.ID)
		}
		estimated += step.EstimatedMinutes
		stage := ActivityStage{
			ID: step.ID, Title: step.Title, Instructions: step.Prompt,
			EstimatedMinutes: step.EstimatedMinutes, RequiresAnnotations: step.RequiredAnnotations,
			Required: true,
		}
		switch step.Phase {
		case ReadingBefore:
			stage.Kind = StageOrient
			if len(step.SegmentIDs) != 0 || step.RequiredAnnotations != 0 || step.Assess {
				return ActivityDefinition{}, errors.New("before-reading steps cannot reveal sources, require annotations, or assess")
			}
		case ReadingDuring:
			stage.Kind = StageAttempt
			if len(step.SegmentIDs) == 0 {
				return ActivityDefinition{}, fmt.Errorf("during-reading step %q requires segments", step.ID)
			}
			for _, segmentID := range step.SegmentIDs {
				segment, exists := segmentByID[segmentID]
				if !exists || !packetSegments[segmentID] || seenSegments[segmentID] || segment.SpoilerLevel > step.SpoilerCeiling {
					return ActivityDefinition{}, fmt.Errorf("reading step %q violates segment or spoiler boundary at %q", step.ID, segmentID)
				}
				seenSegments[segmentID] = true
			}
			if step.RequiredAnnotations > 0 && len(step.AnnotationPrompts) == 0 {
				return ActivityDefinition{}, fmt.Errorf("reading step %q requires an annotation prompt", step.ID)
			}
			if step.Assess {
				return ActivityDefinition{}, fmt.Errorf("during-reading step %q cannot queue an artifact assessment", step.ID)
			}
		case ReadingAfter:
			stage.Kind = StageReflect
			stage.RequiresArtifact = true
			stage.Independent = true
			stage.Novelty = NoveltyAcquisition
			stage.EvidenceContext = EvidenceContextAuthentic
			if len(step.SegmentIDs) != 0 || step.RequiredAnnotations != 0 || !step.Assess {
				return ActivityDefinition{}, errors.New("after-reading step must assess an artifact without redefining source access")
			}
		case ReadingDelayed:
			stage.Kind = StageTransfer
			stage.RequiresArtifact = true
			stage.Independent = true
			stage.ClosedBook = true
			stage.Novelty = NoveltyTransfer
			stage.EvidenceContext = EvidenceContextAuthentic
			stage.DelayedHours = step.DelayedHours
			stage.WithholdFeedback = true
			if step.DelayedHours < 24 || len(step.SegmentIDs) != 0 || step.RequiredAnnotations != 0 || !step.Assess {
				return ActivityDefinition{}, errors.New("delayed reading step must assess closed-book retrieval delayed at least 24 hours")
			}
		}
		stages = append(stages, stage)
	}
	if phaseCounts[ReadingBefore] != 1 || phaseCounts[ReadingDuring] == 0 ||
		phaseCounts[ReadingAfter] != 1 || phaseCounts[ReadingDelayed] != 1 ||
		guide.Steps[0].Phase != ReadingBefore ||
		guide.Steps[len(guide.Steps)-2].Phase != ReadingAfter ||
		guide.Steps[len(guide.Steps)-1].Phase != ReadingDelayed {
		return ActivityDefinition{}, errors.New("reading guide requires one before step, one or more during steps, one after step, and one delayed retrieval step")
	}
	if len(seenSegments) != len(packet.AllowedSegmentIDs) {
		return ActivityDefinition{}, errors.New("every allowed source segment must appear in exactly one during-reading step")
	}
	guide.ActivityID = ID("reading:" + string(guide.ID))
	guide.ActivityVersion = guide.Version
	guide.CreatedAt = at
	guide.Themes = normalizedReadingTags(guide.Themes)
	guide.CapabilityTargets = sortedCapabilityTargets(guide.CapabilityTargets)
	guide.PrerequisiteCapabilities = sortedCapabilityTargets(guide.PrerequisiteCapabilities)
	return ActivityDefinition{
		ID: guide.ActivityID, Version: guide.ActivityVersion, Kind: ActivityReading,
		Title: guide.Title, Instructions: guide.Description, CourseID: guide.CourseID,
		ReleaseID: guide.ReleaseID, NodeID: guide.NodeID,
		CapabilityTargets: guide.CapabilityTargets, Stages: stages,
		SourcePacketID: guide.SourcePacketID,
		Support:        SupportPolicy{MaxAssistanceLevel: 2, AllowedKinds: []string{"vocabulary", "socratic_question"}, RevealRubric: true},
		Rubric:         &guide.Rubric, EstimatedMinutes: estimated, CreatedAt: at,
	}, nil
}

func normalizedReadingTags(values []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	sort.Strings(result)
	return result
}
