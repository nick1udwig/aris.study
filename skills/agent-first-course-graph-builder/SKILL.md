---
name: agent-first-course-graph-builder
description: Design, create, extend, revise, and audit motivated aris.study course graphs by choosing the learner journey before mining the provided materials, then grounding every final lesson and instructional claim with precise citations from those materials. Use when Codex needs to turn textbooks, papers, notes, syllabi, Markdown/PDF/text resources, software repositories, existing lessons, or feedback into course JSON without inheriting the source's chapter order or voice; author atomic prerequisite lessons, worked examples, acquisition and reserved-review problem banks, media, internal or inter-course edges, source maps, repository guided tours, or learner-state-safe revisions; and validate the result against aris.study's graph protocol and learning-science constraints.
---

# Agent-First Course Graph Builder

Design the course as an expert teacher, then use the provided materials as its evidence base. Do not use a reference book's organization as the latent syllabus.

Require all of these outcomes:

1. Begin with a concrete learner destination, motivation, and teaching throughline.
2. Choose the course's capabilities, nodes, examples, and dependencies from learner needs before extracting source topics.
3. Ground every final knowledge point and every material instructional claim in the provided evidence corpus.
4. Narrow, replace, merge, or remove anything the corpus does not support. Never attach a merely adjacent citation.
5. Preserve atomic mastery, active practice, prerequisite, review, remediation, media, and graph-integrity constraints.
6. Emit valid aris.study JSON without inventing citation fields in the runtime graph.
7. Make every learner-facing page earn its place: write for understanding, action, efficient study, and durable recall, using the representation whose structure best carries the meaning.

## Required references

Read these references before authoring:

- [agent-first-authoring.md](references/agent-first-authoring.md) for the sealed teaching blueprint, course-to-source evidence matrix, grounding loop, and source-complete variant.
- [math-academy-learning-design.md](references/math-academy-learning-design.md) for the direct learning-science basis and the constraints to preserve.
- [course-graph-schema.md](references/course-graph-schema.md) for output fields, edge direction, source-map conventions, and validation.
- [quality-rubric.md](references/quality-rubric.md) for grounding, motivation, atomicity, alignment, problem, prerequisite, and domain audits.
- [visual-and-structured-authoring.md](references/visual-and-structured-authoring.md) for representation planning, structured Markdown/KaTeX, artifact creation, and visual verification.

For a software repository or codebase, also read [repository-guided-tour.md](references/repository-guided-tour.md). Design the owner journey before inventorying implementation details, then ground it in pinned source lines.

For an existing course, also read [course-revision-workflow.md](references/course-revision-workflow.md). Preserve IDs when their semantic meaning is stable, and treat structural changes as learner-state migrations.

## Non-negotiable ordering

For a new course, complete and record Pass A before reading the instructional body of the provided materials. Bibliographic metadata, the user's scope statement, and filenames may be inspected only to identify the subject and evidence corpus. Do not extract headings, make a source atom inventory, or browse for teachable claims yet.

If the materials are already visible in the conversation or familiar from prior work, do not pretend to forget them. Still construct Pass A from the learner contract and destination without following their headings, sequence, examples, or phrasing. Record any unavoidable prior source influence.

Do not parallelize Pass A and Pass B across agents. The grounding agent must receive the frozen blueprint, and no source-mining result may arrive while the blueprint is being formed. Parallelize citation search only after the blueprint is frozen, partitioning by stable knowledge-point IDs and reconciling all results centrally.

## Pass A: design the course

### 1. Declare the learner contract

State:

- the target learner and their reason for learning;
- available modalities and tools;
- a short explicit list of assumed knowledge;
- the intended course scope and important exclusions;
- the provided materials that will count as the evidence corpus;
- a one-sentence promise naming why the course matters, the capability it develops, and a representative destination.

Treat the materials as a bounded citation corpus, not a completeness mandate. If the user explicitly requires exhaustive source coverage, use the source-complete pass only after the learner-first spine is stable.

### 2. Create a teaching brief

Without mining the corpus, choose:

- one authentic terminal performance;
- one motivating phenomenon, question, transformation, or recurring context;
- the learner's likely starting mental model;
- the smallest high-level moves that bridge the start and destination;
- what detail to defer until it becomes useful;
- how the course will sound in a natural teacher's voice rather than a source commentator's voice.

