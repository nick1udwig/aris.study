# Your Own Numbers: PostgreSQL from Zero — teaching draft (frozen 2026-07-14)

Course ID: `postgresql-tutorial-fable-xhigh-v0`

## Honesty note on the phase barrier

Before writing this draft I inspected only: the user's request, the two file
names (`course-sources/tutorial.md`, `course-sources/tutorial-sql.md`), their
first heading lines ("Part I. Tutorial", "Chapter 2. The SQL Language", both
pointing at postgresql.org/docs/current), their byte sizes (~4 KB total,
implying they are navigation indexes), and the corpus-scope convention used by
a prior run's source map (the indexes' linked version-pinned PostgreSQL doc
pages count as the declared corpus). I did not read the body of either file.

Separately: I already know SQL and the general shape of the PostgreSQL
tutorial from prior knowledge. Per the skill, I do not pretend otherwise. The
design below is derived backward from the learner destination, and the
source-shape audit will have to explain every structural match with the
corpus's own organization — SQL pedagogy has a fairly canonical spine
(project → filter → combine → summarize → modify), so matches are expected and
each will need a pedagogical justification that survives without the source.

## Learner contract

- **Target learner.** A working adult — analyst, ops person, support engineer,
  small-business owner — whose numbers live in a PostgreSQL database that
  someone else set up. They are comfortable with spreadsheets (rows, columns,
  headers, simple formulas) and can open a terminal and run commands. They
  have never written SQL and do not program.
- **Why they are here.** They are tired of exporting CSVs and begging a
  developer every time they need an answer. They want to ask the database
  their own questions and safely fix their own small data mistakes.
- **Modalities.** Text, SQL in fenced code blocks, small result tables, static
  SVG diagrams. No audio/video. All practice is paper-executable: prompts
  supply the tables and rows, so no live server is needed to answer problems
  (though the learner is encouraged to type along).
- **Tools required.** A running PostgreSQL server they may create databases
  on; the `psql` command-line client; a terminal.
- **Assumed knowledge (explicit).**
  - Opening a terminal and running a command.
  - Spreadsheet-style data: rows, columns, column headers.
  - Whole-number and decimal arithmetic; reading calendar dates written as
    YYYY-MM-DD (the format itself is supplied where used).
- **Scope.** Creating a database; defining tables with typed columns;
  inserting rows; reading data back with projection, filtering, ordering,
  de-duplication; missing values; inner and left outer joins; aggregates,
  grouped aggregates, HAVING, and comparing rows against an aggregate with a
  subquery; UPDATE and DELETE; wrapping risky changes in a transaction; one
  synthesis lesson assembling the month-end report.
- **Exclusions (deliberate).** Installation and server administration; views;
  foreign keys and other constraints; indexes and performance; window
  functions; inheritance; permissions/roles; any client other than psql;
  schema migration practice. These are named in the orientation as "later,"
  not smuggled in.
- **Evidence corpus.** `course-sources/tutorial.md` and
  `course-sources/tutorial-sql.md` — navigation indexes into the official
  PostgreSQL tutorial (Part I and its Chapter 2) — together with the
  version-pinned PostgreSQL documentation pages they link to. No other
  source may be cited.
- **Promise (one sentence).** Stop asking someone else for your own numbers:
  by the end you can pull answers out of a live PostgreSQL database yourself —
  filtered, grouped, joined — and correct a bad row without endangering the
  rest.

## Terminal performance and representative case

