# PostgreSQL from Questions to Verified Changes — teaching draft

Frozen: 2026-07-15  
Course ID: `postgresql-tutorial-from-claude`

## Learner contract

- **Target learner:** a complete SQL beginner who can use a keyboard, read a small table, compare numbers and dates, and follow a terminal command, but has not studied databases or SQL.
- **Reason for learning:** answer operational questions from stored data and make a small change without guessing whether it affected the intended row.
- **Available modalities:** concise prose, SQL blocks, small data tables, exact SVG flow diagrams, and optional execution in a PostgreSQL client.
- **Tools:** the course can be reasoned through without a live server; when one is available, a PostgreSQL command-line client may be used to run the supplied statements.
- **Assumed knowledge:** whole-number arithmetic; reading a two-dimensional table; calendar dates in `YYYY-MM-DD` form; typing commands exactly as supplied.
- **In scope:** opening a database session; table/row/column structure; creating and populating small tables; projection, filtering, null tests, sorting, joins, aggregation, grouping, targeted updates, transaction decisions, and two integrated operational tasks.
- **Excluded unless grounding proves essential:** installation and administration, performance tuning, indexes, permissions, stored procedures, application drivers, concurrency design, schema migration strategy, and production recovery.
- **Evidence corpus:** `course-sources/tutorial.md` and `course-sources/tutorial-sql.md`, unopened during this phase except for filenames already supplied by the user.
- **Promise:** by the end, the learner can turn a plain-language lending-desk request into a checked PostgreSQL report and can record one return as a verified, all-or-nothing change.

## Terminal performance and representative case

Given tables describing members, tools, loans, and return events, plus a cutoff date and one returned loan, the learner must:

1. state the report grain and requested columns;
2. construct a query that joins the necessary rows, retains open loans before the cutoff, groups or orders only when the request requires it, and explains the result;
3. begin one transaction, target the supplied open loan, record its return and matching event, inspect both tentative records and command counts, then choose exactly one terminal action;
4. commit only when identity, cardinality, and values agree; otherwise roll back and state the unchanged committed outcome.

Representative case: a community tool library asks, “Which loans are still open before 2026-08-01, who borrowed each tool, and which due date comes first?” After acting on one returned tool, the desk must be able to prove that the loan and its return event agree before making either change permanent.

## Backward-chained node ladder

### `cpg-orientation-result-contract` — See the answer before writing SQL

- **Capability:** turn an operational question into a result contract: one-row-per-what, required fields, and inclusion rule.
- **Representative task:** from “show every open loan due before Friday with member and tool,” identify one row per matching loan, the four displayed fields, and the open/before-cutoff rule.
- **Why now:** a syntactically valid query can still answer the wrong question; the destination must be visible before syntax.
- **Error models:** lists table names instead of result fields; confuses one row per member with one row per loan; silently changes “before” to “on or before.”
- **Prerequisite witnesses:** reading a small table and plain-language comparisons are assumed.
- **Unlocks:** every later clause can be judged against an explicit output contract.

**Teaching draft.** Start with the answer’s shape, not with SQL. Ask three questions: What real-world item does each result row represent? Which facts must appear on that row? Which cases belong or do not belong? Those answers form a result contract. SQL is then a sequence of choices that must preserve that contract.

**Worked example 1.** A repair desk asks, “List each uncollected repair, its customer, and promised date.” The grain is one row per uncollected repair—not one per customer, because one customer may have two repairs. The required fields are repair ID, customer name, and promised date. A repair belongs only when its collected date is missing.

**Worked example 2.** “Count active loans for each member” has a different grain: one summary row per member represented among the active loans. Individual loan IDs are inputs to the count, not output rows. This boundary prepares the learner to notice when grouping changes grain.

**Practice sketches:** diagnose an incorrect grain; mark output versus filter-only fields; distinguish strict and inclusive cutoffs; translate a fresh request into a three-part contract.

### `cpg-session-target` — Know where a statement will run

