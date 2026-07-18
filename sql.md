# Interview Prep for Data Role

Source: <https://chatgpt.com/share/6a5533fa-38c0-83e8-a572-db5f7ba50e7b>

## User

https://job-boards.greenhouse.io/pacificfusion/jobs/4241829009

What should I study for this interview? In particular I don’t have a lot of experience with dbs

## Assistant

I’ll pull the posting, infer the interview surface area, then give a focused study plan with extra depth on databases.

## Assistant

This role is **not a generic full-stack interview**. It is a **data-heavy industrial systems app** role: React UI + backend APIs + streaming/messaging + database schemas for heterogeneous hardware/test/diagnostic data. The posting explicitly calls out “database schemas,” “data acquisition,” “data processing,” “data streaming,” “messaging systems,” and “massive datasets.” citeturn302464view0

## Priority study map

### 1. Database fundamentals — highest ROI

Know enough to talk like an architect, not a DBA.

Study:

**Relational modeling**
- Entities, relationships, normalization vs denormalization
- Primary keys, foreign keys, composite keys
- Many-to-many join tables
- Schema versioning / migrations
- Audit fields: `created_at`, `updated_at`, `operator_id`, `run_id`, etc.

Interview-ready example:

> “For hardware tests, I’d model immutable test runs separately from mutable configuration/recipe definitions. Each run gets a unique ID, references hardware module serial, recipe version, operator, timestamp, environment metadata, and links to time-series or blob data depending on payload size.”

**Indexes**
- B-tree basics
- Composite indexes
- When indexes hurt writes
- Query plans / `EXPLAIN`
- Common pattern: index by `(module_id, timestamp)` or `(test_run_id, signal_name)`

**Transactions**
- ACID
- Isolation levels at a high level
- Race conditions
- Idempotency
- Retrying safely

Good sentence:

> “For ingestion, I’d make writes idempotent with a natural source event ID or deterministic run/sample key, so retries don’t duplicate measurements.”

**SQL**
Practice:
```sql
SELECT module_id, max(created_at)
FROM test_runs
WHERE status = 'failed'
GROUP BY module_id;
```

Also practice joins, window functions, pagination, and aggregation.

---

### 2. Time-series / quantitative data systems

The job mentions hardware testing equipment, controls systems, experimental diagnostics, and massive datasets. citeturn302464view0

Study:

- When Postgres is enough
- When to use TimescaleDB / InfluxDB / ClickHouse / Parquet/S3
- Hot vs cold storage
- Downsampling
- Retention policies
- Metadata DB + object store pattern

Likely strong answer:

> “I probably would not put every high-frequency waveform sample directly into normalized Postgres tables. I’d keep run metadata, indexes, provenance, permissions, and queryable summaries in Postgres, then store large arrays/waveforms in object storage or a columnar/time-series store, with stable references back to the run.”

That is probably the key DB insight for this interview.

---

### 3. Data modeling for experiments / hardware tests

Prepare a schema sketch.

Core tables:

```text
modules
components
test_stations
recipes
recipe_versions
test_runs
measurements
artifacts
operators
calibrations
events
```

Important concepts:
- Recipe versioning: never overwrite what was used for a past run.
- Provenance: who/what/when/software version/calibration version.
- Traceability: from failed module → test run → raw data → recipe → hardware config.
- Immutable run records.
- Reprocessing support: same raw data, new analysis version.

Great interview phrase:

> “The database should preserve enough provenance that a scientist can reproduce a result months later, even if recipes, calibrations, or analysis code changed.”

---

### 4. Streaming / messaging

The posting asks for “strong experience with data streaming and messaging systems.” citeturn302464view0

Study:
- Kafka / Redpanda / RabbitMQ / NATS basics
- Pub/sub vs queue
- At-least-once vs exactly-once-ish semantics
- Backpressure
- Dead-letter queues
- Ordering guarantees
- Schema evolution: Avro/Protobuf/JSON schema
- Consumers writing to DB

Good architecture answer:

```text
hardware/control system
→ message bus
→ ingestion service
→ validation/enrichment
→ metadata DB + time-series/blob storage
→ API
→ React dashboard
```

Mention:
- Idempotent consumers
- Retries
- Observability
- Replayability

---

### 5. Backend API design

Likely asked: “Design the data system for pulser factory testing.”

Prepare:
- REST vs GraphQL vs RPC
- Pagination
- Filtering by module, station, recipe, time range, status
- Authz: scientist vs operator vs admin
- File/artifact upload
- Async job APIs for analysis

Example endpoints:

```text
POST /test-runs
GET /test-runs/:id
GET /modules/:id/history
GET /test-runs/:id/measurements?signal=voltage
POST /recipes/:id/versions
GET /dashboards/factory-health
```