**Terminal performance.** Given psql access to a fresh PostgreSQL server and
the raw records of a small business (two related tables' worth of data), the
learner can, unaided:

1. create a database, define appropriately typed tables, and load the rows;
2. produce a month-end report: the distinct flavors sold, total revenue per
   cart, and the single best sales day found by comparing rows against an
   aggregate — using projection, filtering, ordering, joins, and grouping;
3. repair a known data-entry error by updating exactly the intended row inside
   a transaction, verifying the change before committing — and remove bad rows
   the same way.

**Representative case (used throughout).** *Three Cart Creamery* runs three
ice-cream carts — **Bumble**, **Clementine**, **Juniper** — in the towns of
Riverton and Fairview. Every evening each cart texts in its numbers, and the
owner pastes them into an ever-growing spreadsheet. At month's end the owner
needs: which flavors did we actually sell? which cart earned the most? what
was our single best day? And someone fat-fingered Tuesday's revenue for
Bumble, which has to be fixed without breaking anything else. The course opens
on this scene and ends with the learner producing that report and that fix in
psql.

Canonical tables (recurring context):

```sql
CREATE TABLE carts (
    name        varchar(40),
    home_city   varchar(40),
    first_day   date
);

CREATE TABLE sales (
    cart        varchar(40),
    sale_date   date,
    flavor      varchar(40),
    scoops      int,
    revenue     real
);
```

Canonical rows (subsets reused in lessons; scoop price is 3.50, so revenue
should equal scoops × 3.50 — deliberate, so mismatches are findable):

```
carts:  Bumble | Riverton | 2025-04-12
        Clementine | Riverton | 2025-06-30
        Juniper | Fairview | 2026-03-02

sales:  Bumble     | 2026-06-05 | Vanilla    | 41 | 143.50
        Bumble     | 2026-06-06 | Strawberry | 28 |  98.00
        Clementine | 2026-06-05 | Vanilla    | 12 |  42.00
        Clementine | 2026-06-06 | Mango      | 51 | 178.50
        Juniper    | 2026-06-06 | Vanilla    | 33 | 115.50
        Juniper    | 2026-06-07 | Mango      | 15 |  52.50
```

## Node ladder (backward-chained)

Chaining backward from the terminal performance. Each candidate records the
task step of its parent that fails without it (the dependency witness).
Chains bottom out in the assumed knowledge above.

```yaml
- id: pg-orientation           # tagged course-orientation
  capability: Read a small relational table as a set of uniform facts and judge whether given tables can answer a business question.
  representative_task: Shown the carts and sales tables and the question "which cart earned the most in June?", say whether the data suffices and point to the columns and rows involved.
  why_now: The learner's month-end pain is the reason the course exists; seeing data as recombinable facts is the first move away from "one big spreadsheet."
  error_models:
    - treats the database as one big grid rather than several single-purpose tables
    - assumes information is stored that no column actually records
    - misses that answering requires combining two tables
  prerequisite_witnesses:
    - needs: spreadsheet rows/columns (assumed)
      step: recognizing column headers as named attributes
  unlocks: Everything; also the vocabulary (table, row, column) every later prompt uses.

- id: pg-first-session
  capability: Create a database, open a psql session to it, run a complete command, and leave.
  representative_task: On a fresh server, create a database named creamery, connect with psql, run one command that returns the server's answer, and quit.
  why_now: Nothing else can even be attempted without a database and a working prompt.
  error_models:
    - types a command without the terminating semicolon and concludes psql hung
    - runs shell commands (createdb) inside psql, or SQL at the shell prompt
    - believes the server is one database rather than a host of many named databases
  prerequisite_witnesses:
    - needs: terminal basics (assumed)
      step: running createdb and psql at the shell prompt
  unlocks: pg-define-tables (every later statement is typed into this session).

- id: pg-define-tables
  capability: Define a table with appropriately typed columns; remove a table.
  representative_task: Create the sales table with text-like, integer, real, and date columns; then drop a scratch table.
  why_now: The learner's records need a home before any row can be stored; the terminal task's step 1 fails here first.
  error_models:
    - declares every column a text type, losing arithmetic and date ordering
    - writes type before name or omits commas/parentheses
    - picks an integer type for money-like decimal values
    - confuses dropping a table with emptying it
  prerequisite_witnesses:
    - needs: pg-first-session
      step: typing the multi-line CREATE TABLE statement into psql and ending it with a semicolon
  unlocks: pg-insert-rows, pg-read-columns.

- id: pg-insert-rows
  capability: Insert rows with VALUES, both positional and with named columns, quoting text and dates correctly.
  representative_task: Load three sales rows: one positional, one with named columns in a different order, one omitting an unknown value.
  why_now: The tables are empty; the month's records have to get in before anything can be asked of them.
  error_models:
    - leaves single quotes off text or date values, or uses double quotes
    - lists values in an order that does not match the columns
    - assumes columns may be silently skipped in the positional form
  prerequisite_witnesses:
    - needs: pg-define-tables
      step: matching each VALUES entry to the target table's declared columns and types
  unlocks: pg-read-columns' motivation; pg-update-rows (SET uses the same typed-literal syntax).

- id: pg-read-columns
  capability: Retrieve chosen columns and computed expressions from a table, labeling computed output.
  representative_task: From sales, list cart, scoops, and revenue-per-scoop (revenue / scoops) labeled per_scoop.
  why_now: This is the first payoff — the database talks back; every question in the report starts as a SELECT.
  error_models:
    - reaches for "select everything" and hunts columns by eye instead of naming them
    - believes SELECT changes the stored table
    - cannot label a computed column, so results are unreadable
  prerequisite_witnesses:
    - needs: pg-define-tables
      step: naming output columns requires knowing tables expose named, typed columns
  unlocks: pg-filter-rows, pg-sort-results, pg-deduplicate-results.

- id: pg-filter-rows
  capability: Keep only the rows satisfying a boolean condition (comparisons, AND/OR).
  representative_task: List Bumble's sales of at least 100.00 revenue in June 2026.
  why_now: Real questions are almost never about all rows; "which cart", "in June", "over 100" are all filters.
  error_models:
    - writes two contradictory equalities with AND (cart = 'Bumble' AND cart = 'Juniper') expecting both carts
    - drops quotes on compared text/dates
    - misplaces OR so a date bound applies to only one alternative
  prerequisite_witnesses:
    - needs: pg-read-columns
      step: a filtered question still needs its output columns projected
  unlocks: joins (whose matching condition is a filter), aggregates over subsets, targeted UPDATE/DELETE.

- id: pg-sort-results
  capability: Order results by one or more keys with chosen directions.
  representative_task: List sales best-day-first (revenue descending), ties broken by date ascending.
  why_now: The owner reads reports top-down; "best day" is only visible when the best row is on top.
  error_models:
    - trusts the unordered result order to be meaningful or stable
    - applies DESC to the wrong key in a multi-key sort
    - expects text-typed digits to sort numerically
  prerequisite_witnesses:
    - needs: pg-read-columns
      step: ORDER BY attaches to a projected result list
  unlocks: readable reports; "top row = answer" tasks in the capstone.

- id: pg-deduplicate-results
  capability: Collapse duplicate result rows with DISTINCT and predict what counts as a duplicate.
  representative_task: Produce the list of distinct flavors sold this month.
  why_now: "Which flavors did we actually sell?" is literally a de-duplication question in the report.
  error_models:
    - expects DISTINCT to apply to the first column only rather than the whole result row
    - reaches for DISTINCT to paper over a wrong query that produced spurious duplicates
    - believes DISTINCT changes stored data
  prerequisite_witnesses:
    - needs: pg-read-columns
      step: duplicates are duplicates of the projected row, so projection must be understood first
  unlocks: clean report lists; contrast with GROUP BY later.

- id: pg-missing-values
  capability: Recognize NULL as "unknown," test for it with IS NULL / IS NOT NULL, and predict how it behaves in comparisons and arithmetic.
  representative_task: Find sales rows whose scoops count was never texted in, and explain why scoops > 0 misses them.
  why_now: The cart crews forget to text numbers; the learner's filters silently drop those rows and the report lies.
  error_models:
    - writes = NULL and gets no rows
    - reads NULL as zero or empty string
    - assumes WHERE x > 5 OR x <= 5 covers every row
  prerequisite_witnesses:
    - needs: pg-filter-rows
      step: IS NULL is a WHERE-clause test; predicting filter behavior on NULL requires filtering
  unlocks: reading outer-join results; honest aggregates over incomplete data.

- id: pg-join-tables
  capability: Combine rows from two tables by matching column values, qualifying ambiguous names, using aliases.
  representative_task: List each June sale with the home city of the cart that made it.
  why_now: The report needs facts that live in two tables at once (sales numbers + cart facts); no single table answers it.
  error_models:
    - omits the matching condition and gets every cart paired with every sale
    - writes an unqualified column name that exists in both tables and hits an ambiguity error
    - expects carts with no sales to appear in the joined result
  prerequisite_witnesses:
    - needs: pg-filter-rows
      step: the join's matching rule is a condition comparing columns across tables
  unlocks: pg-outer-joins; city-level report lines in the capstone.

- id: pg-outer-joins
  capability: Use a left outer join to keep unmatched rows from one table, and read the NULL-filled columns correctly.
  representative_task: List all three carts with their June 6 sales, keeping carts that sold nothing that day.
  why_now: "Which cart sold nothing?" is a real management question that the inner join structurally cannot answer — the interesting rows are the missing ones.
  error_models:
    - confuses which side of LEFT JOIN is preserved
    - reads NULL-filled columns as recorded zeros
    - expects an inner join plus wishful thinking to show absent carts
  prerequisite_witnesses:
    - needs: pg-join-tables
      step: an outer join is read as "the inner join, plus preserved leftovers," so matched pairs must be identifiable first
    - needs: pg-missing-values
      step: the preserved rows' filled-in columns are NULL and must be interpreted as unknown, not zero
  unlocks: absence-detection queries in the capstone's checks.

- id: pg-aggregate-functions
  capability: Collapse the selected rows into one summary value with count/sum/avg/max/min, filtering inputs first with WHERE.
  representative_task: Total June revenue across the fleet; then only Riverton carts' revenue.
  why_now: The owner doesn't want six rows, they want one number — "how much did we make?"
  error_models:
    - mixes an aggregate with a bare column in one SELECT and can't interpret the error
    - puts an aggregate inside WHERE
    - forgets that WHERE trims the rows before the aggregate sees them
  prerequisite_witnesses:
    - needs: pg-filter-rows
      step: "June revenue" aggregates only rows passing a date filter
  unlocks: pg-aggregate-subqueries, pg-group-by.

- id: pg-aggregate-subqueries
  capability: Compare rows against an aggregate by computing it in a parenthesized subquery.
  representative_task: Find the sale row(s) whose revenue equals the month's maximum revenue.
  why_now: "What was our best day?" needs each row compared to a fleet-wide number — and WHERE refuses to hold an aggregate, so the learner just hit a wall this opens.
  error_models:
    - writes WHERE revenue = max(revenue) and misreads the error as a typo
    - forgets the parentheses around the subquery
    - computes the aggregate over the wrong row set (unfiltered subquery)
  prerequisite_witnesses:
    - needs: pg-aggregate-functions
      step: the subquery is itself an aggregate query and the outer WHERE's failure must be understood as "aggregate in the wrong place"
  unlocks: the capstone's best-day line.

- id: pg-group-by
  capability: Produce one summary row per group with GROUP BY.
  representative_task: Total revenue per cart for June.
  why_now: The report's centerpiece — "revenue per cart" — is one line per cart, which no single aggregate can produce.
  error_models:
    - selects a column that is neither grouped nor aggregated
    - groups by the aggregated value instead of the identity column
    - expects one output row per input row
  prerequisite_witnesses:
    - needs: pg-aggregate-functions
      step: each group's summary value is computed by an aggregate
  unlocks: pg-having; the per-cart report lines.

- id: pg-having
  capability: Filter grouped results with HAVING and choose correctly between WHERE (rows, before) and HAVING (groups, after).
  representative_task: Show only carts whose June total exceeds 200.00.
  why_now: The owner asks about qualifying groups ("carts that cleared 200"), and WHERE — the only filter the learner has — cannot see group totals.
  error_models:
    - puts the aggregate condition in WHERE
    - uses HAVING for a plain row condition and wonders why it feels wrong
    - misorders clauses
  prerequisite_witnesses:
    - needs: pg-group-by
      step: HAVING's condition tests per-group summaries, which exist only after grouping
  unlocks: precise report thresholds.

- id: pg-update-rows
  capability: Change chosen column values in exactly the intended rows with UPDATE … SET … WHERE.
  representative_task: Fix Bumble's mistyped June 6 revenue to the correct value, touching no other row.
  why_now: The terminal task's repair step; the typo in Tuesday's numbers has been haunting the storyline since the orientation.
  error_models:
    - omits WHERE and silently rewrites every row
    - confuses SET's assignment with a comparison
    - targets rows too loosely (matches more than the intended row)
  prerequisite_witnesses:
    - needs: pg-filter-rows
      step: the WHERE that scopes the update is exactly the row-targeting skill
    - needs: pg-insert-rows
      step: SET's right-hand values use the same typed-literal syntax as VALUES
  unlocks: pg-safe-changes.

- id: pg-delete-rows
  capability: Remove exactly the intended rows with DELETE FROM … WHERE, and know the bare DELETE removes everything.
  representative_task: Remove the sales rows for a day the health inspector voided, and nothing else.
  why_now: Bad rows (spoiled batch, duplicate texts) must go; and the learner needs the fear of the WHERE-less DELETE installed before they ever type one.
  error_models:
    - runs DELETE without WHERE and empties the table
    - confuses DELETE (rows) with DROP (the table itself)
    - writes a predicate that catches neighboring rows
  prerequisite_witnesses:
    - needs: pg-filter-rows
      step: choosing which rows die is a predicate
  unlocks: pg-safe-changes.

- id: pg-safe-changes
  capability: Wrap a risky change in BEGIN … verify … COMMIT/ROLLBACK, understanding all-or-nothing visibility.
  representative_task: Inside a transaction, run the revenue fix, re-select the row to verify, then commit — or roll back on seeing a mistake.
  why_now: The learner now owns statements that can destroy data in one line; this is the seatbelt, and the terminal task requires the fix be verified before it is permanent.
  error_models:
    - believes a committed change can be rolled back
    - doesn't realize each bare statement commits immediately on its own
    - checks the fix from a SELECT but forgets to COMMIT, losing the fix
  prerequisite_witnesses:
    - needs: pg-update-rows
      step: the guarded change being verified is an UPDATE
    - needs: pg-delete-rows
      step: the other guarded change rehearsed is a DELETE
  unlocks: the terminal repair, done like a professional.

- id: pg-month-end-report
  capability: Decompose a multi-part business question and assemble the right combination of joins, filters, grouping, ordering, and subqueries to answer each part.
  representative_task: Produce the June report: distinct flavors; revenue per cart (with home city); the best single day fleet-wide.
  why_now: This is the destination itself; every prior lesson was a step of this task.
  error_models:
    - answers a per-group question with one global aggregate (or vice versa)
    - joins when grouping is needed, or groups when a join is needed
    - assembles clauses in an illegal order
  prerequisite_witnesses:
    - needs: pg-group-by
      step: revenue per cart
    - needs: pg-join-tables
      step: attaching home_city to per-cart lines
    - needs: pg-deduplicate-results
      step: the distinct flavor list
    - needs: pg-aggregate-subqueries
      step: the best-day row found by comparing to max
    - needs: pg-sort-results
      step: presenting per-cart lines biggest-first
  unlocks: the course promise, kept.
```

Staircase check (forward walk): orientation → first-session (new: a terminal
ritual, small dose) → define-tables (new: typed columns; the type list is the
only memorization, kept to four types) → insert-rows (mechanical once types
are understood) → read-columns (first query; big payoff, small syntax) →
filter-rows (one new clause) → sort/dedup (one new clause each, parallel
frontier) → missing-values (conceptual, but one test and one rule) →
join (big step — mitigated by diagram + "matching rule is just a WHERE
condition" framing) → outer join (one keyword over join + NULL) → aggregates
(one clause) → subquery (one move, motivated by a wall they just hit) →
group-by (one clause) → having (one contrast) → update/delete (tiny syntax,
big consequences) → transactions (three keywords) → capstone (no new syntax
at all). No step demands more than one genuinely new idea. OK.

## Orientation draft (node: pg-orientation, tag course-orientation)

**Title idea:** "Your numbers are trapped in a spreadsheet"

Teaching text (target: one short screen):

> It's June 30th. Three Cart Creamery's owner has a spreadsheet with a
> thousand pasted-in rows and three questions: *Which flavors did we actually
> sell this month? Which cart earned the most? What was our single best day?*
> Also, Tuesday's revenue for the Bumble cart was typed in wrong, and nobody
> is sure how to fix it without wrecking a formula three columns over.
>
> Each question is an evening of scrolling, sorting, and copy-pasting — and
> next month it all has to be done again.
>
> A relational database is the alternative this course teaches. The idea is
> almost insultingly simple: store each fact as one **row** in a **table**
> whose **columns** each hold one kind of value. One table for the carts
> themselves. One for the daily sales. Nothing else — no formatting, no
> formulas, no totals row at the bottom. Because the data is this uniform,
> you can ask for any slice, summary, or combination of it in a sentence or
> two of a language called SQL, and the month-end report becomes three short
> commands you can run again every month, and the typo becomes one precise,
> reversible fix.
>
> [journey/before-after visual: messy grid → two clean tables → three
> one-line questions with answers]
>
> By the end of this course you will do all of it yourself in PostgreSQL —
> a database system you'll be talking to directly from your keyboard. What
> you will *not* need: any programming background, or the database's fancier
> machinery (views, constraints, window functions — real, but later).
>
> First, though, you have to be able to look at a table and see what it can
> and cannot tell you. That skill starts now.

Assessable capability: given small tables and a question, decide whether the
tables contain what's needed and identify the rows/columns involved.

Worked examples:
1. "Which cart earned the most in June?" against the carts+sales tables:
   walk the reasoning — the needed facts are revenue (sales.revenue), per
   cart (sales.cart), in June (sales.sale_date) → answerable from sales
   alone; carts table not needed. Resolved: answerable, and name the columns.
2. Boundary: "Which cart has the friendliest crew?" → no column stores
   anything about crews; not answerable from these tables. The database only
   knows what someone stored as a row.
3. Combination case: "How much revenue came from carts based in Riverton?"
   → needs sales.revenue + sales.cart AND carts.home_city: two tables must
   be combined; answerable, but only with both.

Practice sketch (around error models): classify questions as answerable /
not-stored / needs-both-tables; point to the deciding column; spot the
question that silently assumes a column that isn't there; fresh-context
review items (e.g., a vet clinic's appointments+patients tables).

## Node: pg-first-session — "A database of your own"

Why now: the learner leaves the story and touches the machine for the first
time; everything later is typed into what this lesson opens.

Teaching text draft:

> One PostgreSQL server hosts many separate databases, the way one filing
> cabinet holds many labeled drawers. You'll keep the creamery's data in its
> own database, so nothing you do can disturb anyone else's drawer.
>
> Two commands at the **shell** prompt (your terminal, before you're inside
> anything):
>
> ```sh
> createdb creamery
> psql creamery
> ```
>
> `createdb` makes the drawer; `psql` opens an interactive session to it.
> The prompt changes — you are now talking to PostgreSQL, not the shell,
> and it speaks SQL, not shell commands.
>
> Every SQL command ends with a semicolon. psql waits — silently, patiently —
> until it sees one. The number-one beginner scare is typing a command,
> pressing Enter, and thinking psql froze; it is just waiting for `;`.
> (This also means you can spread one command over several lines.)
>
> Try one round trip: `SELECT 2 + 2;` — the server answers 4. Ask it
> `SELECT current_date;` — today's date. You issue a command, it answers
> in a little table. That's the whole conversational shape of everything
> to come. Leave with `\q` — commands starting with a backslash belong to
> psql itself, not to SQL.

Worked examples:
1. Full first session: createdb creamery → psql creamery → SELECT 2 + 2; →
   answer table shown → \q. Each prompt state labeled.
2. The "hung" session: learner types SELECT 2 + 2 (no semicolon), presses
   Enter twice, sees the continuation prompt; typing the lone `;` completes
   it. Resolved: not frozen — waiting.
3. Wrong-room error: typing `createdb creamery` *inside* psql → error;
   typing `SELECT 2 + 2;` at the shell → shell error. Rule: shell commands at
   the shell, SQL inside psql.

Practice sketch: classify commands by which prompt they belong to; diagnose
the no-semicolon "hang" from a transcript; order the steps to get from
nothing to an answered query; review items in fresh context (different
database name/user).

## Node: pg-define-tables — "Give every value a home and a type"

Why now: the records need a destination before loading; and the type choices
made here are what make June's arithmetic and date questions possible later.

Teaching text draft:

> A table is declared once, up front: each column gets a **name** and a
> **type**, and the type is a promise about what the column will hold —
> a promise PostgreSQL enforces and exploits. Numbers can be summed, dates
> can be compared as calendar time, but only if you said so at creation.
>
> ```sql
> CREATE TABLE sales (
>     cart        varchar(40),
>     sale_date   date,
>     flavor      varchar(40),
>     scoops      int,
>     revenue     real
> );
> ```
>
> Name first, then type; columns separated by commas; the whole list in
> parentheses. Four types carry this entire course:
> - `varchar(N)` — text up to N characters (cart names, flavors);
> - `int` — whole numbers (scoops);
> - `real` — numbers with a fractional part (revenue);
> - `date` — calendar dates.
>
> The tempting shortcut is to make everything a text column — it always
> "works" at insert time and quietly ruins everything later: text '9' sorts
> after text '10', and you can't sum or average what's stored as words.
> Choose the type for the *questions you'll ask*, not the keystrokes you'll
> type.
>
> A mistake at this stage is cheap: `DROP TABLE sales;` removes the table —
> definition and all its rows — and you can create it again properly.

Worked examples:
1. Building carts: reason from the data ("names are text → varchar(40),
   first_day is a calendar date → date"), then the full CREATE TABLE, then
   what psql answers.
2. Type-choice consequence: scoops stored as varchar vs int — show the sort
   '10' before '9' and the impossibility of summing; resolved by int.
3. Boundary: money-like value 143.50 into int → what's lost; real holds it.
   (And the fix: drop the scratch table, recreate.)

Practice sketch: pick types for described columns (with a why); diagnose a
CREATE TABLE with swapped name/type and missing commas; predict which of two
declared tables can answer an arithmetic question; DROP vs "emptying" —
discrimination; fresh-context review (clinic appointments table).

## Node: pg-insert-rows — "Load the month"

Why now: empty tables answer nothing; the June records go in here, and the
typo that the storyline will later fix gets loaded here too (honestly shown).

Teaching text draft:

> One row at a time, INSERT states the table, then the values, in the
> columns' declared order:
>
> ```sql
> INSERT INTO sales VALUES ('Bumble', '2026-06-05', 'Vanilla', 41, 143.50);
> ```
>
> Text and dates travel in **single quotes**; numbers go bare. The values
> line up positionally with the declared columns — cart first, revenue last —
> so a swapped pair either fails loudly (wrong type) or, worse, succeeds
> quietly (two text columns swapped).
>
> The safer habit: name the columns you're providing, in any order you like:
>
> ```sql
> INSERT INTO sales (sale_date, cart, flavor, scoops, revenue)
>     VALUES ('2026-06-06', 'Clementine', 'Mango', 51, 178.50);
> ```
>
> Named columns also let you omit what you don't know — an unlisted column
> is simply left empty for that row (more on exactly what "empty" means in
> a later lesson).

Worked examples:
1. Positional insert of a full sales row, with the column↔value alignment
   drawn out; psql's confirmation.
2. Named-column insert in scrambled order, showing the same stored row.
3. Boundary/misconception: quoting — 'Bumble' vs Bumble (error) vs "Bumble"
   (not a value in SQL); and a swapped scoops/revenue pair caught by type.

Practice sketch: write inserts from an evening's texted-in numbers (given
schema); diagnose the unquoted-text error message; predict what a scrambled
named-column insert stores; spot the silent positional swap; fresh-context
reviews.

## Node: pg-read-columns — "The database talks back"

Why now: first read; the report's every line begins as a SELECT list.

Teaching text draft:

> Reading is a request, not a rummage: name what you want, say which table.
>
> ```sql
> SELECT cart, flavor, revenue FROM sales;
> ```
>
> The answer comes back as a fresh little table with exactly those columns.
> Two things it is not: it is not a peek at "the file" (rows come back in
> whatever order the server finds convenient — ordering is a later, explicit
> request), and it is not an edit — SELECT never changes what's stored.
>
> The select list takes **expressions**, not just column names. Each output
> row is computed from one stored row:
>
> ```sql
> SELECT cart, revenue / scoops AS per_scoop FROM sales;
> ```
>
> `AS per_scoop` labels the computed column so the result reads like a
> report instead of a puzzle. (`SELECT *` — "all columns" — exists and is
> fine for a quick look; naming columns is the habit that scales to tables
> wider than a screen.)

Worked examples:
1. Ordinary: three named columns from sales; the result table shown.
2. Computed: revenue / scoops AS per_scoop over the canonical rows — walk one
   row's arithmetic (143.50 / 41 → 3.50), show the column of 3.50s (and
   foreshadow: any row where this isn't 3.50 is our typo).
3. Boundary: SELECT with no FROM (SELECT 2 + 2) revisited — the select list
   is expressions; a table just supplies rows to compute over.

Practice sketch: write the projection for a described report line; predict
output columns/values for an expression select; diagnose a missing AS label /
missing FROM; discriminate "SELECT changed my data?" misconception; fresh
reviews (per-unit price from an inventory table).

## Node: pg-filter-rows — "Only the rows you mean"

Why now: every real question so far secretly had a "which rows" clause; now
it becomes explicit and the report's date-scoping arrives.

Teaching text draft:

> WHERE keeps a row only when its condition is true for that row's values:
>
> ```sql
> SELECT sale_date, revenue FROM sales
>     WHERE cart = 'Bumble' AND revenue >= 100.00;
> ```
>
> Conditions compare column values — `=`, `<>`, `<`, `<=`, `>`, `>=` — and
> combine with AND / OR. Text and dates compare in quotes, exactly as they
> were inserted; dates compare as calendar order, one of the payoffs of the
> date type.
>
> The classic trap is AND vs OR on the same column. "Sales from Bumble and
> Juniper" *sounds* like AND, but no single row has cart equal to both —
> that condition keeps nothing. Row by row, the right question is "is this
> row's cart Bumble **or** Juniper?". Check conditions the way the database
> does: against one row at a time.
>
> June, in date terms, is a pair of bounds:
> `sale_date >= '2026-06-01' AND sale_date <= '2026-06-30'`.

Worked examples:
1. Ordinary: Bumble's ≥100 revenue days over the canonical rows, evaluated
   row by row to the surviving rows.
2. The AND-on-one-column trap: cart = 'Bumble' AND cart = 'Juniper' → empty;
   rewritten with OR; both evaluated on one sample row.
3. Grouping bounds: June Mango sales — (date bounds) AND flavor = 'Mango',
   with the parenthesization/precedence spelled out when OR enters.

Practice sketch: translate an English row-condition into WHERE; predict
surviving rows for a given condition (with a NULL-free table here); diagnose
the empty-result AND trap; boundary: off-by-one on date bounds (June 30 vs
July 1); fresh reviews (library loans overdue filter).

## Node: pg-sort-results — "Best day on top"

Teaching text draft (short):

> Without ORDER BY, row order is whatever was convenient for the server —
> never rely on it. With it, you state the keys and directions:
>
> ```sql
> SELECT sale_date, cart, revenue FROM sales
>     ORDER BY revenue DESC, sale_date;
> ```
>
> First key wins; later keys break ties only. Each key takes its own
> direction (`DESC` — descending; ascending is the default). Numbers sort
> numerically, dates chronologically, text alphabetically — one more payoff
> of honest types.

Worked examples: 1) best-revenue-first list over canonical rows (walk the
tie-break); 2) misconception: same query without ORDER BY twice, orders
differ — resolved by explicit ORDER BY; 3) DESC placement: ORDER BY
revenue, sale_date DESC vs revenue DESC, sale_date — different reports.

