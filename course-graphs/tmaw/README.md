# The Math Academy Way course graph

`skill-generated-sol-u-v0.json` is the published TMAW graph loaded by
Aristutor. Its companion source map records the learner contract, exact source
boundaries, and coverage dispositions.

## Published graph

- Course ID: `the-math-academy-way`
- 73 lesson nodes and 73 minimum knowledge points
- 292 problems: four complementary problems per knowledge point
- 12 accessible SVG diagrams and plots, each attached to one problem that
  requires the artifact as evidence
- 99 internal edges and no inter-course edges

The July 2026 assessment expansion preserved all existing course, node,
knowledge-point, problem, and edge IDs. It added problem IDs ending in `-3`
and `-4`, plus 12 new media IDs. No learner-state migration or reset is
required.

## Source and learner scope

The graph covers the instructional body of Chapters 1–32 (source lines
946–5947) and the operational FAQs (lines 5958–6980) in
`course-sources/the-math-academy-way.md`. Chapters marked as in progress are
covered only to the extent of their written source text.

The course is for adult educators, coaches, parents, curriculum designers, and
serious learners evaluating the book's learning-system model. It assumes
secondary-school reading comprehension, whole-number arithmetic, percentages
and simple ratios, and the ability to interpret a small directed prerequisite
graph. Available modalities are text, small tables and learner traces, and
accessible static diagrams and plots; no external tools are required.

The source map explicitly excludes front matter, repeated bibliographies,
pricing and content-authorship notes, the glossary, references, and the
unintegrated “Notes for Future Additions.” Those notes are not silently treated
as finished chapters.

## Assessment expansion

The historical published baseline contained two written problems per knowledge
point. Every knowledge point now also has:

- one multiple-choice discrimination or diagnosis case with misconception-based
  distractors; and
- one written construction, transfer, boundary, or policy case with a
  concept-specific rubric and concrete sample answer.

The resulting bank has 73 multiple-choice and 219 written problems. The new
correct-choice positions are distributed across A, B, and C (27, 24, and 22)
without a simple repeating sequence.

The media-backed problems cover delayed-learning evidence, the source's
fourfold-rate claim, memory-flow traces, prerequisite frontiers, variable
practice, spacing, interleaving, FIRe evidence propagation, learner-topic speed,
diagnostic confidence, learning efficiency, and review-answer order. All plotted
numbers are labeled as constructed assessment data rather than measurements
reported by the source.

See `assets/README.md` for asset provenance and regeneration instructions.

## Validation

Run the strict course audit and application validators with:

```sh
python3 skills/course-graph-builder/scripts/audit_course_graph.py \
  course-graphs/tmaw/skill-generated-sol-u-v0.json \
  --min-problems 4 \
  --source-map course-graphs/tmaw/skill-generated-sol-u-v0.source-map.json

go run ./cmd/aristutor validate-course \
  --file course-graphs/tmaw/skill-generated-sol-u-v0.json

go run ./cmd/aristutor validate-catalog --courses course-graphs
```

The revision diff against the preserved baseline is:

```sh
python3 skills/course-graph-builder/scripts/audit_course_diff.py \
  historical-course-graphs/tmaw/skill-generated-sol-u-v0.json \
  course-graphs/tmaw/skill-generated-sol-u-v0.json \
  --baseline-source-map \
    historical-course-graphs/tmaw/skill-generated-sol-u-v0.source-map.json \
  --candidate-source-map \
    course-graphs/tmaw/skill-generated-sol-u-v0.source-map.json
```

The strict audit reports zero errors and zero warnings. The revision diff
reports 146 added problems, 12 added media assets, no removals or moves, and no
state-sensitive impact.

## Historical comparison files

The other `skill-generated*.json` files are earlier ingestion experiments kept
for graph-quality comparisons. The matching files under
`historical-course-graphs/tmaw/` preserve their historical state. They are not
the published graph.