The opening should make the learner want the destination and show a representative case. Do not turn it into a roadmap quiz, glossary, bibliography, or chapter summary.

Plan at least one brief motivation node at the very start of the course and tag it `course-orientation`. In one or two short paragraphs, explain why the subject is worth studying, what useful capability the course develops, how the subject connects to other domains or goals, and where it may matter in practice. Ground the learner before introducing details. This node is an orientation page, not a mastery test: it needs one lightweight knowledge point to carry its title and exposition, but it may omit `example`, `examples`, and `problems` entirely.

### 3. Draft the frozen blueprint

For each assessable candidate node, record:

- `why_now`: the learner need or question it answers;
- one observable capability;
- a representative task that demonstrates the capability;
- two or three plausible error models;
- true entry prerequisites and the exact task step each prerequisite enables;
- what mastering the node unlocks;
- ordinary, boundary, and transfer example ideas;
- whether a meaningful visual or structured representation exists;
- how it advances the motivating throughline.

For the non-assessable motivation node, record its learner-facing purpose, promised destination, domain connections, practical value, evidence obligations, and details deliberately deferred; do not invent an observable mastery task or error model for a page that will not assess one.

Keep an assessable candidate only when it is useful for the destination, independently diagnosable, and rich enough for six nonredundant application cases. Treat isolated facts and incidental vocabulary as supplied context unless independent retrieval or use is genuinely part of the destination.

Split knowledge points with the independent-failure, prerequisite-divergence, task-divergence, error-divergence, and remediation-divergence tests. Default to one minimum knowledge point per lesson. Group several only when they form one short progression with essentially the same entry prerequisites, modality, mastery signal, and remediation.

Place all motivation nodes first in the node array, normally using one. Keep every tagged `course-orientation` node free of prerequisite and encompassing edges: reading an overview is not evidence of a skill and must not gate later learning or receive review credit. Keep the motivation specific and useful rather than promotional, cite its material claims in the source map, and defer assessable domain capabilities to the lessons that follow.

Sketch prerequisite edges from task-level dependency witnesses, not narrative order. Plan association edges for useful non-gating relationships. Delay encompassing edges until problems show that a richer task necessarily exercises an earlier skill.

Freeze the blueprint before source inspection. Preserve its node IDs during grounding when semantic identity stays stable; log every later addition, removal, merge, split, reorder, or target change with its evidence reason.

## Pass B: ground and author the course

### 4. Inspect the evidence corpus

Read the provided materials deeply only now. Search from each blueprint capability and claim into the corpus; do not walk the source outline looking for topics to add.

Build a course-to-source evidence matrix. For every knowledge point, identify:

- the instructional claim or capability that needs support;
- one or more exact source anchors from the provided materials;
- the source claim those anchors actually support;
- whether support is `direct` or requires a documented `synthesis`;
- preserved conditions, scope, uncertainty, units, and exceptions;
- a verdict: `supported`, `supported-after-revision`, `conflict`, or `unsupported`.

Also map factual, causal, historical, quantitative, technical, and source-specific claims in exposition, examples, diagrams, and problems. A citation is valid only when its content entails the instructional claim at the stated level of generality. Keyword overlap and topical proximity do not count.

Author-created examples and problem cases need not occur in the source. Mark them as hypothetical or constructed when appropriate, and cite the governing rule or capability. Cite any real-world facts, data, quotations, code behavior, or historical details they rely on.

### 5. Run the grounding loop

- For `supported`, preserve the learner-first design and record the citation.
- For `supported-after-revision`, narrow or qualify the claim, example, problem, or node until the citation fully supports it.
- For `conflict`, resolve the discrepancy in favor of the provided corpus or present the disagreement explicitly when evaluating it is a learning target.
- For `unsupported`, find a different anchor in the provided corpus, replace or merge the target, remove it, or ask for additional course material. Do not leave an uncited taught node.

Never add a lesson merely because an interesting source section appeared during citation search. Add source-discovered content only when it fills an already-visible learner need, repairs a prerequisite gap, or is required by an explicitly source-complete contract; record the reason and rerun the design tests.