---

### 6. React / UI architecture

They explicitly want React web apps, Figma/demoing, and UX for hardware testing systems. citeturn302464view0

Study:
- Forms for recipe management
- Tables with filtering/sorting
- Charts for time-series data
- Error states
- Loading states
- Role-specific workflows
- State management: React Query, Zustand/Redux, URL state
- WebSocket/SSE updates for live tests

Prepare to discuss:

> “Operators need fast, unambiguous workflow screens; scientists need exploratory analysis and provenance; managers need fleet/status dashboards.”

---

## DB crash course: what to learn first

### Day 1: SQL + schema design
Use Postgres locally. Build:

```text
modules
test_runs
measurements
recipes
recipe_versions
```

Practice joins and indexes.

### Day 2: time-series design
Read about:
- TimescaleDB hypertables
- ClickHouse columnar analytics
- Postgres partitioning
- Parquet/object storage

Main question to answer:

> “Where does each kind of data belong?”

Example:
```text
metadata → Postgres
small structured measurements → Postgres/Timescale
high-frequency waveforms → object storage / columnar store
aggregates → materialized views or analytics DB
```

### Day 3: ingestion architecture
Study:
- Kafka/NATS basics
- idempotent writes
- retry logic
- schema validation
- dead-letter queues

### Day 4: system design rehearsal
Practice this prompt:

> “Design a system that ingests hardware test data from 100+ pulser modules, stores raw and processed data, and gives scientists a dashboard to decide what to do next.”

Hit:
- data model
- ingestion
- storage choices
- API
- UI
- failure handling
- scaling
- provenance

---

## Questions they may ask

### Database-specific
- How would you model test runs and measurements?
- SQL vs NoSQL vs time-series DB?
- How would you index this?
- How do you avoid duplicate data on retry?
- How do you handle schema changes?
- How do you store large heterogeneous diagnostic payloads?
- How do you support fast dashboard queries?
- How do you keep raw data reproducible?

### System design
- Design a factory test data platform.
- Design recipe management.
- Design real-time test monitoring.
- Design experiment-to-analysis pipeline.
- How would you reduce time from experiment to decision?

That last phrase is straight from the posting’s emphasis on accelerating the data lifecycle from experiment to analysis to decision. citeturn302464view0

---

## Best positioning given limited DB experience

Don’t pretend to be a database expert. Say:

> “I haven’t been the deepest DBA on a team, but I’m comfortable designing application schemas, writing production SQL, using migrations, and reasoning about data access patterns. For this role, I’ve been studying time-series and scientific-data storage patterns, especially the split between metadata in Postgres and high-volume raw data in object/columnar storage.”

Then pivot to strengths:

> “My strength is connecting end-user workflows, backend APIs, and React interfaces into a system people actually use. For Pacific Fusion, I’d focus on provenance, fast iteration, and reducing experiment-to-decision latency.”

## Minimum viable prep list

Study these, in order:

1. Postgres schema design + indexes  
2. SQL joins, aggregations, window functions  
3. Time-series storage patterns  
4. Kafka/NATS-style ingestion  
5. Idempotency + retries  
6. Recipe/versioning/provenance data model  
7. React dashboards for live/large data  
8. One complete system-design story for hardware test data  

Most important takeaway: **show that you understand data lifecycle architecture** — raw acquisition → validated storage → searchable metadata → analysis → decision UI.

## User

Ok teach me in order. Teach by explaining, then ask questions. Questions may involve giving code or written answers. Your job is to make sure I understand concepts etc before moving on to next thing, not be nice to me

## Assistant

Good. We’ll go in this order:

1. **Relational DB basics**
2. **Schema design**
3. **SQL querying**
4. **Indexes**
5. **Transactions**
6. **Migrations / schema evolution**
7. **Time-series + large experimental data**
8. **Messaging / ingestion**
9. **System design for Pacific Fusion**

We start at **1: relational DB basics**.

---

## Lesson 1 — What a relational database is actually for

A relational database is not “a place to dump JSON.”

It is a system for storing **facts** with rules.

Example domain: Pacific Fusion testing hardware.

Bad mental model:

```text
Put every test result in one big blob.
```

Better mental model:

```text
A module exists.
A test run happened on that module.
That test run used a specific recipe version.
That test run produced measurements.
That test run passed or failed.
```

Each sentence becomes structured data.

---

## Core idea: tables represent kinds of things

Example:

```text
modules
test_runs
recipes
recipe_versions
measurements
```

A **row** is one instance.

