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
	CatalogManifestVersion  = 4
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
	CourseID          ID                  `json:"course_id"`
	ReleaseID         ID                  `json:"release_id"`
	GraphPath         string              `json:"graph_path"`
	SourceMapPath     string              `json:"source_map_path"`
	Status            string              `json:"status"`
	GraphSHA256       string              `json:"graph_sha256"`
	SourceMapSHA256   string              `json:"source_map_sha256"`
	Media             []CourseReleaseFile `json:"media,omitempty"`
	QualityExceptions []string            `json:"quality_exceptions,omitempty"`
}

// CourseReleaseFile binds a graph-declared media path to the exact bytes in an
// immutable course release.
type CourseReleaseFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type catalogSnapshot struct {
	manifestSHA256 string
	courses        map[ID]Course
	curriculum     *CurriculumGraph
	releases       map[ID]CourseRelease
	media          map[ID]map[ID]ResolvedMediaAsset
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
	return decodeCourseCatalogManifest(data)
}

func decodeCourseCatalogManifest(data []byte) (CourseCatalogManifest, error) {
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
	data, err := os.ReadFile(CatalogManifestPath(courseRoot))
	if err != nil {
		return nil, err
	}
	snapshot, err := loadCatalogSnapshot(courseRoot, data)
	if err != nil {
		return nil, err
	}
	return copyCourseMap(snapshot.courses), nil
}

func (s Store) releaseManagedCatalog() (*catalogSnapshot, bool, error) {
	data, err := os.ReadFile(CatalogManifestPath(s.CourseRoot))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read catalog manifest: %w", err)
	}
	if s.catalog == nil {
		return nil, true, errors.New("store must be created with NewStore or NewStoreWithCourseRoot")
	}
	digest := sha256.Sum256(data)
	manifestSHA256 := hex.EncodeToString(digest[:])
	s.catalog.mu.Lock()
	defer s.catalog.mu.Unlock()
	if s.catalog.snapshot != nil && s.catalog.snapshot.manifestSHA256 == manifestSHA256 {
		return s.catalog.snapshot, true, nil
	}
	snapshot, err := loadCatalogSnapshot(s.CourseRoot, data)
	if err != nil {
		return nil, true, err
	}
	snapshot.manifestSHA256 = manifestSHA256
	s.catalog.snapshot = snapshot
	return snapshot, true, nil
}

func loadCatalogSnapshot(courseRoot string, manifestData []byte) (*catalogSnapshot, error) {
	manifest, err := decodeCourseCatalogManifest(manifestData)
	if err != nil {
		return nil, err
	}
	courses := make(map[ID]Course, len(manifest.Releases))
	releaseIDs := make(map[ID]struct{}, len(manifest.Releases))
	releases := make(map[ID]CourseRelease, len(manifest.Releases))
	media := make(map[ID]map[ID]ResolvedMediaAsset, len(manifest.Releases))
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
		graphData, err := readVerifiedFile(graphPath, release.GraphSHA256)
		if err != nil {
			return nil, fmt.Errorf("release %q graph: %w", release.ReleaseID, err)
		}
		sourceMapData, err := readVerifiedFile(sourceMapPath, release.SourceMapSHA256)
		if err != nil {
			return nil, fmt.Errorf("release %q source map: %w", release.ReleaseID, err)
		}
		course, err := decodeCourseFile(graphData)
		if err != nil {
			return nil, fmt.Errorf("load release %q graph: %w", release.ReleaseID, err)
		}
		if course.ID != release.CourseID {
			return nil, fmt.Errorf("release %q declares course %q but graph contains %q", release.ReleaseID, release.CourseID, course.ID)
		}
		if course.ReleaseID != release.ReleaseID {
			return nil, fmt.Errorf("release %q graph contains release_id %q", release.ReleaseID, course.ReleaseID)
		}
		sourceHeader, err := decodeSourceMapHeader(sourceMapData)
		if err != nil {
			return nil, fmt.Errorf("release %q source map: %w", release.ReleaseID, err)
		}
		if sourceHeader.CourseID != release.CourseID {
			return nil, fmt.Errorf("release %q source map names course %q, want %q", release.ReleaseID, sourceHeader.CourseID, release.CourseID)
		}
		if sourceHeader.ReleaseID != release.ReleaseID {
			return nil, fmt.Errorf("release %q source map names release %q", release.ReleaseID, sourceHeader.ReleaseID)
		}
		resolvedMedia, err := loadReleaseMedia(courseRoot, graphPath, course, release)
		if err != nil {
			return nil, fmt.Errorf("release %q media: %w", release.ReleaseID, err)
		}
		courses[course.ID] = course
		releases[course.ID] = release
		media[course.ID] = resolvedMedia
		releaseIDs[release.ReleaseID] = struct{}{}
	}
	curriculum, err := NewCurriculumGraph(courses)
	if err != nil {
		return nil, fmt.Errorf("validate curriculum catalog: %w", err)
	}
	return &catalogSnapshot{
		courses: courses, curriculum: curriculum, releases: releases, media: media,
	}, nil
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

