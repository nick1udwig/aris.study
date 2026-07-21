package aristutor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// ReadingBundle is the on-disk authoring format for Great Works reading
// material: one immutable work publication plus every source packet and
// reading guide built on that edition. Files under great-works/ use this
// shape; the validate-work and add-work CLI commands consume it.
type ReadingBundle struct {
	WorkPublication WorkPublication `json:"work_publication"`
	SourcePackets   []SourcePacket  `json:"source_packets"`
	ReadingGuides   []ReadingGuide  `json:"reading_guides"`
}

// ReadingBundleStats summarizes a validated bundle for CLI reporting.
type ReadingBundleStats struct {
	WorkID            ID
	EditionID         ID
	Segments          int
	SourcePackets     int
	ReadingGuides     int
	EstimatedMinutes  int
	PlacementDeferred int
}

// LoadReadingBundleFile decodes a reading bundle with the same strictness as
// course graphs: unknown fields and trailing JSON values are rejected.
func LoadReadingBundleFile(path string) (ReadingBundle, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ReadingBundle{}, err
	}
	var bundle ReadingBundle
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&bundle); err != nil {
		return ReadingBundle{}, fmt.Errorf("decode reading bundle: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return ReadingBundle{}, errors.New("reading bundle JSON contains trailing values")
		}
		return ReadingBundle{}, fmt.Errorf("decode trailing reading bundle JSON: %w", err)
	}
	return bundle, nil
}

// Validate runs the exact server-side publication chain offline: the work
// publication, every source packet, and every reading guide are prepared with
// the same code paths PublishWork, PublishSourcePacket, and
// PublishReadingGuide use. Capability placement (course, release, node, and
// capability references) needs the live catalog, so guides that declare it are
// counted in PlacementDeferred and checked again at publish time.
func (bundle ReadingBundle) Validate(at time.Time) (ReadingBundleStats, error) {
	stats := ReadingBundleStats{}
	prepared, err := bundle.prepare(at)
	if err != nil {
		return stats, err
	}
	stats.WorkID = prepared.WorkPublication.Work.ID
	stats.EditionID = prepared.WorkPublication.Edition.ID
	stats.Segments = len(prepared.WorkPublication.Segments)
	stats.SourcePackets = len(prepared.SourcePackets)
	stats.ReadingGuides = len(prepared.ReadingGuides)
	for _, guide := range prepared.ReadingGuides {
		for _, step := range guide.Steps {
			stats.EstimatedMinutes += step.EstimatedMinutes
		}
		if guide.CourseID != "" || len(guide.CapabilityTargets) > 0 || len(guide.PrerequisiteCapabilities) > 0 {
			stats.PlacementDeferred++
		}
	}
	return stats, nil
}

// EnsureReadingBundle publishes every missing immutable object in a validated
// bundle. Existing objects are left untouched, making this safe to call on
// each server start for checked-in Great Works content.
func (s Service) EnsureReadingBundle(bundle ReadingBundle) error {
	prepared, err := bundle.prepare(s.now())
	if err != nil {
		return err
	}

	works, err := s.Store.Works()
	if err != nil {
		return err
	}
	foundWork := false
	for _, work := range works {
		if work.ID == prepared.WorkPublication.Work.ID {
			foundWork = true
			break
		}
	}
	if !foundWork {
		if _, err := s.PublishWork(prepared.WorkPublication); err != nil {
			return fmt.Errorf("publish reading bundle work %q: %w", prepared.WorkPublication.Work.ID, err)
		}
	} else if _, err := s.Store.Edition(prepared.WorkPublication.Edition.ID); err != nil {
		return fmt.Errorf("reading bundle work %q exists without edition %q: %w",
			prepared.WorkPublication.Work.ID, prepared.WorkPublication.Edition.ID, err)
	}

	for _, packet := range prepared.SourcePackets {
		if _, err := s.Store.SourcePacket(packet.ID); err == nil {
			continue
		} else if !strings.Contains(strings.ToLower(err.Error()), "not found") {
			return err
		}
		if _, err := s.PublishSourcePacket(packet); err != nil {
			return fmt.Errorf("publish reading bundle source packet %q: %w", packet.ID, err)
		}
	}

	guides, err := s.Store.ReadingGuides()
	if err != nil {
		return err
	}
	existingGuides := make(map[string]bool, len(guides))
	for _, guide := range guides {
		existingGuides[string(guide.ID)+"\x00"+guide.Version] = true
	}
	for _, guide := range prepared.ReadingGuides {
		if existingGuides[string(guide.ID)+"\x00"+guide.Version] {
			continue
		}
		if _, err := s.PublishReadingGuide(guide); err != nil {
			return fmt.Errorf("publish reading bundle guide %q@%s: %w", guide.ID, guide.Version, err)
		}
	}
	return nil
}

