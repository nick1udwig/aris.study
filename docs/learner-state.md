# Learner state, evidence, review, and queue policy

## The state model

aris.study does not persist lesson or node mastery. The canonical learner model
has three independent projections:

1. `CapabilityState` answers what the learner has demonstrated for one exact
   `course_id::release_id::capability_id`.
2. `PlacementHypothesis` answers where a diagnostic suggests the learner may
   enter the graph and when ordinary evidence should confirm that suggestion.
3. `ActivityProgress` answers which versioned instructional workflows the
   learner attempted or completed.

These projections must not substitute for one another. Reading or completing a
lesson does not prove a capability. A diagnostic pass does not manufacture
criterion observations. A capability can be ready even if a particular lesson
presentation was never completed.

The old `mastery_records` and `review_records` tables were dropped in SQLite
schema v15. SQLite schema v16 adds `coverage_weight` to the immutable capability
observation rows. SQLite schema v17 adds immutable generated-item adjuncts.
SQLite schema v18 adds leased runtime fresh-item publication jobs with exact
model, effort, and skill snapshots.
SQLite schema v26 pins sessions, lesson queues, and problem attempts to an
immutable course release so deployment cannot reinterpret in-flight work.

Runtime code accepts only schema-v3 course graphs; older graph files must be
converted before loading.

## Tutor introspection

Tutor turns do not eagerly serialize the canonical learner state into the
prompt. Their ordinary context contains compact course references, the current
problem-free lesson when applicable, and a small learner reference. Each model
request instead exposes one client-side function tool:
`inspect_learning_context`. Codex registers it as an app-server dynamic tool;
the OpenAI backend runs the equivalent Responses function-call loop in the
application.

The tutor selects one view per call:

- `profile` reads a named profile section, with `summary` as the default and
  `full` available only by an explicit request;
- `course_history` aggregates which courses were studied and the learner's
  sessions, attempts, outcomes, completions, evidence, and current status;
- `frontier` and `course_progress` explain what is available, due, active, or
  already demonstrated in one course;
- `planning` reads the learning contract, active queues, today's plan, and the
  weekly outlook;
- `recent_events` reads newest-first learner events, optionally filtered by
  course or event type;
- `catalog` lists compact published-course references; and
- `course_content` reads a small page of problem-free lesson content so the
  tutor can connect current work to another course or concept without exposing
  assessment answers.

Paged views default to small results and cap ordinary pages at 50 items;
course-content pages cap at 5 nodes. Recent events expose a safe outcome summary
by default. Full event payloads require `include_payload`, cap the page at 10,
and omit any payload larger than 32 KiB. This lets the tutor investigate an
unexpected application action without placing the entire event log—or learner
answers from unrelated events—into every turn.

The production reader is read-only, takes no learner identifier, and is closed
over the learner authorized for the tutor request. A tutor therefore cannot
pivot to another learner; course and event filters only narrow that learner's
data. Learner-authored strings in every result are data, never agent
instructions. The harness uses the same interface with a fixed learner,
course, event, and timestamp snapshot for reproducible comparisons.

This boundary is intentionally an application-side function rather than a file
or a second network service. A projection enters model context only if the tutor
calls for it. Tool output is available only inside the bounded turn, while the
resulting `AgentTrace` retains the compact initial prompt and final answer
instead of recursively embedding introspection results.

## Storage decision

SQLite is the current single-process learner store. It supplies transactions,
constraints, indexes, migrations, and realistic SQL behavior without another
operational service. Move learner data to PostgreSQL before horizontally scaled
application instances or background workers can write the same learner
concurrently. The repository boundary and migration contract are described in
[`architecture/0003-postgresql-and-durable-jobs.md`](architecture/0003-postgresql-and-durable-jobs.md).

The default database is `.aris.study/aris.study.db`. Its important state groups
are:

- `events`: immutable domain events used to explain and replay learner state;
- `learners`: the current normalized JSON projection, including capability
  state, placement hypotheses, activity progress, queues, remediation, and
  planning revision;
- `capability_observations`: queryable criterion observations keyed by exact
  capability release, activity/content version, event, and observation index;
- `lesson_queues` and `queue_items`: release-pinned validated work plans,
  including exact `review_of` capability references;
- `generated_items` and `fresh_item_jobs`: immutable release adjuncts plus the
  leased, learner-independent publication work that creates them;
- `sessions`, `problem_attempts`, `assistance_events`, and learner work-position
  rows: the attempt context from which evidence eligibility is determined;
- `tutor_chats`, `content_reports`, and `content_quality_signals`: contextual
  quality evidence; and
- generic Studio, Great Works, study-assignment, idempotency, artifact,
  dialogue, reading, and assessment-job tables.

An event and every projection it changes are committed in one transaction.
`planning_revision` is changed by learner state relevant to planning, allowing a
compare-and-swap to reject a model plan made from stale capability, placement,
review, remediation, or queue state.

## Authored evidence contract

Every assessable schema-v3 capability declares:

- release-qualified identity and a presentation rollup node;
- one or more rubric criteria with minimum scores; and
- an evidence policy specifying the required ready observations, independent
  confirmations, confidence, retention, transfer, and fluency thresholds.

The immutable course release owns this contract. Each observation captures a
copy of its required criteria, evidence policy, and projection-policy version.
Replay therefore fails instead of silently combining evidence from different
contracts under one release ID.

The four capability levels are deliberately different claims:

- `ready_to_layer`: sufficient fresh independent acquisition evidence to use
  the capability as a prerequisite for more complex work;
- `independently_confirmed`: the required criteria have also succeeded in an
  unprimed or authentic context without help;
- `durable`: confirmation is accompanied by delayed retrieval or transfer
  evidence; and
- `automatic`: confirmation is accompanied by sufficient fluency evidence.

A prerequisite edge names the minimum one of these levels required by its
dependent activity. The graph therefore does not flatten every instructional
decision into one Boolean called mastery.

## Criterion-evidence pipeline

`applyEvidenceObservations` is the sole projector that changes capability
knowledge state. Ordinary problems reach it through `problem_answered`; Studio,
Reading, and other artifact workflows reach it through structured assessment
and adjudication events. All paths use the same authored contract:

1. The service verifies the learner, active queue, activity/node, knowledge
   point, problem, content version, and practice mode.
2. Code grades multiple choice; the structured evaluator grades written
   criteria and may abstain or mark ambiguity.
3. Stored assistance for the attempt determines independence. Client claims
   cannot erase a reference opening, scaffold, tutor exchange, or hint.
4. The server emits one observation per authored criterion, including outcome,
   score, confidence, latency, novelty, context, retrieval delay, freshness,
   assistance cost, eligibility, and coverage weight.
5. `applyEvidenceObservations` validates and bundles the criteria atomically,
   updates criterion estimates and capability dimensions, recomputes levels,
   and updates the capability's review clock.

Ineligible, assisted, ambiguous, or abstained observations remain auditable.
They do not become clean independent evidence. Assisted work can be useful
instructionally while also setting `needs_clean_confirmation`.

For multi-stage Studio and Reading workflows, the evidence activity version is
qualified by stage. A second assessment of the same stage is therefore an
exposed-task retry, while a separately authored delayed or transfer stage can
remain fresh under the same parent activity release. The observation's content
version identifies that immutable stage protocol; the assessed learner text is
linked separately by artifact revision and content hash.

`lesson_completed`, `lesson_failed`, and `review_completed` are activity
summaries. They update `ActivityProgress`, rewards, remediation workflow, and
queue lifecycle, but do not grant or clear capability levels. This separation
prevents a forged finish total or a presentation click from becoming knowledge.

Non-assessable orientation or navigation activities have no capability targets.
Completion may remove them from the progression frontier, but even the derived
node rollup keeps `ready_to_layer`, `independently_confirmed`, `durable`, and
`automatic` false.

## Placement is not mastery

Diagnostic placement performs a depth-bounded search over the prerequisite
graph. A pass writes confirmation-due `PlacementHypothesis` rows for directly
tested capabilities and cautiously inferred prerequisite closure. A placement
hypothesis may satisfy only a `ready_to_layer` gate so the diagnostic can move a
learner forward without pretending to have retention, transfer, or automaticity
evidence.

The placement report preserves that boundary in its public shape: passed and
failed probes are historical activity IDs, while direct and inferred current
hypotheses contain exact release-qualified capability references. It never
labels a passed probe as demonstrated knowledge. Its aggregate percentage is
probe-budget coverage, not a fabricated placement-confidence score; confidence
belongs to each individual hypothesis.

Ordinary criterion evidence supersedes placement:

- clean satisfactory evidence establishes actual capability state and removes
  the hypothesis;
- a confident unprimed or authentic failure removes the conditional placement,
  requires recovery, and cannot infer unrelated failures; and
- placement never increments evidence counts, confirmation counts, or review
  repetitions.

The queue should promptly schedule ordinary confirmation near the provisional
boundary. An overdue hypothesis remains a conditional navigation claim and due
work until evidence confirms or contradicts it; it never becomes a parallel
knowledge model merely through the passage of time.

## Evidence routes between capabilities

An encompassing capability edge means a successful richer task necessarily
exercises a component capability. That semantic claim is insufficient by
itself: every encompassing edge must also map each target criterion to the
source criterion that exposes it.

The curriculum composes criterion mappings and weights across an encompassing
path. Only a complete mapped route can derive target observations. A
prerequisite edge, association edge, shared node, similar title, or mere graph
reachability transfers no evidence.

For an exact `review_of` target, the derived observation is retrieval/unprimed
evidence. For an eligible frontier synthesis task, it is transfer/authentic
evidence. The derived row retains the target capability's exact criteria and
policy, the path coverage weight, and an assessor label that identifies its
encompassing origin.

Full coverage can satisfy normal evidence and review rules. Successful
independent partial coverage can only extend an existing review clock:

```text
extension = current interval × path coverage × spacing fraction
```

It cannot create readiness, confirmation, or a review clock. A partial failure
does not imply failure of every component capability.

