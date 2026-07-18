"""Nodes: orientation, first-session, define-tables, insert-rows."""

from common import kp, mc, node, wr

ORIENTATION = node(
    "pg-orientation",
    "Your Numbers Are Trapped in a Spreadsheet",
    "Read a small relational table as uniform facts and judge whether given tables can answer a business question, pointing to the deciding columns.",
    tags=["course-orientation", "postgresql", "sql"],
    knowledge_points=[
        kp(
            "pg-orientation-core",
            "Decide whether tables can answer a question",
            """
It's June 30th at Three Cart Creamery. Three ice-cream carts — Bumble, Clementine, and Juniper — text in their numbers every evening, and the owner pastes them into a giant spreadsheet. Tonight the owner needs three answers: which flavors actually sold this month, which cart earned the most, and what the single best sale was. Each answer means an evening of scrolling and copy-pasting — and Tuesday's revenue was typed in wrong.

This course teaches the alternative: a relational database, PostgreSQL. The idea is almost insultingly simple. Every fact becomes one **row** in a **table**, every row in a table has the same named **columns**, and each column holds one specific kind of value — a name, a date, a number. No formatting, no formulas, no totals row. Because the data is that uniform, any slice, summary, or combination of it can be requested in a sentence or two of a language called SQL — and next month, the same requests run again unchanged.

Your first skill costs no typing at all: looking at tables the way the database does. A table can only answer questions whose facts it actually stores. So before writing anything, you learn to say whether the data can answer a question, and which rows and columns are involved.
""",
            examples=[
                """
The owner asks: "Which cart earned the most in June?" Trace it through the diagram's two tables. The needed facts are money amounts (the sales table's revenue column), the cart that earned each amount (its cart column), and the month (its sale_date column). Every needed fact lives in sales, so the question is answerable from sales alone — the carts table isn't involved. The answer will come out as one cart's name.
""",
                """
"Which cart has the friendliest crew?" Scan the columns: carts stores name, home_city, first_day; sales stores cart, sale_date, flavor, scoops, revenue. No column records anything about crews. No amount of clever querying can conjure the answer — a database knows only the facts someone stored as rows. Verdict: not answerable with this data.
""",
                """
"How much June revenue came from carts based in Riverton?" Revenue and dates live in sales, but which town a cart calls home lives only in carts, under home_city. Verdict: answerable — but only by combining the two tables, matching each sale's cart value against a carts row's name. Recognizing "this needs both tables" is itself the skill; the machinery for combining them comes later in the course.
""",
            ],
            problems=[
                mc(
                    "pg-orientation-columns-decide",
                    """
The tables carts(name, home_city, first_day) and sales(cart, sale_date, flavor, scoops, revenue) record an ice-cream fleet's facts. The owner asks: "How many scoops did the Juniper cart serve on 2026-06-06?" Which columns decide the answer?
""",
                    [
                        ("A", "carts.name, carts.first_day, sales.scoops"),
                        ("B", "sales.cart, sales.sale_date, sales.scoops"),
                        ("C", "sales.flavor, sales.scoops, sales.revenue"),
                        ("D", "carts.name, carts.home_city, sales.sale_date"),
                    ],
                    "B",
                    "Answering needs the sales rows where cart is Juniper and sale_date is 2026-06-06, then their scoops values. home_city, first_day, flavor, and revenue play no part, and the carts table isn't needed at all — the cart's name already appears in each sales row.",
                ),
                mc(
                    "pg-orientation-not-stored",
                    """
A community garden records plots(plot_id, gardener, size_sqm) and harvests(plot_id, pick_date, crop, kilos). Which question can NOT be answered from these tables, no matter how clever the query?
""",
                    [
                        ("A", "Which gardener's plots produced the most kilos in July?"),
                        ("B", "Which crops were picked from plot 12?"),
                        ("C", "Which plots had no harvest at all this summer?"),
                        ("D", "Which gardener waters their plot most often?"),
                    ],
                    "D",
                    "No column in either table records watering. A produced-most question combines the two tables via plot_id; crops per plot reads harvests; a no-harvest question is answerable as an absence of matching harvest rows. Only the watering question asks for a fact nobody stored.",
                ),
                wr(
                    "pg-orientation-walker-minutes",
                    """
A dog-walking service stores walkers(wname, phone) and walks(walker, walk_date, dog, minutes). The owner asks: "Which walker spent the most minutes walking dogs last week?" State whether the tables can answer this, and name the specific table and columns involved — or the missing fact, if they can't.
""",
                    "The response must say the question is answerable, from the walks table alone, using walker (who), walk_date (to limit to last week), and minutes (what gets compared). Treating the walkers table as unnecessary — or not mentioning it — is correct. Accept any phrasing that identifies those three columns and the right table.",
                    "Answerable from the walks table by itself: keep last week's rows using walk_date, add up minutes for each walker value, and compare. The walkers table only holds phone numbers, so it isn't needed.",
                ),
                mc(
                    "pg-orientation-two-tables",
                    """
A repair shop keeps devices(serial, owner_email, model) and tickets(serial, opened, issue, fee). The manager asks for the total fees charged for devices owned by anna@example.com. What does answering require?
""",
                    [
                        ("A", "Only the tickets table — it has the fee column"),
                        ("B", "Only the devices table — ownership is the subject"),
                        ("C", "Both tables, matching rows through the shared serial values"),
                        ("D", "Neither — the needed facts aren't stored"),
                    ],
                    "C",
                    "Fees live in tickets; who owns a device lives in devices; the serial columns carry the same values in both, which is what lets a ticket be traced to an owner. Either table alone is missing half the question.",
                ),
                wr(
                    "pg-orientation-ferry-triage",
                    """
A ferry line logs boats(boat_name, capacity) and crossings(boat_name, depart_time, passengers, fare_total). For each question, say whether the two tables can answer it, and why in one sentence: (1) Which crossing carried the most passengers? (2) Which boat was skippered by the most experienced captain? (3) Did any crossing sail with more passengers than the boat's capacity allows?
""",
                    "(1) answerable from crossings alone via its passengers column. (2) not answerable — neither table stores anything about captains or experience. (3) answerable only by combining the tables: passengers from crossings compared against capacity from boats, matched through the shared boat_name values. Accept any wording that gets all three classifications right and names the deciding columns or the missing fact.",
                    "(1) Yes — compare the passengers values in crossings. (2) No — no column anywhere records captains or their experience. (3) Yes, but it takes both tables: match each crossing's boat_name to the boats row to compare passengers with capacity.",
                    review=True,
                ),
                mc(
                    "pg-orientation-clinic-fees",
                    """
A clinic stores patients(patient_id, pname, birth_year) and visits(patient_id, visit_date, reason, fee). The office manager wants the total fees from visits by patients born before 1960. Which claim about this request is right?
""",
                    [
                        ("A", "It needs only visits — the fees are there"),
                        ("B", "It can't be answered — patient age isn't stored"),
                        ("C", "It needs only patients — patients are the subject"),
                        ("D", "It needs both tables: birth years live in patients, fees in visits, linked by patient_id"),
                    ],
                    "D",
                    "The fee amounts sit in visits, but 'born before 1960' can only be checked against patients.birth_year; the shared patient_id values connect each visit to its patient. Birth year stands in for age here, so nothing is missing.",
                    review=True,
                ),
            ],
        )
    ],
)

