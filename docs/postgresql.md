# PostgreSQL operations

The HTTP server stores all mutable application state in PostgreSQL. This
includes learner events and projections, authentication sessions, Stripe
billing state and webhook deduplication, idempotency responses, Great Works
records, generated items, and durable worker jobs. `serve` refuses to start
without `DATABASE_URL`.

SQLite remains only for deterministic embedded tests and as the source format
for one-time migration of an older installation. It is not a server fallback:
a PostgreSQL outage makes startup fail closed instead of creating a new local
database.

## Local development

Start the repository's development database:

```bash
docker compose up -d postgres
export DATABASE_URL='postgres://aris_study:aris_study_development_only@127.0.0.1:5432/aris_study?sslmode=disable'
go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --billing-mode bypass
```

The password in `compose.yaml` is intentionally development-only. Do not reuse
it in staging or production.

On first connection the service applies its embedded schema transactionally.
An advisory lock serializes migrations when multiple instances start during a
rollout. The connection pool permits 20 open and 5 idle connections, with
bounded idle and lifetime settings.

## Staging and production

Use a dedicated database and least-privilege application role. Backups,
point-in-time recovery, storage encryption, credential rotation, and database
monitoring belong to the deployment platform. Keep `DATABASE_URL` in the
platform secret manager; never place it in source control or a command-line
argument.

Staging and production URLs must explicitly set `sslmode=require`,
`verify-ca`, or `verify-full`; `verify-full` is preferred when the provider
supplies a trusted hostname and CA. Startup rejects an implicit or plaintext
mode in those environments.

Example shape (not real credentials):

```text
postgresql://aris_app:REDACTED@db.example.com:5432/aris_study?sslmode=verify-full
```

The initial PostgreSQL schema deliberately preserves the existing canonical
UTC timestamp strings and integer Boolean projections. This makes legacy data
copy and replay comparisons exact while PostgreSQL supplies transactional row
locks, connection pooling, constraints, and multi-worker job claiming.

## Migrating an existing SQLite installation

The importer requires a fully fresh PostgreSQL target. It migrates the SQLite
schema to its latest local version, locks and copies every application table in
foreign-key order from one consistent SQLite read snapshot inside one
PostgreSQL transaction, and reconciles each table's row count before
committing. It refuses to merge into a non-empty target.

1. Stop every process writing the SQLite database.
2. Back up `.aris.study/aris.study.db`, its WAL files if present, and any
   legacy `.aris.study/events.jsonl`.
3. Provision an empty PostgreSQL database and set `DATABASE_URL`.
4. Run:

   ```bash
   go run ./cmd/aris.study migrate-postgres \
     --source-data .aris.study \
     --courses ../courses/course-graphs
   ```

5. Save the emitted JSON row-count report, start the server against the same
   `DATABASE_URL`, and exercise login, billing status, learner profile, and a
   safe idempotent mutation.
6. Retain the SQLite backup read-only for the declared rollback window.

Do not run the importer while the old application is accepting writes. Do not
delete or overwrite the SQLite source until the PostgreSQL deployment and
backup policy have been verified.

## Integration tests

The ordinary unit suite continues to use isolated SQLite fixtures for speed.
The PostgreSQL contract and SQLite-import tests run when a disposable database
URL is provided; each test creates and drops its own schema:

```bash
export ARIS_STUDY_TEST_DATABASE_URL='postgres://postgres:password@127.0.0.1:5432/postgres?sslmode=disable'
go test ./pkg/arisstudy -run 'Test(PostgresRepository|SQLiteToPostgresMigration)Integration' -count=1
```
