# LLM backends

The `serve` examples assume `DATABASE_URL` is configured as described in
[PostgreSQL operations](postgresql.md).

aris.study separates learning roles from model transport. Queue planning,
tutoring, written-answer evaluation, Studio guidance, blind assessment, problem
scaffolding, and fresh-item generation issue the same provider-neutral request.
The selected backend owns authentication, transport, retries, structured output,
function-call continuation, and provider trace IDs.

Two backends are currently available:

- `codex` (the default) starts an ephemeral, read-only `codex app-server`
  thread for each request. This remains the convenient local-development path.
- `openai` calls the OpenAI Responses API over HTTPS. It is suitable for a
  server that should not depend on an installed or logged-in Codex CLI.

## Latency

The default local Codex backend is optimized for convenience rather than the
lowest round-trip latency: every request starts and initializes a new
`codex app-server`, creates a thread, and waits for the complete model turn
before returning text to the browser. Model inference is normally the largest
part of the delay, but process startup and full-response buffering add avoidable
overhead.

Debug logs report `process_start`, `initialize`, `thread_start`, and
`model_turn` timings for Codex requests. OpenAI Responses logs report each
round separately. These timings distinguish transport/startup delay from model
generation and from an extra tool-call round.

Reading feedback defaults to `--reading-feedback-effort low` and receives its
already-authorized reading context directly, so it does not expose the optional
learner-context tool. Other tutor and evaluation requests continue to use
`--tutor-effort medium` by default. Both settings are configurable:

```sh
go run ./cmd/aris.study serve \
  --tutor-effort medium \
  --reading-feedback-effort low
```

For a deployed server, the direct `openai` backend avoids the per-request local
Codex process startup. Both current transports return a completed response;
token streaming is not yet exposed by the HTTP API or learner UI.

Codex dynamic tool execution is application-bounded as well as provider-bounded.
`--codex-max-tool-calls` defaults to 8 calls in one model turn; exceeding the
limit aborts the ephemeral app-server process. Application metadata is sent in
the app-server's Responses API client-metadata field. Because app-server does
not expose a top-level `safety_identifier` parameter, the same stable hashed
identifier is carried there as `aris_study_safety_identifier` instead of being
silently discarded.

## OpenAI configuration

Set the API key in the server environment, then select the backend:

```sh
export OPENAI_API_KEY='...'

go run ./cmd/aris.study serve \
  --llm-provider openai \
  --model gpt-5.6-sol \
  --tutor-model gpt-5.6-sol \
  --auth-config /secure/path/auth.json
```

The key has no command-line flag, is never logged, and is never included in an
`AgentTrace`. The optional settings are:

- `--openai-base-url`, defaulting to `OPENAI_BASE_URL` and then
  `https://api.openai.com/v1`;
- `--openai-organization`, defaulting to `OPENAI_ORG_ID`;
- `--openai-project`, defaulting to `OPENAI_PROJECT_ID`;
- `--openai-timeout`, defaulting to 10 minutes per HTTP request;
- `--openai-max-retries`, defaulting to 2 retries after the initial request;
  and
- `--openai-max-tool-rounds`, defaulting to 8 application-side function-call
  continuations.

`--openai-base-url` may target a gateway that implements the OpenAI Responses
API contract. A Chat Completions-compatible endpoint is not sufficient because
aris.study relies on Responses output items, `text.format` JSON schemas, and
`function_call_output` continuation.

The same provider flags work with `generate-items` and `tutor-harness`:

```sh
OPENAI_API_KEY='...' go run ./cmd/aris.study generate-items \
  --llm-provider openai \
  --course the-math-academy-way \
  --release the-math-academy-way@0 \
  --capability tutoring-challenge-core \
  --model gpt-5.6-sol \
  --skill course-graph-builder
```

## Responses behavior

OpenAI calls use `store: false`. This is a request-level storage control, not a
substitute for an organization or project's retention configuration; review
OpenAI's [data controls](https://developers.openai.com/api/docs/guides/your-data)
before sending production learner data. When a model calls
`inspect_learning_context`, the backend executes the learner-scoped function in
the application, replays every returned Responses output item (including
encrypted reasoning), appends the matching `function_call_output`, and calls
Responses again until it receives a final message. Tool calls are serial and
bounded.

Planner, evaluator, general-tutor, Studio, scaffold, and generated-item results
use strict `text.format` JSON schemas. Function arguments retain application
validation because the learner-context tool has optional fields that are not a
strict-function schema.

HTTP connection failures and statuses 408, 409, 429, and 5xx use bounded
exponential backoff with jitter. `Retry-After` and `retry-after-ms` take
precedence. Authentication, permission, validation, and other non-transient
4xx responses fail immediately. Provider error values retain the OpenAI
`x-request-id` but never credentials.

For learner-associated calls, the API receives a stable SHA-256-derived
`safety_identifier`, not the learner ID. Locally persisted `AgentTrace` values
use:

- `provider`: `openai-responses`;
- `thread_id`: the final Responses `resp_...` ID; and
- `turn_id`: the final HTTP `x-request-id`.

As before, prompts and final model output are persisted locally for audit. They
can contain learner or assessment data and must be protected accordingly.

## Workspace and skill context

Fresh-item authors receive the same immutable skill snapshot under either
backend. Codex gets a temporary materialized directory and can read referenced
files locally. A remote provider receives every snapshotted file explicitly in
the request; it is never expected to infer repository state or read a server
path. The independent item reviewer does not receive the authoring skill.

## Adding another provider

Implement `arisstudy.LLMBackend` in `pkg/arisstudy`. Its `Generate` method must
support plain text, strict structured output, application tools, trace IDs, and
explicit workspace files. Then register the provider name in the small CLI
factory in `cmd/aris.study/llm_backend.go`. No planner, tutor, evaluator, Studio,
or content-generation policy should move into the transport adapter.

The OpenAI implementation follows the official
[Responses API](https://developers.openai.com/api/docs/guides/migrate-to-responses),
[function-calling flow](https://developers.openai.com/api/docs/guides/function-calling#the-tool-calling-flow),
and [Structured Outputs](https://developers.openai.com/api/docs/guides/structured-outputs)
contracts.