Practice sketch: write multi-key sorts from report descriptions; predict the
top row; diagnose "my DESC didn't work" (attached to wrong key); text-vs-
number sorting boundary; fresh reviews.

## Node: pg-deduplicate-results — "Which flavors did we actually sell?"

Teaching text draft (short):

> Project just the flavor column and June's list repeats itself — Vanilla,
> Vanilla, Mango… Projection keeps one output row per *stored* row, and many
> stored rows share a flavor. When the question is "which values occur at
> all?", collapse repeats:
>
> ```sql
> SELECT DISTINCT flavor FROM sales;
> ```
>
> DISTINCT collapses duplicate **result rows** — rows identical in *every*
> selected column. `SELECT DISTINCT cart, flavor` keeps each cart-flavor
> pairing, not each cart. And it changes nothing in the table; like all of
> SELECT, it shapes the answer, not the data.

Worked examples: 1) distinct flavors over canonical rows (show the collapse);
2) two-column distinct: cart, flavor pairs — why more rows than flavors
alone; 3) misuse case: duplicates that appeared because the query projected
too few columns — the fix is asking the right question, not always DISTINCT.

Practice sketch: predict row counts before/after DISTINCT; choose the right
projection+DISTINCT for a report line; whole-row-collapse discrimination;
"does DISTINCT delete data?" misconception; fresh reviews.

