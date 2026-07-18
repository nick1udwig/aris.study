# Studio learning cycle

Studio is a bounded activity, not an open-ended chat. Every published Studio
definition must contain this sequence:

1. independent initial artifact;
2. bounded Socratic coach dialogue;
3. immutable revision;
4. criterion-grounded critic dialogue;
5. blind assessment of that revision;
6. independent transfer artifact after a delay of at least 24 hours.

The default `NewStudioActivity` template uses a 72-hour transfer delay. The
server enforces the sequence, artifact lineage, delay, and completed assessment
gate even when a client bypasses the web UI. A Studio cannot be marked complete
until the transfer artifact is queued for its own blind assessment.

## Agent boundaries

The coach and critic receive the learner's artifact, allowed sources, rubric,
bounded dialogue, and a small learner-preference brief. Their typed response is
limited to three questions, three observations, and one next move. Any response
that admits it supplied a direct answer is rejected.

The blind assessor receives only:

- activity identity and title;
- the immutable artifact revision;
- the allowed source packet, when present; and
- the versioned structured rubric.

Its request type has no learner identity, mastery, coaching transcript, prior
score, or recommendation state. Feedback from the revision assessment remains
sealed until the delayed transfer is submitted.

## Evidence and quality control

Criterion judgments become release-qualified capability observations. Revision
evidence remains coached; an independent transfer is recorded separately with
its retrieval delay. Low-confidence, ambiguous, abstaining, or disagreeing
assessments cannot become eligible learning evidence.

Content administrators can publish immutable calibration cases and run the same
blind assessor against anchored score ranges. A difference greater than 0.15
between independent assessors marks the later job `needs_review`. Adjudication
requires an identified actor and rationale, preserves the original result, and
appends new evidence instead of rewriting history.

The deployment-grade evaluator is `POST /admin/assessment-evaluation`. It runs
every distinct case once and gates on coverage, pass rate, and mean absolute
error; historical repeats cannot inflate coverage. Exact thresholds and the
pilot/broad launch sequence are documented in
[`evaluation-and-launch.md`](evaluation-and-launch.md).