```text
modules
-------
id | serial_number | created_at
1  | PF-MOD-001    | 2026-06-01
2  | PF-MOD-002    | 2026-06-02
```

A **column** is an attribute.

```text
serial_number
created_at
status
voltage
temperature
```

A **table** should usually represent one concept.

Bad table:

```text
module_and_test_and_recipe_and_measurements
```

Good tables:

```text
modules
test_runs
recipe_versions
measurements
```

Why? Because those things have different lifecycles.

A module may exist for years.

A test run happens once.

A recipe version may be reused across many test runs.

A measurement belongs to a test run.

Different lifecycle → probably different table.

---

## Primary key

A **primary key** uniquely identifies one row.

Example:

```text
modules
-------
id | serial_number
1  | PF-MOD-001
2  | PF-MOD-002
```

Here `id` is the primary key.

Important: primary keys should be stable. Do not use something that might change.

Usually:

```text
id UUID PRIMARY KEY
```

or

```text
id BIGSERIAL PRIMARY KEY
```

For interview purposes, either is fine.

---

## Foreign key

A **foreign key** points from one table to another.

Example:

```text
test_runs
---------
id | module_id | status
10 | 1         | passed
11 | 1         | failed
12 | 2         | passed
```

`module_id` points to `modules.id`.

Meaning:

```text
test run 10 happened on module 1
test run 11 happened on module 1
test run 12 happened on module 2
```

This creates a relationship:

```text
one module → many test runs
```

That is called a **one-to-many** relationship.

---

## The most important relationship types

### One-to-many

One module has many test runs.

```text
modules.id → test_runs.module_id
```

Most common.

### Many-to-one

Same relationship, viewed backwards.

Many test runs belong to one module.

### Many-to-many

Example:

One recipe may use many components.

One component may appear in many recipes.

Bad version:

```text
recipes
-------
id | component_ids
1  | [5, 8, 9]
```

Better version:

```text
recipes
-------
id | name

components
----------
id | serial_number

recipe_components
-----------------
recipe_id | component_id
1         | 5
1         | 8
1         | 9
```

The middle table is a **join table**.

---

## Why not just use JSON?

Sometimes JSON is fine.

But if the data is important for querying, joining, filtering, validating, or reporting, JSON is usually weaker.

Bad:

```json
{
  "module": "PF-MOD-001",
  "test": {
    "status": "failed",
    "recipe": "v3",
    "operator": "Nick",
    "measurements": [
      {"name": "voltage", "value": 12.2},
      {"name": "current", "value": 3.1}
    ]
  }
}
```

This is easy to write.

Harder questions:

```text
Show all failed test runs for recipe version 3.
Show average voltage by module.
Show all modules tested on station A last week.
Show which recipe version produced the most failures.
Prevent test runs from referencing nonexistent modules.
```

Relational tables make those questions easier and safer.

---

## Pacific Fusion mental model

For the interview, think in nouns:

```text
module
test station
operator
recipe
recipe version
test run
measurement
artifact
calibration
analysis result
```

Then ask:

```text
Does this thing have its own identity?
Does it get reused?
Does it change independently?
Do other things refer to it?
Do we need history?
```

If yes, likely a table.

---

## Question set 1

Answer these. Don’t over-explain. I’ll grade and correct before moving on.

### Q1

In this domain:

```text
A pulser module is tested many times.
Each test run belongs to exactly one pulser module.
```

What are the two tables?

What column connects them?

---

### Q2

Which is better?

Option A:

```text
test_runs
---------
id
module_serial_number
status
created_at
```

Option B:

```text
modules
-------
id
serial_number

test_runs
---------
id
module_id
status
created_at
```

Pick A or B. Why?

---

### Q3

A recipe can have many recipe versions.

A test run must record the exact recipe version used.

Propose three tables with key columns.

---

### Q4

Is this good design?

```text
test_runs
---------
id
module_id
status
measurements_json
```

Where `measurements_json` contains all voltage/current/temp samples.

Answer:

```text
Good / bad / depends
```

Then explain when it is acceptable and when it is not.

## User

What is a b tree

## Assistant

A **B-tree** is the default mental model for a normal database index.

Purpose: **find rows fast without scanning the whole table**.

---

## Without an index

Table:

```text
test_runs
---------
id | module_id | status | created_at
1  | 10        | passed | ...
2  | 20        | failed | ...
3  | 10        | failed | ...
4  | 30        | passed | ...
...
```

Query:

```sql
SELECT *
FROM test_runs
WHERE module_id = 10;
```

Without index: database may check every row.

```text
row 1? yes
row 2? no
row 3? yes
row 4? no
...
```

That is a **table scan**.

Bad if millions of rows.

---

## With a B-tree index

