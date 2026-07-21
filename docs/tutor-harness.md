# Tutor model comparison harness

The harness replays one fixed trajectory against one or more models on the
selected LLM backend without writing learner events. It produces:

- a self-contained, system-light/dark HTML report with model outputs aligned side by side;
- a JSON report for programmatic diffs;
- the exact generated prompt, raw model output, thread ID, evaluator verdict, feedback, hint, and error for every step.

Run the checked-in example:

```sh
go run ./cmd/aris.study tutor-harness \
  --trajectory docs/tutor-trajectory.example.json \
  --models gpt-5.6-sol,gpt-5.5 \
  --effort medium \
  --out /tmp/tutor-comparison.html
```

The command writes `/tmp/tutor-comparison.html` and `/tmp/tutor-comparison.json`. Use `--json-out` to choose a different JSON path, `--courses` to select another graph root, and `--timeout` to change the overall run limit. Add `--validate-only` to check every course, node, screen, knowledge-point, and problem reference without calling a model.

## Trajectory format

Each trajectory names one course and contains an ordered `steps` array. Step IDs must be unique.

- `ask` replays lesson/example tutor chat. It requires `node_id`, a non-problem `screen_index`, and `text`.
- `general_ask` asks against the trajectory course catalog and requires `text`.
- `answer` exercises written-answer grading and Socratic redirection. It requires `node_id`, `knowledge_point_id`, `problem_id`, and the learner answer in `text`.

An optional full `learner` object can snapshot capability state, placement
hypotheses, activity progress, queues, interests, and metadata. An optional
`events` array supplies recent, learner-scoped application history. Each event
must name the trajectory learner and may only refer to the trajectory course in
this single-course harness. Otherwise the harness uses an empty learner profile
with `learner_id` (or `harness-learner`). Keeping these snapshots inside the
trajectory makes comparisons reproducible.

For `ask` and `general_ask`, that fixture is bound to the same read-only
`inspect_learning_context` dynamic tool used in the application. The model can
select a profile section, course history, frontier, progress, planning, recent
events, catalog, or problem-free course content on demand. None of those full
projections is embedded in the exact initial prompt shown in the report, and a
single report timestamp is used for every model's snapshot.

The harness deliberately calls the same prompt builders and provider-neutral
tutor/evaluator implementations as the application. Use `--llm-provider
openai` with `OPENAI_API_KEY` to exercise Responses instead of the default Codex
app-server backend. It does not call learner HTTP endpoints or write learner
events to `.aris.study/aris.study.db`.

Reports contain unredacted course context, rubrics, sample answers, prompts, and model output. Treat them as debugging artifacts rather than learner-facing pages.
