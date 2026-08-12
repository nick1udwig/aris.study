package arisstudy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	// DefaultContentWorkspace is the companion repository containing authored
	// courses, reading works, source material, and authoring skills.
	DefaultContentWorkspace = "../courses"
	DefaultCourseRoot       = DefaultContentWorkspace + "/course-graphs"
	DefaultGreatWorksRoot   = DefaultContentWorkspace + "/great-works"
)

type Store struct {
	Root       string
	CourseRoot string
	state      *storeState
	catalog    *catalogCache
}

// ResolvedMediaAsset ties a course-level media declaration to the confined
// file it names beside the canonical course graph.
type ResolvedMediaAsset struct {
	Asset  MediaAsset
	Path   string
	Data   []byte
	SHA256 string
}

type catalogCache struct {
	mu       sync.Mutex
	snapshot *catalogSnapshot
}

func NewStore(root string) Store {
	return NewStoreWithCourseRoot(root, DefaultCourseRoot)
}

func NewStoreWithCourseRoot(root, courseRoot string) Store {
	if root == "" {
		root = ".aris.study"
	}
	if courseRoot == "" {
		courseRoot = DefaultCourseRoot
	}
	return Store{Root: root, CourseRoot: courseRoot, state: &storeState{}, catalog: &catalogCache{}}
}

// NewPostgresStore creates a store whose mutable state is persisted in
// PostgreSQL. Root remains available for legacy import files and other local
// operator artifacts; authored course content continues to come from
// courseRoot.
func NewPostgresStore(databaseURL, root, courseRoot string) Store {
	if root == "" {
		root = ".aris.study"
	}
	if courseRoot == "" {
		courseRoot = DefaultCourseRoot
	}
	return Store{
		Root: root, CourseRoot: courseRoot,
		state:   &storeState{dialect: dialectPostgres, databaseURL: strings.TrimSpace(databaseURL)},
		catalog: &catalogCache{},
	}
}