Index on `module_id`:

```sql
CREATE INDEX idx_test_runs_module_id
ON test_runs(module_id);
```

Database builds a sorted search structure, conceptually:

```text
module_id
---------
10 → row 1
10 → row 3
20 → row 2
30 → row 4
```

Real B-tree is more complex, but conceptually: **sorted lookup map**.

Now query:

```sql
WHERE module_id = 10
```

The database jumps to `10`, then finds matching rows.

---

## Why “tree”?

Because the index is organized like branching pages.

```text
             [20]
           /      \
      [5,10]      [30,40]
      / |  \       / |  \
   rows rows rows rows rows
```

Real B-trees have many values per node, not just two branches.

Important property:

```text
balanced tree → lookup stays fast even as table grows
```

A rough intuition:

```text
1,000 rows      → a few steps
1,000,000 rows  → still a few-ish steps
1,000,000,000   → still manageable
```

Not literally constant time. But way better than scanning everything.

---

## B-tree indexes are good for

### Equality

```sql
WHERE module_id = 10
```

### Range queries

```sql
WHERE created_at >= '2026-06-01'
  AND created_at < '2026-07-01'
```

### Sorting

```sql
ORDER BY created_at
```

### Prefix of composite indexes

Index:

```sql
CREATE INDEX idx_runs_module_created
ON test_runs(module_id, created_at);
```

Good:

```sql
WHERE module_id = 10
ORDER BY created_at;
```

Good:

```sql
WHERE module_id = 10
  AND created_at > '2026-06-01';
```

Usually not good:

```sql
WHERE created_at > '2026-06-01';
```

Because the index is sorted first by `module_id`, then by `created_at`.

Think phone book:

```text
last_name, first_name
```

Easy:
```text
Find all Ludwigs
Find Nick Ludwig
```

Hard:
```text
Find everyone named Nick
```

Because first name is not the first sort key.

---

## Cost

Indexes are not free.

They make reads faster.

They make writes slower.

Because every insert/update/delete must also update the index.

```text
INSERT test_run row
→ write table row
→ update module_id index
→ update created_at index
→ update status index
...
```

Too many indexes = slower ingestion.

For Pacific Fusion, that matters because hardware tests may generate lots of data.

---

## Interview sentence

Use this:

> A B-tree index is a balanced sorted structure that lets the database find equality and range matches quickly without scanning the whole table. I’d add indexes based on actual query patterns, but avoid over-indexing write-heavy ingestion tables.

---

## Questions

### Q1

You often run:

```sql
SELECT *
FROM test_runs
WHERE module_id = 'abc'
ORDER BY created_at DESC;
```

What index would you create?

---

### Q2

You have this index:

```sql
CREATE INDEX idx_runs_module_status
ON test_runs(module_id, status);
```

Which query benefits more?

A:

```sql
SELECT *
FROM test_runs
WHERE module_id = 'abc';
```

B:

```sql
SELECT *
FROM test_runs
WHERE status = 'failed';
```

Pick A or B. Why?

---

### Q3

Why not create indexes on every column?

## User

Continuing learning

Q1
modules and tests
modules.id connects them (ie modules has an id column and tests has a foreign key into that)

Q2
B is better. Modules is a natural table because it is a “thing” with its own lifecycle. We can use foreign keys to join the tables as needed

Q3
recipes
id 
recipe_versions
id recipe_id
tests
id recipe_version_id

I’m not so sure about this one, specifically about the connections between the tables

Q4
Bad. Would be better if, for a predictable number of measurements, we put the specific measurements into the table, eg voltage current temp are columns. Only really acceptable for many or changing fields eg lists of variable length

## Assistant

Good enough to proceed, with corrections.

## Grading

### Q1

Your answer:

> modules and tests; modules.id connects them

Mostly right.

Better names:

```text
modules
test_runs
```

Connection:

```text
test_runs.module_id → modules.id
```

Careful: **the foreign key lives on the many side**.

One module has many test runs.

So:

```text
modules.id        primary key
test_runs.module_id  foreign key
```

---

### Q2

Correct.

Your reasoning is good:

> module is a thing with its own lifecycle

That is the right instinct.

Add one more reason: storing `module_serial_number` directly in `test_runs` risks duplication/inconsistency.

Bad:

```text
PF-MOD-001
PF_MOD_001
pf-mod-001
```

Better:

```text
module_id = 123
```

Then serial lives in one place.

---

### Q3

Your answer:

```text
recipes
id

recipe_versions
id
recipe_id

tests
id
recipe_version_id
```

This is basically correct.

But call it `test_runs`, not `tests`.

Fuller version:

