package aristutor

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Store struct {
	Root string
}

func NewStore(root string) Store {
	if root == "" {
		root = ".aristutor"
	}
	return Store{Root: root}
}

func (s Store) Ensure() error {
	for _, dir := range []string{s.Root, s.courseDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (s Store) LoadCourses() (map[ID]Course, error) {
	courses := map[ID]Course{}
	for _, course := range BuiltinCourses() {
		courses[course.ID] = course
	}
	if err := s.Ensure(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.courseDir())
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		course, err := LoadCourseFile(filepath.Join(s.courseDir(), entry.Name()))
		if err != nil {
			return nil, err
		}
		courses[course.ID] = course
	}
	return courses, nil
}

func (s Store) SaveCourse(course Course) error {
	if course.ID == "" {
		return errors.New("course id is required")
	}
	if _, err := NewGraph(course); err != nil {
		return err
	}
	if err := s.Ensure(); err != nil {
		return err
	}
	path := filepath.Join(s.courseDir(), fmt.Sprintf("%s.json", course.ID))
	data, err := json.MarshalIndent(course, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func LoadCourseFile(path string) (Course, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Course{}, err
	}
	var course Course
	if err := json.Unmarshal(data, &course); err != nil {
		return Course{}, err
	}
	if _, err := NewGraph(course); err != nil {
		return Course{}, err
	}
	return course, nil
}

func (s Store) AppendEvent(event Event) error {
	if err := s.Ensure(); err != nil {
		return err
	}
	file, err := os.OpenFile(s.eventLogPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(data, '\n')); err != nil {
		return err
	}
	return nil
}

func (s Store) LoadEvents() ([]Event, error) {
	if err := s.Ensure(); err != nil {
		return nil, err
	}
	file, err := os.Open(s.eventLogPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	var events []Event
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var event Event
		if err := json.Unmarshal(line, &event); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].At.Before(events[j].At)
	})
	return events, nil
}

func (s Store) Learner(learnerID ID) (LearnerProfile, error) {
	courses, err := s.LoadCourses()
	if err != nil {
		return LearnerProfile{}, err
	}
	events, err := s.LoadEvents()
	if err != nil {
		return LearnerProfile{}, err
	}
	return ReplayLearner(learnerID, courses, events)
}

func (s Store) EventsForLearner(learnerID ID) ([]Event, error) {
	events, err := s.LoadEvents()
	if err != nil {
		return nil, err
	}
	var filtered []Event
	for _, event := range events {
		if event.LearnerID == learnerID {
			filtered = append(filtered, event)
		}
	}
	return filtered, nil
}

func (s Store) courseDir() string {
	return filepath.Join(s.Root, "courses")
}

func (s Store) eventLogPath() string {
	return filepath.Join(s.Root, "events.jsonl")
}
