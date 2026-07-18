"""Nodes: missing-values, join-tables, outer-joins."""

from common import kp, mc, node, wr

MISSING_VALUES = node(
    "pg-missing-values",
    "The Evening Nobody Texted In",
    "Recognize null as an unknown value, test for it with IS NULL and IS NOT NULL, and predict how filters treat rows whose compared value is unknown.",
    tags=["postgresql", "sql", "null"],
    knowledge_points=[
        kp(
            "pg-missing-values-core",
            "Handle unknown values with IS NULL",
            """
One June evening, Juniper's crew texted the revenue from the till but forgot the scoop count. The row still belongs in the books — with its scoops recorded as **null**: no value, the honest spelling of "unknown." You've already made one: a named-column INSERT that omits a column leaves that column's value null, and psql displays it as blank space.

Null spreads caution wherever it appears. An ordinary comparison against it — `scoops > 0`, even `scoops = 0` — yields neither true nor false but *unknown*, and WHERE returns only rows whose condition is actually true. So a null-scoops row falls out of `WHERE scoops > 0` and out of `WHERE scoops <= 0`: it sits in nobody's filter. A whole row can quietly vanish from every report that filters on the one column nobody wrote down.

Asking directly is the only honest test:

```sql
SELECT cart, sale_date FROM sales WHERE scoops IS NULL;
```

`IS NULL` finds the unknowns; `IS NOT NULL` keeps the known. And never write `scoops = NULL`: that's an ordinary comparison against an unknown, which is itself unknown — true for no row, a filter that silently matches nothing.
""",
            examples=[
                """
Recording the forgotten count. The crew reported everything but scoops, so the insert names only what's known:

```sql
INSERT INTO sales (cart, sale_date, flavor, revenue)
    VALUES ('Juniper', '2026-06-08', 'Vanilla', 31.50);
```

`SELECT * FROM sales;` now shows the June 8 row with an empty gap where scoops would print — psql's way of displaying the null underneath. The row is fully real; one of its facts isn't known.
""",
                """
The vanishing row. With that June 8 row present, `WHERE scoops > 0` — walked row by row — keeps every ordinary row and drops June 8: its comparison came out unknown, not true. Now the "opposite" filter, `WHERE scoops <= 0`: June 8 is dropped again, same reason. The two filters together cover every known count and still miss this row. It isn't gone; it's unfilterable by scoops until asked about directly.
""",
                """
Asking directly, and the trap beside it. `SELECT cart, sale_date FROM sales WHERE scoops IS NULL;` returns exactly the June 8 row — IS NULL is a genuine test of unknownness. The lookalike `WHERE scoops = NULL` returns nothing at all: equality against an unknown is unknown on every row — even on the row whose scoops actually is null.
""",
            ],
            key_prerequisites=["pg-filter-rows", "pg-insert-rows"],
            problems=[
                mc(
                    "pg-missing-values-seedlings",
                    """
Table plots(bed, sown, seedlings) holds: (A, 2026-04-01, 12), (B, 2026-04-02, null), (C, 2026-04-02, 0), (D, 2026-04-03, 7). Which beds does `SELECT bed FROM plots WHERE seedlings > 0;` return?
""",
                    [
                        ("A", "A, B, and D — null could be positive"),
                        ("B", "A, C, and D — zero counts as a count"),
                        ("C", "A and D"),
                        ("D", "All four beds"),
                    ],
                    "C",
                    "A (12) and D (7) compare true. C's 0 compares false. B's null compares unknown — and WHERE keeps only rows whose condition is true, so unknown is dropped just like false. Null is not zero, and zero is not null.",
                ),
                mc(
                    "pg-missing-values-equals-null",
                    """
Table plots(bed, sown, seedlings) holds: (A, 2026-04-01, 12), (B, 2026-04-02, null), (C, 2026-04-02, 0). A gardener runs `SELECT bed FROM plots WHERE seedlings = NULL;` hoping to find the bed with the missing count. What comes back, and what should they have written?
""",
                    [
                        ("A", "No rows; the working query is WHERE seedlings IS NULL"),
                        ("B", "Bed B; the query works as written"),
                        ("C", "Beds B and C; null and 0 both mean nothing was counted"),
                        ("D", "No rows; the working query is WHERE seedlings = 0"),
                    ],
                    "A",
                    "= NULL is an ordinary comparison against an unknown, which yields unknown for every row — including B's — so nothing is returned. The dedicated test IS NULL exists precisely for this. C conflates a recorded zero with an unrecorded value; D would find bed C, whose count is known to be zero.",
                ),
                wr(
                    "pg-missing-values-couriers",
                    """
Table couriers(rider, shift, deliveries, tips) holds: (Jo, 2026-02-03, 14, 32.50), (Ash, 2026-02-03, null, 18.00), (Jo, 2026-02-04, 11, null), (Ash, 2026-02-04, 9, 21.00). The dispatcher wants two lists: (1) rows where the deliveries count never got recorded, showing rider and shift; (2) rows safe for a tips report — tips known — showing rider, shift, and tips. Write both queries and give each one's output rows.
""",
                    "(1) SELECT rider, shift FROM couriers WHERE deliveries IS NULL; → Ash·2026-02-03 only. (2) SELECT rider, shift, tips FROM couriers WHERE tips IS NOT NULL; → Jo·02-03·32.50, Ash·02-03·18.00, Ash·02-04·21.00 — note Ash's Feb 3 row belongs in the tips report even though its deliveries are unknown; the two unknowns are independent. Both queries and both outputs must be right.",
                    "SELECT rider, shift FROM couriers WHERE deliveries IS NULL; → (Ash, 2026-02-03). SELECT rider, shift, tips FROM couriers WHERE tips IS NOT NULL; → (Jo, 2026-02-03, 32.50), (Ash, 2026-02-03, 18.00), (Ash, 2026-02-04, 21.00).",
                ),
                mc(
                    "pg-missing-values-partition",
                    """
In a gym's check-in table, the minutes column is null on one row. Which statement about that row is correct?
""",
                    [
                        ("A", "WHERE minutes > 30 excludes it, so WHERE minutes <= 30 must include it — the two filters split every row between them"),
                        ("B", "Both WHERE minutes > 30 and WHERE minutes <= 30 exclude it"),
                        ("C", "It appears in every filter's result, since an unknown could be anything"),
                        ("D", "Filters give up on tables containing nulls"),
                    ],
                    "B",
                    "Both comparisons against the unknown minutes come out unknown, and WHERE keeps only rows whose condition is true — so both filters drop the row. A pair of 'opposite' conditions does not split all rows between them once nulls exist; only IS NULL claims this row.",
                ),
                wr(
                    "pg-missing-values-blood-drive",
                    """
A blood-drive table donors(donor, screened, iron_level) holds: (Priya, 2026-09-01, 13.5), (Marc, 2026-09-01, null), (Sena, 2026-09-02, 11.0), (Tom, 2026-09-02, null). The coordinator's report uses WHERE iron_level >= 12.5 for eligible donors, and a colleague claims "everyone else appears under WHERE iron_level < 12.5." Name every donor missing from BOTH reports, explain in one sentence why they're invisible, and write the query that finds exactly those donors.
""",
                    "Marc and Tom are in neither report: comparisons against their unknown iron levels are neither true nor false, and WHERE returns only rows whose condition is true. The finding query is SELECT donor FROM donors WHERE iron_level IS NULL; (additional columns in the select list are fine). All three parts — the two names, the reason, the IS NULL query — are required.",
                    "Marc and Tom. Their iron_level is null, so both comparisons come out unknown rather than true, and neither report keeps them. SELECT donor FROM donors WHERE iron_level IS NULL;",
                    review=True,
                ),
                mc(
                    "pg-missing-values-lockers",
                    """
Table lockers(locker, renter) marks a free locker with a null renter. Rows: (1, Ang), (2, null), (3, Bea), (4, null), (5, null). Which query lists exactly the free lockers?
""",
                    [
                        ("A", "SELECT locker FROM lockers WHERE renter = null;"),
                        ("B", "SELECT locker FROM lockers WHERE renter = '';"),
                        ("C", "SELECT locker FROM lockers WHERE renter IS NOT NULL;"),
                        ("D", "SELECT locker FROM lockers WHERE renter IS NULL;"),
                    ],
                    "D",
                    "Free means the renter value is unknown/absent — the IS NULL test. A compares against unknown and matches nothing; B tests for an empty text value, which is a value, not an absence; C lists the occupied lockers.",
                    review=True,
                ),
            ],
        )
    ],
)

