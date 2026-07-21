# Course Revision Workflow

Use this reference when extending or editing an existing aris.study course. Continue to apply the schema and quality rubric; this document adds change-management rules.

## Contents

- [Revision contract](#revision-contract)
- [Choose a revision mode](#choose-a-revision-mode)
- [Protect learner-state semantics](#protect-learner-state-semantics)
- [Extend a partial course](#extend-a-partial-course)
- [Repair content from feedback](#repair-content-from-feedback)
- [Refactor structure and dependencies](#refactor-structure-and-dependencies)
- [Maintain multimedia](#maintain-multimedia)
- [Validate and report the revision](#validate-and-report-the-revision)

## Revision contract

Before editing, preserve a baseline copy or identify the baseline in version control. Load the existing course, companion source map, associated media, and relevant user feedback. Recover the course's implicit teaching brief before reopening the instructional body of the source material: learner promise, terminal performance, motivating throughline, node targets, and dependency witnesses. Treat this as the provisional frozen blueprint, then load the evidence corpus for grounding. State:

- the requested outcome and what is explicitly out of scope;
- whether the intended teaching scope or declared evidence corpus expands;
- which learner population and modalities remain in force;
- which existing IDs, learner records, or published links may be affected;
- whether the change is corrective, additive, structural, or intentionally breaking.

Prefer the smallest coherent revision that fixes the issue. Do not interpret “smallest” as changing one string when alignment requires updating exposition, examples, problems, rubrics, edges, source-map entries, or media together.

Run the baseline through the current linter before editing. Record pre-existing diagnostics separately; do not silently attribute or repair unrelated problems unless the user expands scope.

## Choose a revision mode

Use one or combine several:

1. **Extend scope:** Add learner capabilities and supporting evidence to a partial course.
2. **Feedback repair:** Correct an unclear, unfair, inaccurate, inaccessible, or weak page.
3. **Structural refactor:** Split, merge, move, rename, or remove nodes, knowledge points, problems, or edges.
4. **Media maintenance:** Add, replace, retarget, or remove image, video, audio, or interactive assets.
5. **Audit-only:** Compare a candidate with its baseline and report impact without editing.

For any edit, inspect the containing knowledge point, its lesson node, direct prerequisite and postrequisite neighbors, `key_prerequisites`, encompassing edges, and every inter-course edge touching the node. Local text can have nonlocal scheduling or assessment effects across course files.

Also inspect the knowledge point's acquisition/review partition. Changing `reserved_for_review` changes when a problem can be served. Preserve the problem ID only when its assessed meaning remains stable, and do not move a case out of the reserve merely to increase initial-practice count.

If the baseline predates explicit partitions, migrate it before other edits:

```sh
python3 skills/agent-first-course-graph-builder/scripts/migrate_problem_partitions.py baseline.json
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

1. Confirm the baseline's learner promise, teaching scope, frozen spine, and evidence corpus.
2. Define the expanded learner destination and exclusions before reading the new instructional material.
3. Draft and freeze candidate targets, `why_now` rationales, representative tasks, errors, prerequisite witnesses, and throughline changes from learner needs.
4. Inspect the new provided materials and build a course-to-source evidence matrix for those candidates. Revise or remove every unsupported target; do not add a node merely because citation search exposed a source topic.
5. Reuse an existing knowledge point when the new evidence instantiates the same capability, prerequisites, failure signature, and remediation. Otherwise add a knowledge point or node that passed the blueprint tests.
6. Connect new nodes by dependency witnesses, not source order. Recheck roots, frontier reachability, `key_prerequisites`, and encompassing evidence.
7. Update source-map scope and entries without deleting valid prior grounding. Preserve stable anchors when possible and manually recheck entailment.
8. Re-audit the whole graph for motivation, source-shaped sequencing or voice, repeated examples, prompt templates, hidden prerequisites, and title/scope overclaiming.

For large additions, freeze one shared blueprint before parallel citation search. Partition grounding by stable knowledge-point ID, then reconcile results centrally. Never generate independent source-derived subgraphs and concatenate them.

## Repair content from feedback

Record the feedback verbatim and identify its page context: course, node, knowledge point, problem/example, page kind, and screen index when available. Classify it as one or more of:

- factual or source-grounding error;
- ambiguity or grading unfairness;
- exposition/example alignment failure;
- weak or answer-revealing assessment;
- hidden prerequisite or sequencing error;
- media accuracy, accessibility, or rendering problem;
- preference or feature request rather than a content defect.

Reproduce the learner's reading before editing. For ambiguity, cold-solve the prompt without its rubric and enumerate defensible interpretations. If the reported answer satisfies the actual wording and target capability, broaden the rubric/evaluator calibration or rewrite the prompt; never retrofit an unstated intention.

Also reproduce the actual delivery surface. Placement, review, search, and notification entry points may show a problem without its lesson title or exposition. Hide all surrounding course context and confirm the prompt still supplies its setup, referents, requested action, and requested output. Repair the containing prompt family when the defect came from relying on page order or title context.

Trace the issue to its cause rather than editing only the reported sentence. Check sibling examples/problems for the same template or misconception. User feedback is evidence of a usability failure, not automatically evidence for a new domain claim; verify factual changes against the declared source.

In the revision report, connect each accepted feedback item to the exact changed entities and explain rejected or deferred items.

## Refactor structure and dependencies

- **Rename:** Change the title while preserving the ID when semantic identity is unchanged.
- **Split:** Apply the independent-failure, prerequisite-divergence, task-divergence, and remediation-divergence tests. Rewire every edge and `key_prerequisites` reference, redistribute examples/problems, and add migration treatment.
- **Merge:** Require identical gating and a coherent mastery signal. Reconcile duplicate exposition, examples, problems, source-map entries, and incoming/outgoing edges.
- **Move:** Re-prove entry prerequisites and lesson coherence. A moved knowledge point can change when it unlocks even if its text is unchanged.
- **Remove:** Identify grounding entries, downstream dependencies, encompassing credit, learner state, reports, and media references. Remove an entity only after its learner obligations are reassigned or intentionally retired.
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
python3 skills/agent-first-course-graph-builder/scripts/audit_course_graph.py candidate.json \
  --min-problems 6 \
  --min-review-problems 2 \
  --source-map candidate.source-map.json
go run ./cmd/aris.study validate-course --file candidate.json
go run ./cmd/aris.study validate-catalog --courses course-graphs
python3 skills/agent-first-course-graph-builder/scripts/audit_course_diff.py \
  baseline.json candidate.json \
  --baseline-source-map baseline.source-map.json \
  --candidate-source-map candidate.source-map.json
```

Use `--json` on the diff tool for a machine-readable impact report. It returns nonzero for course-ID changes, invalid media references, and unresolved state-sensitive removals or moves; use `--allow-breaking` only after documenting the migration/reset decision.

Report:

- requested change and accepted/deferred feedback;
- old and new learner promise, teaching scope, and evidence corpus;
- entities and media added, removed, moved, or materially changed;
- edge/frontier/review-credit changes;
- cross-course component, external frontier, and external review-credit changes;
- stable IDs preserved and migration-sensitive IDs affected;
- grounding-driven blueprint changes and source-map citation changes;
- visual/structured representation decisions and media verification;
- acquisition-bank and reserved-review-bank changes;
- validation results and remaining warnings;
- any learner-state migration or intentional reset still required.
