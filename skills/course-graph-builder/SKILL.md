---
name: course-graph-builder
description: Create, extend, revise, connect, and audit source-grounded aris.study course graphs from textbooks, papers, notes, syllabi, Markdown/PDF/text resources, software repositories, existing lessons, or learner feedback. Use when Codex needs to ingest or add source coverage; write a motivating course opening; turn a codebase into a developer guided tour; create or edit capability-first v3 course JSON; author explicit release-qualified capabilities, evidence contracts, activities, and capability edges; split, merge, move, or remove curriculum entities; build complete prerequisite lessons plus acquisition and reserved-review problem banks; repair dependencies or ambiguous problems; generate and attach diagrams, plots, images, or interactive media; or validate and compare course revisions.
---

# Course Graph Builder

Build a curriculum graph, not a chapter summary. Treat a “minimum concept” as the smallest independently assessable knowledge point. Group those atoms into the smallest coherent lesson nodes that should be unlocked, taught, and reviewed as one unit—not into source-sized chapters.

Require all of these outcomes:

1. Account for every instruction-bearing idea in the declared source scope.
2. Give each knowledge point one independently diagnosable objective and each lesson node one coherent progression.
3. Make release-qualified capability prerequisites express actual learning necessity and the required evidence level.
4. Make every problem require the learner to do domain work on a concrete case.
5. Emit structurally valid output with no placeholders, dangling references, or silent scope gaps.
6. Connect courses only when task-level evidence justifies the link; unrelated subjects may remain separate graph components.
7. Make every learner-visible page understandable at its delivery surface: define or prerequisite technical language, and make every problem independently clear when shown without its lesson title, exposition, rubric, or neighboring pages.
8. Open with a brief, motivating vision of the destination before asking the learner to absorb implementation detail or a bundle of prerequisite terminology.
9. Emit only graph schema v3 with an immutable `release_id`, authored capability criteria and evidence policies, capability edges, and one explicit lesson activity per node.

## Required References

Read all three references before authoring or revising learner-facing content:

- [course-graph-schema.md](references/course-graph-schema.md) for output fields, edge direction, source-map conventions, and validation.
- [quality-rubric.md](references/quality-rubric.md) for atomicity, coverage, alignment, problem, prerequisite, and domain audits.
- [visual-and-structured-authoring.md](references/visual-and-structured-authoring.md) for the mandatory representation ledger, structured Markdown/KaTeX, artifact creation, and visual verification.

When the source is a software repository or codebase, also read [repository-guided-tour.md](references/repository-guided-tour.md). Use its pinned source-line links, architecture and data-flow progression, code excerpts, and developer-onboarding acceptance test instead of producing a file-by-file summary.

When extending or editing an existing course, also read [course-revision-workflow.md](references/course-revision-workflow.md) for partial-course expansion, feedback repair, stable-ID and learner-state rules, structural migrations, media maintenance, and revision reporting.

For JSON output, run `scripts/audit_course_graph.py` before finalizing.

For a revision, preserve a baseline and run `scripts/audit_course_diff.py baseline.json candidate.json`. Treat state-sensitive removals or moves as unresolved until a migration or intentional reset is documented.

## Workflow

### 1. Declare the learner contract and scope

- State the target learner, available modalities or tools, and a short, explicit list of assumed knowledge. Do not hide assumptions inside “beginner,” “grade level,” or similar labels. Do not claim to teach oral, visual, experimental, or tool-mediated performance from text alone unless the needed modality is present.
- Record exact source boundaries by heading, section, page, line range, or stable citation.
- For a source repository, pin the exact commit, identify the remote when available, and treat immutable GitHub line links or repository-relative paths with exact line numbers as the source anchors.
- Distinguish source-backed content from inferred prerequisites needed to make that content teachable.
- Write a one-sentence course promise: why this study is worth doing, what concrete capability the learner will gain, and what representative destination will make that capability visible. Use it to constrain the opening lesson; do not turn it into a list of every topic.
- Never silently sample a requested source. For a large source, process chunks through one shared concept registry, then merge and deduplicate them. Call a graph partial only when its declared scope is partial.
- Load the existing course catalog before assigning dependencies. Node IDs are local to a course; every persistent knowledge, remediation, and graph relationship must use an exact release-qualified capability reference.

### 2. Build a coverage ledger before writing nodes

