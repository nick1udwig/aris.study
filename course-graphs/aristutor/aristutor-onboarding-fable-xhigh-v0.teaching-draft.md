# Aristutor: A Maintainer's Guided Tour — teaching draft (frozen 2026-07-15)

Course ID: `aristutor-onboarding-fable-xhigh-v0`
Pinned revision: commit `c549786cfdff22a24eacb66787e061d512b4c434` (local working tree of https://github.com/nick1udwig — repo `aristutor`; no public remote confirmed; anchors will be repo-relative paths with line numbers).

Phase 1 inputs (owner-facing surface only): `README.md`, `go.mod`, root `package.json`, name-only directory listings of `cmd/`, `pkg/aristutor/`, `frontends/`, `docs/`, `course-graphs/`, `trajectories/`. No implementation file bodies, no docs bodies, no existing course-graph JSON bodies were read before this freeze.

## Learner contract

- **Target learner:** a software developer joining this repository as a new contributor — they will run it, author or fix course content, and make code changes. Comfortable reading Go and JavaScript; has never seen Aristutor's internals.
- **Why they're learning:** they have (or will soon have) a bounded change to land — code or course content — and need to do it without breaking learner state or course truth.
- **Modalities available:** text with GitHub-flavored Markdown, fenced code blocks, tables, SVG diagrams. Problems are self-contained (answerable without executing anything).
- **Assumed knowledge (explicit):**
  - reading Go at a working level (types, interfaces, packages, `go run` / `go test`)
  - command line + git basics
  - JSON literacy
  - HTTP request/response basics
  - relational-database basics (tables, rows, a view)
  - npm basics (install, run scripts)
- **Not assumed (taught or supplied):** event sourcing, spaced repetition / mastery-learning vocabulary, Aristutor's course-graph schema, the codex app-server planner, Vite/dev-server specifics.
- **Scope:** the runtime shape, core domain model, invariants, and day-one change workflow of this repository at the pinned revision. **Exclusions:** Go language instruction; the internals of `codex app-server` itself; the pedagogy skill references (mentioned as pointers only); frontend styling.
- **Evidence corpus:** this repository at the pinned commit — source files, docs, README, scripts, checked-in course graphs and trajectories.
- **Promise (one sentence):** Finish this course and you can take a bounded change request to Aristutor — code or course content — name the component that owns it and the invariant it must preserve, and verify the change end-to-end with the repo's own tests, validators, and trajectory runs.

## Terminal performance and representative case

**Terminal performance:** Given a bounded change request (for example: "persist one more piece of context with learner page reports," "make the CLI show review timing," or "add a validation rule for course graphs"), the learner produces a change plan that names (a) the owning file(s)/component, (b) the invariant(s) the change must preserve, and (c) the exact repo commands that verify it — and can defend why each is right.

**Representative case (orientation):** A learner in the browser answers a problem. Aristutor grades it, appends an immutable record of the attempt, updates mastery and the review schedule, and decides what the learner sees next. Every maintainer change touches some step of that loop; the course teaches you to change any step of it safely.

## Node ladder (backward-chained)

Chaining backward from the terminal task ("produce and defend a change plan"), the first failing actions for the target learner, recursively:

```yaml
- capability: Orient — say what Aristutor is and which of its three commitments a tutoring moment depends on
  id: aristutor-orientation-fxv0
  representative_task: Given a described tutoring moment (e.g., "the app refuses to show lesson B until A is mastered"), say whether it rests on course truth (the graph), learner history (the event log), or decision-making (queue/planner).
  why_now: Entry point; makes the destination concrete and gives the coarsest ownership vocabulary.
  error_models:
    - assumes learner progress is stored inside the course files
    - assumes an LLM decides everything, including what is true about the course
  prerequisite_witnesses: []  # root, course-orientation tag
  unlocks: A place to hang every later ownership detail.

- capability: Run the system for a dev task
  id: aristutor-run-the-system-fxv0
  representative_task: Pick and justify the right command for a scenario (plain serve vs dev-serve hot reload vs debug-ui vs CLI-only), and say where learner data lands.
  why_now: No change can be verified without running the thing.
  error_models:
    - expects built-in seeded courses (there are none; courses are discovered from a directory)
    - expects debug routes to exist without --debug-ui (they 404)
    - looks for learner state in memory or in course files instead of .aristutor/aristutor.db
  prerequisite_witnesses: []  # bottoms out in assumed CLI/npm knowledge
  unlocks: content-pipeline and verification commands.

- capability: Name the owner — map responsibilities to components
  id: aristutor-architecture-map-fxv0
  representative_task: Given a responsibility ("grade a written answer", "persist an attempt", "compute the frontier", "serve the learner UI"), name the owning component among CLI entry, HTTP server, service layer, course-truth graph code, store/projections, queue selector, planner boundary, frontends.
  why_now: Change plans start with "who owns this decision."
  error_models:
    - puts business logic in HTTP handlers
    - assumes the LLM planner owns scheduling truth (a deterministic selector exists)
    - assumes the frontend owns learner state
  prerequisite_witnesses: []  # readable from a map; no earlier node's task step required
  unlocks: golden-path tracing and change planning.

- capability: Read course truth — the anatomy of a course graph
  id: aristutor-course-graph-anatomy-fxv0
  representative_task: Given a course JSON excerpt, identify nodes, knowledge points, problems, the two problem partitions (acquisition vs reserved-for-review), and the course-orientation tag, and spot a structural defect.
  why_now: Course truth is one of the two data pillars; both content and code changes read this shape.
  error_models:
    - believes the runtime infers a review partition when reserved_for_review is missing (it does not; that's invalid data)
    - confuses node (scheduling atom) with knowledge point (assessable atom)
    - expects a legacy questions field instead of structured problems
  prerequisite_witnesses: []  # JSON literacy is assumed
  unlocks: edge semantics, content pipeline.

- capability: Read the edges — prerequisite gates, associations, encompassing credit
  id: aristutor-graph-edges-fxv0
  representative_task: Given an edge list, say which nodes are gated, which relationships are merely associative, and which direction encompassing review credit flows (later/richer -> earlier), including qualified inter-course edges.
  why_now: Edges are the graph's semantics; frontier and review both read them.
  error_models:
    - treats association as gating
    - points encompassing credit along the prerequisite direction (it flows from the later/richer node back to the earlier skill)
    - forgets prerequisite edges must stay acyclic
  prerequisite_witnesses:
    - needs: aristutor-course-graph-anatomy-fxv0
      step: an edge's endpoints and an encompassing weight can only be interpreted by identifying the nodes and the problems they schedule
  unlocks: frontier computation and review credit.

- capability: Read learner history — event log plus projections
  id: aristutor-event-sourced-state-fxv0
  representative_task: Given a learner action (answered a problem, asked the tutor, reported a page), name the record appended to the immutable event log and the projection tables that change; say which one is the source of truth.
  why_now: The second data pillar; the central invariant every state-touching change must preserve.
  error_models:
    - treats projection tables as the source of truth and edits them directly
    - believes past events can be updated or deleted to "fix" state
    - doesn't know the legacy events.jsonl import path exists
  prerequisite_witnesses:
    - needs: aristutor-course-graph-anatomy-fxv0
      step: naming what an attempt event references requires identifying problems and knowledge points by ID
  unlocks: golden path, frontier/mastery, review bookkeeping.

- capability: Compute the frontier — what a learner may study next
  id: aristutor-frontier-mastery-fxv0
  representative_task: Given a small graph and a mastery set, list the frontier (unmastered nodes whose prerequisites are all mastered), including the effect of a cross-course prerequisite.
  why_now: The frontier is the gate between course truth and the queue; most scheduling bugs are frontier bugs.
  error_models:
    - includes all unmastered nodes in the frontier
    - ignores inter-course prerequisite edges
    - treats association edges as gating (recurs from edges node)
  prerequisite_witnesses:
    - needs: aristutor-graph-edges-fxv0
      step: deciding gated-vs-open requires classifying each incoming edge kind
    - needs: aristutor-event-sourced-state-fxv0
      step: the mastery set is a projection of learner events
  unlocks: queue selection.

- capability: Read review bookkeeping — spacing, encompassing credit, compression
  id: aristutor-review-scheduling-fxv0
  representative_task: Given mastered nodes with due dates and encompassing edges, say which reviews are due, which get implicit credit from richer work, and why the review set compresses to fewer tasks.
  why_now: Review is where Aristutor's learning science lives; changes here silently corrupt long-term learner value.
  error_models:
    - expects review to reuse acquisition problems (review draws on the reserved partition)
    - flows encompassing credit in the prerequisite direction
    - thinks compression is model-driven (it is deterministic urgency/cost bookkeeping)
  prerequisite_witnesses:
    - needs: aristutor-frontier-mastery-fxv0
      step: review schedules exist only for mastered nodes; deciding what is due starts from the mastery projection
    - needs: aristutor-graph-edges-fxv0
      step: implicit credit follows encompassing edges and their weights
  unlocks: queue selection and safe changes to scheduling.

- capability: Split the decision — deterministic queue selector vs the planner boundary
  id: aristutor-queue-and-planner-fxv0
  representative_task: For a scheduling scenario (orientation node present, remediation open, model unavailable), say what the deterministic selector guarantees and what is delegated across the codex app-server boundary.
  why_now: "Which component decides" is the most common maintainer question, and the LLM boundary is where it is easiest to guess wrong.
  error_models:
    - assumes the LLM picks every next step (a non-LLM deterministic floor exists)
    - doesn't know open remediation interrupts unrelated queued work
    - doesn't know a failed lesson/retest closes its queue-scoped attempt so a retry cannot inherit completed problems
  prerequisite_witnesses:
    - needs: aristutor-frontier-mastery-fxv0
      step: the selector draws candidates from the frontier
    - needs: aristutor-review-scheduling-fxv0
      step: due reviews are queue inputs
  unlocks: golden-path's final step; change plans that touch scheduling.

- capability: Trace the golden path — one answer, end to end
  id: aristutor-golden-path-answer-fxv0
  representative_task: Order and explain the steps from "learner submits an answer" through grading (code-graded multiple choice vs model-evaluated written), event append, projection updates (attempt, mastery, review schedule), to the next queue decision.
  why_now: The trace is the maintainer's x-ray; every change plan locates itself on this path.
  error_models:
    - sends multiple-choice grading to the model (it is graded by code against correct_answer)
    - writes projections without appending the event first
    - misorders grading and persistence
  prerequisite_witnesses:
    - needs: aristutor-architecture-map-fxv0
      step: each hop of the trace names an owning component
    - needs: aristutor-event-sourced-state-fxv0
      step: the middle of the trace is an event append followed by projection updates
    - needs: aristutor-queue-and-planner-fxv0
      step: the final hop is the selector's next decision
  unlocks: first contribution.

- capability: Predict the catalog — course discovery and validation pipeline
  id: aristutor-content-pipeline-fxv0
  representative_task: Given a course-graphs directory listing, predict exactly which files become catalog entries (recursive discovery, published *-sol-u-v0.json suppressing comparison iterations in the same directory, sidecars never loaded, duplicate IDs failing loudly) and name the validation commands to run after an edit.
  why_now: Content contributions are the most common first contribution, and discovery rules are the most common surprise.
  error_models:
    - expects built-in courses (none exist; the library is a projection of files)
    - expects duplicate course IDs to override silently (loading fails with both paths)
    - ships a graph without running validate-course / validate-catalog
  prerequisite_witnesses:
    - needs: aristutor-course-graph-anatomy-fxv0
      step: validating or fixing a graph requires reading its structure
    - needs: aristutor-run-the-system-fxv0
      step: the validators are subcommands of the same CLI entrypoint
  unlocks: content-side first contributions.

- capability: Verify like the repo does — tests, trajectories, harnesses
  id: aristutor-verification-toolkit-fxv0
  representative_task: For a described change, choose the verification that actually exercises it: go test ./..., validate-course/validate-catalog, a non-mutating learner-trajectory run (no model, no port), tutor-harness for tutor behavior, npm build for frontends — and say why the others don't cover it.
  why_now: The terminal task requires naming verification; this is its toolkit.
  error_models:
    - believes learner-trajectory needs a live server and a model (it drives the production handler and SQLite projection directly)
    - uses tutor-harness expecting it to mutate learner state (it is fixed and non-mutating)
    - runs only unit tests for a change whose risk is in course data
  prerequisite_witnesses:
    - needs: aristutor-run-the-system-fxv0
      step: every verification is invoked through the repo's entrypoints
    - needs: aristutor-architecture-map-fxv0
      step: matching verification to a change requires knowing which layer the change touches
  unlocks: first contribution.

- capability: Plan a safe first contribution
  id: aristutor-first-contribution-fxv0
  representative_task: Given a bounded change request, produce the plan: owning files, invariant(s) preserved (event-log immutability, graph validity/acyclicity, partition integrity, deterministic selector guarantees), and the verification commands — then defend it against a flawed alternative.
  why_now: The destination.
  error_models:
    - patches a projection table instead of the event path
    - edits course JSON without re-validating the catalog
    - picks the wrong layer (handler instead of service; selector instead of planner)
  prerequisite_witnesses:
    - needs: aristutor-golden-path-answer-fxv0
      step: locating a change requires placing it on the traced path
    - needs: aristutor-verification-toolkit-fxv0
      step: the plan's third component is choosing correct verification
  unlocks: independent work in the repo.
```

Forward staircase check: each adjacent step is climbable with a minimum dose (worst leap is edges→frontier, mitigated by a worked mini-graph in both nodes). No chain fails to bottom out in the assumed list.

Planned non-gating relationships: `association` between content-pipeline and verification-toolkit (both are change-workflow leaves; neither gates the other). Encompassing edges to be derived from authored problems in Phase 3 (expected: golden-path → event-sourced-state, golden-path → architecture-map, first-contribution → verification-toolkit, queue-and-planner → frontier-mastery; weights after problems exist).

Planned visuals (representation ledger seeds):
- architecture/ownership SVG diagram (components + arrows: CLI/HTTP → service → graph/store/planner; frontends) — used actively by architecture-map and golden-path problems.
- golden-path sequence diagram (answer → grade → append event → project → select next).
- frontier worked mini-graph diagram (nodes with mastery marks; frontier highlighted) — used by frontier problems.
- Tables: command → purpose (run-the-system, verification-toolkit); edge kind → semantics (graph-edges); event → projections (event-sourced-state). Code blocks: course JSON excerpts, CLI invocations. No KaTeX needed. Interactive: none planned (no manipulable quantity relationship; static diagrams suffice — recorded as ledger decisions).

## Orientation draft (tag: course-orientation)

**Title:** Welcome to Aristutor: one loop, three commitments

**Exposition (draft):**
Aristutor is a tutoring engine: a Go backend, a CLI, and a small learner web app that together decide, moment by moment, what one learner should work on next — and prove why. Here is the whole system in one moment: a learner taps an answer in the browser. Aristutor grades it, writes down what happened in a form that can never be quietly rewritten, updates its beliefs about what the learner has mastered and when to check again, and picks the next thing worth their time.

Everything in this repository serves one of three commitments behind that moment:

1. **Course truth lives in a graph.** What there is to learn — lessons, problems, and the prerequisite/review relationships between them — is data in JSON files, not code.
2. **Learner history is an immutable event log.** What happened is appended, never edited; everything else the system believes about a learner is recomputed from it.
3. **Decisions have a boundary.** Deterministic code guarantees the floor (what's unlocked, what's due); an external model is consulted across an explicit boundary for judgment calls like queue nuance and grading prose.

Your destination: by the end of this tour you can take a real change request — code or course content — and say who owns it, what must not break, and exactly how to prove it works. That's a maintainer's superpower, and it starts with telling these three commitments apart.

**Worked examples (draft):**
1. "The app won't show *Subordinate Clauses* until *Relative Pronouns* is mastered." Which commitment? The gate is a prerequisite edge in the course JSON — course truth. Neither the event log (history) nor the planner (judgment) invents gates; the graph declares them.
2. "A learner's mastery looks wrong, so a developer proposes editing the mastery table row." Which commitment does that violate? Learner history: mastery is a projection recomputed from immutable events; the fix belongs upstream (a correcting event or a code fix plus reprojection), never a hand-edited row.
3. "Who chose to put a review of an old lesson before the new one this morning?" Deterministic review bookkeeping made it *due*; the queue decision sits at the decision boundary — code guarantees the floor, the planner refines it. (Boundary example: which side would break if the network model were unavailable? The floor still stands.)

**Practice sketch:** classification problems mapping described moments to commitments; one discrimination against the error model "the LLM decides everything"; reserved cases with fresh scenarios (e.g., a page report persisting context; a duplicate course ID failing to load).

## Node: aristutor-run-the-system-fxv0

**Title:** Run it: the day-one commands

**Exposition (draft):**
You will verify every change by running the system, so learn the three ways in first. All backend entry goes through one CLI: `go run ./cmd/aristutor <command>`.

| You want | Command |
| --- | --- |
| Serve the API + learner app | `go run ./cmd/aristutor serve --addr 127.0.0.1:8080 --courses course-graphs` |
| Frontend hot reload + auto Go recompile | `go run ./cmd/aristutor dev-serve --addr 127.0.0.1:8080 --debug-ui` |
| Poke the backend without a browser | CLI commands: `courses`, `create-learner`, `frontier`, `generate-queue`, `status`, `events`, … |

Frontends are npm workspaces under `frontends/`; one `npm install` at the root serves all of them. `serve` hosts the learner app itself at `:8080`; `dev-serve` adds Vite at `:5173` with hot reload and restarts the Go backend when Go files or course JSON change.

Two facts that surprise newcomers: there are **no built-in courses** — the backend discovers course JSON under `course-graphs/` (or `--courses <dir>`) on every read; and **learner data is not in memory** — it lands in SQLite at `.aristutor/aristutor.db`. Debug conveniences (raw-page popover, review-now, skip-as-correct) exist only behind `--debug-ui`; without the flag, those routes return 404 — so a "missing" debug feature is usually a missing flag, not a bug.

**Worked examples (draft):**
1. You edited `frontends/learn/src/main.js` and a Go handler, and want to iterate: `dev-serve` is the right tool — Vite hot-reloads the JS and the supervisor recompiles/restarts Go; plain `serve` would make you restart by hand.
2. You want to check what a learner's history looks like without a browser: `go run ./cmd/aristutor create-learner ada`, then `events ada` — no server needed for CLI debugging against the same store.
3. Boundary: teammate says "the Skip-as-correct button vanished." First question: was the backend started with `--debug-ui`? Those routes 404 when debug mode is off — flag, not regression.

**Practice sketch:** scenario→command selection; predict where state lands; diagnose the missing `--debug-ui`; reserved: custom `--courses` dir behavior, API-only `--web-dir ''`.

## Node: aristutor-architecture-map-fxv0

**Title:** The ownership map

**Exposition (draft):**
Aristutor keeps a strict chain of ownership, and change plans live or die on naming it right. From outside in:

- `cmd/aristutor` — the CLI entrypoint; parses commands/flags and calls into the library. Also hosts dev-serve supervision and the trajectory/debug CLIs.
- `pkg/aristutor/server.go` — HTTP: routes, request/response shapes, serving the learner app. Handlers translate; they do not decide.
- `pkg/aristutor/service.go` — the application core: use-cases like "answer this problem," orchestrating graph, store, evaluator, and queue.
- `pkg/aristutor/graph.go` (+ curriculum_graph.go) — course truth: loading, validating, and querying course graphs.
- `pkg/aristutor/events.go`, `store.go`, `sqlite_store.go` — learner truth: the event log and its SQL projections.
- `pkg/aristutor/queue_selector.go`, `review_scheduler.go` — deterministic scheduling: frontier→queue floor and review bookkeeping.
- `pkg/aristutor/planner.go`, `codex_app_server.go`, `evaluator.go`, `tutor.go` — the model boundary: queue planning, tutoring, and written-answer evaluation delegated to `codex app-server`.
- `frontends/learn`, `frontends/view-graph` — the learner app and the graph debugging viewer; clients of the HTTP API, owners of no domain state.

(Architecture diagram: components above with arrows for call direction; the model boundary drawn as a hard line.)

**Worked examples (draft):**
1. "Where is the decision that a written answer passed?" Not the handler (translation), not the frontend (display): the service invokes the evaluator, which crosses the model boundary for prose grading — owner: evaluator/planner boundary, orchestrated by service.
2. "A new field must be persisted with every problem attempt." The record shape is learner truth: event definition in events.go, projection in sqlite_store.go, threading through service.go — the handler only carries it.
3. Boundary/counterexample: "Make the learner app compute what's unlocked so it feels instant." Rejected: frontends own no domain state; the frontier is computed from projections server-side — otherwise two sources of truth drift.

**Practice sketch:** responsibility→owner classification; misplacement diagnosis ("logic in handler"); reserved: fresh responsibilities (page reports persistence, graph validation owner).

## Node: aristutor-course-graph-anatomy-fxv0

**Title:** Course truth I: anatomy of a course graph

**Exposition (draft):**
A course is one JSON file. Its skeleton:

```json
{
  "id": "course-id",
  "title": "…",
  "nodes": [ { "id": "…", "title": "…", "knowledge_points": [ … ] } ],
  "edges": [ … ],
  "inter_course_edges": [ … ]
}
```

Three levels matter, and they are not interchangeable:
- **Node** — the unit the scheduler unlocks, masters, and reviews. One lesson.
- **Knowledge point** — the minimum assessable idea inside a node: exposition, worked `examples` (with `example` as the canonical first), and `problems`.
- **Problem** — one concrete assessment: `multiple_choice` (graded by code against `correct_answer`) or `written` (graded via rubric). Every problem carries `reserved_for_review`: `false` = available during acquisition, `true` = withheld for later spaced review. The runtime does not infer a partition — a bank missing flags or missing one side is invalid course data, not a default.

Exactly one node carries the tag `course-orientation`: a gentle, ungated first lesson the queue presents before other roots. Media (images, video, audio, sandboxed interactives) are declared once at course level and referenced from the page that uses them.

**Worked examples (draft):**
1. Read a small node excerpt and identify: 1 node, 2 knowledge points, and per-KP problem banks; point at which strings the scheduler keys on (node ID).
2. Defect-spotting: a knowledge point whose six problems are all `reserved_for_review: false` — structurally present but invalid: no review partition; the fix is authoring fresh reserved cases, not flipping two flags on duplicates.
3. Boundary: a `questions` array in an old file — not part of the schema; assessments are structured `problems` with IDs, types, rubrics, and explicit partitions.

**Practice sketch:** excerpt-reading identifications; invalid-bank diagnosis; node-vs-KP granularity calls; reserved: fresh excerpts with subtler defects (duplicate problem IDs, example/examples[0] mismatch).

## Node: aristutor-graph-edges-fxv0

**Title:** Course truth II: edges — gates, associations, and review credit

**Exposition (draft):**
Edges give the graph its meaning. Three kinds:

| Kind | Meaning | Direction discipline |
| --- | --- | --- |
| `prerequisite` | Hard gate: `from` must be mastered before `to` unlocks | Must stay acyclic |
| `association` | Related; gates nothing | — |
| `encompassing` | Doing the later/richer `from` implicitly reviews the earlier skill `to`, with a `weight` for partial coverage | Later → earlier; never along a prerequisite path's direction |

The tempting mistake is reading every arrow as a gate. Only `prerequisite` gates. `encompassing` is bookkeeping for review credit: mastering nothing, unlocking nothing — it says "a learner who just did B exercised A, so A's review clock can relax by `weight`."

Edges may also cross course files: `inter_course_edges` use qualified `{course_id, node_id}` endpoints, participate in the same catalog-wide discipline (one DAG for prerequisites), and are declared exactly once.

**Worked examples (draft):**
1. Mini-graph reading: A→B prerequisite, B→A encompassing (0.8), A—C association. What must be mastered before B? (A.) What does finishing B do to A's review? (Relaxes it by weight 0.8.) Does C gate anything? (No.)
2. Direction bug: someone adds encompassing A→B where A is B's prerequisite — credit pointing forward along the prerequisite direction is invalid; richer work reviews earlier skills, not the reverse.
3. Cross-course: latin course node gates an aristutor-internals node via a qualified edge — the frontier honors it exactly like a local gate.

**Practice sketch:** gate/credit/nothing classification; direction-bug diagnosis; weight interpretation; reserved: fresh mini-graphs incl. a cycle spot and a cross-course case.

## Node: aristutor-event-sourced-state-fxv0

**Title:** Learner truth: an immutable log and its projections

**Exposition (draft):**
Everything Aristutor believes about a learner reduces to one table: an append-only event log in SQLite (`.aristutor/aristutor.db`). Answered a problem, asked the tutor, looked up the reference, reported a page — each is an event, appended once, never updated.

Reading raw history for every question would be slow, so the store also maintains **projections** — normalized SQL tables for mastery, review schedules, queues, sessions, attempts, chats, notes, and reports — updated transactionally as events land. Projections are caches of belief; the log is the truth. That order is the invariant your changes must preserve: **write the event, then update projections; never the reverse; never edit history.**

Why so strict? Because "what happened" is the only thing the system can't recompute. Mastery can be rebuilt from attempts; attempts cannot be rebuilt from mastery. (One legacy door: if an old `events.jsonl` file exists and the SQL event table is empty, it is imported automatically and kept as a backup.)

**Worked examples (draft):**
1. Learner answers a multiple-choice problem: an attempt event is appended; the attempts projection gets a row; mastery and review-schedule projections update in the same transactional flow. Point at each.
2. "Support asks: delete the learner's embarrassing tutor chat from yesterday." What the model permits: events are immutable; a deletion/redaction is itself new information (an event or an explicit administrative path), not an UPDATE on history.
3. Boundary: a bug made a projection wrong. The projection is repairable by recomputation from the log — which is exactly why the log's immutability outranks any projection's convenience.

**Practice sketch:** action→(event, projections) mapping; source-of-truth discrimination; repair-path choice; reserved: fresh actions (page report with context; legacy jsonl import scenario).

## Node: aristutor-frontier-mastery-fxv0

**Title:** The knowledge frontier

**Exposition (draft):**
The frontier answers one question: *what may this learner study right now?* A node is on the frontier when the learner has **not mastered it** and has **mastered every prerequisite** feeding it. Mastered nodes are behind the frontier; nodes with unmastered prerequisites are beyond it; associations and encompassing edges never move it.

The frontier is recomputed from two inputs you already know: course truth (prerequisite edges, including qualified cross-course ones) and learner truth (the mastery projection). That's the whole function — which is why most "scheduling bugs" are really frontier inputs gone wrong: a mistaken edge, or mastery not projected as expected.

Roots (no incoming prerequisites) are always frontier candidates for a new learner, and the orientation node is presented first among them.

**Worked examples (draft):**
1. Worked mini-graph (diagram): five nodes, mastery marks on two; compute the frontier step by step; show a node excluded by one unmastered prerequisite out of two.
2. Cross-course: `latin:ablative` gates `aristutor:x`; learner mastered everything local but not the Latin node — x stays beyond the frontier even though its local edges are satisfied.
3. Boundary: node with only an association edge inbound — on the frontier from day one; associations don't gate.

**Practice sketch:** frontier computation on fresh mini-graphs; single-change prediction ("mastering M adds which nodes?"); reserved: fresh graphs incl. diamond shape + cross-course gate.

## Node: aristutor-review-scheduling-fxv0

**Title:** Review bookkeeping: spacing, implicit credit, compression

**Exposition (draft):**
Mastery is not the end; memory decays. For every mastered node Aristutor keeps a review schedule — when to check again, spaced further out after each success. Three mechanics matter to a maintainer:

1. **Reserved problems.** Review draws on the `reserved_for_review: true` partition — fresh cases never shown during acquisition — because re-answering a familiar problem tests recognition, not retention.
2. **Implicit encompassing credit.** When a learner succeeds at a richer node, encompassing edges grant partial review credit to the earlier skills it exercised, weighted by the edge. Doing advanced work quietly keeps foundations fresh — no separate review needed.
3. **Deterministic compression.** When several nodes are due, Aristutor compresses the review set: choose fewer tasks that cover more due skills (encompassing again), by deterministic urgency/cost bookkeeping — not a model call.

The invariant: review state is a projection driven by attempt events and graph structure. Change the weights, the spacing, or the compression and you change long-term learner outcomes — silently. Which is why scheduling changes get verified with trajectory runs, not eyeballs.

**Worked examples (draft):**
1. Success on rich node R with R→A (0.8) and R→B (0.4) encompassing: A's next review moves out substantially, B's slightly; neither needed its own session today.
2. Three nodes due; one candidate task encompasses two of them — compression picks it over three separate reviews; show the urgency/cost reasoning shape.
3. Boundary: due node whose only "coverage" is being *mentioned* in a richer lesson's prose — no encompassing edge, no credit; mention is not practice.

**Practice sketch:** credit propagation calls; compression choice justification; partition discrimination (why reserved cases exist); reserved: fresh due-sets and a zero/low-weight boundary.

## Node: aristutor-queue-and-planner-fxv0

**Title:** Who decides: the deterministic floor and the planner boundary

**Exposition (draft):**
Two deciders share the "what next" job, and the split is the point:

- **The deterministic queue selector** (pure Go, no model) guarantees the floor: only frontier nodes and due reviews are candidates; an unmastered orientation node goes first; **open remediation interrupts unrelated queued work**; and when a lesson or retest is failed, its queue-scoped attempt is **closed** — a retry starts clean and cannot inherit completed problems or cumulative scoring evidence.
- **The planner boundary** (`codex app-server`) is consulted for judgment: populating/refining the queue, tutoring conversations, and evaluating written answers. It's an external process behind an explicit interface — with the model unavailable, the deterministic floor still schedules honestly.

For a maintainer the question "who decides X?" now has a procedure: if X must *always* hold (gates, due-ness, remediation priority, attempt closure), it lives in the selector/scheduler; if X is a judgment call over language or nuance, it crosses the boundary.

**Worked examples (draft):**
1. Model down, learner opens the app: what still works? Frontier, due reviews, orientation-first, remediation priority — the floor. What degrades? Queue nuance, tutor chat, written grading.
2. Learner fails a lesson midway: the queue-scoped attempt closes; on retry, previously completed problems don't count — otherwise a learner could grind partial credit across attempts.
3. Remediation case opens (repeated localized failures) while unrelated lessons are queued: remediation interrupts; the selector reprioritizes prerequisite work and the target retest.

**Practice sketch:** decision→decider classification; failure-scenario prediction (model down, failed retest); reserved: fresh scenarios (orientation + remediation both present; retry inheritance probe).

## Node: aristutor-golden-path-answer-fxv0

**Title:** The golden path: one answer, end to end

**Exposition (draft):**
Trace the representative moment from the orientation, now with real components (sequence diagram):

1. **Submit.** The learner app POSTs the answer; the HTTP layer (server.go) translates the request and hands it to the service.
2. **Grade.** The service grades: `multiple_choice` by code against `correct_answer` — no model involved; `written` across the planner boundary against the rubric.
3. **Append.** The graded attempt becomes an event appended to the immutable log.
4. **Project.** In the same transactional flow, projections update: the attempt row, mastery (did this complete the KP/node?), and the review schedule.
5. **Advance.** The selector consults frontier + due reviews (+ remediation state) and the learner sees the next page.

Two discipline points make this path safe to change: grading *precedes* the event (the event records a graded fact), and the event *precedes* projections (truth before belief). Every persistence-touching change you'll make either sits on this path or follows its shape.

**Worked examples (draft):**
1. Full trace of a correct multiple-choice answer with each hop's owner named; contrast hop 2 for a written answer (boundary crossed) — everything after grading is identical.
2. Bug placement: "attempts show up but mastery never changes" — where on the path? After append, in projection (step 4); the handler and evaluator are exonerated by the attempt row existing.
3. Boundary: debug `skip-as-correct` (behind --debug-ui) records a code-only debug attempt and advances without any model call — same path, hop 2 short-circuited, which is why it's safe as a debug tool and wrong as a product feature.

**Practice sketch:** step ordering; bug localization from symptoms; MC-vs-written discrimination; reserved: fresh symptom-localization cases (event present/projection absent vs neither).

## Node: aristutor-content-pipeline-fxv0

**Title:** The content pipeline: discovery and validation

**Exposition (draft):**
The learner's course library is a *projection of files on disk*. On every read the backend recursively discovers and validates course JSON under `course-graphs/` (or `--courses <dir>`). Rules a contributor must predict:

- **No built-ins.** Empty directory ⇒ empty library.
- **Published vs comparison.** Generated `*-sol-u-v0.json` files are the published graphs in a directory; when present, comparison iterations in that directory are not loaded.
- **Sidecars are never courses.** `*.source-map.json` (citation/audit sidecars) and legacy baseline artifacts are not catalog entries.
- **Duplicates fail loudly.** Two files with one course ID fail loading with both paths in the error — no silent override.
- `historical-course-graphs/` is outside runtime discovery entirely.

After any content edit, validation is two commands: `go run ./cmd/aristutor validate-course --file <file>` (single graph) and `go run ./cmd/aristutor validate-catalog --courses course-graphs` (cross-course: IDs unique catalog-wide, inter-course endpoints exist, prerequisite DAG holds across files). The authoring workflow and pedagogy live in `docs/course-graph-authoring.md` and the repo skills.

**Worked examples (draft):**
1. Directory listing prediction: a dir with `x-sol-u-v0.json`, `x-sol-u-v1.json`(comparison), `x-sol-u-v0.source-map.json`, `notes.md` — exactly which entries load?
2. Duplicate ID: same course ID in two directories — loading fails naming both paths; the fix is renaming one course, not deleting a file blindly.
3. Boundary: file moved to `historical-course-graphs/` disappears from the library without deletion — discovery scope, not data loss.

**Practice sketch:** listing→catalog predictions; failure-message interpretation; which-validator-when; reserved: fresh listings with layered rules.

## Node: aristutor-verification-toolkit-fxv0

**Title:** Verify like the repo does

**Exposition (draft):**
Aristutor ships its own verification ladder; a maintainer's job is matching the rung to the change:

| Change touches | Verify with |
| --- | --- |
| Go logic (graph, store, scheduler, service) | `go test ./...` — the package suites next to each file |
| Course JSON | `validate-course` on the file, then `validate-catalog` on the tree |
| The learner workflow end-to-end | `learner-trajectory --file trajectories/learners/<scenario>.json` — drives the **production HTTP handler and SQLite projection** with **no model and no bound port**; nine checked-in strong/medium/weak scenarios cover placement, grading, remediation, retest, recovery |
| Tutor behavior across models | `tutor-harness --trajectory … --models …` — a fixed, **non-mutating** conversation replay producing a comparison report |
| Frontends | `npm run build` (all workspaces) |

The two trajectory tools are the ones newcomers under-use because they sound heavyweight; they aren't. `learner-trajectory` is the closest thing to an end-to-end test that runs anywhere Go runs; `tutor-harness` compares model behavior without touching learner state.

**Worked examples (draft):**
1. Change: review compression tweak in Go. Ladder: scheduler unit tests, then a learner-trajectory scenario exercising review/remediation — validators irrelevant (no content change), harness irrelevant (no tutor behavior).
2. Change: fixed a typo'd prerequisite edge in a Latin course. Ladder: validate-course, validate-catalog (cross-file DAG!), and no Go tests needed.
3. Boundary: "we need a live server and API key to test the workflow" — false for learner-trajectory: no model, no port; that's its point.

**Practice sketch:** change→ladder selection with justification; over/under-verification diagnosis; reserved: fresh mixed changes (code+content), harness-vs-trajectory discrimination.

## Node: aristutor-first-contribution-fxv0

**Title:** Your first contribution, planned like an owner

**Exposition (draft):**
The plan format you'll defend in review has three lines:

1. **Owner:** which files/components the change lives in (from the map + the golden path).
2. **Invariants:** what must still hold — the log stays append-only and precedes projections; the prerequisite graph stays a valid DAG; problem banks keep both partitions; the deterministic floor keeps its guarantees (orientation-first, remediation interrupts, failed attempts close).
3. **Verification:** the exact commands from the ladder that would catch you being wrong.

Worked change, end to end: *"Persist the learner's current screen with every page report."* Owner: the report's event/record shape (events.go) and projection (sqlite_store.go), threaded through service.go; the handler and frontend only carry the field. Invariants: append-only history (new data rides the event; no projection-first writes); report projection stays consistent. Verification: `go test ./...` (store + service suites), then the learner-trajectory scenario that files a contextual report. Anti-plan to reject: "just add a column to the report table and UPDATE it from the handler" — projection-first, handler-owned, invisible to history.

**Worked examples (draft):**
1. The page-report change above, in full.
2. Content-side: "the Latin course gates too aggressively" — owner: course JSON edges; invariants: DAG + honest witnesses; verification: both validators + (optionally) a trajectory with the relearning scenario. No Go changes.
3. Boundary: change request that *sounds* small but crosses the model boundary ("make written grading stricter") — owner is the evaluator boundary + prompt/config, and verification needs tutor-harness comparison, not unit tests alone.

**Practice sketch:** produce/critique three-line plans; anti-plan diagnosis; owner/invariant/verification matching; reserved: fresh bounded requests (CLI review-timing display; new validation rule).

## Change log

Post-freeze changes, each forced by grounding evidence (Phase 2, same day). No structural changes: the node ladder, edge plan, and capabilities all survived grounding. All changes are claim revisions or worked-example repairs.

1. **first-contribution worked change replaced.** Draft proposed "persist the learner's current screen with every page report" — the pinned code already does this (`PageReport.ScreenIndex`, pkg/aristutor/types.go:501-513; logged at service.go:1548-1560). Replaced with an expressly hypothetical bounded change (persist how long the report's page was open) preserving the same plan shape. Verdict: conflict → corrected.
2. **anatomy boundary example generalized.** "Legacy `questions` field is not part of the schema" is true but the stronger grounded fact is that course JSON decoding rejects *any* unknown field (`DisallowUnknownFields`, pkg/aristutor/store.go:279-290). Example rewritten around strict decoding. Verdict: revise-then-cite.
3. **anatomy claim narrowed.** "Exactly one node carries `course-orientation`" — the loader does not enforce exactly-one; the tag's runtime meaning is frontier-selection priority (queue_selector.go:294-302, 346-359) plus a partition-validation exemption for a zero-problem orientation (graph.go:49-57, 113-134). Rewritten as convention + actual runtime semantics. Verdict: revise-then-cite.
4. **golden-path persistence step strengthened.** "Append event, then update projections" refined to the grounded mechanism: one SQLite transaction inserts the event row and recomputes projections by applying the event through the same `ApplyEvent` used for replay (sqlite_store.go:348-430; events.go:48). Verdict: revise-then-cite (stronger, more precise).
5. **golden-path boundary added.** Failed multiple-choice answers remain code-graded but may receive a model-generated Socratic hint (evaluator "code+model", service.go:1210-1235). Learner-need repair: distinguishes grading authority from feedback generation, a real confusion source.
6. **quantities made precise.** Mastery threshold is ≥80% (`correct*5 >= total*4`, events.go:270-271); review success additionally requires closed-book and a trailing satisfactory streak (events.go:339-351); remediation opens at 2 localized failures on one node+knowledge point (service.go:1832-1845) and escalates after 2 failed clean retests (events.go:306-317). Verdict: revise-then-cite.
7. **queue floor detail added.** Locally selected queues are themselves recorded as `queue_planned` events with provider `local-queue-selector` (service.go:344-386) — reinforces "everything is an event." Learner-need repair (supports the invariant the course teaches).
8. **content-pipeline example replaced with the live repo case.** `course-graphs/aristutor/` contains `aristutor-theory-and-practice-sol-u-v0.json` (loads) and `...-sol-u-v1.json` with the *same course ID* (skipped as a comparison iteration; would fail duplicate-ID loading if both loaded) — store.go:232-246, 61-83. Verdict: cited (better instance of the drafted claim).
9. **frontier scoped to the runtime path.** The queue path computes the frontier on the catalog-wide curriculum graph with qualified cross-course prerequisites (curriculum_graph.go:224-244; queue_selector.go:58). The per-course `Graph.KnowledgeFrontier` fallback to nearest-unmastered (graph.go:386-391) is not taught to avoid confusing the gate definition. Verdict: revise-then-cite (scope narrowed).
10. **review partition mechanism confirmed and named.** Review/remedy/retest work projects only `reserved_for_review: true` problems; lesson/diagnostic work only acquisition (`problemsForQueueItem`, service.go:848-866). Verdict: cited.

Output naming decision (structural packaging, not pedagogy): file `aristutor-onboarding-fable-xhigh-sol-u-v0.json` with course ID `aristutor-onboarding-fable-xhigh-v0`, following the existing `postgresql-tutorial-fable-xhigh-sol-u-v0.json` precedent, because only `*-sol-u-v0.json` files load from a directory that already contains one (store.go:232-246). Node IDs carry a `-fxv0` qualifier for catalog-wide uniqueness (curriculum_graph.go:66-71).

Phase 3 (authoring/audit) changes:

11. **Three transitive prerequisite edges removed after problems existed** (edges→review-scheduling, frontier→queue-and-planner, event-sourced-state→golden-path). Each duplicated a transitive path (linter warning); the dependency remains witnessed via the surviving paths, and targeted remediation is preserved through `key_prerequisites` on the dependent knowledge points.
12. **Retitles to clear the linter's conjunction heuristic** (commas/"and" in titles) — wording only, no capability or scope change (e.g., "Course truth II: gates, associations, and review credit" → "Course truth II: edge semantics").
13. **Three reserved-review problems rewritten after the copyability audit** (each was answerable by recalling one exposition sentence): anatomy's zero-problem-orientation case became an exemption-condition application (orientation *with* a one-sided bank); review's failure case became a two-learner success/failure schedule comparison; events' legacy-import case became a non-empty-table application. Same knowledge points, fresh evidence, reduced cues.
14. **Multiple-choice correct-answer positions rebalanced** (final spread A15 B15 C11 D11 across 52 items) to avoid a dominant position; choice texts swapped, content unchanged.
