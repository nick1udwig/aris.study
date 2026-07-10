# Aristutor

Aristutor is an MVP backend and CLI for an agentic tutor.

The current implementation focuses on:

- graph-backed course truth
- event-sourced learner state
- knowledge-frontier computation
- spaced-review bookkeeping with implicit encompassing credit
- a Codex app-server planner boundary for lesson-queue decisions
- a CLI and graph viewer for exercising and debugging backend data

## Frontends

Frontend applications are isolated npm workspaces under `frontends/`. Install
their dependencies once from the repository root:

```sh
npm install
```

The graph viewer is available through named root commands:

```sh
npm run dev:view-graph
npm run build:view-graph
npm run serve:view-graph
```

`npm run build` builds every frontend workspace. See `frontends/README.md` for
the application layout and conventions for adding another frontend.

## Run

```sh
go run ./cmd/aristutor serve --addr 127.0.0.1:8080
```

The backend uses `codex app-server` for queue planning. If the local sandbox
cannot write Codex state under `~/.codex`, run the server with the necessary
local permissions.

## CLI

```sh
go run ./cmd/aristutor courses
go run ./cmd/aristutor export-course tmaw --out course-graphs/tmaw/builtin-baseline.json
go run ./cmd/aristutor validate-course --file course-graphs/tmaw/skill-generated-v2.json
go run ./cmd/aristutor compare-courses course-graphs/tmaw/builtin-baseline.json course-graphs/tmaw/skill-generated-v2.json
go run ./cmd/aristutor create-learner ada
go run ./cmd/aristutor frontier ada tmaw
go run ./cmd/aristutor generate-queue ada tmaw --seed 42 --max 3
go run ./cmd/aristutor complete ada tmaw active-learning --correct 2 --total 2
go run ./cmd/aristutor status ada
go run ./cmd/aristutor events ada
```

Use `--api http://host:port` on endpoint-backed commands when the backend is
not running on `http://127.0.0.1:8080`.

## Course Seed

The built-in `tmaw` course is a graphified, paraphrased course derived from
`the-math-academy-way.md`. It encodes small lessons, knowledge points, directed
prerequisites, associations, and encompassing edges for review compression.

Course graph authoring is documented in `docs/course-graph-authoring.md`. The
project skill at `skills/course-graph-builder` defines the repeatable workflow
for converting textbooks, notes, and other course resources into Aristutor
course graphs.

The first ingestion comparison artifacts live under `course-graphs/tmaw`:
`builtin-baseline.json` is exported from the built-in Go seed,
`skill-generated.json` is the first pass generated from
`the-math-academy-way.md`, and `skill-generated-v2.json` is a second pass after
tightening the problem-quality rules.

## State Model

Learner profiles are projections over `.aristutor/events.jsonl`. The log is the
source of truth so a learner state at a point in time can be reconstructed for
debugging.
