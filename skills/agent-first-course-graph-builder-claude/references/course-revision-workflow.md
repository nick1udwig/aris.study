# Course Revision Workflow

Use this reference when extending or editing an existing aris.study course. Continue to apply the schema and quality rubric; this document adds change-management rules and the teach-first framing for revisions.

## Contents

- [Revision contract](#revision-contract)
- [Recover the teaching intent](#recover-the-teaching-intent)
- [Choose a revision mode](#choose-a-revision-mode)
- [Protect learner-state semantics](#protect-learner-state-semantics)
- [Extend a partial course](#extend-a-partial-course)
- [Repair content from feedback](#repair-content-from-feedback)
- [Refactor structure and dependencies](#refactor-structure-and-dependencies)
- [Maintain multimedia](#maintain-multimedia)
- [Validate and report the revision](#validate-and-report-the-revision)

## Revision contract

Before editing, preserve a baseline copy or identify the baseline in version control. Load the existing course, companion source map, teaching draft if one exists, declared evidence corpus, associated media, and relevant user feedback. State:

- the requested outcome and what is explicitly out of scope;
- whether the declared evidence corpus or teaching scope expands;
- which learner population and modalities remain in force;
- which existing IDs, learner records, or published links may be affected;
- whether the change is corrective, additive, structural, or intentionally breaking.

Prefer the smallest coherent revision that fixes the issue. Do not interpret "smallest" as changing one string when alignment requires updating exposition, examples, problems, rubrics, edges, sidecar entries, or media together.

Run the baseline through the current linter before editing. Record pre-existing diagnostics separately; do not silently attribute or repair unrelated problems unless the user expands scope.

## Recover the teaching intent

A revision is still teacher-first. Before changing structure or prose, reconstruct the course's implicit teaching brief — its promise, terminal performance, throughline, and each affected node's why-now and dependency witnesses — from the course, its sidecar, and its teaching draft when present. Treat that reconstruction as the provisional frozen draft.

Then diagnose which failure the revision addresses:

- **Grounding failure:** a claim is wrong, overstated, or uncited. Fix via the citation-verdict loop; propagate revisions to dependents.
- **Voice or motivation failure:** the content is defensible but reads source-shaped or unmotivated. Redraft the affected teaching in tutor voice from the recovered intent, then re-ground any claim whose wording changed.
- **Structural failure:** atomicity, gating, or scheduling is wrong. Refactor per the rules below.
- **Coverage failure:** the learner needs something the course lacks. Design the addition backward from the destination, draft its teaching before mining the corpus for it, then ground it.

Every changed claim goes through Phase 2 grounding exactly as in a new course; every structural change lands in the change log with its reason. Do not let a fix quietly resequence surrounding nodes into source order.

## Choose a revision mode

Use one or combine several:

1. **Extend scope:** Add newly needed capabilities (and, under a source-complete contract, newly covered corpus sections) to a partial course.
2. **Feedback repair:** Correct an unclear, unfair, inaccurate, inaccessible, or weak page.
3. **Structural refactor:** Split, merge, move, rename, or remove nodes, knowledge points, problems, or edges.
4. **Media maintenance:** Add, replace, retarget, or remove image, video, audio, or interactive assets.
5. **Audit-only:** Compare a candidate with its baseline and report impact without editing.

For any edit, inspect the containing knowledge point, its lesson node, direct prerequisite and postrequisite neighbors, `key_prerequisites`, encompassing edges, and every inter-course edge touching the node. Local text can have nonlocal scheduling or assessment effects across course files.

Also inspect the knowledge point's acquisition/review partition. Changing `reserved_for_review` changes when a problem can be served. Preserve the problem ID only when its assessed meaning remains stable, and do not move a case out of the reserve merely to increase initial-practice count.

If the baseline predates explicit partitions, migrate it before other edits:

```sh
python3 skills/agent-first-course-graph-builder-claude/scripts/migrate_problem_partitions.py baseline.json
```

Review the reported thin banks rather than padding them. The runtime and linter reject missing flags and one-sided partitions; there is no compatibility fallback.

## Protect learner-state semantics

IDs are persistent semantic keys, not cosmetic slugs.

Node IDs must currently remain unique across the loaded catalog because mastery and review projections use bare node IDs. Before adding or renaming a node, scan every canonical course. Treat a collision repair as migration-sensitive for any published node; do not silently qualify an existing ID merely to satisfy catalog validation.

| Identifier | Existing state or references at risk |
| --- | --- |
| Course ID | Catalog identity, every course event and queue |
| Node ID | Mastery, review schedules, queue items, work position, events, edges |
| Knowledge-point ID | Problem attempts, failure/remediation context, work progress |
| Problem ID | Completed-problem state, attempts, reports, evaluation history |
| Media asset ID | Page references, posters, fallbacks, cached media URLs |

Preserve an ID when correcting wording, changing a title, adding aligned examples, or otherwise retaining the same semantic capability. Do not reuse an ID for a materially different capability merely to avoid migration work.

Treat removals, semantic repurposing, node splits/merges, and moving a knowledge point to a differently gated lesson as migration-sensitive. Before publishing such a change, create a migration ledger with:

- old entity type and ID;
- replacement ID or explicit retirement;
- reason and semantic relationship;
- effect on mastery, reviews, queued work, and attempt history;
- migration or reset policy;
- verification evidence.

When splitting, retain the old ID only for a direct successor whose mastery meaning remains valid for learners who mastered the old entity. Otherwise use new IDs and surface the migration requirement. When merging, never transfer several mastery signals into one without an explicit rule.

## Extend a partial course

1. Confirm the baseline's declared teaching scope and evidence corpus, and locate the sidecar and teaching draft.
2. Design the extension backward from the (possibly updated) destination: which new capabilities does the learner need, and where do their chains join the existing ladder? Draft their teaching before opening the corpus for them.
3. Ground the new claims against the corpus (expanded corpus boundaries must be declared first). Reuse an existing knowledge point when the new need instantiates the same capability, prerequisites, failure signature, and remediation; otherwise add a knowledge point or node.
4. Connect new nodes by dependency witnesses, not source order. Recheck roots, frontier reachability, `key_prerequisites`, and encompassing evidence.
5. Update sidecar scope and entries without deleting or duplicating prior coverage. Preserve stable anchors when possible.
6. Re-audit the whole graph for repeated examples, prompt templates, hidden prerequisites, title/scope overclaiming, and source-shape drift at the seam between old and new content.

For large additions, extend one shared teaching draft and sidecar. Never independently generate a second subgraph and concatenate it without reconciliation.

## Repair content from feedback

Record the feedback verbatim and identify its page context: course, node, knowledge point, problem/example, page kind, and screen index when available. Classify it as one or more of:

- factual or grounding error;
- ambiguity or grading unfairness;
- exposition/example alignment failure;
- weak or answer-revealing assessment;
- hidden prerequisite or sequencing error;
- motivation or voice failure (the learner disengaged, not erred);
- media accuracy, accessibility, or rendering problem;
- preference or feature request rather than a content defect.

Reproduce the learner's reading before editing. For ambiguity, cold-solve the prompt without its rubric and enumerate defensible interpretations. If the reported answer satisfies the actual wording and target capability, broaden the rubric/evaluator calibration or rewrite the prompt; never retrofit an unstated intention.

Also reproduce the actual delivery surface. Placement, review, search, and notification entry points may show a problem without its lesson title or exposition. Hide all surrounding course context and confirm the prompt still supplies its setup, referents, requested action, and requested output. Repair the containing prompt family when the defect came from relying on page order or title context.

Trace the issue to its cause rather than editing only the reported sentence. Check sibling examples/problems for the same template or misconception. Widespread struggle at one point is content-remediation evidence: improve the scaffold, add an intermediate knowledge point, or split the topic — never lower the rubric. User feedback is evidence of a usability failure, not automatically evidence for a new domain claim; verify factual changes against the declared corpus through the citation-verdict loop.

In the revision report, connect each accepted feedback item to the exact changed entities and explain rejected or deferred items.

## Refactor structure and dependencies

- **Rename:** Change the title while preserving the ID when semantic identity is unchanged.
- **Split:** Apply the independent-failure, prerequisite-divergence, task-divergence, and remediation-divergence tests. Rewire every edge and `key_prerequisites` reference, redistribute examples/problems, and add migration treatment.
- **Merge:** Require identical gating and a coherent mastery signal. Reconcile duplicate exposition, examples, problems, sidecar entries, and incoming/outgoing edges.
- **Move:** Re-prove entry prerequisites and lesson coherence. A moved knowledge point can change when it unlocks even if its text is unchanged.
- **Remove:** Identify grounding disposition, downstream dependencies, encompassing credit, learner state, reports, and media references. Remove an entity only after its obligations are reassigned or explicitly excluded with reason.
- **Change an edge:** State the old and new scheduling behavior. Added prerequisites can relock content; removed prerequisites can expose content earlier; encompassing changes alter review credit.
- **Change an inter-course edge:** Inspect and validate both endpoint courses. Preserve the single-owner convention, update both courses' frontier/review impact in the revision report, and check the catalog-wide prerequisite DAG rather than validating each file in isolation.

Do not leave compatibility aliases in arbitrary metadata: the runtime does not interpret them. A migration ledger is documentation until corresponding state-migration behavior exists.

## Maintain multimedia

Treat media declarations, files, references, alternatives, and instructional text as one change set.

### Add

- Store the file beside the graph under a stable relative path.
- Declare a stable media ID, kind, MIME type when useful, alt text/caption, transcript for instructional audio/video, and static fallback for interactive evidence.
- Attach it only to pages that use it. Rewrite the prompt when the learner must inspect the artifact so the required action is explicit.
- Record provenance, generation method, license, and relevant parameters in `metadata` when known.
- Verify all labels, values, timing, units, and answer implications against the lesson and rubric.
- Update the representation ledger so every taught concept has either a useful visual artifact or a recorded reason for preferring structured text.

### Replace or modify

Preserve the asset ID when the instructional role and meaning remain the same. Use a new ID when meaning changes, when old reports must remain interpretable, or when both versions coexist. Recheck every referencing page, caption, alt text, transcript, poster, fallback, and rubric.

### Remove

Remove or retarget page/poster/fallback references first, then remove the declaration, then the file. Confirm the candidate has no dangling references and no newly orphaned assets. If media supplied evidence required by a problem, replace that evidence or rewrite/remove the problem.

Never encode the correct response visibly in assessment media unless recognizing that feature is itself the task. Keep interactive assets self-contained and provide a usable static alternative when the evidence permits it.

## Validate and report the revision

Run the graph linter and application loader on the candidate, then compare it with the baseline:

```sh
python3 skills/agent-first-course-graph-builder-claude/scripts/audit_course_graph.py candidate.json \
  --min-problems 6 \
  --min-review-problems 2 \
  --source-map candidate.source-map.json
go run ./cmd/aris.study validate-course --file candidate.json
go run ./cmd/aris.study validate-catalog --courses course-graphs
python3 skills/agent-first-course-graph-builder-claude/scripts/audit_course_diff.py \
  baseline.json candidate.json \
  --baseline-source-map baseline.source-map.json \
  --candidate-source-map candidate.source-map.json
```

Use `--json` on the diff tool for a machine-readable impact report. It returns nonzero for course-ID changes, invalid media references, and unresolved state-sensitive removals or moves; use `--allow-breaking` only after documenting the migration/reset decision.

Report:

- requested change and accepted/deferred feedback;
- the recovered teaching intent and any change to promise, destination, or throughline;
- old and new declared teaching scope and evidence corpus;
- entities and media added, removed, moved, or materially changed, with grounding verdicts for every changed claim;
- edge/frontier/review-credit changes;
- cross-course component, external frontier, and external review-credit changes;
- stable IDs preserved and migration-sensitive IDs affected;
- sidecar coverage changes;
- visual/structured representation decisions and media verification;
- acquisition-bank and reserved-review-bank changes;
- validation results and remaining warnings;
- any learner-state migration or intentional reset still required.
