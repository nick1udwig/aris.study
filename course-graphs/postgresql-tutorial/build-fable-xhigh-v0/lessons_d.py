"""Nodes: aggregate-functions, aggregate-subqueries, group-by, having."""

from common import kp, mc, node, wr

AGGREGATE_FUNCTIONS = node(
    "pg-aggregate-functions",
    "Boil the Rows Down to One Number",
    "Collapse selected rows into a single summary value with count, sum, avg, max, or min — filtering the input rows first with WHERE.",
    tags=["postgresql", "sql", "aggregates"],
    knowledge_points=[
        kp(
            "pg-aggregate-functions-core",
            "Summarize rows with aggregate functions",
            """
"How much did we make in June?" wants one number, not a listing. An aggregate function computes a single result from multiple input rows:

```sql
SELECT sum(revenue) FROM sales
    WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-30';
```

Five aggregates cover the owner's vocabulary: `sum` (how much altogether), `avg` (typical), `max` and `min` (best and worst), and `count(*)` (how many rows). One output row comes back, holding the one computed value.

WHERE cooperates exactly as you'd hope, because of the order things happen: WHERE selects the input rows first, and the aggregate then computes over the survivors. "Bumble's average sale" is the filter you already know with avg wrapped around what's left.

That ordering has a sharp edge. An aggregate cannot be used in the WHERE clause — `WHERE revenue = max(revenue)` is rejected, because WHERE determines which rows go INTO the aggregate computation, so it has to be evaluated before any aggregate is computed. The itch this leaves — "then how do I find the row holding the maximum?" — is real, and the next lesson scratches it properly.
""",
            examples=[
                """
The June total. All six sales rows pass the June date window, and `sum(revenue)` adds their revenues: 143.50 + 98.00 + 42.00 + 178.50 + 115.50 + 52.50 = 630.00. One row, one number. Narrow the input first and the same aggregate answers a smaller question: `WHERE cart = 'Juniper'` leaves two rows, and sum gives 168.00 — Juniper's June.
""",
                """
The English picks the function. "How many selling days did Juniper text in?" counts rows: `SELECT count(*) FROM sales WHERE cart = 'Juniper';` → 2. "How many scoops did Juniper serve?" adds a column: `SELECT sum(scoops) FROM sales WHERE cart = 'Juniper';` → 33 + 15 = 48. Count tallies rows; sum adds values — mixing them up answers a question nobody asked.
""",
                """
The sharp edge, on purpose. `SELECT cart FROM sales WHERE revenue = max(revenue);` — rejected: max cannot ride in WHERE, since WHERE picks the aggregate's input rows and therefore runs first. What you CAN do already: `SELECT max(revenue) FROM sales WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-30';` → 178.50 — the best sale's value, though not yet its row. Finding the row is the next lesson's opening move.
""",
            ],
            key_prerequisites=["pg-filter-rows"],
            problems=[
                mc(
                    "pg-aggregate-functions-hauls",
                    """
Table hauls(trip, crates, kilos) logs a fishing boat's trips. The co-op asks: "Across all trips, what was the heaviest single haul, in kilos?" Which query answers it?
""",
                    [
                        ("A", "SELECT sum(kilos) FROM hauls;"),
                        ("B", "SELECT count(*) FROM hauls;"),
                        ("C", "SELECT max(crates) FROM hauls;"),
                        ("D", "SELECT max(kilos) FROM hauls;"),
                    ],
                    "D",
                    "Heaviest single haul is the maximum of the kilos column. A totals every trip together; B counts trips; C finds the most crates — a different measure that needn't coincide with the heaviest weight.",
                ),
                mc(
                    "pg-aggregate-functions-tips",
                    """
Table tips(server, shift, amount) holds: (Lu, 2026-03-01, 40.00), (Mo, 2026-03-01, 55.00), (Lu, 2026-03-02, 60.00), (Mo, 2026-03-02, 25.00). What does `SELECT avg(amount) FROM tips WHERE server = 'Lu';` return?
""",
                    [
                        ("A", "45.00 — the average over all four rows"),
                        ("B", "50.00 — the average of Lu's 40.00 and 60.00"),
                        ("C", "100.00 — Lu's total"),
                        ("D", "40.00 — Lu's first amount"),
                    ],
                    "B",
                    "WHERE selects the input rows before the aggregate computes, so avg sees only Lu's two rows: (40 + 60) / 2 = 50. A ignores the filter; C answers a sum question; D forgets that aggregates consume all the selected rows, not the first.",
                ),
                wr(
                    "pg-aggregate-functions-gates",
                    """
Table admissions(gate, entered, visitors) logs daily gate counts. Write two queries for the park office: (1) the total visitors through gate North in July 2026 (July has 31 days); (2) how many day-rows that July total was computed over. Name the aggregate you chose for each and say why in a phrase.
""",
                    "(1) SELECT sum(visitors) FROM admissions WHERE gate = 'North' AND entered >= '2026-07-01' AND entered <= '2026-07-31'; — sum, because the question adds up a column's values. (2) Same FROM/WHERE with count(*) — count, because the question tallies qualifying rows, not any column's values. Both queries need the gate condition AND both date bounds.",
                    "SELECT sum(visitors) FROM admissions WHERE gate = 'North' AND entered >= '2026-07-01' AND entered <= '2026-07-31'; — sum adds the visitor counts. SELECT count(*) FROM admissions WHERE gate = 'North' AND entered >= '2026-07-01' AND entered <= '2026-07-31'; — count(*) tallies how many day-rows fed that total.",
                ),
                mc(
                    "pg-aggregate-functions-stipends",
                    """
Table stipends(fellow, month_paid, dollars). Petra wants the fellow(s) paid the single largest stipend and drafts: `SELECT fellow FROM stipends WHERE dollars = max(dollars);` What happens, and why?
""",
                    [
                        ("A", "It works — max is computed first because it appears on the right of the ="),
                        ("B", "It's rejected — max only applies to whole-number columns"),
                        ("C", "It returns every fellow — comparing against max(dollars) matches any amount"),
                        ("D", "It's rejected — WHERE chooses the rows that feed aggregates, so it runs before any aggregate and can't contain one"),
                    ],
                    "D",
                    "Aggregates cannot appear in WHERE: the clause determines which rows are included in aggregate computation, so it is evaluated first — the draft asks for a number that doesn't exist yet. Position in the comparison changes nothing, and the restriction has nothing to do with column types.",
                ),
                wr(
                    "pg-aggregate-functions-gusts",
                    """
Table gusts(station, recorded, mph) holds: (Ridge, 2026-01-04, 62.0), (Cove, 2026-01-04, 38.5), (Ridge, 2026-01-05, 71.5), (Cove, 2026-01-05, 44.0), (Ridge, 2026-01-06, 58.0). The safety board needs: the strongest gust recorded at Ridge, and the number of Ridge readings. Write both queries and give both answers.
""",
                    "SELECT max(mph) FROM gusts WHERE station = 'Ridge'; → 71.5. SELECT count(*) FROM gusts WHERE station = 'Ridge'; → 3. The WHERE must appear in both queries (the filter feeds the aggregate its inputs); answers must match the data.",
                    "SELECT max(mph) FROM gusts WHERE station = 'Ridge'; → 71.5 mph. SELECT count(*) FROM gusts WHERE station = 'Ridge'; → 3 readings.",
                    review=True,
                ),
                mc(
                    "pg-aggregate-functions-pledgemean",
                    """
Table pledges(donor, amount) holds 200 rows. A fundraiser needs the typical (mean) pledge among pledges of at least 25.00. Which query is right?
""",
                    [
                        ("A", "SELECT avg(amount) >= 25.00 FROM pledges;"),
                        ("B", "SELECT amount FROM pledges WHERE avg(amount) >= 25.00;"),
                        ("C", "SELECT avg(amount) FROM pledges WHERE amount >= 25.00;"),
                        ("D", "SELECT avg(amount >= 25.00) FROM pledges;"),
                    ],
                    "C",
                    "The 25.00 test picks which rows feed the average, so it's a WHERE on the plain column; avg then summarizes the survivors. A computes an average and then asks a strange question of it; B puts an aggregate inside WHERE, which is rejected; D tries to average a condition instead of the amounts.",
                    review=True,
                ),
            ],
        )
    ],
)