- **Capability:** identify the server, database, and client session involved in a supplied connection scenario.
- **Representative task:** given a client command and two named databases, determine which database receives the next statement and what ending the client changes.
- **Why now:** before creating or changing anything, the learner must know which database their session targets.
- **Error models:** treats the client as the database; assumes every database on one server shares tables; thinks leaving the client deletes stored data.
- **Prerequisite witnesses:** the target task begins by opening the intended database session; no earlier SQL capability is required.
- **Unlocks:** safe execution of every later statement in a bounded environment.

**Teaching draft.** A database server is the running system that can manage several databases. A client is the program you use to talk to it. A connection opens a session to one database; statements in that session act there until you switch or disconnect. Disconnecting ends the conversation, not the stored database.

**Worked example 1.** A learner connects the client to database `tool_lab`, creates table `practice_items`, then exits. Reconnecting to `tool_lab` can still find the table because the table belonged to the database, not to the old client process.

**Worked example 2.** The same server also has `production`. A session whose prompt identifies `tool_lab` does not change `production` when it runs an update. The database target, not the server name alone, determines the boundary.

**Practice sketches:** map client/server/database labels; predict persistence after disconnect; diagnose a command aimed at the wrong database; identify the safe practice target.

### `cpg-table-shape` — Model records as typed rows and columns

- **Capability:** describe a table’s row meaning and assign each supplied fact to one column with a suitable broad type family.
- **Representative task:** turn three lending records into a table shape with one row per loan and columns for identifiers and dates.
- **Why now:** creation, insertion, and querying all depend on an explicit row shape.
- **Error models:** puts several loans in one row; stores a date and a person name in the same column; treats a column heading as one stored record.
- **Prerequisite witnesses:** the result-contract lesson supplies grain; table design reuses “one row per what?” for stored records.
- **Unlocks:** writing a create-table statement and checking inserted rows.

**Teaching draft.** A table repeats one row shape. Each row represents one instance of the declared thing; each column names one attribute that has one type of value across rows. Choose the row meaning first, then columns. If a fact can repeat independently, forcing it into the same row is a warning that it may describe a different kind of record.

**Worked example 1.** One loan row can hold `loan_id`, `member_id`, `tool_id`, `borrowed_on`, `due_on`, and `returned_on`. Loan L8 and loan L9 occupy two rows even if the same member borrowed both, because the row meaning is one loan.

**Worked example 2.** A member’s name belongs with one member record, while each of that member’s loans belongs in the loan table. Repeating the name in every loan row would mix identity facts with event facts; keeping member ID on the loan preserves the connection without duplicating the name.

**Practice sketches:** choose row grain; separate member and loan facts; classify supplied text, integer, and date values; repair a table that packs repeated events into columns.

### `cpg-create-table` — Turn a row shape into an empty table

- **Capability:** construct and inspect a `CREATE TABLE` statement for a supplied name, columns, and data types.
- **Representative task:** create an empty loans table whose declared columns accept the supplied identifiers and dates.
- **Why now:** the learner has a row design but nowhere to store its instances.
- **Error models:** omits a column type; separates definitions incorrectly; expects creation to insert rows; confuses table name and column name.
- **Prerequisite witnesses:** selecting column definitions requires the table shape from `cpg-table-shape`.
- **Unlocks:** inserting and querying concrete rows.

**Teaching draft.** `CREATE TABLE` establishes a reusable row contract. Inside parentheses, each column definition pairs a name with a data type; commas separate definitions. Creation makes the structure, not the data. Inspect the declaration left to right against the planned row shape before loading anything.

**Worked example 1.** For a supplied `members` shape, `CREATE TABLE members (member_id integer, member_name text);` creates two typed slots per future row. It creates zero member rows.

**Worked example 2.** A draft `CREATE TABLE visits (visit_id, visited_on date);` is incomplete because `visit_id` has no declared type. Adding the supplied integer type repairs the row contract without inventing any visit data.

**Practice sketches:** assemble a statement from a schema card; diagnose missing types and punctuation; predict empty-table state; compare a declaration to sample rows.

### `cpg-insert-rows` — Map values into declared columns