JOIN_TABLES = node(
    "pg-join-tables",
    "One Answer from Two Tables",
    "Combine rows from two tables by matching column values with JOIN ... ON, qualifying ambiguous names and abbreviating with aliases.",
    tags=["postgresql", "sql", "join"],
    knowledge_points=[
        kp(
            "pg-join-tables-core",
            "Pair rows across tables with JOIN ... ON",
            """
"How much did Riverton's carts take in?" Revenue lives in `sales`; a cart's home town lives in `carts`. That's by design — each fact stored once, in the table where it belongs — and the recombining tool is the join:

```sql
SELECT sales.sale_date, sales.revenue, carts.home_city
    FROM sales JOIN carts ON sales.cart = carts.name;
```

Read ON as the pairing rule: for each sales row, find the carts row(s) whose name matches that sale's cart value, and output the pair glued side by side — both tables' columns concatenated. The rule is the same kind of comparison expression WHERE taught you; in fact an older, still-valid spelling lists both tables and puts the pairing straight into WHERE (`FROM sales, carts WHERE cart = name`). The JOIN ... ON spelling says the same thing while announcing which condition is the pairing rule — easier on the next reader, including you.

With two tables in play, a bare column name could belong to either; qualify names (`sales.cart`, `carts.name`) to say which you mean. That's considered good style in any join — it keeps the query unambiguous even if the tables change later. Aliases shorten the habit:

```sql
SELECT s.sale_date, s.revenue, c.home_city
    FROM sales s JOIN carts c ON s.cart = c.name;
```

One consequence to notice now: a carts row that matches no sales row appears in this output exactly zero times. An inner join keeps matched pairs; unmatched rows are simply ignored. Next lesson, that silence becomes the star.
""",
            examples=[
                """
The pairing, row by row — the diagram draws these arrows. First week of June, sales holds three rows: Bumble·06-05·143.50, Bumble·06-06·98.00, Clementine·06-05·42.00. Joining `ON s.cart = c.name`: both Bumble sales find the carts row named Bumble (one carts row, used twice); the Clementine sale finds Clementine's row. Output — three glued rows:

```
 sale_date  |    cart    | revenue | name       | home_city
------------+------------+---------+------------+-----------
 2026-06-05 | Bumble     |  143.50 | Bumble     | Riverton
 2026-06-06 | Bumble     |   98.00 | Bumble     | Riverton
 2026-06-05 | Clementine |   42.00 | Clementine | Riverton
```

Juniper's carts row matched nothing this week, so it appears nowhere.
""",
                """
A wrong pairing rule, diagnosed. `ON s.cart = c.home_city` compares cart names against town names — 'Bumble' against 'Riverton', 'Fairview'... no sale's cart value equals any town, so zero pairs form and the result is empty. The join machinery worked perfectly; the rule paired the wrong columns. The pairing rule must compare the columns that actually carry the same values — here, s.cart against c.name.
""",
                """
Join plus filter. Fairview's June sales: pair first, then restrict —

```sql
SELECT s.sale_date, s.flavor, s.revenue
    FROM sales s JOIN carts c ON s.cart = c.name
    WHERE c.home_city = 'Fairview';
```

The ON clause pairs each sale with its cart; the WHERE then keeps only pairs whose cart is based in Fairview — Juniper's two June rows. Pairing rule in ON, row restriction in WHERE: two jobs, two clauses.
""",
            ],
            key_prerequisites=["pg-filter-rows"],
            problems=[
                mc(
                    "pg-join-tables-unmatched",
                    """
Tables: teams(tname, town) holds (Rooks, Milford), (Owls, Dover); games(home_team, played, points) holds (Rooks, 2026-05-01, 88), (Owls, 2026-05-01, 74), (Rooks, 2026-05-08, 91), (Herons, 2026-05-08, 80). How many rows does `SELECT * FROM games JOIN teams ON home_team = tname;` return — and why?
""",
                    [
                        ("A", "4 — every games row appears, Herons with blank team columns"),
                        ("B", "3 — the Herons row matches no teams row, and an inner join leaves unmatched rows out"),
                        ("C", "8 — each games row pairs with each teams row"),
                        ("D", "2 — one row per team"),
                    ],
                    "B",
                    "The pairing rule matches home_team values against tname values: the two Rooks games and one Owls game each find their team; the Herons game finds nothing and is ignored — that's inner-join behavior. Blanks for unmatched rows describe an outer join, and nothing multiplies unrelated rows together here.",
                ),
                mc(
                    "pg-join-tables-qualify",
                    """
Tables staff(name, branch) and branches(name, city) BOTH have a column called name. Using `FROM staff JOIN branches ON staff.branch = branches.name`, which select list shows each staff member's name beside their branch's city?
""",
                    [
                        ("A", "SELECT name, city ..."),
                        ("B", "SELECT branches.name, staff.city ..."),
                        ("C", "SELECT staff.name, branches.city ..."),
                        ("D", "SELECT staff.branch, branches.city ..."),
                    ],
                    "C",
                    "With name existing in both tables, it must be qualified to say which one is meant: the person's is staff.name, and the city belongs to branches. A leaves the duplicate name unqualified; B asks staff for a city it doesn't have and shows the branch's name, not the person's; D shows the branch label instead of the person.",
                ),
                wr(
                    "pg-join-tables-vet",
                    """
Tables: patients(pname, species, owner_phone) and appointments(patient, seen, reason, fee). Write a query listing each appointment's date, reason, and the species of the patient it belongs to — using table aliases and qualifying every column. Then state the pairing rule in plain English.
""",
                    "Query shape: SELECT a.seen, a.reason, p.species FROM appointments a JOIN patients p ON a.patient = p.pname; — aliases declared and used on every column, and the ON comparing a.patient with p.pname (either direction; either table may lead). English: each appointment row pairs with the patients row whose pname equals the appointment's patient value. Alias letters may differ.",
                    "SELECT a.seen, a.reason, p.species FROM appointments a JOIN patients p ON a.patient = p.pname; — for each appointment, find the patient row whose name (pname) matches the appointment's patient column, and read the species off that paired row.",
                ),
                mc(
                    "pg-join-tables-wrong-on",
                    """
Tables: mentors(mname, field) holds (Iris, ceramics), (Dev, print); sessions(mentor, held, studio) holds (Iris, 2026-03-02, north), (Dev, 2026-03-04, south). A coordinator writes `SELECT s.held, m.field FROM sessions s JOIN mentors m ON s.studio = m.mname;` and gets no rows. Which repair reflects how these tables actually relate?
""",
                    [
                        ("A", "ON s.studio = m.field — pair the two descriptive columns"),
                        ("B", "ON m.mname = m.field — compare within the mentors table"),
                        ("C", "WHERE s.studio = m.mname — pairing conditions belong in WHERE"),
                        ("D", "ON s.mentor = m.mname — sessions name their mentor, not their studio"),
                    ],
                    "D",
                    "The columns that share values are sessions.mentor and mentors.mname ('Iris', 'Dev'); pairing studio names against people ('north' = 'Iris'?) can never match. A pairs rooms with subjects; B compares a mentor's own two columns; C relocates the same broken comparison without fixing it.",
                ),
                wr(
                    "pg-join-tables-hives",
                    """
Tables: hives(hive_id, meadow) holds (H1, Clover Field), (H2, Birch Hollow), (H3, Aspen Rise); harvests(hive, pulled, honey_kg) holds (H1, 2026-08-01, 12.5), (H3, 2026-08-01, 9.0), (H1, 2026-08-15, 8.0). Write a query listing each harvest's date and kilos with the meadow it came from, give the full output, and then name the hive that appears nowhere in your output — and why.
""",
                    "Query: SELECT h.pulled, h.honey_kg, v.meadow FROM harvests h JOIN hives v ON h.hive = v.hive_id; (any aliases). Output, three rows: 2026-08-01·12.5·Clover Field, 2026-08-01·9.0·Aspen Rise, 2026-08-15·8.0·Clover Field — H1's hives row is used twice. Missing: H2 (Birch Hollow) — no harvests row carries H2, and an inner join outputs only matched pairs.",
                    "SELECT h.pulled, h.honey_kg, v.meadow FROM harvests h JOIN hives v ON h.hive = v.hive_id; → (2026-08-01, 12.5, Clover Field), (2026-08-01, 9.0, Aspen Rise), (2026-08-15, 8.0, Clover Field). H2 never appears: nothing was harvested from it, so it matches no row, and inner joins skip unmatched rows.",
                    review=True,
                ),
                mc(
                    "pg-join-tables-albums",
                    """
Tables: albums(title, artist_id) and artists(artist_id, aname) — note both tables have an artist_id column. Which query lists each album title with its artist's name?
""",
                    [
                        ("A", "SELECT al.title, ar.aname FROM albums al JOIN artists ar ON al.artist_id = ar.artist_id;"),
                        ("B", "SELECT al.title, ar.aname FROM albums al JOIN artists ar ON al.title = ar.aname;"),
                        ("C", "SELECT title, aname FROM albums JOIN artists ON artist_id = artist_id;"),
                        ("D", "SELECT al.title, ar.artist_id FROM albums al JOIN artists ar ON al.artist_id = ar.artist_id;"),
                    ],
                    "A",
                    "The shared values live in the two artist_id columns, which must be qualified since the name exists in both tables — exactly what A does before selecting the title and the artist's name. B pairs titles with people's names; C leaves the duplicated artist_id unqualified on both sides; D joins correctly but shows the id instead of the name.",
                    review=True,
                ),
            ],
        )
    ],
)

