# Learner trajectories

The learner-trajectory runner drives the same HTTP handler as the browser. It
is an integration and debugging harness for learner state, queue policy,
diagnostics, answer evidence, review scheduling, remediation, tutoring,
content reports, analytics, debug controls, and media delivery. It is separate
from `tutor-harness`, which compares model answers without mutating learner
state.

## Run a trajectory

Embedded mode needs no server or model process. It creates a temporary SQLite
database, enables debug routes, uses deterministic planner/evaluator/tutor
adapters, and dispatches HTTP requests through the production router without
opening a network port:

```sh
go run ./cmd/aris.study learner-trajectory \
  --file trajectories/learners/strong-latin.json \
  --json-out /tmp/strong-latin-report.json
```

Pass `--keep-data` to retain the temporary database, or `--data DIR` to use a
specific directory. Pass `--validate-only` to check the JSON format without
running it.

To exercise an already-running backend, including its real planner, written
answer evaluator, and tutor, pass `--api`. The server must use `--debug-ui`
because correct-answer lookup, forced review, and debug skip are explicit
trajectory tools:

```sh
go run ./cmd/aris.study learner-trajectory \
  --file trajectories/learners/medium-compiler.json \
  --api http://127.0.0.1:8080 \
  --learner medium-compiler-run-2
```

The `--learner` override prevents collisions when a trajectory is run against
persistent data. To begin from an existing learner with a known frontier,
omit `create_learner` from a custom trajectory and use that learner ID.

Run the checked-in suite with:

```sh
for trajectory in trajectories/learners/*.json; do
  go run ./cmd/aris.study learner-trajectory --file "$trajectory"
done
```

## Included scenarios

- `strong-latin.json` verifies a known Latin frontier, completes a three-item
  placement diagnostic and verifies that placement created hypotheses rather
  than knowledge evidence. It then establishes capability evidence in
  closed-book work and contrasts that with later reference-assisted practice.
- `medium-compiler.json` completes a coached acquisition activity without
  claiming readiness, establishes the capability on a fresh closed-book
  retrieval, and verifies that later assisted practice is not misclassified as
  independent evidence.
- `weak-math-academy-recovery.json` repeatedly fails an early target, retrieves
  its authored key prerequisite, and exhausts the authored retest bank. It
  verifies that correct repetition of exposed items cannot fake recovery and
  that the case remains open for genuinely fresh evidence. It also fetches a
  real course media asset.
- `weak-math-academy-escalation.json` follows the same localized remediation
  path but fails two clean retests, proving that the durable case escalates
  instead of cycling forever.
- `strong-algebra-written-media.json` follows a two-root algebra frontier using
  written-only evaluation, verifies node-scoped visual media, reports a
  problem page with its exact screen context, and completes closed-book review.
- `weak-llvm-placement-recovery.json` fails four adaptive diagnostic items,
  asserts that no synthetic capability evidence was awarded, completes a
  coached root activity after recoverable mistakes, and establishes the root
  capability only on a subsequent clean retrieval.
- `medium-latin-multi-kp.json` reaches a three-knowledge-point, six-problem
  consonant lesson, passes after initial errors, establishes closed-book
  retrieval evidence, and then records reference-assisted practice separately.
- `weak-aris-study-direct-retest.json` opens a remediation case whose target has
  no authored key prerequisites and verifies that the next intervention is an
  immediate target retest rather than an empty or unrelated queue.
- `weak-math-academy-remedy-relearning.json` fails retrieval of a ready
  prerequisite capability and verifies the recovery-required instructional
  remediation. Repeating exposed acquisition items completes the relearning
  activity but leaves the capability and remediation case awaiting a fresh
  confirmation task.

The strong, medium, and weak labels describe deterministic answer behavior,
not a psychometric learner model. `wrong_attempts` adds deliberate misses to
the first problem before the correct response. On a two-problem activity, four
misses produce a 2/6 attempt record, below the activity-completion threshold
despite both problems eventually being answered. The answer events still
retain their exact criterion evidence. `duration_ms` supplies fluency evidence.

## Format

A trajectory is strict JSON; unknown fields are rejected.

```json
{
  "version": 1,
  "name": "Example",
  "description": "What this run proves",
  "learner_id": "trajectory-example",
  "course_id": "the-math-academy-way",
  "steps": [
    {"id": "create", "action": "create_learner"},
    {
      "id": "frontier",
      "action": "assert_frontier",
      "frontier_includes": ["tutoring-challenge"]
    },
    {
      "id": "struggle",
      "action": "complete_until",
      "node_id": "individualized-talent-development",
      "wrong_attempts": 4,
      "max_work_items": 10
    }
  ]
}
```

Supported actions are:

- frontend discovery: `runtime_config`, `catalog`, and `fetch_media`;
- learner setup and planning: `create_learner`, `assert_frontier`,
  `generate_queue`, and `start_diagnostic`;
- work: `complete_next` and `complete_until`; both traverse lesson pages,
  persist screen progress, submit attempts, and finish through HTTP;
- support and feedback: `ask_course`, `ask_general`, and `report_current`;
- debug parity: `debug_node` and `debug_review`; `complete_*` also accepts
  `answer_mode: "debug_skip"`;
- state and feedback-loop assertions: `assert_profile`, `assert_events`,
  `assert_analytics`, and `assert_signals`.

`complete_next` accepts `repeat`, `wrong_attempts`, `looked_up`, `duration_ms`,
and `answer_mode`. `complete_until` also accepts `node_id`, `max_work_items`,
and `prelude_wrong_attempts`. The node aliases `$last_work` and
`$last_completed` can be used by debug and assertion steps; `$first` selects
the first declared course media asset. Work steps can assert
`expected_work_type`, `expected_node_id`, `expected_media_asset`, and whether
the item has an `expected_remediation` case before mutating state. Profile
assertions support minimum or maximum ready-capability counts, minimum placement
hypotheses, remediation status, prerequisite count, and retest count.

Each run prints one PASS/FAIL line per step. `--json-out` records timings,
summaries, the failure point, and the final learner profile for later analysis.
The embedded adapters intentionally make model behavior predictable; use the
live `--api` mode or `tutor-harness` when model quality is the subject of the
test.
