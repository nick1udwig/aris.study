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

## Lesson Node

```json
{
  "id": "active-learning",
  "title": "Active Learning",
  "summary": "One sentence describing what the learner can understand or do after this node.",
  "knowledge_points": [],
  "tags": ["retrieval", "practice"]
}
```

A node should be the smallest independently teachable concept or skill. Split nodes when a learner would need to master one part before another.

## Knowledge Point

```json
{
  "id": "active-learning-core",
  "title": "Active learning over passive fluency",
  "exposition": "Concise explanation.",
  "example": "Worked example using the concept.",
  "questions": ["Legacy written prompt if needed."],
  "problems": [],
  "key_prerequisites": ["retrieval-practice"]
}
```

Use `key_prerequisites` for targeted remediation. These should be the earlier nodes most directly responsible for failure on this knowledge point.

## Problem

```json
{
  "id": "active-learning-core-mc1",
  "type": "multiple_choice",
  "prompt": "Which activity best demonstrates active learning in a new context?",
  "choices": [
    {"id": "A", "text": "Reread the same paragraph until it feels familiar."},
    {"id": "B", "text": "Close the source and explain the idea from memory."},
    {"id": "C", "text": "Watch another explanation without pausing."}
  ],
  "correct_answer": "B",
  "rubric": "The answer should identify retrieval or problem solving rather than passive exposure."
}
```

```json
{
  "id": "active-learning-core-written1",
  "type": "written",
  "prompt": "Design a short task that checks whether a learner understood a paragraph about retrieval practice.",
  "rubric": "A satisfactory answer gives a concrete task requiring retrieval, explanation, classification, prediction, or problem solving without looking back.",
  "sample_answer": "Ask the learner to close the text, state the main claim from memory, and apply it to a new example."
}
```

Problem types:

- `multiple_choice`: graded by code against `correct_answer`.
- `written`: graded by the tutor/evaluator using `rubric` and optional `sample_answer`.

`questions` is legacy-compatible. Prefer `problems` for new work.

## Edge

```json
{
  "from": "active-learning",
  "to": "spaced-repetition",
  "kind": "prerequisite",
  "weight": 1,
  "metadata": {"label": "optional explanation"}
}
```

Edge kinds:

- `prerequisite`: `from` must be learned before `to` is teachable.
- `association`: nodes are related but neither is required for the other.
- `encompassing`: successful practice on `from` gives review credit for `to`.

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