func (s Store) Ensure() error {
	if err := os.MkdirAll(s.Root, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(s.Root, 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(s.CourseRoot, 0o755); err != nil {
		return err
	}
	return s.ensureDatabase()
}

// Close releases database connections owned by the store. It is safe to call
// after Ensure; stores used only for immutable catalog validation need not be
// closed because they never open a database.
func (s Store) Close() error {
	if s.state == nil || s.state.db == nil || s.state.db.raw == nil {
		return nil
	}
	return s.state.db.raw.Close()
}

func (s Store) LoadCourses() (map[ID]Course, error) {
	if err := s.Ensure(); err != nil {
		return nil, err
	}
	if snapshot, managed, err := s.releaseManagedCatalog(); err != nil {
		return nil, err
	} else if managed {
		return copyCourseMap(snapshot.courses), nil
	}
	return loadCoursesFromRoot(s.CourseRoot)
}

// LoadCurriculum reuses the globally validated immutable catalog graph for
// release-managed stores. The returned Course values must be treated as
// read-only; the map header itself is safe for callers to modify.
func (s Store) LoadCurriculum() (map[ID]Course, *CurriculumGraph, error) {
	if err := s.Ensure(); err != nil {
		return nil, nil, err
	}
	if snapshot, managed, err := s.releaseManagedCatalog(); err != nil {
		return nil, nil, err
	} else if managed {
		return copyCourseMap(snapshot.courses), snapshot.curriculum, nil
	}
	courses, err := loadCoursesFromRoot(s.CourseRoot)
	if err != nil {
		return nil, nil, err
	}
	curriculum, err := NewCurriculumGraph(courses)
	if err != nil {
		return nil, nil, err
	}
	return courses, curriculum, nil
}

func copyCourseMap(courses map[ID]Course) map[ID]Course {
	result := make(map[ID]Course, len(courses))
	for id, course := range courses {
		result[id] = course
	}
	return result
}

func loadCoursesFromRoot(courseRoot string) (map[ID]Course, error) {
	if _, err := os.Stat(CatalogManifestPath(courseRoot)); err == nil {
		return loadCoursesFromManifest(courseRoot)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect catalog manifest: %w", err)
	}
	courses := map[ID]Course{}
	paths, err := discoverCourseFiles(courseRoot)
	if err != nil {
		return nil, err
	}
	origins := map[ID]string{}
	for _, path := range paths {
		course, err := LoadCourseFile(path)
		if err != nil {
			return nil, fmt.Errorf("load course graph %s: %w", path, err)
		}
		if previous, ok := origins[course.ID]; ok {
			return nil, fmt.Errorf("duplicate course id %q in %s and %s", course.ID, previous, path)
		}
		courses[course.ID] = course
		origins[course.ID] = path
	}
	if _, err := NewCurriculumGraph(courses); err != nil {
		return nil, fmt.Errorf("validate curriculum catalog: %w", err)
	}
	return courses, nil
}

// LoadCourseCatalog validates every canonical course beneath a root together,
// including release-qualified capability endpoints and global prerequisite
// cycles, without opening learner storage. Presentation node IDs are local to
// their course and may be reused by unrelated courses.
func LoadCourseCatalog(courseRoot string) (map[ID]Course, error) {
	return loadCoursesFromRoot(courseRoot)
}

func (s Store) SaveCourse(course Course) error {
	if course.ID == "" {
		return errors.New("course id is required")
	}
	if _, err := NewGraph(course); err != nil {
		return err
	}
	if err := ValidateCourseContract(course); err != nil {
		return err
	}
	if err := s.Ensure(); err != nil {
		return err
	}
	if _, err := os.Stat(CatalogManifestPath(s.CourseRoot)); err == nil {
		return errors.New("catalog is release-managed; publish a new immutable release instead of overwriting a course")
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect catalog manifest: %w", err)
	}
	if !safeCourseID(course.ID) {
		return fmt.Errorf("course id %q is not safe for a file name", course.ID)
	}
	catalog, err := loadCoursesFromRoot(s.CourseRoot)
	if err != nil {
		return err
	}
	catalog[course.ID] = course
	if _, err := NewCurriculumGraph(catalog); err != nil {
		return fmt.Errorf("validate curriculum catalog: %w", err)
	}
	path := filepath.Join(s.CourseRoot, fmt.Sprintf("%s.json", course.ID))
	paths, err := discoverCourseFiles(s.CourseRoot)
	if err != nil {
		return err
	}
	for _, candidate := range paths {
		existing, err := LoadCourseFile(candidate)
		if err != nil {
			return fmt.Errorf("load course graph %s: %w", candidate, err)
		}
		if existing.ID == course.ID {
			path = candidate
			break
		}
	}
	if err := validateCourseMediaFiles(path, course); err != nil {
		return err
	}
	data, err := json.MarshalIndent(course, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func (s Store) ResolveMediaAsset(courseID, assetID ID) (ResolvedMediaAsset, error) {
	if courseID == "" || assetID == "" {
		return ResolvedMediaAsset{}, errors.New("course id and media asset id are required")
	}
	if err := s.Ensure(); err != nil {
		return ResolvedMediaAsset{}, err
	}
	if snapshot, managed, err := s.releaseManagedCatalog(); err != nil {
		return ResolvedMediaAsset{}, err
	} else if managed {
		if _, ok := snapshot.courses[courseID]; !ok {
			return ResolvedMediaAsset{}, fmt.Errorf("course %q not found", courseID)
		}
		resolved, ok := snapshot.media[courseID][assetID]
		if !ok {
			return ResolvedMediaAsset{}, fmt.Errorf("media asset %q not found in course %q", assetID, courseID)
		}
		return resolved, nil
	}
	paths, err := discoverCourseFiles(s.CourseRoot)
	if err != nil {
		return ResolvedMediaAsset{}, err
	}
	for _, graphPath := range paths {
		course, err := LoadCourseFile(graphPath)
		if err != nil {
			return ResolvedMediaAsset{}, fmt.Errorf("load course graph %s: %w", graphPath, err)
		}
		if course.ID != courseID {
			continue
		}
		for _, asset := range course.MediaAssets {
			if asset.ID != assetID {
				continue
			}
			path, err := confinedCourseAssetPath(graphPath, asset.Src)
			if err != nil {
				return ResolvedMediaAsset{}, fmt.Errorf("resolve media asset %q: %w", assetID, err)
			}
			info, err := os.Stat(path)
			if err != nil {
				return ResolvedMediaAsset{}, fmt.Errorf("open media asset %q: %w", assetID, err)
			}
			if !info.Mode().IsRegular() {
				return ResolvedMediaAsset{}, fmt.Errorf("media asset %q is not a regular file", assetID)
			}
			return ResolvedMediaAsset{Asset: asset, Path: path}, nil
		}
		return ResolvedMediaAsset{}, fmt.Errorf("media asset %q not found in course %q", assetID, courseID)
	}
	return ResolvedMediaAsset{}, fmt.Errorf("course %q not found", courseID)
}

func confinedCourseAssetPath(graphPath, source string) (string, error) {
	base, err := filepath.Abs(filepath.Dir(graphPath))
	if err != nil {
		return "", err
	}
	candidate, err := filepath.Abs(filepath.Join(base, filepath.FromSlash(source)))
	if err != nil {
		return "", err
	}
	if !pathWithin(base, candidate) {
		return "", errors.New("asset path escapes the course graph directory")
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
		return "", errors.New("asset symlink escapes the course graph directory")
	}
	return realCandidate, nil
}

func pathWithin(base, candidate string) bool {
	relative, err := filepath.Rel(base, candidate)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func discoverCourseFiles(root string) ([]string, error) {
	byDirectory := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		name := strings.ToLower(entry.Name())
		if filepath.Ext(name) != ".json" || isCourseArtifactFile(name) {
			return nil
		}
		directory := filepath.Dir(path)
		byDirectory[directory] = append(byDirectory[directory], path)
		return nil
	})
	if err != nil {
		return nil, err
	}

	var selected []string
	for _, candidates := range byDirectory {
		sort.Strings(candidates)
		var canonical []string
		for _, path := range candidates {
			if isCanonicalCourseFile(filepath.Base(path)) {
				canonical = append(canonical, path)
			}
		}
		if len(canonical) > 0 {
			selected = append(selected, canonical...)
			continue
		}
		selected = append(selected, candidates...)
	}
	sort.Strings(selected)
	return selected, nil
}

func isCourseArtifactFile(name string) bool {
	return strings.HasSuffix(name, ".source-map.json") || name == "builtin-baseline.json" || name == CatalogManifestFilename
}

func isCanonicalCourseFile(name string) bool {
	name = strings.ToLower(name)
	return strings.HasSuffix(strings.TrimSuffix(name, ".json"), "-sol-u-v0")
}

func safeCourseID(id ID) bool {
	if id == "" {
		return false
	}
	for _, char := range id {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' || char == '.' {
			continue
		}
		return false
	}
	return id != "." && id != ".."
}

func LoadCourseFile(path string) (Course, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Course{}, err
	}
	course, err := decodeCourseFile(data)
	if err != nil {
		return Course{}, err
	}
	if err := validateCourseMediaFiles(path, course); err != nil {
		return Course{}, err
	}
	return course, nil
}

func decodeCourseFile(data []byte) (Course, error) {
	var course Course
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&course); err != nil {
		return Course{}, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return Course{}, errors.New("course JSON contains trailing values")
		}
		return Course{}, fmt.Errorf("decode trailing course JSON: %w", err)
	}
	if _, err := NewGraph(course); err != nil {
		return Course{}, err
	}
	if err := ValidateCourseContract(course); err != nil {
		return Course{}, err
	}
	return course, nil
}

func validateCourseMediaFiles(graphPath string, course Course) error {
	for _, asset := range course.MediaAssets {
		assetPath, err := confinedCourseAssetPath(graphPath, asset.Src)
		if err != nil {
			return fmt.Errorf("media asset %q: %w", asset.ID, err)
		}
		info, err := os.Stat(assetPath)
		if err != nil {
			return fmt.Errorf("media asset %q: %w", asset.ID, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("media asset %q is not a regular file", asset.ID)
		}
	}
	return nil
}

func (s Store) eventLogPath() string {
	return filepath.Join(s.Root, "events.jsonl")
}
