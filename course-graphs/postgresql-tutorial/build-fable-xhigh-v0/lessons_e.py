"""Nodes: update-rows, delete-rows, safe-changes, month-end-report."""

from common import kp, mc, node, wr

UPDATE_ROWS = node(
    "pg-update-rows",
    "Fix Exactly the Rows You Mean",
    "Change chosen column values in precisely the intended rows with UPDATE ... SET ... WHERE, auditioning the WHERE under a SELECT first.",
    tags=["postgresql", "sql", "update"],
    knowledge_points=[
        kp(
            "pg-update-rows-core",
            "Target row changes with UPDATE ... SET ... WHERE",
            """
The typo, at last. Bumble's June 6 sale went into the books as revenue 980.00 — ten times the till's actual 98.00. (The per-scoop check from the reading lesson is how it surfaced: 980.00 over 28 scoops is 35.00, not 3.50.) UPDATE changes values inside existing rows:

```sql
UPDATE sales
    SET revenue = 98.00
    WHERE cart = 'Bumble' AND sale_date = '2026-06-06';
```

SET names each column to change and its new value — several changes ride in one statement, comma-separated — and the value can be an expression computed from the row itself: `SET revenue = scoops * 3.50` recomputes each targeted row from its own count.

The WHERE is your row-targeting skill with real stakes now: UPDATE changes every row that satisfies the condition. And the WHERE is optional — with it absent, nothing restricts the change, and every row in the table gets it. One misaimed or missing WHERE can rewrite a whole column in a blink.

So borrow the professionals' habit: audition the WHERE under a SELECT first. If `SELECT * FROM sales WHERE cart = 'Bumble' AND sale_date = '2026-06-06';` returns exactly the row you mean — one row, the right one — promote the same WHERE into the UPDATE. Afterward, look at the new state of the data with that same SELECT.
""",
            examples=[
                """
The fix, full ritual. Audition: `SELECT * FROM sales WHERE cart = 'Bumble' AND sale_date = '2026-06-06';` → exactly one row, the 980.00 impostor. Promote: `UPDATE sales SET revenue = 98.00 WHERE cart = 'Bumble' AND sale_date = '2026-06-06';`. Verify: the same SELECT now shows 98.00, and 98.00 / 28 = 3.50 — the per-scoop check passes again. Three steps, no surprises.
""",
                """
An expression on the right-hand side. The June 7 till shorted every sale by 2.00, says the audit. One statement compensates all of that day's rows from their own values:

```sql
UPDATE sales SET revenue = revenue + 2.00 WHERE sale_date = '2026-06-07';
```

Juniper's 52.50 becomes 54.50; every other date's rows are untouched. SET can compute, not just paste.
""",
                """
The deliberate table-wide change — and its evil twin. A price rise applies to everything: `UPDATE menu SET price = price * 1.10;` with no WHERE changes every row, on purpose. The identical shape by accident — meaning one row and typing no WHERE — rewrites the whole column the same way, and nothing asks "are you sure?" first. The statement is obeying its definition both times; only the audition SELECT habit tells the two stories apart before they happen.
""",
            ],
            key_prerequisites=["pg-filter-rows", "pg-insert-rows"],
            problems=[
                mc(
                    "pg-update-rows-meter",
                    """
Table meters(meter_id, read_on, kwh). Meter M-201's 2026-05-14 reading was keyed as 8130.0; the clipboard says 813.0. Which statement fixes exactly that reading?
""",
                    [
                        ("A", "UPDATE meters SET kwh = 813.0 WHERE meter_id = 'M-201';"),
                        ("B", "UPDATE meters SET kwh = 813.0;"),
                        ("C", "UPDATE meters WHERE meter_id = 'M-201' AND read_on = '2026-05-14' SET kwh = 813.0;"),
                        ("D", "UPDATE meters SET kwh = 813.0 WHERE meter_id = 'M-201' AND read_on = '2026-05-14';"),
                    ],
                    "D",
                    "The target is one meter's one dated reading, so the WHERE needs both conditions. A rewrites M-201's entire history to 813.0; B rewrites every meter in the table; C puts the clauses in an order UPDATE doesn't have — SET comes before WHERE.",
                ),
                mc(
                    "pg-update-rows-fares",
                    """
Table fares(route, rider_type, price) holds: (10, adult, 2.50), (10, senior, 1.25), (22, adult, 2.50), (22, senior, 1.25). After `UPDATE fares SET price = 2.75 WHERE rider_type = 'adult';` what does the table hold?
""",
                    [
                        ("A", "(10, adult, 2.75), (10, senior, 1.25), (22, adult, 2.75), (22, senior, 1.25)"),
                        ("B", "(10, adult, 2.75) changed only — UPDATE stops at the first match"),
                        ("C", "All four rows at 2.75"),
                        ("D", "The original four rows plus a new (adult, 2.75) row appended"),
                    ],
                    "A",
                    "UPDATE changes every row satisfying the condition — both adult rows here — and leaves the rest alone. It never stops at one match, never touches non-matching rows, and never inserts; it modifies rows that already exist.",
                ),
                wr(
                    "pg-update-rows-roster",
                    """
Table roster(player, team, jersey). Two changes are needed: the Herons' player Ade now wears jersey 17, and the entire Kites team is renamed 'Kestrels' (9 players). Write both UPDATEs, and precede each with the audition SELECT you'd run first, stating how many rows each SELECT should return before you proceed.
""",
                    "Change 1: SELECT * FROM roster WHERE player = 'Ade'; (expect exactly 1 row — adding AND team = 'Herons' is good practice) then UPDATE roster SET jersey = 17 WHERE player = 'Ade'; Change 2: SELECT * FROM roster WHERE team = 'Kites'; expecting 9 rows, then UPDATE roster SET team = 'Kestrels' WHERE team = 'Kites'; — the audition counts (1 and 9) must be stated and the UPDATEs must reuse the auditioned WHEREs.",
                    "SELECT * FROM roster WHERE player = 'Ade' AND team = 'Herons'; — expect 1 row. UPDATE roster SET jersey = 17 WHERE player = 'Ade' AND team = 'Herons'; Then SELECT * FROM roster WHERE team = 'Kites'; — expect 9 rows. UPDATE roster SET team = 'Kestrels' WHERE team = 'Kites';",
                ),
                mc(
                    "pg-update-rows-recount",
                    """
Table stock_bins(bin, widgets). A recount shows EVERY bin holds exactly 3 more widgets than recorded. Which single statement corrects the whole table?
""",
                    [
                        ("A", "UPDATE stock_bins SET widgets = widgets + 3;"),
                        ("B", "UPDATE stock_bins SET widgets = 3;"),
                        ("C", "UPDATE stock_bins SET widgets + 3;"),
                        ("D", "INSERT INTO stock_bins VALUES (widgets + 3);"),
                    ],
                    "A",
                    "A deliberately WHERE-less UPDATE is exactly right when every row must change, and the expression widgets + 3 computes each bin's correction from its own value. B sets every count to the constant 3; C has no assignment for SET to perform; D tries to add a new row rather than fix existing ones.",
                ),
                wr(
                    "pg-update-rows-badges",
                    """
Table badges(employee, level, expires). Security bulletin: every badge whose level is 'contractor' must have its expiry moved to 2026-12-31, and the employee Wren Ho's badge level must change to 'staff'. Write both statements. Then say which of the two would do broader damage if its WHERE were accidentally dropped, and what the table would look like after that accident.
""",
                    "UPDATE badges SET expires = '2026-12-31' WHERE level = 'contractor'; and UPDATE badges SET level = 'staff' WHERE employee = 'Wren Ho'; — quoting on the date and text values. For the accident: either choice earns credit if the consequence is right — dropping WHERE from the first re-dates EVERY badge to 2026-12-31; dropping it from the second makes EVERY employee 'staff' (arguably broader, wiping the level distinctions). The response must describe the all-rows consequence concretely.",
                    "UPDATE badges SET expires = '2026-12-31' WHERE level = 'contractor'; UPDATE badges SET level = 'staff' WHERE employee = 'Wren Ho'; — the second is the scarier accident: without its WHERE, every row's level becomes 'staff', erasing who was a contractor at all; the first accident would at least only rewrite dates.",
                    review=True,
                ),
                mc(
                    "pg-update-rows-ledger",
                    """
In ledger(entry_id, memo, cents), entry 4417's cents were keyed in negative: its current value is -250. Which statement leaves entry 4417 at 250 and every other row untouched?
""",
                    [
                        ("A", "UPDATE ledger SET cents = 250 WHERE cents = -250;"),
                        ("B", "UPDATE ledger SET cents = 250 WHERE entry_id = 4417;"),
                        ("C", "UPDATE ledger SET cents = -cents;"),
                        ("D", "UPDATE ledger SET entry_id = 250 WHERE cents = 4417;"),
                    ],
                    "B",
                    "Target the row by its identity, entry_id 4417 — a WHERE on the broken value (A) also rewrites any OTHER legitimate -250 rows; C flips the sign of every row in the table; D changes the wrong column using the wrong condition. Identity in the WHERE, correction in the SET.",
                    review=True,
                ),
            ],
        )
    ],
)