OUTER_JOINS = node(
    "pg-outer-joins",
    "The Cart That Sold Nothing",
    "Use a left outer join to keep unmatched rows, read the null-filled columns honestly, and turn absence itself into a queryable fact.",
    tags=["postgresql", "sql", "outer-join"],
    knowledge_points=[
        kp(
            "pg-outer-joins-core",
            "Preserve unmatched rows with LEFT OUTER JOIN",
            """
In the first week of June, Clementine sold nothing at all. Join carts to that week's sales and Clementine simply isn't there — the inner join keeps matched pairs, and "sold nothing" means no pair exists. Yet "which cart sold nothing?" is exactly what a manager wants to know. The rows you need are the ones the inner join ignores.

An outer join keeps them:

```sql
SELECT c.name, s.sale_date, s.revenue
    FROM carts c LEFT OUTER JOIN sales s ON c.name = s.cart;
```

LEFT means: every row of the left-hand table (`carts`) appears in the output at least once. Carts with matching sales come out paired, exactly as before. A cart with no match comes out once anyway — its sales-side columns filled with null, the database's honest "no such sale is known." You already know how to read those nulls (unknown, not zero) and how to test for them: add `WHERE s.cart IS NULL` and the output is precisely the carts with no sales. Absence, made queryable.

Which side survives is purely positional — the table written left of the join operator keeps all its rows; the right-hand table contributes only its matches. Swap the two table names and the other side is preserved. (Right and full outer joins also exist — same idea, other side or both sides preserved — but LEFT is the only one this course needs.)
""",
            examples=[
                """
Week one, all three carts accounted for — the diagram contrasts this with the inner join. sales that week: Bumble·06-05·143.50, Bumble·06-06·98.00, Juniper·06-07·52.50 (nothing from Clementine).

```sql
SELECT c.name, s.sale_date, s.revenue
    FROM carts c LEFT OUTER JOIN sales s ON c.name = s.cart;
```

```
    name    | sale_date  | revenue
------------+------------+---------
 Bumble     | 2026-06-05 |  143.50
 Bumble     | 2026-06-06 |   98.00
 Clementine |            |
 Juniper    | 2026-06-07 |   52.50
```

Matched carts pair as usual; Clementine — unmatched — appears once with null sale_date and revenue. Those blanks read "no sale known," not "sold zero."
""",
                """
Which side gets preserved. `sales s LEFT OUTER JOIN carts c` answers a different question than `carts c LEFT OUTER JOIN sales s`. Suppose a sale was texted in under the misspelled cart 'Bumbel': with sales on the left, that orphan sale survives, its carts-side columns null — every recorded sale accounted for, including ones pointing at no known cart. With carts on the left, it's idle carts that survive instead. Put the table whose rows must ALL appear on the left.
""",
                """
The absence query. Sold-nothing carts, directly:

```sql
SELECT c.name
    FROM carts c LEFT OUTER JOIN sales s ON c.name = s.cart
    WHERE s.cart IS NULL;
```

A matched output row carries the sale's cart value (it equaled c.name — that's what matching meant), so s.cart can only be null on the preserved, unmatched rows. Over week one, this returns exactly Clementine.
""",
            ],
            key_prerequisites=["pg-join-tables", "pg-missing-values"],
            problems=[
                mc(
                    "pg-outer-joins-guides",
                    """
Tables: guides(gname) holds (Ana), (Bo), (Cyrus); tours(guide, tour_date) holds (Ana, 2026-07-01), (Ana, 2026-07-02), (Cyrus, 2026-07-01). How many rows does `SELECT g.gname, t.tour_date FROM guides g LEFT OUTER JOIN tours t ON g.gname = t.guide;` return, and what does Bo's row look like?
""",
                    [
                        ("A", "3 rows; Bo is absent"),
                        ("B", "4 rows; Bo appears once with tour_date 0"),
                        ("C", "6 rows; every guide pairs with every tour"),
                        ("D", "4 rows; Bo appears once with a null tour_date"),
                    ],
                    "D",
                    "Ana matches twice, Cyrus once, and Bo — matched by nothing — is still output once because the left table's rows all appear: 4 rows. His tour_date is null (no tour known), not zero; a date of 0 isn't even a date. A describes the inner join; C describes no join rule at all.",
                ),
                mc(
                    "pg-outer-joins-loans",
                    """
Tables: books(title, shelf) holds (Ledger, S1), (Atlas, S2); loans(book, borrower) holds (Atlas, Kim), (Ghost, Raj) — and 'Ghost' matches no books row. Which query's output keeps Raj's loan, and with what in its shelf column?
""",
                    [
                        ("A", "SELECT l.borrower, b.shelf FROM loans l LEFT OUTER JOIN books b ON l.book = b.title; — shelf is null on Raj's row"),
                        ("B", "SELECT l.borrower, b.shelf FROM books b LEFT OUTER JOIN loans l ON l.book = b.title; — shelf shows S2"),
                        ("C", "An inner join of the two tables — Raj appears with a blank shelf"),
                        ("D", "No query can output a loan whose book is missing from books"),
                    ],
                    "A",
                    "Raj's loan survives only when loans is the preserved (left) table; its unmatched books-side columns come out null. With books on the left (B), the Ghost loan matches nothing and is dropped. Inner joins never blank-fill (C), and D is exactly what outer joins exist to do.",
                ),
                wr(
                    "pg-outer-joins-volunteers",
                    """
Tables: volunteers(vname) holds (Petra), (Quinn), (Rosa), (Sam); signups(volunteer, shift_date) holds (Petra, 2026-11-05), (Rosa, 2026-11-05), (Rosa, 2026-11-06). The organizer needs the volunteers with no signup at all. Write the query — left outer join plus a null test on the pairing column — and give its output.
""",
                    "Query: SELECT v.vname FROM volunteers v LEFT OUTER JOIN signups s ON v.vname = s.volunteer WHERE s.volunteer IS NULL; — volunteers must be the left/preserved table, and the null test must be on a signups-side column (the pairing column s.volunteer is the reliable choice). Output: Quinn and Sam. Testing s.shift_date IS NULL also earns credit here since no stored shift_date is null, but the pairing column deserves preference; the join direction and IS NULL (not = null) are non-negotiable.",
                    "SELECT v.vname FROM volunteers v LEFT OUTER JOIN signups s ON v.vname = s.volunteer WHERE s.volunteer IS NULL; → Quinn, Sam. Petra and Rosa pair with signups, so their s.volunteer values are real names; only preserved no-match rows carry the null.",
                ),
                mc(
                    "pg-outer-joins-feeding",
                    """
A rescue's left outer join of kennels against feedings produced this output row: `K4 · (blank fed_at) · (blank grams)`. The kitchen lead reads it as "K4 was fed zero grams." What is the correct reading?
""",
                    [
                        ("A", "K4 was fed exactly 0 grams at a time nobody wrote down"),
                        ("B", "No feeding row matched K4 — the blanks are nulls: no feeding is known, which is not a zero"),
                        ("C", "K4's row failed the join and should be discarded from the report"),
                        ("D", "The blanks mean K4's feeding record was deleted after the join ran"),
                    ],
                    "B",
                    "An outer join fills the unmatched side's columns with null — absence of a fact, not a measured zero. Reading blanks as zeros invents a feeding that never happened; and far from 'failing,' the preserved row is often the report's whole point (which kennels were missed?).",
                ),
                wr(
                    "pg-outer-joins-routes",
                    """
Tables: routes(rname) holds (Coast), (Summit), (Meadow); departures(route, left_at) holds (Coast, 2026-05-09), (Meadow, 2026-05-09). (1) Give the full output of `SELECT r.rname, d.left_at FROM routes r LEFT OUTER JOIN departures d ON r.rname = d.route;` (2) Explain which row disappears if LEFT OUTER JOIN is changed to plain JOIN, and why.
""",
                    "(1) Three rows: Coast·2026-05-09, Meadow·2026-05-09, Summit·null — Summit preserved with a null left_at. (2) Summit's row disappears under an inner join: it matches no departures row, and inner joins output matched pairs only. Both the three-row output (nulls noted) and the inner-join explanation are required.",
                    "(1) Coast·2026-05-09, Meadow·2026-05-09, Summit·(null). (2) Summit vanishes — plain JOIN keeps only matched pairs, and no departure names Summit; only the outer join preserved it.",
                    review=True,
                ),
                mc(
                    "pg-outer-joins-flushot",
                    """
A clinic must mail every registered patient who has NOT booked a flu shot, using patients(pid, mail_addr) and flu_bookings(patient_id, slot). Which approach finds them?
""",
                    [
                        ("A", "patients JOIN flu_bookings ON pid = patient_id — the unbooked stay visible with blanks"),
                        ("B", "flu_bookings LEFT OUTER JOIN patients ON patient_id = pid, keeping every booking"),
                        ("C", "patients LEFT OUTER JOIN flu_bookings ON pid = patient_id, keeping rows WHERE patient_id IS NULL"),
                        ("D", "SELECT DISTINCT patient_id FROM flu_bookings;"),
                    ],
                    "C",
                    "Every patient must appear — patients goes on the preserved left — and the unbooked are the rows whose bookings-side pairing column is null. A's inner join drops exactly the people wanted; B preserves bookings, answering a different question; D lists people who DID book.",
                    review=True,
                ),
            ],
        )
    ],
)

NODES_C = [MISSING_VALUES, JOIN_TABLES, OUTER_JOINS]
