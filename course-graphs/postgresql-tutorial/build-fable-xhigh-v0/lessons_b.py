"""Nodes: read-columns, filter-rows, sort-results, deduplicate-results."""

from common import kp, mc, node, wr

READ_COLUMNS = node(
    "pg-read-columns",
    "The Database Talks Back",
    "Retrieve chosen columns and computed expressions from a table with SELECT, labeling computed output so results read like a report.",
    tags=["postgresql", "sql", "select"],
    knowledge_points=[
        kp(
            "pg-read-columns-core",
            "Project chosen output with SELECT",
            """
Time for the database to talk back. Reading is a request with two parts — what you want, and from which table:

```sql
SELECT cart, flavor, revenue FROM sales;
```

The answer arrives as a fresh little table with exactly those columns, one output row per stored row. Two things this is not: it isn't a peek at some underlying file — rows arrive in no guaranteed order, and an explicit sort is a later lesson — and it isn't an edit. A query retrieves; the stored rows stay as they were.

The select list takes whole **expressions**, not just column names, computed once per row:

```sql
SELECT cart, revenue / scoops AS per_scoop FROM sales;
```

`AS per_scoop` labels the computed column so the output reads like a report instead of a puzzle. The label is optional; the clarity usually isn't.

There's also `SELECT *` — every column, no typing. Fine for a quick off-the-cuff look; in anything you'll run again, name the columns. A `*` query's output changes whenever someone adds a column to the table, and reports that quietly change shape are where errors hide.

At the creamery, one expression already earns its keep: every scoop costs 3.50, so revenue / scoops should come out 3.50 on every row. Any row where it doesn't is a typing mistake surfacing — hold that thought for the repair lessons.
""",
            examples=[
                """
The plain request. June's sales table holds six rows; asking for three of its five columns —

```sql
SELECT sale_date, cart, revenue FROM sales;
```

— returns six rows of exactly three columns:

```
 sale_date  |    cart    | revenue
------------+------------+---------
 2026-06-05 | Bumble     |  143.50
 2026-06-06 | Bumble     |   98.00
 2026-06-05 | Clementine |   42.00
 2026-06-06 | Clementine |  178.50
 2026-06-06 | Juniper    |  115.50
 2026-06-07 | Juniper    |   52.50
```

You asked for columns by name; you got precisely those, every row.
""",
                """
A computed column. `SELECT cart, sale_date, revenue / scoops AS per_scoop FROM sales;` — take the first row: revenue 143.50, scoops 41, and 143.50 / 41 = 3.50. The output carries a per_scoop column showing 3.50 down the line, because every June sale was priced honestly. The AS label is why the column arrives named per_scoop instead of something anonymous.
""",
                """
No table required. Your very first command, `SELECT 2 + 2;`, was already a select list — one expression, no FROM. A table's role is only to supply rows for the expressions to compute over; a pure calculation needs none. Same machinery from your first session to your last report.
""",
            ],
            key_prerequisites=["pg-define-tables"],
            problems=[
                mc(
                    "pg-read-columns-rentals",
                    """
Table rentals(craft, rented, hours, fee) holds three rows: (kayak, 2026-08-01, 4, 60.00), (canoe, 2026-08-01, 2, 45.00), (kayak, 2026-08-02, 3, 45.00). What does `SELECT craft, fee FROM rentals;` produce?
""",
                    [
                        ("A", "Two rows — kayak·105.00 and canoe·45.00, one per craft"),
                        ("B", "Three rows of all four columns"),
                        ("C", "Three rows — kayak·60.00, canoe·45.00, kayak·45.00, in no guaranteed order"),
                        ("D", "One row — kayak·60.00, the first match"),
                    ],
                    "C",
                    "Projection returns one output row per stored row, carrying just the requested columns; nothing merges the two kayak rows, and no order is promised. A invents a per-craft summary nobody asked for; B ignores the select list; D stops after one row for no reason.",
                ),
                mc(
                    "pg-read-columns-pace",
                    """
Table paces(runner varchar(40), race_date date, km int, minutes real). Which query lists each runner alongside minutes-per-kilometer labeled pace?
""",
                    [
                        ("A", "SELECT runner, minutes / km AS pace FROM paces;"),
                        ("B", "SELECT runner, minutes / km FROM paces AS pace;"),
                        ("C", "SELECT runner, pace FROM paces;"),
                        ("D", "SELECT runner AS pace, minutes / km FROM paces;"),
                    ],
                    "A",
                    "The expression minutes / km belongs in the select list with AS pace attached to it. B attaches the name to the table instead, leaving the computed column unlabeled; C asks for a stored column named pace, which doesn't exist; D relabels the runner, not the computation.",
                ),
                wr(
                    "pg-read-columns-shipments",
                    """
Table shipments(port varchar(40), sailed date, containers int, tonnes real). Write one query producing a three-column report: the port, the containers count, and tonnes-per-container labeled load_factor. Then state what your query changes about the stored shipments table.
""",
                    "Query: SELECT port, containers, tonnes / containers AS load_factor FROM shipments; — the division expression and the AS label are both required (any equivalent expression formatting is fine). The second part must say the query changes nothing: SELECT retrieves; the stored rows are untouched.",
                    "SELECT port, containers, tonnes / containers AS load_factor FROM shipments; It changes nothing — a SELECT reads the table and builds a result; the stored rows stay exactly as they were.",
                ),
                mc(
                    "pg-read-columns-star",
                    """
Nadia saved this query to run every Monday over her team's table: `SELECT * FROM tickets;` During the week a teammate adds a new column to tickets. What happens on Nadia's next Monday run?
""",
                    [
                        ("A", "Her output is unchanged — * captured the column list when she saved the query"),
                        ("B", "Her output gains a column she never asked about — * means whatever columns the table has at run time"),
                        ("C", "The query stops matching any rows until it is re-saved"),
                        ("D", "The new column's values get appended into the last existing column"),
                    ],
                    "B",
                    "* is shorthand for all columns, resolved when the query runs — which is exactly why it's considered bad style in anything durable: adding a column to the table changes the results. The saved text didn't freeze the columns, rows aren't filtered by the select list, and columns never merge.",
                ),
                wr(
                    "pg-read-columns-donations",
                    """
Table donations(donor varchar(60), given date, pledged real, collected real). The campaign manager wants, for each donation row: the donor, and how much of the pledge is still uncollected, labeled outstanding. Write the query, and name one concrete reason to prefer naming columns here over SELECT *.
""",
                    "Query: SELECT donor, pledged - collected AS outstanding FROM donations; — subtraction expression with the AS label. The reason must be concrete: e.g., * would drag in every column and its output would change shape if a column were later added, while the named form keeps the report stable and readable. Generic 'it is better style' without a reason is not enough.",
                    "SELECT donor, pledged - collected AS outstanding FROM donations; Naming the columns keeps the report's shape fixed — with SELECT *, someone adding a column to donations would silently change what my saved report shows.",
                    review=True,
                ),
                mc(
                    "pg-read-columns-flour",
                    """
Table batches(bread varchar(50), baked date, loaves int, flour_kg real). Which query shows each batch's bread name with grams of flour per loaf, labeled g_per_loaf? (1 kg = 1000 g.)
""",
                    [
                        ("A", "SELECT bread, g_per_loaf FROM batches;"),
                        ("B", "SELECT bread, loaves / flour_kg * 1000 AS g_per_loaf FROM batches;"),
                        ("C", "SELECT bread, flour_kg * 1000 / loaves FROM batches AS g_per_loaf;"),
                        ("D", "SELECT bread, flour_kg * 1000 / loaves AS g_per_loaf FROM batches;"),
                    ],
                    "D",
                    "Grams per loaf is flour_kg × 1000 divided by loaves, labeled with AS on the expression itself. A asks for a stored column that doesn't exist — a label names computed output, it doesn't create table columns; B inverts the ratio (loaves per gram, scaled); C hangs the label on the table name.",
                    review=True,
                ),
            ],
        )
    ],
)

