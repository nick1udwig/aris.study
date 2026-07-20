package aristutor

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
