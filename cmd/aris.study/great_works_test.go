package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aris.study/pkg/arisstudy"
)

func iliadBundlePath() string {
	return filepath.Join("..", "..", arisstudy.DefaultGreatWorksRoot, "homer-the-iliad", "homer-the-iliad.bundle.json")
}

func TestValidateWorkAcceptsCheckedInIliadBundle(t *testing.T) {
	if err := validateWork([]string{"--file", iliadBundlePath()}); err != nil {
		t.Fatalf("validateWork() error = %v", err)
	}
}

func TestInstallReadingBundlesPublishesStandaloneGuideWithoutLoadingLegacyCatalog(t *testing.T) {
	courseRoot := t.TempDir()
	if err := os.WriteFile(
		arisstudy.CatalogManifestPath(courseRoot),
		[]byte(`{"schema_version":2}`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	service := arisstudy.NewService(
		arisstudy.NewStoreWithCourseRoot(t.TempDir(), courseRoot),
		nil,
	)
	root := filepath.Dir(iliadBundlePath())
	stats, err := installReadingBundles(service, root)
	if err != nil {
		t.Fatalf("installReadingBundles() error = %v", err)
	}
	if len(stats) != 1 {
		t.Fatalf("installed bundle stats = %+v, want one Iliad bundle", stats)
	}
	if _, err := installReadingBundles(service, root); err != nil {
		t.Fatalf("second installReadingBundles() error = %v", err)
	}

	works, err := service.AvailableWorks()
	if err != nil {
		t.Fatal(err)
	}
	if len(works) != 1 || works[0].Work.ID != "homer-the-iliad" {
		t.Fatalf("works = %+v, want authored Iliad only", works)
	}
	guides, err := service.ReadingGuides()
	if err != nil {
		t.Fatal(err)
	}
	if len(guides) != 1 || guides[0].WorkID != "homer-the-iliad" {
		t.Fatalf("guides = %+v, want one authored Iliad guide", guides)
	}
	activities, err := service.ActivityDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	if len(activities) != 1 || activities[0].Kind != arisstudy.ActivityReading {
		t.Fatalf("activities = %+v, want one learner-visible Iliad reading", activities)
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