Inventory each new fact, distinction, rule, condition, procedure step, representation, interpretive move, and assessment-worthy skill in scope. Treat source exercises and worked examples as specifications of required learner operations: inventory the skills they demand, then create fresh cases rather than copying them. For each source atom, record:

- a source anchor;
- a learner-facing action such as classify, calculate, infer, construct, translate, diagnose, or justify;
- its disposition: `teach`, `assumed`, `excluded-with-reason`, or `inferred-prerequisite`;
- its source role: `direct`, `synthesis`, or `inferred`;
- its eventual node and knowledge-point IDs.

Keep a representation ledger beside the coverage ledger. For every taught atom, name the relationship to be understood, decide whether it can be meaningfully visualized, plan the artifact and learner action when it can, and record a reason when structured text is clearer. Do not silently default to paragraphs.

Keep a terminology ledger beside it. Record every domain-specific term, symbol, abbreviation, API name, and representation at its first learner-visible use. Classify it as `defined-locally`, `covered-by-prerequisite`, `explicitly-assumed`, or `supplied-for-this-task`, and point to the exact definition or prerequisite. Ordinary-language familiarity is not permission to assume technical meaning. If using a term requires more than a one-sentence gloss, teach it in an earlier knowledge point or node; do not smuggle a skill prerequisite into parentheses.

Plan the course opening beside these ledgers. It should motivate the destination, show one representative before/after case or question, and give only the high-level route needed to orient the learner. Mark its lesson node with `course-orientation`. Keep the opening first in the node array and free of incoming prerequisite edges; the runtime prioritizes that tagged frontier node without requiring artificial ordering edges. Defer names, components, mechanisms, exceptions, and schemas until the lesson that actually teaches and assesses them.

Do not mistake headings or paragraphs for concepts. One paragraph may contain many atoms; repeated passages may support one atom. Before finalizing, verify that every in-scope atom has exactly one documented disposition and that every node maps back to an anchor or an explicitly inferred prerequisite.

### 3. Form minimum knowledge points and coherent lessons

First split source content into minimum knowledge points. Split a candidate knowledge point when any test is true:

- A learner could succeed on one part while failing another.
- The parts require different prerequisites.
- The parts require different problem forms or have different common errors.
- One rule has separately learnable conditions, representations, or procedure steps.
- The title joins objectives with commas, slashes, “and,” or “versus”; treat this as a warning and apply the tests above.
- One part could remediate a later failure without reteaching the other parts.

Treat inferred prerequisites and terminology foundations exactly like source-direct content. A prerequisite node is not a glossary, readiness checklist, or permission to compress several definitions. If later work requires the learner to recognize, retrieve, distinguish, construct, or use two terms independently, make them separate capabilities and normally separate lesson nodes, each with aligned exposition, concrete worked examples, acquisition problems, and reserved-review problems. A one-sentence incidental gloss may remain local only when the term itself is not a capability target.

Merge source atoms into one knowledge point only when all parts express the same generative rule or capability, use the same prerequisite set, are necessarily exercised together, and would receive the same remediation. Keep mere examples and interchangeable instances inside a knowledge point. If individual dates, terms, symbols, vocabulary items, or forms must be independently retrieved or produced, model them separately; otherwise keep them as instances of a transferable rule.

Then group one or more ordered knowledge points into a lesson node only when they:

- scaffold one lesson-level capability;
- share essentially the same entry prerequisites and modality;
- form a short progression worth scheduling and mastering as one unit;
- can use per-knowledge-point `key_prerequisites` to localize failure without over-gating the whole lesson.

Default to one minimum knowledge point per lesson. Use multiple knowledge points only when they form one coherent activity with shared entry conditions; keep their evidence and review projections independent. Never group them merely to shorten the graph or front-load vocabulary.

Split lesson nodes when knowledge points need different hard-prerequisite paths, should be scheduled independently, or use different modalities. Do not preserve source bundling for convenience. Create later comparison or synthesis capabilities when the learner must coordinate already-established atoms.

### 4. Prove the lesson dependencies

Sketch a representative target task for each atom before wiring the graph. For every proposed prerequisite `A -> B`, point to a minimal target task in B and name the exact step that cannot be performed without A. Do not inflate B's prerequisites merely because an optional rich example mixes in A; move that example to later mixed practice or supply incidental information. Source order, topical similarity, rationale or motivation, and “helpful background” do not prove a prerequisite.

