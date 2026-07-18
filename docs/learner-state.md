# Learner state, review, and queue policy

## Storage decision

SQLite is the right choice for the current single-process application. It gives
us transactions, indexes, constraints, migrations, and realistic SQL behavior
without adding an operational service. It should not remain the primary store
once Aristutor is a horizontally scaled, multi-tenant SaaS application. Move to
PostgreSQL before multiple application instances or background workers can
write the same learner concurrently.

The service composes `ContentRepository` and `LearnerRepository` through
`RepositorySet`, and all SQLite-specific DDL, pragmas, and queries remain in
the store implementation. Course graphs can stay file-backed while a
PostgreSQL adapter owns learner data. The required transaction, tenancy,
leased-job, fencing, and cutover contract is frozen in
[`architecture/0003-postgresql-and-durable-jobs.md`](architecture/0003-postgresql-and-durable-jobs.md).

The current schema intentionally uses application-generated text IDs,
normalized relationships, explicit indexes, and no SQLite autoincrement IDs.
During the PostgreSQL migration:

- convert RFC 3339 text timestamps to `TIMESTAMPTZ`;
- convert integer booleans to `BOOLEAN` and JSON text to `JSONB`;
- replace `?` placeholders and SQLite pragmas in the repository implementation;
- add account, organization, and tenant foreign keys before importing SaaS
  users, then enforce tenant isolation (preferably with row-level security);
- replace the in-process queue-fill guard with a durable job plus a row or
  advisory lock; and
- define retention and deletion policies for chats, free-form answers, and
  reports because they can contain personal information.

## SQLite layout

The default database is `.aristutor/aristutor.db`. The current schema contains:

- `events`: immutable audit events used to explain and replay state;
- `learners`, `mastery_records`, `review_records`, `lesson_queues`,
  `queue_items`, and `learner_notes`: the current learner projection;
- `sessions`: session seeds and course context;
- `problem_attempts`: answers and outcomes, indexed by content and outcome; the
  learner projection derives durable per-problem completion records from every
  satisfactory row;
- `tutor_chats`: learner/tutor exchanges with nullable course, node,
  knowledge-point, and problem context;
- `assistance_events`: active-attempt reference, scaffold, tutor, and hint
  observations used to distinguish coached from independent work;
- `idempotency_records`: durable mutation request hashes and replayable
  responses, scoped to an authenticated principal and route;
- generic activity attempts, stage submissions with foreground duration,
  immutable artifact revisions, dialogues, reading annotations, and assessment
  jobs shared by Studio and Great Works;
- immutable learning-study definitions and consented, deterministic assignment
  events with withdrawal timestamps; aggregate study analysis reads bounded
  evidence and duration windows without exposing learner artifacts;
- `content_reports`: learner-reported content errors with a triage status,
  resolution note, and resolution time; and
- `content_quality_signals`: a view that presents chats and reports through one
  query shape.

An event and every projection it affects are written in one transaction. New
installs never create `events.jsonl`. On first open, an existing
`.aristutor/events.jsonl` is imported only when the SQL event table is empty;
the original file is retained as a backup.

Every problem attempt, contextual tutor chat, and page report is stamped with a
SHA-256 fingerprint of the content the learner actually saw. A `content_served`
event records the node, knowledge-point, and problem fingerprints when the work
response is produced. Reports retain that served snapshot; assessed answers and
tutor requests require a reload if the current content no longer matches it, so
an outcome can never be evaluated against one version and attributed to another.
Legacy rows use an
empty stored fingerprint and appear as `legacy` through the API. Never aggregate
different fingerprints into the same performance row: doing so would mix the
content before and after an edit. Referenced image, audio, video, and interactive
asset bytes (including poster and fallback assets) participate in the
fingerprint, so replacing a file in place also starts a new version.

