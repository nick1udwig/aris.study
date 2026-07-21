package arisstudy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ActivityKind is intentionally broader than a lesson screen. It gives every
// learning mode the same durable contract.
type ActivityKind string

const (
	ActivityLesson         ActivityKind = "lesson"
	ActivitySourceResponse ActivityKind = "source_response"
	ActivityStudio         ActivityKind = "studio"
	ActivityDialogue       ActivityKind = "dialogue"
	ActivityReading        ActivityKind = "reading"
	ActivityTransfer       ActivityKind = "transfer"
)

type ActivityStageKind string

const (
	StageOrient   ActivityStageKind = "orient"
	StageAttempt  ActivityStageKind = "attempt"
	StageCoach    ActivityStageKind = "coach"
	StageRevise   ActivityStageKind = "revise"
	StageReflect  ActivityStageKind = "reflect"
	StageAssess   ActivityStageKind = "assess"
	StageTransfer ActivityStageKind = "transfer"
)

type ActivityStage struct {
	ID                  ID                `json:"id"`
	Kind                ActivityStageKind `json:"kind"`
	Title               string            `json:"title"`
	Instructions        string            `json:"instructions,omitempty"`
	EstimatedMinutes    int               `json:"estimated_minutes,omitempty"`
	RequiresArtifact    bool              `json:"requires_artifact,omitempty"`
	RequiresDialogue    bool              `json:"requires_dialogue,omitempty"`
	RequiresAssessment  bool              `json:"requires_assessment,omitempty"`
	RequiresAnnotations int               `json:"requires_annotations,omitempty"`
	Independent         bool              `json:"independent,omitempty"`
	ClosedBook          bool              `json:"closed_book,omitempty"`
	DelayedHours        float64           `json:"delayed_hours,omitempty"`
	Novelty             NoveltyClass      `json:"novelty,omitempty"`
	EvidenceContext     EvidenceContext   `json:"evidence_context,omitempty"`
	WithholdFeedback    bool              `json:"withhold_feedback,omitempty"`
	Required            bool              `json:"required"`
}

type SupportPolicy struct {
	MaxAssistanceLevel int      `json:"max_assistance_level"`
	AllowedKinds       []string `json:"allowed_kinds,omitempty"`
	RevealRubric       bool     `json:"reveal_rubric,omitempty"`
	RevealSources      bool     `json:"reveal_sources,omitempty"`
}

type RubricLevel struct {
	Score       float64 `json:"score"`
	Label       string  `json:"label"`
	Description string  `json:"description"`
}

type RubricCriterion struct {
	ID                    ID            `json:"id"`
	Title                 string        `json:"title"`
	Description           string        `json:"description"`
	Weight                float64       `json:"weight"`
	Capability            CapabilityRef `json:"capability,omitempty"`
	CapabilityCriterionID ID            `json:"capability_criterion_id,omitempty"`
	Levels                []RubricLevel `json:"levels"`
}

type StructuredRubric struct {
	ID       ID                `json:"id"`
	Version  string            `json:"version"`
	Title    string            `json:"title"`
	Criteria []RubricCriterion `json:"criteria"`
}

type ActivityDefinition struct {
	ID                       ID                      `json:"id"`
	Version                  string                  `json:"version"`
	Kind                     ActivityKind            `json:"kind"`
	Title                    string                  `json:"title"`
	Instructions             string                  `json:"instructions,omitempty"`
	CourseID                 ID                      `json:"course_id,omitempty"`
	ReleaseID                ID                      `json:"release_id,omitempty"`
	NodeID                   ID                      `json:"node_id,omitempty"`
	CapabilityTargets        []CapabilityRef         `json:"capability_targets,omitempty"`
	PrerequisiteCapabilities []CapabilityRequirement `json:"prerequisite_capabilities,omitempty"`
	CompletionPrerequisites  []ActivityRef           `json:"completion_prerequisites,omitempty"`
	Stages                   []ActivityStage         `json:"stages"`
	SourcePacketID           ID                      `json:"source_packet_id,omitempty"`
	Support                  SupportPolicy           `json:"support"`
	Rubric                   *StructuredRubric       `json:"rubric,omitempty"`
	EstimatedMinutes         int                     `json:"estimated_minutes"`
	CreatedAt                time.Time               `json:"created_at"`
}

