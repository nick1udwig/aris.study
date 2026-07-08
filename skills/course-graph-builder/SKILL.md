---
name: course-graph-builder
description: Convert textbooks, papers, notes, syllabi, Markdown/PDF/text course resources, or existing lessons into Aristutor-style course graphs with small lesson nodes, knowledge points, prerequisite/association/encompassing edges, and application-focused problems. Use when Codex needs to ingest source material, author or revise a course graph, audit prerequisite coverage, improve non-regurgitation problems, or output course JSON/Go seed data for Aristutor.
---

# Course Graph Builder

## Overview

Build a grounded, teachable course graph from source material. Optimize for two non-negotiables:

1. Problems must require application, transfer, diagnosis, construction, prediction, computation, classification, debugging, or comparison. Do not ask learners to repeat the wording they just saw.
2. Lessons must not rely on hidden technical knowledge. If a learner needs a concept, term, method, notation, or mental model to understand or solve a node, add it as an earlier prerequisite node or explicitly attach it as a key prerequisite.

## Required References

Read these files before authoring or revising a graph:

- [course-graph-schema.md](references/course-graph-schema.md) for Aristutor output shape and edge semantics.
- [quality-rubric.md](references/quality-rubric.md) for problem-quality and prerequisite-audit checks.

## Workflow

1. Define scope.
   - Identify source material, target learner level, desired granularity, and output format: JSON course, Go seed code, or review notes.
   - If the source is large, build one coherent chapter/unit first and leave explicit TODOs for uncovered regions.

2. Build a source map.
   - Segment the source into teachable ideas, procedures, definitions, examples, and assessment-worthy skills.
   - Keep source anchors in working notes and the final audit note: chapter/page/heading/section/quote fragment. Do not add unsupported JSON fields for anchors unless the local schema supports them.
   - Do not invent authoritative claims without a source anchor or a clearly marked inference.

3. Create atomic lesson nodes.
   - One node should teach the smallest useful concept or skill that can be practiced independently.
   - Each node needs a concise summary and one or more knowledge points.
   - Each knowledge point needs exposition, an example, and problems.
   - Split a node if it teaches multiple unrelated ideas, introduces multiple new notations, or needs more than one hidden prerequisite.

4. Run the hidden-prerequisite audit before writing problems.
   - For every proposed exposition, example, and problem, list the technical terms, notation, procedures, and assumptions needed to understand it.
   - If any item is not everyday knowledge, not taught inside the same node, and not already mastered by an earlier node, create or link a prerequisite node.
   - Prefer adding prerequisites over making exposition bloated. A concise lesson plus correct prerequisites is better than a dense lesson.

5. Write application-first problems.
   - Start from what the learner should be able to do, not what sentence they should remember.
   - Use fresh contexts, examples, numbers, or cases that do not appear verbatim in the exposition.
   - For multiple choice, make distractors plausible misconceptions. Avoid joke answers and pure vocabulary checks.
   - For written answers, include a rubric and, when useful, a sample answer for evaluator calibration.

6. Add graph edges.
   - Add prerequisite edges when one node is required to learn or solve another.
   - Add association edges for conceptually related nodes that should inform scheduling or contrast but are not required.
   - Add encompassing edges when successful practice on a later node gives meaningful review credit for an earlier node.
   - Add key prerequisites on knowledge points when remediation should target a specific earlier node after repeated failure.

7. Audit the graph as a curriculum.
   - Frontier sanity: root nodes should be approachable with the target learner's assumed background.
   - Unlock sanity: every non-root node should become teachable when its prerequisites are mastered.
   - Non-interference sanity: avoid long runs of highly confusable adjacent nodes unless the lesson explicitly contrasts them.
   - Review sanity: encompassing edges should be conservative; do not grant review credit for concepts barely mentioned.

8. Output and validate.
   - Output valid Aristutor course JSON or Go seed code, using stable lowercase-hyphen IDs.
   - If editing this repo, run graph validation through tests or by loading the course with `NewGraph`.
   - Include a short audit note naming any weak prerequisites, thin problem sets, or source regions that need a second pass.

## Problem Quality Rules

Reject or rewrite any problem that can be answered by copying a sentence from the immediately preceding exposition.

Prefer these patterns:

- Apply the concept to a new case.
- Choose the next step in a procedure.
- Diagnose an error or misconception.
- Construct an example or counterexample.
- Predict what changes when a condition changes.
- Compare two superficially similar cases.
- Translate between representations.
- Solve a small concrete instance.

Avoid these patterns unless they are only a warm-up before application:

- "Define X."
- "What does the text say about X?"
- "List the three points above."
- Questions that use the same noun phrase and answer structure as the exposition.

## Prerequisite Quality Rules

Use the "confused but honest learner" test: if a diligent learner could fail because the problem silently assumes a concept not yet taught, add the missing concept to the graph.

Common hidden prerequisites:

- technical vocabulary
- notation
- domain conventions
- prerequisite procedures
- units and coordinate systems
- proof patterns
- algebraic transformations
- reading strategies for primary sources
- background historical context

Do not solve hidden prerequisites by adding one parenthetical definition when the learner must actively use the idea. Make it a prerequisite node with its own example and application problem.
