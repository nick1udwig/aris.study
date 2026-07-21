package arisstudy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

type RightsStatus string

const (
	RightsPublicDomain RightsStatus = "public_domain"
	RightsLicensed     RightsStatus = "licensed"
	RightsCleared      RightsStatus = "rights_cleared"
	RightsRestricted   RightsStatus = "restricted"
)

type Work struct {
	ID          ID        `json:"id"`
	Title       string    `json:"title"`
	Creator     string    `json:"creator,omitempty"`
	Kind        string    `json:"kind,omitempty"`
	Description string    `json:"description,omitempty"`
	Subjects    []string  `json:"subjects,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Edition struct {
	ID               ID           `json:"id"`
	WorkID           ID           `json:"work_id"`
	Title            string       `json:"title"`
	Language         string       `json:"language,omitempty"`
	PublicationLabel string       `json:"publication_label,omitempty"`
	Rights           RightsStatus `json:"rights"`
	RightsNote       string       `json:"rights_note,omitempty"`
	SourceURL        string       `json:"source_url,omitempty"`
	ContentHash      string       `json:"content_hash"`
	Version          string       `json:"version"`
	CreatedAt        time.Time    `json:"created_at"`
}

type Segment struct {
	ID            ID        `json:"id"`
	EditionID     ID        `json:"edition_id"`
	ParentID      ID        `json:"parent_id,omitempty"`
	Ordinal       int       `json:"ordinal"`
	Title         string    `json:"title,omitempty"`
	StableLocator string    `json:"stable_locator"`
	Body          string    `json:"body"`
	SpoilerLevel  int       `json:"spoiler_level,omitempty"`
	ContentHash   string    `json:"content_hash"`
	CreatedAt     time.Time `json:"created_at"`
}

type WorkPublication struct {
	Work     Work      `json:"work"`
	Edition  Edition   `json:"edition"`
	Segments []Segment `json:"segments"`
}

type WorkCatalogEntry struct {
	Work     Work      `json:"work"`
	Editions []Edition `json:"editions"`
}

type SourcePacket struct {
	ID                 ID        `json:"id"`
	EditionID          ID        `json:"edition_id"`
	Title              string    `json:"title"`
	Version            string    `json:"version"`
	Instructions       string    `json:"instructions,omitempty"`
	CitationStyle      string    `json:"citation_style,omitempty"`
	ClosedBook         bool      `json:"closed_book,omitempty"`
	AllowedSegmentIDs  []ID      `json:"allowed_segment_ids"`
	WithheldSegmentIDs []ID      `json:"withheld_segment_ids,omitempty"`
	Fingerprint        string    `json:"fingerprint"`
	CreatedAt          time.Time `json:"created_at"`
}

type SourcePacketView struct {
	ID            ID        `json:"id"`
	EditionID     ID        `json:"edition_id"`
	Title         string    `json:"title"`
	Version       string    `json:"version"`
	Instructions  string    `json:"instructions,omitempty"`
	CitationStyle string    `json:"citation_style,omitempty"`
	ClosedBook    bool      `json:"closed_book,omitempty"`
	Fingerprint   string    `json:"fingerprint"`
	Segments      []Segment `json:"segments"`
	WithheldCount int       `json:"withheld_count"`
}

type ActivitySourceAccess struct {
	Available    bool              `json:"available"`
	ClosedReason string            `json:"closed_reason,omitempty"`
	Packet       *SourcePacketView `json:"packet,omitempty"`
}

type Citation struct {
	EditionID    ID     `json:"edition_id"`
	SegmentID    ID     `json:"segment_id"`
	Locator      string `json:"locator"`
	AnnotationID ID     `json:"annotation_id,omitempty"`
	StartOffset  int    `json:"start_offset,omitempty"`
	EndOffset    int    `json:"end_offset,omitempty"`
	Quote        string `json:"quote,omitempty"`
	Note         string `json:"note,omitempty"`
}

func (publication *WorkPublication) Prepare(at time.Time) error {
	publication.Work.ID = ID(strings.TrimSpace(string(publication.Work.ID)))
	publication.Edition.ID = ID(strings.TrimSpace(string(publication.Edition.ID)))
	if publication.Work.ID == "" || publication.Edition.ID == "" {
		return errors.New("work and edition ids are required")
	}
	if strings.TrimSpace(publication.Work.Title) == "" || strings.TrimSpace(publication.Edition.Title) == "" {
		return errors.New("work and edition titles are required")
	}
	if publication.Edition.WorkID == "" {
		publication.Edition.WorkID = publication.Work.ID
	}
	if publication.Edition.WorkID != publication.Work.ID {
		return errors.New("edition work_id must match the published work")
	}
	switch publication.Edition.Rights {
	case RightsPublicDomain, RightsLicensed, RightsCleared, RightsRestricted:
	default:
		return fmt.Errorf("unsupported rights status %q", publication.Edition.Rights)
	}
	if strings.TrimSpace(publication.Edition.Version) == "" {
		return errors.New("edition version is required")
	}
	if len(publication.Segments) == 0 {
		return errors.New("edition requires at least one segment")
	}
	seenIDs := map[ID]bool{}
	seenLocators := map[string]bool{}
	combined := strings.Builder{}
	for index := range publication.Segments {
		segment := &publication.Segments[index]
		if segment.ID == "" || strings.TrimSpace(segment.StableLocator) == "" || strings.TrimSpace(segment.Body) == "" {
			return errors.New("segments require an id, stable_locator, and body")
		}
		if seenIDs[segment.ID] || seenLocators[segment.StableLocator] {
			return fmt.Errorf("duplicate segment identity or locator %q", segment.StableLocator)
		}
		seenIDs[segment.ID] = true
		seenLocators[segment.StableLocator] = true
		segment.EditionID = publication.Edition.ID
		if segment.Ordinal == 0 {
			segment.Ordinal = index + 1
		}
		if segment.Ordinal < 1 || segment.SpoilerLevel < 0 {
			return fmt.Errorf("segment %q has invalid ordinal or spoiler level", segment.ID)
		}
		if segment.ParentID != "" && segment.ParentID == segment.ID {
			return fmt.Errorf("segment %q cannot parent itself", segment.ID)
		}
		segment.ContentHash = textDigest(segment.Body)
		segment.CreatedAt = at
		combined.WriteString(string(segment.ID))
		combined.WriteByte('\n')
		combined.WriteString(segment.ContentHash)
		combined.WriteByte('\n')
	}
	for _, segment := range publication.Segments {
		if segment.ParentID != "" && !seenIDs[segment.ParentID] {
			return fmt.Errorf("segment %q names unknown parent %q", segment.ID, segment.ParentID)
		}
	}
	publication.Edition.ContentHash = textDigest(combined.String())
	publication.Work.CreatedAt = at
	publication.Edition.CreatedAt = at
	return nil
}

func (packet *SourcePacket) Prepare(segments []Segment, at time.Time) error {
	if packet.ID == "" || packet.EditionID == "" || strings.TrimSpace(packet.Title) == "" || strings.TrimSpace(packet.Version) == "" {
		return errors.New("source packet id, edition_id, title, and version are required")
	}
	if len(packet.AllowedSegmentIDs) == 0 {
		return errors.New("source packet requires at least one allowed segment")
	}
	available := map[ID]bool{}
	for _, segment := range segments {
		if segment.EditionID == packet.EditionID {
			available[segment.ID] = true
		}
	}
	seen := map[ID]string{}
	for _, item := range []struct {
		label string
		ids   []ID
	}{{"allowed", packet.AllowedSegmentIDs}, {"withheld", packet.WithheldSegmentIDs}} {
		for _, segmentID := range item.ids {
			if !available[segmentID] {
				return fmt.Errorf("%s source packet segment %q is not in edition %q", item.label, segmentID, packet.EditionID)
			}
			if previous := seen[segmentID]; previous != "" {
				return fmt.Errorf("source packet segment %q is both %s and %s", segmentID, previous, item.label)
			}
			seen[segmentID] = item.label
		}
	}
	packet.CreatedAt = at
	fingerprint, err := canonicalJSONFingerprint(struct {
		EditionID         ID
		Version           string
		Allowed, Withheld []ID
		ClosedBook        bool
	}{packet.EditionID, packet.Version, packet.AllowedSegmentIDs, packet.WithheldSegmentIDs, packet.ClosedBook})
	if err != nil {
		return err
	}
	packet.Fingerprint = fingerprint
	return nil
}

func textDigest(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}