AGGREGATE_SUBQUERIES = node(
    "pg-aggregate-subqueries",
    "Let a Query Stand In for a Value",
    "Find the rows meeting an aggregate benchmark by computing the aggregate in a parenthesized subquery and comparing rows against its result.",
    tags=["postgresql", "sql", "subquery"],
    knowledge_points=[
        kp(
            "pg-aggregate-subqueries-core",
            "Compare rows against an aggregate via a subquery",
            """
You can compute the month's best sale value — `max(revenue)` — but the owner asks a sharper question: *which sale was it?* Which cart, what day? The row-finding has to happen in WHERE, and WHERE can't hold the aggregate. The move: let a whole query stand where a value would.

```sql
SELECT cart, sale_date, revenue FROM sales
    WHERE revenue = (SELECT max(revenue) FROM sales);
```

The parenthesized part — a **subquery** — runs as an independent computation. It answers its own little question ("what is the maximum revenue?"), its single value takes its place in the outer WHERE, and the outer query then filters row by row against that value like any ordinary condition. No circularity: the aggregate lives in its own query, computed separately from what the outer query is doing.

And subqueries are full queries, so each can carry its own WHERE. That matters the moment a benchmark has a scope. The best JUNE sale needs June bounds inside the subquery — otherwise you benchmark against all time — and in the outer query too, or some other month's row that happens to tie June's maximum walks into the answer. Ask of every benchmark: computed over which rows? compared against which rows? The answers may legitimately differ; make each one deliberate.
""",
            examples=[
                """
The best sale, found. Inner question first: `(SELECT max(revenue) FROM sales)` over June's six rows → 178.50. That value slots into the outer condition, which now reads like plain filtering — `WHERE revenue = 178.50` — and keeps exactly one row: Clementine, 2026-06-06, Mango's big day. Two questions, honestly separated: one computes the benchmark, the other finds who met it.
""",
                """
Scope both halves. Suppose the books also held a July row: Bumble·2026-07-02·143.50. "Best sale of June 1–5" done right:

```sql
SELECT cart, sale_date, revenue FROM sales
    WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-05'
      AND revenue = (SELECT max(revenue) FROM sales
                     WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-05');
```

The subquery's bounds make the benchmark early-June's own maximum (143.50, Bumble) rather than the whole table's 178.50. The outer bounds keep the July 143.50 row — a tie from the wrong month — out of the answer. Drop either set of bounds and you answer a subtly different question.
""",
                """
Below the fleet's typical day. Benchmarks aren't only maxima:

```sql
SELECT cart, sale_date, revenue FROM sales
    WHERE revenue < (SELECT avg(revenue) FROM sales);
```

The subquery computes June's average, 630.00 / 6 = 105.00; the outer filter keeps the rows under it — Bumble's 98.00, Clementine's 42.00, Juniper's 52.50. Same shape, different aggregate, different comparison.
""",
            ],
            key_prerequisites=["pg-aggregate-functions"],
            problems=[
                mc(
                    "pg-aggregate-subqueries-dives",
                    """
Table dives(diver, dive_date, depth_m). Which query lists the diver(s) and date(s) of the deepest dive on record?
""",
                    [
                        ("A", "SELECT diver, dive_date FROM dives WHERE depth_m = max(depth_m);"),
                        ("B", "SELECT diver, dive_date FROM dives WHERE depth_m = (SELECT max(depth_m) FROM dives);"),
                        ("C", "SELECT diver, dive_date, max(depth_m) FROM dives;"),
                        ("D", "SELECT diver, dive_date FROM dives WHERE (SELECT depth_m FROM dives) = max(depth_m);"),
                    ],
                    "B",
                    "The benchmark must be computed in its own parenthesized subquery, whose single value the outer WHERE compares rows against. A puts the aggregate directly in WHERE — rejected; C tries to list per-row columns beside a whole-table maximum instead of filtering; D scrambles both halves.",
                ),
                mc(
                    "pg-aggregate-subqueries-quotes",
                    """
Table quotes(vendor, quoted, price) holds: (Apex, 2026-02-01, 840.00), (Boro, 2026-02-01, 795.00), (Crux, 2026-02-02, 795.00), (Apex, 2026-02-03, 810.00). What does `SELECT vendor, quoted FROM quotes WHERE price = (SELECT min(price) FROM quotes);` return?
""",
                    [
                        ("A", "Boro·2026-02-01 and Crux·2026-02-02 — both rows tie the minimum"),
                        ("B", "Boro·2026-02-01 only — the earliest minimum"),
                        ("C", "795.00"),
                        ("D", "Apex·2026-02-03 — the latest quote wins"),
                    ],
                    "A",
                    "The subquery yields 795.00, and the outer filter keeps every row equal to it — two vendors tied, two rows returned. Nothing prefers the earlier row; and C is the subquery's own answer, not the outer query's.",
                ),
                wr(
                    "pg-aggregate-subqueries-laps",
                    """
Table laps(swimmer, swum, seconds) holds: (Noa, 2026-04-01, 31.2), (Kai, 2026-04-01, 29.8), (Noa, 2026-04-02, 30.1), (Kai, 2026-04-02, 30.9). Write a query returning the swimmer, date, and time of the fastest lap (smallest seconds). Then narrate the two conceptual steps of its evaluation and give the final output.
""",
                    "Query: SELECT swimmer, swum, seconds FROM laps WHERE seconds = (SELECT min(seconds) FROM laps); Steps: the subquery independently computes the benchmark min = 29.8; the outer query then filters rows against 29.8 like an ordinary condition. Output: Kai·2026-04-01·29.8. All three parts required; min (not max) is the fastest lap.",
                    "SELECT swimmer, swum, seconds FROM laps WHERE seconds = (SELECT min(seconds) FROM laps); — first the subquery answers 'what is the smallest seconds?' → 29.8; then the outer query keeps rows whose seconds equal 29.8 → Kai, 2026-04-01, 29.8.",
                ),
                mc(
                    "pg-aggregate-subqueries-march",
                    """
Table sales_log(store, sold, total) spans January through December 2026. Dana wants the store and date of the largest MARCH sale. Which query is fully correct?
""",
                    [
                        ("A", "SELECT store, sold FROM sales_log WHERE total = (SELECT max(total) FROM sales_log WHERE sold >= '2026-03-01' AND sold <= '2026-03-31');"),
                        ("B", "SELECT store, sold FROM sales_log WHERE sold >= '2026-03-01' AND sold <= '2026-03-31' AND total = (SELECT max(total) FROM sales_log);"),
                        ("C", "SELECT store, sold FROM sales_log WHERE sold >= '2026-03-01' AND sold <= '2026-03-31' AND total = (SELECT max(total) FROM sales_log WHERE sold >= '2026-03-01' AND sold <= '2026-03-31');"),
                        ("D", "SELECT store, sold FROM sales_log WHERE total = (SELECT max(total) FROM sales_log);"),
                    ],
                    "C",
                    "The benchmark must be March's own maximum (bounds inside the subquery) AND the answering rows must themselves be March rows (bounds outside), or an identical total from another month sneaks in. A omits the outer bounds; B benchmarks against the whole year, likely returning nothing for March; D answers 'the year's largest sale.'",
                ),
                wr(
                    "pg-aggregate-subqueries-rents",
                    """
Table rents(tenant, unit, monthly) holds: (Vo, 2A, 1450.00), (Ash, 3B, 1975.00), (Ida, 1C, 1200.00), (Rae, 2B, 1450.00). (1) Write a query listing tenants who pay above the building's average rent, with their amount. (2) Compute the average yourself and state the query's output rows.
""",
                    "Query: SELECT tenant, monthly FROM rents WHERE monthly > (SELECT avg(monthly) FROM rents); Average: (1450 + 1975 + 1200 + 1450) / 4 = 6075 / 4 = 1518.75. Output: Ash·1975.00 only — both 1450 rows fall below the average. Arithmetic and the single-row output both required.",
                    "SELECT tenant, monthly FROM rents WHERE monthly > (SELECT avg(monthly) FROM rents); — the average is 6075/4 = 1518.75, so only Ash (1975.00) is returned.",
                    review=True,
                ),
                mc(
                    "pg-aggregate-subqueries-halcyon",
                    """
Table catch_weights(boat, day, kg). Which English question does this query answer?

```sql
SELECT boat, day FROM catch_weights
    WHERE kg < (SELECT avg(kg) FROM catch_weights WHERE boat = 'Halcyon');
```
""",
                    [
                        ("A", "Which of Halcyon's days fell below the whole fleet's average?"),
                        ("B", "Which boat-days, fleet-wide, fell below Halcyon's own average catch?"),
                        ("C", "Which boat-days fell below the fleet-wide average?"),
                        ("D", "Which boats never caught more than Halcyon's best day?"),
                    ],
                    "B",
                    "The subquery's WHERE scopes the benchmark: it averages Halcyon's rows only. The outer query has no boat restriction, so every boat's days are compared against that Halcyon-specific number. A reverses which half is scoped; C ignores the subquery's WHERE; D describes a max comparison that isn't here.",
                    review=True,
                ),
            ],
        )
    ],
)

