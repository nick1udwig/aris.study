# [aris.study](https://aris.study)

[aris.study](https://aris.study) is an Aristotle-level tutor for everyone.

Inspired by [Math Academy](https://www.mathacademy.com), [aris.study](https://aris.study) combines learning science with the flexibility of LLMs to deliver a scalable, superhuman tutor.
- A deterministic kernel implements learner capability tracking, intelligently selects lesson order to maximize learning efficiency, serves reviews to optimize spaced repetition for maximal retention, and more,
- An append-only event log, tracking all user actions, allowing for replay and debugging (potentially live with an LLM tutor!),
- The simple frontend minimizes cognitive load and focuses learners on the material,
- A set of skills enable LLMs to produce high-quality, grounded course content from open source materials (textbooks, etc).

[aris.study](https://aris.study) was coded entirely by GPT-5.6-sol (mostly on max effort).

## Usage

```bash
export DATABASE_URL='postgres://aris_study:aris_study_development_only@127.0.0.1:5432/aris_study?sslmode=disable'
go run ./cmd/aris.study serve --auth-config /secure/path/auth.json --addr 127.0.0.1:8080 --courses ../courses/course-graphs --great-works ../courses/great-works
```

For local development, `docker compose up -d postgres` starts the database
described by that URL. The HTTP server requires PostgreSQL and never silently
falls back to a local database. See [`docs/postgresql.md`](docs/postgresql.md)
for production TLS, backups, integration tests, and SQLite cutover.

By default `serve` also:
- Serves the learner frontend source from `frontends/learn`,
- Idempotently installs every `*.bundle.json` below `../courses/great-works/`.

Pass `--great-works ''` to disable authored-bundle discovery, `--web-dir ''` to run an API-only backend, or `--web-dir frontends/learn/dist` after `npm run build:learn` to serve the optimized build.

`--secure-cookies` is required for HTTPS; omit for local dev.

Authentication is mandatory for learner data and mutations.
Copy `auth.example.json`, replace every blank token with a random secret; see also [`docs/authentication.md`](docs/authentication.md).
Learners may create a username/password account from the browser. Production
requires a live Stripe subscription at the advertised introductory price of
$10 per month before learner content is accessible. Development and staging
can either bypass billing or exercise Stripe test mode; see
[`docs/billing.md`](docs/billing.md).
Operational CLI requests read `ARIS_STUDY_TOKEN`.
Every mutation is durably idempotent.

The backend uses `codex app-server` by default for local development.
Select the OpenAI Responses API for a server deployment with `OPENAI_API_KEY=... --llm-provider openai`.
The same provider boundary covers Studio, scaffolding, and opt-in fresh-item generation.

Runtime problem-bank replenishment is opt-in because it can spend model tokens.
Enable it on `serve` (or `dev-serve`) and choose the exact authoring model and skill:

```bash
go run ./cmd/aris.study serve --auth-config /secure/path/auth.json --fresh-item-runtime --fresh-item-model gpt-5.6-sol --fresh-item-effort xhigh --fresh-item-skill course-graph-builder
```

Pass `--debug-ui` only for local course debugging; the server rejects it on a non-loopback listen address.
It enables the raw-page popover (including hidden answers and rubrics), adds scheduled-review timing, queue state, and **Review now** controls to the learner-state page, and adds a **Skip as correct** action to problem pages.


### CLI

The CLI is used for debugging and ops.
The debugging CLI mirrors the learner frontend routes.
Here are some examples:

```bash
go run ./cmd/aris.study courses
go run ./cmd/aris.study export-course the-math-academy-way --out /tmp/the-math-academy-way.json
go run ./cmd/aris.study validate-course --file ../courses/course-graphs/tmaw/skill-generated-sol-u-v0.json
go run ./cmd/aris.study validate-work --file ../courses/great-works/homer-the-iliad/homer-the-iliad.bundle.json
go run ./cmd/aris.study add-work --file ../courses/great-works/homer-the-iliad/homer-the-iliad.bundle.json
go run ./cmd/aris.study generate-items --course the-math-academy-way --release the-math-academy-way@0 --capability tutoring-challenge-core --model gpt-5.6-sol --skill course-graph-builder --count 2 --partition review --json-out /tmp/generated-items.json
go run ./cmd/aris.study create-learner ada "$PASSWORD_SHA256"
# Or hash a raw password in the CLI before sending it:
go run ./cmd/aris.study create-learner ada "$PASSWORD" --raw-password
go run ./cmd/aris.study frontier ada the-math-academy-way
go run ./cmd/aris.study generate-queue ada the-math-academy-way --seed 42 --max 3
go run ./cmd/aris.study status ada
go run ./cmd/aris.study events ada
go run ./cmd/aris.study help
```

Compare tutor behavior across models with a fixed, non-mutating trajectory:

```bash
go run ./cmd/aris.study tutor-harness --trajectory docs/tutor-trajectory.example.json --models gpt-5.6-sol,gpt-5.5 --effort medium --out /tmp/tutor-comparison.html
```


## Theory

The learning science built into [aris.study](https://aris.study) comes largely from [The Math Academy Way](https://www.justinmath.com/books).
To name a few principles that have been foundational:
- The entire framing of the problem: Bloom's 2-sigma, etc.,
- A talent-development approach to learning,
- Representation of a domain as a DAG,
- Scaffolding,
- Minimizing cognitive load,
- Spaced repetition,
- Automaticity,

On the other hand, we depart from Math Academy by embracing LLMs.
This allows us a few *big* advantages:
- Extend the domain, e.g., can now grade natural language problems,
- Access to a tutor with context on the specific lesson, examples, etc.,
- Reduce cost of producing course content by orders of magnitude.

TODO: write more here.


## Course graphs

Course graphs are loaded from JSON files in the sibling
[`courses`](../courses) repository.
These JSON files have been created using an LLM and a skill.
As of this writing (260721) the best courses come from Fable 5 using [the Claude course graph builder skill](../courses/skills/agent-first-course-graph-builder-claude).


## State model

Every submitted answer appends immutable criterion-level observations naming
- The exact course release,
- Capability,
- Activity/content version,
- Evaluator,
- Latency,
- Novelty,
- Retrieval delay, and
- Assistance cost.

Coached work cannot certify independent knowledge.
A fresh no-help task is required after assistance, and durable status requires delayed retrieval or transfer.

Evidence projects each capability through distinct `ready_to_layer`, `independently_confirmed`, `durable`, and `automatic` levels plus acquisition, retention, transfer, fluency,
independence, and confidence dimensions.

Mutable application data lives in PostgreSQL: the immutable event log,
criterion observations, queues, notes, sessions, problem attempts, tutor chats,
content reports, authentication and billing state, idempotency records, durable
jobs, and the transactional learner projection. Knowledge and review clocks
remain keyed by release-qualified capability. SQLite is retained only for
embedded tests and one-time legacy import.

Repeated localized failures create tracked remediation cases.