DELETE_ROWS = node(
    "pg-delete-rows",
    "Rows That Shouldn't Exist",
    "Remove exactly the intended rows with DELETE FROM ... WHERE, distinguishing targeted deletion, emptying a table, and dropping it.",
    tags=["postgresql", "sql", "delete"],
    knowledge_points=[
        kp(
            "pg-delete-rows-core",
            "Remove targeted rows with DELETE",
            """
The health inspector voided June 7th; those rows must leave the books entirely. DELETE removes whole rows — there's no column list, because rows go whole or not at all. Its WHERE decides which:

```sql
DELETE FROM sales WHERE sale_date = '2026-06-07';
```

Every row satisfying the condition is removed. And here the stakes reach their sharpest: without a qualification, DELETE removes ALL rows from the table, leaving it empty — and the system will not request confirmation before doing it.

Keep three lookalikes distinct. `DELETE FROM sales WHERE ...` removes the offending rows. Bare `DELETE FROM sales;` empties the table — though the table itself remains, ready for new rows. `DROP TABLE sales;` removes the table altogether, definition and all. Emptying is not dropping, and neither one is a fix.

The audition habit transfers verbatim from UPDATE: run the WHERE under a SELECT first, count what comes back, and only then let DELETE have it.
""",
            examples=[
                """
The voided day, full ritual. Audition: `SELECT * FROM sales WHERE sale_date = '2026-06-07';` → one row, Juniper's 52.50 Mango day — the expected blast radius. Execute: `DELETE FROM sales WHERE sale_date = '2026-06-07';`. Verify: `SELECT * FROM sales;` shows five rows remaining, June 7 gone from the books.
""",
                """
Three endings for a scratch table. Start with practice_rows holding 4 rows. `DELETE FROM practice_rows WHERE id = 2;` → 3 rows remain. Bare `DELETE FROM practice_rows;` → 0 rows remain, but the table still answers queries (with an empty result) and accepts new inserts. `DROP TABLE practice_rows;` → no table left to query at all. Removal of rows, of all rows, of the table itself: three different commands, three different aftermaths.
""",
                """
Precision has limits worth knowing. The books show TWO identical Clementine rows for June 5 — the crew double-texted. `DELETE FROM sales WHERE cart = 'Clementine' AND sale_date = '2026-06-05';` removes BOTH: DELETE takes every row satisfying the condition, and these two satisfy it identically. With no column telling them apart, the honest repair is delete both, re-insert one. (Real ledgers add an id column for exactly this reason — a lesson the creamery just learned the hard way.)
""",
            ],
            key_prerequisites=["pg-filter-rows"],
            problems=[
                mc(
                    "pg-delete-rows-gala",
                    """
Table rsvps(guest, event, replied). The 'Solstice Gala' is cancelled; its RSVPs must go, all others must stay. Which statement?
""",
                    [
                        ("A", "DELETE FROM rsvps;"),
                        ("B", "DROP TABLE rsvps;"),
                        ("C", "DELETE FROM rsvps WHERE event = 'Solstice Gala';"),
                        ("D", "DELETE event = 'Solstice Gala' FROM rsvps;"),
                    ],
                    "C",
                    "A targeted DELETE is FROM the table with the condition in WHERE. A empties the whole table — every event's RSVPs; B removes the table itself; D writes the condition where the syntax has no slot for it.",
                ),
                mc(
                    "pg-delete-rows-nests",
                    """
Table nests(tree, species) holds: (oak, wren), (elm, robin), (oak, robin), (fir, wren), (oak, jay). After `DELETE FROM nests WHERE tree = 'oak';` what remains?
""",
                    [
                        ("A", "(elm, robin) and (fir, wren)"),
                        ("B", "Four rows — only the first oak row is removed"),
                        ("C", "Nothing — DELETE clears the table"),
                        ("D", "(elm, robin), (oak, robin), (fir, wren) — the robins are protected by the elm row"),
                    ],
                    "A",
                    "Every row satisfying tree = 'oak' goes — all three oak rows, whatever their species — and the two non-oak rows stay. DELETE never stops after one match, and rows are judged one at a time, each on its own values.",
                ),
                wr(
                    "pg-delete-rows-trials",
                    """
Table trial_accounts(email, opened, plan). Policy: delete every trial account opened before 2026-01-01, on any plan — but first prove the blast radius. Write the audition SELECT, say what you'd check in its output, then write the DELETE. Finally, a teammate suggests just running `DELETE FROM trial_accounts;` and re-adding current customers by hand — say in one sentence what that command would actually do.
""",
                    "Audition: SELECT * FROM trial_accounts WHERE opened < '2026-01-01'; — check that only pre-2026 rows appear and the count is plausible. Then DELETE FROM trial_accounts WHERE opened < '2026-01-01'; with the identical WHERE. The teammate's bare DELETE removes every row in the table immediately, with no confirmation requested — current customers included.",
                    "SELECT * FROM trial_accounts WHERE opened < '2026-01-01'; — verify every listed row predates 2026 and the count looks right. DELETE FROM trial_accounts WHERE opened < '2026-01-01'; The teammate's version empties the entire table on the spot, no confirmation asked — that's what an unqualified DELETE does.",
                ),
                mc(
                    "pg-delete-rows-scratch",
                    """
A scratch table drafts should end up EXISTING but EMPTY, ready to receive new rows. Which command achieves exactly that?
""",
                    [
                        ("A", "DROP TABLE drafts;"),
                        ("B", "DELETE FROM drafts;"),
                        ("C", "DELETE * FROM drafts;"),
                        ("D", "UPDATE drafts SET title = ''; — blanking the column clears the rows"),
                    ],
                    "B",
                    "An unqualified DELETE removes all rows and leaves the table standing — exactly 'existing but empty.' DROP removes the table itself; DELETE takes no column list, so the * doesn't belong; and an UPDATE rewrites values inside rows that all continue to exist.",
                ),
                wr(
                    "pg-delete-rows-wind",
                    """
Table race_times(runner, race, seconds) holds: (Ivo, 2026-06-06, 61.2), (Mara, 2026-06-06, 59.9), (Ivo, 2026-06-13, 60.4), (Mara, 2026-06-13, 58.7), (Pia, 2026-06-13, 62.0). The 2026-06-06 heat was wind-aided and must be stricken from the books. (1) Write the audition SELECT and list the rows it should show. (2) Write the DELETE. (3) State the table's exact contents afterward.
""",
                    "(1) SELECT * FROM race_times WHERE race = '2026-06-06'; → Ivo·61.2 and Mara·59.9. (2) DELETE FROM race_times WHERE race = '2026-06-06'; (3) Remaining: (Ivo, 2026-06-13, 60.4), (Mara, 2026-06-13, 58.7), (Pia, 2026-06-13, 62.0). The DELETE must reuse the auditioned WHERE; all three parts must be consistent.",
                    "SELECT * FROM race_times WHERE race = '2026-06-06'; → the Ivo 61.2 and Mara 59.9 rows. DELETE FROM race_times WHERE race = '2026-06-06'; Afterward: Ivo 60.4, Mara 58.7, Pia 62.0 — the three June 13 rows only.",
                    review=True,
                ),
                mc(
                    "pg-delete-rows-friday",
                    """
Late on a Friday, Jonah means to clear one test row from projections but actually runs: `DELETE FROM projections;` Which statement is true afterward?
""",
                    [
                        ("A", "projections is gone entirely, as if dropped"),
                        ("B", "Only the first row was removed — DELETE handles one row per statement"),
                        ("C", "Nothing happened — an unqualified DELETE is refused as unsafe"),
                        ("D", "projections still exists but holds zero rows — and no confirmation was requested first"),
                    ],
                    "D",
                    "An unqualified DELETE removes all rows, leaves the (now empty) table in place, and the system does not ask for confirmation — that's precisely why the audition-SELECT habit exists. It is not refused, not limited to one row, and not the same as DROP.",
                    review=True,
                ),
            ],
        )
    ],
)

