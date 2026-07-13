# Tutor model comparison harness

The harness replays one fixed trajectory against one or more Codex tutor models without writing learner events. It produces:

- a self-contained, system-light/dark HTML report with model outputs aligned side by side;
- a JSON report for programmatic diffs;
- the exact generated prompt, raw model output, thread ID, evaluator verdict, feedback, hint, and error for every step.

Run the checked-in example:

```sh
go run ./cmd/aristutor tutor-harness \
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

An optional full `learner` object can snapshot mastery, reviews, queues, interests, and metadata. Otherwise the harness uses an empty learner profile with `learner_id` (or `harness-learner`). Keeping learner state inside the trajectory makes comparisons reproducible.

The harness deliberately calls the same prompt builders and Codex app-server tutor/evaluator implementations as the application. It does not call HTTP endpoints or write learner events to `.aristutor/aristutor.db`.

Reports contain unredacted course context, rubrics, sample answers, prompts, and model output. Treat them as debugging artifacts rather than learner-facing pages.