func (bundle ReadingBundle) prepare(at time.Time) (ReadingBundle, error) {
	copied, err := deepCopyReadingBundle(bundle)
	if err != nil {
		return ReadingBundle{}, err
	}
	if err := copied.WorkPublication.Prepare(at); err != nil {
		return ReadingBundle{}, fmt.Errorf("work publication: %w", err)
	}
	if len(copied.SourcePackets) == 0 {
		return ReadingBundle{}, errors.New("reading bundle requires at least one source packet")
	}
	if len(copied.ReadingGuides) == 0 {
		return ReadingBundle{}, errors.New("reading bundle requires at least one reading guide")
	}
	packets := map[ID]SourcePacket{}
	for index := range copied.SourcePackets {
		packet := &copied.SourcePackets[index]
		if _, exists := packets[packet.ID]; exists {
			return ReadingBundle{}, fmt.Errorf("duplicate source packet %q", packet.ID)
		}
		if packet.EditionID != copied.WorkPublication.Edition.ID {
			return ReadingBundle{}, fmt.Errorf("source packet %q targets edition %q, not the bundle edition %q",
				packet.ID, packet.EditionID, copied.WorkPublication.Edition.ID)
		}
		if err := packet.Prepare(copied.WorkPublication.Segments, at); err != nil {
			return ReadingBundle{}, fmt.Errorf("source packet %q: %w", packet.ID, err)
		}
		packets[packet.ID] = *packet
	}
	seenGuides := map[ID]bool{}
	for index := range copied.ReadingGuides {
		guide := &copied.ReadingGuides[index]
		if seenGuides[guide.ID] {
			return ReadingBundle{}, fmt.Errorf("duplicate reading guide %q", guide.ID)
		}
		seenGuides[guide.ID] = true
		packet, exists := packets[guide.SourcePacketID]
		if !exists {
			return ReadingBundle{}, fmt.Errorf("reading guide %q names source packet %q that is not in the bundle",
				guide.ID, guide.SourcePacketID)
		}
		definition, err := guide.Prepare(copied.WorkPublication, packet, at)
		if err != nil {
			return ReadingBundle{}, fmt.Errorf("reading guide %q: %w", guide.ID, err)
		}
		if err := definition.Validate(); err != nil {
			return ReadingBundle{}, fmt.Errorf("reading guide %q activity: %w", guide.ID, err)
		}
	}
	return copied, nil
}

// MarshalAuthoredReadingBundle renders a bundle with only authored fields:
// server-computed values (hashes, fingerprints, activity identity, created_at
// stamps, defaulted ordinals) and empty placeholders are stripped so the JSON
// matches what a great-works/ author writes by hand.
func MarshalAuthoredReadingBundle(bundle ReadingBundle) ([]byte, error) {
	data, err := json.Marshal(bundle)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(data, &generic); err != nil {
		return nil, err
	}
	cleaned := stripComputedBundleFields(generic)
	rendered, err := json.MarshalIndent(cleaned, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(rendered, '\n'), nil
}

func stripComputedBundleFields(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, entry := range typed {
			cleaned := stripComputedBundleFields(entry)
			switch inner := cleaned.(type) {
			case string:
				if inner == "" || (key == "created_at" && inner == "0001-01-01T00:00:00Z") {
					delete(typed, key)
					continue
				}
			case float64:
				if key == "ordinal" && inner == 0 {
					delete(typed, key)
					continue
				}
			case map[string]any:
				if len(inner) == 0 {
					delete(typed, key)
					continue
				}
			}
			typed[key] = cleaned
		}
		return typed
	case []any:
		for index, entry := range typed {
			typed[index] = stripComputedBundleFields(entry)
		}
		return typed
	default:
		return value
	}
}

func deepCopyReadingBundle(bundle ReadingBundle) (ReadingBundle, error) {
	data, err := json.Marshal(bundle)
	if err != nil {
		return ReadingBundle{}, err
	}
	var copied ReadingBundle
	if err := json.Unmarshal(data, &copied); err != nil {
		return ReadingBundle{}, err
	}
	return copied, nil
}