```text
recipes
-------
id
name
created_at

recipe_versions
---------------
id
recipe_id
version_number
definition_json
created_at

test_runs
---------
id
module_id
recipe_version_id
status
started_at
ended_at
```

Connections:

```text
recipe_versions.recipe_id → recipes.id

test_runs.recipe_version_id → recipe_versions.id
```

Meaning:

```text
one recipe → many recipe versions
one recipe version → many test runs
one test run → exactly one recipe version
```

Important: `test_runs` should reference **recipe_versions**, not just `recipes`.

Why?

Because old test runs must preserve exactly what was used.

Bad:

```text
test_runs.recipe_id
```

Why bad: recipe changes later. Now history is ambiguous.

Good:

```text
test_runs.recipe_version_id
```

Stable. Reproducible.

---

### Q4

Your answer is partially right, but too absolute.

You said:

> Bad. Better if predictable number of measurements, put voltage/current/temp as columns.

Correct **only if** each test run has one value per field.

Example:

```text
test_runs
---------
id
max_voltage
avg_current
peak_temp
```

Fine for summaries.

But if each test run has thousands or millions of samples, do **not** make columns like this:

```text
voltage_1
voltage_2
voltage_3
...
```

Terrible.

Better options:

### Case A: small fixed summary values

Use columns:

```text
test_runs
---------
id
module_id
status
max_voltage
avg_current
peak_temp
```

### Case B: moderate queryable measurements

Use measurement rows:

```text
measurements
------------
id
test_run_id
name
value
unit
measured_at
```

Example:

```text
1 | run_10 | voltage | 12.2 | V | 10:00:01
2 | run_10 | current | 3.1  | A | 10:00:01
3 | run_10 | temp    | 80.0 | C | 10:00:01
```

### Case C: huge waveforms / high-frequency samples

Don’t dump all raw samples into normal relational rows unless volume is manageable.

Use:

```text
test_runs metadata → Postgres
raw waveform file → object storage / time-series / columnar store
artifact pointer → Postgres
```

Example:

```text
artifacts
---------
id
test_run_id
kind
uri
format
created_at
```

Where `uri` points to something like:

```text
s3://bucket/test-runs/run_10/waveform.parquet
```

So your answer should become:

> Depends. JSON/blob is acceptable for rarely queried variable metadata or raw artifacts stored elsewhere. Bad if we need to filter, join, aggregate, validate, or index fields inside it frequently.

That’s the sharper version.

---

# Lesson 2 — Schema design

Schema design means: deciding **what tables exist, what columns they have, and how they connect**.

The goal is not “beautiful normalization.”

The goal is:

```text
correct history
easy queries
low duplication
safe updates
reasonable performance
```

## Rule 1: separate things with different lifecycles

Example:

```text
module
test_run
recipe
recipe_version
measurement
```

They should not all be one table.

Why?

Because they change differently.

A module can exist before any test.

A recipe can have many versions.

A test run happens once and should become historical record.

Measurements are produced during a run.

So separate them.

---

## Rule 2: reference stable IDs, not mutable labels

Bad:

```text
test_runs
---------
id
module_serial_number
recipe_name
operator_name
```

Better:

```text
test_runs
---------
id
module_id
recipe_version_id
operator_id
```

Why?

Names can change. IDs should not.

---

## Rule 3: historical records should point to historical versions

This matters a lot for scientific / hardware systems.

Bad:

```text
test_runs.recipe_id → recipes.id
```

Because the recipe may change.

Good:

```text
test_runs.recipe_version_id → recipe_versions.id
```

Same for:

```text
calibration_version_id
software_version_id
hardware_config_id
analysis_version_id
```

Interview phrase:

> For reproducibility, test runs should reference immutable versions of recipes, calibrations, and analysis code rather than mutable current objects.

Good sentence. Use it.

---

## Rule 4: normalize facts, denormalize summaries

Normalize core facts:

```text
modules
test_runs
recipe_versions
measurements
```

But denormalize useful summaries:

```text
test_runs.status
test_runs.max_voltage
test_runs.failure_reason
test_runs.started_at
test_runs.ended_at
```

Why? Dashboard queries need speed.

You do not want every UI page to recompute everything from raw samples.

Good design often has both:

```text
raw data → preserved
summary columns → fast UI
```

---

## Rule 5: choose table shape based on query pattern

Suppose measurements are:

```text
voltage
current
temperature
pressure
```

Option 1: wide table

```text
test_run_summaries
------------------
test_run_id
max_voltage
avg_current
peak_temperature
max_pressure
```

Good when:
```text
fixed known metrics
one row per run
common dashboard fields
```

Option 2: narrow/event table

