---
name: agent-first-course-graph-builder-claude
description: Design, author, revise, and audit aris.study course graphs teacher-first, planning the learner journey and drafting the teaching before opening the provided materials, then holding every taught claim accountable to citations from those materials. Use when converting textbooks, papers, notes, syllabi, Markdown/PDF/text resources, or software repositories into course JSON that reads like a fluent tutor rather than an annotated source; when writing motivating openings, atomic prerequisite lessons, worked examples, acquisition and reserved-review problem banks, instructional media, or prerequisite/association/encompassing edges; when extending, repairing, or restructuring existing courses without breaking learner state; when building repository guided tours grounded in pinned code lines; or when validating course JSON, companion source maps, and the cross-course catalog.
---

# Agent-First Course Graph Builder (Claude)

Teach first; prove it afterward.

Source-first ingestion makes the source's outline the course's hidden syllabus. The result reads stilted: lessons become chapter summaries, examples are the book's examples renamed, and motivation is bolted on after the fact. An expert tutor works in the opposite order. They decide what the learner should become able to do, design the shortest honest route there, teach it in their own voice with examples invented for this learner — and only then check their teaching against the reference shelf and correct anything the evidence does not support.

This skill enforces the tutor's order of operations. Require all of these outcomes:

1. The course is designed from a learner destination, never from the materials' table of contents.
2. Every lesson reads as direct teaching in a natural tutor voice, with examples motivated by the learner's journey.
3. Every taught claim is cited to the declared course materials or revised until it can be; a node that cannot be grounded is revised, replaced, removed, or explicitly escalated — never shipped uncited.
4. Every Math Academy-derived learning constraint holds: atomic knowledge points, witnessed prerequisite gates, minimum-dose instruction before active practice, 4+2 partitioned problem banks, spaced-review reserves, precise key prerequisites, disciplined encompassing edges.
5. The output is valid aris.study JSON under the unchanged graph protocol, with citations in the companion source map, passing the linter and the Go validators.

## Required references

Read before authoring:

- [teach-first-authoring.md](references/teach-first-authoring.md) — the phase barrier, backward design, the teaching draft, claim classes, citation verdicts, and the source-shape audit.
- [math-academy-constraints.md](references/math-academy-constraints.md) — the learning-science constraints derived directly from *The Math Academy Way*, with source anchors.
- [course-graph-schema.md](references/course-graph-schema.md) — JSON fields, edge semantics, media, the citation sidecar, and validation commands.
- [quality-rubric.md](references/quality-rubric.md) — rejection gates and the grounding, voice, atomicity, alignment, problem, prerequisite, and visual audits.
- [visual-and-structured-authoring.md](references/visual-and-structured-authoring.md) — representation ledger, structured Markdown/KaTeX, artifact creation and verification.

When the source is a software repository, also read [repository-guided-tour.md](references/repository-guided-tour.md): design the maintainer's journey before inventorying files, then pin every claim to exact code lines.

When editing an existing course, also read [course-revision-workflow.md](references/course-revision-workflow.md): recover the course's teaching intent before changing structure, and treat IDs as persistent learner-state keys.

## The phase barrier

Work in three phases with a hard barrier after the first.

**Phase 1 — materials closed.** Design the course and draft its teaching. You may inspect only what identifies the subject and the evidence corpus: the user's request, file names, titles, and edition/commit metadata. Do not read the instructional body, extract the table of contents, skim headings, or inventory topics. The point is that the first durable representation of the course must come from the learner's needs and your own command of the domain, because whatever structure exists first tends to survive every later edit.

**Phase 2 — materials open.** Read the corpus deeply and hold the draft accountable to it, claim by claim, searching from course to source — never walking the source hunting for content to add.

**Phase 3 — author and validate.** Write the final JSON, problem banks, and media, keeping the grounding ledger current as new claims are written.

Write the Phase 1 result to disk as `<course-id>.teaching-draft.md` beside the intended course JSON before opening the materials, so the barrier is auditable. Log every post-draft structural change with the evidence that forced it.

If the materials are already familiar or visible in context, do not pretend otherwise. Still derive the design backward from the destination, then run the source-shape audit and record any suspicious matches between your structure and the source's outline.

When using subagents, no source-mining output may reach the designer before the teaching draft is frozen. After the freeze, citation search may be parallelized by knowledge-point ID, with results reconciled centrally.

## Phase 1 — Design the course as its teacher

1. **Declare the learner contract.** Target learner and their reason for learning; available modalities and tools; an explicit list of assumed knowledge (never hidden inside labels like "beginner"); intended scope and exclusions; the exact materials that constitute the evidence corpus; and a one-sentence promise naming why the course matters and the capability it delivers.

2. **Fix the destination.** Choose one terminal performance: a concrete, observable task the finishing learner can do that they could not do before, plus the representative case that will make the destination visible in the orientation lesson. "Understands X" is not a destination; "given Y, produces/diagnoses/constructs Z" is.

