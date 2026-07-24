package arisstudy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogManifestLoadsExactRelease(t *testing.T) {
	root := t.TempDir()
	course := reidentifyTestCourse(MathAcademyWayCourse(), "released-course")
	graphPath := filepath.Join(root, "topic", "released-sol-u-v0.json")
	sourceMapPath := filepath.Join(root, "topic", "released-sol-u-v0.source-map.json")
	writeTestCourse(t, graphPath, course, "released-course@0")
	writeTestJSON(t, sourceMapPath, map[string]any{"schema_version": SourceMapSchemaVersion, "course_id": course.ID, "release_id": "released-course@0", "entries": []any{}})
	writeTestManifest(t, root, CourseRelease{
		CourseID:        course.ID,
		ReleaseID:       "released-course@0",
		GraphPath:       "topic/released-sol-u-v0.json",
		SourceMapPath:   "topic/released-sol-u-v0.source-map.json",
		Status:          CourseReleasePublished,
		GraphSHA256:     fileSHA256(t, graphPath),
		SourceMapSHA256: fileSHA256(t, sourceMapPath),
	})

	courses, err := LoadCourseCatalog(root)
	if err != nil {
		t.Fatalf("LoadCourseCatalog() error = %v", err)
	}
	if _, ok := courses[course.ID]; !ok || len(courses) != 1 {
		t.Fatalf("LoadCourseCatalog() = %v, want only %q", courseIDs(courses), course.ID)
	}
}

func TestCatalogManifestRejectsChangedReleaseBytes(t *testing.T) {
	root := t.TempDir()
	course := reidentifyTestCourse(MathAcademyWayCourse(), "released-course")
	graphPath := filepath.Join(root, "released-sol-u-v0.json")
	sourceMapPath := filepath.Join(root, "released-sol-u-v0.source-map.json")
	writeTestCourse(t, graphPath, course, "released-course@0")
	writeTestJSON(t, sourceMapPath, map[string]any{"schema_version": SourceMapSchemaVersion, "course_id": course.ID, "release_id": "released-course@0"})
	writeTestManifest(t, root, CourseRelease{
		CourseID:        course.ID,
		ReleaseID:       "released-course@0",
		GraphPath:       filepath.Base(graphPath),
		SourceMapPath:   filepath.Base(sourceMapPath),
		Status:          CourseReleasePublished,
		GraphSHA256:     strings.Repeat("0", 64),
		SourceMapSHA256: fileSHA256(t, sourceMapPath),
	})

	if _, err := LoadCourseCatalog(root); err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("LoadCourseCatalog() hash error = %v", err)
	}
}

func TestCatalogManifestRejectsEscapingPath(t *testing.T) {
	root := t.TempDir()
	sourceMapPath := filepath.Join(root, "source-map.json")
	writeTestJSON(t, sourceMapPath, map[string]any{"schema_version": SourceMapSchemaVersion, "course_id": "released-course", "release_id": "released-course@0"})
	writeTestManifest(t, root, CourseRelease{
		CourseID:        "released-course",
		ReleaseID:       "released-course@0",
		GraphPath:       "../outside.json",
		SourceMapPath:   filepath.Base(sourceMapPath),
		Status:          CourseReleasePublished,
		GraphSHA256:     strings.Repeat("0", 64),
		SourceMapSHA256: fileSHA256(t, sourceMapPath),
	})

	if _, err := LoadCourseCatalog(root); err == nil || !strings.Contains(err.Error(), "escapes the catalog root") {
		t.Fatalf("LoadCourseCatalog() path error = %v", err)
	}
}

func TestCatalogManifestRejectsMismatchedSourceMapCourse(t *testing.T) {
	root := t.TempDir()
	course := reidentifyTestCourse(MathAcademyWayCourse(), "released-course")
	graphPath := filepath.Join(root, "released-sol-u-v0.json")
	sourceMapPath := filepath.Join(root, "released-sol-u-v0.source-map.json")
	writeTestCourse(t, graphPath, course, "released-course@0")
	writeTestJSON(t, sourceMapPath, map[string]any{"schema_version": SourceMapSchemaVersion, "course_id": "another-course", "release_id": "released-course@0"})
	writeTestManifest(t, root, CourseRelease{
		CourseID:        course.ID,
		ReleaseID:       "released-course@0",
		GraphPath:       filepath.Base(graphPath),
		SourceMapPath:   filepath.Base(sourceMapPath),
		Status:          CourseReleasePublished,
		GraphSHA256:     fileSHA256(t, graphPath),
		SourceMapSHA256: fileSHA256(t, sourceMapPath),
	})

	if _, err := LoadCourseCatalog(root); err == nil || !strings.Contains(err.Error(), "source map names course") {
		t.Fatalf("LoadCourseCatalog() source-map error = %v", err)
	}
}

