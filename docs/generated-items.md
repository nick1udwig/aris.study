# Generated assessment items

Runtime generation uses the PostgreSQL database required by `serve`; see
[PostgreSQL operations](postgresql.md).

aris.study can expand a problem bank without weakening the capability or
evidence contract in two ways: an explicit offline publication command or an
opt-in runtime scheduler backed by durable jobs. In both modes, models propose
and review content while code owns targeting, approval, and publication.

## Offline operator command

Target one immutable course release and one local capability:

```sh
go run ./cmd/aris.study generate-items \
  --data .aris.study \
  --courses ../courses/course-graphs \
  --course the-math-academy-way \
  --release the-math-academy-way@0 \
  --capability tutoring-challenge-core \
  --count 2 \
  --partition review \
  --model gpt-5.6-sol \
  --review-model gpt-5.6-sol \
  --evaluator-model gpt-5.6-sol \
  --skill course-graph-builder \
  --json-out /tmp/generated-items.json
```

`--model` authors candidates. `--review-model` independently red-teams each
candidate and defaults to the author model. `--evaluator-model` runs the same
criterion-structured answer evaluator used by learner work and defaults to the
review model. Reasoning is separately configurable with `--effort`,
`--review-effort`, and `--evaluator-effort`.

`--cwd` defaults to the sibling `../courses` repository. `--skill` accepts a
name under `<cwd>/skills`, a skill directory, or an exact `SKILL.md` path. The
author receives the selected instructions and every
snapshotted referenced file: Codex reads a temporary materialized workspace,
while a remote API receives the files explicitly as model context. Provenance
records the skill name and path plus a
SHA-256 over its regular policy files (excluding standard VCS, dependency, and
bytecode-cache directories), so a changed reference is a different authoring
policy. Skill trees containing symlinks are rejected.

The selected skill's regular files are snapshotted, and the snapshot is
materialized for the authoring agent. A queued job therefore uses the same
referenced policy files after a restart even if the source skill directory has
since changed.

The command exits unsuccessfully when it cannot approve the requested count in
`--max-rounds`. Its JSON report still describes every candidate considered in
that run. Full prompts, answers, rubrics, and model output are sensitive
content-authoring artifacts; store report files and the adjunct database
accordingly.

## Runtime scheduling and worker

Runtime generation is disabled by default. Enable it when starting the server:

```sh
go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --fresh-item-runtime \
  --fresh-item-model gpt-5.6-sol \
  --fresh-item-effort xhigh \
  --fresh-item-review-model gpt-5.6-sol \
  --fresh-item-review-effort high \
  --fresh-item-evaluator-model gpt-5.6-sol \
  --fresh-item-evaluator-effort medium \
  --fresh-item-skill course-graph-builder \
  --fresh-item-minimum 2 \
  --fresh-item-batch 2
```

The runtime path is intentionally split at the request boundary:

1. Loading work, submitting an answer, or using the contextual tutor counts
   unexposed problems in the relevant acquisition or review partition.
2. Below `--fresh-item-minimum`, the request inserts or reuses one durable job
   for the exact course release, capability, and partition. This step makes no
   authoring model call and does not delay the learner.
3. The server worker claims the job with a lease and fencing token, then runs
   authoring, independent review, and adversarial answer evaluation in the
   background. Failed attempts use bounded backoff and become terminal after
   `--fresh-item-max-attempts`.
4. Approved adjuncts enter future course reads immediately. A queue item stores
   the exact problem IDs first served, so publication cannot reshuffle or add a
   problem to an attempt already in progress; a later queue receives the fresh
   case.

Concurrent learners and tutor calls deduplicate against the same active job.
The job is capability-scoped, not learner-scoped: no learner profile, answer,
or chat text is sent to the item author or reviewer. The tutor response may
include `content_supply` status so a client can explain that replenishment was
queued without pretending the new content is already available.

Content and system administrators can explicitly enqueue and inspect jobs:

```sh
curl -X POST http://127.0.0.1:8080/admin/fresh-item-jobs \
  -H "Authorization: Bearer $ARIS_STUDY_TOKEN" \
  -H "Idempotency-Key: replenish-active-learning-review" \
  -H 'Content-Type: application/json' \
  -d '{"target":{"course_id":"the-math-academy-way","release_id":"the-math-academy-way@0","capability_id":"tutoring-challenge-core"},"partition":"review","count":2}'

curl -H "Authorization: Bearer $ARIS_STUDY_TOKEN" \
  'http://127.0.0.1:8080/admin/fresh-item-jobs?course=the-math-academy-way&status=queued'
```

`GET /admin/fresh-item-jobs/{id}` returns the durable state and validation
report. Private skill instructions and snapshotted files are never returned by
the job API.

## Approval contract

The current contract generates written-response items only. A candidate is
approved only when all three gates pass:

1. Code checks identity, shape, exact criterion IDs, standalone wording,
   common instruction-injection and answer-leak patterns, and shingle-based
   novelty against exposition, worked examples, authored problems, and earlier
   generated items.
2. A fresh model thread reviews correctness, ambiguity, rubric alignment,
   criterion coverage, novelty, leakage, and safety. It must also produce a
   materially different valid answer and plausible near misses that cover
   every criterion.
3. The configured answer evaluator must confidently accept the calibration
   answer and alternate answer, and confidently reject every named criterion
   in the near misses.

The authoring skill is not supplied to the independent reviewer. Curriculum
and candidate strings are marked as inert data in both roles. The models can
propose and criticize content, but code owns exact targeting, IDs, publication,
and the final gate.

## Storage and runtime behavior

Every candidate receives a deterministic `gen-...` ID and content hash derived
from its exact capability, partition, prompt, rubric, and calibration answer.
The PostgreSQL `generated_items` registry is append-only. It stores the author,
reviewer, evaluator and skill provenance; validation results; model traces; and
approval or rejection outcome. Re-publishing an ID or mutating its content is
an error. PostgreSQL also stores `fresh_item_jobs`, including the exact
model/effort configuration and private skill snapshot needed to resume safely.
The standalone `generate-items` command publishes to PostgreSQL when
`DATABASE_URL` is set; without it, the command remains an isolated offline
SQLite authoring workflow.

Only approved rows for the currently loaded exact release are hydrated into a
course at read time. They do not modify graph JSON, capability criteria,
prerequisite edges, evidence policy, or historical observations. Rejected rows
never reach learners and cannot create evidence.

Approved acquisition items join the acquisition partition. Approved review
items are withheld from lessons. Existing queue selection then supplies the
normal learning behavior without another model decision: unused cases are
preferred, completed cases rotate to the back, and each served item keeps its
own frozen problem set and stable per-problem content version. This makes a
newly approved review item genuinely fresh evidence on a later attempt while
preserving the same assistance, independence, retention, transfer, and
confidence rules as authored content.

Generation is intentionally capability-scoped rather than learner-scoped. No
learner profile, history, answer, or chat is sent to the author or reviewer.
Personalization decides when a learner needs a fresh case; content publication
decides whether that case is safe and valid for anyone studying the release.