SAFE_CHANGES = node(
    "pg-safe-changes",
    "Seatbelts for Risky Changes",
    "Wrap risky changes in BEGIN ... COMMIT/ROLLBACK, verifying inside the window and predicting what is provisional, permanent, and visible.",
    tags=["postgresql", "sql", "transactions"],
    knowledge_points=[
        kp(
            "pg-safe-changes-core",
            "Guard changes with transactions",
            """
You now own statements that can rewrite or erase a table in one line. Here's how professionals run them calmly: make the change provisional, inspect the result, and only then make it permanent — or throw it away.

```sql
BEGIN;
UPDATE sales SET revenue = 98.00
    WHERE cart = 'Bumble' AND sale_date = '2026-06-06';
SELECT cart, sale_date, revenue FROM sales WHERE cart = 'Bumble';
COMMIT;   -- or, on a bad surprise: ROLLBACK;
```

BEGIN opens a **transaction**; COMMIT ends it, keeping everything since BEGIN; ROLLBACK ends it, canceling everything since BEGIN. In between, your own session sees its changes — that middle SELECT shows the corrected 98.00 — which is what makes verify-before-commit possible. Other sessions see none of it until COMMIT, when all of it becomes visible at once, as a unit.

A transaction bundles steps into a single all-or-nothing operation — *atomic*, in the jargon. A two-statement repair either fully happens or fully doesn't: if a failure strikes partway through, none of the steps affect the database at all. And once committed and acknowledged, the work is permanently recorded — a crash moments later won't lose it. Which cuts both ways: there is no un-COMMIT. ROLLBACK cancels an open transaction, never a finished one.

The fine print that explains the last two lessons' danger: PostgreSQL treats every statement as being executed within a transaction. Type an UPDATE with no BEGIN and it gets an implicit BEGIN and (if it succeeds) COMMIT wrapped around it. You always had transactions — now you choose their size.
""",
            examples=[
                """
The guarded fix, end to end. `BEGIN;` — then the UPDATE targeting Bumble's June 6 row — then the verification SELECT, which shows 98.00 exactly as hoped — then `COMMIT;`. Now, and only now, the correction is permanent and visible to every other session at once. Had verification shown anything odd, ROLLBACK stood ready.
""",
                """
The save — the diagram's rollback arrow in action. Intending to void one day's Mango sales, you type: `BEGIN; DELETE FROM sales WHERE flavor = 'Mango';` — then the verification SELECT lists what remains... and TWO rows are missing where one was expected: the WHERE forgot the date, and June 6's legitimate Mango sale went too. `ROLLBACK;` — both rows are back, as if nothing happened, because provisionally nothing did. Fix the WHERE (add AND sale_date = '2026-06-07'), open a fresh transaction, redo, verify one row gone, COMMIT.
""",
                """
Why yesterday's mistakes stayed made. Yesterday's WHERE-less UPDATE ran bare — no BEGIN — so it executed inside an implicit transaction, committed the instant it succeeded. Typing ROLLBACK afterward did nothing: no transaction was open, and the finished one is permanently recorded. Contrast that with any change made after an explicit BEGIN: provisional, inspectable, cancelable — until COMMIT ends the window.
""",
            ],
            key_prerequisites=["pg-update-rows", "pg-delete-rows"],
            problems=[
                mc(
                    "pg-safe-changes-ritual",
                    """
A wrong price in menu(dish, price) needs a guarded repair. Which sequence is the professional ritual?
""",
                    [
                        ("A", "UPDATE with WHERE; then BEGIN; then a verifying SELECT; then COMMIT;"),
                        ("B", "BEGIN; then UPDATE with WHERE; then a verifying SELECT; then COMMIT if right — ROLLBACK if not"),
                        ("C", "BEGIN; then COMMIT; then UPDATE with WHERE; then ROLLBACK on any regret"),
                        ("D", "A verifying SELECT; then ROLLBACK; then UPDATE with WHERE"),
                    ],
                    "B",
                    "The window must open before the change: BEGIN, the UPDATE, the inspection, then the verdict — COMMIT or ROLLBACK. A changes first (that bare UPDATE self-commits) and opens the window too late; C closes the window before the change, leaving the UPDATE bare; D rolls back with no transaction open, which cancels nothing.",
                ),
                mc(
                    "pg-safe-changes-visibility",
                    """
In session one, Ida runs `BEGIN;` and an UPDATE changing row R — no COMMIT yet. What does each party see when reading row R?
""",
                    [
                        ("A", "Ida sees the original too — changes appear to anyone only after COMMIT"),
                        ("B", "Both see the change immediately — a database has one current truth"),
                        ("C", "Ida sees her change; a colleague in another session still sees the original, until her COMMIT makes it visible to all at once"),
                        ("D", "The colleague sees the change but Ida doesn't — updates apply outward first"),
                    ],
                    "C",
                    "An open transaction's updates are visible inside it — that's what makes verify-before-commit work — and invisible to other sessions until COMMIT, when they land for everyone as a unit. If Ida couldn't see her own provisional change (A), inspecting it before committing would be impossible.",
                ),
                wr(
                    "pg-safe-changes-kits",
                    """
Write the guarded version of this risky operation on kits(kit_id, shelf, box_count): "move every kit on shelf B3 to shelf C1." Include the verification you'd run inside the window, what you'd look for in its output, and both possible endings with the command for each.
""",
                    "Shape: BEGIN; UPDATE kits SET shelf = 'C1' WHERE shelf = 'B3'; then a verifying SELECT (e.g. SELECT * FROM kits WHERE shelf = 'B3'; expecting zero rows, or listing shelf C1 to eyeball the movers); then COMMIT; if exactly the intended kits moved, or ROLLBACK; — canceling everything since BEGIN — if anything unexpected shows. All four elements (BEGIN, guarded UPDATE, inspection with stated expectation, both endings) are required.",
                    "BEGIN; UPDATE kits SET shelf = 'C1' WHERE shelf = 'B3'; SELECT * FROM kits WHERE shelf = 'B3'; — I expect no rows left on B3; spot-check C1 too. If it looks right: COMMIT; — if anything unexpected moved: ROLLBACK; and nothing since BEGIN survives.",
                ),
                mc(
                    "pg-safe-changes-power",
                    """
A club-fee transfer needs two UPDATEs: subtract 20.00 from Ana's balance, add 20.00 to the club fund. The treasurer wraps both in BEGIN ... COMMIT. After the first UPDATE but before the second, the server loses power. After restart, what does the database show?
""",
                    [
                        ("A", "Ana down 20.00, fund unchanged — statements take effect as they execute"),
                        ("B", "Both changes present — BEGIN guarantees completion"),
                        ("C", "Both changes present but flagged provisional, awaiting review"),
                        ("D", "Ana's balance and the fund both untouched — the interrupted transaction leaves no trace"),
                    ],
                    "D",
                    "A transaction is all-or-nothing: a failure that prevents completion means none of its steps affect the database at all. That's the point of bundling the two updates — no half-transferred money. Nothing in SQL 'flags' half-done work for later; it simply never happened.",
                ),
                wr(
                    "pg-safe-changes-fridays",
                    """
Explain the difference in outcome between two Friday sessions on parts(part, qty):
Session X runs exactly: `DELETE FROM parts WHERE part = 'gasket';` — typed bare, no BEGIN.
Session Y runs: `BEGIN;` then `DELETE FROM parts;` (the WHERE forgotten!), then lists the table, gasps at the emptiness, and types `ROLLBACK;`.
State what the parts table holds after each session, and the principle behind each outcome.
""",
                    "X: the gasket rows are permanently gone — a bare statement runs in an implicit transaction that commits the moment it succeeds, so no ROLLBACK could follow. Y: the table is fully intact — the deletion was provisional inside the open transaction, the emptiness only its own session's view, and ROLLBACK canceled everything since BEGIN. Both outcomes and both principles (implicit commit; provisional-until-commit) are required.",
                    "After X, gaskets are gone for good: with no BEGIN, the DELETE carried its own implicit BEGIN/COMMIT and finished permanently. After Y, nothing is missing: inside the explicit transaction the wipe was provisional — visible only to that session — and ROLLBACK threw it away entirely.",
                    review=True,
                ),
                mc(
                    "pg-safe-changes-remorse",
                    """
On Monday Cato committed a transaction that re-priced 300 items — wrongly, he realizes on Tuesday. He types `ROLLBACK;`. What does it accomplish?
""",
                    [
                        ("A", "Nothing helpful — no transaction is open, and Monday's committed work is permanently recorded; the remedy is new corrective UPDATEs"),
                        ("B", "It restores Monday's prices — ROLLBACK undoes the most recent transaction"),
                        ("C", "It restores the prices, but only the ones no other session has read yet"),
                        ("D", "It queues an undo that applies at the next BEGIN"),
                    ],
                    "A",
                    "ROLLBACK cancels the updates of the transaction it's inside — and Cato isn't inside one. Once committed and acknowledged, work is permanently recorded; nothing un-commits it, no matter who has read what. Going forward means new UPDATEs (auditioned, and inside a fresh transaction).",
                    review=True,
                ),
            ],
        )
    ],
)