- **Capability:** insert supplied rows using an explicit column list and verify the value-to-column mapping.
- **Representative task:** add two loan records and explain which value enters each column.
- **Why now:** an empty table cannot answer the lending-desk question.
- **Error models:** swaps values; gives a different value count than the column count; assumes insertion order can be recovered without an explicit mapping; confuses a date token with plain text.
- **Prerequisite witnesses:** insertion must target a created table and respect its declared shape.
- **Unlocks:** selection, filtering, and every later data transformation.

**Teaching draft.** An insert maps a value tuple to a column list by position. Make that mapping visible: name the destination columns, then place one value for each in the same order. Multiple tuples can add several rows, but every tuple must match the declared mapping.

**Worked example 1.** `INSERT INTO tools (tool_id, tool_name) VALUES (7, 'drill');` maps `7` to `tool_id` and the supplied text token to `tool_name`. The explicit list makes the meaning inspectable.

**Worked example 2.** With columns `(event_id, loan_id, returned_on)`, the tuple `('E4', DATE '2026-08-02', 'L4')` is wrong even though it has three values: the date and loan ID occupy each other’s positions. Reordering the values to match the columns repairs the event.

**Practice sketches:** trace column/value arrows; construct a two-row insert; diagnose count and order mismatches; transfer the mapping to a different table.

### `cpg-select-list` — Control the result columns

- **Capability:** write a select list that returns exactly the requested fields in the requested order.
- **Representative task:** return tool name followed by replacement cost without exposing unrelated columns.
- **Why now:** stored rows contain more facts than most answers should display.
- **Error models:** uses every column for a fixed output contract; reverses output order; selects a whole-row value when separate columns are required.
- **Prerequisite witnesses:** the learner must understand table columns and have rows to query.
- **Unlocks:** queries whose shape can be combined with filters, joins, and summaries.

**Teaching draft.** The expressions after `SELECT` form the output contract from left to right. Name only what the answer needs, in the order it needs it. A broad all-column selection is useful for quick inspection, but it is not a stable substitute for an explicit shape.

**Worked example 1.** From `tools(tool_id, tool_name, category, replacement_cost)`, a price sheet requesting name then cost uses `SELECT tool_name, replacement_cost FROM tools;`. Every source row contributes those two values in that order.

**Worked example 2.** `SELECT tools FROM tools;` can represent each source row as one composite value; it does not satisfy a contract asking for two separate headings. The repair names the two requested columns separately.

**Practice sketches:** construct a projection; predict headings; diagnose `*` against a contract; distinguish separate fields from one whole-row value.

### `cpg-filter-predicate` — Keep only rows that satisfy the rule

- **Capability:** choose and trace one `WHERE` predicate, including its boundary.
- **Representative task:** retain loans whose due date is strictly before a supplied cutoff and list the surviving IDs.
- **Why now:** projection shapes an answer, but the report still contains irrelevant rows.
- **Error models:** places the predicate in the select list; confuses `<` with `<=`; evaluates the condition once instead of per row; compares incompatible value types.
- **Prerequisite witnesses:** filtering applies to source rows and preserves the selected result shape.
- **Unlocks:** open-loan filters, targeted changes, and pre-aggregation input selection.

**Teaching draft.** `WHERE` asks the same true-or-false question of every source row. A row continues only when the predicate is true. Read the operator as part of the request: “before” is strict, while “on or before” includes the boundary. Trace boundary rows explicitly instead of relying on intuition.

**Worked example 1.** With due days 10, 12, and 15, `WHERE due_day < 12` keeps only 10. The row equal to 12 is the decisive boundary and does not pass.

**Worked example 2.** Putting `due_day < 12` after `SELECT` produces a true/false output column for every row rather than discarding rows. Moving it to `WHERE` changes membership instead of display.

**Practice sketches:** row-by-row traces; strict/inclusive discrimination; repair a Boolean projection; choose a predicate for a fresh operational rule.

### `cpg-null-state` — Test a missing value deliberately

- **Capability:** use `IS NULL` or `IS NOT NULL` to classify missing versus present scalar values under a supplied domain contract.
- **Representative task:** select loans whose missing return date means still open.
- **Why now:** the terminal report’s “open” state is encoded by absence, not by an ordinary comparison value.
- **Error models:** uses `= NULL`; equates null with empty text or zero; assumes the database knows the business meaning of absence.
- **Prerequisite witnesses:** null classification is used inside a row filter, so `cpg-filter-predicate` supplies row-by-row predicate tracing.
- **Unlocks:** current-loan reports and guarded updates that only affect still-open rows.

