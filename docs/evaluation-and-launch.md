# Evaluation, controlled studies, and launch gates

aris.study optimizes for learning efficiency and durable knowledge, not chat
engagement. Model changes and product treatments therefore pass three separate
boundaries: offline assessor evaluation, controlled learning-outcome studies,
and a versioned launch-readiness policy. None of these paths can write capability evidence or levels
or relax prerequisite eligibility.

## Assessor evaluation

Content administrators publish immutable `AssessmentCalibrationCase` records.
Each case contains an artifact, the same structured rubric used in production,
optional rights-cleared source material, and an expected score interval for
every criterion. The blind assessor sees no learner identity, coaching history,
prior score, or recommendation state.

`POST /admin/assessment-evaluation` runs every published case exactly once in
one suite. Execution errors are failures. `GET
/admin/assessment-evaluation?assessor={name}` builds the durable report using
only the latest run for each distinct case, so repeatedly running a favorable
case cannot inflate coverage. Policy `assessor-evaluation-v1` requires:

- at least 20 distinct immutable cases and complete case coverage;
- a case pass rate of at least 0.95; and
- mean absolute error no greater than 0.07.

The existing `GET /admin/calibration` aggregate remains available for
diagnostics. The evaluation report is the deployment gate. Any prompt, model,
tool, rubric, citation policy, or decoding change that could affect judgments
uses a new assessor/policy identity and reruns the suite before traffic moves.

Calibration should span strong, weak, ambiguous, abstention-worthy,
source-grounded, adversarial, and cross-domain artifacts. A suite with 20
near-duplicate easy cases may satisfy the mechanical count but is not an
acceptable content review.

## Controlled learning studies

`POST /admin/studies` publishes an immutable preregistration. A definition
freezes the hypothesis, analysis plan, one primary learning metric, treatment
and control variants, allocation weights and salt, assignment window, minimum
and maximum sample sizes, and noninferiority margin. A changed treatment or
analysis is a new version.

Treatments use the typed `PresentationTreatment` shape. They may vary:

- explanation style;
- recommendation framing;
- workspace layout; or
- feedback presentation within an already-authored learning boundary.

There are deliberately no treatment fields for capability thresholds,
prerequisites, evidence eligibility, retrieval intervals, source access, or
assessment scores. Strict JSON decoding rejects undeclared knobs.

Learners explicitly consent with `POST
/learners/{learner}/studies/{study}/assign` and may stop collection with `POST
/learners/{learner}/studies/{study}/withdraw`. Assignment is deterministic for
the learner and immutable study version. The event projection transactionally
enforces the preregistered maximum sample. A withdrawal bounds that learner's
outcome window, and the same version cannot silently re-enroll them.

The allowed primary metrics are:

- `eligible_evidence_rate`;
- `delayed_transfer_success_rate`, restricted to independent transfer after at
  least 24 hours; and
- `eligible_evidence_per_hour`, combining evidence with problem and workspace
  foreground duration.

`GET /admin/studies/{study}/results?version={version}` returns aggregate
variant results only. It withholds numerators, denominators, metric values, and
treatment effects until the preregistered end time or maximum sample is reached.
An ended study below its minimum sample is `insufficient_sample`. The learner
endpoint returns only assignment and presentation treatment; it never exposes
the allocation salt, hypothesis, or analysis plan.

Engagement, completion, clicks, and subjective satisfaction are useful guardrail
diagnostics, but they cannot be the primary evidence for a learning claim.
Study review should additionally inspect subgroup harms, withdrawals, missing
outcomes, and confidence intervals outside this mechanical gate.

## Launch readiness

`POST /admin/launch-readiness` produces an advisory, commit-bound report under
policy `learning-os-launch-v2`. It does not deploy code. Branch protection and
the deployment system remain the authority.

A pilot launch requires all of the following:

- the assessor evaluation gate passes;
- unit tests, `go vet`, the graph-schema-v3 idempotence check, and immutable
  catalog verification pass for a named commit;
- all nine or more checked-in learner trajectories pass; and
- all five or more browser learning-workspace scenarios pass.

A broad launch also requires:

- at least 500 terminal production assessment jobs;
- terminal assessment failure rate no greater than 0.01;
- needs-review rate no greater than 0.05; and
- an analysis-ready preregistered learning study whose treatment is no worse
  than control by more than its frozen noninferiority margin.

Every check is `pass`, `fail`, or `insufficient_evidence`. Missing samples do
not become failures, and they never become passes. A reported regression is a
failure even when some other evidence is still insufficient.

Example request body:

```json
{
  "tier": "broad",
  "assessor": "blind-assessor:model-and-policy-version",
  "study_id": "retrieval-first-explanations",
  "study_version": "v1",
  "verification": {
    "commit_sha": "0123456789abcdef",
    "unit_tests_passed": true,
    "vet_passed": true,
    "graph_schema_v3_verified": true,
    "catalog_verified": true,
    "trajectory_scenarios": 9,
    "trajectory_passed": 9,
    "browser_scenarios": 5,
    "browser_passed": 5
  }
}
```

The verification block is an attestation, not trusted remote execution.
`scripts/verify_learning_os.sh` generates it only after running the full suite,
and CI records the JSON in the job summary. Reviewers must match its commit to
the protected commit and inspect the CI logs.

## Operating sequence

1. Publish representative calibration cases and preregister the product study.
2. Run the assessor suite in shadow/offline mode. Do not route learner artifacts
   to a model whose report is not `pass`.
3. Run the repository verification workflow and retain its commit-bound
   attestation.
4. Admit a consented pilot cohort. Monitor terminal failures, adjudications,
   latency, cost, withdrawals, and subgroup guardrails without inspecting the
   withheld primary outcome.
5. At the frozen analysis boundary, review the aggregate study, qualitative
   harms, and operational record. A mechanical pass permits—not compels—a
   broader launch.
6. Continue shadow calibration and production drift monitoring. A model or
   policy change starts the sequence again.