FIRST_SESSION = node(
    "pg-first-session",
    "A Database of Your Own",
    "Create a database from the shell, open a psql session to it, run a complete SQL command, and quit — knowing which prompt understands which kind of command.",
    tags=["postgresql", "psql"],
    knowledge_points=[
        kp(
            "pg-first-session-core",
            "Hold your first psql conversation",
            """
One PostgreSQL server can manage many databases — typically one per project — so the creamery gets a database of its own, where nothing you do disturbs anyone else's work. Two commands at your **shell** prompt get you in:

```sh
createdb creamery
psql creamery
```

`createdb` makes the database (no response means it worked). `psql` opens an interactive session to it and greets you with a new prompt, `creamery=>`. That prompt change matters: you're no longer talking to your shell — you're talking to PostgreSQL, which speaks SQL.

Try a round trip:

```sql
SELECT 2 + 2;
```

The server answers with a tiny one-cell table containing 4. `SELECT current_date;` returns today's date the same way. Command in, answer table back — that's the shape of everything to come.

psql doesn't send your command until it sees the terminating semicolon, so a command can spread across several lines — and when psql seems to be ignoring you, the usual reason is a missing `;`. It's waiting, not stuck.

Commands starting with a backslash belong to psql itself, not SQL: `\\h` gives help on SQL syntax, and `\\q` quits, returning you to the shell.
""",
            examples=[
                """
A complete first session, prompt by prompt:

```
$ createdb creamery
$ psql creamery
psql (18.4)
Type "help" for help.

creamery=> SELECT 2 + 2;
 ?column?
----------
        4
(1 row)

creamery=> \\q
$
```

Two shell commands, one SQL question, one answered table, one clean exit. The `$` lines went to the shell; everything after the prompt changed went to PostgreSQL.
""",
                """
The "frozen" session that isn't. You type `SELECT current_date` and press Enter — nothing happens. Press Enter again — still nothing. psql hasn't crashed; it never saw a semicolon, so as far as it's concerned you're still mid-command. Type the lone `;` and press Enter: the date comes back immediately. Same behavior, used deliberately, is what lets long commands span several tidy lines.
""",
                """
Wrong room, both directions. Typing `createdb creamery` at the `creamery=>` prompt hands PostgreSQL a shell program's name as if it were SQL — it isn't, and nothing gets created. Typing `SELECT 2 + 2;` at the `$` prompt hands your shell a language it doesn't speak. Rule of thumb: `$` means shell commands like createdb and psql; `creamery=>` means SQL and backslash commands.
""",
            ],
            problems=[
                mc(
                    "pg-first-session-frozen",
                    """
Milo types `SELECT current_date` in psql, presses Enter, and nothing comes back no matter how long he waits. Which action gets Milo the date — and why?
""",
                    [
                        ("A", "Restart the database server — psql has frozen"),
                        ("B", "Retype the command in all capitals — SQL keywords must be uppercase"),
                        ("C", "Type `;` and press Enter — the command was never finished"),
                        ("D", "Type `\\q` first — queries only run after a fresh login"),
                    ],
                    "C",
                    "psql does not send a command to the server until the terminating semicolon arrives; Milo's command is simply still open. Nothing crashed, and SQL keywords are not case-sensitive, so capitalization changes nothing.",
                ),
                mc(
                    "pg-first-session-sequence",
                    """
Priya's terminal shows `$`. She needs a brand-new database called petshop and wants to run `SELECT 2 + 2;` inside it. Which sequence is right?
""",
                    [
                        ("A", "`psql petshop`, then `createdb petshop`, then `SELECT 2 + 2;`"),
                        ("B", "`CREATE DATABASE petshop;` at the `$` prompt, then `psql petshop`"),
                        ("C", "`createdb petshop`, then `SELECT 2 + 2;` at the `$` prompt"),
                        ("D", "`createdb petshop`, then `psql petshop`, then `SELECT 2 + 2;`"),
                    ],
                    "D",
                    "createdb runs at the shell to make the database; psql (also a shell command) opens the session; the SQL runs inside that session. A puts createdb inside psql, where it isn't SQL; B and C feed SQL to the shell.",
                ),
                wr(
                    "pg-first-session-roundtrip",
                    """
Describe the full round trip, command by command, that takes you from a plain terminal to learning what PostgreSQL thinks today's date is, and back out — for a database named orchard that doesn't exist yet. For each command, say which program is receiving it: the shell, psql itself, or the PostgreSQL server (through psql).
""",
                    "Required sequence: `createdb orchard` (received by the shell), `psql orchard` (received by the shell, starting the session), `SELECT current_date;` (SQL, sent through psql to the server — the semicolon must be present or mentioned), and `\\q` (handled by psql itself, returning to the shell). Accept any date-returning SQL in the third step; the attribution of each command matters more than exact spelling.",
                    "`createdb orchard` — shell. `psql orchard` — shell; it opens the session and the prompt becomes orchard=>. `SELECT current_date;` — SQL, sent to the PostgreSQL server once psql sees the semicolon. `\\q` — psql's own quit command, back to the shell.",
                ),
                mc(
                    "pg-first-session-sorting-commands",
                    """
Sort these four commands by which program understands them: `createdb shop` · `SELECT 2 + 2;` · `\\q` · `psql shop`. Which grouping is correct?
""",
                    [
                        ("A", "shell: createdb shop, psql shop · psql itself: \\q · SQL: SELECT 2 + 2;"),
                        ("B", "shell: createdb shop · psql itself: psql shop, \\q · SQL: SELECT 2 + 2;"),
                        ("C", "SQL: createdb shop and SELECT 2 + 2; · psql itself: \\q · shell: psql shop"),
                        ("D", "shell: createdb shop, psql shop, \\q · SQL: SELECT 2 + 2;"),
                    ],
                    "A",
                    "createdb and psql are programs you start from the shell; backslash commands like \\q are psql's own internal commands; SELECT statements are SQL, executed by the server. psql itself is not something psql runs, and \\q means nothing to a shell.",
                ),
                wr(
                    "pg-first-session-pottery",
                    """
Rosa is setting up records for her pottery studio on a fresh PostgreSQL server. She opens a terminal and immediately types `psql studio`, but she can't get a studio session — no studio database exists yet. Explain what Rosa skipped, give the exact command she should run first (naming the prompt it belongs to), and then the command to try again.
""",
                    "Must identify that the database has to be created before it can be opened: run `createdb studio` at the shell ($) prompt, then `psql studio` (also at the shell). Both are shell commands, not SQL — a response that puts createdb inside psql fails the question.",
                    "She skipped creating the database. First `createdb studio` at the shell prompt — createdb is a shell command. Then `psql studio` again, which now opens a session with a studio=> prompt.",
                    review=True,
                ),
                mc(
                    "pg-first-session-exit",
                    """
At the end of a session, Ken's screen shows the prompt `ledger=>`. He wants his shell back to run other programs. Which single command does it?
""",
                    [
                        ("A", "`exit ledger`"),
                        ("B", "`\\q`"),
                        ("C", "`QUIT;`"),
                        ("D", "`close`"),
                    ],
                    "B",
                    "Quitting the session is psql's own job, and psql's internal commands start with a backslash: \\q quits and returns to the shell. The other forms borrow quit syntax from other tools and mean nothing here.",
                    review=True,
                ),
            ],
        )
    ],
)