## Node: pg-missing-values — "The evening nobody texted in"

Teaching text draft:

> Juniper's crew forgot to text the scoop count one evening. The revenue is
> known (till receipts), the scoops are not. The row still belongs in the
> table — and the scoops cell holds **NULL**: not zero, not empty text,
> but *unknown*.
>
> NULL infects what it touches, sensibly: `scoops * 3.50` is NULL when
> scoops is unknown — the product of "who knows?" and 3.50 is "who knows?".
> Comparisons behave the same way: `scoops > 0` is neither true nor false
> for that row, and WHERE keeps only rows whose condition is *true* — so
> both `WHERE scoops > 0` and `WHERE scoops <= 0` drop the row. A NULL row
> is in nobody's filter unless you ask about it directly:
>
> ```sql
> SELECT * FROM sales WHERE scoops IS NULL;
> ```
>
> `IS NULL` / `IS NOT NULL` are the only honest tests. `scoops = NULL` is
> the trap: it asks "is this value equal to an unknown?", which is itself
> unknown — no row ever passes.

Worked examples: 1) the forgotten-scoops row: insert with named columns
omitting scoops; show it; 2) the vanishing row: scoops > 0 OR scoops <= 0
walked on that row → dropped by both; IS NULL finds it; 3) arithmetic:
per_scoop expression over a NULL row → NULL in the output, read correctly.

