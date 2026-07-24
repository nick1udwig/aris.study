package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"aris.study/pkg/arisstudy"
)

func addCourse(args []string) error {
	fs := flag.NewFlagSet("add-course", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	file := fs.String("file", "", "course JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("usage: aris.study add-course --file <course.json>")
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, "/courses", data)
}

func exportCourse(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: aris.study export-course <course-id> [--out course.json] [--data dir]")
	}
	courseID := arisstudy.ID(args[0])
	fs := flag.NewFlagSet("export-course", flag.ExitOnError)
	dataDir := fs.String("data", ".aris.study", "data directory for local JSON courses")
	coursesDir := fs.String("courses", arisstudy.DefaultCourseRoot, "course graph directory")
	out := fs.String("out", "", "output file; stdout when omitted")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	store := arisstudy.NewStoreWithCourseRoot(*dataDir, *coursesDir)
	courses, err := store.LoadCourses()
	if err != nil {
		return err
	}
	course, ok := courses[courseID]
	if !ok {
		return fmt.Errorf("course %q not found", courseID)
	}
	return writeCourseJSON(course, *out)
}

func validateCourse(args []string) error {
	fs := flag.NewFlagSet("validate-course", flag.ExitOnError)
	file := fs.String("file", "", "course JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("usage: aris.study validate-course --file course.json")
	}
	course, err := arisstudy.LoadCourseFile(*file)
	if err != nil {
		return err
	}
	printCourseStats("course", course)
	return nil
}

func validateCatalog(args []string) error {
	fs := flag.NewFlagSet("validate-catalog", flag.ExitOnError)
	coursesDir := fs.String("courses", arisstudy.DefaultCourseRoot, "course graph directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	courses, err := arisstudy.LoadCourseCatalog(*coursesDir)
	if err != nil {
		return err
	}
	nodes, internalEdges, crossCourseEdges := 0, 0, 0
	for _, course := range courses {
		nodes += len(course.Nodes)
		for _, edge := range course.CapabilityEdges {
			if edge.From.CourseID == edge.To.CourseID {
				internalEdges++
			} else {
				crossCourseEdges++
			}
		}
	}
	fmt.Printf("valid course catalog: %d course(s), %d node(s), %d internal capability edge(s), %d cross-course capability edge(s)\n", len(courses), nodes, internalEdges, crossCourseEdges)
	if _, statErr := os.Stat(arisstudy.CatalogManifestPath(*coursesDir)); statErr == nil {
		manifest, manifestErr := arisstudy.LoadCourseCatalogManifest(*coursesDir)
		if manifestErr != nil {
			return manifestErr
		}
		published, alpha := 0, 0
		for _, release := range manifest.Releases {
			switch release.Status {
			case arisstudy.CourseReleasePublished:
				published++
			case arisstudy.CourseReleaseAlpha:
				alpha++
			}
		}
		fmt.Printf("release manifest: %d published, %d alpha; canonical builder %s\n", published, alpha, manifest.CanonicalBuilder)
	}
	return nil
}

func compareCourses(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: aris.study compare-courses <baseline.json> <candidate.json>")
	}
	left, err := arisstudy.LoadCourseFile(args[0])
	if err != nil {
		return fmt.Errorf("load baseline: %w", err)
	}
	right, err := arisstudy.LoadCourseFile(args[1])
	if err != nil {
		return fmt.Errorf("load candidate: %w", err)
	}
	printCourseStats("baseline", left)
	printCourseStats("candidate", right)
	fmt.Println()
	printIDDiff("nodes only in baseline", nodeIDs(left), nodeIDs(right))
	printIDDiff("nodes only in candidate", nodeIDs(right), nodeIDs(left))
	printCapabilityEdgeDiff("capability edges only in baseline", left.CapabilityEdges, right.CapabilityEdges)
	printCapabilityEdgeDiff("capability edges only in candidate", right.CapabilityEdges, left.CapabilityEdges)
	return nil
}

