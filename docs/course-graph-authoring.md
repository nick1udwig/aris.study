# Course Graph Authoring

aris.study courses are graph-backed curricula. A course graph should encode what
the learner must understand, what must come first, and what practice proves
usable knowledge.

## Runtime Course Graphs

aris.study has no built-in production seed. Runtime courses are discovered from
JSON beneath `../courses/course-graphs/`; the compact Go graph in `seed_test.go` exists
only as a test fixture. Create and revise production courses with the project
skill at `../courses/skills/course-graph-builder`.

## Use The Skill

Ask Codex to use the skill explicitly:

```text
Use $course-graph-builder to convert <source> into an aris.study course graph.
Output JSON beneath `../courses/course-graphs/` and validate it with aris.study.
```

Images, video, audio, and self-contained interactive artifacts live beside the
course JSON, are declared in `media_assets`, and are referenced from the exact
lesson, worked example, or problem that uses them. Follow the skill's schema
for accessible alternatives, static fallbacks, and path confinement.

The skill maintains a representation ledger and creates diagrams, plots,
images, or interactions whenever a taught relationship can be meaningfully
visualized. It also restructures dense prose with Markdown tables, lists,
fenced code, and KaTeX when those forms are easier to inspect. Repository
sources use the skill's dedicated guided-tour workflow: pinned GitHub line
links where available, a focused architecture overview, important data flows,
small code excerpts, and developer-oriented comprehension tasks.

## Quality Standard

Every course starts with one brief lesson tagged `course-orientation`. It
motivates a concrete destination and shows one representative case before
introducing implementation detail. Keep it first in the node array and free of
incoming prerequisite edges; the queue prioritizes the tag without a fake
ordering dependency. The orientation is still a real lesson with examples and
both acquisition and reserved-review problems.

Prerequisite lessons receive the same treatment as every other lesson. Do not
front-load a glossary: split terms, representations, or procedures whenever a
learner could master or remediate them independently, and give each resulting
target its own worked examples and complete problem bank.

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
4. Write at least six nonredundant application problems per assessable knowledge point: keep at least four marked `reserved_for_review: false` and at least two additional fresh cases marked `reserved_for_review: true`. The runtime presents at most three unreserved cases during a lesson; unused unreserved cases remain fresh and rotate into later review, remediation, and retest work.
5. Add prerequisite, association, and encompassing `capability_edges` using
   release-qualified capability references for both local and cross-course
   relationships. Every encompassing edge must map every target criterion to
   the exact source criterion that exposes it. Unrelated courses may remain
   disconnected.
6. Run the skill's quality rubric.
7. Declare graph schema v3, an immutable `release_id`, authored criteria and
   evidence policy for every assessable capability, and one explicit lesson
   activity per node.
8. Refresh catalog-manifest schema v4 media hashes, then load the course
   through aris.study and run tests.

For course JSON:

```sh
python3 ../courses/skills/course-graph-builder/scripts/audit_course_graph.py course.json \
  --min-problems 6 --min-review-problems 2 --strict
python3 scripts/update_catalog_media_hashes.py --courses ../courses/course-graphs
python3 scripts/verify_catalog.py --courses ../courses/course-graphs
go run ./cmd/aris.study validate-course --file course.json
go run ./cmd/aris.study validate-catalog --courses ../courses/course-graphs
go test ./...
```

Every problem must include `reserved_for_review: false` or
`reserved_for_review: true`, and every knowledge point must contain both. The
loader rejects omitted flags, one-sided banks, unknown course fields, and the
former `questions` assessment format. Migrate older authored banks with:

```sh
python3 ../courses/skills/course-graph-builder/scripts/migrate_problem_partitions.py \
  ../courses/course-graphs --include '*-sol-u*.json'
```

The script preserves problem IDs and content and reports banks that still need
genuine authoring to reach the 4+2 quality target.

The runtime never derives missing release, capability, criterion, evidence
policy, edge, or activity fields and never loads a pre-v3 course graph. Convert
an existing graph or catalog once with `../courses/skills/convert-course-graphs`, then
author and publish only v3 files.

## Review Questions For A New Graph

- Which root nodes are assumed background rather than taught content?
- What is the first point where a diligent beginner would be confused?
- Which problems are still recall-only?
- Which problem cases are withheld from initial learning for delayed retrieval?
- Which concepts could be visualized more clearly, and where is the documented reason when no visual was created?
- Which distractors represent real misconceptions?
- Which encompassing edges lack a task witness, overstate coverage, or map the
  wrong source criterion to a target claim?
- Which nodes are too broad to remediate after failure?