**Teaching draft.** `NULL` represents a missing or unknown value, so ordinary equality does not classify it as true. Use `IS NULL` for missing and `IS NOT NULL` for present. The schema contract supplies the business interpretation: in this course, a missing `returned_on` means the loan remains open.

**Worked example 1.** For return dates `(NULL, 2026-07-03, NULL)`, `WHERE returned_on IS NULL` keeps the first and third rows. `returned_on = NULL` does not find those rows.

**Worked example 2.** In a note column, `NULL` and `''` are distinct: one is missing, the other is present text of length zero. `IS NOT NULL` includes the empty string because a value is present.

**Practice sketches:** classify missing/present rows; repair equality-to-null; contrast null and empty text; apply a supplied domain meaning.

### `cpg-order-limit` — Make a top result deterministic

- **Capability:** order rows by explicit keys and use a unique final tie-breaker before taking a limited prefix.
- **Representative task:** return the next three due loans in stable due-date and loan-ID order.
- **Why now:** a correct set of overdue rows is not yet a dependable work queue.
- **Error models:** assumes storage order; reverses ascending/descending intent; uses a nonunique key with a limit; treats limiting as filtering by value.
- **Prerequisite witnesses:** ordering acts on the result produced by selection and filtering.
- **Unlocks:** stable operational reports and repeatable top-N decisions.

**Teaching draft.** `ORDER BY` controls presentation order. Use `ASC` for smallest/earliest first and `DESC` for largest/latest first. If a later `LIMIT` chooses only a prefix, add enough keys to resolve ties; a unique final key makes the chosen prefix repeatable for unchanged data.

**Worked example 1.** Due dates 2026-08-01, 2026-07-30, and 2026-08-02 sorted ascending put July 30 first. `LIMIT 1` then selects that earliest loan.

**Worked example 2.** Two loans share 2026-08-01. Ordering only by due date leaves their internal order unresolved; adding `loan_id ASC` decides which tied row appears first.

**Practice sketches:** predict ordered sequences; choose direction; repair an unstable top-N; distinguish sorting from membership filtering.

### `cpg-join-match` — Pair rows through an equality condition

- **Capability:** trace an inner join by pairing each left row with right rows that satisfy a supplied equality condition.
- **Representative task:** attach each loan’s tool name by matching `loans.tool_id` to `tools.tool_id`.
- **Why now:** the report needs human-readable facts stored in different tables.
- **Error models:** pairs rows by position; omits table qualification on ambiguous names; assumes unmatched rows survive; joins on similarly named but semantically different fields.
- **Prerequisite witnesses:** the learner must read rows/columns and control result fields before combining table shapes.
- **Unlocks:** multi-table lending reports.

**Teaching draft.** An inner join forms candidate row pairs and keeps pairs whose `ON` condition is true. The equality condition states the relationship; row order does not. Qualify repeated column names so each side of the match is visible.

**Worked example 1.** Loan L2 has `tool_id = 7`; the tools row `(7, drill)` matches, so the joined row can display `L2, drill`. A tools row with ID 9 does not pair with L2.

**Worked example 2.** Two sales rows both name cart C1, and one carts row has name C1. Each sale independently matches that same cart row, producing two joined rows—not one row per distinct cart.

**Practice sketches:** draw pairing arrows; predict joined rows; repair a positional pairing; choose the relationship key from supplied schemas.

### `cpg-left-join` — Preserve the reporting side when no match exists

- **Capability:** choose and trace a left join when every row from one side must appear, representing absent matches with nulls.
- **Representative task:** list every member and any current loan, including members with none.
- **Why now:** an inner join silently removes exactly the “none” cases some reports need to reveal.
- **Error models:** assumes left/right wording is cosmetic; filters a right-side column afterward and accidentally removes unmatched rows; invents a matching row instead of null extension.
- **Prerequisite witnesses:** understanding match pairs from `cpg-join-match` is required to identify what an outer join preserves.
- **Unlocks:** complete rosters and zero/missing-case reports.

