package aristutor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreLoadsCanonicalCourseGraphsFromCourseRoot(t *testing.T) {
	courseRoot := t.TempDir()
	topicDir := filepath.Join(courseRoot, "topic")

	baseline := MathAcademyWayCourse()
	baseline.ID = "tmaw"
	legacy := MathAcademyWayCourse()
	legacy.ID = "legacy-version"
	canonical := MathAcademyWayCourse()
	canonical.ID = "canonical-course"
	other := MathAcademyWayCourse()
	other.ID = "other-course"
	for index := range other.Nodes {
		other.Nodes[index].ID = ID("other-" + string(other.Nodes[index].ID))
		for kpIndex := range other.Nodes[index].KnowledgePoints {
			for prereqIndex := range other.Nodes[index].KnowledgePoints[kpIndex].KeyPrerequisites {
				other.Nodes[index].KnowledgePoints[kpIndex].KeyPrerequisites[prereqIndex] = ID("other-" + string(other.Nodes[index].KnowledgePoints[kpIndex].KeyPrerequisites[prereqIndex]))
			}
		}
	}
	for index := range other.Edges {
		other.Edges[index].From = ID("other-" + string(other.Edges[index].From))
		other.Edges[index].To = ID("other-" + string(other.Edges[index].To))
	}

	writeTestCourse(t, filepath.Join(topicDir, "builtin-baseline.json"), baseline)
	writeTestCourse(t, filepath.Join(topicDir, "skill-generated-v5.json"), legacy)
	writeTestCourse(t, filepath.Join(topicDir, "skill-generated-sol-u-v0.json"), canonical)
	writeTestCourse(t, filepath.Join(courseRoot, "other", "course.json"), other)

	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	courses, err := store.LoadCourses()
	if err != nil {
		t.Fatalf("LoadCourses() error = %v", err)
	}
	if len(courses) != 2 {
		t.Fatalf("LoadCourses() count = %d, want canonical and other", len(courses))
	}
	for _, id := range []ID{"canonical-course", "other-course"} {
		if _, ok := courses[id]; !ok {
			t.Fatalf("LoadCourses() missing %q: %v", id, courseIDs(courses))
		}
	}
	for _, id := range []ID{"tmaw", "legacy-version"} {
		if _, ok := courses[id]; ok {
			t.Fatalf("LoadCourses() unexpectedly included artifact %q", id)
		}
	}
}

func TestStoreDoesNotInstallBuiltinCourse(t *testing.T) {
	store := NewStoreWithCourseRoot(t.TempDir(), t.TempDir())
	courses, err := store.LoadCourses()
	if err != nil {
		t.Fatalf("LoadCourses() error = %v", err)
	}
	if len(courses) != 0 {
		t.Fatalf("LoadCourses() = %v, want an empty catalog", courseIDs(courses))
	}
}

func TestStoreRejectsDuplicateCourseIDs(t *testing.T) {
	courseRoot := t.TempDir()
	first := MathAcademyWayCourse()
	first.ID = "duplicate"
	second := first
	second.Title = "A second course with the same id"
	writeTestCourse(t, filepath.Join(courseRoot, "one", "course.json"), first)
	writeTestCourse(t, filepath.Join(courseRoot, "two", "course.json"), second)

	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	if _, err := store.LoadCourses(); err == nil {
		t.Fatal("LoadCourses() error = nil, want duplicate id rejection")
	}
}

func TestStoreResolvesMediaBesideCanonicalGraph(t *testing.T) {
	courseRoot := t.TempDir()
	topicDir := filepath.Join(courseRoot, "topic")
	assetPath := filepath.Join(topicDir, "assets", "diagram.svg")
	if err := os.MkdirAll(filepath.Dir(assetPath), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(assetPath, []byte("<svg>diagram</svg>"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	course := MathAcademyWayCourse()
	course.ID = "media-course"
	course.MediaAssets = []MediaAsset{{ID: "diagram", Kind: MediaImage, Src: "assets/diagram.svg"}}
	writeTestCourse(t, filepath.Join(topicDir, "media-sol-u-v0.json"), course)

	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	resolved, err := store.ResolveMediaAsset("media-course", "diagram")
	if err != nil {
		t.Fatalf("ResolveMediaAsset() error = %v", err)
	}
	if resolved.Path != assetPath || resolved.Asset.ID != "diagram" {
		t.Fatalf("ResolveMediaAsset() = %+v, want %s", resolved, assetPath)
	}
}

func TestStoreRejectsMediaSymlinkEscapingCourseDirectory(t *testing.T) {
	courseRoot := t.TempDir()
	topicDir := filepath.Join(courseRoot, "topic")
	outside := filepath.Join(courseRoot, "outside.svg")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Join(topicDir, "assets"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(topicDir, "assets", "linked.svg")); err != nil {
		t.Skipf("Symlink() unavailable: %v", err)
	}
	course := MathAcademyWayCourse()
	course.ID = "media-course"
	course.MediaAssets = []MediaAsset{{ID: "diagram", Kind: MediaImage, Src: "assets/linked.svg"}}
	writeTestCourse(t, filepath.Join(topicDir, "media-sol-u-v0.json"), course)

	store := NewStoreWithCourseRoot(t.TempDir(), courseRoot)
	if _, err := store.ResolveMediaAsset("media-course", "diagram"); err == nil || !strings.Contains(err.Error(), "symlink escapes") {
		t.Fatalf("ResolveMediaAsset() symlink error = %v", err)
	}
}

func TestLoadCourseFileRejectsMissingAssociatedMedia(t *testing.T) {
	course := MathAcademyWayCourse()
	course.MediaAssets = []MediaAsset{{ID: "missing-image", Kind: MediaImage, Src: "assets/missing.svg"}}
	path := filepath.Join(t.TempDir(), "course.json")
	writeTestCourse(t, path, course)
	if _, err := LoadCourseFile(path); err == nil || !strings.Contains(err.Error(), "missing-image") {
		t.Fatalf("LoadCourseFile() missing media error = %v", err)
	}
}

func TestLoadCourseFileRejectsUnknownCourseFields(t *testing.T) {
	course := MathAcademyWayCourse()
	data, err := json.Marshal(course)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["questions"] = []string{"old schema content"}
	data, err = json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "course.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCourseFile(path); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("LoadCourseFile() unknown-field error = %v", err)
	}
}

func TestLoadCourseFileRejectsOldCourseSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "course.json")
	data, err := json.MarshalIndent(MathAcademyWayCourse(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCourseFile(path); err == nil || !strings.Contains(err.Error(), "unsupported course schema version 0") {
		t.Fatalf("LoadCourseFile() old-schema error = %v", err)
	}
}

func courseIDs(courses map[ID]Course) []ID {
	ids := make([]ID, 0, len(courses))
	for id := range courses {
		ids = append(ids, id)
	}
	return ids
}