- Use `prerequisite` only for a true gate.
- Use `association` for a useful contrast or relationship that should not block progress.
- Use `encompassing` from the later/richer task to the earlier skill it necessarily exercises. Never point an encompassing edge from a prerequisite toward its dependent.
- Keep `key_prerequisites` as exact release-qualified capability references on a prerequisite path.
- Label prerequisite and encompassing edges with the capability dependency, not merely “builds on.”
- Remove redundant direct prerequisites when a path already captures the same dependency, unless the direct edge changes remediation behavior.
- Require the prerequisite subgraph to be acyclic and every non-root node to be reachable from appropriate roots.
- Finalize encompassing edges only after writing problems; derive them from earlier skills that successful performance actually exercises, not from topics mentioned in exposition.
- Check course boundaries as well as the current file. Every relationship uses the same release-qualified `capability_edges` shape; never duplicate an external capability or invent a local root.
- Store each cross-course capability edge exactly once: prerequisites in the dependent (`to`) course, encompassing edges in the richer (`from`) course, and associations in the lexicographically first endpoint course. Do not invent a bridge merely to force unrelated courses into one connected graph.
- Apply the same dependency witness, minimum-level, direction, weight, cycle, and problem-evidence rules across course releases. Reconcile both endpoint courses before adding one.

### 5. Author aligned lessons and worked examples

- Make the `course-orientation` lesson a gentle on-ramp. In roughly one short screen, answer: why this course, what concrete destination it reaches, what the learner will be able to do, and what one representative case looks like. Use plain language, progressive disclosure, and a selective diagram when it clarifies the journey. Do not enumerate internal components, define the course's whole vocabulary, paste a syllabus, or teach edge cases. State explicitly which detail the learner does **not** need yet.
- Keep a pure orientation non-assessable: one zero-problem knowledge point may carry its title and exposition, while activity completion records navigation without creating a knowledge claim. If the opening also teaches a real capability, split that into the first ordinary lesson with aligned examples and problems.
- Write the node summary as one coherent lesson-level capability and order its knowledge points from basic to advanced.
- Give each knowledge point one observable target. Keep its exposition limited to that atom and the minimum local vocabulary needed to use it.
- Define a technical term before using it to explain another technical term. On first use, give a plain-language meaning and a concrete instance, or link the lesson through a true prerequisite path to the node that did so. Titles, summaries, source links, diagrams, code identifiers, and assumed repository familiarity do not count as definitions.
- Make each worked example a complete, concrete domain instance with an input or evidence, reasoning or transformation, and outcome.
- Choose the clearest representation before writing prose. Create an instructional diagram, image, plot, animation, or interaction whenever a concept has a meaningful spatial, quantitative, temporal, structural, causal, or transformational representation, unless the representation would be redundant, misleading, inaccessible, or harder to read. Record each exception in the representation ledger.
- Structure learner-facing text with GitHub-flavored Markdown whenever structure carries meaning: numbered lists for sequences, bullets for parallel items, tables for mappings or comparisons, and language-tagged fenced blocks for code, logs, payloads, or literal data. Break up comma-separated process chains. Keep prose when narrative reasoning or explanation reads better.
- Preserve meaning-bearing notation, diacritics, units, chronology, quotation status, uncertainty, and source distinctions. Do not normalize away information the learner must use.
- Use KaTeX when mathematical notation is clearer than prose. Write learner-facing mathematical numerals and expressions with `$...$` inline or `$$...$$` for display math. Course graphs are JSON, so escape every TeX command backslash in the JSON source: write `$\\frac{a}{b}$`, not `$\frac{a}{b}$`. The JSON parser removes one escaping layer before the text reaches KaTeX.
- Prefer exact SVG or self-contained HTML for labeled diagrams, architecture, data flows, plots, and interactions. Use image generation for illustrative raster material when available. Inspect every artifact. Keep it beside the graph, declare it in `media_assets`, attach it to the exact lesson, example, or problem, and supply accessible alternatives plus a static fallback for interactive evidence.
- Treat text, nodes, connectors, arrowheads, annotations, and callouts as collision geometry, not decoration. Route connectors to shape boundaries, reserve whitespace for edge labels, keep annotations inside their owning container or in a dedicated callout lane, and expand the canvas rather than squeezing labels into gaps. Run a deterministic overlap/bounds check when an artifact generator exists, then inspect the rendered artifact at desktop and narrow widths; passing generation alone is not verification.
- State what the learner must inspect, manipulate, trace, compare, or infer from each artifact. Ensure at least one example or problem actively uses every instructional artifact; decoration does not satisfy the visual requirement.
- Use enough examples to cover the ordinary case and the important boundary, contrast, or transfer case—usually two or three. Do not add an example merely to meet a count.
- Keep `example` equal to the first entry of `examples` when using the array.
- Reject generic text such as “the learner checks the relevant condition,” “construct a fresh example,” or “choose this idea in a mixed review.” Those are instructions or placeholders, not worked examples.
- Verify each knowledge-point title, exposition, examples, and problems target the same atom. Verify the node title and summary accurately encompass all of its knowledge points without advertising unassessed content. Split or rename mismatches.

