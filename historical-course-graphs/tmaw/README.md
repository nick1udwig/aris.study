# TMAW Course Graph Comparison

This directory holds the first ingestion comparison set for
`the-math-academy-way.md`.

## Files

- `builtin-baseline.json`: direct export of the built-in `tmaw` Go seed.
- `skill-generated.json`: first course graph generated from the source using
  the `skills/course-graph-builder` workflow.
- `skill-generated-v2.json`: second generated pass after strengthening the
  skill's problem rules against copyable recall prompts.
- `skill-generated-v3.json`: third generated pass after adding
  rule-consequence examples and questions for lessons with clear logical
  rules.

## Source Scope

The first skill-generated pass emphasizes the source regions most relevant to
Aristutor's course-selection and learner-state MVP:

- Two-sigma / tutoring target: lines 946-1118.
- Science-of-learning adoption gap: lines 1144-1342.
- Working-memory model: lines 1362-1510.
- Knowledge graph and mastery use: lines 1538-1662.
- Cognitive learning strategies: lines 3043-5087.
- Spaced-repetition technical deep dive: lines 5520-5702.
- Diagnostic and learning-efficiency technical deep dives: lines 5703-5921.

The generated graph deliberately does not try to cover every chapter, FAQ, or
coaching note yet. It is a first comparable artifact for iterating on ingestion
quality.

## Hidden-Prerequisite Audit

The hand-built baseline starts directly at `active-learning` and
`direct-instruction`. The skill-generated graph adds earlier prerequisite roots
that a diligent learner may need before those ideas are teachable:

- `two-sigma-target`: why the system is trying to approximate individualized
  tutoring.
- `science-adoption-gap`: why effective strategies can feel ineffective in the
  moment.
- `memory-system-model`: working-memory and long-term-memory distinction.
- `knowledge-graph-prerequisites`: graph nodes and prerequisite links.

Those roots unlock more specific strategy nodes such as mastery learning,
cognitive load, active learning, spaced repetition, and targeted remediation.

## Comparison

Command:

```sh
go run ./cmd/aristutor compare-courses \
  historical-course-graphs/tmaw/builtin-baseline.json \
  historical-course-graphs/tmaw/skill-generated.json
```

Current baseline vs v2 output summary:

```text
baseline: tmaw "The Math Academy Way" nodes=17 knowledge_points=17 problems=33 edges=29 roots=active-learning,direct-instruction
  problem_types: multiple_choice=2 written=31 other=0
  edge_types: prerequisite=20 association=3 encompassing=6 other=0
candidate: tmaw-skill-v2 "The Math Academy Way: Skill-Generated Graph v2" nodes=20 knowledge_points=20 problems=20 edges=37 roots=knowledge-graph-prerequisites,memory-system-model,science-adoption-gap,two-sigma-target
  problem_types: multiple_choice=15 written=5 other=0
  edge_types: prerequisite=29 association=3 encompassing=5 other=0
```

Current v1 vs v2 output summary:

```text
baseline: tmaw-skill "The Math Academy Way: Skill-Generated Graph" nodes=20 knowledge_points=20 problems=20 edges=37 roots=knowledge-graph-prerequisites,memory-system-model,science-adoption-gap,two-sigma-target
  problem_types: multiple_choice=10 written=10 other=0
  edge_types: prerequisite=29 association=3 encompassing=5 other=0
candidate: tmaw-skill-v2 "The Math Academy Way: Skill-Generated Graph v2" nodes=20 knowledge_points=20 problems=20 edges=37 roots=knowledge-graph-prerequisites,memory-system-model,science-adoption-gap,two-sigma-target
  problem_types: multiple_choice=15 written=5 other=0
  edge_types: prerequisite=29 association=3 encompassing=5 other=0

nodes only in baseline: (none)
nodes only in candidate: (none)
edges only in baseline: (none)
edges only in candidate: (none)
```

Current v2 vs v3 output summary:

```text
baseline: tmaw-skill-v2 "The Math Academy Way: Skill-Generated Graph v2" nodes=20 knowledge_points=20 problems=20 edges=37 roots=knowledge-graph-prerequisites,memory-system-model,science-adoption-gap,two-sigma-target
  problem_types: multiple_choice=15 written=5 other=0
  edge_types: prerequisite=29 association=3 encompassing=5 other=0
candidate: tmaw-skill-v3 "The Math Academy Way: Skill-Generated Graph v3" nodes=20 knowledge_points=20 problems=28 edges=37 roots=knowledge-graph-prerequisites,memory-system-model,science-adoption-gap,two-sigma-target
  problem_types: multiple_choice=16 written=12 other=0
  edge_types: prerequisite=29 association=3 encompassing=5 other=0

nodes only in baseline: (none)
nodes only in candidate: (none)
edges only in baseline: (none)
edges only in candidate: (none)
```

Main differences:

- Baseline is compact and closer to the Aristutor implementation model.
- Skill-generated graph is more explicit about hidden prerequisites before
  learning-strategy nodes.
- Baseline includes `lesson-queue` and `learner-state`; the generated graph
  currently folds those ideas into `learning-efficiency-technology`.
- Generated v2 keeps the skill-generated topology but replaces trivial
  copyable prompts with more artifact interpretation, plausible misconception
  distractors, and prerequisite/confusable-concept discrimination.
- Generated v3 keeps the v2 topology but expands examples and questions where
  the lesson has explicit if/then rules, such as mastery gates, frontier
  membership, spaced-review scheduling, non-interference, remediation, and
  repetition-compression credit.
- Generated graphs have fewer total problems than the baseline, but v2 and v3
  have more structured application checks than the first generated pass.
- Generated graph still needs deeper coverage of coaching, diagnostics, XP,
  and FAQ material.

## Next Ingestion Iterations

1. Add source-anchor metadata support to the schema or keep a sidecar
   source-map file.
2. Split generation by chapter chunks, then merge and deduplicate nodes.
3. Add a problem-quality audit command that flags recall-only prompts.
4. Add a hidden-prerequisite audit report comparing root nodes, key
   prerequisites, and edge coverage.
5. Decide whether app-specific nodes like `lesson-queue` and `learner-state`
   belong in the generated course or in separate Aristutor developer training.
