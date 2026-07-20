#!/usr/bin/env python3
"""Emit the canonical published Fable xhigh course citation sidecar."""

from __future__ import annotations

import json
from pathlib import Path

OUT = (
    Path(__file__).resolve().parent.parent
    / "postgresql-tutorial-fable-xhigh-sol-u-v0.source-map.json"
)

# Anchor prefixes for the version-pinned corpus.
ARCH = "PostgreSQL 18.4 docs, §1.2 Architectural Fundamentals (tutorial-arch.html)"
CREATEDB = "PostgreSQL 18.4 docs, §1.3 Creating a Database (tutorial-createdb.html)"
ACCESSDB = "PostgreSQL 18.4 docs, §1.4 Accessing a Database (tutorial-accessdb.html)"
INTRO = "PostgreSQL 18.4 docs, Part I Tutorial intro (tutorial.html)"
CONCEPTS = "PostgreSQL 18.4 docs, §2.2 Concepts (tutorial-concepts.html)"
TABLE = "PostgreSQL 18.4 docs, §2.3 Creating a New Table (tutorial-table.html)"
POPULATE = "PostgreSQL 18.4 docs, §2.4 Populating a Table With Rows (tutorial-populate.html)"
SELECT = "PostgreSQL 18.4 docs, §2.5 Querying a Table (tutorial-select.html)"
JOIN = "PostgreSQL 18.4 docs, §2.6 Joins Between Tables (tutorial-join.html)"
AGG = "PostgreSQL 18.4 docs, §2.7 Aggregate Functions (tutorial-agg.html)"
UPDATE = "PostgreSQL 18.4 docs, §2.8 Updates (tutorial-update.html)"
DELETE = "PostgreSQL 18.4 docs, §2.9 Deletions (tutorial-delete.html)"
TX = "PostgreSQL 18.4 docs, §3.4 Transactions (tutorial-transactions.html)"
ORDER_REF = "PostgreSQL 18.4 docs, §7.5 Sorting Rows (queries-order.html) [narrow reference extension]"
CMP_REF = "PostgreSQL 18.4 docs, §9.2 Comparison Functions and Operators (functions-comparison.html) [narrow reference extension]"
UPD_REF = "PostgreSQL 18.4 docs, UPDATE reference page (sql-update.html) [narrow reference extension]"


def teach(anchor, atom, action, node, kp, role="direct", claim=None):
    entry = {
        "source_anchor": anchor,
        "source_atom": atom,
        "learner_action": action,
        "disposition": "teach",
        "source_role": role,
        "node_id": node,
        "knowledge_point_id": kp,
        "verdict": "cited",
    }
    if claim:
        entry["claim"] = claim
    return entry


def excluded(anchor, atom, reason):
    return {
        "source_anchor": anchor,
        "source_atom": atom,
        "learner_action": "None — deliberately out of the declared teaching scope.",
        "disposition": "excluded-with-reason",
        "source_role": "direct",
        "reason": reason,
    }


def assumed(anchor, atom, action):
    return {
        "source_anchor": anchor,
        "source_atom": atom,
        "learner_action": action,
        "disposition": "assumed",
        "source_role": "direct",
    }