### 6. Write active-learning problems

Start by naming the target behavior and two or three plausible error models. Then author problems that expose those errors.

Write and cold-solve the prompt before writing or consulting its rubric and sample answer. Placement, review, search, notification, and single-page interfaces may present any problem by itself, so audit the prompt in isolation: hide the course, node, and knowledge-point titles; hide exposition, examples, neighboring pages, rubric, sample answer, and prior conversation. The prompt itself must name the learner action and identify the requested quantity, variable, claim, representation, trace, diagnosis, or repaired statement. For example, write “Solve for $n$ in $5n-13=52$ and explain…” rather than relying on a lesson title that says what to solve. Supply any implementation rule, grammar fragment, code excerpt, artifact, or state transition needed to interpret a programming question; “the call branch,” “the final increment,” or “the next failure” is meaningless without that local setup. The rubric may assess stated requirements but must not supply missing intent. For every symbol, pronoun, and referential phrase, verify that exactly one nearby antecedent and unit remains active. When a task asks the learner to diagnose and repair an error, state what the repaired statement is intended to express—for example a count, per-item price, or total cost—without revealing the repair.

Run an adversarial interpretation pass on that isolated prompt: list every materially different answer a careful learner could defend from the wording alone, including “I cannot tell what is being asked.” If more than one survives, rewrite the prompt to remove the ambiguity or expand the rubric to accept every interpretation that still assesses the target capability. Do not use evaluator strictness, page order, or remembered lesson context to compensate for an underspecified prompt. Accept equivalent variable names, notation, wording, methods, and other harmless variation explicitly in written-answer rubrics.

- Build a bank of at least six complementary strong problems when the source supports assessment. Keep at least four available for initial learning—normally discrimination or diagnosis, construction or production, transfer or representation change, and a boundary or misconception—and mark at least two additional fresh cases `reserved_for_review: true`. Each problem must use a genuinely different case or error model. Never pad the bank; mark a thin draft or revisit the atom when six nonredundant application tasks are not supportable.
- Set `reserved_for_review` explicitly to `false` on every acquisition problem and `true` on every delayed-review problem. Never reuse or disclose reserved-review cases in exposition, worked examples, diagnostics, or initial-learning problems. The runtime rejects missing or one-sided partitions, withholds review cases from lessons and placement, and serves them during spaced review, remediation practice, and retests.
- Put a fresh, concrete case, artifact, data set, passage, sentence, equation, observation, scenario, or construction constraint in every problem. Reserve assessment cases: do not reuse the worked example with superficial renaming.
- Ask the learner to calculate, classify, interpret, translate, order, infer, diagnose, repair, predict, compare, construct, or justify.
- Require performance of the domain capability. Do not ask which generic response “shows use of the concept,” when a learner should “choose the idea,” or how to make up an unspecified example.
- Reject any prompt answerable by copying or lightly paraphrasing one sentence from the exposition or replaying the worked example.
- Keep problems solvable from the node plus declared prerequisites. Supply incidental vocabulary, data, context, or notation when it is not itself being assessed.
- Include at least one boundary, misconception, or confusable-neighbor item when one exists.
- Make multiple-choice distractors correspond to named error models and match the correct choice in seriousness, specificity, and style.
- Give every written problem a concept-specific rubric and a concrete sample answer when evaluator calibration matters.
- Keep the rubric no narrower than the prompt. Never reject an answer merely because it differs from the sample while satisfying a reasonable reading and the target behavior.
- Vary correct-choice positions and task forms. Do not mechanically replace productive construction tasks with easier multiple-choice recognition.