Assessment jobs use five-minute leases and an incrementing attempt count as a
fencing token. Expired running work is reclaimed; transient failures receive
two delayed retries; and a third failure becomes terminal for adjudication. A
late worker cannot commit a result after reclamation because projection updates
compare both worker ID and attempt count.

The operational surfaces are:

- `GET /analytics/content` or `aristutor content-analytics`, with optional
  course, node, knowledge-point, problem, version, exposure, and limit filters;
- `GET /analytics/signals` or `aristutor content-signals` for contextual tutor
  chats and learner reports; and
- `PATCH /content-reports/{id}` or `aristutor content-report` to move a report
  through `open`, `investigating`, `resolved`, or `dismissed`. Closing a report
  requires a resolution note and emits an immutable status-change event.
  Closed reports must be reopened before another investigation begins.

The learner report endpoint returns its `report_...` ID as a receipt; that same
ID is used by the triage endpoint and appears in the signal feed.

The aggregate computes exposures, attempts, distinct learners, first-attempt
and eventual success, attempts per exposure, answer duration, hint rate, tutor
help, and report counts. It flags unresolved reports and sufficiently exposed
content with low first-pass success, low eventual success, excessive retries,
or high tutor demand. A successful content edit produces a new fingerprint, so
the new row can be compared directly with the version it replaced.

Useful direct SQL queries include:

```sql
-- Problems producing the most learner signals.
SELECT course_id, problem_id, content_version, kind, COUNT(*) AS signals
FROM content_quality_signals
WHERE problem_id <> ''
GROUP BY course_id, problem_id, content_version, kind
ORDER BY signals DESC;

-- Open reports with enough context to reproduce the page.
SELECT created_at, learner_id, course_id, node_id, knowledge_point_id,
       problem_id, screen_index, message
FROM content_reports
WHERE status = 'open'
ORDER BY created_at DESC;

-- Outcome rate by problem. Exclude debug skips from content statistics.
SELECT course_id, problem_id, content_version,
       COUNT(*) AS attempts,
       AVG(CASE WHEN satisfactory = 1 THEN 1.0 ELSE 0.0 END) AS success_rate
FROM problem_attempts
WHERE evaluator <> 'debug-skip'
GROUP BY course_id, problem_id, content_version
HAVING COUNT(*) >= 5
ORDER BY success_rate ASC;
```

## Review scheduling

The scheduler is an explainable approximation inspired by *The Math Academy
Way*, not an implementation of Math Academy's proprietary FIRe algorithm.
Its rules are deterministic and do not call an LLM:

1. Passing a lesson schedules the first retrieval at roughly one day. A
   barely-passing score receives a somewhat shorter delay than a perfect score.
2. A successful, unassisted review expands the previous interval. Higher review
   performance modestly increases both the growth factor and the learner-topic
   ease estimate.
3. A failed review or one completed after looking up the answer records a lapse,
   contracts the retained interval, and schedules a 45-minute recovery attempt.
4. Passing that immediate recovery restores the memory but does not count as a
   fully spaced repetition. The next genuinely spaced success resumes interval
   growth.
5. An encompassing topic sends weighted implicit review credit to mastered
   component topics, including qualified targets in another loaded course.
   Credit is discounted by how early it arrives relative to the component
   topic's interval. Fractional credit extends the existing schedule
   proportionally without restarting a full interval. Full-weight encompassing
   practice near the due time can count as a successful repetition.
6. Intervals are capped at five years. The stored review record exposes due
   time, interval hours, explicit and effective repetitions, implicit credit,
   ease, lapses, last score, and whether reference material was used.

Queue completion derives attempt efficiency and the trailing run of
satisfactory answers from the ordered `problem_attempts` rows. This prevents
"eventually got every problem right" from looking identical to first-try
success. A learner who makes mistakes and then establishes a short correct
streak can pass with a conservative next interval; a learner who ends without
that recovery records a lapse. Debug skips are labeled `debug-skip` so they can
be excluded from aggregate content statistics.