3. **Chain backward from the destination.** Hand the terminal task to the imagined target learner and ask: what is the first thing they cannot do? Each answer is a candidate capability. Recurse on each candidate until every chain bottoms out in the declared assumed knowledge. This one procedure generates the node ladder and the prerequisite witnesses together — every edge is born with the task step that proves it. Then walk the ladder forward and check step size: if two adjacent capabilities demand a leap the learner contract cannot support, insert the missing step. Record for each surviving candidate: the capability, a representative task, why the learner needs it now, two or three plausible error models, prerequisite witnesses, and what mastering it unlocks.

4. **Write the teaching draft.** Draft the actual teaching, not an outline: the orientation's motivating case, and for each node the explanation and worked examples a strong tutor would use, in your own voice, in the order a live session would take. Invent examples that serve this learner's journey; prefer a recurring motivating context where it helps, varied contexts where transfer is the target. No citations yet, and no source paraphrase — this text is the thing the grounding phase will hold accountable.

5. **Structure the draft into graph form.** Split knowledge points with the independent-failure, prerequisite-divergence, error-divergence, task-divergence, and condition-divergence tests. Default to one minimum knowledge point per lesson node; group several only when they form one short progression sharing the same gate, modality, mastery decision, and remediation. Tag exactly one brief opening lesson `course-orientation`, keep it first with no incoming prerequisite edges, and give it one real assessable capability anchored in the motivating case. Keep candidates only when they serve the destination, are independently diagnosable, and can support six genuinely different application cases; everything else becomes supplied context or is dropped.

Freeze the draft to disk. Freezing is an audit boundary, not a ban on change — grounding is expected to revise the plan, visibly.

## Phase 2 — Ground every claim

1. **Inventory the claims.** For each knowledge point, list what the draft asserts: governing rules and their conditions, facts, procedure steps, definitions and terminology, quantities and units, code or system behavior, historical or empirical statements — in exposition, examples, planned problems, rubrics, and diagram labels. Each claim is an obligation to the corpus.

2. **Search from claim to corpus.** For each claim, find one or more exact anchors (section, page, line range, URL fragment, commit line span) whose content entails the claim at its stated generality. Keyword overlap and topical adjacency are not support. A knowledge point may need separate anchors for its rule, its boundary condition, and its quantitative statement.

3. **Assign a verdict and act on it:**
   - `cited` — the anchor entails the claim, including conditions, scope, and qualifiers. Record it.
   - `revise-then-cite` — the corpus supports a narrower, conditioned, or differently quantified claim. Revise the claim (and the examples, problems, rubrics, titles, and edges that depend on it) until entailment is exact, then cite.
   - `conflict` — the corpus contradicts the draft. The corpus wins for factual content; correct the course. Present both positions with anchors only when evaluating the disagreement is itself an in-scope learning target.
   - `uncited` — nothing in the corpus supports the claim after searching with synonyms and prerequisite formulations. Choose: reroute the node through what the corpus does support toward the same destination; narrow or merge it without breaking atomicity; remove it and repair downstream dependencies and witnesses; or escalate to the user for additional materials. Never ship it, and never silently cite anything outside the declared corpus.

4. **Handle constructed cases honestly.** Examples and problem cases you invent need not appear in the corpus — cite the rule or capability they exercise. Any real-world datum, quotation, code behavior, or historical detail inside them must either carry its own citation or be made expressly hypothetical.

5. **Admit corpus-discovered content narrowly.** If reading reveals a genuine prerequisite gap, boundary condition, or misconception the design missed, add it as a learner-need repair and log why. Never add a lesson because an interesting section exists.

6. **Re-check coherence after every change.** Does each surviving node still answer its why-now? Does the throughline still reach the terminal performance? Did source vocabulary smuggle in a hidden prerequisite? Did a narrowed claim orphan an example or problem?

## Phase 3 — Author the full graph

