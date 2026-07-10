# Course Graph Schema

Use this reference when outputting an Aristutor course graph.

## Course

```json
{
  "id": "course-id",
  "title": "Course Title",
  "description": "Short purpose statement",
  "source": "source file, URL, citation, or note",
  "nodes": [],
  "edges": []
}
```

IDs must be stable, lowercase, hyphen-separated strings. Do not encode ordering numbers into IDs unless the source itself uses meaningful numbered units.

Make `source` a resolvable file path or citation and include the declared section/page range when the graph covers only part of it. Do not let a title or description imply coverage beyond that range.

## Companion Source Map

Keep coverage and provenance outside the course JSON because the current Go schema has no per-node source fields. Use a final audit note or a companion `<course-id>.source-map.json` such as:

```json
{
  "course_id": "course-id",
  "scope": ["Chapter 1, sections 1-4"],
  "target_learner": "Introductory physical-science learner",
  "available_modalities": ["text", "small data tables"],
  "tools_required": [],
  "assumed_knowledge": ["whole-number arithmetic"],
  "entries": [
    {
      "source_anchor": "Chapter 1, section 2, rule 3",
      "source_atom": "A fixed amount of gas at constant temperature has an inverse pressure-volume relationship.",
      "learner_action": "Predict the pressure change after volume changes while controls stay fixed.",
      "disposition": "teach",
      "source_role": "direct",
      "node_id": "pressure-volume-inverse-relation",
      "knowledge_point_id": "pressure-volume-inverse-relation-core"
    }
  ]
}
```

Allow these dispositions: `teach`, `assumed`, `excluded-with-reason`, and `inferred-prerequisite`. Use source roles `direct`, `synthesis`, and `inferred`. Omit `node_id` and `knowledge_point_id` only when the disposition is not `teach` or `inferred-prerequisite`. This sidecar is an audit artifact, not an input accepted by `LoadCourseFile`.

## Lesson Node

```json
{
  "id": "equality-relation",
  "title": "Equality as a Same-Value Relation",
  "summary": "Determine whether two arithmetic expressions have the same value regardless of which side looks like an answer.",
  "knowledge_points": [],
  "tags": ["arithmetic", "notation"]
}
```

A node is the lesson-level unit of unlocking, scheduling, mastery, and review. Give it one coherent capability and one or more ordered knowledge points that scaffold from basic to advanced. Group knowledge points only when they share essentially the same entry prerequisites and modality and are worth teaching as one short progression. Split the node when grouping would over-gate a knowledge point, hide an independently schedulable lesson, or make the node-level mastery signal ambiguous.

## Knowledge Point

```json
{
  "id": "equality-relation-core",
  "title": "Both sides of an equation have the same value",
  "exposition": "The equality sign asserts that the expression on its left and the expression on its right have the same value; it does not mean that an answer must come next.",
  "example": "In 7 + 5 = 12, the left side evaluates to 12, matching the right side, so the equation is true.",
  "examples": [
    "In 7 + 5 = 12, the left side evaluates to 12, matching the right side, so the equation is true.",
    "The statement 7 + 5 = 13 has equation form but is false because its sides have values 12 and 13.",
    "The statement 18 = 6 * 3 is true even though the single numeral appears on the left; both sides have value 18."
  ],
  "questions": ["Legacy written prompt if needed."],
  "problems": [],
  "key_prerequisites": ["addition-expressions"]
}
```

Use `example` for the first/canonical worked example and `examples` for additional concrete cases. Each example must include domain input or evidence, the relevant reasoning or transformation, and an outcome; labels such as “boundary example” are not substitutes for an instance. Use as many examples as needed for ordinary and important boundary/transfer cases, normally two or three. Keep `example` equal to the first entry of `examples` for older readers.

A knowledge point is the minimum independently assessable concept: one proposition, procedure, contrast, representation, or interpretive move with its own exposition, examples, problems, and failure signature. If a learner could master one advertised part while failing another, split the knowledge point even when both remain in the same lesson node.

