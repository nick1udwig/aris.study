package arisstudy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var readingBundleTestClock = time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

func checkedInIliadBundle(t *testing.T) ReadingBundle {
	t.Helper()
	path := filepath.Join("..", "..", DefaultGreatWorksRoot, "homer-the-iliad", "homer-the-iliad.bundle.json")
	bundle, err := LoadReadingBundleFile(path)
	if err != nil {
		t.Fatalf("LoadReadingBundleFile(%s) error = %v", path, err)
	}
	return bundle
}

func TestCheckedInIliadBundleValidates(t *testing.T) {
	bundle := checkedInIliadBundle(t)
	stats, err := bundle.Validate(readingBundleTestClock)
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	want := ReadingBundleStats{
		WorkID: "homer-the-iliad", EditionID: "homer-the-iliad-bryant-standard-ebooks",
		Segments: 5, SourcePackets: 1, ReadingGuides: 1, EstimatedMinutes: 52,
	}
	if stats != want {
		t.Fatalf("Validate() stats = %+v, want %+v", stats, want)
	}
	if bundle.WorkPublication.Edition.ContentHash != "" || !bundle.ReadingGuides[0].CreatedAt.IsZero() {
		t.Fatalf("Validate() mutated the caller's bundle: %+v", bundle.WorkPublication.Edition)
	}
}

func TestReadingBundleValidateRejectsBrokenContent(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(bundle *ReadingBundle)
		wantErr string
	}{
		{
			name:    "no source packets",
			mutate:  func(bundle *ReadingBundle) { bundle.SourcePackets = nil },
			wantErr: "at least one source packet",
		},
		{
			name:    "no reading guides",
			mutate:  func(bundle *ReadingBundle) { bundle.ReadingGuides = nil },
			wantErr: "at least one reading guide",
		},
		{
			name: "packet targets a foreign edition",
			mutate: func(bundle *ReadingBundle) {
				bundle.SourcePackets[0].EditionID = "some-other-edition"
			},
			wantErr: "not the bundle edition",
		},
		{
			name: "guide names a missing packet",
			mutate: func(bundle *ReadingBundle) {
				bundle.ReadingGuides[0].SourcePacketID = "missing-packet"
			},
			wantErr: "not in the bundle",
		},
		{
			name: "duplicate reading guide",
			mutate: func(bundle *ReadingBundle) {
				bundle.ReadingGuides = append(bundle.ReadingGuides, bundle.ReadingGuides[0])
			},
			wantErr: "duplicate reading guide",
		},
		{
			name: "allowed segment missing from during steps",
			mutate: func(bundle *ReadingBundle) {
				steps := bundle.ReadingGuides[0].Steps
				bundle.ReadingGuides[0].Steps = append(steps[:3], steps[4:]...)
			},
			wantErr: "every allowed source segment",
		},
		{
			name: "spoiler ceiling below segment level",
			mutate: func(bundle *ReadingBundle) {
				bundle.ReadingGuides[0].Steps[3].SpoilerCeiling = 0
			},
			wantErr: "spoiler boundary",
		},
		{
			name: "delayed retrieval sooner than a day",
			mutate: func(bundle *ReadingBundle) {
				steps := bundle.ReadingGuides[0].Steps
				steps[len(steps)-1].DelayedHours = 4
			},
			wantErr: "delayed at least 24 hours",
		},
		{
			name: "rubric weights broken",
			mutate: func(bundle *ReadingBundle) {
				bundle.ReadingGuides[0].Rubric.Criteria[0].Weight = 0.25
			},
			wantErr: "sum to 1",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			bundle := checkedInIliadBundle(t)
			testCase.mutate(&bundle)
			if _, err := bundle.Validate(readingBundleTestClock); err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("Validate() error = %v, want substring %q", err, testCase.wantErr)
			}
		})
	}
}

func TestLoadReadingBundleFileIsStrict(t *testing.T) {
	directory := t.TempDir()
	valid, err := json.Marshal(checkedInIliadBundle(t))
	if err != nil {
		t.Fatalf("marshal example bundle: %v", err)
	}
	validPath := filepath.Join(directory, "valid.bundle.json")
	if err := os.WriteFile(validPath, valid, 0o644); err != nil {
		t.Fatalf("write valid bundle: %v", err)
	}
	loaded, err := LoadReadingBundleFile(validPath)
	if err != nil {
		t.Fatalf("LoadReadingBundleFile() error = %v", err)
	}
	if _, err := loaded.Validate(readingBundleTestClock); err != nil {
		t.Fatalf("loaded bundle Validate() error = %v", err)
	}

	unknownPath := filepath.Join(directory, "unknown.bundle.json")
	if err := os.WriteFile(unknownPath, []byte(`{"work_publication":{},"surprise":true}`), 0o644); err != nil {
		t.Fatalf("write unknown-field bundle: %v", err)
	}
	if _, err := LoadReadingBundleFile(unknownPath); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("unknown field error = %v", err)
	}

	trailingPath := filepath.Join(directory, "trailing.bundle.json")
	if err := os.WriteFile(trailingPath, append(append([]byte{}, valid...), []byte("\n{}")...), 0o644); err != nil {
		t.Fatalf("write trailing bundle: %v", err)
	}
	if _, err := LoadReadingBundleFile(trailingPath); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("trailing error = %v", err)
	}
}