ENTRIES = [
    # ---- pg-orientation ----
    teach(
        f"{CONCEPTS}, first paragraph",
        "PostgreSQL is a relational database management system: a system for managing data stored in relations, i.e. tables.",
        "Name the storage model the course teaches and contrast it with a free-form spreadsheet grid.",
        "pg-orientation", "pg-orientation-core",
    ),
    teach(
        f"{CONCEPTS}, second paragraph",
        "Each table is a named collection of rows; each row of a given table has the same set of named columns; each column is of a specific data type; SQL does not guarantee row order within a table.",
        "Read a small table as uniform typed facts and point to the columns a business question depends on. (The Three Cart Creamery tables and questions are constructed cases exercising this model.)",
        "pg-orientation", "pg-orientation-core",
    ),
    teach(
        f"{CONCEPTS}, third paragraph",
        "Tables are grouped into databases; a collection of databases managed by one PostgreSQL server instance constitutes a database cluster.",
        "Place the two fleet tables inside one database on a server.",
        "pg-orientation", "pg-orientation-core",
    ),
    # ---- pg-first-session ----
    teach(
        f"{CREATEDB}, opening paragraphs",
        "A running PostgreSQL server can manage many databases; typically a separate database is used for each project or each user.",
        "Decide to give the project its own database before touching any data.",
        "pg-first-session", "pg-first-session-core",
    ),
    teach(
        f"{CREATEDB}, createdb example",
        "createdb <name>, run from the command line, creates a database; producing no response means it succeeded.",
        "Create the course database from the shell prompt.",
        "pg-first-session", "pg-first-session-core",
    ),
    teach(
        f"{ACCESSDB}, psql startup and prompt",
        "psql <db> starts the interactive terminal for entering and executing SQL; its last printed line is the prompt (mydb=>), indicating psql is listening for SQL typed into its work space.",
        "Open a session and recognize the prompt change from shell to psql.",
        "pg-first-session", "pg-first-session-core",
    ),
    teach(
        f"{ACCESSDB}, first commands transcript",
        "SELECT version(); SELECT current_date; and SELECT 2 + 2; are commands the server answers, each with a small result table.",
        "Run a first round-trip command and read the one-cell answer table.",
        "pg-first-session", "pg-first-session-core",
    ),
    teach(
        f"{ACCESSDB}, internal commands paragraph",
        "psql has internal commands that are not SQL, beginning with backslash: \\h gives syntax help on SQL commands, \\q quits psql and returns to the shell.",
        "Get help and leave the session with psql's own backslash commands.",
        "pg-first-session", "pg-first-session-core",
    ),
    teach(
        f"{TABLE}, remark under the CREATE TABLE example",
        "psql will recognize that a command is not terminated until the semicolon, so commands may span line breaks.",
        "Diagnose an apparently ignored command as an unterminated one and complete it with the semicolon.",
        "pg-first-session", "pg-first-session-core",
    ),
    # ---- pg-define-tables ----
    teach(
        f"{TABLE}, CREATE TABLE weather example",
        "A new table is created by specifying the table name plus all column names and their types, comma-separated in parentheses, column name before type.",
        "Declare a table whose columns match a described record shape.",
        "pg-define-tables", "pg-define-tables-core",
    ),
    teach(
        f"{TABLE}, type explanations paragraph",
        "varchar(80) stores arbitrary character strings up to 80 characters; int is the normal integer type; real stores single-precision floating-point numbers; date is self-explanatory; PostgreSQL also supports standard types smallint, double precision, char(N), time, timestamp, interval, and more.",
        "Choose among varchar(N), int, real, and date for each described column.",
        "pg-define-tables", "pg-define-tables-core",
    ),
    teach(
        f"{TABLE}, whitespace and case remarks",
        "Whitespace may be used freely in SQL commands; two dashes introduce comments; SQL is case-insensitive about key words and identifiers except double-quoted identifiers.",
        "Format a multi-line declaration and dismiss capitalization as a source of errors.",
        "pg-define-tables", "pg-define-tables-core",
    ),
    teach(
        f"{TABLE}, closing paragraph",
        "If you no longer need a table or want to recreate it differently, remove it with DROP TABLE.",
        "Drop a mis-declared scratch table and re-create it properly.",
        "pg-define-tables", "pg-define-tables-core",
    ),
    teach(
        f"{SELECT}, expression select list example; {UPDATE}, WHERE date > '1994-11-28' example",
        "Numeric columns support arithmetic in queries ((temp_hi+temp_lo)/2) and date columns support calendar comparison (date > '1994-11-28').",
        "Justify type choices by the questions the column must later answer (arithmetic on numbers, calendar order on dates).",
        "pg-define-tables", "pg-define-tables-core",
        role="synthesis",
        claim="The type decides what a column can later do: numbers can be calculated with, dates compare in calendar order.",
    ),
    # ---- pg-insert-rows ----
    teach(
        f"{POPULATE}, INSERT example and quoting remark",
        "INSERT INTO <table> VALUES (...) populates a table one row at a time; constants that are not simple numeric values usually must be surrounded by single quotes; the date type accepts several input formats, but the tutorial sticks to the unambiguous one shown.",
        "Insert a described row, quoting text and dates and leaving numbers bare.",
        "pg-insert-rows", "pg-insert-rows-core",
    ),
    teach(
        f"{POPULATE}, positional-order remark and explicit column list example",
        "The positional syntax requires remembering the column order; an alternative syntax lists the columns explicitly, in any order.",
        "Convert between positional and named-column INSERT forms for the same fact.",
        "pg-insert-rows", "pg-insert-rows-core",
    ),
    teach(
        f"{POPULATE}, omission example and style remark",
        "With an explicit column list you may omit some columns — e.g. if the precipitation is unknown — and many developers consider explicit listing better style than relying on order.",
        "Record a fact with an unknown middle value by omitting its column from a named-column INSERT.",
        "pg-insert-rows", "pg-insert-rows-core",
    ),
    teach(
        f"{TABLE}, double-quoted identifier remark; {POPULATE}, single-quote rule",
        "Single quotes surround values; double quotes preserve the case of identifiers — they mark names, not values.",
        "Reject double quotes around inserted values and reserve single quotes for them.",
        "pg-insert-rows", "pg-insert-rows-core",
        role="synthesis",
    ),
    # ---- pg-read-columns ----
    teach(
        f"{SELECT}, opening paragraphs and SELECT * example",
        "A table is queried with SELECT, divided into a select list, a table list, and an optional qualification; * is shorthand for all columns.",
        "Request chosen columns from a table and read the result as a fresh table.",
        "pg-read-columns", "pg-read-columns-core",
    ),
    teach(
        f"{SELECT}, footnote 2",
        "SELECT * is useful for off-the-cuff queries but widely considered bad style in production code, since adding a column to the table would change the results.",
        "Prefer named columns in any query that will be run again.",
        "pg-read-columns", "pg-read-columns-core",
    ),
    teach(
        f"{SELECT}, expressions example",
        "The select list can contain expressions, not just column references — e.g. (temp_hi+temp_lo)/2 AS temp_avg — and the optional AS clause relabels the output column.",
        "Compute a per-row expression and label it with AS.",
        "pg-read-columns", "pg-read-columns-core",
    ),
    teach(
        f"{CONCEPTS}, row-order sentence; {SELECT}, sort-order remark",
        "SQL does not guarantee row order; without a full sort specification, rows may come back in varying order.",
        "Treat unordered results as unordered rather than as a stable file listing.",
        "pg-read-columns", "pg-read-columns-core",
        role="synthesis",
    ),
    teach(
        f"{SELECT}, 'the table is queried / to retrieve data' framing; {UPDATE}, 'you can update existing rows using the UPDATE command'",
        "SELECT retrieves data; modifying existing rows is the UPDATE command's job — a query leaves the stored table as it was.",
        "State that projection reads and never edits.",
        "pg-read-columns", "pg-read-columns-core",
        role="synthesis",
        claim="SELECT never changes what's stored.",
    ),
    teach(
        f"{ACCESSDB}, SELECT 2 + 2; transcript",
        "SELECT 2 + 2; is a complete command the server answers — a select list of one expression with no table.",
        "Recognize the select list as expressions, with FROM merely supplying rows.",
        "pg-read-columns", "pg-read-columns-core",
    ),
    # ---- pg-filter-rows ----
    teach(
        f"{SELECT}, WHERE paragraph and rainy-San-Francisco example",
        "A query is qualified with a WHERE clause containing a Boolean expression; only rows for which it is true are returned; the usual Boolean operators AND, OR, and NOT are allowed; the example compares text (city = 'San Francisco') and numbers (prcp > 0.0).",
        "Keep only the rows satisfying a compound condition, evaluated row by row.",
        "pg-filter-rows", "pg-filter-rows-core",
    ),
    teach(
        f"{UPDATE}, WHERE date > '1994-11-28' example (the 11-29 rows change)",
        "Date columns compare against quoted date literals in calendar order — the rows dated after November 28 are the ones selected.",
        "Bound a report to a calendar window with quoted date comparisons.",
        "pg-filter-rows", "pg-filter-rows-core",
    ),
    teach(
        f"{CMP_REF}, Table 9.1 comparison operators",
        "The comparison operators include < , > , <= (less than or equal to), >= (greater than or equal to), = and <> for all comparable types.",
        "Use inclusive bounds (>=, <=) for at-least and through-the-end-of-month conditions.",
        "pg-filter-rows", "pg-filter-rows-core",
    ),
    # ---- pg-sort-results ----
    teach(
        f"{SELECT}, ORDER BY examples and remark",
        "Results can be returned in sorted order with ORDER BY; with an under-specified sort the rows may come back in either order; ORDER BY city, temp_lo makes the result fully determined.",
        "Request a deliberate order and use a second key to break ties.",
        "pg-sort-results", "pg-sort-results-core",
    ),
    teach(
        f"{ORDER_REF}, ORDER BY clause description",
        "Each sort expression may be followed by ASC or DESC; ASC is the default; ascending puts smaller values first as defined by <; when more than one expression is given, later values sort rows that are equal under earlier values; ordering options are considered independently per column — ORDER BY x, y DESC means x ASC, y DESC.",
        "Choose per-key directions and predict multi-key output.",
        "pg-sort-results", "pg-sort-results-core",
    ),
    teach(
        f"{ORDER_REF}, sort-expression sentence",
        "The sort expressions can be any expression that would be valid in the query's select list.",
        "Sort by a computed expression without displaying it.",
        "pg-sort-results", "pg-sort-results-core",
    ),
    teach(
        f"{CONCEPTS}, row-order sentence",
        "SQL does not guarantee the order of rows within a table, although they can be explicitly sorted for display.",
        "Never rely on an unrequested order repeating between runs.",
        "pg-sort-results", "pg-sort-results-core",
    ),
    # ---- pg-deduplicate-results ----
    teach(
        f"{SELECT}, DISTINCT example",
        "Duplicate rows can be removed from the result of a query with SELECT DISTINCT.",
        "Collapse a stuttering value list into each-value-once. (Whole-result-row comparison follows from 'duplicate rows' applying to the projected result.)",
        "pg-deduplicate-results", "pg-deduplicate-results-core",
    ),
    teach(
        f"{SELECT}, DISTINCT + ORDER BY example and footnote 3",
        "Result row ordering may vary; DISTINCT and ORDER BY can be used together to ensure consistent results, and current PostgreSQL does not guarantee that DISTINCT causes rows to be ordered.",
        "Combine DISTINCT with ORDER BY for a tidy, stable readout.",
        "pg-deduplicate-results", "pg-deduplicate-results-core",
    ),
    teach(
        f"{SELECT}, 'the table is queried / retrieve data' framing (applies to DISTINCT queries)",
        "DISTINCT is part of a SELECT — a retrieval; it shapes the result, not the stored table.",
        "Reassure a worried learner that no stored rows were removed.",
        "pg-deduplicate-results", "pg-deduplicate-results-core",
        role="synthesis",
    ),
    # ---- pg-missing-values ----
    teach(
        f"{POPULATE}, omission example ('if the precipitation is unknown')",
        "A column may be omitted from a named-column INSERT when its value is unknown; the stored row then lacks that value.",
        "Record a fact whose one measurement never arrived.",
        "pg-missing-values", "pg-missing-values-core",
    ),
    teach(
        f"{SELECT}, first output table (Hayward row's empty prcp cell)",
        "psql displays the missing value as blank space in the result table.",
        "Read a blank result cell as an unrecorded value.",
        "pg-missing-values", "pg-missing-values-core",
    ),
    teach(
        f"{JOIN}, outer-join paragraph ('empty (null) values are substituted')",
        "The missing value is called null.",
        "Name the blank honestly: null, the unknown value.",
        "pg-missing-values", "pg-missing-values-core",
    ),
    teach(
        f"{CMP_REF}, null-comparison paragraph",
        "Ordinary comparison operators yield null (signifying 'unknown'), not true or false, when either input is null — for example 7 = NULL yields null.",
        "Predict that both a predicate and its negation drop a null-valued row, and reject scoops = NULL as a test.",
        "pg-missing-values", "pg-missing-values-core",
    ),
    teach(
        f"{CMP_REF}, IS NULL predicates",
        "To check whether a value is or is not null, use the predicates expression IS NULL and expression IS NOT NULL.",
        "Find the unknown-valued rows directly.",
        "pg-missing-values", "pg-missing-values-core",
    ),
    teach(
        f"{SELECT}, WHERE-returns-true-rows sentence; {CMP_REF}, null-comparison paragraph",
        "WHERE returns only rows whose condition is true, and comparisons against null are unknown — so null-valued rows fall out of every ordinary filter on that column.",
        "Explain why the June 8 row is in nobody's report until asked about with IS NULL.",
        "pg-missing-values", "pg-missing-values-core",
        role="synthesis",
    ),
    # ---- pg-join-tables ----
    teach(
        f"{JOIN}, opening paragraphs and JOIN ON example",
        "Join queries access multiple tables at once, combining rows from one table with rows from a second, with an expression specifying which rows are to be paired; conceptually the city column of each weather row is compared with the name column of all cities rows, selecting the pairs where values match.",
        "Pair rows across two tables by the columns that share values.",
        "pg-join-tables", "pg-join-tables-core",
    ),
    teach(
        f"{JOIN}, observations under the first result",
        "There is no result row for Hayward because there is no matching entry, and the join ignores the unmatched rows; the two tables' column lists are concatenated.",
        "Predict joined row counts, including zero appearances for unmatched rows.",
        "pg-join-tables", "pg-join-tables-core",
    ),
    teach(
        f"{JOIN}, qualification and alias remarks",
        "Duplicate column names must be qualified to show which is meant; qualifying all column names in a join is widely considered good style; tables can be given aliases (weather w) to save typing.",
        "Qualify ambiguous columns and abbreviate with aliases.",
        "pg-join-tables", "pg-join-tables-core",
    ),
    teach(
        f"{JOIN}, older implicit-syntax paragraph",
        "The same join can list both tables in FROM with the comparison expression in WHERE — identical results — where the condition is mixed into the WHERE clause together with other conditions.",
        "Treat the pairing rule as a condition, and combine joins with additional WHERE restrictions.",
        "pg-join-tables", "pg-join-tables-core",
    ),
    # ---- pg-outer-joins ----
    teach(
        f"{JOIN}, outer-join introduction",
        "To get unmatched rows back, the query scans one table and, when no matching row is found, substitutes empty (null) values for the other table's columns — an outer join, in contrast to the inner joins seen so far.",
        "Choose an outer join when the missing matches are the question.",
        "pg-outer-joins", "pg-outer-joins-core",
    ),
    teach(
        f"{JOIN}, left-outer-join explanation",
        "In a left outer join, the table on the left of the join operator has each of its rows in the output at least once, while the right table contributes only rows that match; a left-table row with no right-table match gets null values substituted for the right-table columns.",
        "Predict which rows a LEFT OUTER JOIN preserves and read the null-filled columns as unknown.",
        "pg-outer-joins", "pg-outer-joins-core",
    ),
    teach(
        f"{JOIN}, exercise line after the left-join example",
        "Right outer joins and full outer joins also exist.",
        "Acknowledge the other preserved-side variants while working with LEFT only.",
        "pg-outer-joins", "pg-outer-joins-core",
    ),
    teach(
        f"{JOIN}, null substitution; {CMP_REF}, IS NULL predicates",
        "Unmatched output rows carry nulls in the other table's columns, and IS NULL tests for null — so filtering the left join on a null pairing column returns exactly the unmatched rows.",
        "Write the absence query: the sold-nothing carts, the unbooked patients.",
        "pg-outer-joins", "pg-outer-joins-core",
        role="synthesis",
    ),
    # ---- pg-aggregate-functions ----
    teach(
        f"{AGG}, opening paragraph and max example",
        "An aggregate function computes a single result from multiple input rows — count, sum, avg, max, and min over a set of rows; SELECT max(temp_lo) FROM weather returns one value.",
        "Choose the aggregate an English how-much/typical/best/how-many question calls for.",
        "pg-aggregate-functions", "pg-aggregate-functions-core",
    ),
    teach(
        f"{AGG}, WRONG example and restriction paragraph",
        "An aggregate like max cannot be used in the WHERE clause; the restriction exists because WHERE determines which rows will be included in the aggregate calculation, so it must be evaluated before aggregate functions are computed.",
        "Reject an aggregate-in-WHERE draft and explain the evaluation order behind the refusal.",
        "pg-aggregate-functions", "pg-aggregate-functions-core",
    ),
    teach(
        f"{AGG}, WHERE/HAVING interaction paragraph (WHERE half)",
        "WHERE selects input rows before aggregates are computed — it controls which rows go into the aggregate computation.",
        "Filter first, then summarize: one cart's average, one month's total.",
        "pg-aggregate-functions", "pg-aggregate-functions-core",
    ),
    # ---- pg-aggregate-subqueries ----
    teach(
        f"{AGG}, subquery restatement",
        "The intended query can be restated with a subquery — WHERE temp_lo = (SELECT max(temp_lo) FROM weather) — which is OK because the subquery is an independent computation that computes its own aggregate separately from the outer query.",
        "Find the row(s) meeting an aggregate benchmark by computing the benchmark in a parenthesized subquery.",
        "pg-aggregate-subqueries", "pg-aggregate-subqueries-core",
    ),
    teach(
        f"{TX}, bank example (subquery with its own WHERE); {AGG}, independent-computation remark",
        "A subquery is a full query carrying its own WHERE — e.g. (SELECT branch_name FROM accounts WHERE name = 'Alice') — so a benchmark can be scoped independently of the outer query's conditions.",
        "Put the date bounds inside a scoped benchmark and in the outer query, deliberately.",
        "pg-aggregate-subqueries", "pg-aggregate-subqueries-core",
        role="synthesis",
    ),
    # ---- pg-group-by ----
    teach(
        f"{AGG}, GROUP BY example and gloss",
        "Aggregates combined with GROUP BY — SELECT city, count(*), max(temp_lo) FROM weather GROUP BY city — give one output row per city, each aggregate result computed over the table rows matching that city.",
        "Produce one summary line per group, with the grouping column and aggregates in the select list.",
        "pg-group-by", "pg-group-by-core",
    ),
    teach(
        f"{AGG}, WHERE + GROUP BY example and efficiency remark",
        "A row restriction can be applied in WHERE before grouping (the city-name example), which is more efficient than filtering afterward because it avoids grouping and aggregating rows that fail the check.",
        "Filter input rows before bucketing them.",
        "pg-group-by", "pg-group-by-core",
    ),
    # ---- pg-having ----
    teach(
        f"{AGG}, HAVING example",
        "Grouped rows can be filtered with HAVING — GROUP BY city HAVING max(temp_lo) < 40 keeps only the qualifying cities.",
        "Keep only the groups whose computed summary passes a test.",
        "pg-having", "pg-having-core",
    ),
    teach(
        f"{AGG}, fundamental-difference paragraph",
        "WHERE selects input rows before groups and aggregates are computed, whereas HAVING selects group rows after; thus WHERE must not contain aggregate functions, while HAVING always contains aggregates — strictly speaking a HAVING without aggregates is allowed but seldom useful, since the same condition works more efficiently at the WHERE stage.",
        "Route each condition to WHERE or HAVING by what it tests, and justify the routing.",
        "pg-having", "pg-having-core",
    ),
    # ---- pg-update-rows ----
    teach(
        f"{UPDATE}, off-by-2 correction example",
        "Existing rows are updated with UPDATE ... SET col = expression (several assignments comma-separated) ... WHERE condition — the example computes new values from old ones (temp_hi - 2) and then looks at the new state of the data with a SELECT.",
        "Fix a mis-keyed value in targeted rows and verify with the same SELECT afterward.",
        "pg-update-rows", "pg-update-rows-core",
    ),
    teach(
        f"{UPD_REF}, Description ('changes the values of the specified columns in all rows that satisfy the condition') and Parameters (condition; the WHERE clause is optional in the synopsis)",
        "UPDATE changes the specified columns in all rows satisfying the condition — only rows for which the condition returns true are updated — and the WHERE clause is optional, so with no condition nothing restricts the change and every row is updated.",
        "Treat a missing WHERE as an every-row rewrite, and audition the WHERE under a SELECT before promoting it.",
        "pg-update-rows", "pg-update-rows-core",
        role="synthesis",
    ),
    # ---- pg-delete-rows ----
    teach(
        f"{DELETE}, Hayward example",
        "Rows are removed with DELETE FROM <table> WHERE ... — all rows belonging to the matching value are removed, confirmed by the following SELECT.",
        "Remove exactly the offending rows and verify the remainder.",
        "pg-delete-rows", "pg-delete-rows-core",
    ),
    teach(
        f"{DELETE}, warning paragraph",
        "One should be wary of DELETE FROM tablename without a qualification: it removes ALL rows from the table, leaving it empty, and the system will not request confirmation.",
        "Install the fear of the WHERE-less DELETE and the audition-SELECT habit against it.",
        "pg-delete-rows", "pg-delete-rows-core",
    ),
    teach(
        f"{TABLE}, DROP TABLE closing paragraph",
        "DROP TABLE removes the table itself — the lookalike to distinguish from emptying a table of its rows.",
        "Discriminate targeted DELETE, bare DELETE, and DROP TABLE by their aftermaths.",
        "pg-delete-rows", "pg-delete-rows-core",
    ),
    # ---- pg-safe-changes ----
    teach(
        f"{TX}, opening paragraph and atomicity discussion",
        "A transaction bundles multiple steps into a single all-or-nothing operation: intermediate states are invisible to other concurrent transactions, and if a failure prevents completion, none of the steps affect the database at all — the transaction is atomic.",
        "Predict the database state when a wrapped multi-statement change is interrupted partway.",
        "pg-safe-changes", "pg-safe-changes-core",
    ),
    teach(
        f"{TX}, BEGIN/COMMIT example and ROLLBACK sentence",
        "A transaction is set up by surrounding its SQL commands with BEGIN and COMMIT; if partway through we decide not to commit (perhaps noticing a balance went negative), issuing ROLLBACK instead cancels all the updates so far.",
        "Run the guarded-change ritual: BEGIN, change, inspect, then COMMIT or ROLLBACK.",
        "pg-safe-changes", "pg-safe-changes-core",
    ),
    teach(
        f"{TX}, durability paragraph",
        "Once a transaction is completed and acknowledged, it has been permanently recorded and won't be lost even if a crash ensues shortly after.",
        "Treat COMMIT as one-way: no later ROLLBACK reaches finished work.",
        "pg-safe-changes", "pg-safe-changes-core",
    ),
    teach(
        f"{TX}, visibility paragraphs",
        "The updates made so far by an open transaction are invisible to OTHER transactions until it completes, whereupon all become visible simultaneously — implying the transaction's own session works with its provisional changes, which is what makes verify-before-commit possible.",
        "Predict what each of two sessions sees around an uncommitted change.",
        "pg-safe-changes", "pg-safe-changes-core",
        role="synthesis",
    ),
    teach(
        f"{TX}, implicit-transaction paragraph",
        "PostgreSQL treats every SQL statement as being executed within a transaction: without BEGIN, each statement has an implicit BEGIN and (if successful) COMMIT wrapped around it; a BEGIN...COMMIT group is called a transaction block.",
        "Explain why bare statements are instantly permanent and why ROLLBACK outside a block cancels nothing.",
        "pg-safe-changes", "pg-safe-changes-core",
    ),
    # ---- pg-month-end-report ----
    teach(
        f"{SELECT}, DISTINCT + ORDER BY example",
        "SELECT DISTINCT ... ORDER BY ... is a valid, recommended combination for a consistent deduplicated list.",
        "Produce the once-each, alphabetized report line.",
        "pg-month-end-report", "pg-month-end-report-core",
    ),
    teach(
        f"{AGG}, WHERE + GROUP BY example",
        "A WHERE restriction composes with GROUP BY and aggregates in one query.",
        "Produce the per-group totals report line, scoped to the month.",
        "pg-month-end-report", "pg-month-end-report-core",
    ),
    teach(
        f"{AGG}, subquery restatement; {TX}, scoped subquery in the bank example",
        "The benchmark-subquery shape answers which-row-is-best questions, with scoping conditions inside and outside as needed.",
        "Produce the single-largest-sale report line.",
        "pg-month-end-report", "pg-month-end-report-core",
        role="synthesis",
    ),
    teach(
        f"{JOIN}, JOIN ON example and older-syntax paragraph (join condition mixed with other conditions in WHERE)",
        "A join composes with further row restrictions in the same query.",
        "Produce the listing-with-its-other-table-fact report line.",
        "pg-month-end-report", "pg-month-end-report-core",
    ),
    teach(
        f"{SELECT}, statement anatomy (select list, table list, optional qualification)",
        "Every report question decomposes into the same anatomy — which rows, what select-list shape, what presentation — which is the routing capability this lesson assesses. (The routing vocabulary itself is pedagogical framing over the cited query shapes.)",
        "Decompose a compound business request and route each part to a cited query shape.",
        "pg-month-end-report", "pg-month-end-report-core",
        role="synthesis",
    ),
    # ---- assumed knowledge ----
    assumed(
        f"{INTRO}, opening paragraph",
        "The tutorial assumes some general knowledge about how to use computers and requires no particular Unix or programming experience.",
        "Arrive with terminal-and-computer basics only; the course assumes no SQL or programming.",
    ),
    assumed(
        f"{CONCEPTS}, first paragraph ('the notion of storing data in tables is so commonplace today that it might seem inherently obvious')",
        "Familiarity with data laid out as tables (spreadsheet-style rows and columns) is treated as commonplace background.",
        "Bring spreadsheet-style row/column intuition as the starting point the orientation builds on.",
    ),
    # ---- excluded source units ----
    excluded(
        "PostgreSQL 18.4 docs, §1.1 Installation (tutorial-install.html)",
        "Installation of the PostgreSQL server.",
        "The learner contract assumes a running server with permission to create databases; administration is out of scope.",
    ),
    excluded(
        f"{ARCH}, process-model discussion",
        "The client/server process architecture: the postgres supervisor process forking one server process per connection.",
        "Process-level architecture serves administrators and developers; the learner's destination needs only 'a server manages many databases', which §1.3 supplies.",
    ),
    excluded(
        f"{POPULATE}, COPY paragraph",
        "COPY loads large amounts of data from flat-text files, faster than INSERT.",
        "Bulk loading is unnecessary at the course's data scale; INSERT covers the terminal task. Candidates for a follow-on course.",
    ),
    excluded(
        f"{JOIN}, self-join example",
        "A table can be joined against itself (self join), comparing rows of one table with other rows of the same table.",
        "No destination question compares the fleet's rows against each other; adding it would gate nothing and serve no report line.",
    ),
    excluded(
        f"{AGG}, LIKE remark",
        "The LIKE operator does pattern matching.",
        "No report line needs pattern matching; comparison predicates suffice for every taught task.",
    ),
    excluded(
        f"{AGG}, FILTER paragraph",
        "FILTER is a per-aggregate option that removes rows from one aggregate's input.",
        "Per-aggregate filtering is beyond the month-end report's needs; WHERE/HAVING routing is the taught capability.",
    ),
    excluded(
        f"{TX}, savepoints discussion",
        "SAVEPOINT and ROLLBACK TO allow selectively discarding parts of a transaction.",
        "Partial-rollback control exceeds the guarded-change capability the destination requires; the all-or-nothing window is the taught unit.",
    ),
    excluded(
        "PostgreSQL 18.4 docs, §3.2 Views (tutorial-views.html)",
        "Views encapsulate queries behind table-like names.",
        "Named in the course description as deliberately deferred; not needed for the terminal performance.",
    ),
    excluded(
        "PostgreSQL 18.4 docs, §3.3 Foreign Keys (tutorial-fk.html)",
        "Foreign keys maintain referential integrity between tables.",
        "Schema-integrity machinery is deferred; the course's misspelled-cart scenario motivates it as a follow-on, not a gate.",
    ),
    excluded(
        "PostgreSQL 18.4 docs, §3.5 Window Functions (tutorial-window.html)",
        "Window functions compute across rows related to the current row.",
        "Deferred; every report line is achievable with the taught shapes.",
    ),
    excluded(
        "PostgreSQL 18.4 docs, §3.6 Inheritance (tutorial-inheritance.html)",
        "Tables can inherit from other tables.",
        "PostgreSQL-specific modeling feature far beyond the beginner destination.",
    ),
]

