package arisstudy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	CatalogManifestFilename = "catalog-manifest.json"
	CatalogManifestVersion  = 3
	SourceMapSchemaVersion  = 2

	CourseReleasePublished = "published"
	CourseReleaseAlpha     = "alpha"
)

// CatalogQualityPolicy records the publication standard in force for a
// manifest. It is descriptive at runtime; the publication gate enforces it.
type CatalogQualityPolicy struct {
	MinimumProblemsPerCapability int  `json:"minimum_problems_per_capability"`
	MinimumReviewProblems        int  `json:"minimum_review_problems"`
	Strict                       bool `json:"strict"`
}

// CourseCatalogManifest freezes the exact graph and source-map bytes that
// learner evidence may refer to. A changed graph is a new release, never an
// in-place reinterpretation of an existing release.
type CourseCatalogManifest struct {
	SchemaVersion    int                  `json:"schema_version"`
	CanonicalBuilder string               `json:"canonical_builder"`
	QualityPolicy    CatalogQualityPolicy `json:"quality_policy"`
	Releases         []CourseRelease      `json:"releases"`
}

// CourseRelease is an immutable publication unit.
type CourseRelease struct {
	CourseID          ID       `json:"course_id"`
	ReleaseID         ID       `json:"release_id"`
	GraphPath         string   `json:"graph_path"`
	SourceMapPath     string   `json:"source_map_path"`
	Status            string   `json:"status"`
	GraphSHA256       string   `json:"graph_sha256"`
	SourceMapSHA256   string   `json:"source_map_sha256"`
	QualityExceptions []string `json:"quality_exceptions,omitempty"`
}

func CatalogManifestPath(courseRoot string) string {
	return filepath.Join(courseRoot, CatalogManifestFilename)
}

// LoadCourseCatalogManifest reads and validates the release declaration. File
// hashes and graph semantics are verified when the catalog itself is loaded.
func LoadCourseCatalogManifest(courseRoot string) (CourseCatalogManifest, error) {
	path := CatalogManifestPath(courseRoot)
	data, err := os.ReadFile(path)
	if err != nil {
		return CourseCatalogManifest{}, err
	}
	var manifest CourseCatalogManifest
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return CourseCatalogManifest{}, fmt.Errorf("decode catalog manifest: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return CourseCatalogManifest{}, errors.New("catalog manifest contains trailing values")
		}
		return CourseCatalogManifest{}, fmt.Errorf("decode trailing catalog manifest JSON: %w", err)
	}
	if err := validateManifestHeader(manifest); err != nil {
		return CourseCatalogManifest{}, err
	}
	return manifest, nil
}

func loadCoursesFromManifest(courseRoot string) (map[ID]Course, error) {
	manifest, err := LoadCourseCatalogManifest(courseRoot)
	if err != nil {
		return nil, err
	}
	courses := make(map[ID]Course, len(manifest.Releases))
	releaseIDs := make(map[ID]struct{}, len(manifest.Releases))
	for index, release := range manifest.Releases {
		if err := validateCourseRelease(release); err != nil {
			return nil, fmt.Errorf("catalog release %d: %w", index, err)
		}
		if _, duplicate := courses[release.CourseID]; duplicate {
			return nil, fmt.Errorf("duplicate course id %q in catalog manifest", release.CourseID)
		}
		if _, duplicate := releaseIDs[release.ReleaseID]; duplicate {
			return nil, fmt.Errorf("duplicate release id %q in catalog manifest", release.ReleaseID)
		}
		graphPath, err := confinedManifestPath(courseRoot, release.GraphPath)
		if err != nil {
			return nil, fmt.Errorf("release %q graph path: %w", release.ReleaseID, err)
		}
		sourceMapPath, err := confinedManifestPath(courseRoot, release.SourceMapPath)
		if err != nil {
			return nil, fmt.Errorf("release %q source map path: %w", release.ReleaseID, err)
		}
		if err := verifyFileSHA256(graphPath, release.GraphSHA256); err != nil {
			return nil, fmt.Errorf("release %q graph: %w", release.ReleaseID, err)
		}
		if err := verifyFileSHA256(sourceMapPath, release.SourceMapSHA256); err != nil {
			return nil, fmt.Errorf("release %q source map: %w", release.ReleaseID, err)
		}
		course, err := LoadCourseFile(graphPath)
		if err != nil {
			return nil, fmt.Errorf("load release %q graph: %w", release.ReleaseID, err)
		}
		if course.ID != release.CourseID {
			return nil, fmt.Errorf("release %q declares course %q but graph contains %q", release.ReleaseID, release.CourseID, course.ID)
		}
		if course.ReleaseID != release.ReleaseID {
			return nil, fmt.Errorf("release %q graph contains release_id %q", release.ReleaseID, course.ReleaseID)
		}
		sourceHeader, err := loadSourceMapHeader(sourceMapPath)
		if err != nil {
			return nil, fmt.Errorf("release %q source map: %w", release.ReleaseID, err)
		}
		if sourceHeader.CourseID != release.CourseID {
			return nil, fmt.Errorf("release %q source map names course %q, want %q", release.ReleaseID, sourceHeader.CourseID, release.CourseID)
		}
		if sourceHeader.ReleaseID != release.ReleaseID {
			return nil, fmt.Errorf("release %q source map names release %q", release.ReleaseID, sourceHeader.ReleaseID)
		}
		courses[course.ID] = course
		releaseIDs[release.ReleaseID] = struct{}{}
	}
	if _, err := NewCurriculumGraph(courses); err != nil {
		return nil, fmt.Errorf("validate curriculum catalog: %w", err)
	}
	return courses, nil
}