func (definition ActivityDefinition) Validate() error {
	if definition.ID == "" || strings.TrimSpace(definition.Version) == "" {
		return errors.New("activity id and version are required")
	}
	switch definition.Kind {
	case ActivityLesson, ActivitySourceResponse, ActivityStudio, ActivityDialogue, ActivityReading, ActivityTransfer:
	default:
		return fmt.Errorf("unsupported activity kind %q", definition.Kind)
	}
	if strings.TrimSpace(definition.Title) == "" {
		return errors.New("activity title is required")
	}
	if definition.EstimatedMinutes < 1 || definition.EstimatedMinutes > 480 {
		return errors.New("activity estimated_minutes must be between 1 and 480")
	}
	if len(definition.Stages) == 0 {
		return errors.New("activity requires at least one stage")
	}
	seen := map[ID]bool{}
	for _, stage := range definition.Stages {
		if stage.ID == "" || strings.TrimSpace(stage.Title) == "" {
			return errors.New("activity stages require an id and title")
		}
		if seen[stage.ID] {
			return fmt.Errorf("duplicate activity stage %q", stage.ID)
		}
		seen[stage.ID] = true
		switch stage.Kind {
		case StageOrient, StageAttempt, StageCoach, StageRevise, StageReflect, StageAssess, StageTransfer:
		default:
			return fmt.Errorf("activity stage %q has unsupported kind %q", stage.ID, stage.Kind)
		}
		if stage.EstimatedMinutes < 0 || stage.EstimatedMinutes > 480 || stage.DelayedHours < 0 {
			return fmt.Errorf("activity stage %q has invalid timing", stage.ID)
		}
		if stage.RequiresAnnotations < 0 || stage.RequiresAnnotations > 50 {
			return fmt.Errorf("activity stage %q has invalid annotation requirement", stage.ID)
		}
		switch stage.EvidenceContext {
		case "", EvidenceContextScaffolded, EvidenceContextUnprimed, EvidenceContextAuthentic:
		default:
			return fmt.Errorf("activity stage %q has invalid evidence context %q", stage.ID, stage.EvidenceContext)
		}
	}
	if definition.Support.MaxAssistanceLevel < 0 || definition.Support.MaxAssistanceLevel > 5 {
		return errors.New("support max_assistance_level must be between 0 and 5")
	}
	if definition.Rubric != nil {
		if err := definition.Rubric.Validate(); err != nil {
			return err
		}
	}
	if definition.Kind == ActivityStudio {
		if definition.Rubric == nil {
			return errors.New("studio activities require a structured rubric")
		}
		if err := validateStudioStages(definition.Stages); err != nil {
			return err
		}
	}
	for _, target := range definition.CapabilityTargets {
		if target.CourseID == "" || target.ReleaseID == "" || target.CapabilityID == "" {
			return errors.New("activity capability references must be release-qualified")
		}
	}
	for _, requirement := range definition.PrerequisiteCapabilities {
		target := requirement.Capability
		if target.CourseID == "" || target.ReleaseID == "" || target.CapabilityID == "" {
			return errors.New("activity capability references must be release-qualified")
		}
		switch requirement.MinimumLevel {
		case CapabilityReadyToLayer, CapabilityIndependentlyConfirmed, CapabilityDurable, CapabilityAutomatic:
		default:
			return fmt.Errorf("activity prerequisite %q has invalid minimum level %q", target.QualifiedID(), requirement.MinimumLevel)
		}
	}
	seenPrerequisites := map[string]bool{}
	for _, prerequisite := range definition.CompletionPrerequisites {
		if prerequisite.ID == "" || strings.TrimSpace(prerequisite.Version) == "" {
			return errors.New("activity completion prerequisites must be version-qualified")
		}
		key := prerequisite.QualifiedID()
		if seenPrerequisites[key] {
			return fmt.Errorf("duplicate activity completion prerequisite %q", key)
		}
		seenPrerequisites[key] = true
	}
	return nil
}

