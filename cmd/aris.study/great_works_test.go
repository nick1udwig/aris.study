package main

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"aris.study/pkg/arisstudy"
)

func iliadBundlePath() string {
	return filepath.Join("..", "..", "great-works", "example-iliad", "example-iliad.bundle.json")
}

func TestValidateWorkAcceptsCheckedInIliadBundle(t *testing.T) {
	if err := validateWork([]string{"--file", iliadBundlePath()}); err != nil {
		t.Fatalf("validateWork() error = %v", err)
	}
}

func TestInstallReadingBundlesServesNewIliadAlongsideBuiltInExample(t *testing.T) {
	service := arisstudy.NewService(
		arisstudy.NewStoreWithCourseRoot(t.TempDir(), t.TempDir()),
		nil,
	)
	if err := service.EnsureExampleLibrary(); err != nil {
		t.Fatalf("EnsureExampleLibrary() error = %v", err)
	}
	root := filepath.Join("..", "..", "great-works")
	stats, err := installReadingBundles(service, root)
	if err != nil {
		t.Fatalf("installReadingBundles() error = %v", err)
	}
	installedWorks := map[arisstudy.ID]bool{}
	for _, entry := range stats {
		installedWorks[entry.WorkID] = true
	}
	if !installedWorks[arisstudy.ExampleIliadWorkID] || !installedWorks["homer-the-iliad"] {
		t.Fatalf("installed bundle stats = %+v, want old and new Iliad bundles", stats)
	}
	if _, err := installReadingBundles(service, root); err != nil {
		t.Fatalf("second installReadingBundles() error = %v", err)
	}

	works, err := service.AvailableWorks()
	if err != nil {
		t.Fatal(err)
	}
	workTitles := map[string]bool{}
	for _, entry := range works {
		workTitles[entry.Work.Title] = true
	}
	if !workTitles["The Iliad"] || !workTitles["Claude Iliad"] {
		t.Fatalf("works = %+v, want built-in Iliad and Claude Iliad", works)
	}
	guides, err := service.ReadingGuides()
	if err != nil {
		t.Fatal(err)
	}
	guideWorks := map[arisstudy.ID]bool{}
	for _, guide := range guides {
		guideWorks[guide.WorkID] = true
	}
	if !guideWorks[arisstudy.ExampleIliadWorkID] || !guideWorks["homer-the-iliad"] {
		t.Fatalf("guides = %+v, want one old and one new Iliad guide", guides)
	}
	activities, err := service.ActivityDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	activityTitles := map[string]bool{}
	for _, activity := range activities {
		activityTitles[activity.Title] = true
	}
	if !activityTitles["The Iliad: Wrath at the beginning"] ||
		!activityTitles["Claude Iliad: The wrath and its price"] {
		t.Fatalf("activities = %+v, want both learner-visible Iliad readings", activities)
	}
}

func TestAddWorkPublishesBundleInDependencyOrder(t *testing.T) {
	original := http.DefaultClient
	defer func() { http.DefaultClient = original }()
	t.Setenv("ARIS_STUDY_TOKEN", "content-admin-token")
	var paths []string
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		paths = append(paths, request.URL.Path)
		if got := request.Header.Get("Authorization"); got != "Bearer content-admin-token" {
			t.Fatalf("authorization = %q", got)
		}
		if request.Header.Get("Idempotency-Key") == "" {
			t.Fatal("missing idempotency key")
		}
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Header:     make(http.Header),
		}, nil
	})}
	if err := addWork([]string{"--file", iliadBundlePath(), "--api", "http://example.test"}); err != nil {
		t.Fatalf("addWork() error = %v", err)
	}
	want := []string{"/admin/works", "/admin/source-packets", "/admin/reading-guides"}
	if strings.Join(paths, " ") != strings.Join(want, " ") {
		t.Fatalf("publish order = %v, want %v", paths, want)
	}

	paths = nil
	if err := addWork([]string{"--file", iliadBundlePath(), "--api", "http://example.test", "--skip-work", "--skip-packets"}); err != nil {
		t.Fatalf("addWork(--skip-work --skip-packets) error = %v", err)
	}
	if strings.Join(paths, " ") != "/admin/reading-guides" {
		t.Fatalf("guides-only publish = %v", paths)
	}
}