DEFINE_TABLES = node(
    "pg-define-tables",
    "Give Every Value a Typed Home",
    "Declare a table whose columns carry appropriate types for the questions to come, and remove a table that needs redoing.",
    tags=["postgresql", "sql", "schema"],
    knowledge_points=[
        kp(
            "pg-define-tables-core",
            "Declare typed columns with CREATE TABLE",
            """
Before June's records can go anywhere, they need a declared home. A table is declared once, up front — each column gets a name and a type, comma-separated inside parentheses:

```sql
CREATE TABLE sales (
    cart        varchar(40),
    sale_date   date,
    flavor      varchar(40),
    scoops      int,
    revenue     real
);
```

Name first, then type. psql won't send the command until the semicolon, so spreading it over lines like this is fine — SQL is relaxed about whitespace, and keywords like CREATE aren't case-sensitive.

Four types carry this whole course: `varchar(40)` holds character strings up to 40 characters (cart names, flavors); `int` holds whole numbers (scoop counts); `real` holds numbers with fractional parts (revenue amounts); `date` holds calendar dates. PostgreSQL has many more — smallint, double precision, char, time, timestamp among them — but these four are plenty here.

The type decides what a column can later do for you: number columns can be calculated with, and date columns compare in calendar order. So choose each type for the questions you'll ask, not for whatever's easiest to key in. Scoop counts get added up: `int`. Revenue has cents: `real`, not int.

Mistakes here stay cheap while the table is young: `DROP TABLE sales;` removes the table — definition and all — so you can create it again properly.
""",
            examples=[
                """
Building the carts table from its facts. Each cart has a name ("Bumble" — a character string), a home town (also a string), and a first day on the road (a calendar date). Facts chosen, types follow:

```sql
CREATE TABLE carts (
    name        varchar(40),
    home_city   varchar(40),
    first_day   date
);
```

psql accepts it, and the table now exists — empty, but with every future row's shape already decided.
""",
                """
Type choice is question choice. Two candidate declarations for the scoop count: `scoops varchar(40)` or `scoops int`. Month-end will ask for scoop totals — arithmetic — and int is the whole-number type, while varchar holds spellings, not quantities. The same reasoning puts revenue in `real`: 143.50 has a fractional part that a whole-number column has no room for. Verdict: `scoops int, revenue real`.
""",
                """
A wrong start, repaired for free. The draft `CREATE TABLE sales (varchar(40) cart, date sale_date);` puts each type where its name belongs — CREATE TABLE wants name first, then type, in every column entry. And if a mis-declared scratch table already got created, `DROP TABLE sales;` removes it, rows and definition together, clearing the way to declare it properly. While the table holds nothing, dropping costs nothing.
""",
            ],
            key_prerequisites=["pg-orientation", "pg-first-session"],
            problems=[
                mc(
                    "pg-define-tables-tidepool",
                    """
A tide-pool survey needs a table of observations: which pool (a short code like TP-04), the date checked, the species seen (a name), and the count of individuals. Which declaration matches the facts?
""",
                    [
                        ("A", "CREATE TABLE obs (pool varchar(10), checked varchar(10), species varchar(60), individuals varchar(10));"),
                        ("B", "CREATE TABLE obs (varchar(10) pool, date checked, varchar(60) species, int individuals);"),
                        ("C", "CREATE TABLE obs (pool int, checked date, species varchar(60), individuals real);"),
                        ("D", "CREATE TABLE obs (pool varchar(10), checked date, species varchar(60), individuals int);"),
                    ],
                    "D",
                    "Pool codes contain letters (varchar), the check date is a calendar date (date), species is a name (varchar), and a count of individuals is a whole number (int). A stores everything as text, surrendering dates and arithmetic; B reverses name and type; C calls a lettered code an int and a count a real.",
                ),
                mc(
                    "pg-define-tables-comma",
                    """
This attempt doesn't match CREATE TABLE's comma-separated column list:

```sql
CREATE TABLE loans (
    book varchar(80)
    member varchar(40),
    due date
);
```

Which single repair makes it well-formed?
""",
                    [
                        ("A", "Add a comma after `book varchar(80)`"),
                        ("B", "Move `varchar(80)` in front of `book`"),
                        ("C", "Remove the outer parentheses"),
                        ("D", "Capitalize `create table` — keywords must be uppercase"),
                    ],
                    "A",
                    "Column entries are separated by commas, and the one between the book and member entries is missing. Name-then-type order is already correct, the parentheses are required, and SQL keywords aren't case-sensitive, so D changes nothing.",
                ),
                wr(
                    "pg-define-tables-races",
                    """
A youth swim league needs to record races: the swimmer's name, the meet date, the distance in meters (a whole number), and the finishing time in seconds, which has decimals (like 31.85). Write the complete CREATE TABLE statement for a table named races, choosing from the types varchar(N), int, real, and date — and in one sentence justify your two number-type choices.
""",
                    "The statement must have the shape CREATE TABLE races ( ... ); with comma-separated name-then-type columns: swimmer as varchar(N) for any reasonable N, the meet date as date, distance as int, and seconds as real. The justification must tie int to whole numbers (meters) and real to values with fractional parts (31.85). Any sensible column names and any column order are acceptable.",
                    "CREATE TABLE races (swimmer varchar(60), meet date, distance int, seconds real); — distance is always whole meters, so int fits; finishing times carry decimals like 31.85, which need real.",
                ),
                mc(
                    "pg-define-tables-restart",
                    """
Halfway through setup, Ana realizes her table stock has entirely wrong columns; it holds no rows yet. She wants to rebuild that one table from scratch without touching anything else in the database. Which command clears the way?
""",
                    [
                        ("A", "`dropdb inventory` at the shell — remove and redo the whole database"),
                        ("B", "`DROP TABLE stock;` — removes just that table, definition and all, so she can re-declare it"),
                        ("C", "Run the corrected `CREATE TABLE stock (...);` directly — the new definition replaces the old"),
                        ("D", "Nothing — a table's columns are fixed forever once declared"),
                    ],
                    "B",
                    "DROP TABLE removes exactly the named table so it can be recreated differently — the documented remedy for a table you want to redo. dropdb destroys the entire database and every other table in it; declaring over an existing table doesn't replace it; and D gives up on a cheap, standard fix.",
                ),
                wr(
                    "pg-define-tables-pledges",
                    """
A charity phone-a-thon tracks pledges. Each pledge has: the caller's name, the donor's phone number (like 555-0192, with the dash), the pledge amount in dollars and cents, and the call date. Sketch the CREATE TABLE statement for pledges, and explain in one sentence why the phone number should NOT be an int even though it looks numeric.
""",
                    "The declaration needs caller varchar(N), phone varchar(N), amount real, called date (names may vary; shape and types must be right). The phone explanation must note that 555-0192 isn't a whole number — the dash makes it a character string — and/or that nobody does arithmetic on phone numbers, so varchar is the honest type. Amount must be real (cents), not int.",
                    "CREATE TABLE pledges (caller varchar(60), phone varchar(20), amount real, called date); — a phone number like 555-0192 contains a dash and is never added or averaged, so it's a character string, not an int.",
                    review=True,
                ),
                mc(
                    "pg-define-tables-dues",
                    """
An after-school club declared: `CREATE TABLE dues (member varchar(60), paid date, amount int);` Payments turn out to include amounts like 12.50. Which single change makes the table fit the data?
""",
                    [
                        ("A", "Change paid to varchar(20) — dates are safer stored as text"),
                        ("B", "Change amount to varchar(20) — amounts total up fine as text"),
                        ("C", "Change amount to real — 12.50 has a fractional part that int can't hold; nothing else needs changing"),
                        ("D", "Re-declare member as int — names are shorter as member codes"),
                    ],
                    "C",
                    "The only mismatch is amount: int holds whole numbers, and 12.50 needs a type for fractional values — real. B is the everything-as-text trap: character strings don't total. The date and name columns already have honest types.",
                    review=True,
                ),
            ],
        )
    ],
)