func validateManifestHeader(manifest CourseCatalogManifest) error {
	if manifest.SchemaVersion != CatalogManifestVersion {
		return fmt.Errorf("unsupported catalog manifest schema version %d (want %d)", manifest.SchemaVersion, CatalogManifestVersion)
	}
	if strings.TrimSpace(manifest.CanonicalBuilder) == "" {
		return errors.New("catalog manifest canonical_builder is required")
	}
	if manifest.QualityPolicy.MinimumProblemsPerCapability < 1 {
		return errors.New("catalog manifest minimum_problems_per_capability must be positive")
	}
	if manifest.QualityPolicy.MinimumReviewProblems < 1 {
		return errors.New("catalog manifest minimum_review_problems must be positive")
	}
	if len(manifest.Releases) == 0 {
		return errors.New("catalog manifest must contain at least one release")
	}
	return nil
}

func validateCourseRelease(release CourseRelease) error {
	if release.CourseID == "" || release.ReleaseID == "" {
		return errors.New("course_id and release_id are required")
	}
	if strings.TrimSpace(release.GraphPath) == "" || strings.TrimSpace(release.SourceMapPath) == "" {
		return errors.New("graph_path and source_map_path are required")
	}
	if release.GraphPath == release.SourceMapPath {
		return errors.New("graph_path and source_map_path must differ")
	}
	if !validSHA256(release.GraphSHA256) || !validSHA256(release.SourceMapSHA256) {
		return errors.New("graph_sha256 and source_map_sha256 must be lowercase SHA-256 hex")
	}
	switch release.Status {
	case CourseReleasePublished:
		if len(release.QualityExceptions) > 0 {
			return errors.New("published releases cannot have quality exceptions")
		}
	case CourseReleaseAlpha:
		if len(release.QualityExceptions) == 0 {
			return errors.New("alpha releases require an explicit content-debt exception")
		}
		for _, exception := range release.QualityExceptions {
			if !strings.HasPrefix(exception, "content-debt:") {
				return fmt.Errorf("alpha quality exception %q must start with content-debt:", exception)
			}
		}
	default:
		return fmt.Errorf("unsupported release status %q", release.Status)
	}
	return nil
}

func validSHA256(value string) bool {
	if len(value) != sha256.Size*2 || value != strings.ToLower(value) {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func confinedManifestPath(root, relative string) (string, error) {
	if filepath.IsAbs(relative) {
		return "", errors.New("path must be relative to the catalog root")
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	candidate, err := filepath.Abs(filepath.Join(base, filepath.FromSlash(relative)))
	if err != nil {
		return "", err
	}
	if !pathWithin(base, candidate) {
		return "", errors.New("path escapes the catalog root")
	}
	realBase, err := filepath.EvalSymlinks(base)
	if err != nil {
		return "", err
	}
	realCandidate, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", err
	}
	if !pathWithin(realBase, realCandidate) {
		return "", errors.New("symlink escapes the catalog root")
	}
	return realCandidate, nil
}

func verifyFileSHA256(path, want string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return fmt.Errorf("SHA-256 mismatch: got %s, want %s", got, want)
	}
	return nil
}

type sourceMapHeader struct {
	SchemaVersion int `json:"schema_version"`
	CourseID      ID  `json:"course_id"`
	ReleaseID     ID  `json:"release_id"`
}

func loadSourceMapHeader(path string) (sourceMapHeader, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return sourceMapHeader{}, err
	}
	var header sourceMapHeader
	if err := json.Unmarshal(data, &header); err != nil {
		return sourceMapHeader{}, err
	}
	if header.SchemaVersion != SourceMapSchemaVersion {
		return sourceMapHeader{}, fmt.Errorf("unsupported source-map schema version %d (want %d)", header.SchemaVersion, SourceMapSchemaVersion)
	}
	if header.CourseID == "" {
		return sourceMapHeader{}, errors.New("course_id is required")
	}
	if header.ReleaseID == "" {
		return sourceMapHeader{}, errors.New("release_id is required")
	}
	return header, nil
}

// CourseReleases returns a stable copy for diagnostics and tooling.
func (manifest CourseCatalogManifest) CourseReleases() []CourseRelease {
	releases := append([]CourseRelease(nil), manifest.Releases...)
	sort.Slice(releases, func(i, j int) bool {
		if releases[i].CourseID == releases[j].CourseID {
			return releases[i].ReleaseID < releases[j].ReleaseID
		}
		return releases[i].CourseID < releases[j].CourseID
	})
	return releases
}

func (s Store) CourseReleaseID(courseID ID) (ID, error) {
	if courseID == "" {
		return "", errors.New("course id is required")
	}
	if _, err := os.Stat(CatalogManifestPath(s.CourseRoot)); err == nil {
		manifest, err := LoadCourseCatalogManifest(s.CourseRoot)
		if err != nil {
			return "", err
		}
		for _, release := range manifest.Releases {
			if release.CourseID == courseID {
				if err := validateCourseRelease(release); err != nil {
					return "", err
				}
				return release.ReleaseID, nil
			}
		}
		return "", fmt.Errorf("course %q has no release in the catalog manifest", courseID)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	courses, err := loadCoursesFromRoot(s.CourseRoot)
	if err != nil {
		return "", err
	}
	course, ok := courses[courseID]
	if !ok {
		return "", fmt.Errorf("course %q not found", courseID)
	}
	return course.ReleaseID, nil
}