**Teaching draft.** A left join performs the matches, then preserves each unmatched left row by supplying nulls for the right-side fields. Choose the left table from the reporting promise: if the request says “every member,” members must be on the preserved side.

**Worked example 1.** Members 1 and 2 exist, but only member 1 has a matching loan. A members-left-loans join returns member 1 with its loan and member 2 with null loan fields.

**Worked example 2.** Adding `WHERE loans.loan_id IS NOT NULL` after that left join removes member 2 again. That may be intentional, but it no longer fulfills “every member.”

**Practice sketches:** choose the preserved side; trace null-extended rows; diagnose a post-join filter; compare inner and left outputs.

### `cpg-aggregate-measure` — Compress an input set into one value

- **Capability:** choose an aggregate function that matches a one-value question and compute it over the exact input set.
- **Representative task:** count current loans after an open-state filter.
- **Why now:** operational questions often ask how many, total, average, smallest, or largest rather than requesting every detail row.
- **Error models:** counts before filtering; chooses a valid but wrong aggregate; assumes an aggregate returns one source row; ignores the input set.
- **Prerequisite witnesses:** the learner must form the intended rows with `WHERE` before compressing them.
- **Unlocks:** per-member summaries and report checks.

**Teaching draft.** An aggregate answers one scalar question about an input set. `COUNT(*)` asks how many rows; `SUM`, `AVG`, `MIN`, and `MAX` ask different questions about supplied values. Form the input set first, then choose the function from the question—not from habit.

**Worked example 1.** Four loans contain three open rows after filtering. `COUNT(*)` over that filtered set returns 3, regardless of how many columns each row has.

**Worked example 2.** Costs 10, 20, and 60 have sum 90, average 30, minimum 10, and maximum 60. Every function is valid, but only one answers “total replacement cost.”

**Practice sketches:** identify input rows; match questions to functions; compute a result; diagnose aggregation over the wrong set.

### `cpg-group-summary` — Produce one aggregate result per key

- **Capability:** partition rows by a group key and compute one aggregate result in each group.
- **Representative task:** count open loans per member and state the result grain.
- **Why now:** one overall count cannot show which member has how many loans.
- **Error models:** expects one row per source record; selects an ungrouped ordinary column; treats a missing key as a zero-count group; confuses row filtering and group filtering.
- **Prerequisite witnesses:** grouping repeats the aggregate capability over buckets and depends on the selected input set.
- **Unlocks:** per-member workload reports and group thresholds.

**Teaching draft.** `GROUP BY` partitions the current input rows into buckets sharing a key. The aggregate runs independently in each bucket, so the result grain becomes one row per represented key. Selected ordinary fields must have one well-defined value for each group; the group key does, while an arbitrary detail ID usually does not.

**Worked example 1.** Open loans belong to member IDs 4, 4, and 9. Grouping by member ID creates buckets `{4: two rows, 9: one row}` and produces counts `(4, 2)` and `(9, 1)`.

**Worked example 2.** A member with no loan row does not form a group when the query starts from loans. Showing zero requires preserving the member roster first, not imagining an empty bucket.

**Practice sketches:** assign rows to buckets; compute group summaries; repair an invalid selected detail column; explain absent zero groups.

### `cpg-having-stage` — Filter rows and group results at the right stages

- **Capability:** place source-row predicates in `WHERE` and aggregate-result predicates in `HAVING`.
- **Representative task:** among open loans, keep only members with at least two.
- **Why now:** the report needs both an input-state rule and a threshold on completed summaries.
- **Error models:** puts `COUNT(*)` in `WHERE`; applies the open-state rule after grouping; uses a select alias where the aggregate expression is required; cannot explain intermediate rows.
- **Prerequisite witnesses:** the learner must understand both row filtering and grouped aggregates.
- **Unlocks:** precise operational thresholds and the final report pipeline.

**Teaching draft.** Place a condition at the earliest stage where its referenced value exists. Source columns exist before grouping, so row membership belongs in `WHERE`. A group count or average exists only after aggregation, so a threshold on it belongs in `HAVING`. Trace both intermediate states to prove the placement.