INSERT_ROWS = node(
    "pg-insert-rows",
    "Load the Month",
    "Insert rows with VALUES in both positional and named-column forms, quoting text and date values correctly and omitting columns whose values are unknown.",
    tags=["postgresql", "sql", "insert"],
    knowledge_points=[
        kp(
            "pg-insert-rows-core",
            "Load new rows with INSERT",
            """
The tables are empty; June's records go in one row at a time with INSERT. The plain form states the table, then the values, in the columns' declared order:

```sql
INSERT INTO sales VALUES ('Bumble', '2026-06-05', 'Vanilla', 41, 143.50);
```

Values that aren't plain numbers — names, flavors, dates — travel in **single quotes**; numbers go bare. (Double quotes mean something else entirely in SQL: they preserve the case of column and table names. Values take single quotes only.) Dates accept several spellings, but this course sticks to the unambiguous `'2026-06-05'` form.

The positional form requires you to remember the declared column order — values pair up with columns purely by position, so the fifth value lands in the fifth column, meant or not.

The safer habit — many developers consider it better style — names the columns you're providing, in any order you like:

```sql
INSERT INTO sales (sale_date, cart, flavor, scoops, revenue)
    VALUES ('2026-06-06', 'Clementine', 'Mango', 51, 178.50);
```

Named columns can also simply omit what you don't know: leave a column out of the list, and the new row gets no value recorded there — the honest representation of "the crew didn't tell us." (What that recorded nothing does to later queries gets its own lesson.)
""",
            examples=[
                """
A positional insert, values paired to declared columns. sales was declared as (cart, sale_date, flavor, scoops, revenue), so:

```sql
INSERT INTO sales VALUES ('Juniper', '2026-06-06', 'Vanilla', 33, 115.50);
```

'Juniper' lands in cart because it's first, '2026-06-06' in sale_date because it's second, and so on down the line. psql confirms a single row went in. Position, not meaning, did the pairing.
""",
                """
A named-column insert in scrambled order:

```sql
INSERT INTO sales (scoops, cart, revenue, sale_date, flavor)
    VALUES (15, 'Juniper', 52.50, '2026-06-07', 'Mango');
```

The stored row is identical to what the tidy order would give — 15 goes to scoops because the list says so, not because of where it sits. The names do the pairing, which is exactly why this form survives table changes and human memory better than the positional one.
""",
                """
Quoting, three ways — one right. To record the cart name Bumble: `'Bumble'` in single quotes makes it a value; bare `Bumble` isn't a value at all, so the insert has nothing legal in that slot; and `"Bumble"` in double quotes would name a column or table (double quotes preserve identifier case), not supply a value. Dates follow the value rule too: `'2026-06-14'`, quoted. Numbers alone go bare: 28, 98.00.
""",
            ],
            key_prerequisites=["pg-define-tables"],
            problems=[
                mc(
                    "pg-insert-rows-nursery",
                    """
A plant nursery's table was declared: `CREATE TABLE deliveries (supplier varchar(60), arrived date, species varchar(60), flats int);` Which INSERT correctly stores a delivery of 12 flats of lavender from Bloomfield Farms on 2026-03-18?
""",
                    [
                        ("A", "INSERT INTO deliveries VALUES (Bloomfield Farms, 2026-03-18, lavender, 12);"),
                        ("B", "INSERT INTO deliveries VALUES ('lavender', '2026-03-18', 'Bloomfield Farms', 12);"),
                        ("C", "INSERT INTO deliveries VALUES ('Bloomfield Farms', '2026-03-18', 'lavender', 12);"),
                        ("D", "INSERT INTO deliveries VALUES ('Bloomfield Farms', '2026-03-18', 12, 'lavender');"),
                    ],
                    "C",
                    "Text and date values need single quotes and must follow the declared order supplier, arrived, species, flats. A quotes nothing; B swaps the two varchar columns, so the supplier would be recorded as 'lavender'; D puts the count where the species belongs.",
                ),
                mc(
                    "pg-insert-rows-scrambled",
                    """
Given `CREATE TABLE checkouts (member varchar(40), item varchar(60), out_date date);` and the statement

```sql
INSERT INTO checkouts (out_date, member, item)
    VALUES ('2026-01-09', 'Ines', 'belt sander');
```

what does the stored row look like, read back in declared order (member, item, out_date)?
""",
                    [
                        ("A", "Ines · belt sander · 2026-01-09"),
                        ("B", "2026-01-09 · Ines · belt sander"),
                        ("C", "belt sander · Ines · 2026-01-09"),
                        ("D", "Nothing is stored — a column list must match the declared order"),
                    ],
                    "A",
                    "With named columns, each value lands in the column the list names — out_date gets 2026-01-09, member gets Ines, item gets belt sander — regardless of the declared order. Listing columns in a different order is explicitly allowed, so D's premise is wrong.",
                ),
                wr(
                    "pg-insert-rows-tastings",
                    """
Table: `CREATE TABLE tastings (visitor varchar(40), tasted date, cheese varchar(60), rating int);` Write two INSERT statements for this one fact — "On 2026-05-02, Ravi rated the Alpine Gold cheese a 9" — first using the positional form, then using a named-column form that lists cheese first. Quote exactly what needs quoting.
""",
                    "Positional: values in declared order 'Ravi', '2026-05-02', 'Alpine Gold', 9 — the name, date, and cheese in single quotes, the 9 bare. Named form: the column list starts with cheese and the VALUES order matches that list (e.g. (cheese, visitor, tasted, rating) with 'Alpine Gold' first). Both end with semicolons. Any complete column list is fine as long as value order matches it.",
                    "INSERT INTO tastings VALUES ('Ravi', '2026-05-02', 'Alpine Gold', 9);\nINSERT INTO tastings (cheese, visitor, tasted, rating) VALUES ('Alpine Gold', 'Ravi', '2026-05-02', 9);",
                ),
                mc(
                    "pg-insert-rows-goldfinch",
                    """
Table: `CREATE TABLE sightings (spotter varchar(40), seen date, bird varchar(60), tally int);` A field card reads: "Marisol saw 3 goldfinches — date not recorded." Which statement stores the sighting while honestly leaving the unknown date unrecorded?
""",
                    [
                        ("A", "INSERT INTO sightings VALUES ('Marisol', 'goldfinch', 3);"),
                        ("B", "INSERT INTO sightings (spotter, bird, tally) VALUES ('Marisol', 'goldfinch', 3);"),
                        ("C", "INSERT INTO sightings VALUES ('Marisol', '', 'goldfinch', 3);"),
                        ("D", "INSERT INTO sightings (spotter, bird) VALUES ('Marisol', 'goldfinch', 3);"),
                    ],
                    "B",
                    "Naming the columns lets the unknown middle column simply be omitted. A is positional, so 'goldfinch' would land in the seen (date) column by position; C invents an empty-text stand-in for a date rather than leaving it unrecorded; D names two columns but supplies three values.",
                ),
                wr(
                    "pg-insert-rows-theater",
                    """
A tiny theater logs ticket sales: `CREATE TABLE stubs (show varchar(80), sold date, seats int, total real);` From tonight's notes — "Hedgehog in Winter, 2026-02-14, 4 seats, 58.00" and "The Lantern Route, 2026-02-14, seats not counted, 87.50" — write one INSERT per note, choosing for each the form (positional or named-column) that fits it, and say in a phrase why the second note forces your choice.
""",
                    "First note: either form works; all four values present, text/date quoted, numbers bare. Second note must use the named-column form omitting seats — e.g. INSERT INTO stubs (show, sold, total) VALUES ('The Lantern Route', '2026-02-14', 87.50); — because seats sits between sold and total, an uncounted value has no honest positional slot: by position, 87.50 would land in seats. The reason must connect omission to the named-column form.",
                    "INSERT INTO stubs VALUES ('Hedgehog in Winter', '2026-02-14', 4, 58.00);\nINSERT INTO stubs (show, sold, total) VALUES ('The Lantern Route', '2026-02-14', 87.50); — only a named column list can skip the middle seats column; positionally, the 87.50 would be paired with seats.",
                    review=True,
                ),
                mc(
                    "pg-insert-rows-refills",
                    """
Table: `CREATE TABLE refills (pharmacy varchar(60), filled date, med varchar(60), doses int);` Which statement is quoted correctly throughout?
""",
                    [
                        ("A", "INSERT INTO refills VALUES (Greenway, '2026-07-02', 'amoxicillin', 30);"),
                        ("B", "INSERT INTO refills VALUES ('Greenway', 2026-07-02, 'amoxicillin', 30);"),
                        ("C", "INSERT INTO refills VALUES (\"Greenway\", '2026-07-02', \"amoxicillin\", 30);"),
                        ("D", "INSERT INTO refills VALUES ('Greenway', '2026-07-02', 'amoxicillin', 30);"),
                    ],
                    "D",
                    "Text and date values take single quotes; the bare 30 is a number and needs none. A leaves the pharmacy name unquoted; B leaves the date bare, where it is no longer a date value; C uses double quotes, which name identifiers (preserving their case), not values.",
                    review=True,
                ),
            ],
        )
    ],
)

NODES_A = [ORIENTATION, FIRST_SESSION, DEFINE_TABLES, INSERT_ROWS]
