---
name: course-graph-builder
description: Convert textbooks, papers, notes, syllabi, Markdown/PDF/text resources, or existing lessons into source-grounded Aristutor course graphs. Extract minimum independently masterable concepts, connect lessons with defensible prerequisite/association/encompassing edges, and author concrete application and transfer problems instead of exposition-copying or generic filler. Use when Codex needs to ingest course material, create or revise course JSON/Go seed data, audit source coverage or lesson granularity, repair graph dependencies, improve active-learning problems, or validate an Aristutor course graph.
---

# Course Graph Builder

Build a curriculum graph, not a chapter summary. Treat a “minimum concept” as the smallest independently assessable knowledge point. Group those atoms into the smallest coherent lesson nodes that should be unlocked, taught, and reviewed as one unit—not into source-sized chapters.

Require all of these outcomes:

1. Account for every instruction-bearing idea in the declared source scope.
2. Give each knowledge point one independently diagnosable objective and each lesson node one coherent progression.
3. Make prerequisite edges express actual learning necessity.
4. Make every problem require the learner to do domain work on a concrete case.
5. Emit structurally valid output with no placeholders, dangling references, or silent scope gaps.

## Required References

Read both references before authoring or revising a graph:

- [course-graph-schema.md](references/course-graph-schema.md) for output fields, edge direction, source-map conventions, and validation.
- [quality-rubric.md](references/quality-rubric.md) for atomicity, coverage, alignment, problem, prerequisite, and domain audits.

For JSON output, run `scripts/audit_course_graph.py` before finalizing.

## Workflow

### 1. Declare the learner contract and scope

- State the target learner, available modalities or tools, and a short, explicit list of assumed knowledge. Do not hide assumptions inside “beginner,” “grade level,” or similar labels. Do not claim to teach oral, visual, experimental, or tool-mediated performance from text alone unless the needed modality is present.
- Record exact source boundaries by heading, section, page, line range, or stable citation.
- Distinguish source-backed content from inferred prerequisites needed to make that content teachable.
- Never silently sample a requested source. For a large source, process chunks through one shared concept registry, then merge and deduplicate them. Call a graph partial only when its declared scope is partial.

### 2. Build a coverage ledger before writing nodes

Inventory each new fact, distinction, rule, condition, procedure step, representation, interpretive move, and assessment-worthy skill in scope. Treat source exercises and worked examples as specifications of required learner operations: inventory the skills they demand, then create fresh cases rather than copying them. For each source atom, record:

- a source anchor;
- a learner-facing action such as classify, calculate, infer, construct, translate, diagnose, or justify;
- its disposition: `teach`, `assumed`, `excluded-with-reason`, or `inferred-prerequisite`;
- its source role: `direct`, `synthesis`, or `inferred`;
- its eventual node and knowledge-point IDs.

Do not mistake headings or paragraphs for concepts. One paragraph may contain many atoms; repeated passages may support one atom. Before finalizing, verify that every in-scope atom has exactly one documented disposition and that every node maps back to an anchor or an explicitly inferred prerequisite.

### 3. Form minimum knowledge points and coherent lessons

First split source content into minimum knowledge points. Split a candidate knowledge point when any test is true:

- A learner could succeed on one part while failing another.
- The parts require different prerequisites.
- The parts require different problem forms or have different common errors.
- One rule has separately learnable conditions, representations, or procedure steps.
- The title joins objectives with commas, slashes, “and,” or “versus”; treat this as a warning and apply the tests above.
- One part could remediate a later failure without reteaching the other parts.

Merge source atoms into one knowledge point only when all parts express the same generative rule or capability, use the same prerequisite set, are necessarily exercised together, and would receive the same remediation. Keep mere examples and interchangeable instances inside a knowledge point. If individual dates, terms, symbols, vocabulary items, or forms must be independently retrieved or produced, model them separately; otherwise keep them as instances of a transferable rule.

Then group one or more ordered knowledge points into a lesson node only when they:

- scaffold one lesson-level capability;
- share essentially the same entry prerequisites and modality;
- form a short progression worth scheduling and mastering as one unit;
- can use per-knowledge-point `key_prerequisites` to localize failure without over-gating the whole lesson.

Split lesson nodes when knowledge points need different hard-prerequisite paths, should unlock or be reviewed independently, use different modalities, or make the combined mastery signal ambiguous. Do not preserve source bundling for convenience. Create later comparison or synthesis knowledge points or nodes when the learner must coordinate already-mastered atoms.

### 4. Prove the lesson dependencies

Sketch a representative target task for each atom before wiring the graph. For every proposed prerequisite `A -> B`, point to a minimal target task in B and name the exact step that cannot be performed without A. Do not inflate B's prerequisites merely because an optional rich example mixes in A; move that example to later mixed practice or supply incidental information. Source order, topical similarity, rationale or motivation, and “helpful background” do not prove a prerequisite.