REPRESENTATION_LEDGER = [
    {
        "knowledge_point_id": "pg-orientation-core",
        "relationship": "One data set reshaped from a chaotic grid into two uniform tables, with questions routed to the tables answering them (structural/transformational).",
        "artifact": "fx-orientation-journey (assets-fable-xhigh-v0/orientation-journey.svg)",
        "learner_action": "Trace each month-end question to the table(s) whose columns answer it (used by worked example 1).",
    },
    {
        "knowledge_point_id": "pg-join-tables-core",
        "relationship": "Row pairing across two tables by equal values, including one row used twice and one row unmatched (structural).",
        "artifact": "fx-join-matching (assets-fable-xhigh-v0/join-matching.svg)",
        "learner_action": "Follow each sales row's arrow to its carts match; identify the cart no arrow reaches (worked example 1).",
    },
    {
        "knowledge_point_id": "pg-outer-joins-core",
        "relationship": "Contrast of inner and left outer join results over identical data, with null-filled preserved row (structural/contrast).",
        "artifact": "fx-left-join-contrast (assets-fable-xhigh-v0/left-join-contrast.svg)",
        "learner_action": "Find the row the inner join cannot show and read its shaded cells as unknown (worked example 1).",
    },
    {
        "knowledge_point_id": "pg-group-by-core",
        "relationship": "Six rows flowing into three buckets and out as three summary rows (transformational).",
        "artifact": "fx-group-by-buckets (assets-fable-xhigh-v0/group-by-buckets.svg)",
        "learner_action": "Trace any input row into its bucket and on to its output line (worked example 1).",
    },
    {
        "knowledge_point_id": "pg-having-core",
        "relationship": "Fixed four-stage evaluation order WHERE -> GROUP BY -> aggregate -> HAVING (temporal/causal).",
        "artifact": "fx-where-having-pipeline (assets-fable-xhigh-v0/where-having-pipeline.svg)",
        "learner_action": "Locate the stage where a row test must act and the first stage where a total test is possible (worked example 1 traces it).",
    },
    {
        "knowledge_point_id": "pg-safe-changes-core",
        "relationship": "Implicit per-statement transactions versus one explicit window with two endings (state/temporal).",
        "artifact": "fx-transaction-window (assets-fable-xhigh-v0/transaction-window.svg)",
        "learner_action": "Follow the explicit window to both endings before running a risky change (worked example 2's rollback save).",
    },
    {
        "knowledge_point_id": "pg-first-session-core",
        "relationship": "Sequential shell/psql session states.",
        "artifact": "none",
        "no_visual_reason": "A fenced transcript with visible prompts IS the faithful representation; a diagram would redraw the same four lines less accurately.",
    },
    {
        "knowledge_point_id": "pg-define-tables-core",
        "relationship": "Column name/type pairings.",
        "artifact": "none",
        "no_visual_reason": "The declaration's own aligned code block is the clearest exact representation of name-then-type structure.",
    },
    {
        "knowledge_point_id": "pg-insert-rows-core",
        "relationship": "Positional value-to-column alignment.",
        "artifact": "none",
        "no_visual_reason": "Worked example 1 narrates the pairing over the code block; the alignment is one-dimensional and short.",
    },
    {
        "knowledge_point_id": "pg-read-columns-core",
        "relationship": "Query in, result table out.",
        "artifact": "none",
        "no_visual_reason": "The psql-style result tables shown in the examples are already the exact visual output the learner will see.",
    },
    {
        "knowledge_point_id": "pg-filter-rows-core",
        "relationship": "Row-by-row condition evaluation.",
        "artifact": "none",
        "no_visual_reason": "The row-walk in the worked examples (each row's verdict stated) carries the evaluation more precisely than a picture of crossed-out rows would.",
    },
    {
        "knowledge_point_id": "pg-sort-results-core",
        "relationship": "Ordering and tie-breaks.",
        "artifact": "none",
        "no_visual_reason": "The before/after result tables in the examples display the ordering directly.",
    },
    {
        "knowledge_point_id": "pg-deduplicate-results-core",
        "relationship": "Duplicate collapse.",
        "artifact": "none",
        "no_visual_reason": "The six-values-to-three list in example 1 shows the collapse; a diagram would repeat it.",
    },
    {
        "knowledge_point_id": "pg-missing-values-core",
        "relationship": "Three-valued filtering behavior.",
        "artifact": "none",
        "no_visual_reason": "The vanishing-row walk (example 2) states each row's verdict under both filters; truth-table graphics would import untaught logic notation.",
    },
    {
        "knowledge_point_id": "pg-aggregate-functions-core",
        "relationship": "Many rows collapsing to one value.",
        "artifact": "none",
        "no_visual_reason": "Covered visually by the group-by bucket diagram one lesson later (a single bucket is the degenerate case); here the arithmetic walk is clearer.",
    },
    {
        "knowledge_point_id": "pg-aggregate-subqueries-core",
        "relationship": "Two-step evaluation: benchmark, then filter.",
        "artifact": "none",
        "no_visual_reason": "The two-step narration in every example (inner answer, outer comparison) is the clearest form; an arrow diagram adds no decision.",
    },
    {
        "knowledge_point_id": "pg-update-rows-core",
        "relationship": "Before/after table states.",
        "artifact": "none",
        "no_visual_reason": "Audition-SELECT / UPDATE / verify-SELECT transcripts show the exact before and after tables.",
    },
    {
        "knowledge_point_id": "pg-delete-rows-core",
        "relationship": "Row removal and the three lookalikes.",
        "artifact": "none",
        "no_visual_reason": "Example 2's three-endings walk enumerates the aftermaths concretely; the transaction-window diagram next lesson covers the state-machine view.",
    },
    {
        "knowledge_point_id": "pg-month-end-report-core",
        "relationship": "Question-to-tool routing.",
        "artifact": "none",
        "no_visual_reason": "Routing is taught as a checklist (rows -> shape -> presentation) already rendered as a numbered decomposition; each tool's own diagram lives in its lesson.",
    },
]

