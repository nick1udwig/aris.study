# ADR 0003: PostgreSQL learner-data boundary and durable job leases

Status: accepted

aris.study keeps immutable authored content separate from mutable, tenant-owned
learner state. The Go service now expresses that separation directly:

- `ContentRepository` owns catalog releases, works, editions, source packets,
  activity definitions, reading guides, and assessment calibration cases.
- `LearnerRepository` owns events and projections, attempts, artifacts,
  annotations, evidence, idempotency records, analytics, and job claims.
- `RepositorySet` composes the two. A deployment can retain manifest-backed
  course content while substituting PostgreSQL for learner data.

SQLite remains the supported single-process implementation. A PostgreSQL
adapter is production-ready only when it passes the same repository contract
suite and preserves the transaction invariants below; changing HTTP or
learning-policy code during the storage migration is not allowed.

## Transaction invariants

1. An event and every projection it changes commit in one transaction.
2. A learner planning revision is compared and incremented in the same
   transaction that commits a queue, preventing stale agent output.
3. Idempotency claim, request hash, response status, headers, and body remain
   durable and principal-scoped.
4. Tenant identity is derived from the authenticated principal. PostgreSQL
   tables carry `tenant_id`; row-level security rejects a missing tenant
   setting and filters every learner-owned row.
5. Content and capability references remain immutable release-qualified text
   identities. PostgreSQL must not silently rewrite them to the latest release.

## Assessment claim protocol

Assessment jobs are leased rather than merely marked running. A claim writes:

- the worker ID;
- a five-minute `lease_expires_at`;
- an incremented `attempt_count`, which acts as a fencing token; and
- the latest `started_at`.

A queued job is eligible after `available_at`. A running job is reclaimable
after its lease expires. Completion, retry, and failure compare the worker ID
and attempt count from the claim; a late worker therefore cannot commit after
a newer worker reclaimed its lease. Transient failures retry after 30 and 60
seconds. The third failed claim becomes terminal and remains available for
human adjudication.

The PostgreSQL claim must use a short transaction with the equivalent of:

```sql
SELECT id
FROM assessment_jobs
WHERE (status = 'queued' AND (available_at IS NULL OR available_at <= now()))
   OR (status = 'running' AND lease_expires_at <= now())
ORDER BY CASE status WHEN 'running' THEN 0 ELSE 1 END, created_at, id
FOR UPDATE SKIP LOCKED
LIMIT 1;
```

The selected row is updated and committed before any model call. Model work is
never performed while holding the database transaction. Completion uses
`WHERE status = 'running' AND worker_id = $worker AND attempt_count = $token`.

## Fresh-item publication jobs

`fresh_item_jobs` applies the same lease and fencing protocol to asynchronous
problem-bank replenishment. Its identity is learner-independent and exact:
course, release, capability, and acquisition/review partition. A partial unique
index permits only one queued or running job for that target. The row snapshots
author, reviewer, and evaluator models and efforts plus the complete selected
skill tree, so retry or restart cannot change the authoring policy.

The request transaction only enqueues or deduplicates. The worker commits its
claim before starting an authoring model, counts approvals by job provenance,
and uses worker ID plus attempt count for retry, completion, and failure. Its
timeout is shorter than its lease. PostgreSQL must preserve these constraints
and use `FOR UPDATE SKIP LOCKED` for multi-worker claims before horizontal
runtime generation is enabled.

## Cutover sequence

1. Create PostgreSQL tables with `TIMESTAMPTZ`, `BOOLEAN`, and `JSONB`; install
   tenant foreign keys and row-level policies before importing data.
2. Copy immutable events first, rebuild projections from those events, then
   compare row counts and canonical learner snapshots with SQLite.
3. Run the repository contract, learner trajectories, calibration cases, and
   lease-reclamation tests against PostgreSQL in CI.
4. Shadow-read learner profiles, Today plans, evidence, and job states from
   both stores. Block cutover on any semantic difference.
5. Stop writes, copy the final event/idempotency tail, verify checksums, switch
   `LearnerRepository`, and retain the SQLite database as a read-only rollback
   artifact for the declared retention window.

Queue-planner replenishment still has an in-process duplicate-work guard plus
a durable planning-revision compare-and-swap. Before horizontally scaling that
model workload, implement the same leased-job pattern for planner calls; the
planning revision remains the final commit fence.
