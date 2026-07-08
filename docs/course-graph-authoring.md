# Course Graph Authoring

Aristutor courses are graph-backed curricula. A course graph should encode what
the learner must understand, what must come first, and what practice proves
usable knowledge.

## Current TMAW Seed

The built-in `tmaw` course in `pkg/aristutor/seed.go` was hand-authored from
`the-math-academy-way.md`. It is intentionally compact, but it is not yet the
product of a repeatable ingestion pipeline.

Future course creation should use the project skill at
`skills/course-graph-builder`.

## Use The Skill

Ask Codex to use the skill explicitly:

```text
Use $course-graph-builder to convert <source> into an Aristutor course graph.
Output JSON suitable for `aristutor add-course`.
```

For built-in courses, ask for Go seed output instead:

```text
Use $course-graph-builder to revise pkg/aristutor/seed.go from <source>.
Preserve existing helpers and run the graph quality audit.
```

## Quality Standard

Two checks are mandatory:

1. Problems must require application or transfer. A learner should not be able
   to answer by copying a sentence from the exposition they just saw.
2. Nodes must not assume hidden technical knowledge. If a term, notation,
   procedure, convention, or background fact is required, it must be taught in
   the node itself or appear as an earlier prerequisite node.

This usually means adding more small prerequisite nodes than a normal textbook
chapter outline would include.

## Recommended Iteration Loop

1. Build a source map from the textbook, chapter, notes, or primary source.
2. Draft small nodes and knowledge points.
3. Audit hidden prerequisites before writing final problems.
4. Write at least one application problem per knowledge point.
5. Add prerequisite, association, and encompassing edges.
6. Run the skill's quality rubric.
7. Load the course through Aristutor and run tests.

For JSON courses:

```sh
go run ./cmd/aristutor add-course --file course.json
go test ./...
```

For built-in Go seed edits:

```sh
gofmt -w pkg/aristutor/seed.go
go test ./...
```

## Review Questions For A New Graph

- Which root nodes are assumed background rather than taught content?
- What is the first point where a diligent beginner would be confused?
- Which problems are still recall-only?
- Which distractors represent real misconceptions?
- Which encompassing edges grant too much review credit?
- Which nodes are too broad to remediate after failure?