- Use `prerequisite` only for a true gate.
- Use `association` for a useful contrast or relationship that should not block progress.
- Use `encompassing` from the later/richer task to the earlier skill it necessarily exercises. Never point an encompassing edge from a prerequisite toward its dependent.
- Keep `key_prerequisites` to existing earlier nodes on a prerequisite path.
- Label prerequisite and encompassing edges with the capability dependency, not merely “builds on.”
- Remove redundant direct prerequisites when a path already captures the same dependency, unless the direct edge changes remediation behavior.
- Require the prerequisite subgraph to be acyclic and every non-root node to be reachable from appropriate roots.
- Finalize encompassing edges only after writing problems; derive them from earlier skills that successful performance actually exercises, not from topics mentioned in exposition.

### 5. Author aligned lessons and worked examples

- Write the node summary as one coherent lesson-level capability and order its knowledge points from basic to advanced.
- Give each knowledge point one observable target. Keep its exposition limited to that atom and the minimum local vocabulary needed to use it.
- Make each worked example a complete, concrete domain instance with an input or evidence, reasoning or transformation, and outcome.
- Preserve meaning-bearing notation, diacritics, units, chronology, quotation status, uncertainty, and source distinctions. Do not normalize away information the learner must use.
- Use enough examples to cover the ordinary case and the important boundary, contrast, or transfer case—usually two or three. Do not add an example merely to meet a count.
- Keep `example` equal to the first entry of `examples` when using the array.
- Reject generic text such as “the learner checks the relevant condition,” “construct a fresh example,” or “choose this idea in a mixed review.” Those are instructions or placeholders, not worked examples.
- Verify each knowledge-point title, exposition, examples, and problems target the same atom. Verify the node title and summary accurately encompass all of its knowledge points without advertising unassessed content. Split or rename mismatches.

### 6. Write active-learning problems

Start by naming the target behavior and two or three plausible error models. Then author problems that expose those errors.

- Require at least two complementary strong problems when the source supports assessment: normally one genuine discrimination or diagnosis task and one genuine construction, prediction, or transfer task. Add further nonredundant cases only to cover a distinct boundary, representation, or error model. Never pad a quota; mark a thin draft or revisit the atom when only weak filler is possible.
- Put a fresh, concrete case, artifact, data set, passage, sentence, equation, observation, scenario, or construction constraint in every problem. Reserve assessment cases: do not reuse the worked example with superficial renaming.
- Ask the learner to calculate, classify, interpret, translate, order, infer, diagnose, repair, predict, compare, construct, or justify.
- Require performance of the domain capability. Do not ask which generic response “shows use of the concept,” when a learner should “choose the idea,” or how to make up an unspecified example.
- Reject any prompt answerable by copying or lightly paraphrasing one sentence from the exposition or replaying the worked example.
- Keep problems solvable from the node plus declared prerequisites. Supply incidental vocabulary, data, context, or notation when it is not itself being assessed.
- Include at least one boundary, misconception, or confusable-neighbor item when one exists.
- Make multiple-choice distractors correspond to named error models and match the correct choice in seriousness, specificity, and style.
- Give every written problem a concept-specific rubric and a concrete sample answer when evaluator calibration matters.
- Vary correct-choice positions and task forms. Do not mechanically replace productive construction tasks with easier multiple-choice recognition.

Use artifacts as evidence, not decoration. The learner must inspect the artifact to answer.

### 7. Run four audits

1. **Coverage:** Reconcile the graph against the source ledger; resolve unsupported nodes, omissions, duplicate atoms, and scope/title mismatches.
2. **Atomicity and alignment:** Apply the independent-failure test to every knowledge point, then verify the lesson-grouping rules and one target across each knowledge point's fields and problems.
3. **Prerequisites:** Inventory every term, fact, notation, procedure, representation, and reasoning move used by each example and problem; classify each as local, supplied in the prompt, assumed, or linked earlier. Prove edge direction and remove cycles, contradictions, and clutter. Reject forward dependencies on concepts taught only in downstream nodes.
4. **Active learning:** Apply the copyability, concreteness, answerability, misconception, and no-placeholder checks in the rubric. Judge quality before quantity.

Also compare prompts, examples, choice sets, rubrics, sample answers, and correct-choice positions across nodes. Reject lesson-title substitution templates, repeated generic choices, tautological sample answers, and detectable answer-position patterns.

### 8. Output and validate

- Emit valid Aristutor JSON or Go seed code with stable lowercase-hyphen IDs.
- Preserve source anchors in the companion source map or final audit note; do not invent unsupported course JSON fields.
- Run the JSON linter:

  ```sh
  python3 skills/course-graph-builder/scripts/audit_course_graph.py path/to/course.json \
    --source-map path/to/course.source-map.json
  ```

  Omit `--source-map` only when the deliverable uses a prose audit note instead of a companion map.

- Load JSON through `go run ./cmd/aristutor validate-course --file path/to/course.json` when working in this repo.
- For Go seed changes, run `gofmt -w pkg/aristutor/seed.go` and `go test ./...`.
- Resolve all linter errors. Review every warning rather than blindly suppressing it.
- When revising an existing graph, compare node IDs and edge sets. A revision that claims finer granularity or changed ordering must contain the corresponding structural change, not only more examples or problems.
- Report declared scope, assumed knowledge, source coverage, inferred prerequisites, and any remaining thin lessons or uncertain edges. Do not describe a partial or padded draft as complete.