func readVerifiedFile(path, want string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return nil, fmt.Errorf("SHA-256 mismatch: got %s, want %s", got, want)
	}
	return data, nil
}

type sourceMapHeader struct {
	SchemaVersion int `json:"schema_version"`
	CourseID      ID  `json:"course_id"`
	ReleaseID     ID  `json:"release_id"`
}

func decodeSourceMapHeader(data []byte) (sourceMapHeader, error) {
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

func loadReleaseMedia(courseRoot, graphPath string, course Course, release CourseRelease) (map[ID]ResolvedMediaAsset, error) {
	type verifiedMedia struct {
		path   string
		data   []byte
		digest string
	}
	declared := make(map[string]verifiedMedia, len(release.Media))
	for index, file := range release.Media {
		if strings.TrimSpace(file.Path) == "" || !validSHA256(file.SHA256) {
			return nil, fmt.Errorf("manifest media %d requires path and lowercase SHA-256", index)
		}
		path, err := confinedManifestPath(courseRoot, file.Path)
		if err != nil {
			return nil, fmt.Errorf("manifest media %d path: %w", index, err)
		}
		if _, duplicate := declared[path]; duplicate {
			return nil, fmt.Errorf("manifest media path %q is duplicated", file.Path)
		}
		data, err := readVerifiedFile(path, file.SHA256)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file.Path, err)
		}
		declared[path] = verifiedMedia{path: path, data: data, digest: file.SHA256}
	}

	expected := make(map[string][]MediaAsset, len(course.MediaAssets))
	for _, asset := range course.MediaAssets {
		path, err := confinedCourseAssetPath(graphPath, asset.Src)
		if err != nil {
			return nil, fmt.Errorf("asset %q: %w", asset.ID, err)
		}
		expected[path] = append(expected[path], asset)
	}
	for path, assets := range expected {
		if _, ok := declared[path]; !ok {
			return nil, fmt.Errorf("graph media path %q is not hash-pinned in the manifest", assets[0].Src)
		}
	}
	for path := range declared {
		if _, ok := expected[path]; !ok {
			return nil, fmt.Errorf("manifest media path %q is not declared by the graph", path)
		}
	}

	resolved := make(map[ID]ResolvedMediaAsset, len(course.MediaAssets))
	for path, assets := range expected {
		file := declared[path]
		for _, asset := range assets {
			resolved[asset.ID] = ResolvedMediaAsset{
				Asset: asset, Path: file.path, Data: file.data, SHA256: file.digest,
			}
		}
	}
	return resolved, nil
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
	courses, err := s.LoadCourses()
	if err != nil {
		return "", err
	}
	course, ok := courses[courseID]
	if !ok {
		return "", fmt.Errorf("course %q not found", courseID)
	}
	return course.ReleaseID, nil
}
