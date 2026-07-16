# Agent-First Authoring and Grounding

Use this reference to keep course design learner-led while making every final lesson accountable to the provided materials.

## Contents

- [Keep a phase barrier](#keep-a-phase-barrier)
- [Record the teaching brief](#record-the-teaching-brief)
- [Build and freeze the blueprint](#build-and-freeze-the-blueprint)
- [Search from course to source](#search-from-course-to-source)
- [Judge citation support](#judge-citation-support)
- [Revise without losing the course](#revise-without-losing-the-course)
- [Use the existing source map](#use-the-existing-source-map)
- [Handle source-complete requests](#handle-source-complete-requests)
- [Audit for source-shaped teaching](#audit-for-source-shaped-teaching)

## Keep a phase barrier

The central failure mode is not merely copying source order. It is allowing the source to determine the first durable representation of the course. Once headings and source atoms become the initial ledger, later pedagogical edits tend to preserve that latent syllabus.

Use this order for a new course:

1. Read the user's learning goal, learner context, requested scope, and material inventory.
2. Inspect only bibliographic metadata needed to identify the subject and corpus.
3. Produce the teaching brief and blueprint from learner needs and domain knowledge.
4. Freeze the blueprint with stable candidate IDs.
5. Read and search the instructional body of the materials.
6. Ground, revise, and author the course.

Do not ask one agent to design while another mines the sources. That leaks source structure across the phase boundary. After freezing, citation search may run in parallel by knowledge-point ID. Give each searcher the target claim and source corpus, not a request to inventory everything interesting in the material.

When the source is already known or visible, create an explicit counterfactual design: “What journey would I choose for this learner if I had to teach the destination from my own understanding?” Compare the result with the source outline and record any suspicious matches caused by prior exposure.

## Record the teaching brief

Use a compact authoring record such as:

```yaml
learner:
  target: A data analyst who can write SQL but has not administered PostgreSQL
  motivation: Diagnose slow queries without random configuration changes
  modalities: [text, SQL, query plans, diagrams]
  assumed_knowledge: [basic SQL queries, tables, indexes as a user]
course:
  promise: Trace a slow query from symptom to evidence-backed repair.
  terminal_performance: Given a query, plan, and small workload trace, diagnose the bottleneck and propose a safe next experiment.
  representative_case: A report query became ten times slower after the table grew.
  throughline: Follow the evidence trail from symptom to plan to controlled repair.
  exclusions: [cluster operations, kernel tuning, vendor benchmarks]
evidence_corpus:
  - PostgreSQL tutorial sections supplied by the user
```

The brief is not a summary of the source. It is a promise about a change in learner capability.

Prefer a destination that naturally generates motivating examples. “Understand chapter 4” is not a destination. “Use a query plan to distinguish missing-index work from stale-statistics work” is.

## Build and freeze the blueprint

Record each candidate before source inspection:

```yaml
- id: read-the-plan-as-evidence
  why_now: The learner needs to stop guessing which stage is expensive.
  target: Identify the dominant cost and the evidence that makes it dominant in a supplied query plan.
  representative_task: Compare two plan nodes and justify which one deserves investigation first.
  error_models:
    - choose the node with the largest row count regardless of time or loops
    - treat estimated cost as measured runtime
    - name a slow node without citing plan evidence
  prerequisites:
    - id: recognize-plan-tree-flow
      witness: Comparing nodes requires tracing which rows flow into which parent operation.
  unlocks: Form a bottleneck hypothesis that can be tested.
  examples:
    ordinary: One scan dominates measured time.
    boundary: A cheap inner node runs many times and dominates in aggregate.
    transfer: The same evidence rule applied to a different plan shape.
  representation: Annotated plan tree with time and loop totals.
  throughline_step: Turn the symptom into a localized hypothesis.
```

Before accepting an assessable candidate, apply these gates:

- Is it necessary or strongly useful for the promised destination?
- Can a learner succeed or fail on it independently?
- Does it have a recognizable failure signature and focused remediation?
- Can a concrete task demonstrate it?
- Can six genuinely different application cases assess it without padding?
- Is it a generative capability rather than an isolated source fact?

If the last two answers are no, supply the information incidentally, merge it under a broader generative rule when the atomicity tests allow, or omit it.

The opening `course-orientation` motivation node is intentionally different: judge it by whether one or two short paragraphs establish why the course matters, its useful destination, connections, and practical value without teaching a mastery target. It may omit examples and problems, so do not force it through the six-case gate or invent error models. Ground its material claims like all other learner-facing prose.

Sketch nodes at the capability level before writing full exposition. Write dependency witnesses before edges. A narrative transition such as “now that we know why this matters” is not proof of a prerequisite.

Freeze at least:

- the learner contract and promise;
- terminal performance and representative destination case;
- node and knowledge-point IDs, assessable targets, and `why_now` statements, plus the motivation node's orientation purpose;
- tentative prerequisite witnesses;
- the motivating throughline;
- example and problem intentions;
- representation intentions.

Freezing is an audit boundary, not a ban on improvement. Grounding is expected to revise the plan. Record why each evidence-driven change was necessary so source pressure remains visible.

## Search from course to source

For each frozen knowledge point, generate a search packet:

```yaml
knowledge_point_id: read-dominant-plan-cost
instructional_claim: A repeated inner operation can dominate total runtime even when each invocation is cheap.
scope_and_conditions: Applies when the plan reports per-loop time and loop count; compare aggregate work.
needed_evidence:
  - definition or explanation of loops/per-loop measurements
  - evidence that repeated execution changes aggregate interpretation
  - any documented caveat about timing fields
candidate_example_facts:
  - Plan node A: 2 ms, 1 loop
  - Plan node B: 0.2 ms, 30 loops
```

Search for that packet's obligations. Do not browse source headings for additional lessons. A useful passage that does not serve a blueprint obligation goes into an optional discovery note, not the course.

Map support at claim level. One citation per node is not automatically enough. A knowledge point may need separate anchors for its governing rule, boundary, quantitative statement, and real-world example.

## Judge citation support

Use four verdicts:

### Supported

The cited material entails the instructional claim, including its conditions, strength, scope, and qualifiers. Preserve the plan and record the anchor.

### Supported after revision

The material supports a narrower or differently qualified claim. Revise until entailment is exact. Examples:

- Change “always” to the documented condition.
- Limit a general rule to the population, version, domain, or representation in the source.
- Remove a causal explanation when the source establishes only association.
- Replace an exact number with the range or uncertainty the source reports.

### Conflict

The material contradicts the planned teaching. Correct the course. If analyzing the disagreement is itself worthwhile and within scope, present both positions with their respective anchors; otherwise do not preserve the agent's prior belief.

### Unsupported

No provided material entails the target. Search again using conceptual synonyms and prerequisite formulations. If support still fails, choose one:

1. replace the node with a supportable route to the same learner destination;
2. merge or narrow it without violating atomicity;
3. remove it and repair downstream dependencies;
4. ask the user to add a suitable material to the evidence corpus.

Do not cite an outside source silently. Only the corpus declared with the user counts. Do not use `source_role: inferred` to launder an uncited taught prerequisite.

### Citation laundering checks

Reject a citation when any test is true:

- It shares vocabulary with the claim but does not assert the relationship being taught.
- It supports the example but not the general rule inferred from it.
- It supports one conjunct in a multi-part target but not the others.
- It omits a condition or exception that changes the learner's decision.
- It is a source citation copied from another author without checking the supplied material itself.
- It points to a whole chapter when a stable, narrower anchor is available.
- The source is being cited for an agent-authored hypothetical datum as though the datum were observed fact.

## Revise without losing the course

After grounding revisions, rerun these checks:

- Does every surviving node still answer its recorded `why_now`?
- Does the throughline still reach the terminal performance?
- Did source vocabulary introduce hidden prerequisites?
- Did a narrowed claim change the example, problem, rubric, edge, or title?
- Did a source-derived addition earn its place through learner need and six useful cases?
- Did several nodes drift into the order of source headings?
- Does the learner-facing voice teach directly, or repeatedly talk about what the source says?

Grounding should make the course trustworthy without making it read like an annotated bibliography. Put most citations in the sidecar. Use learner-visible source links when inspecting evidence or navigating primary material is part of the learning action.

## Use the existing source map

Do not add citation fields to course JSON. Use the existing companion sidecar:

```json
{
  "course_id": "query-performance",
  "scope": [
    "Learner-first course on evidence-based query diagnosis, grounded in the user-provided PostgreSQL tutorial sections"
  ],
  "target_learner": "A data analyst who can write SQL but has not administered PostgreSQL",
  "available_modalities": ["text", "SQL", "query plans", "diagrams"],
  "tools_required": ["PostgreSQL client"],
  "assumed_knowledge": ["basic SQL queries"],
  "entries": [
    {
      "source_anchor": "Provided tutorial, EXPLAIN ANALYZE section, paragraphs 4-6",
      "source_atom": "The reported node timing is per execution loop, so total contribution must account for the number of loops.",
      "learner_action": "Compare aggregate work across two plan nodes and justify the first bottleneck hypothesis.",
      "disposition": "teach",
      "source_role": "direct",
      "node_id": "read-the-plan-as-evidence",
      "knowledge_point_id": "read-dominant-plan-cost"
    }
  ]
}
```

Interpret `scope` as the intended teaching scope plus the bounded evidence corpus. It does not imply that every instruction-bearing sentence in the corpus becomes course content.

Every final node and knowledge point needs at least one `teach` or cited `inferred-prerequisite` entry. Include additional entries when separate material claims need separate anchors. Preserve exact page, section, timestamp, URL fragment, commit line range, or other stable locator.

The linter verifies mappings and nonempty anchors; it cannot verify entailment or anchor resolution. Perform those checks manually by reopening every cited passage in the final pass.

## Handle source-complete requests

Only use this variant when the user explicitly wants comprehensive treatment of a declared source.

1. Freeze and ground the learner-first spine normally.
2. Inventory the remaining in-scope source units afterward.
3. For each unit, decide whether it:
   - strengthens an existing capability or example;
   - fills a real prerequisite or boundary gap;
   - deserves a new independently useful, assessable target;
   - is assumed, incidental, duplicated, or intentionally excluded.
4. Integrate additions according to pedagogy, not source position.
5. Record `excluded-with-reason` entries when the completeness contract requires a disposition.

“Comprehensive” means no silent omissions, not one lesson per source atom. Several source units may support one generative capability, while one dense source paragraph may require several learner steps.

## Audit for source-shaped teaching

Run this audit after drafting:

1. Hide citations and source-map entries. Does the course still have a clear learner promise and natural arc?
2. Compare node titles and order with source headings. Explain every close match pedagogically.
3. Search learner-facing text for “the source,” “the author,” “the chapter,” “according to,” and similar attributional framing. Keep it only when source interpretation is the actual target.
4. Check whether examples are motivated by learner decisions or merely retell source examples.
5. Compare each example with its own exposition. Reject it when the exposition already resolves the same input, artifact, transformation, and outcome; moving the identical case into a story wrapper is still repetition.
6. Check whether the course contains fact nodes that exist only because the source mentioned them.
7. Check whether grounding edits broke the recurring context, progressive disclosure, or prerequisite witnesses.
8. Ask whether an expert tutor could teach the same course naturally without showing the bibliography on every page.

Fail the audit when citations are complete but the source has regained control of the syllabus, voice, or motivation.