FILTER_ROWS = node(
    "pg-filter-rows",
    "Only the Rows You Mean",
    "Keep exactly the rows satisfying a boolean condition, combining comparisons with AND and OR and bounding dates by the calendar.",
    tags=["postgresql", "sql", "where"],
    knowledge_points=[
        kp(
            "pg-filter-rows-core",
            "Restrict rows with WHERE conditions",
            """
Almost every real question secretly starts with "which rows." WHERE makes it explicit — attach a condition, and only the rows for which it's true come back:

```sql
SELECT sale_date, revenue FROM sales
    WHERE cart = 'Bumble' AND revenue >= 100.00;
```

Conditions compare values — `=`, `<`, `<=`, `>`, `>=` — and combine with AND, OR, and NOT. Text and dates compare inside single quotes, exactly as they were inserted. And because sale_date is a date column, `sale_date >= '2026-06-01' AND sale_date <= '2026-06-30'` means June by the calendar — one more payoff of honest types.

Check a condition the way the database does: against one row at a time. That habit dissolves the classic trap. "Sales from Bumble and Juniper" sounds like AND, but no single row's cart equals both names — that condition is true of no row anywhere. Row by row, the honest question is: cart = 'Bumble' OR cart = 'Juniper'. The English "and" often means SQL's OR.
""",
            examples=[
                """
Bumble's big days. Over June's six sales rows, `SELECT sale_date, revenue FROM sales WHERE cart = 'Bumble' AND revenue >= 100.00;` — row by row: the 143.50 Bumble row passes both tests; the 98.00 Bumble row fails the second (98.00 < 100.00); the other four fail the first. One row comes back: 2026-06-05, 143.50.
""",
                """
The AND that keeps nothing. `WHERE cart = 'Bumble' AND cart = 'Juniper'` — test it on the Juniper June 7 row: first comparison false, so the AND is false. On a Bumble row: second comparison false — false again. No row anywhere has one cart value equal to both names, so the result is empty. Rewritten as `cart = 'Bumble' OR cart = 'Juniper'`, four of June's six rows pass — both carts' sales, as intended.
""",
                """
A calendar window. Mango sales in June: `WHERE flavor = 'Mango' AND sale_date >= '2026-06-01' AND sale_date <= '2026-06-30'` — three conditions, all required at once. The two Mango rows (June 6 and June 7) pass all three. The `<=` on the upper bound matters: written as `< '2026-06-30'`, a June 30th sale would be silently dropped from every June report.
""",
            ],
            key_prerequisites=["pg-read-columns"],
            problems=[
                mc(
                    "pg-filter-rows-visits",
                    """
Table visits(patient, seen, minutes, fee) holds: (Amara, 2026-03-02, 30, 80.00), (Ben, 2026-03-02, 45, 110.00), (Amara, 2026-03-09, 60, 140.00), (Chie, 2026-03-16, 30, 80.00). Which rows does `SELECT patient, fee FROM visits WHERE minutes >= 45 AND fee > 100.00;` keep?
""",
                    [
                        ("A", "Ben·110.00 and Amara·140.00"),
                        ("B", "Amara·140.00 only"),
                        ("C", "Ben·110.00 only"),
                        ("D", "All four rows"),
                    ],
                    "A",
                    "Row by row: Ben's row passes (45 ≥ 45, 110 > 100) and Amara's March 9 row passes (60 ≥ 45, 140 > 100); the two 30-minute rows fail the first test. Note ≥ keeps the exactly-45 row — the boundary is inclusive.",
                ),
                mc(
                    "pg-filter-rows-hostel",
                    """
A hostel's table bunks(guest, night, room) holds one row per guest per night. The manager wants every row for the guests Priya and Omar — both people's stays. Which condition does it?
""",
                    [
                        ("A", "WHERE guest = 'Priya' AND guest = 'Omar'"),
                        ("B", "WHERE guest = 'Priya, Omar'"),
                        ("C", "WHERE guest = Priya OR guest = Omar"),
                        ("D", "WHERE guest = 'Priya' OR guest = 'Omar'"),
                    ],
                    "D",
                    "Each row has a single guest value, so the row-by-row question is 'is this row's guest Priya, or is it Omar?' — an OR. A is true of no row (no guest equals both names); B compares against one strange combined string; C drops the quotes, so the names aren't values.",
                ),
                wr(
                    "pg-filter-rows-catches",
                    """
Table catches(boat varchar(40), landed date, species varchar(40), kilos real). Write a query listing the landed date and kilos for every catch by the boat Petrel during April 2026 (April has 30 days) weighing at least 50 kilos.
""",
                    "The WHERE must AND together four conditions: boat = 'Petrel', landed >= '2026-04-01', landed <= '2026-04-30', kilos >= 50 — text and dates quoted, the number bare, and >= (not >) for 'at least'. The select list must include landed and kilos; including boat as well is harmless.",
                    "SELECT landed, kilos FROM catches WHERE boat = 'Petrel' AND landed >= '2026-04-01' AND landed <= '2026-04-30' AND kilos >= 50;",
                ),
                mc(
                    "pg-filter-rows-kennel",
                    """
Table stays(dog, night, kennel) holds: (Biscuit, 2026-05-01, K1), (Waffles, 2026-05-01, K2), (Biscuit, 2026-05-02, K1). The query `SELECT dog FROM stays WHERE dog = 'Biscuit' AND dog = 'Waffles';` returns no rows. Why?
""",
                    [
                        ("A", "Text comparisons need double quotes, so both tests failed on every row"),
                        ("B", "Each row has one dog value; no single row can equal both names, so the condition is true nowhere"),
                        ("C", "AND may only combine numeric comparisons, so the clause was skipped"),
                        ("D", "The two conditions cancel out, so PostgreSQL ignored the WHERE clause entirely"),
                    ],
                    "B",
                    "WHERE tests each row alone, and a row's dog column holds one name — it can't equal 'Biscuit' and 'Waffles' at once. The intended query uses OR. Values take single quotes (A is backwards), and conditions are never skipped or 'canceled' (C, D) — an always-false condition just keeps nothing.",
                ),
                wr(
                    "pg-filter-rows-freezing",
                    """
Table readings(sensor varchar(20), taken date, celsius real) holds: (attic, 2026-01-05, 2.5), (attic, 2026-01-06, -1.0), (cellar, 2026-01-05, 8.0), (porch, 2026-01-06, -3.5), (cellar, 2026-01-06, 7.5). Write a query returning sensor and celsius for readings taken on 2026-01-06 that were below freezing (celsius < 0), and state exactly which rows come back.
""",
                    "Query: SELECT sensor, celsius FROM readings WHERE taken = '2026-01-06' AND celsius < 0; — date equality quoted, numeric comparison bare, both conditions ANDed. Output: attic·-1.0 and porch·-3.5 (cellar's 7.5 fails the temperature test; the 01-05 rows fail the date test). Both rows must be named.",
                    "SELECT sensor, celsius FROM readings WHERE taken = '2026-01-06' AND celsius < 0; — returns attic at -1.0 and porch at -3.5.",
                    review=True,
                ),
                mc(
                    "pg-filter-rows-february",
                    """
A climbing gym ran a February 2026 special (February 2026 ends on the 28th). Casey filters the bookings table slots(climber, day, wall) with: `WHERE day >= '2026-02-01' AND day < '2026-02-28'` — intending all of February. Which booking does his condition wrongly exclude?
""",
                    [
                        ("A", "One on 2026-01-31"),
                        ("B", "One on 2026-02-01"),
                        ("C", "One on 2026-02-28"),
                        ("D", "One on 2026-03-01"),
                    ],
                    "C",
                    "The upper bound uses < where the last day of the month needs <=: February 28th fails 'day < 2026-02-28' yet belongs to February. The 02-01 booking is kept by the inclusive >=, and the January and March dates are correctly outside the window.",
                    review=True,
                ),
            ],
        )
    ],
)