**Worked example 1.** Seven loan rows become five open rows after `WHERE`. Grouping those five produces counts 2, 1, and 2; `HAVING COUNT(*) >= 2` then keeps the first and third summaries.

**Worked example 2.** `WHERE COUNT(*) >= 2` cannot work because no group count exists at that stage. Moving the threshold to `HAVING` preserves the intended two-stage logic.

**Practice sketches:** clause placement; intermediate-set traces; repair a stage error; transfer from counts to averages.

### `cpg-update-guard` — Change exactly the rows selected by a guard

- **Capability:** construct and trace a targeted `UPDATE` using `SET` and a supplied `WHERE` guard.
- **Representative task:** set one loan’s return date only when its ID matches and it is still open.
- **Why now:** the report identifies a real-world state that eventually changes.
- **Error models:** omits `WHERE`; uses a nonunique descriptive field; assumes a successful statement changed one row; changes a closed loan again.
- **Prerequisite witnesses:** update targeting reuses row predicates and null-state tests.
- **Unlocks:** the safe return transaction.

**Teaching draft.** `UPDATE` names the table, `SET` names the new values, and `WHERE` is the guard selecting recipients. Trace the guard against every supplied row before accepting the change. A compound identity-and-state guard can express both “this loan” and “only if it is still open.”

**Worked example 1.** Three loans have unique IDs; only L7 is open. A guard on `loan_id = 'L7' AND returned_on IS NULL` selects L7, so only its date changes. The other rows remain as they were.

**Worked example 2.** `UPDATE loans SET returned_on = ...;` has no guard and therefore selects every row. The database cannot infer the intended ID from the assignment.

**Practice sketches:** trace target sets; construct a compound guard from supplied tokens; repair unguarded SQL; interpret zero/one/many affected rows.

### `cpg-transaction-decision` — Verify tentative work before one finish

- **Capability:** use `BEGIN`, in-transaction observations, and exactly one of `COMMIT` or `ROLLBACK` to control a bounded multi-statement change.
- **Representative task:** update a loan, insert a return event, compare command counts and keyed rows, then choose the justified terminal command.
- **Why now:** the terminal state consists of two records that must agree or remain absent together.
- **Error models:** commits because statements had no syntax error; runs both terminal commands; believes rollback erases earlier committed work; checks only counts and not values.
- **Prerequisite witnesses:** the learner must target an update and map an inserted row before grouping them into one change unit.
- **Unlocks:** the final safe-return workflow.

**Teaching draft.** A transaction marks a unit of tentative work. `BEGIN` opens it. Statements and checks run inside it. `COMMIT` makes the unit permanent; `ROLLBACK` cancels the unit’s tentative changes. Decide from evidence: expected command counts plus keyed records whose identities and values agree. Execute one terminal action, never both as alternatives.

**Worked example 1.** An update reports one row, an event insert reports one row, and keyed checks show the same loan and date. Every invariant passes, so `COMMIT` makes both records permanent.

**Worked example 2.** Both commands report one row, but the event names loan L9 while the updated row is L8. Counts alone pass; values fail. `ROLLBACK` removes both tentative changes, leaving the previously committed state intact.

**Practice sketches:** choose commit/rollback from evidence ledgers; predict post-rollback state; diagnose count-only verification; order transaction steps.

### `cpg-report-capstone` — Build and explain the overdue work queue

- **Capability:** compose projection, joins, row filters, and deterministic ordering into the requested report and trace one result row to its sources.
- **Representative task:** answer the representative open-before-cutoff lending question with member and tool names, earliest first.
- **Why now:** the component query capabilities must become one usable answer rather than isolated clause exercises.
- **Error models:** loses report grain in a join; filters after limiting; joins through the wrong key; displays the right rows in unstable order; cannot justify a row from source evidence.
- **Prerequisite witnesses:** the capstone necessarily projects fields, filters open/cutoff rows, joins loans to member/tool facts, and orders the survivors.
- **Unlocks:** the report half of the terminal performance.

**Teaching draft.** Compose from the result contract. Start at the table whose rows match the report grain, join only the lookup facts the output needs, filter membership, then order the surviving rows. Read the finished query as a pipeline and trace at least one output row backward to the matching source records.