MONTH_END = node(
    "pg-month-end-report",
    "The Month-End Report",
    "Decompose a compound business question and route each part to the right tool — filter, distinct list, per-group summary, benchmark subquery, or join.",
    tags=["postgresql", "sql", "synthesis"],
    knowledge_points=[
        kp(
            "pg-month-end-report-core",
            "Route business questions to query shapes",
            """
June 30th again — but this time you're not scrolling. Every management question decomposes the same way: **which rows** (FROM — with a join when the facts live in two tables — then WHERE)? **what shape** (every matching row? a deduplicated list? one number? one line per group? the row meeting a benchmark)? **presented how** (ORDER BY, labels)? Route the pieces and the syntax writes itself:

1. *"Which flavors did we sell in June?"* — June rows; each flavor once; alphabetical. `SELECT DISTINCT flavor ... WHERE ... ORDER BY flavor;`
2. *"Revenue per cart?"* — June rows; one line per cart. `SELECT cart, sum(revenue) ... WHERE ... GROUP BY cart;`
3. *"Our best single sale — who and when?"* — June rows; the row(s) meeting a benchmark that must itself be computed. `WHERE revenue = (SELECT max(revenue) ... );`
4. *"Each sale with its cart's home town?"* — facts in two tables; every matching row. `FROM sales JOIN carts ON sales.cart = carts.name ...`

No new syntax in this lesson — the capability is the routing. "Per" says GROUP BY. "Once each" or "which ones at all" says DISTINCT. "Best/most/typical" says an aggregate — and "WHICH row is best" says benchmark subquery. "With its ..." says the fact lives in another table: join. Choose the shape before touching the keyboard, and no clause ends up in the wrong place.
""",
            examples=[
                """
One line of the report, end to end. "Revenue per cart for June." Which rows: sales, bounded to June in WHERE. What shape: 'per cart' → one line per cart → GROUP BY cart with sum(revenue).

```sql
SELECT cart, sum(revenue) FROM sales
    WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-30'
    GROUP BY cart;
```

Bumble 241.50, Clementine 220.50, Juniper 168.00 — with the corrected books, numbers the owner can finally trust. Next June, the same query runs unchanged.
""",
                """
A shape error, diagnosed. Asked for revenue per cart, the intern runs `SELECT sum(revenue) FROM sales WHERE sale_date >= '2026-06-01' AND sale_date <= '2026-06-30';` and proudly reports 630.00. Legal query, wrong shape: one number, per nothing — the fleet total, when the owner asked for a three-line comparison. The repair isn't syntax, it's routing: 'per cart' demanded GROUP BY cart in front of the same sum. Shape first, then keyboard.
""",
                """
A fresh compound request, routed aloud. The vet clinic next door asks: "For March: every visit listed with the patient's species; the single costliest visit; and the fee total per visit-reason." Three parts, three routings: 'with the patient's species' — a fact from the second table → JOIN patients ON the shared name, WHERE bounds March. 'Single costliest' — WHICH row meets the max benchmark → subquery. 'Total per reason' — GROUP BY reason with sum(fee). Three separate, boring, correct queries beat one heroic tangle every time.
""",
            ],
            key_prerequisites=["pg-group-by", "pg-join-tables", "pg-aggregate-subqueries"],
            problems=[
                mc(
                    "pg-month-end-report-stable",
                    """
A riding stable's table lessons(horse, ridden, rider, fee) logs each lesson. The owner asks: "How much did each horse earn us in October 2026?" (October has 31 days.) Which query has the right SHAPE?
""",
                    [
                        ("A", "SELECT sum(fee) FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31';"),
                        ("B", "SELECT DISTINCT horse, fee FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31';"),
                        ("C", "SELECT horse, sum(fee) FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31' GROUP BY horse;"),
                        ("D", "SELECT horse, fee FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31';"),
                    ],
                    "C",
                    "'Each horse' is a per-group question: one line per horse, sum within. A collapses everything into one stable-wide number; B lists distinct horse-fee pairings, which neither totals nor summarizes; D is a raw listing that leaves the arithmetic to the reader.",
                ),
                mc(
                    "pg-month-end-report-riders",
                    """
Same table — lessons(horse, ridden, rider, fee). "Which riders rode in October 2026 — each name once, alphabetized?" Which query matches the request?
""",
                    [
                        ("A", "SELECT rider FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31' ORDER BY rider;"),
                        ("B", "SELECT DISTINCT rider FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31' ORDER BY rider;"),
                        ("C", "SELECT rider, count(*) FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31' GROUP BY rider;"),
                        ("D", "SELECT DISTINCT rider, horse FROM lessons WHERE ridden >= '2026-10-01' AND ridden <= '2026-10-31';"),
                    ],
                    "B",
                    "'Once each' routes to DISTINCT, 'alphabetized' to ORDER BY, and October to WHERE. A repeats a name per lesson ridden; C answers a per-rider counting question that wasn't asked; D's two-column distinct keeps every rider-horse pairing — the wrong unit.",
                ),
                wr(
                    "pg-month-end-report-harbor",
                    """
Tables: crews(cname, home_port) and sailings(crew, sailed, fare_total). Fill the harbormaster's June 2026 sheet (June 1–30) with one query per line, labeling each with the phrase in the request that picked the tool:
(a) every June sailing listed with its crew's home port;
(b) fare total per crew for June;
(c) the June sailing(s) with the single largest fare — crew and date.
""",
                    "(a) 'with its' → join: SELECT s.sailed, s.fare_total, c.home_port FROM sailings s JOIN crews c ON s.crew = c.cname WHERE s.sailed >= '2026-06-01' AND s.sailed <= '2026-06-30'; (b) 'per crew' → GROUP BY: SELECT crew, sum(fare_total) FROM sailings WHERE (June bounds) GROUP BY crew; (c) 'single largest ... which' → benchmark subquery with June bounds in BOTH queries: SELECT crew, sailed FROM sailings WHERE (June bounds) AND fare_total = (SELECT max(fare_total) FROM sailings WHERE (June bounds)); All three queries, with the phrase-to-tool labels, are required; (c) missing either set of bounds is the key error to reject.",
                    "(a) join — SELECT s.sailed, s.fare_total, c.home_port FROM sailings s JOIN crews c ON s.crew = c.cname WHERE s.sailed >= '2026-06-01' AND s.sailed <= '2026-06-30'; (b) GROUP BY — SELECT crew, sum(fare_total) FROM sailings WHERE sailed >= '2026-06-01' AND sailed <= '2026-06-30' GROUP BY crew; (c) subquery — SELECT crew, sailed FROM sailings WHERE sailed >= '2026-06-01' AND sailed <= '2026-06-30' AND fare_total = (SELECT max(fare_total) FROM sailings WHERE sailed >= '2026-06-01' AND sailed <= '2026-06-30');",
                ),
                mc(
                    "pg-month-end-report-pastries",
                    """
The owner asked: "How many DIFFERENT pastry types did we sell this week?" The clerk ran `SELECT count(*) FROM week_sales;` over week_sales(pastry, sold_on, trays) and reported 412. What went wrong, and what serves the question?
""",
                    [
                        ("A", "Nothing — each row is one pastry type, so 412 stands"),
                        ("B", "The week filter is missing; with it, count(*) is the right tool"),
                        ("C", "count(*) counted sale rows, not different pastries; run SELECT DISTINCT pastry FROM week_sales; and read off how many different values return"),
                        ("D", "ORDER BY was missing, which inflates row counts"),
                    ],
                    "C",
                    "'Different' routes to DISTINCT: 412 tallied every sale row, repeats included. The distinct list of pastry values is the honest answer to 'how many different.' The table is already week-scoped, rows aren't types, and ORDER BY never changes how many rows exist.",
                ),
                wr(
                    "pg-month-end-report-fair",
                    """
Tables: booths(bname, row_label) and fair_sales(booth, sale_date, amount), covering a three-day fair (2026-09-18 through 2026-09-20). The fair director wants: (1) each booth's total takings across the fair; (2) the single largest sale — booth and day; (3) every sale from booths in row A, listed with the row_label. Write the three queries, naming for each the phrase in the director's wording that picked the tool.
""",
                    "(1) 'each booth's total' → GROUP BY: SELECT booth, sum(amount) FROM fair_sales GROUP BY booth; (2) 'single largest ... which booth and day' → benchmark subquery: SELECT booth, sale_date FROM fair_sales WHERE amount = (SELECT max(amount) FROM fair_sales); (3) 'from booths in row A, with the row_label' → join plus row test: SELECT f.sale_date, f.amount, b.row_label FROM fair_sales f JOIN booths b ON f.booth = b.bname WHERE b.row_label = 'A'; Date bounds are optional here since the table spans only the fair. Each query must be paired with its routing phrase.",
                    "(1) GROUP BY, from 'each booth's total': SELECT booth, sum(amount) FROM fair_sales GROUP BY booth; (2) subquery, from 'single largest': SELECT booth, sale_date FROM fair_sales WHERE amount = (SELECT max(amount) FROM fair_sales); (3) join, from 'with the row_label': SELECT f.sale_date, f.amount, b.row_label FROM fair_sales f JOIN booths b ON f.booth = b.bname WHERE b.row_label = 'A';",
                    review=True,
                ),
                mc(
                    "pg-month-end-report-theater",
                    """
Table perf(show, staged, house, take) holds a year of performances. Which pairing of question to query shape is WRONG?
""",
                    [
                        ("A", "'Which shows ran at all this year, once each?' → SELECT DISTINCT show FROM perf;"),
                        ("B", "'Average take per show' → SELECT avg(take) FROM perf;"),
                        ("C", "'The performance with the fullest house' → SELECT show, staged FROM perf WHERE house = (SELECT max(house) FROM perf);"),
                        ("D", "'All spring performances' → WHERE staged >= '2026-03-01' AND staged <= '2026-05-31'"),
                    ],
                    "B",
                    "'Per show' demands one line per show — GROUP BY show with avg(take) — but the paired query computes one grand average across everything. The other three route correctly: once-each to DISTINCT, which-row-is-best to a benchmark subquery, a date range to WHERE bounds.",
                    review=True,
                ),
            ],
        )
    ],
)

NODES_E = [UPDATE_ROWS, DELETE_ROWS, SAFE_CHANGES, MONTH_END]