```text
measurements
------------
test_run_id
name
value
unit
measured_at
```

Good when:
```text
many signal types
changing signal set
filter by name/time
plot over time
```

Option 3: artifact table

```text
artifacts
---------
test_run_id
kind
uri
format
```

Good when:
```text
huge payload
waveforms/images/logs/files
rarely queried directly in SQL
```

No universal best. Pick based on access pattern.

---

## Mini design example

Requirement:

```text
Operators run tests on pulser modules.
Each test uses a recipe version.
Tests produce pass/fail status, summary metrics, and raw waveform files.
Scientists need to see all failed tests for a module and inspect raw data.
```

Reasonable schema:

```text
modules
-------
id
serial_number
created_at

recipes
-------
id
name
created_at

recipe_versions
---------------
id
recipe_id
version_number
definition_json
created_at

test_runs
---------
id
module_id
recipe_version_id
status
started_at
ended_at
max_voltage
avg_current
failure_reason

artifacts
---------
id
test_run_id
kind
uri
format
created_at
```

Connections:

```text
test_runs.module_id → modules.id
recipe_versions.recipe_id → recipes.id
test_runs.recipe_version_id → recipe_versions.id
artifacts.test_run_id → test_runs.id
```

That is a solid interview-level schema.

---

# Questions

Answer these before next lesson.

## Q1

Requirement:

```text
A test station can run many test runs.
Each test run happens at exactly one test station.
```

Add the table and foreign key.

Use this format:

```text
table_name
----------
columns...

foreign key:
...
```

---

## Q2

Requirement:

```text
A calibration can be updated over time.
A test run must record the exact calibration used.
```

Design the tables.

Hint: same pattern as recipes.

---

## Q3

You need a dashboard showing:

```text
latest test status
max voltage
failure reason
duration
```

Should these live as columns on `test_runs`, or only be recomputed from raw measurement data every time?

Pick one. Explain.

---

## Q4

You have high-frequency waveform data: 1 million samples per test run.

Should this go in:

A. `test_runs.waveform_json`

B. `measurements` table, one row per sample

C. external artifact / time-series / columnar storage, referenced from Postgres

Pick one as default. Explain exceptions.

## User

Q1

test_stations
—-
id
serial_number

test_runs
——
id
test_station_id


Q2
calibrations
—-
id
name

calibration_versions
—-
id
calibration_id
data_json

test_run
—-
id 
calibratoon_version_id

Q3
Columns. Faster querying; small amount of data/colimns

Q4
C



Unrelated Question:

Say I have a table with some schema. Can I later update that schema? Eg add a column? 

Answer, rate my answers, then let’s proceed (if I did good enuf, else reexplain and retest before moving on)

## Assistant

## Unrelated question first: can schemas change later?

Yes. That is called a **migration**.

Example:

```sql
ALTER TABLE test_runs
ADD COLUMN failure_reason text;
```

Common schema changes:

```text
add column
rename column
drop column
add index
add foreign key
split table
change type
backfill data
```

But not all changes are equally safe.

Easy:

```sql
ALTER TABLE test_runs
ADD COLUMN notes text;
```

Riskier:

```sql
ALTER TABLE test_runs
ADD COLUMN operator_id uuid NOT NULL;
```

Why risky? Existing rows do not have `operator_id`.

Safer pattern:

```sql
ALTER TABLE test_runs
ADD COLUMN operator_id uuid;

-- backfill existing rows

ALTER TABLE test_runs
ALTER COLUMN operator_id SET NOT NULL;
```

Interview phrase:

> Schemas can evolve through migrations, but production migrations need to be backward-compatible when possible: add nullable columns first, deploy code that writes them, backfill, then enforce constraints.

Good.

---

# Grading

## Q1

Your answer:

```text
test_stations
id
serial_number

test_runs
id
test_station_id
```

Grade: **A-**

Correct. Missing explicit FK, but implied.

Better:

```text
test_runs.test_station_id → test_stations.id
```

Also probably add:

```text
test_stations.name
test_stations.location
test_stations.created_at
```

Not necessary for concept.

---

## Q2

Your answer:

```text
calibrations
id
name

calibration_versions
id
calibration_id
data_json

test_run
id
calibration_version_id
```

Grade: **A-**

Correct pattern.

Fix typo/name:

```text
test_runs
```

not `test_run`.

Connection:

```text
calibration_versions.calibration_id → calibrations.id
test_runs.calibration_version_id → calibration_versions.id
```

Add useful fields:

```text
calibration_versions.version_number
calibration_versions.created_at
calibration_versions.created_by
```

Main idea: right.

---

## Q3

Your answer:

> Columns. Faster querying; small amount of data/columns.