GROUP_BY = node(
    "pg-group-by",
    "One Line per Cart",
    "Produce one summary row per group with GROUP BY, choosing the grouping column and the per-group aggregates.",
    tags=["postgresql", "sql", "group-by"],
    knowledge_points=[
        kp(
            "pg-group-by-core",
            "Summarize per group with GROUP BY",
            """
The report's centerpiece — revenue per cart — wants three lines: more than one number, fewer than all the rows. GROUP BY carves the input rows into groups sharing a value, and every aggregate then runs once per group:

```sql
SELECT cart, sum(revenue) FROM sales GROUP BY cart;
```

One output row per cart. In that select list, two kinds of things make sense: the grouping column (every row in a group agrees on it, so there's one honest value to print) and aggregates (each computed over just that group's rows). `count(*)` alongside works the same way — "how many selling days per cart" — one tally per group.

WHERE still works and still goes first: filter the input rows, then group the survivors, then aggregate each group. Restricting to the first week and then grouping gives first-week-only totals per cart.

Group by the identity you're reporting on, not the number you're summarizing. "Revenue per cart" groups by cart and sums revenue; grouping by revenue would build groups of equal amounts — a different and rarely wanted question.
""",
            examples=[
                """
Three buckets, three lines — the diagram traces every row's journey. June's six rows carve into a Bumble group (143.50, 98.00), a Clementine group (42.00, 178.50), a Juniper group (115.50, 52.50), and `SELECT cart, sum(revenue) FROM sales GROUP BY cart;` sums each:

```
    cart    |  sum
------------+--------
 Bumble     | 241.50
 Clementine | 220.50
 Juniper    | 168.00
```

Six input rows in, one output row per group out.
""",
                """
Several aggregates ride along at once. `SELECT cart, count(*), max(revenue) FROM sales GROUP BY cart;` answers two per-cart questions in one pass — how many selling days, and the best single day:

```
    cart    | count |  max
------------+-------+--------
 Bumble     |     2 | 143.50
 Clementine |     2 | 178.50
 Juniper    |     2 | 115.50
```

Each aggregate is computed over the same group's rows; printing cart is safe because every row in a group shares it.
""",
                """
Filter first, then group. Late-week per-cart totals: `SELECT cart, sum(revenue) FROM sales WHERE sale_date >= '2026-06-06' GROUP BY cart;` — WHERE removes the two June 5 rows before any grouping, so the sums cover June 6 onward only: Bumble 98.00, Clementine 178.50, Juniper 168.00. Same machinery pointed at a different identity works too: `SELECT flavor, sum(scoops) FROM sales GROUP BY flavor;` → Mango 66, Strawberry 28, Vanilla 86.
""",
            ],
            key_prerequisites=["pg-aggregate-functions"],
            problems=[
                mc(
                    "pg-group-by-gyms",
                    """
Table checkins(gym, day, members) holds: (East, Mon, 40), (West, Mon, 25), (East, Tue, 35), (West, Tue, 30), (East, Wed, 45). What does `SELECT gym, sum(members) FROM checkins GROUP BY gym;` return?
""",
                    [
                        ("A", "One row: 175"),
                        ("B", "East·120 and West·55"),
                        ("C", "Five rows, one per check-in"),
                        ("D", "East·40 and West·25 — each gym's first row"),
                    ],
                    "B",
                    "Grouping by gym makes two groups; sum runs once per group: East 40+35+45 = 120, West 25+30 = 55. One grand total ignores the grouping; per-row output ignores the aggregation; and aggregates consume all of a group's rows, not the first one found.",
                ),
                mc(
                    "pg-group-by-repairs",
                    """
Table repairs(shop, fixed, minutes, charge). Which query gives the number of repairs per shop?
""",
                    [
                        ("A", "SELECT shop, sum(minutes) FROM repairs GROUP BY shop;"),
                        ("B", "SELECT count(*) FROM repairs;"),
                        ("C", "SELECT shop, count(*) FROM repairs GROUP BY count(*);"),
                        ("D", "SELECT shop, count(*) FROM repairs GROUP BY shop;"),
                    ],
                    "D",
                    "Per shop means group by the shop identity; counting rows within each group is count(*). A totals minutes, a different question; B counts everything once with no per-shop lines; C tries to group by the summary instead of the identity — the groups must exist before anything is counted.",
                ),
                wr(
                    "pg-group-by-cafes",
                    """
Table pours(cafe, poured, cups, grams) logs each day's coffee service. Write one query giving, for February 2026 only (28 days that year), each cafe's total cups AND its single biggest cups day — both in one result. Then state the output's shape: how many rows, and which columns.
""",
                    "Query: SELECT cafe, sum(cups), max(cups) FROM pours WHERE poured >= '2026-02-01' AND poured <= '2026-02-28' GROUP BY cafe; — the February bounds must be in WHERE (inputs filtered before grouping), and both aggregates ride in one select list. Shape: one row per cafe appearing in February's data; columns cafe, the sum, and the max.",
                    "SELECT cafe, sum(cups), max(cups) FROM pours WHERE poured >= '2026-02-01' AND poured <= '2026-02-28' GROUP BY cafe; — one output row per cafe, with three columns: the cafe, its February cup total, and its biggest single February day.",
                ),
                mc(
                    "pg-group-by-fines",
                    """
A librarian wants fines collected per branch from ledger(branch, fined, dollars) — but drafts `GROUP BY dollars`. What does the draft build, and what's the repair?
""",
                    [
                        ("A", "Groups of equal fine amounts — one group per distinct dollar value, not per branch; repair: GROUP BY branch with sum(dollars) in the select list"),
                        ("B", "One row per branch — the draft is already right"),
                        ("C", "An empty result — grouping only works on text columns"),
                        ("D", "One grand total — GROUP BY defaults to the whole table when given a number"),
                    ],
                    "A",
                    "GROUP BY groups rows sharing a value in the named column — group by dollars and all the 5.00 fines huddle together regardless of branch. The identity being reported on (branch) is what to group by; the number being summarized (dollars) is what to aggregate.",
                ),
                wr(
                    "pg-group-by-shuttles",
                    """
Table shuttle_runs(driver, run_date, riders) holds: (Faye, 2026-09-01, 18), (Gus, 2026-09-01, 22), (Faye, 2026-09-02, 25), (Gus, 2026-09-02, 12), (Faye, 2026-09-03, 20). Give (1) the query for total riders carried per driver and (2) its exact output; then (3) the output if you group the same sum by run_date instead.
""",
                    "(1) SELECT driver, sum(riders) FROM shuttle_runs GROUP BY driver; (2) Faye·63 (18+25+20), Gus·34 (22+12). (3) Grouped by run_date: 2026-09-01·40, 2026-09-02·37, 2026-09-03·20 — one row per date. All three parts, with correct arithmetic, required; the contrast shows the grouping column choosing the report's identity.",
                    "SELECT driver, sum(riders) FROM shuttle_runs GROUP BY driver; → Faye 63, Gus 34. Grouped by run_date instead: 2026-09-01 → 40, 2026-09-02 → 37, 2026-09-03 → 20.",
                    review=True,
                ),
                mc(
                    "pg-group-by-stalls",
                    """
Table stalls(market, stall_fee, booked) holds 300 rows across 4 markets. Which query answers "the highest stall fee each market has charged"?
""",
                    [
                        ("A", "SELECT max(stall_fee) FROM stalls;"),
                        ("B", "SELECT market, stall_fee FROM stalls;"),
                        ("C", "SELECT market, max(stall_fee) FROM stalls GROUP BY market;"),
                        ("D", "SELECT market, max(stall_fee) FROM stalls GROUP BY stall_fee;"),
                    ],
                    "C",
                    "'Each market' calls for one row per market — GROUP BY market — with max computed within each group: four rows. A gives one number for all markets combined; B lists 300 raw rows and answers nothing; D groups by the fee amounts themselves, producing a row per distinct fee rather than per market.",
                    review=True,
                ),
            ],
        )
    ],
)