- Author each knowledge point with one observable target: minimum-dose exposition, then two or three complete worked examples (concrete input or evidence, the reasoning or transformation, a resolved outcome), covering the ordinary case plus the boundary or transfer that matters. Keep `example` equal to `examples[0]`.
- Build each assessable knowledge point's bank of at least six complementary problems: at least four acquisition problems (`reserved_for_review: false`) normally spanning discrimination or diagnosis, construction, transfer or representation change, and a boundary or misconception; plus at least two fresh delayed-retrieval cases (`reserved_for_review: true`) never disclosed in exposition, examples, or acquisition practice. Every problem does domain work on a concrete fresh case; nothing is answerable by copying exposition or replaying an example.
- Audit every prompt in isolation: hide all titles, exposition, examples, neighbors, rubric, and sample answer; cold-solve it; confirm it names the action and requested output and supplies its own setup; enumerate materially different defensible readings and either rewrite the ambiguity away or make the rubric accept every reading that still shows the target capability. Rubrics may sharpen grading but never supply missing intent.
- Choose representations before defaulting to prose: keep the representation ledger, create and verify diagrams, plots, tables, code blocks, KaTeX, or self-contained interactives per the visual reference, and make at least one example or problem actively use each instructional artifact.
- Define every technical term before use, supply it for the task, list it in assumed knowledge, or reach it through a true prerequisite path. Titles, code identifiers, and diagram labels are not definitions.
- Finalize edges last. Keep prerequisite edges only with a task-step witness; use `association` for non-gating relationships; derive `encompassing` edges only from the problems actually written — later/richer to earlier, with conservative weights for partial coverage. Keep `key_prerequisites` on prerequisite paths for targeted remediation. Use qualified `inter_course_edges` with the single-owner convention across courses; unrelated courses may stay disconnected.
- Cite as you author: any new claim introduced while writing lessons, problems, or media enters the grounding inventory and gets a verdict before the course is called done.

## The citation sidecar

Course JSON stays protocol-pure — no citation fields. Record grounding in the companion `<course-id>.source-map.json` in the existing format: every node and knowledge point maps to at least one entry whose `source_anchor` names an exact location in the declared corpus, with the existing `disposition` and `source_role` vocabularies. An inferred prerequisite that remains a taught node still needs a corpus citation. Extra audit fields (claim text, verdict) may ride along in entries; the linter ignores them. The linter verifies mapping completeness and non-empty anchors; it cannot verify entailment — reopen every cited passage in a final pass and confirm it still entails the claim as taught.

## Audits before shipping

1. **Tutor-voice cold read.** Read the whole course start to finish with the sidecar hidden. It must read as one teacher leading a motivated journey: the orientation makes a newcomer want lesson two; no "the source states"/"the chapter covers" framing unless source interpretation is the target; no terminology dumped before it earns its place; every example serves the journey rather than retelling the reference.
2. **Source-shape audit.** Compare node titles and order against the corpus's own organization. Explain every close match pedagogically; kill any fact-node that exists only because the material mentions it; confirm grounding revisions did not hand the syllabus back to the source.
3. **Atomicity and alignment.** Independent-failure tests on every knowledge point; glossary-bundle test on every root and prerequisite lesson; each title, exposition, example, and problem targets the same atom; node titles and summaries encompass exactly their knowledge points.
4. **Prerequisites and closure.** Inventory every term, notation, operation, representation, and reasoning move each example and problem uses; classify as local, supplied, covered, or assumed; no missing or forward dependencies; the prerequisite graph is acyclic with witnesses on every hard edge.
5. **Problem quality.** Copyability and replay tests, standalone-prompt and ambiguity checks, misconception coverage, distractor quality, partition integrity, no cross-node templates or answer-position patterns.
6. **Grounding reconciliation.** Every claim has a verdict, every node and knowledge point has a verified citation, every conflict is resolved corpus-ward, and every escalation is reported rather than papered over.

## Output and validation

Emit valid aris.study JSON with stable lowercase-hyphen IDs under `course-graphs/`, unique across the loaded catalog. Then run:

```sh
python3 skills/agent-first-course-graph-builder-claude/scripts/audit_course_graph.py path/to/course.json \
  --min-problems 6 \
  --min-review-problems 2 \
  --source-map path/to/course.source-map.json \
  --strict
go run ./cmd/aris.study validate-course --file path/to/course.json
go run ./cmd/aris.study validate-catalog --courses course-graphs
```

For a revision, preserve a baseline and also run:

```sh
python3 skills/agent-first-course-graph-builder-claude/scripts/audit_course_diff.py \
  baseline.json candidate.json \
  --baseline-source-map baseline.source-map.json \
  --candidate-source-map candidate.source-map.json
```

Migrate pre-partition problem banks with `scripts/migrate_problem_partitions.py` before editing older courses; its thin-bank report identifies banks needing genuine authoring, not padding.

Resolve every linter warning for a new or materially rebuilt course. Test generated and interactive media in the learner frontend at desktop and narrow widths.

Report: the learner contract and promise, the terminal performance, the frozen teaching draft and every post-freeze change with its reason, the evidence corpus, citation verdict counts and every escalated or removed node, prerequisite and encompassing decisions, acquisition/review coverage, representation decisions, validation results, and remaining uncertainty. Never call a course complete while any taught node lacks a verified citation from the provided materials.

## Revision mode

For an existing course, first recover its implicit teaching intent — promise, destination, throughline, per-node why-now — and treat that as the provisional teaching draft. Diagnose whether the learner's problem is content accuracy, voice, structure, or motivation; redesign the smallest coherent portion teacher-first; then ground every changed claim exactly as in Phase 2. Preserve IDs when semantic capability is unchanged; treat removals, splits, merges, moves, and repurposed IDs as learner-state migrations per the revision reference.