After each evidence-driven change, verify that motivation, progression, examples, and prerequisite logic still cohere. Citation language belongs in the source map or unobtrusive links, not in repetitive learner-facing phrases such as “the source argues,” unless interpreting the source itself is the target capability.

### 6. Author aligned lessons and examples

- Write every learner-visible string for the learner's developing mental model, not for a course author, reviewer, evaluator, source commentator, or validator. Direct declarative teaching is welcome; forced second-person phrasing is not required. Do not expose authoring machinery with lines such as “this course requires,” “a reviewer can audit,” or “this lesson stays intentionally narrow.” Keep terms such as course graph, node, knowledge point, rubric, problem bank, source map, and validation out of learner-facing text unless one is genuinely the subject being learned.
- Translate an internal teaching constraint into learner value or omit it. State what the learner should notice, decide, do, or check; explain the misconception or failure that the action prevents; and leave a compact cue the learner can retrieve later. For example, replace “This course requires an explicit column list so a reviewer can audit the mapping” with “Name the columns explicitly, then check each name-value pair from left to right; this catches missing or out-of-order values before the row is inserted.”
- Make each paragraph or structured block do identifiable instructional work: motivate a decision, explain a relationship, distinguish cases, guide an action, connect new knowledge to prior knowledge, or provide a retrieval cue. Delete filler, repeated summaries, author-facing scope notes, and detail that is not yet useful. End a section on its most useful learner action, distinction, or memory cue—not on what the course, lesson, reviewer, or assessment system requires.
- Match form to meaning. Use numbered steps for sequence, bullets for parallel choices, tables for repeated mappings or comparisons, fenced language-tagged blocks for literal code/data/logs, KaTeX for mathematical relationships, and diagrams or plots for spatial, temporal, causal, quantitative, or architectural structure. Use prose when a short explanation, motivation, causal account, or transition is genuinely clearest. Structure is a learning aid, not decoration.
- Optimize for efficient understanding and retention through progressive disclosure, explicit contrasts, meaningful chunking, concise signposting, and connections to the motivating throughline. Never make the learner mentally unpack a dense paragraph when a smaller structured representation makes the relationship easier to inspect and remember.
- Keep each assessable knowledge point focused on one observable target; keep the motivation point focused on orientation rather than mastery.
- Alternate minimum effective doses of direct explanation with active practice.
- Define technical language before using it, or reach it through a real prerequisite.
- Use concrete experience before higher abstraction when the domain permits it.
- Write complete worked examples with input or evidence, reasoning or transformation, and outcome. Usually use two or three to cover the ordinary case plus an important boundary or transfer.
- Enforce exposition-to-example novelty. Exposition should teach the general rule, model, syntax, or procedure; it must not fully solve the same concrete input, artifact, query, data, and outcome that the immediately following example presents. If exposition already contains a worked case, move that case into `example` and make the exposition general, or keep it and give the example a materially different case.
- Require every example to add a **novelty delta**: new evidence or inputs plus at least one application, decision, trace, transformation, boundary, or representation not already resolved in the exposition. A story wrapper or a few extra sentences around the identical query and result do not count.
- Prefer a motivated, recurring context when it clarifies why a technique matters, but vary contexts when transfer or discrimination is the target.
- Choose the clearest representation before defaulting to paragraphs. Attach and verify every instructional artifact.
- Keep `example` equal to `examples[0]`.

The opening motivation node is the only default exception to worked-example and problem-bank requirements. Keep its exposition to one or two short paragraphs, do not invent a token example or roadmap-recall questions, and let the runtime complete it after reading. If an opening node actually teaches an assessable capability, treat that capability as an ordinary lesson with fresh examples and both problem partitions instead of using the exception.

Run the subtraction test before accepting an example: hide the example and ask whether the exposition has already supplied its exact case and completed reasoning. If yes, the example is redundant. For instance, do not solve `SELECT 4 * 1.50 AS estimated_fee;` to `6.00` in exposition and then repeat that query as the example. Teach expression evaluation and aliases in exposition, then work the `4 * 1.50` case only in the example.

Do not convert citations into exposition. Learner-facing prose should read as direct teaching unless source interpretation or scholarly disagreement is itself the subject.

### 7. Write active-learning problem banks