TERMINOLOGY_LEDGER = [
    {"term": "table / row / column", "first_use": "pg-orientation exposition", "status": "locally defined (bolded definitions in the orientation)"},
    {"term": "SQL", "first_use": "pg-orientation exposition", "status": "locally defined as 'a language for requesting slices, summaries, and combinations'"},
    {"term": "shell / prompt / terminal", "first_use": "pg-first-session exposition", "status": "assumed (learner contract: can open a terminal and run commands); prompt states demonstrated in the transcript"},
    {"term": "database / server", "first_use": "pg-first-session exposition", "status": "locally defined (one server manages many databases)"},
    {"term": "semicolon termination", "first_use": "pg-first-session exposition", "status": "locally defined"},
    {"term": "type (varchar/int/real/date)", "first_use": "pg-define-tables exposition", "status": "locally defined, each glossed at first use"},
    {"term": "expression / AS label", "first_use": "pg-read-columns exposition", "status": "locally defined"},
    {"term": "condition / predicate vocabulary (WHERE, AND, OR)", "first_use": "pg-filter-rows exposition", "status": "locally defined"},
    {"term": "sort key / ASC / DESC", "first_use": "pg-sort-results exposition", "status": "locally defined"},
    {"term": "null", "first_use": "pg-insert-rows exposition (forward hint, unnamed) and pg-missing-values (named, defined)", "status": "locally defined in pg-missing-values; insert lesson deliberately says only 'no value recorded'"},
    {"term": "join / pairing rule / alias / qualify", "first_use": "pg-join-tables exposition", "status": "locally defined"},
    {"term": "inner vs outer / preserved side", "first_use": "pg-outer-joins exposition", "status": "locally defined"},
    {"term": "aggregate", "first_use": "pg-aggregate-functions exposition", "status": "locally defined"},
    {"term": "subquery", "first_use": "pg-aggregate-subqueries exposition", "status": "locally defined (bolded)"},
    {"term": "group / bucket", "first_use": "pg-group-by exposition", "status": "locally defined"},
    {"term": "transaction / atomic / commit / rollback", "first_use": "pg-safe-changes exposition", "status": "locally defined (transaction bolded; atomic glossed 'in the jargon')"},
]

