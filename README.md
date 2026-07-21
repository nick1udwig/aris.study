# aris.study

aris.study is an MVP backend and CLI for an agentic tutor.

The current implementation focuses on:

- graph-backed course truth
- event-sourced learner state
- release-qualified capability evidence with separate acquisition, retention,
  transfer, fluency, independence, and confidence projections
- learner-wide, goal- and time-conditioned Today planning with inspectable
  alternatives, knowledge map, placement report, debrief, and weekly outlook
- generic bounded learning workspaces plus a six-stage Studio cycle with
  separate guidance and blind-assessment agents
- rights-cleared Great Works guides with spoiler-bounded reading, Unicode-safe
  anchored annotation, delayed closed-book retrieval, and reading recommendations
- preregistered presentation studies, aggregate learning-outcome analysis,
  assessor evaluation, and versioned pilot/broad launch gates
- capability-frontier computation with explicit prerequisite levels
- capability review clocks with weighted encompassing practice
- deterministic urgency/cost review-set compression across due capabilities
- contract-constrained fresh written-item generation with independent review,
  adversarial evaluator checks, immutable model/skill provenance, and optional
  asynchronous runtime replenishment
- one release-qualified edge model for local and cross-course relationships
- a provider-neutral LLM boundary with Codex and OpenAI Responses backends
- a CLI and graph viewer for exercising and debugging backend data

## Frontends

Frontend applications are isolated npm workspaces under `frontends/`. Install
their dependencies once from the repository root:

```sh
npm install
```

The learner app is served directly by the backend at `http://127.0.0.1:8080`.
For frontend development with hot reload, automatic Go recompilation, and
backend restart, run:

```sh
go run ./cmd/aris.study dev-serve \
  --addr 127.0.0.1:8080 \
  --debug-ui \
  --auth-config /secure/path/auth.json
```

Open `http://127.0.0.1:5173`. Vite hot-reloads frontend edits and proxies API
calls to the backend; the supervisor recompiles and restarts the backend when
Go files, `go.mod`, `go.sum`, course graph JSON, or Great Works bundle JSON
change. All normal `serve` flags, including custom `--courses` and
`--great-works` directories, are forwarded and watched.
The course toolbar links directly to the active course in the graph viewer at
`http://127.0.0.1:5174`; its **Back to course** button restores that course in
the learner app.

The graph viewer remains available through named root commands:

```sh
npm run dev:view-graph
npm run build:view-graph
npm run serve:view-graph
```

`npm run build` builds every frontend workspace. See `frontends/README.md` for
the application layout and conventions for adding another frontend.

Lesson, example, problem, evaluation, and tutor text support sanitized
GitHub-flavored Markdown. Use `$...$` for inline TeX, `$$...$$` on their own
lines for display equations, and fenced Markdown blocks for code. Page reports
from the learner toolbar are persisted with their course, node, knowledge-point,
problem, queue, and screen context and are also logged at `ERROR` level.

Course graphs may declare image, video, audio, and sandboxed interactive files
stored beside the graph and attach them to lessons, worked examples, or
problems. The schema and accessibility rules are documented in the course graph
builder reference.

## Run

```sh
go run ./cmd/aris.study serve \
  --addr 127.0.0.1:8080 \
  --courses course-graphs \
  --great-works great-works \
  --auth-config /secure/path/auth.json
```

By default `serve` also serves the learner frontend source from
`frontends/learn` and idempotently installs every `*.bundle.json` below
`great-works/` alongside the built-in Iliad example. Pass `--great-works ''`
to disable authored-bundle discovery, `--web-dir ''` to run an API-only
backend, or `--web-dir frontends/learn/dist` after `npm run build:learn` to
serve the optimized build. A non-loopback listen address requires
`--secure-cookies`; omit it only for loopback HTTP development.

Authentication is mandatory for learner data and mutations. Copy
`auth.example.json`, replace every blank token with a random secret of at least
32 bytes (or a `token_sha256` digest), and see
[`docs/authentication.md`](docs/authentication.md). Learners sign in with a
backend-created username and password; the browser keeps an opaque session in
an HttpOnly cookie. Operational CLI requests read `ARIS_STUDY_TOKEN`. Every
mutation is durably idempotent.
The learner-facing planning policy and endpoints are documented in
[`docs/learning-product.md`](docs/learning-product.md).
Studio and Great Works are documented in [`docs/studio.md`](docs/studio.md) and
[`docs/great-works.md`](docs/great-works.md). Evaluation, controlled studies,
and deployment thresholds are documented in
[`docs/evaluation-and-launch.md`](docs/evaluation-and-launch.md).