**Worked example 1.** Four loans enter. One is returned, one is on the strict cutoff, and two are open before it. Each survivor matches one member and one tool; ordering by due date then loan ID yields a stable two-row work queue.

**Worked example 2.** A draft starts from members and produces one row per member, hiding a member’s second overdue loan. Restoring loans as the grain-preserving source repairs the contract before any syntax polishing.

**Practice sketches:** construct the full query from a schema card; trace a row; diagnose wrong grain/key/order; adapt the pipeline to a repair-ticket context.

### `cpg-safe-return-capstone` — Record a return only when every check agrees

- **Capability:** construct, verify, and finish a two-record return transaction, or repair and retry after rollback.
- **Representative task:** close supplied loan Q41, insert supplied event E41, verify counts and keyed values, then commit; diagnose a mismatched case and roll it back.
- **Why now:** this is the change half of the promised destination and exercises the query capabilities as verification tools.
- **Error models:** broad update guard; implicit insert mapping; missing keyed check; commits inconsistent identities/dates; describes a rollback without its final committed outcome.
- **Prerequisite witnesses:** requires explicit insert mapping, null-aware update guard, transaction control, and selected verification queries.
- **Unlocks:** the complete terminal performance.

**Teaching draft.** Treat the workflow as a verification gate. Inside one transaction: target the still-open loan, add one explicitly mapped event, inspect both command counts, inspect both records by their supplied keys, and compare loan ID and date across them. Commit only when all checks agree. Otherwise roll back, state the unchanged committed outcome, and repair the faulty statement before a new attempt.

**Worked example 1.** Q41 begins open and E41 is unused. The guarded update and explicit event insert each affect one row; checks show `(Q41, 2026-10-06)` and `(E41, Q41, 2026-10-06)`. Identity, cardinality, and date all agree, so one `COMMIT` completes the return.

**Worked example 2.** B12 is updated, but event EA12 names B13. Both counts are one, yet the keyed values disagree. One `ROLLBACK` leaves B12 open and EA12 absent; the later retry changes the event’s loan ID to B12.

**Practice sketches:** write a successful workflow; diagnose wrong update key, wrong event key, and wrong date; supply a missing verification query; state outcomes after commit versus rollback.

## Planned prerequisite witnesses

- `cpg-table-shape -> cpg-create-table`: column definitions cannot be checked without the planned row shape.
- `cpg-create-table -> cpg-insert-rows`: insertion needs a target table and declared mapping.
- `cpg-table-shape -> cpg-select-list`: projection names fields from a known table shape.
- `cpg-insert-rows -> cpg-select-list`: concrete query traces need stored rows.
- `cpg-select-list -> cpg-filter-predicate`: filtered queries still require an output shape.
- `cpg-filter-predicate -> cpg-null-state`: open-state classification is a specialized row predicate.
- `cpg-filter-predicate -> cpg-order-limit`: ordering and limiting operate on the selected row set.
- `cpg-select-list -> cpg-join-match`: a joined answer must select fields from a combined shape.
- `cpg-join-match -> cpg-left-join`: preservation is defined relative to ordinary matching.
- `cpg-filter-predicate -> cpg-aggregate-measure`: a filtered aggregate must form its input set first.
- `cpg-aggregate-measure -> cpg-group-summary`: grouped summaries repeat aggregation per bucket.
- `cpg-group-summary -> cpg-having-stage` and `cpg-filter-predicate -> cpg-having-stage`: stage placement needs both row and group semantics.
- `cpg-null-state -> cpg-update-guard` and `cpg-filter-predicate -> cpg-update-guard`: the safe guard tests identity and open state.
- `cpg-update-guard -> cpg-transaction-decision` and `cpg-insert-rows -> cpg-transaction-decision`: the transaction composes a targeted update with an explicitly mapped event insert.
- `cpg-join-match`, `cpg-null-state`, and `cpg-order-limit -> cpg-report-capstone`: the report necessarily performs each capability.
- `cpg-report-capstone`, `cpg-update-guard`, and `cpg-transaction-decision -> cpg-safe-return-capstone`: the final workflow uses selected queries as checks around the change.