SOURCE_MAP = {
    "course_id": "postgresql-tutorial-fable-xhigh-v0",
    "scope": [
        "Teach-first beginner course: from spreadsheet instincts to creating, loading, querying (projection, filtering, ordering, de-duplication, nulls, inner/left joins, aggregates, grouped aggregates, HAVING, aggregate subqueries), and safely modifying (UPDATE, DELETE, transactions) a small PostgreSQL database, ending in a month-end-report synthesis lesson.",
        "The two user-named files (course-sources/tutorial.md, course-sources/tutorial-sql.md) are navigation indexes; technical claims are grounded in the version-pinned PostgreSQL 18.4 tutorial pages they link to: §§1.2-1.4, 2.1-2.9, and 3.4.",
        "Corpus extension, flagged for review: three narrowly required PostgreSQL 18.4 reference sections are additionally cited where the tutorial pages leave essential claims unsupported — §7.5 Sorting Rows (ASC/DESC, multi-key semantics), §9.2 Comparison Functions and Operators (>=/<=, IS NULL, null comparisons), and the UPDATE reference page (optional WHERE ⇒ all rows). This follows the corpus convention of the repository's earlier postgresql-tutorial course.",
        "Deliberate exclusions are recorded as excluded-with-reason entries (installation, COPY, LIKE, FILTER, self joins, savepoints, views, foreign keys, window functions, inheritance).",
    ],
    "target_learner": "A working adult (analyst, ops person, support engineer, small-business owner) comfortable with spreadsheets and a terminal, with no SQL or programming background, whose numbers live in a PostgreSQL database someone else set up.",
    "available_modalities": [
        "text",
        "SQL code blocks",
        "psql-style result tables",
        "static SVG diagrams",
    ],
    "tools_required": [
        "A running PostgreSQL server the learner may create databases on",
        "the psql command-line client",
        "a terminal",
    ],
    "assumed_knowledge": [
        "opening a terminal and running a command",
        "spreadsheet-style data: rows, columns, column headers",
        "whole-number and decimal arithmetic",
        "reading calendar dates written as YYYY-MM-DD",
    ],
    "entries": ENTRIES,
    "representation_ledger": REPRESENTATION_LEDGER,
    "terminology_ledger": TERMINOLOGY_LEDGER,
    "phase_barrier_note": (
        "Designed teach-first: the teaching draft (postgresql-tutorial-fable-xhigh-v0."
        "teaching-draft.md) was frozen before the corpus was opened; every post-freeze "
        "change is logged there with the evidence that forced it."
    ),
}


def main() -> None:
    OUT.write_text(
        json.dumps(SOURCE_MAP, indent=2, ensure_ascii=False) + "\n", encoding="utf-8"
    )
    print(f"wrote {OUT}")


if __name__ == "__main__":
    main()