This captures the TMAW principles that useful retrieval should occur after some
forgetting, successful spaced retrieval should permit longer future delays,
lookup and failure are evidence for shorter delays, and advanced work can
provide discounted implicit practice. It does not yet estimate global topic
difficulty across learners; PostgreSQL-scale outcome data is the right place to
add that calibration.

## Lesson bets and problem coverage

Before attempting a lesson problem, a learner can bet that they already know
the lesson. `lesson_bet_started` stores the active queue, node, the exact
reading or worked-example screen to return to, and one or two selected problem
IDs. Bet work is retrieval-only and remains active across page reloads. A
single unsatisfactory answer ends the bet and restores that saved screen
without closing or rotating the ordinary lesson attempt. Bet attempts remain
in the audit log with `practice_mode: lesson_bet`, but a failed bet's attempts
and temporary checklist do not enter the subsequent ordinary lesson score.
Passing every selected problem completes the lesson through the same
stored-evidence path as ordinary work; a client cannot claim a successful bet
without matching answer events.

Initial lessons expose at most three acquisition problems per knowledge point.
Acquisition cases beyond that cap join the explicit reserved-review bank.
Review, remedy, and retest work also expose at most three cases per knowledge
point, preferring problems the learner had not completed before that queue was
created. The selection stays fixed within the queue attempt. Satisfactory
answers remain queue-scoped for attempt mastery while also contributing a
durable learner-level problem-completion history, so a retry cannot inherit
mastery credit but later reviews can rotate to unused cases.

## Queue lifecycle

The learner never has to wait for queue population by a model:

1. If no actionable item exists, the backend synchronously creates a local
   queue. A normal frontier bootstrap is one item; a due-review backlog is
   compressed into at most five locally selected tasks.
2. With no learning history, it uses the recorded seed to choose randomly among
   valid frontier lessons (or a due review when no lesson exists).
3. Open remediation cases take priority over ordinary due work. The backend
   queues retrieval for mastered key prerequisites and instruction for an
   unmastered prerequisite that is on the current frontier. It does not unlock
   the failed target's closed-book `retest` item until every prerequisite step
   has succeeded.
4. Before serving a new queue item, the backend rechecks the current clock. An
   already-started item remains stable, but newly due reviews move ahead of
   untouched lessons in a fresh queue attempt so acquisition answers cannot
   leak into review scoring.
5. With due work, the deterministic selector first considers the complete due
   set for the active course. It greedily chooses the subset with the highest
   urgency-weighted coverage per estimated problem cost. Direct retrieval
   covers its own node; full-weight encompassing edges let one due synthesis
   task—or one eligible frontier lesson—cover several due nodes. Partial edges
   still grant implicit credit after completion but do not discharge a due
   retrieval. Relative overdue time and lapse count raise urgency. Prerequisite
   edges do not grant review credit; they only determine whether a candidate
   lesson is actually on the known frontier.
6. With no due work, it scores frontier lessons for cross-course encompassing
   credit and conceptual distance from the five most recently studied nodes.
   Similarity uses graph adjacency plus shared title, tag, summary, and
   knowledge-point terms. This is the non-interference rule: avoid teaching
   closely related new concepts in immediate succession when a dissimilar
   valid alternative exists.
7. Once the local head exists, queue replenishment runs in the background. It
   appends non-duplicate planner items to the same queue up to five actionable
   items. The same deterministic optimizer inserts uncovered due work before
   model-planned additions, and redundant planned reviews are discarded.
8. Fetching work or finishing an item triggers replenishment whenever one or
   zero actionable items remain. At zero, the local selector restores the
   local floor before model-backed work begins.
9. A failed lesson or remediation retest closes that queue-scoped attempt.
   Before more work is served, the backend rotates to a fresh queue ID. This
   prevents completed-problem markers and attempt statistics from leaking into
   the retry, and prevents a failed node from being permanently excluded by
   continuous replenishment of its old queue. If the failure opened an active
   remediation case, its prerequisite or retest work interrupts unrelated
   planner backlog immediately.