func TestCatalogManifestRequiresAndVerifiesEveryMediaFile(t *testing.T) {
	root, course, graphPath, sourceMapPath, assetPath := writeManifestMediaCourse(t)
	release := CourseRelease{
		CourseID: course.ID, ReleaseID: course.ReleaseID,
		GraphPath: "topic/media-sol-u-v0.json", SourceMapPath: "topic/media-sol-u-v0.source-map.json",
		Status: CourseReleasePublished, GraphSHA256: fileSHA256(t, graphPath), SourceMapSHA256: fileSHA256(t, sourceMapPath),
	}
	writeTestManifest(t, root, release)
	if _, err := LoadCourseCatalog(root); err == nil || !strings.Contains(err.Error(), "not hash-pinned") {
		t.Fatalf("LoadCourseCatalog() missing media hash error = %v", err)
	}

	release.Media = []CourseReleaseFile{{Path: "topic/assets/diagram.svg", SHA256: fileSHA256(t, assetPath)}}
	writeTestManifest(t, root, release)
	if _, err := LoadCourseCatalog(root); err != nil {
		t.Fatalf("LoadCourseCatalog() with media hash error = %v", err)
	}
	if err := os.WriteFile(assetPath, []byte("<svg>changed</svg>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCourseCatalog(root); err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("LoadCourseCatalog() changed media error = %v", err)
	}
}

func TestStoreCachesImmutableCatalogUntilManifestChanges(t *testing.T) {
	root, course, graphPath, sourceMapPath, assetPath := writeManifestMediaCourse(t)
	release := CourseRelease{
		CourseID: course.ID, ReleaseID: course.ReleaseID,
		GraphPath: "topic/media-sol-u-v0.json", SourceMapPath: "topic/media-sol-u-v0.source-map.json",
		Status: CourseReleasePublished, GraphSHA256: fileSHA256(t, graphPath), SourceMapSHA256: fileSHA256(t, sourceMapPath),
		Media: []CourseReleaseFile{{Path: "topic/assets/diagram.svg", SHA256: fileSHA256(t, assetPath)}},
	}
	writeTestManifest(t, root, release)
	store := NewStoreWithCourseRoot(t.TempDir(), root)
	first, err := store.LoadCourses()
	if err != nil {
		t.Fatalf("first LoadCourses() error = %v", err)
	}
	delete(first, course.ID)
	if err := os.WriteFile(graphPath, []byte("changed after verified load"), 0o644); err != nil {
		t.Fatal(err)
	}
	second, err := store.LoadCourses()
	if err != nil {
		t.Fatalf("cached LoadCourses() error = %v", err)
	}
	if second[course.ID].Title != course.Title {
		t.Fatalf("cached course = %+v, want original verified course", second[course.ID])
	}

	manifestPath := CatalogManifestPath(root)
	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, append(manifestData, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadCourses(); err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("LoadCourses() after manifest change error = %v", err)
	}
}

func TestStoreServesVerifiedMediaBytesWithoutRediscovery(t *testing.T) {
	root, course, graphPath, sourceMapPath, assetPath := writeManifestMediaCourse(t)
	want := []byte("<svg>verified</svg>")
	release := CourseRelease{
		CourseID: course.ID, ReleaseID: course.ReleaseID,
		GraphPath: "topic/media-sol-u-v0.json", SourceMapPath: "topic/media-sol-u-v0.source-map.json",
		Status: CourseReleasePublished, GraphSHA256: fileSHA256(t, graphPath), SourceMapSHA256: fileSHA256(t, sourceMapPath),
		Media: []CourseReleaseFile{{Path: "topic/assets/diagram.svg", SHA256: fileSHA256(t, assetPath)}},
	}
	writeTestManifest(t, root, release)
	store := NewStoreWithCourseRoot(t.TempDir(), root)
	if _, err := store.LoadCourses(); err != nil {
		t.Fatalf("LoadCourses() error = %v", err)
	}
	if err := os.WriteFile(assetPath, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	resolved, err := store.ResolveMediaAsset(course.ID, "diagram")
	if err != nil {
		t.Fatalf("ResolveMediaAsset() error = %v", err)
	}
	if string(resolved.Data) != string(want) || resolved.SHA256 != release.Media[0].SHA256 {
		t.Fatalf("ResolveMediaAsset() = data %q hash %q, want verified snapshot", resolved.Data, resolved.SHA256)
	}
	fresh := NewStoreWithCourseRoot(t.TempDir(), root)
	if _, err := fresh.ResolveMediaAsset(course.ID, "diagram"); err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("fresh ResolveMediaAsset() tamper error = %v", err)
	}
}

func TestCourseCatalogDoesNotMutateCachedCourseDetails(t *testing.T) {
	root, course, graphPath, sourceMapPath, assetPath := writeManifestMediaCourse(t)
	writeTestManifest(t, root, CourseRelease{
		CourseID: course.ID, ReleaseID: course.ReleaseID,
		GraphPath: "topic/media-sol-u-v0.json", SourceMapPath: "topic/media-sol-u-v0.source-map.json",
		Status: CourseReleasePublished, GraphSHA256: fileSHA256(t, graphPath), SourceMapSHA256: fileSHA256(t, sourceMapPath),
		Media: []CourseReleaseFile{{Path: "topic/assets/diagram.svg", SHA256: fileSHA256(t, assetPath)}},
	})
	store := NewStoreWithCourseRoot(t.TempDir(), root)
	service := NewService(store, stubPlanner{})
	if _, err := service.CourseCatalog(); err != nil {
		t.Fatalf("CourseCatalog() error = %v", err)
	}
	loaded, err := store.LoadCourses()
	if err != nil {
		t.Fatalf("LoadCourses() error = %v", err)
	}
	if len(loaded[course.ID].Nodes) == 0 || len(loaded[course.ID].Nodes[0].KnowledgePoints) == 0 {
		t.Fatal("CourseCatalog() stripped knowledge points from the cached course")
	}
}

func TestStoreRejectsSaveIntoReleaseManagedCatalog(t *testing.T) {
	root := t.TempDir()
	course := reidentifyTestCourse(MathAcademyWayCourse(), "released-course")
	graphPath := filepath.Join(root, "released-sol-u-v0.json")
	sourceMapPath := filepath.Join(root, "released-sol-u-v0.source-map.json")
	writeTestCourse(t, graphPath, course, "released-course@0")
	writeTestJSON(t, sourceMapPath, map[string]any{"schema_version": SourceMapSchemaVersion, "course_id": course.ID, "release_id": "released-course@0"})
	writeTestManifest(t, root, CourseRelease{
		CourseID:        course.ID,
		ReleaseID:       "released-course@0",
		GraphPath:       filepath.Base(graphPath),
		SourceMapPath:   filepath.Base(sourceMapPath),
		Status:          CourseReleasePublished,
		GraphSHA256:     fileSHA256(t, graphPath),
		SourceMapSHA256: fileSHA256(t, sourceMapPath),
	})

	store := NewStoreWithCourseRoot(t.TempDir(), root)
	if err := store.SaveCourse(finalizeTestCourse(course, "released-course@0")); err == nil || !strings.Contains(err.Error(), "release-managed") {
		t.Fatalf("SaveCourse() error = %v", err)
	}
}

func TestAlphaReleaseRequiresTrackedContentDebt(t *testing.T) {
	release := CourseRelease{
		CourseID:          "course",
		ReleaseID:         "course@0",
		GraphPath:         "course.json",
		SourceMapPath:     "course.source-map.json",
		Status:            CourseReleaseAlpha,
		GraphSHA256:       strings.Repeat("0", 64),
		SourceMapSHA256:   strings.Repeat("1", 64),
		QualityExceptions: []string{"temporary"},
	}
	if err := validateCourseRelease(release); err == nil || !strings.Contains(err.Error(), "content-debt:") {
		t.Fatalf("validateCourseRelease() error = %v", err)
	}
}

func writeTestManifest(t *testing.T, root string, releases ...CourseRelease) {
	t.Helper()
	writeTestJSON(t, CatalogManifestPath(root), CourseCatalogManifest{
		SchemaVersion:    CatalogManifestVersion,
		CanonicalBuilder: "skills/course-graph-builder",
		QualityPolicy: CatalogQualityPolicy{
			MinimumProblemsPerCapability: 6,
			MinimumReviewProblems:        2,
			Strict:                       true,
		},
		Releases: releases,
	})
}

func writeTestJSON(t *testing.T, path string, value any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func writeManifestMediaCourse(t *testing.T) (string, Course, string, string, string) {
	t.Helper()
	root := t.TempDir()
	topic := filepath.Join(root, "topic")
	assetPath := filepath.Join(topic, "assets", "diagram.svg")
	if err := os.MkdirAll(filepath.Dir(assetPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(assetPath, []byte("<svg>verified</svg>"), 0o644); err != nil {
		t.Fatal(err)
	}
	course := reidentifyTestCourse(MathAcademyWayCourse(), "media-course")
	course = finalizeTestCourse(course, "media-course@0")
	course.MediaAssets = []MediaAsset{{ID: "diagram", Kind: MediaImage, Src: "assets/diagram.svg"}}
	graphPath := filepath.Join(topic, "media-sol-u-v0.json")
	sourceMapPath := filepath.Join(topic, "media-sol-u-v0.source-map.json")
	writeTestCourse(t, graphPath, course, course.ReleaseID)
	writeTestJSON(t, sourceMapPath, map[string]any{
		"schema_version": SourceMapSchemaVersion, "course_id": course.ID, "release_id": course.ReleaseID,
	})
	return root, course, graphPath, sourceMapPath, assetPath
}