Practice sketch: predict filter results over a table containing NULLs;
diagnose = NULL returning nothing; NULL vs 0 vs '' discrimination; fix a
report that silently dropped unknown rows; fresh reviews.

## Node: pg-join-tables — "Two tables, one answer"

Teaching text draft:

> "How much did Riverton's carts make?" Revenue lives in `sales`; which town
> a cart calls home lives in `carts`. No single table answers it — by
> design: each fact is stored once, in the table it belongs to. The **join**
> recombines them on demand:
>
> ```sql
> SELECT sales.sale_date, sales.revenue, carts.home_city
>     FROM sales JOIN carts ON sales.cart = carts.name;
> ```
>
> Read it as: for each sales row, find the carts row(s) whose name matches
> that sale's cart, and glue the two rows side by side. The ON condition is
> the matching rule — the same kind of condition WHERE taught you, now
> comparing columns *across* the two tables.
>
> Because both tables are in play, bare column names can become ambiguous;
> qualify them (`sales.cart`, `carts.name`). Aliases keep that readable:
>
> ```sql
> SELECT s.sale_date, s.revenue, c.home_city
>     FROM sales s JOIN carts c ON s.cart = c.name;
> ```
>
> The matching rule is not optional decoration. Leave it out (or botch it)
> and every sales row pairs with every cart — six sales × three carts = 18
> rows of confident nonsense.
>
> One more thing to notice now, exploited next lesson: a cart with no
> matching sales appears in this result exactly zero times.

Worked examples: 1) canonical join walked row-by-row (which cart row each
sale matched) with the glued result table; 2) the missing matching rule:
the 18-row cross pairing shown (abridged) and diagnosed; 3) transfer: join
used the other direction — for each cart, its sales — same rule, plus a
WHERE on top of the join (Riverton only).

Practice sketch: write the join for a two-table question; qualify an
ambiguous column to fix an error message; predict joined row count (incl.
the zero-match cart); diagnose a wrong-column ON; fresh reviews (patients ↔
appointments).