func writeCourseJSON(course arisstudy.Course, out string) error {
	if _, err := arisstudy.NewGraph(course); err != nil {
		return err
	}
	data, err := json.MarshalIndent(course, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if out == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	dir := filepath.Dir(out)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(out, data, 0o644)
}

func printCourseStats(label string, course arisstudy.Course) {
	graph, err := arisstudy.NewGraph(course)
	if err != nil {
		fmt.Printf("%s: invalid: %v\n", label, err)
		return
	}
	problemTypes := map[arisstudy.ProblemType]int{}
	knowledgePoints := 0
	problems := 0
	for _, node := range course.Nodes {
		knowledgePoints += len(node.KnowledgePoints)
		for _, kp := range node.KnowledgePoints {
			problems += len(kp.Problems)
			for _, problem := range kp.Problems {
				problemTypes[problem.Type]++
			}
		}
	}
	edgeCounts := map[arisstudy.EdgeKind]int{}
	for _, edge := range course.CapabilityEdges {
		edgeCounts[edge.Kind]++
	}
	crossCourseEdges := 0
	for _, edge := range course.CapabilityEdges {
		if edge.From.CourseID != edge.To.CourseID {
			crossCourseEdges++
		}
	}
	fmt.Printf("%s: %s %q nodes=%d capabilities=%d knowledge_points=%d problems=%d capability_edges=%d cross_course_edges=%d roots=%s\n",
		label, course.ID, course.Title, len(course.Nodes), len(course.Capabilities), knowledgePoints, problems, len(course.CapabilityEdges), crossCourseEdges, joinIDs(graph.Roots()))
	fmt.Printf("  problem_types: multiple_choice=%d written=%d other=%d\n",
		problemTypes[arisstudy.ProblemMultipleChoice], problemTypes[arisstudy.ProblemWritten], problems-problemTypes[arisstudy.ProblemMultipleChoice]-problemTypes[arisstudy.ProblemWritten])
	fmt.Printf("  edge_types: prerequisite=%d association=%d encompassing=%d other=%d\n",
		edgeCounts[arisstudy.EdgePrerequisite], edgeCounts[arisstudy.EdgeAssociation], edgeCounts[arisstudy.EdgeEncompassing], len(course.CapabilityEdges)-edgeCounts[arisstudy.EdgePrerequisite]-edgeCounts[arisstudy.EdgeAssociation]-edgeCounts[arisstudy.EdgeEncompassing])
}

func printCapabilityEdgeDiff(label string, left, right []arisstudy.CapabilityEdge) {
	rightSet := map[string]bool{}
	for _, edge := range right {
		rightSet[capabilityEdgeLabel(edge)] = true
	}
	var out []string
	for _, edge := range left {
		key := capabilityEdgeLabel(edge)
		if !rightSet[key] {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	fmt.Printf("%s: %s\n", label, strings.Join(out, ", "))
}

func capabilityEdgeLabel(edge arisstudy.CapabilityEdge) string {
	return fmt.Sprintf("%s -> %s [%s:%s]", edge.From.QualifiedID(), edge.To.QualifiedID(), edge.Kind, edge.MinimumLevel)
}

func nodeIDs(course arisstudy.Course) []arisstudy.ID {
	ids := make([]arisstudy.ID, 0, len(course.Nodes))
	for _, node := range course.Nodes {
		ids = append(ids, node.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func printIDDiff(label string, left, right []arisstudy.ID) {
	rightSet := map[arisstudy.ID]bool{}
	for _, id := range right {
		rightSet[id] = true
	}
	var out []arisstudy.ID
	for _, id := range left {
		if !rightSet[id] {
			out = append(out, id)
		}
	}
	fmt.Printf("%s: %s\n", label, joinIDs(out))
}

func courses(args []string) error {
	fs := flag.NewFlagSet("courses", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	raw := fs.Bool("json", false, "print raw JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	data, err := requestBytes(http.MethodGet, *api, "/courses", nil)
	if err != nil {
		return err
	}
	if *raw {
		return printJSON(data)
	}
	var courses []arisstudy.Course
	if err := json.Unmarshal(data, &courses); err != nil {
		return err
	}
	for _, course := range courses {
		fmt.Printf("%s\t%s\tnodes=%d\tcapability_edges=%d\n", course.ID, course.Title, len(course.Nodes), len(course.CapabilityEdges))
	}
	return nil
}