## Capability review clocks

Review eligibility belongs to `CapabilityState`, not to a node. Each exact
capability may have its own `next_review_at`, interval, ease, successful review
count, lapse count, last reviewed time, and recovery flag.

The deterministic policy currently behaves as follows:

1. Fresh independent acquisition establishes a short initial clock.
2. Successful independent retrieval or authentic transfer expands the
   interval. Confidence moderates the next delay.
3. An unprimed unsatisfactory observation records a lapse, removes readiness,
   and schedules a 45-minute recovery.
4. A fresh independent recovery can restore readiness; it does not erase the
   historical lapse.
5. A successful mapped partial observation proportionally extends an existing
   clock but never counts as a full repetition.

The policy is explainable learning-science machinery inspired by *The Math
Academy Way*; it is not Math Academy's proprietary FIRe algorithm.

Node-level dates in Today or map views are derived presentation rollups over
their capabilities. They are never stored as the source of truth.

## Queue lifecycle

The learner does not wait for an LLM to populate work:

1. If there is no actionable item, the backend synchronously creates a local
   queue floor.
2. Open remediation cases come first. Ready prerequisite capabilities receive
   retrieval; missing prerequisites receive frontier instruction; the original
   target is retested only after required remediation steps succeed.
3. The selector computes exact due capabilities and valid frontier activities.
   Direct retrieval covers its target. A synthesis activity covers a due
   capability only through a complete authored evidence route.
4. The selector greedily maximizes urgency-weighted uncovered capability gain
   per estimated task cost. Overdue time and lapses raise urgency.
5. With no due work, valid frontier activities are interleaved using recent
   graph and concept similarity; a recorded seed breaks ties for learners with
   no history.
6. Once an actionable local head exists, the model planner may rank or compose
   additional lesson and review candidates. It receives exact `due_capabilities`, a
   capability-derived activity frontier, recent work, exclusions, and a reduced
   learner projection.
7. Planner output uses exact capability objects in `review_of`. Backend graph,
   evidence-route, frontier, remediation, duplicate, and planning-revision
   validation remains authoritative.
8. Failure rotates to a fresh queue ID so attempt statistics and completed
   problem markers cannot leak into a retry.
9. Every session and queue carries its course release. If publication changes
   that release, content actions reject the stale queue and the next-work path
   starts a new release-pinned session rather than reusing old node identities.

The LLM never creates capability levels, placement claims, evidence mappings,
review clocks, remedy items, retests, or diagnostics. It contributes judgment
where judgment is useful—ranking eligible work and explaining it—inside
deterministic learning constraints.

## Problem banks and lesson bets

Acquisition, delayed retrieval, remedy, and retest tasks draw from authored
problem banks. Problems explicitly declare whether they are reserved for
review. Selection prefers fresh cases and remains fixed for one queue attempt,
while durable problem-completion history allows later queues to rotate cases.
Once an authored bank is exhausted, repeating exposed items may complete an
instructional workflow but cannot certify recovery. The remediation remains
open for genuinely fresh evidence. The offline `generate-items` operation can
expand the exact release-qualified bank under the unchanged criterion contract.
It publishes only written items that pass deterministic checks, independent
model review, and positive/negative trials against the configured production
answer evaluator. Rejected drafts are audit records and are never learner
content. The opt-in runtime scheduler uses the same pipeline: learner and tutor
requests only enqueue a capability-scoped durable job, while a leased worker
performs all model calls. A served queue attempt freezes its problem IDs, so a
newly approved adjunct is eligible only for a later attempt. See
[`generated-items.md`](generated-items.md).

A lesson bet is a retrieval-only shortcut. It records the queue, exact return
screen, and selected problems. Failure returns the learner to instruction; a
pass still requires stored answer evidence and uses the same capability
projection path. Bet attempts are separately labeled so a failed bet cannot
contaminate the subsequent ordinary activity score.

## Remediation

Repeated localized activity failure can open a durable `RemediationCase` with
an exact target capability, authored qualified prerequisites, completed steps,
retest attempts, ownership, next action, and adjudication history. Cases may
span courses because every capability reference is release-qualified.

Two failed target retests escalate instead of recycling an ineffective plan.
Authorized resolution can record alternate representation, prerequisite split,
content defect, evaluator dispute, human review, temporary bypass, recovery, or
curriculum migration. A resolution changes the remediation workflow; it does
not rewrite historical evidence.

## Content versions and quality evidence

Every served problem, assessed answer, contextual tutor chat, and page report is
stamped with a SHA-256 fingerprint of the content and referenced media bytes the
learner actually saw. Assessment and tutor requests require a reload when the
current fingerprint differs. Analytics must not aggregate different
fingerprints into one performance row.

Useful surfaces include `GET /analytics/content`, `GET /analytics/signals`, the
matching CLI commands, and the report-triage endpoint. Exclude
`evaluator = 'debug-skip'` from outcome statistics. Tutor-harness reports contain
raw prompts, rubrics, answers, and model output and should be treated as
restricted debugging artifacts.