`cpg-orientation-result-contract` is intentionally ungated and first. `cpg-session-target` is a second independent root: knowing the execution boundary is operationally required but not a learning prerequisite for reasoning about table shapes on paper. No hard edge is added merely to enforce narrative order.

## Planned representations

- Orientation: question-to-result-contract flow diagram; learner labels grain, fields, and inclusion rule.
- Table shape: two-table entity/event split diagram; learner traces repeated loans away from member identity.
- Insert: exact column-to-value mapping table; structured text is clearer than a separate image.
- Filter and null: row-gate tables showing predicate result and survival.
- Ordering: ordered-card diagram with a tie-breaker lane.
- Inner versus left join: pairing diagrams with unmatched-row preservation.
- Aggregate/group/HAVING: staged pipeline diagrams exposing intermediate sets and buckets.
- Transaction and safe-return capstone: state/verification-gate diagrams with one terminal branch.
- Literal SQL remains in fenced code blocks; small exact datasets remain Markdown tables.

Every created artifact must be attached to an example or problem that asks the learner to trace, compare, or diagnose it. If grounding narrows a capability until a diagram becomes redundant, the change log will record the structured-text replacement.

## Phase-barrier disclosure

Earlier workspace conversation exposed the subject, the two source filenames, and a handful of broad topic labels from other PostgreSQL graph artifacts (joins, grouping, transactions). Their lesson bodies and the two declared source bodies were not opened during this Phase 1 run. The ladder above was derived backward from the report-and-safe-change destination. The final source-shape audit will treat those previously visible labels as a contamination risk rather than claiming a perfectly blind design.

## Change log

- **2026-07-15 — freeze:** learner contract, terminal performance, seventeen-node ladder, teaching prose, examples, error models, witnesses, and representation plan frozen before reopening `course-sources/tutorial.md` or `course-sources/tutorial-sql.md` in this run.
- **2026-07-15 — remove `cpg-null-state`:** the declared PostgreSQL tutorial pages show nulls in outer-join output but do not teach scalar `IS NULL`/`IS NOT NULL` predicates or three-valued comparison behavior. Final report and update cases use a supplied `status` value and ordinary equality instead. Downstream witnesses are rewired from null testing to `cpg-filter-predicate`.
- **2026-07-15 — retarget `cpg-order-limit` to `cpg-order-rows`:** PostgreSQL Tutorial §2.5 teaches `ORDER BY` and multi-key ordering but not `LIMIT`. The final course teaches deterministic ordering of the complete result and makes no top-N claim.
- **2026-07-15 — narrow `cpg-table-shape`:** PostgreSQL Tutorial §2.2 supports named tables, same-shaped rows, named columns, and column data types, but not the draft's general entity/event decomposition rule. Final tasks read and repair supplied row shapes; they do not teach normalization.
- **2026-07-15 — narrow `cpg-select-list`:** PostgreSQL Tutorial §2.5 supports explicit select lists, expressions, aliases, and the production-code warning about `SELECT *`; it does not teach the draft's whole-row composite example. That example is removed.
- **2026-07-15 — narrow update and transaction verification:** §§2.8 and 3.4 support guarded updates, inspecting changed state, and all-or-nothing `BEGIN`/`COMMIT`/`ROLLBACK`. They do not ground command-tag cardinality checks or the full draft verification ledger. Final transaction problems supply bounded table states and ask learners to trace statements, choose one terminal action, and predict committed outcomes; no command-count claim is taught.
- **2026-07-15 — retarget `cpg-safe-return-capstone` to `cpg-atomic-return-capstone`:** the terminal change remains a loan update plus matching event insert, but success is established by tracing supplied rows and explicit value mapping before choosing `COMMIT`; discovered mismatches require `ROLLBACK`. This preserves the all-or-nothing destination without claims beyond the tutorial.
- **2026-07-15 — narrow literal handling:** final construction prompts supply exact quoted text/date tokens in the unambiguous `YYYY-MM-DD` form used by Tutorial §2.4. The course assesses mapping and clause composition, not typed-literal syntax or coercion rules.