HAVING = node(
    "pg-having",
    "Filtering Finished Groups",
    "Filter grouped results with HAVING, routing each condition to WHERE (input rows, before) or HAVING (group summaries, after).",
    tags=["postgresql", "sql", "having"],
    knowledge_points=[
        kp(
            "pg-having-core",
            "Route each condition to its clause",
            """
"Show the carts whose June total beat 200.00." That condition tests a group's summary — but WHERE only ever sees individual input rows, before any groups exist. Filtering on the far side of grouping has its own clause:

```sql
SELECT cart, sum(revenue) FROM sales
    WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-30'
    GROUP BY cart
    HAVING sum(revenue) > 200.00;
```

One pipeline, in fixed order — the diagram walks it: WHERE selects input rows → GROUP BY forms groups → aggregates compute per group → HAVING selects among the finished group rows. That's the entire difference: WHERE picks what goes INTO the aggregation; HAVING picks among what comes OUT. It's why WHERE must not contain an aggregate, and why HAVING nearly always does.

Routing is mechanical once you ask what a condition tests. A single row's own values — its date, its cart, its amount? WHERE. A computed group summary — the total, the count, the maximum? HAVING. (A condition without any aggregate — a test on the grouping column, say — is technically allowed in HAVING, but it's seldom useful there: the same test in WHERE excludes those rows before any grouping-and-summing effort is spent on them.)
""",
            examples=[
                """
The bonus list, traced stage by stage. Six June rows pass WHERE → three groups form → sums compute: Bumble 241.50, Clementine 220.50, Juniper 168.00 → HAVING sum(revenue) > 200.00 keeps Bumble and Clementine, drops Juniper. Two output rows. The 200.00 test could not have been a WHERE: no single row knows its cart's total.
""",
                """
Two conditions, two clauses. "Which carts totaled at least 30 Vanilla scoops?" The flavor test examines each row's own value — WHERE. The 30-scoop test examines a per-cart total — HAVING:

```sql
SELECT cart, sum(scoops) FROM sales
    WHERE flavor = 'Vanilla'
    GROUP BY cart
    HAVING sum(scoops) >= 30;
```

Vanilla rows: Bumble 41, Clementine 12, Juniper 33. The HAVING keeps Bumble and Juniper. Swap the clauses and the query stops making sense — a row has no total, and a finished group has no single flavor to test.
""",
                """
Allowed, but wasteful. "Per-cart totals, excluding Juniper" can be written GROUP BY cart HAVING cart <> 'Juniper' — the grouping column's value is well-defined per group, so it's legal — but the same test as WHERE cart <> 'Juniper' removes Juniper's rows before any grouping and summing is spent on them. Same two output rows either way; the row-level home is simply the more efficient one. Save HAVING for what only HAVING can do.
""",
            ],
            key_prerequisites=["pg-group-by"],
            problems=[
                mc(
                    "pg-having-boxes",
                    """
Table orders(bakery, placed, boxes). The buyer wants: bakeries that ordered more than 50 boxes in total during May 2026 (31 days). Which query routes each condition to the right clause?
""",
                    [
                        ("A", "SELECT bakery, sum(boxes) FROM orders WHERE placed >= '2026-05-01' AND placed <= '2026-05-31' AND sum(boxes) > 50 GROUP BY bakery;"),
                        ("B", "SELECT bakery, sum(boxes) FROM orders GROUP BY bakery HAVING placed >= '2026-05-01' AND sum(boxes) > 50;"),
                        ("C", "SELECT bakery, sum(boxes) FROM orders HAVING sum(boxes) > 50 WHERE placed >= '2026-05-01' GROUP BY bakery;"),
                        ("D", "SELECT bakery, sum(boxes) FROM orders WHERE placed >= '2026-05-01' AND placed <= '2026-05-31' GROUP BY bakery HAVING sum(boxes) > 50;"),
                    ],
                    "D",
                    "The date test examines each row's own placed value — WHERE, before grouping; the more-than-50 test examines each bakery's computed total — HAVING, after. A smuggles an aggregate into WHERE; B tests a row-level date on finished groups (whose rows have many dates); C scrambles the clause order.",
                ),
                mc(
                    "pg-having-pools",
                    """
Table swims(pool, day, swimmers) holds: (North, Mon, 60), (South, Mon, 20), (North, Tue, 45), (South, Tue, 25), (East, Mon, 50). What does `SELECT pool, sum(swimmers) FROM swims GROUP BY pool HAVING sum(swimmers) >= 50;` return?
""",
                    [
                        ("A", "North·105 and East·50"),
                        ("B", "North·105 only"),
                        ("C", "North·105, South·45, East·50"),
                        ("D", "North·60 and East·50 — the Monday rows"),
                    ],
                    "A",
                    "Totals per pool: North 105, South 45, East 50. HAVING's >= keeps totals of exactly 50 too, so East stays and South falls. B misreads >= as >; C skips the HAVING; D filters rows rather than group totals.",
                ),
                wr(
                    "pg-having-gifts",
                    """
Table gifts(chapter, given, dollars). Write the query for: "total dollars per chapter, counting only gifts of 10.00 or more, and showing only chapters whose qualifying total reaches 500.00." Then justify, one sentence each, where you put the 10.00 test and where you put the 500.00 test.
""",
                    "Query: SELECT chapter, sum(dollars) FROM gifts WHERE dollars >= 10.00 GROUP BY chapter HAVING sum(dollars) >= 500.00; — the 10.00 test examines a single row's own value, so it belongs in WHERE, trimming the aggregate's inputs; the 500.00 test examines each chapter's computed total, which exists only after grouping and summing, so it must be HAVING. Both justifications must reference row-value versus group-summary.",
                    "SELECT chapter, sum(dollars) FROM gifts WHERE dollars >= 10.00 GROUP BY chapter HAVING sum(dollars) >= 500.00; — 10.00 tests each gift row on its own, so WHERE handles it before grouping; 500.00 tests a per-chapter total that only exists after aggregation, which is HAVING's side of the pipeline.",
                ),
                mc(
                    "pg-having-boardings",
                    """
Riley wants stations averaging under 40 riders and writes: `SELECT station, avg(riders) FROM boardings GROUP BY station WHERE avg(riders) < 40;` — it's refused. Which rewrite expresses the intent?
""",
                    [
                        ("A", "... FROM boardings WHERE riders < 40 GROUP BY station;"),
                        ("B", "... FROM boardings GROUP BY station HAVING avg(riders) < 40;"),
                        ("C", "... FROM boardings WHERE avg(riders) < 40 GROUP BY station; — same clauses, tidier order"),
                        ("D", "... FROM boardings GROUP BY avg(riders) HAVING station < 40;"),
                    ],
                    "B",
                    "The test examines a per-station average — a group summary — so it lives in HAVING, after grouping. A changes the meaning entirely: it discards high-ridership ROWS first, then averages what's left, which is not 'stations whose average is under 40.' C still puts an aggregate in WHERE; D inverts identity and summary.",
                ),
                wr(
                    "pg-having-sap",
                    """
Table sap_hauls(grove, hauled, liters) holds: (Birch Hill, 2026-03-02, 120.0), (Maple Run, 2026-03-02, 340.0), (Birch Hill, 2026-03-05, 210.0), (Maple Run, 2026-03-06, 180.0), (Cedar Flat, 2026-03-06, 90.0). The co-op pays a bonus to groves hauling more than 300 liters total. (1) Write the bonus-list query (grove and total) and state its output. (2) The rule changes: only hauls of at least 100 liters count toward the total. Say which clause this adds, write it, and state the new output.
""",
                    "(1) SELECT grove, sum(liters) FROM sap_hauls GROUP BY grove HAVING sum(liters) > 300; → Birch Hill·330, Maple Run·520. (2) The new rule tests individual haul rows, adding WHERE liters >= 100 before GROUP BY; Cedar Flat's 90 no longer feeds any total (it never qualified anyway), and since every Birch Hill and Maple Run haul is ≥ 100, the output is unchanged: Birch Hill·330, Maple Run·520. The response must place the new test in WHERE, not HAVING.",
                    "(1) SELECT grove, sum(liters) FROM sap_hauls GROUP BY grove HAVING sum(liters) > 300; → Birch Hill 330, Maple Run 520. (2) A WHERE on the row value: WHERE liters >= 100 — inputs are trimmed before grouping. Here every qualifying grove's hauls were already ≥ 100, so the bonus list is unchanged.",
                    review=True,
                ),
                mc(
                    "pg-having-depots",
                    """
Consider two queries over pickups(depot, picked, parcels):
Query 1: `SELECT depot, count(*) FROM pickups GROUP BY depot HAVING depot = 'Union';`
Query 2: `SELECT depot, count(*) FROM pickups GROUP BY depot HAVING count(*) > 12;`
One of these tests could move to WHERE with identical results; the other cannot. Which claim is right?
""",
                    [
                        ("A", "Query 2's test could move to WHERE; Query 1's cannot"),
                        ("B", "Both tests could move — WHERE and HAVING are interchangeable"),
                        ("C", "Query 1's test could move to WHERE (it tests the grouping column's value); Query 2's cannot (WHERE can't contain an aggregate)"),
                        ("D", "Neither can move — HAVING conditions are locked after grouping"),
                    ],
                    "C",
                    "depot = 'Union' tests a value each input row carries, so WHERE depot = 'Union' gives the same result more efficiently — no other groups get built at all. count(*) > 12 tests a summary that exists only after grouping, and WHERE must not contain aggregates. The clauses meet at the pipeline's two ends; they aren't interchangeable.",
                    review=True,
                ),
            ],
        )
    ],
)

NODES_D = [AGGREGATE_FUNCTIONS, AGGREGATE_SUBQUERIES, GROUP_BY, HAVING]