Grade: **A**

Correct.

Dashboard fields should usually be denormalized summary columns:

```text
test_runs.status
test_runs.max_voltage
test_runs.failure_reason
test_runs.duration_ms
```

Raw data still preserved elsewhere.

---

## Q4

Your answer:

> C

Grade: **A**

Correct default.

For 1 million samples/run, use artifact/time-series/columnar storage referenced by Postgres.

Exception: if volume is tiny overall, or you need SQL over every point and write rate is low, row-per-sample can work. But default: **C**.

You did good enough. Proceed.

---

# Lesson 3 — SQL querying

SQL is how you ask relational data questions.

You need four operations first:

```text
SELECT
WHERE
JOIN
GROUP BY
```

Everything else builds from these.

We’ll use this schema:

```text
modules
-------
id
serial_number

test_stations
-------------
id
serial_number

recipe_versions
---------------
id
recipe_id
version_number

test_runs
---------
id
module_id
test_station_id
recipe_version_id
status
max_voltage
failure_reason
started_at
ended_at
```

---

## 1. SELECT: choose columns

```sql
SELECT id, status, max_voltage
FROM test_runs;
```

Means:

```text
Give me these columns from every test_runs row.
```

Bad habit:

```sql
SELECT *
FROM test_runs;
```

Fine for debugging. Not ideal in app code.

Why?

```text
extra data
fragile APIs
surprise columns
harder performance reasoning
```

---

## 2. WHERE: filter rows

```sql
SELECT id, status, max_voltage
FROM test_runs
WHERE status = 'failed';
```

Multiple conditions:

```sql
SELECT id, status, max_voltage
FROM test_runs
WHERE status = 'failed'
  AND max_voltage > 1000;
```

Time range:

```sql
SELECT id, status, started_at
FROM test_runs
WHERE started_at >= '2026-06-01'
  AND started_at < '2026-07-01';
```

Use half-open intervals:

```text
>= start
< end
```

Not:

```sql
WHERE started_at BETWEEN '2026-06-01' AND '2026-06-30';
```

Why? Time-of-day bugs.

---

## 3. ORDER BY + LIMIT

Latest 10 test runs:

```sql
SELECT id, status, started_at
FROM test_runs
ORDER BY started_at DESC
LIMIT 10;
```

Common dashboard query.

---

## 4. JOIN: combine related tables

`test_runs` has `module_id`, but not `serial_number`.

To show module serial:

```sql
SELECT
  test_runs.id,
  modules.serial_number,
  test_runs.status
FROM test_runs
JOIN modules
  ON test_runs.module_id = modules.id;
```

Meaning:

```text
For each test_run, find its module row.
```

Better with aliases:

```sql
SELECT
  tr.id,
  m.serial_number,
  tr.status
FROM test_runs tr
JOIN modules m
  ON tr.module_id = m.id;
```

Aliases make SQL readable.

---

## 5. JOIN multiple tables

Show test run, module serial, station serial:

```sql
SELECT
  tr.id,
  m.serial_number AS module_serial,
  ts.serial_number AS station_serial,
  tr.status
FROM test_runs tr
JOIN modules m
  ON tr.module_id = m.id
JOIN test_stations ts
  ON tr.test_station_id = ts.id;
```

Notice:

```text
test_runs → modules
test_runs → test_stations
```

Foreign keys tell you join paths.

---

## 6. GROUP BY: aggregate rows

Count test runs by status:

```sql
SELECT
  status,
  COUNT(*) AS run_count
FROM test_runs
GROUP BY status;
```

Result:

```text
status   | run_count
---------|----------
passed   | 120
failed   | 18
running  | 3
```

Average max voltage by module:

```sql
SELECT
  m.serial_number,
  AVG(tr.max_voltage) AS avg_max_voltage
FROM test_runs tr
JOIN modules m
  ON tr.module_id = m.id
GROUP BY m.serial_number;
```

Rule:

If a selected column is not aggregated, it usually must be in `GROUP BY`.

This is invalid-ish:

```sql
SELECT
  status,
  id,
  COUNT(*)
FROM test_runs
GROUP BY status;
```

Why? For each status there are many ids. Which id should SQL show?

---

## 7. HAVING: filter groups

Find modules with more than 5 failed tests:

```sql
SELECT
  m.serial_number,
  COUNT(*) AS failed_count
FROM test_runs tr
JOIN modules m
  ON tr.module_id = m.id
WHERE tr.status = 'failed'
GROUP BY m.serial_number
HAVING COUNT(*) > 5;
```

Difference:

```text
WHERE filters rows before grouping
HAVING filters groups after grouping
```

---

## 8. NULL