func validateStudioStages(stages []ActivityStage) error {
	required := []ActivityStageKind{StageAttempt, StageCoach, StageRevise, StageReflect, StageAssess, StageTransfer}
	if len(stages) != len(required) {
		return fmt.Errorf("studio activities require exactly %d bounded stages", len(required))
	}
	for index, kind := range required {
		if stages[index].Kind != kind {
			return fmt.Errorf("studio stage %d must be %q, got %q", index+1, kind, stages[index].Kind)
		}
		if !stages[index].Required {
			return fmt.Errorf("studio stage %q must be required", stages[index].ID)
		}
	}
	if !stages[0].RequiresArtifact || !stages[0].Independent {
		return errors.New("studio initial attempt must require an independent artifact")
	}
	if !stages[1].RequiresDialogue || !stages[3].RequiresDialogue {
		return errors.New("studio coach and critic stages must require bounded dialogue")
	}
	if !stages[2].RequiresArtifact || !stages[4].RequiresArtifact || !stages[4].RequiresAssessment {
		return errors.New("studio revision and blind-assessment stages must preserve and assess an artifact")
	}
	if !stages[4].WithholdFeedback || !stages[5].WithholdFeedback {
		return errors.New("studio assessment feedback must remain sealed through the transfer stage")
	}
	if !stages[5].RequiresArtifact || !stages[5].Independent || stages[5].DelayedHours < 24 || stages[5].Novelty != NoveltyTransfer {
		return errors.New("studio transfer must be an independent artifact delayed by at least 24 hours and marked transfer")
	}
	return nil
}

func (rubric StructuredRubric) Validate() error {
	if rubric.ID == "" || strings.TrimSpace(rubric.Version) == "" || strings.TrimSpace(rubric.Title) == "" {
		return errors.New("rubric id, version, and title are required")
	}
	if len(rubric.Criteria) == 0 {
		return errors.New("rubric requires at least one criterion")
	}
	seen := map[ID]bool{}
	weight := 0.0
	for _, criterion := range rubric.Criteria {
		if criterion.ID == "" || strings.TrimSpace(criterion.Title) == "" || strings.TrimSpace(criterion.Description) == "" {
			return errors.New("rubric criteria require an id, title, and description")
		}
		if seen[criterion.ID] {
			return fmt.Errorf("duplicate rubric criterion %q", criterion.ID)
		}
		seen[criterion.ID] = true
		if criterion.Weight <= 0 || criterion.Weight > 1 {
			return fmt.Errorf("rubric criterion %q weight must be in (0, 1]", criterion.ID)
		}
		if (criterion.Capability == CapabilityRef{}) != (criterion.CapabilityCriterionID == "") {
			return fmt.Errorf("rubric criterion %q must declare capability and capability_criterion_id together", criterion.ID)
		}
		weight += criterion.Weight
		if len(criterion.Levels) < 2 {
			return fmt.Errorf("rubric criterion %q requires at least two anchored levels", criterion.ID)
		}
		last := -1.0
		for _, level := range criterion.Levels {
			if level.Score < 0 || level.Score > 1 || level.Score <= last || strings.TrimSpace(level.Description) == "" {
				return fmt.Errorf("rubric criterion %q has invalid level anchors", criterion.ID)
			}
			last = level.Score
		}
	}
	if weight < .999 || weight > 1.001 {
		return fmt.Errorf("rubric criterion weights must sum to 1, got %.3f", weight)
	}
	return nil
}

func canonicalJSONFingerprint(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

func sortedCapabilityTargets(targets []CapabilityRef) []CapabilityRef {
	result := append([]CapabilityRef(nil), targets...)
	sort.Slice(result, func(i, j int) bool { return result[i].QualifiedID() < result[j].QualifiedID() })
	return result
}