Use artifacts as evidence, not decoration. The learner must inspect the artifact to answer.

For generated visual artifacts, verify every label, value, axis, unit, and visual relationship against the prompt and rubric before accepting the asset. Never let the image silently introduce a second defensible interpretation or visibly encode the answer.

### 7. Run five audits

1. **Opening and disclosure:** Read the first experience as a newcomer. Verify that the tagged orientation motivates a concrete destination, stays brief, withholds unnecessary terminology, and is actually first without a fake hard edge.
2. **Coverage:** Reconcile the graph against the source ledger; resolve unsupported nodes, omissions, duplicate atoms, and scope/title mismatches.
3. **Atomicity and alignment:** Apply the independent-failure test to every knowledge point, with a separate glossary-bundle check for every root and prerequisite node. Verify the lesson-grouping rules and one target across each knowledge point's fields and problems.
4. **Prerequisites:** Inventory every term, fact, notation, procedure, representation, and reasoning move used by each example and problem; classify each as local, supplied in the prompt, assumed, or linked earlier. Prove edge direction and remove cycles, contradictions, and clutter. Reject forward dependencies on concepts taught only in downstream nodes.
5. **Active learning and clarity:** Apply the copyability, concreteness, standalone-answerability, ambiguity, misconception, reserved-review, representation-ledger, structured-text, and no-placeholder checks in the rubric. Cold-solve each prompt with all surrounding course context hidden, test alternate readings, and judge quality before quantity.

Also compare prompts, examples, choice sets, rubrics, sample answers, and correct-choice positions across nodes. Reject lesson-title substitution templates, repeated generic choices, tautological sample answers, and detectable answer-position patterns.

### 8. Output and validate

- Emit valid aris.study JSON with stable lowercase-hyphen IDs. Production courses live under `course-graphs/`; do not introduce a built-in Go course seed.
- Author the v3 release contract directly. Never omit criteria, evidence policy, capability edges, or activities in expectation that the runtime will derive them. Use `skills/convert-course-graphs` only for a one-time conversion of an existing pre-v3 file.
- Preserve source anchors in the companion source map or final audit note; do not invent unsupported course JSON fields.
- Before revising an older unpartitioned course, run `scripts/migrate_problem_partitions.py` and review its thin-bank report. The migration preserves problem content and IDs; it does not pretend a small existing bank meets the newer 4+2 quality target.
- Run the JSON linter:

  ```sh
  python3 skills/course-graph-builder/scripts/audit_course_graph.py path/to/course.json \
    --min-problems 6 \
    --min-review-problems 2 \
    --source-map path/to/course.source-map.json \
    --strict
  ```

  Omit `--source-map` only when the deliverable uses a prose audit note instead of a companion map.

- Load JSON through `go run ./cmd/aris.study validate-course --file path/to/course.json` when working in this repo.
- After adding a course or editing a cross-course capability edge, run `go run ./cmd/aris.study validate-catalog --courses course-graphs` so both release-qualified endpoints, duplicate declarations, and global prerequisite cycles are checked together.
- For a new or materially rebuilt course, resolve every linter warning and keep `--strict`; a thin prerequisite bank or missing/gated orientation is not complete. When revising older content, record baseline warnings separately and do not attribute them to the candidate, but do not introduce new warnings.
- When revising an existing graph, compare node IDs and edge sets. A revision that claims finer granularity or changed ordering must contain the corresponding structural change, not only more examples or problems.
- Test generated and interactive media in the learner frontend, including narrow layouts and static fallbacks. Reconcile the representation ledger: every meaningful visual opportunity must have an artifact or a recorded reason for preferring structured text.
- Reconcile the terminology ledger: every technical first use must be defined locally, supplied for that page, explicitly assumed in the learner contract, or reachable through a prerequisite that teaches it.
- Report the course promise and opening-disclosure decision, declared scope, assumed knowledge, source coverage, inferred prerequisites, terminology closure, visual/structured representation decisions, reserved-review coverage, and any remaining thin lessons or uncertain edges. Do not describe a partial or padded draft as complete.