`NULL` means unknown/missing/not applicable.

Bad:

```sql
WHERE failure_reason = NULL
```

Correct:

```sql
WHERE failure_reason IS NULL
```

And:

```sql
WHERE failure_reason IS NOT NULL
```

Important. SQL `NULL` is weird.

---

## 9. INSERT

```sql
INSERT INTO modules (id, serial_number)
VALUES ('mod_1', 'PF-MOD-001');
```

Usually DB generates IDs:

```sql
INSERT INTO modules (serial_number)
VALUES ('PF-MOD-001');
```

---

## 10. UPDATE

```sql
UPDATE test_runs
SET status = 'failed',
    failure_reason = 'over_voltage'
WHERE id = 'run_123';
```

Never forget `WHERE`.

This:

```sql
UPDATE test_runs
SET status = 'failed';
```

updates every row. Catastrophic.

---

## 11. DELETE

```sql
DELETE FROM test_runs
WHERE id = 'run_123';
```

Often avoid hard deletes for historical/scientific data.

Prefer:

```text
archived_at
deleted_at
invalidated_at
```

Why? Traceability.

---

# Interview-level SQL examples

## Latest failed tests for a module

```sql
SELECT
  tr.id,
  tr.status,
  tr.failure_reason,
  tr.started_at
FROM test_runs tr
JOIN modules m
  ON tr.module_id = m.id
WHERE m.serial_number = 'PF-MOD-001'
  AND tr.status = 'failed'
ORDER BY tr.started_at DESC
LIMIT 20;
```

## Failure count by recipe version

```sql
SELECT
  rv.version_number,
  COUNT(*) AS failed_count
FROM test_runs tr
JOIN recipe_versions rv
  ON tr.recipe_version_id = rv.id
WHERE tr.status = 'failed'
GROUP BY rv.version_number
ORDER BY failed_count DESC;
```

---

# Questions

Answer with SQL.

## Q1

Get the 20 most recent test runs.

Columns:

```text
id
status
started_at
```

---

## Q2

Get all failed test runs.

Columns:

```text
id
failure_reason
started_at
```

---

## Q3

Get all test runs for module serial number `'PF-MOD-001'`.

Columns:

```text
test_runs.id
modules.serial_number
test_runs.status
```

Use aliases.

---

## Q4

Count test runs by status.

Output:

```text
status
run_count
```

---

## Q5

Find module serial numbers with more than 3 failed test runs.

Output:

```text
serial_number
failed_count
```

Use:

```text
JOIN
WHERE
GROUP BY
HAVING
```

## User

Unrelated Q: what is normalized / denormalized? Answer then we’ll get back to the previous lesson (ie in my next prompt I’ll answer your quiz Qs)

## Assistant

## Normalized

**Normalized** = store each fact in one proper place, then connect with IDs.

Example:

```text
modules
-------
id
serial_number

test_runs
---------
id
module_id
status
```

Good because:

```text
module serial stored once
less duplication
less inconsistency
clear relationships
safer updates
```

Example query needs join:

```sql
SELECT tr.id, m.serial_number, tr.status
FROM test_runs tr
JOIN modules m
  ON tr.module_id = m.id;
```

So normalization usually means:

```text
less duplicated data
more tables
more joins
better data integrity
```

---

## Denormalized

**Denormalized** = intentionally duplicate or precompute data to make reads simpler/faster.

Example:

```text
test_runs
---------
id
module_id
module_serial_number
status
max_voltage
failure_reason
```

Here `module_serial_number` duplicates data from `modules`.

Could be useful for fast display, exports, historical snapshots, or avoiding joins.

But risk:

```text
modules.serial_number = PF-MOD-001
test_runs.module_serial_number = PF_MOD_001
```

Now truth split. Bad.

So denormalization usually means:

```text
more duplicated data
fewer joins
faster/easier reads
higher risk of inconsistency
```

---

## Better example: summary fields

Raw measurements:

```text
measurements
------------
test_run_id
name
value
measured_at
```

Denormalized summary:

```text
test_runs
---------
id
max_voltage
avg_current
failure_reason
duration_ms
```

This is good denormalization.

Why? Dashboard can read one row instead of recomputing from millions of samples.

---

## Rule

Normalize **source-of-truth facts**.

Denormalize **derived summaries / read-optimized views**.

For Pacific Fusion:

```text
modules, recipes, recipe_versions, test_runs → normalized
dashboard fields, latest status, max voltage, failure count → denormalized
raw waveform files → external storage with normalized metadata pointer
```

Interview sentence:

> I’d keep the canonical entities normalized for integrity and reproducibility, then denormalize selected summaries for dashboard performance.