10. A per-process in-flight guard prevents duplicate planner calls for the same
   learner and course. A SQL `planning_revision` compare-and-swap also discards
   a model result if mastery, review, or queue state changed while it was
   running, so a slow planner cannot overwrite a newer local queue. PostgreSQL
   deployment should replace the process guard with a durable job claim so
   multiple server instances do not perform redundant work.

The queue populator defaults to `gpt-5.6-sol` at `xhigh` reasoning effort. Its
output is still constrained to the current knowledge frontier and due reviews,
validated by the backend, de-duplicated, and recorded with its trace. The LLM
does not decide mastery or review timing.

## Remediation lifecycle

Two failures localized to the same node and knowledge point open one durable
`RemediationCase`. The case records its trigger, qualified target, authored key
prerequisites, completed steps, target-retest attempts, owner, next action,
adjudication history, timestamps, and one of four states: `open`, `recovered`,
`escalated`, or `resolved`. Qualified prerequisite
references allow a case to span courses in a connected curriculum graph; each
course queue materializes the steps belonging to that course.

Successful prerequisite lessons or unassisted reviews close their steps. A
successful target retest marks the case recovered and clears the target's
failure counter. A failed target retest keeps the case open once; the second
failed retest assigns it to system remediation triage and marks it escalated so
the system stops recycling an ineffective plan. A tenant-authorized content or
system administrator can record an alternate representation, prerequisite
split, content defect, evaluator dispute, human review, temporary bypass,
recovery, or curriculum migration through
`POST /remediations/{case}/resolution`. Remediation state
and each queue item's case ID persist in SQLite and are visible on the learner
profile, while the causal failures, reviews, completions, and case opening
remain in the event log.

## Assistance is evidence

Reference openings, source visibility, tutor dialogue, evaluator hints, and
each rung of the scaffold ladder are immutable `assistance_recorded` events.
They are bound to the active session, queue, node, knowledge point, and problem
and carry level, actor, content-reveal, and content-version fields. Review and
diagnostic completion queries these stored events; a client-supplied
`looked_up` value cannot create independent retrieval credit.

The learner UI writes
`POST /learners/{learner}/courses/{course}/assistance` before revealing a
reference. Tutor and evaluator assistance is written by the server.

## Capability evidence and mastery

Knowledge points are exposed as capabilities qualified by immutable course
release: `course_id::release_id::capability_id`. `GET
/courses/{course}/capabilities` returns that mapping. Each answer event embeds
one immutable observation per rubric criterion and the SQLite transaction also
projects those observations into the queryable `capability_observations`
table. `GET /learners/{learner}/evidence` supports course, release, capability,
activity, and limit filters.

An observation carries outcome, score, activity and content versions,
assessor confidence, latency, novelty class, retrieval delay, freshness,
independence, assistance cost, eligibility, and projection-policy version.
The deterministic projection keeps coached and independent criterion estimates
separate and projects acquisition, retention, transfer, fluency,
independence, and confidence independently. Ineligible observations remain in
the audit log but do not change these estimates.

Independent, sufficiently confident acquisition can certify a capability.
Assistance, ambiguity, or abstention sets `needs_clean_confirmation`; only a
fresh satisfactory no-help task clears it. A certified capability becomes
durable only after delayed retrieval or transfer evidence. Capability
`next_review_at` values exclusively own review eligibility; node review dates
are lesson-level summaries and never substitute for capability evidence. The
node roll-up links the evidence and qualified capability IDs and names the
projection-policy version so event replay is auditable.

Explicit attempt queues remain course-scoped so content versions, assistance,
and completion evidence retain one clear course boundary. The learner-wide
Today policy sits above them: it compares eligible candidates across every
course under one minute budget, then materializes the selected candidate as a
normal validated one-course queue. Capability references in that policy are
release-qualified; lesson roll-ups still require catalog-wide unique node IDs.