## Node: pg-outer-joins — "The cart that sold nothing"

Teaching text draft:

> On June 7th only Juniper sold anything. Join carts to that day's sales and
> Bumble and Clementine simply aren't in the result — the inner join keeps
> only matched pairs, and "sold nothing" means no pair to match. But *which
> carts sold nothing* is exactly what a manager wants to know. The rows you
> need are the ones the inner join structurally deletes.
>
> A **left outer join** keeps every row of the left table, matched or not:
>
> ```sql
> SELECT c.name, s.revenue
>     FROM carts c LEFT JOIN sales s
>       ON c.name = s.cart AND s.sale_date = '2026-06-07';
> ```
>
> Matched carts come out as before. An unmatched cart comes out once, with
> the sales-side columns filled with NULL — the database saying "no such
> sale is known." You already know how to read that honestly (unknown, not
> zero) and how to test for it: the sold-nothing carts are the rows
> `WHERE s.revenue IS NULL` — wait, careful: the *matching* is in ON; you
> can then keep only the unmatched survivors by testing the NULL.
>
> LEFT keeps the left-hand table's rows. Keeping the right side instead is
> just writing the tables the other way around (a RIGHT JOIN exists too;
> this course only ever needs LEFT).

Worked examples: 1) the June 7 left join over canonical data — full result
with NULL-filled rows, read aloud; 2) preserved-side flip: sales LEFT JOIN
carts vs carts LEFT JOIN sales — which question each answers; 3) the
absence query: filtering the left join's NULLs to list sold-nothing carts.

Practice sketch: predict which rows a LEFT JOIN preserves; NULL-filled
column read as zero — misconception check; choose inner vs left for a
question; construct the absence query; fresh reviews.

## Node: pg-aggregate-functions — "One number, please"

Teaching text draft:

> "How much did we make in June?" wants one number, not a listing. Aggregate
> functions consume all the selected rows and emit a single value:
>
> ```sql
> SELECT sum(revenue) FROM sales
>     WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-30';
> ```
>
> `sum`, `avg`, `max`, `min`, and `count(*)` (how many rows) cover the
> owner's whole vocabulary of "how much / typical / best / worst / how many."
>
> Order of operations matters and is on your side: WHERE trims the rows
> *first*, then the aggregate swallows the survivors. So "average revenue of
> Bumble's June days" is a WHERE plus an avg — no new machinery.
>
> Two shapes fail, instructively. `SELECT cart, max(revenue) FROM sales;`
> is rejected: max produces one value for the whole table, while cart wants
> to emit one value per row — the server refuses to guess how to reconcile
> them (the real reconciliation is next lesson). And WHERE can't hold an
> aggregate — `WHERE revenue = max(revenue)` is rejected because WHERE runs
> before aggregation, deciding which rows even count. The workaround is the
> lesson after next-but-one — for now, notice the wall exists.

(Ordering note: I'll present aggregates → subquery → group-by; the "next
lesson" pointers get fixed to whatever final order survives grounding.)

Worked examples: 1) June total walked (which rows survive WHERE, the sum);
2) count(*) vs sum — "how many selling days did Juniper have" vs "how many
scoops"; 3) boundary: the rejected mixed select and the rejected aggregate-
in-WHERE, each read as "one value vs per-row value."

Practice sketch: choose the right aggregate for an English question;
compute/predict the value over a small table; diagnose the mixed
column+aggregate error; place the filter correctly (WHERE before
aggregation); fresh reviews.

## Node: pg-aggregate-subqueries — "The best day, found honestly"

Teaching text draft:

> "What was our best sales day?" You know max(revenue) gives the best
> *value* — but the owner wants the *row*: which cart, which date. And you
> hit the wall from last lesson: WHERE can't contain max. The move is to
> let a whole query stand where a value is expected:
>
> ```sql
> SELECT cart, sale_date, revenue FROM sales
>     WHERE revenue = (SELECT max(revenue) FROM sales);
> ```
>
> The parenthesized **subquery** runs as its own little question — "what is
> the maximum revenue?" — and its single answer takes its place inside the
> outer WHERE, which then does ordinary row-by-row filtering against that
> value. Two questions, honestly separated: one computes the benchmark,
> the other finds who met it.
>
> The subquery is a full query: it can carry its own WHERE. "Best *June*
> day" needs the date bounds in *both* queries — in the subquery (June's
> maximum, not all-time) and the outer one (a January row that ties June's
> max shouldn't sneak in).

Worked examples: 1) best day over canonical rows — subquery evaluated first
(178.50), then the outer filter; 2) scoping: best June day where the
subquery forgot its date bounds — wrong benchmark, walked; 3) transfer:
rows *below* the fleet average (avg in subquery, < in outer WHERE).

Practice sketch: rewrite the illegal WHERE-aggregate into subquery form;
predict result rows given table + subquery; diagnose missing parentheses /
missing subquery filter; construct a below-average query; fresh reviews.

## Node: pg-group-by — "One line per cart"

Teaching text draft:

> The report's centerpiece: *revenue per cart*. Three carts, three lines —
> more than one row, fewer than all of them. GROUP BY carves the rows into
> buckets sharing a value, and the aggregates then run once per bucket:
>
> ```sql
> SELECT cart, sum(revenue) FROM sales GROUP BY cart;
> ```
>
> One output row per bucket. In the select list, two kinds of things now
> make sense: the grouped column (every row in a bucket agrees on it — safe
> to print) and aggregates (computed within each bucket). Anything else —
> say, flavor — varies inside a bucket, and the server rejects it rather
> than guess which value you meant. That's the same "one value vs per-row
> value" refusal you met with bare aggregates; GROUP BY is its resolution.
>
> [buckets diagram: sales rows → three cart-buckets → one summary row each]
>
> WHERE still works and still runs first — filter to June, *then* bucket,
> then summarize. Group by the identity you're reporting on (cart), not the
> number you're summarizing (revenue).

Worked examples: 1) per-cart June totals over canonical rows, buckets drawn;
2) the rejected extra column (flavor) — why, and the two legal fixes (group
by it too, or aggregate it); 3) transfer: group by flavor instead — same
machinery, different identity; plus count(*) per group ("selling days per
cart").

Practice sketch: write per-group queries from report lines; predict output
rows for a given grouping; diagnose non-grouped-column error; discriminate
group-by-identity vs group-by-value; fresh reviews.

## Node: pg-having — "Only the carts that cleared 200"

Teaching text draft:

> "Show carts whose June total beats 200.00." The condition is about a
> *bucket's summary*, not any single row — and WHERE only ever sees single
> rows, before buckets exist. Its counterpart on the far side of grouping
> is HAVING:
>
> ```sql
> SELECT cart, sum(revenue) FROM sales
>     WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-30'
>     GROUP BY cart
>     HAVING sum(revenue) > 200.00;
> ```
>
> One pipeline, in order: WHERE trims rows → GROUP BY buckets them →
> aggregates summarize each bucket → HAVING trims buckets. [pipeline
> diagram]
>
> The choice is mechanical once you ask *what the condition tests*: a single
> row's values → WHERE; a group's summary → HAVING. Putting a plain row
> condition into HAVING mostly "works" but is the wrong tool — the rows it
> should have removed have already distorted no buckets… actually they
> haven't been removed at all; keep row conditions in WHERE where they
> belong. (Grounding note: verify the semantics claim here carefully.)

Worked examples: 1) the >200 report over canonical rows — pipeline traced
stage by stage; 2) wrong-clause diagnosis: aggregate condition written in
WHERE (error) and row condition written in HAVING (legal-but-misplaced),
both repaired; 3) combined: WHERE + GROUP BY + HAVING answering a two-
condition question, each condition routed to its clause with a stated
reason.