SORT_RESULTS = node(
    "pg-sort-results",
    "Best Day on Top",
    "Order query results with one or more sort keys, choosing each key's direction and predicting how ties resolve.",
    tags=["postgresql", "sql", "order-by"],
    knowledge_points=[
        kp(
            "pg-sort-results-core",
            "Order results with multi-key ORDER BY",
            """
Query results arrive in no promised order — the same question can come back arranged differently tomorrow. When order carries meaning, ask for it:

```sql
SELECT sale_date, cart, revenue FROM sales
    ORDER BY revenue DESC, sale_date;
```

ORDER BY takes one or more sort keys. The first key decides; later keys only break ties among rows the earlier keys consider equal. Each key takes its own direction — `DESC` for descending, `ASC` for ascending, and ascending is the default — so the clause above means biggest revenue first, ties resolved oldest-first. Directions bind per key: `ORDER BY x, y DESC` sorts x ascending and only y descending — not the same clause as `ORDER BY x DESC, y DESC`.

Ascending puts smaller values first. And a sort key can be any expression you could write in the select list — you can order by revenue / scoops without displaying it.
""",
            examples=[
                """
The month, best sale first. `SELECT sale_date, cart, revenue FROM sales ORDER BY revenue DESC;` over June's six rows:

```
 sale_date  |    cart    | revenue
------------+------------+---------
 2026-06-06 | Clementine |  178.50
 2026-06-05 | Bumble     |  143.50
 2026-06-06 | Juniper    |  115.50
 2026-06-06 | Bumble     |   98.00
 2026-06-07 | Juniper    |   52.50
 2026-06-05 | Clementine |   42.00
```

The owner reads the answer to "best single sale?" straight off the top line — that's what sorting is for.
""",
                """
Unordered means unordered. The same `SELECT sale_date, cart, revenue FROM sales;` run twice can arrive in two different arrangements — and neither run is wrong, because no order was requested. A report that "usually comes out sorted" is a report waiting to embarrass you; when order matters, say so with ORDER BY.
""",
                """
Direction binds to its own key. `ORDER BY cart, sale_date DESC` lists carts A-to-Z, and within each cart newest sale first — Bumble's June 6 before its June 5. `ORDER BY cart DESC, sale_date` reverses both decisions: Juniper first, and oldest sales first within each cart. Same rows, two different reports; every key gets its own deliberate direction.
""",
            ],
            key_prerequisites=["pg-read-columns"],
            problems=[
                mc(
                    "pg-sort-results-heats",
                    """
Table entries(runner, bib, seconds) holds: (Mika, 12, 245.5), (Joss, 7, 240.1), (Tave, 3, 245.5), (Rin, 9, 251.0). What are the first TWO rows of `SELECT runner FROM entries ORDER BY seconds, bib;`?
""",
                    [
                        ("A", "Joss, then Mika"),
                        ("B", "Joss, then Tave"),
                        ("C", "Rin, then Mika"),
                        ("D", "Tave, then Joss"),
                    ],
                    "B",
                    "seconds ascending puts Joss (240.1) first. Mika and Tave tie at 245.5, so the second key decides: bib ascending puts Tave (3) before Mika (12). Rin's 251.0 is the slowest, not the fastest.",
                ),
                mc(
                    "pg-sort-results-bookstall",
                    """
A used-book stall's table lots(title, cond, price) grades condition from 1 (best) to 5 (worst). The owner wants the priciest lots first and, among equal prices, the better condition first. Which clause does it?
""",
                    [
                        ("A", "ORDER BY cond, price DESC"),
                        ("B", "ORDER BY price, cond DESC"),
                        ("C", "ORDER BY price DESC, cond"),
                        ("D", "ORDER BY price DESC, cond DESC"),
                    ],
                    "C",
                    "Price is the deciding key and must come first, descending. Better condition means a SMALLER cond number, so the tie-break wants ascending — the default. A promotes the tie-break to first place; B sorts cheapest first; D puts worst condition first among ties.",
                ),
                wr(
                    "pg-sort-results-tryouts",
                    """
Table tryouts(skater varchar(40), attempt_date date, score real). Write a query listing skater and score with the highest scores first and, for equal scores, the earlier attempt first. Then say which sort key your direction word attaches to, and why the other key needs no direction word.
""",
                    "Query: SELECT skater, score FROM tryouts ORDER BY score DESC, attempt_date; — DESC must attach to score only. The explanation must state that each key takes its own direction, DESC binds to score, and attempt_date needs nothing because ascending (earliest first) is the default. Writing attempt_date ASC explicitly is equally correct.",
                    "SELECT skater, score FROM tryouts ORDER BY score DESC, attempt_date; — DESC attaches to score; attempt_date is left ascending because ascending is the default direction, which already means earlier dates first.",
                ),
                mc(
                    "pg-sort-results-shuffle",
                    """
Dev runs `SELECT plate, fee FROM tows;` on Monday and notes the row order. Tuesday, the identical query returns the same rows arranged differently. Which reading is correct?
""",
                    [
                        ("A", "Tuesday's run is an error — a query's output order must repeat exactly"),
                        ("B", "The table was modified overnight — reordered output proves it"),
                        ("C", "The fee column's type changed, which reshuffles output"),
                        ("D", "Nothing is wrong — without ORDER BY no order is promised; add ORDER BY if the report needs one"),
                    ],
                    "D",
                    "Row order in a result is unspecified unless explicitly requested; two runs may differ over identical data. Reordering proves nothing about changes to the table, and no rule says unordered output must repeat.",
                ),
                wr(
                    "pg-sort-results-spelling",
                    """
Table quizzes(student varchar(40), quiz_date date, wrong int) holds: (Ana, 2026-10-06, 2), (Bo, 2026-10-06, 0), (Ana, 2026-10-13, 0), (Cy, 2026-10-13, 4), (Bo, 2026-10-13, 1). Write a query listing all three columns, fewest wrong answers first, ties broken newest quiz first — and give the first three output rows in order.
""",
                    "Query: SELECT student, quiz_date, wrong FROM quizzes ORDER BY wrong, quiz_date DESC; — wrong ascending (default), DESC attached to quiz_date only. First three rows: Ana·2026-10-13·0, then Bo·2026-10-06·0 (the two zero rows, newest date first), then Bo·2026-10-13·1. All three must be right and in this order.",
                    "SELECT student, quiz_date, wrong FROM quizzes ORDER BY wrong, quiz_date DESC; — first Ana 2026-10-13 (0 wrong), then Bo 2026-10-06 (0 wrong, older), then Bo 2026-10-13 (1 wrong).",
                    review=True,
                ),
                mc(
                    "pg-sort-results-crates",
                    """
Table hauls(crate, weight_kg, loaded) holds: (A7, 120, 2026-06-02), (B2, 300, 2026-06-01), (C9, 80, 2026-06-01). The dispatcher wants heaviest crates first and drafts `ORDER BY loaded, weight_kg DESC`. Which crate does the draft put FIRST — and is the draft right in general?
""",
                    [
                        ("A", "B2 — and yes, the clause is correct: DESC covers both keys"),
                        ("B", "B2 — but only by luck: the first key is the load date, so with other dates the heaviest crate could land anywhere"),
                        ("C", "C9 — DESC flips the date key, so the lightest of the newest day leads"),
                        ("D", "A7 — dates sort newest-first by default"),
                    ],
                    "B",
                    "loaded ascending groups the two 06-01 crates first, and weight DESC within that tie puts B2 on top — the right crate, for the wrong reason. The intended clause is ORDER BY weight_kg DESC. DESC binds only to weight_kg (not both keys), and the default direction is ascending, not newest-first.",
                    review=True,
                ),
            ],
        )
    ],
)