For each assessable knowledge point, author at least six complementary, nonredundant problems when the capability supports them. A zero-problem `course-orientation` motivation node is intentionally non-assessable and exempt; every other knowledge point follows the normal bank requirements:

- at least four acquisition problems with `reserved_for_review: false`, normally spanning diagnosis or discrimination, construction or production, transfer or representation change, and a boundary or misconception;
- at least two fresh delayed-retrieval problems with `reserved_for_review: true` that do not appear in exposition, examples, diagnostics, or acquisition practice.

Every problem must require domain work on a concrete case and remain understandable when shown without lesson titles, exposition, examples, rubrics, or prior conversation. Cold-solve the isolated prompt, enumerate materially different defensible interpretations, and rewrite ambiguity or accept every equivalent answer that still demonstrates the target.

Use minimal blocking for initial acquisition. Design review cases for later spacing, retrieval, interleaving, and reduced scaffolding. Do not pad a fact that cannot support six useful cases; reconsider whether it deserves a knowledge point.

### 8. Finalize edges and run audits

- Prove every prerequisite with a minimal downstream task and the exact step that requires the earlier capability.
- Derive encompassing edges only from actual problem work, later/richer to earlier, with conservative weights.
- Use qualified `inter_course_edges` across courses and preserve the single-owner convention.
- Reconcile the terminology and representation ledgers.
- Read every learner-facing page for meaning density and representation fit: its organization should make the intended relationship easier to understand, use, and later retrieve.
- Run the audience test sentence by sentence: if a line primarily explains course policy, lesson scope, review convenience, rubric compliance, or author intent, rewrite it as learner-relevant knowledge or remove it. Then run the retrieval test: after a delay, what useful cue, action, contrast, or check would that line help the learner reconstruct?
- Run the rubric's grounding, pedagogy-preservation, motivation, atomicity, alignment, hidden-prerequisite, problem, citation, and visual audits.
- Cold-read the first experience as a newcomer and the final course without its citations. It should still feel like a coherent teacher-led journey.

## Citation artifact and JSON protocol

Keep the aris.study course JSON unchanged. Store citations and grounding evidence in `<course-id>.source-map.json` or, only when the deliverable cannot include a sidecar, in a final audit note.

Populate the source map after Pass A. Map from each designed knowledge point to its supporting source anchor; do not inventory the corpus first and map source atoms forward. Every final node and knowledge point must have at least one verified entry from the user-provided evidence corpus. Use the existing `direct`, `synthesis`, and `inferred` source roles, but an inferred prerequisite still needs a supporting provided-material citation if it remains a taught node.

Do not add per-node citations, blueprint fields, or audit metadata to course JSON. The Go loader rejects unknown course fields.

## Revision mode

For an existing course, preserve a baseline and first recover its implicit teaching brief: learner promise, destination, throughline, targets, and dependency witnesses. Treat that as the provisional frozen blueprint. Diagnose whether source-shaped wording or ordering serves the learner; redesign only the necessary coherent portion, then run the same grounding pass against every changed knowledge point and claim.

Preserve IDs only when semantic capability is unchanged. Run the diff audit for every revision and document learner-state treatment for removals, moves, splits, merges, or repurposed IDs.

## Validate

Run:

```sh
python3 skills/agent-first-course-graph-builder/scripts/audit_course_graph.py path/to/course.json \
  --min-problems 6 \
  --min-review-problems 2 \
  --source-map path/to/course.source-map.json \
  --strict
go run ./cmd/aris.study validate-course --file path/to/course.json
go run ./cmd/aris.study validate-catalog --courses course-graphs
```

For revisions also run:

```sh
python3 skills/agent-first-course-graph-builder/scripts/audit_course_diff.py \
  baseline.json candidate.json \
  --baseline-source-map baseline.source-map.json \
  --candidate-source-map candidate.source-map.json
```

Resolve every linter warning for a new or materially rebuilt course. Validate generated media in the learner frontend at desktop and narrow widths.

Report the learner promise, frozen teaching spine, evidence corpus, grounding-driven revisions, uncited nodes removed or blocked, assumed knowledge, prerequisite and encompassing decisions, acquisition/review coverage, representation decisions, validation results, and any remaining uncertainty. Do not call a graph complete while any final knowledge point lacks a verified citation from the provided materials.
