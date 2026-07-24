package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"aris.study/pkg/arisstudy"
)

func TestDevelopmentBackendArgsEnableGraphViewer(t *testing.T) {
	want := []string{"run", "./cmd/aris.study", "serve", "--graph-viewer", "--addr", "127.0.0.1:9090"}
	if got := developmentBackendArgs([]string{"--addr", "127.0.0.1:9090"}); !slices.Equal(got, want) {
		t.Fatalf("developmentBackendArgs() = %v, want %v", got, want)
	}
}

func TestServeAddress(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{name: "default", want: "127.0.0.1:8080"},
		{name: "separate value", args: []string{"--debug-ui", "--addr", "0.0.0.0:9090"}, want: "0.0.0.0:9090"},
		{name: "equals value", args: []string{"--addr=localhost:7070"}, want: "localhost:7070"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := serveAddress(test.args); got != test.want {
				t.Fatalf("serveAddress(%v) = %q, want %q", test.args, got, test.want)
			}
		})
	}
}

func TestServeCourseRoot(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{name: "default", want: arisstudy.DefaultCourseRoot},
		{name: "empty uses default", args: []string{"--courses="}, want: arisstudy.DefaultCourseRoot},
		{name: "separate value", args: []string{"--debug-ui", "--courses", "courses/dev"}, want: "courses/dev"},
		{name: "equals value", args: []string{"--courses=/tmp/courses"}, want: "/tmp/courses"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := serveCourseRoot(test.args); got != test.want {
				t.Fatalf("serveCourseRoot(%v) = %q, want %q", test.args, got, test.want)
			}
		})
	}
}

func TestServeGreatWorksRoot(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{name: "default", want: arisstudy.DefaultGreatWorksRoot},
		{name: "empty disables discovery", args: []string{"--great-works="}, want: ""},
		{name: "separate value", args: []string{"--debug-ui", "--great-works", "works/dev"}, want: "works/dev"},
		{name: "equals value", args: []string{"--great-works=/tmp/works"}, want: "/tmp/works"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := serveGreatWorksRoot(test.args); got != test.want {
				t.Fatalf("serveGreatWorksRoot(%v) = %q, want %q", test.args, got, test.want)
			}
		})
	}
}

func TestDevelopmentSourceStampChangesForGoSource(t *testing.T) {
	root := newDevelopmentSourceTree(t)
	path := filepath.Join(root, "pkg", "example.go")
	if err := os.WriteFile(path, []byte("package example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := developmentSourceStamp(root, "course-graphs")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Millisecond)
	if err := os.WriteFile(path, []byte("package example\n// changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := developmentSourceStamp(root, "course-graphs")
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Fatal("source stamp did not change")
	}
}

func TestDevelopmentSourceStampChangesForCourseGraph(t *testing.T) {
	root := newDevelopmentSourceTree(t)
	path := filepath.Join(root, "course-graphs", "topic", "course.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"id":"first"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := developmentSourceStamp(root, "course-graphs")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"id":"changed-course"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := developmentSourceStamp(root, "course-graphs")
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Fatal("source stamp did not change")
	}
}

func TestDevelopmentSourceStampUsesConfiguredCourseRoot(t *testing.T) {
	root := newDevelopmentSourceTree(t)
	courseRoot := t.TempDir()
	path := filepath.Join(courseRoot, "course.json")
	if err := os.WriteFile(path, []byte(`{"id":"first"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := developmentSourceStamp(root, courseRoot)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"id":"changed-course"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := developmentSourceStamp(root, courseRoot)
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Fatal("source stamp did not change")
	}
}

func TestDevelopmentSourceStampChangesForGreatWorksBundle(t *testing.T) {
	root := newDevelopmentSourceTree(t)
	greatWorksRoot := filepath.Join(root, "great-works")
	path := filepath.Join(greatWorksRoot, "iliad", "iliad.bundle.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"work_publication":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := developmentSourceStamp(root, "course-graphs", greatWorksRoot)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"work_publication":{"changed":true}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := developmentSourceStamp(root, "course-graphs", greatWorksRoot)
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Fatal("source stamp did not change for a Great Works bundle")
	}
}

func newDevelopmentSourceTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, directory := range []string{"cmd", "pkg"} {
		if err := os.Mkdir(filepath.Join(root, directory), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