Practice sketch: route conditions to WHERE vs HAVING (with why); predict
surviving groups; repair a wrong-clause query; pipeline-order question;
fresh reviews.

## Node: pg-update-rows — "Fix Tuesday's typo"

Teaching text draft:

> The moment the whole course has been building toward, part one. Bumble's
> June 6 revenue was texted in as 98.00 — but 28 scoops at 3.50 is 98.00…
> wait, the *canonical* typo: say the row was entered with revenue 980.00.
> (Draft note: pick the typo so the arithmetic check from pg-read-columns
> exposes it: revenue / scoops ≠ 3.50.)
>
> UPDATE changes column values in the rows its WHERE selects — and only
> those:
>
> ```sql
> UPDATE sales
>     SET revenue = 98.00
>     WHERE cart = 'Bumble' AND sale_date = '2026-06-06';
> ```
>
> SET names the column and its new value (any expression works — SET
> revenue = scoops * 3.50 would fix every consistent-priced row). WHERE is
> the same row-targeting skill you've used since filtering — except now the
> stakes are real: **an UPDATE with no WHERE updates every row in the
> table.** No confirmation, no undo. Before running an UPDATE, run the same
> WHERE under a SELECT and count what comes back; if it isn't exactly the
> rows you meant, the UPDATE isn't ready either.

Worked examples: 1) the typo fix: SELECT-first check (one row), then the
UPDATE, then re-SELECT to confirm; 2) catastrophe replay: same UPDATE
without WHERE — every revenue now 98.00, table shown; 3) expression SET:
repricing (all June Mango revenue up 10%: SET revenue = revenue * 1.10 with
WHERE) — per-row computation during a write.

Practice sketch: write targeted updates from a fix description; predict
post-update table; diagnose over-broad WHERE (extra rows changed); the
missing-WHERE catastrophe (recognize/prevent); fresh reviews.

## Node: pg-delete-rows — "Rows that shouldn't exist"

Teaching text draft:

> The health inspector voided June 7 — those sales must come out of the
> books entirely. DELETE removes whole rows; its WHERE picks which:
>
> ```sql
> DELETE FROM sales WHERE sale_date = '2026-06-07';
> ```
>
> There is no column list — DELETE takes rows, not values. Two neighboring
> commands to keep distinct: DELETE FROM sales *with* a WHERE removes the
> offending rows; **without** a WHERE it removes every row, leaving an empty
> table; and DROP TABLE removes the table itself, definition and all.
> The SELECT-first habit from UPDATE applies verbatim: preview the WHERE,
> count the victims, then delete.

Worked examples: 1) the voided-day deletion with SELECT-first preview and
after-state; 2) DELETE vs DROP vs empty-WHERE — three commands, three very
different aftermaths, on a scratch table; 3) precision: deleting one
duplicate texted-in row without touching its legitimate twin (WHERE narrow
enough — foreshadows why rows need distinguishing values).

Practice sketch: write targeted deletes; predict table contents after;
DELETE/DROP/no-WHERE discrimination; diagnose an over-broad predicate;
fresh reviews.

## Node: pg-safe-changes — "Seatbelts: verify, then commit"

Teaching text draft:

> You now own two commands that can wreck a table in one line. Here is how
> professionals run them anyway, calmly: make the change *provisional*,
> look at the result, and only then make it permanent — or throw it away.
>
> ```sql
> BEGIN;
> UPDATE sales SET revenue = 98.00
>     WHERE cart = 'Bumble' AND sale_date = '2026-06-06';
> SELECT * FROM sales WHERE cart = 'Bumble';   -- look before you leap
> COMMIT;    -- or: ROLLBACK;
> ```
>
> Between BEGIN and COMMIT you're in a **transaction**: your statements'
> effects are visible to you, but nothing is permanent yet. COMMIT keeps
> everything since BEGIN, as one all-or-nothing unit; ROLLBACK discards
> everything since BEGIN, as if none of it happened. After COMMIT there is
> no undo — the safety window is exactly BEGIN→COMMIT, no wider.
>
> Without BEGIN, every statement is its own tiny transaction, committed the
> instant it succeeds. That's why the WHERE-less UPDATE was irreversible —
> you had never asked for a window. The grouping matters beyond safety,
> too: a fix that takes two statements (correct one row, delete its
> duplicate) either fully happens or fully doesn't — no half-repaired state
> is ever left behind, even if something fails in the middle.

Worked examples: 1) the guarded typo fix: BEGIN → UPDATE → verify-SELECT
(happy: COMMIT); 2) the save: same flow, but the verify-SELECT reveals two
rows changed → ROLLBACK, table intact, predicate fixed, retried; 3)
misconception: COMMIT then remorse — why ROLLBACK now does nothing, and a
two-statement repair shown as one atomic unit.

Practice sketch: order the guarded-change steps; predict table state under
BEGIN/ROLLBACK/COMMIT sequences; diagnose "my rollback didn't undo it"
(committed already / no BEGIN); when does a change become visible-to-others
/ permanent; fresh reviews.

## Node: pg-month-end-report — "Month's end, three commands"

Teaching text draft:

> June 30th again — but this time the spreadsheet is a database and you are
> not scrolling. The report has three lines; each is one question, and by
> now every question decomposes the same way: **which rows** (FROM/JOIN +
> WHERE) → **what shape** (one number? one line per group? a deduplicated
> list?) → **presentation** (ORDER BY).
>
> 1. *Which flavors did we sell?* Rows: June sales. Shape: deduplicated
>    list. → SELECT DISTINCT flavor … WHERE (June).
> 2. *Revenue per cart, with its home town, biggest first.* Rows: June
>    sales joined to carts. Shape: one line per cart → GROUP BY. →
>    join + GROUP BY + ORDER BY sum DESC.
> 3. *Best single day fleet-wide.* Rows: June sales. Shape: the row(s)
>    matching a benchmark → subquery computing max.
>
> No new syntax in this lesson — the capability is the *decomposition*:
> hearing a fuzzy management question and routing its pieces to the clauses
> you already own. That's also the honest note to end on: choose the shape
> before the syntax, and the syntax mostly writes itself.

Worked examples: 1) report line 2 built end-to-end: question → decomposition
→ query → result over canonical data; 2) a mis-shaped attempt diagnosed:
someone answers "revenue per cart" with a single sum (shape error: one
number where per-group lines were wanted), repaired; 3) a fresh compound
question decomposed aloud (per-flavor June scoop counts in Riverton only,
sorted) — join + WHERE + GROUP BY + ORDER BY, each piece justified.

Practice sketch: decompose compound questions into clause plans; assemble
full queries; diagnose shape errors (global vs per-group vs list); predict
report output over supplied data; fresh reviews on a completely different
business (fresh two-table world).

## Visual/representation plan (initial ledger)

- All SQL and psql transcripts: fenced code blocks (structured text — clearer
  than any diagram).
- Result sets: fixed-width text tables in code blocks, mirroring what psql
  actually shows the learner.
- pg-orientation: before/after SVG — chaotic grid → two clean tables →
  three question-to-answer arrows (motivational, journey-shaped).