The backend uses `codex app-server` by default for local development. Queue
population uses `--model gpt-5.6-sol --effort xhigh`; tutor chat and written
answer evaluation use `--tutor-model gpt-5.6-sol --tutor-effort medium`.
Formative reading feedback uses `--reading-feedback-effort low` and skips the
unneeded learner-context tool round. Debug logs include backend phase timings;
see the latency notes in [`docs/llm-backends.md`](docs/llm-backends.md).
Select the OpenAI Responses API for a server deployment with
`OPENAI_API_KEY=... --llm-provider openai`. The same provider boundary covers
Studio, scaffolding, and opt-in fresh-item generation. Configuration, retention,
retry, tool-call, tracing, and extension details are in
[`docs/llm-backends.md`](docs/llm-backends.md). If the local Codex sandbox
cannot write state under `~/.codex`, run the default development backend with
the necessary local permissions.

Runtime problem-bank replenishment is opt-in because it can spend model tokens.
Enable it on `serve` (or `dev-serve`) and choose the exact authoring model and
skill:

```sh
go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --fresh-item-runtime \
  --fresh-item-model gpt-5.6-sol \
  --fresh-item-effort xhigh \
  --fresh-item-skill course-graph-builder
```

`--fresh-item-review-model`, `--fresh-item-review-effort`,
`--fresh-item-evaluator-model`, and `--fresh-item-evaluator-effort` can isolate
the independent gates. Learner and tutor requests only enqueue durable,
capability-scoped work; the server's leased background worker performs every
author, reviewer, and evaluator model call. See
[`docs/generated-items.md`](docs/generated-items.md).

Pass `--debug-ui` only for local course debugging; the server rejects it on a
non-loopback listen address. It enables the raw-page
popover (including hidden answers and rubrics), adds scheduled-review timing,
queue state, and **Review now** controls to the learner-state page, and adds a
**Skip as correct** action to problem pages. The skip records a code-only debug
attempt and advances without calling a model. It also starts the development
graph viewer and adds the course-toolbar round trip described above. These
routes return 404 when debug mode is off.

## CLI

```sh
go run ./cmd/aris.study courses
go run ./cmd/aris.study export-course the-math-academy-way --out /tmp/the-math-academy-way.json
go run ./cmd/aris.study validate-course --file course-graphs/tmaw/skill-generated-sol-u-v0.json
go run ./cmd/aris.study validate-work --file great-works/example-iliad/example-iliad.bundle.json
go run ./cmd/aris.study add-work --file great-works/example-iliad/example-iliad.bundle.json
go run ./cmd/aris.study generate-items \
  --course the-math-academy-way \
  --release the-math-academy-way@0 \
  --capability tutoring-challenge-core \
  --model gpt-5.6-sol \
  --skill course-graph-builder \
  --count 2 --partition review \
  --json-out /tmp/generated-items.json
go run ./cmd/aris.study create-learner ada "$PASSWORD_SHA256"
# Or hash a raw password in the CLI before sending it:
go run ./cmd/aris.study create-learner ada "$PASSWORD" --raw-password
go run ./cmd/aris.study frontier ada the-math-academy-way
go run ./cmd/aris.study generate-queue ada the-math-academy-way --seed 42 --max 3
go run ./cmd/aris.study status ada
go run ./cmd/aris.study events ada
go run ./cmd/aris.study help
```

The debugging CLI mirrors the learner frontend routes. In addition to the
interactive `work` command, it exposes `runtime-config`, `catalog`,
`diagnostic`, `progress`, `answer`, `finish`, `ask`, `ask-general`,
`report-page`, `media`, `debug-node`, `debug-review`, and
`debug-skip-problem`. Interactive reviews and remediation are problem-only;
`ref` opens the source material and records `looked_up`, `report` files a
contextual content report, and `debug-skip` uses the same debug-only endpoint
as the browser. Run the backend with `--debug-ui` for the `debug-*` operations.

`generate-items` is the explicit offline content operation, not learner chat. It requires
an exact course release and capability, accepts explicit author, reviewer, and
evaluator models, and resolves `--skill` from a skill name, directory, or
`SKILL.md`. Only independently approved, evaluator-tested items enter the
runtime problem bank. See [`docs/generated-items.md`](docs/generated-items.md).

Compare tutor behavior across models with a fixed, non-mutating trajectory:

```sh
go run ./cmd/aris.study tutor-harness \
  --trajectory docs/tutor-trajectory.example.json \
  --models gpt-5.6-sol,gpt-5.5 \
  --effort medium \
  --out /tmp/tutor-comparison.html
```

See `docs/tutor-harness.md` for the trajectory format and report contents.

Exercise the complete learner workflow without starting a model or binding a
server port:

```sh
go run ./cmd/aris.study learner-trajectory \
  --file trajectories/learners/strong-latin.json \
  --json-out /tmp/strong-latin-report.json
```

Nine checked-in strong, medium, and weak scenarios drive the production HTTP
handler and SQLite projection across Latin, algebra, LLVM, compiler design,
aris.study internals, and the Math Academy Way. They cover successful and failed
placement, written-only grading, multi-point lessons, contextual problem
reports, media, reference-assisted and closed-book review, prerequisite
relearning, direct retest, recovery, and escalation. See
[`docs/learner-trajectories.md`](docs/learner-trajectories.md) for the format,
live-server mode, and all supported actions.

Use `--api http://host:port` on endpoint-backed commands when the backend is
not running on `http://127.0.0.1:8080`.

## Course Graphs

There are no built-in or pre-installed courses. The checked-in runtime catalog
is frozen by `course-graphs/catalog-manifest.json`; each release names exact
graph and source-map hashes. Managed catalogs reject in-place graph writes.
Catalogs without a manifest retain recursive discovery for local development
and tests. Every loaded graph must still use schema v3 with an explicit
release ID, authored capability criteria/evidence policies, capability edges,
and lesson activities; there is no runtime old-format path. Convert pre-v3
authored catalogs once with
`skills/convert-course-graphs`.

Generated `*-sol-u-v0.json` files are the canonical graphs in a directory. If
one or more are present, comparison iterations in that same directory are not
loaded. Source-map sidecars and the `builtin-baseline.json` comparison artifact are
never catalog entries. Duplicate course IDs fail loading with both source paths
in the error instead of silently overriding one graph.

Course graph authoring is documented in `docs/course-graph-authoring.md`. The
project skill at `skills/course-graph-builder` defines the repeatable workflow
for converting textbooks, notes, and other course resources into aris.study
course graphs and is the normative publication workflow. Run
`python3 scripts/verify_catalog.py` before publishing content.

Older ingestion comparison artifacts can live under
`historical-course-graphs/`; that directory is not part of runtime discovery.

## State Model

Every submitted answer appends immutable criterion-level observations naming
the exact course release, capability, activity/content version, evaluator,
latency, novelty, retrieval delay, and assistance cost. Coached work remains
visible but cannot certify independent knowledge; ambiguous, abstained, direct
unscoped, and debug-skip observations are ineligible. A fresh no-help task is
required after assistance, and durable status requires delayed retrieval or
transfer. `GET /learners/{learner}/evidence` exposes the audit trail within the
same tenant authorization boundary as the learner profile.

There is no persisted lesson-node mastery. Evidence projects each capability
through distinct `ready_to_layer`, `independently_confirmed`, `durable`, and
`automatic` levels plus acquisition, retention, transfer, fluency,
independence, and confidence dimensions. Nodes are presentation-only roll-ups.
Diagnostic placement is stored separately as an expiring hypothesis: it can
open an acquisition frontier, but cannot certify a higher capability level or
masquerade as assessment evidence. Direct evidence supersedes the hypothesis.

Learner data lives in `.aris.study/aris.study.db`. SQLite stores the immutable
event log, criterion observations, queues, notes, sessions, problem attempts,
tutor chats, content reports, and a transactional learner projection whose
knowledge and review clocks are keyed by release-qualified capability.
Repeated localized failures create tracked remediation cases
whose prerequisite work and target retest are prioritized by the deterministic
queue selector. A failed lesson or retest closes its queue-scoped attempt so a
retry cannot inherit completed problems or cumulative scoring evidence; open
remediation interrupts unrelated queued work. References, tutor dialogue, and
emitted hints are recorded against the active attempt and change what can
count as independent retrieval. Escalated remediation has an owned,
tenant-authorized resolution route instead of a terminal dead end. If an old
`.aris.study/events.jsonl` exists and the SQL event table is empty, it is
imported automatically and left untouched as a backup.

The `content_quality_signals` SQL view unifies tutor chats and reported errors,
and attempts, chats, and reports carry content-version fingerprints for clean
before/after comparisons. `content-analytics`, `content-signals`, and
`content-report` expose aggregate quality flags and the report triage lifecycle.
Review timing, remediation, the non-LLM queue floor, asynchronous replenishment,
analytics, and the PostgreSQL migration boundary are documented in
[`docs/learner-state.md`](docs/learner-state.md).

Run the complete commit-level learning-system gate locally with:

```sh
npx playwright install chromium
scripts/verify_learning_os.sh /tmp/aris-study-verification.json
```

It runs Go tests and vet, frontend tests and builds, immutable catalog checks,
all checked-in learner trajectories, and the Playwright Studio/Reading Room
regressions before writing a launch-attestation payload.