DEDUPLICATE = node(
    "pg-deduplicate-results",
    "The Flavors You Actually Sold",
    "Collapse duplicate result rows with DISTINCT, predicting what counts as a duplicate when one or several columns are selected.",
    tags=["postgresql", "sql", "distinct"],
    knowledge_points=[
        kp(
            "pg-deduplicate-results-core",
            "Remove duplicate result rows with DISTINCT",
            """
Ask June's sales for just their flavors and the list stutters: Vanilla, Strawberry, Vanilla, Mango, Vanilla, Mango. Projection keeps one output row per stored row — and many stored rows share a flavor. When the question is "which values occur at all?", request the collapse:

```sql
SELECT DISTINCT flavor FROM sales;
```

DISTINCT removes duplicate rows from the result. The unit it compares is the whole result row — every selected column together — so `SELECT DISTINCT cart, flavor` keeps one copy of each cart-and-flavor pairing, which can be far more rows than one per cart. Choose the select list first; then DISTINCT collapses exact repeats of it.

Like everything in a SELECT, this shapes the answer, not the stored table. And the collapsed list still arrives in no promised order — PostgreSQL does not guarantee that DISTINCT sorts anything — so a tidy readout combines both tools:

```sql
SELECT DISTINCT flavor FROM sales ORDER BY flavor;
```
""",
            examples=[
                """
The month's flavor list. Six stored rows carry flavors Vanilla, Strawberry, Vanilla, Mango, Vanilla, Mango. `SELECT DISTINCT flavor FROM sales ORDER BY flavor;` returns three rows — Mango, Strawberry, Vanilla — the three Vanilla repeats collapsed to one, the two Mango repeats to one, alphabetized for reading.
""",
                """
Two columns change what "duplicate" means. `SELECT DISTINCT cart, flavor FROM sales;` over the same six rows returns six rows — Bumble·Vanilla, Bumble·Strawberry, Clementine·Vanilla, Clementine·Mango, Juniper·Vanilla, Juniper·Mango — because no two rows repeat the whole pairing. One column collapsed six rows to three; two columns collapsed nothing. DISTINCT compares entire result rows, not first columns.
""",
                """
Same tool, different table. "Which towns do our carts call home?" The carts table's home_city column reads Riverton, Riverton, Fairview — two carts share a town. `SELECT DISTINCT home_city FROM carts;` answers with exactly two rows, Riverton and Fairview, because the question was about places, not about carts.
""",
            ],
            key_prerequisites=["pg-read-columns"],
            problems=[
                mc(
                    "pg-deduplicate-results-stamps",
                    """
Table stamps(country, year, denom) holds: (Norway, 1975, 1.00), (Norway, 1975, 2.50), (Chile, 1980, 1.00), (Norway, 1980, 1.00), (Chile, 1980, 5.00). How many rows does `SELECT DISTINCT country, year FROM stamps;` return?
""",
                    [
                        ("A", "2 — one per country"),
                        ("B", "5 — every stored row is already unique"),
                        ("C", "4 — one per distinct denomination"),
                        ("D", "3 — (Norway, 1975), (Chile, 1980), (Norway, 1980)"),
                    ],
                    "D",
                    "The result rows are country-year pairs: Norway-1975 appears twice and collapses to one, Chile-1980 appears twice and collapses to one, Norway-1980 once. DISTINCT compares the whole selected pair — not the country alone (A) and not columns that weren't selected (C).",
                ),
                mc(
                    "pg-deduplicate-results-shelter",
                    """
A shelter's table adoptions(animal, species, adopter, went_home) has hundreds of rows. The director wants a simple list of the different species ever adopted out — each named once. Which query?
""",
                    [
                        ("A", "SELECT DISTINCT animal, species FROM adoptions;"),
                        ("B", "SELECT DISTINCT species FROM adoptions;"),
                        ("C", "SELECT species FROM adoptions;"),
                        ("D", "SELECT DISTINCT * FROM adoptions;"),
                    ],
                    "B",
                    "The question's unit is the species, so select exactly that column and collapse repeats. A keeps one row per animal-species pairing — nearly one per animal; C repeats a species for every adoption; D compares whole stored rows, which are all different anyway.",
                ),
                wr(
                    "pg-deduplicate-results-enrollments",
                    """
Table enrollments(student, course, term) holds: (Lea, Pottery, Fall), (Lea, Welding, Fall), (Sam, Pottery, Spring), (Lea, Pottery, Spring), (Sam, Pottery, Fall). The registrar wants each different student-course combination listed once, ordered alphabetically by student and then course. Write the query and list its output rows.
""",
                    "Query: SELECT DISTINCT student, course FROM enrollments ORDER BY student, course; — both the two-column DISTINCT and the two-key ORDER BY are required. Output: Lea·Pottery, Lea·Welding, Sam·Pottery — Lea's two Pottery terms collapse to one pair, Sam's two to one. All three rows, in that order.",
                    "SELECT DISTINCT student, course FROM enrollments ORDER BY student, course; — output: (Lea, Pottery), (Lea, Welding), (Sam, Pottery).",
                ),
                mc(
                    "pg-deduplicate-results-worry",
                    """
After running `SELECT DISTINCT breed FROM kennel_dogs;` Tomás worries he "deleted the duplicate dogs." What actually happened to the kennel_dogs table?
""",
                    [
                        ("A", "Rows with repeated breeds were removed permanently"),
                        ("B", "The breed column was rewritten so each value appears once"),
                        ("C", "Nothing — DISTINCT collapses repeats in this query's result; the stored rows are untouched"),
                        ("D", "A second table was created holding the duplicates"),
                    ],
                    "C",
                    "SELECT — with or without DISTINCT — retrieves; it never modifies the table. The collapse happened in the result that scrolled past, and only there. Every dog's row is still stored.",
                ),
                wr(
                    "pg-deduplicate-results-marina",
                    """
A marina's table moorings(berth, boat, owner) holds: (1, Skua, Chen), (2, Petrel, Chen), (3, Skua, Osei), (4, Tern, Chen), (5, Skua, Chen). The harbormaster asks: "How many different boat names are moored here, and how many different boat-owner pairings?" Give both numbers, plus the two queries — one per number — whose outputs you counted.
""",
                    "Boat names: SELECT DISTINCT boat FROM moorings; → Skua, Petrel, Tern = 3. Pairings: SELECT DISTINCT boat, owner FROM moorings; → (Skua,Chen), (Petrel,Chen), (Skua,Osei), (Tern,Chen) = 4 — the berth-1 and berth-5 rows collapse because both are Skua-Chen. Both numbers and both queries required; the answer must reflect that the pairing count differs from the name count.",
                    "3 different boats (SELECT DISTINCT boat FROM moorings;) and 4 different boat-owner pairings (SELECT DISTINCT boat, owner FROM moorings;) — Skua appears with two different owners, and the two Skua-Chen berths collapse into one pairing.",
                    review=True,
                ),
                mc(
                    "pg-deduplicate-results-shifts",
                    """
Table shifts(worker, weekday) holds: (Ida, Mon), (Ida, Wed), (Noor, Mon), (Ida, Mon), (Noor, Mon). Which claim about `SELECT DISTINCT worker, weekday FROM shifts;` is right?
""",
                    [
                        ("A", "It returns 3 rows: (Ida, Mon), (Ida, Wed), (Noor, Mon)"),
                        ("B", "It returns 2 rows — one per worker"),
                        ("C", "It returns 5 rows — duplicates collapse only when a single column is selected"),
                        ("D", "It returns 2 rows — (Ida, Mon and Wed) with the weekdays merged together"),
                    ],
                    "A",
                    "The distinct worker-weekday pairs are Ida-Mon (stored twice), Ida-Wed, and Noor-Mon (stored twice) — three result rows. DISTINCT works on any width of result row (C is backwards), keeps pairs rather than one row per worker (B), and never merges different values into one cell (D).",
                    review=True,
                ),
            ],
        )
    ],
)

NODES_B = [READ_COLUMNS, FILTER_ROWS, SORT_RESULTS, DEDUPLICATE]