- pg-join-tables: SVG of the two tables with matching rows visually paired
  (structural relationship; prose would juggle row coordinates).
- pg-outer-joins: SVG contrasting inner vs left join on the same data, the
  preserved unmatched row NULL-shaded (the diagram *is* the concept).
- pg-group-by: SVG of rows flowing into buckets, one summary row out per
  bucket (transformational).
- pg-having: pipeline SVG WHERE → GROUP BY → aggregate → HAVING (temporal/
  causal order; the lesson's whole argument).
- pg-safe-changes: small state SVG: autocommit vs BEGIN…COMMIT/ROLLBACK
  window (state machine).
- Nodes not listed: structured text is genuinely clearer (syntax lessons);
  recorded per node in the final ledger.

## Problem-bank plan (applies to every node)

Per KP: ≥4 acquisition (mix: diagnose-the-error, construct-the-query,
predict-the-output/transfer, boundary/misconception discrimination) +
≥2 reserved review in *fresh* contexts (vet clinic, library, hardware store,
ferry line — never the creamery, never disclosed in lessons), self-contained
prompts carrying their own schema+rows. Multiple-choice distractors built
from the recorded error models; written problems get concrete rubrics +
sample answers. Answer-letter positions varied.

## Change log

(frozen 2026-07-14 — empty at freeze; grounding changes appended below)

### Grounding pass, 2026-07-14 (corpus: PostgreSQL 18.4 tutorial pages linked
from the two index files, pinned to /docs/18/)

**Corpus finding.** Both user-named files are pure navigation indexes (TOC +
intro paragraph). Per the corpus convention already established in this repo,
the declared corpus is those indexes plus the version-pinned pages they link
to (ch. 1 §§1.2–1.4, ch. 2 §§2.1–2.9, ch. 3 §3.4; §3.5 available but unused).

**Corpus extension (flagged for user).** Three claims essential to the design
have no support in the tutorial pages. Rather than teach them uncited or gut
the lessons, I extended the corpus with three narrowly-required PostgreSQL 18
reference sections — the same convention the repo's previous course run
declared — each named in the sidecar scope:
1. §7.5 Sorting Rows (queries-order.html) — ASC/DESC keywords, default ASC,
   multi-key tie-breaking, per-key direction. Forced by: pg-sort-results;
   §2.5 shows only default-direction ORDER BY.
2. §9.2 Comparison Functions and Operators (functions-comparison.html) —
   `>=`/`<=` operators; IS NULL / IS NOT NULL; comparisons with null yield
   unknown; the `= NULL` trap. Forced by: pg-filter-rows date bounds and the
   whole pg-missing-values node; tutorial pages show only `=`, `>`, `<`.
3. UPDATE reference (sql-update.html) — WHERE optional; "changes … all rows
   that satisfy the condition" ⇒ no condition, no restriction. Forced by:
   pg-update-rows' missing-WHERE safety claim (§2.8 lacks §2.9's warning).

**Uncited claims removed (no anchor after honest search):**
- pg-define-tables: "text '9' sorts after '10'" and int-truncates-decimals
  behavior. Type-choice motivation now taught through cited capabilities:
  arithmetic on numeric columns (§2.5 expression example) and calendar
  comparison on date columns (§2.8 `date > '1994-11-28'`).
- pg-first-session: psql continuation-prompt string; exact error-message
  texts. Waiting-for-semicolon behavior kept, re-anchored to §2.3 ("psql will
  recognize that the command is not terminated until the semicolon").
- pg-insert-rows: specific failure modes of swapped positional values;
  narrowed to §2.4's own framing (positional syntax "requires you to
  remember the order of the columns").
- pg-filter-rows: AND/OR precedence rules. Problems rewritten to never mix
  connectives without the meaning being unambiguous.
- pg-missing-values: NULL propagation through arithmetic (scoops * 3.50 →
  NULL). Example replaced with reading psql's blank display (§2.5 Hayward
  row). Node otherwise survives on §2.4 + §2.6 + §9.2 anchors.
- pg-join-tables: omitted-condition cross-product ("18 rows") example; PG 18
  §2.6 no longer demonstrates unconditioned joins. Replaced with a
  wrong-ON-expression diagnosis (matching semantics cited from §2.6).
  "Ambiguity error" narrowed to "you'd need to qualify … to show which one
  you meant" (§2.6 wording).
- pg-aggregate-functions / pg-group-by: "server rejects a bare column mixed
  with an aggregate" claims. Positive rule kept (grouped column + aggregates,
  one output row per group — §2.7 gloss); rejection-behavior problems
  reframed as choose-the-right-query-shape tasks.
- pg-safe-changes: "forgetting COMMIT loses the fix at psql exit". Visibility
  and permanence claims re-anchored to §3.4's exact statements.

**Revise-then-cite (claims narrowed/reworded to anchor wording):**
- "Every SQL command ends with a semicolon" → psql does not send a command
  until the terminating semicolon (§2.3).
- "Type is an enforced promise" → each column is of a specific data type
  (§2.2); input formats per type (§2.4).
- read-columns' "naming columns is the habit that scales" → §2.5 footnote's
  actual reason (SELECT * in production changes results when columns are
  added).
- pg-having draft paragraph (flagged at freeze) corrected to §2.7's exact
  position: HAVING always contains aggregates; a non-aggregate HAVING is
  allowed but seldom useful — the same condition is more efficient at the
  WHERE stage.
- Outer-join lesson: compound ON condition (AND inside ON) not in corpus —
  lesson slice now uses a cart with no sales rows at all, so the canonical
  query keeps §2.6's single-equality ON shape.
- pg-update-rows: "no-WHERE catastrophe" taught via sql-update synthesis
  (optional WHERE + all-rows-satisfying semantics); DELETE keeps the
  explicit §2.9 warning.

**Structural changes:**
- pg-month-end-report: restructured so every taught query is a corpus-cited
  shape. Report lines now: (a) DISTINCT + ORDER BY flavor list (§2.5 shows
  this exact combination); (b) WHERE + GROUP BY per-cart totals (§2.7
  pattern); (c) best-day row via aggregate subquery (§2.7), subquery carrying
  its own WHERE (§3.4 example); (d) join listing with WHERE (§2.6, incl. the
  old-syntax paragraph mixing join conditions with other conditions).
  REMOVED: join+GROUP BY and GROUP BY+ORDER BY compositions (no corpus
  anchor for either combination). Prerequisite gates now: deduplicate-
  results, sort-results, group-by, join-tables, aggregate-subqueries.
- No nodes added or removed; no reordering. Node inventory identical to the
  freeze.

**Corpus-discovered content admitted:** none. (COPY, FILTER, LIKE, savepoints,
views, foreign keys, window functions, inheritance remain out of scope — no
learner-need repair required them.)

**Conflicts (corpus contradicts draft):** none found.

### Authoring pass, 2026-07-15

- Added prerequisite edge pg-insert-rows → pg-missing-values (witness: the
  null lesson's origin story — an omitted named-column INSERT — and its
  key_prerequisites already implicated INSERT; the linter caught the edge
  missing). Not a source-driven change.
- Retitled several nodes/KPs to satisfy the linter's conjunction heuristic
  ("Give Every Value a Typed Home", "One Answer from Two Tables", "Boil the
  Rows Down to One Number", "Filtering Finished Groups", "Seatbelts for Risky
  Changes", "The Month-End Report", plus four KP titles). Cosmetic only.