Use `key_prerequisites` for targeted remediation. Every ID must name an existing earlier node and lie on a prerequisite path to the containing node. Do not retain IDs from nodes removed during a split or rename.

## Problem

```json
{
  "id": "equality-relation-core-mc1",
  "type": "multiple_choice",
  "prompt": "A learner says that = means 'write the answer next.' Which true equation most directly disproves that rule?",
  "choices": [
    {"id": "A", "text": "4 + 5 = 9"},
    {"id": "B", "text": "9 = 4 + 5"},
    {"id": "C", "text": "4 + 5 = 10"}
  ],
  "correct_answer": "B",
  "rubric": "B places the single value before the operation while preserving equal values on both sides, directly challenging the learner's directional misconception."
}
```

```json
{
  "id": "equality-relation-core-written1",
  "type": "written",
  "prompt": "Write a true equation with an addition or subtraction expression on both sides, then justify it by evaluating both sides.",
  "rubric": "The response must contain an operation on each side of =, produce the same value on both sides, and state those matching values.",
  "sample_answer": "8 + 4 = 15 - 3 because both sides evaluate to 12."
}
```

Problem types:

- `multiple_choice`: graded by code against `correct_answer`.
- `written`: graded by the tutor/evaluator using `rubric` and optional `sample_answer`.

`questions` is legacy-compatible. Prefer `problems` for new work.

Every problem ID must be unique within the course. A problem must assess the containing knowledge point on a concrete case; a generic prompt about whether someone is “using the idea” does not satisfy the schema's pedagogical intent even if its JSON shape is valid.

## Edge

```json
{
  "from": "addition-expressions",
  "to": "equality-relation",
  "kind": "prerequisite",
  "weight": 1,
  "metadata": {"label": "Equality tasks compare the value of an addition expression with another side, so the learner must evaluate addition expressions first."}
}
```

Edge kinds:

- `prerequisite`: `from` must be learned before `to` is teachable.
- `association`: nodes are related but neither is required for the other.
- `encompassing`: successful practice on the later or richer `from` node gives review credit for the earlier skill in `to`.

When a formerly bundled lesson is split into sibling nodes, use `prerequisite` instead of `association` only if a representative problem on the later sibling has a step that cannot be performed without the earlier one. Keep the edge label specific enough to name that step. Source order or an inverse/confusable relationship alone is insufficient.

Require these graph invariants:

- every endpoint names an existing node;
- prerequisite edges form a directed acyclic graph;
- no duplicate or self edges exist;
- an encompassing edge does not point in the same direction as a prerequisite path;
- direct prerequisite edges do not merely duplicate an existing transitive path unless they intentionally affect remediation;
- edge metadata labels explain prerequisite and encompassing evidence when authoring new graphs.

Use conservative `encompassing` weights:

- `1.0`: the later task necessarily uses the earlier concept.
- `0.7-0.9`: the earlier concept is substantially exercised.
- `0.4-0.6`: the earlier concept is meaningfully touched but not central.
- Avoid lower weights unless there is a clear scheduling reason.

## Go Seed Conventions

In this repo, built-in courses live in `pkg/aristutor/seed.go`.

Use helpers consistently:

- `lesson(id, title, summary, []KnowledgePoint{...}, tags...)`
- `kp(id, title, exposition, example, []string{...}, prereqIDs...)`
- `withProblems(kp(...), []Problem{...})` when adding structured problems.
- `pre(from, to)`, `assoc(from, to, label)`, and `encompass(from, to, weight)` for edges.

After editing Go seed data, run:

```sh
gofmt -w pkg/aristutor/seed.go
go test ./...
```

For course JSON in this repository, run both the pedagogical/structural linter and the application loader:

```sh
python3 skills/course-graph-builder/scripts/audit_course_graph.py path/to/course.json
go run ./cmd/aristutor validate-course --file path/to/course.json
```

`NewGraph` validates node and edge endpoints but does not currently catch every dangling `key_prerequisites` ID, prerequisite cycle, generic placeholder, or reversed encompassing edge; the linter covers those additional checks.
