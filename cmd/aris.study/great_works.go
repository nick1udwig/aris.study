package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"aris.study/pkg/arisstudy"
)

func installReadingBundles(service arisstudy.Service, root string) ([]arisstudy.ReadingBundleStats, error) {
	if strings.TrimSpace(root) == "" {
		return nil, nil
	}
	var paths []string
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".bundle.json") {
			paths = append(paths, path)
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("discover Great Works bundles in %s: %w", root, err)
	}
	sort.Strings(paths)
	stats := make([]arisstudy.ReadingBundleStats, 0, len(paths))
	for _, path := range paths {
		bundle, err := arisstudy.LoadReadingBundleFile(path)
		if err != nil {
			return nil, fmt.Errorf("load Great Works bundle %s: %w", path, err)
		}
		bundleStats, err := bundle.Validate(time.Now().UTC())
		if err != nil {
			return nil, fmt.Errorf("validate Great Works bundle %s: %w", path, err)
		}
		if err := service.EnsureReadingBundle(bundle); err != nil {
			return nil, fmt.Errorf("install Great Works bundle %s: %w", path, err)
		}
		stats = append(stats, bundleStats)
	}
	return stats, nil
}

func validateWork(args []string) error {
	fs := flag.NewFlagSet("validate-work", flag.ExitOnError)
	file := fs.String("file", "", "reading bundle JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("usage: aris.study validate-work --file <work.bundle.json>")
	}
	bundle, err := arisstudy.LoadReadingBundleFile(*file)
	if err != nil {
		return err
	}
	stats, err := bundle.Validate(time.Now().UTC())
	if err != nil {
		return err
	}
	printReadingBundleStats(stats)
	return nil
}

func addWork(args []string) error {
	fs := flag.NewFlagSet("add-work", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	file := fs.String("file", "", "reading bundle JSON file")
	skipWork := fs.Bool("skip-work", false, "skip the work publication (edition already on the server)")
	skipPackets := fs.Bool("skip-packets", false, "skip source packets (already on the server)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("usage: aris.study add-work --file <work.bundle.json> [--skip-work] [--skip-packets]")
	}
	bundle, err := arisstudy.LoadReadingBundleFile(*file)
	if err != nil {
		return err
	}
	stats, err := bundle.Validate(time.Now().UTC())
	if err != nil {
		return fmt.Errorf("refusing to publish an invalid bundle: %w", err)
	}
	printReadingBundleStats(stats)
	if !*skipWork {
		payload, err := json.Marshal(bundle.WorkPublication)
		if err != nil {
			return err
		}
		if err := requestJSON(http.MethodPost, *api, "/admin/works", payload); err != nil {
			return fmt.Errorf("publish work %q: %w", bundle.WorkPublication.Work.ID, err)
		}
	}
	if !*skipPackets {
		for _, packet := range bundle.SourcePackets {
			payload, err := json.Marshal(packet)
			if err != nil {
				return err
			}
			if err := requestJSON(http.MethodPost, *api, "/admin/source-packets", payload); err != nil {
				return fmt.Errorf("publish source packet %q: %w", packet.ID, err)
			}
		}
	}
	for _, guide := range bundle.ReadingGuides {
		payload, err := json.Marshal(guide)
		if err != nil {
			return err
		}
		if err := requestJSON(http.MethodPost, *api, "/admin/reading-guides", payload); err != nil {
			return fmt.Errorf("publish reading guide %q: %w", guide.ID, err)
		}
	}
	return nil
}

func printReadingBundleStats(stats arisstudy.ReadingBundleStats) {
	fmt.Printf("valid reading bundle: work %s, edition %s, %d segment(s), %d source packet(s), %d reading guide(s), ~%d minute(s)\n",
		stats.WorkID, stats.EditionID, stats.Segments, stats.SourcePackets, stats.ReadingGuides, stats.EstimatedMinutes)
	if stats.PlacementDeferred > 0 {
		fmt.Printf("%d guide(s) declare course placement or capability evidence; the server re-validates those references at publish time\n", stats.PlacementDeferred)
	}
}
