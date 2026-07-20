package aristutor

import (
	"strings"
	"testing"
	"time"
)

func TestEnsureExampleLibraryPublishesUsableIliadGuideIdempotently(t *testing.T) {
	service := NewService(newTestStore(t), stubPlanner{})
	service.Clock = fixedTestClock{at: time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)}
	if err := service.EnsureExampleLibrary(); err != nil {
		t.Fatalf("EnsureExampleLibrary() error = %v", err)
	}
	if err := service.EnsureExampleLibrary(); err != nil {
		t.Fatalf("second EnsureExampleLibrary() error = %v", err)
	}

	works, err := service.AvailableWorks()
	if err != nil {
		t.Fatalf("AvailableWorks() error = %v", err)
	}
	found := false
	for _, entry := range works {
		if entry.Work.ID != ExampleIliadWorkID {
			continue
		}
		found = true
		if entry.Work.Title != "The Iliad" || len(entry.Editions) != 1 || entry.Editions[0].SourceURL != ExampleIliadSourceURL {
			t.Fatalf("Iliad catalog entry = %+v", entry)
		}
	}
	if !found {
		t.Fatalf("works = %+v, want built-in Iliad", works)
	}

	segments, err := service.Store.Segments(ExampleIliadEditionID)
	if err != nil {
		t.Fatalf("Segments() error = %v", err)
	}
	if len(segments) != 3 || !strings.Contains(segments[0].Body, "Sing the wrath") {
		t.Fatalf("Iliad segments = %+v, want three Book I opening passages", segments)
	}
	packet, err := service.Store.SourcePacket(ExampleIliadPacketID)
	if err != nil || len(packet.AllowedSegmentIDs) != 3 {
		t.Fatalf("Iliad packet = %+v error=%v", packet, err)
	}

	guides, err := service.ReadingGuides()
	if err != nil {
		t.Fatalf("ReadingGuides() error = %v", err)
	}
	if len(guides) != 1 || guides[0].ID != ExampleIliadGuideID || len(guides[0].Steps) != 6 {
		t.Fatalf("reading guides = %+v, want one complete Iliad guide", guides)
	}
	definition, err := service.Store.ActivityDefinition(guides[0].ActivityID, guides[0].ActivityVersion)
	if err != nil || definition.Kind != ActivityReading || len(definition.Stages) != 6 {
		t.Fatalf("Iliad activity = %+v error=%v", definition, err)
	}
}
