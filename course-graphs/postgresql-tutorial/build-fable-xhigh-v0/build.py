#!/usr/bin/env python3
"""Assemble the canonical published Fable xhigh PostgreSQL course graph."""

from __future__ import annotations

import json
from pathlib import Path

from lessons_a import NODES_A
from lessons_b import NODES_B
from lessons_c import NODES_C
from lessons_d import NODES_D
from lessons_e import NODES_E

OUT = (
    Path(__file__).resolve().parent.parent
    / "postgresql-tutorial-fable-xhigh-sol-u-v0.json"
)

NODES = [*NODES_A, *NODES_B, *NODES_C, *NODES_D, *NODES_E]

MEDIA_ASSETS = [
    {
        "id": "fx-orientation-journey",
        "kind": "image",
        "src": "assets-fable-xhigh-v0/orientation-journey.svg",
        "mime_type": "image/svg+xml",
        "alt": "Left: a cluttered spreadsheet grid with mixed-in totals and notes. Middle: the same facts as two clean tables, carts with columns name, home_city, first_day and sales with columns cart, sale_date, flavor, scoops, revenue. Right: three month-end questions, each with an arrow from the table that answers it.",
        "caption": "Same facts, two shapes. Trace each month-end question to the table (or pair of tables) whose columns answer it.",
    },
    {
        "id": "fx-join-matching",
        "kind": "image",
        "src": "assets-fable-xhigh-v0/join-matching.svg",
        "mime_type": "image/svg+xml",
        "alt": "Three first-week sales rows on the left and three carts rows on the right. Arrows pair each sales row's cart value with the carts row having the equal name value: both Bumble sales point to the single Bumble carts row, the Clementine sale points to Clementine's row. Juniper's carts row has no arrow and is marked 'no match: not in output'. Below, the joined output shows each matched pair glued into one wide row.",
        "caption": "The pairing rule ON sales.cart = carts.name, drawn as arrows. Follow each sales row to its match; note the cart no arrow reaches.",
    },
    {
        "id": "fx-left-join-contrast",
        "kind": "image",
        "src": "assets-fable-xhigh-v0/left-join-contrast.svg",
        "mime_type": "image/svg+xml",
        "alt": "Two result tables computed from the same week of data. Top, inner join: only Bumble's two matched rows and Juniper's matched row appear. Bottom, left outer join with carts on the left: the same three matched rows plus one extra row for Clementine whose sale_date and revenue cells are shaded and marked null — no sale known.",
        "caption": "Same data, two joins. Find the row the inner join cannot show, and read its shaded cells as 'unknown', never zero.",
    },
    {
        "id": "fx-group-by-buckets",
        "kind": "image",
        "src": "assets-fable-xhigh-v0/group-by-buckets.svg",
        "mime_type": "image/svg+xml",
        "alt": "Six sales rows flow along arrows into three buckets labeled by cart value: Bumble's bucket holds 143.50 and 98.00, Clementine's holds 42.00 and 178.50, Juniper's holds 115.50 and 52.50. From each bucket one arrow leads to a single output row with the cart name and its sum: 241.50, 220.50, 168.00.",
        "caption": "GROUP BY cart carves six input rows into three buckets; sum(revenue) then runs once per bucket. Trace any row into its bucket and on to its output line.",
    },
    {
        "id": "fx-where-having-pipeline",
        "kind": "image",
        "src": "assets-fable-xhigh-v0/where-having-pipeline.svg",
        "mime_type": "image/svg+xml",
        "alt": "A four-stage pipeline read left to right: WHERE selects input rows (six June rows pass), GROUP BY forms groups (three cart groups), aggregates compute one summary per group (241.50, 220.50, 168.00), HAVING selects among finished group rows (sum greater than 200 keeps Bumble and Clementine, drops Juniper). WHERE is marked 'rows, before aggregation — no aggregates allowed here'; HAVING is marked 'group summaries, after'.",
        "caption": "The fixed order of one grouped query. Locate where a row-level test must act, and where a total-level test first becomes possible.",
    },
    {
        "id": "fx-transaction-window",
        "kind": "image",
        "src": "assets-fable-xhigh-v0/transaction-window.svg",
        "mime_type": "image/svg+xml",
        "alt": "Two timelines. Top, without BEGIN: each statement sits in its own tiny implicit transaction box that commits immediately — each box stamped permanent. Bottom, with BEGIN: one long window opens at BEGIN, holds an UPDATE and a verifying SELECT marked 'provisional, visible only to this session', then forks to two endings: COMMIT (everything since BEGIN becomes permanent and visible to all) or ROLLBACK (everything since BEGIN is canceled).",
        "caption": "Every statement runs in a transaction — the only choice is the window's size. Follow the bottom timeline to both endings before running your next risky change.",
    },
]

KP_MEDIA = {
    "pg-orientation-core": [
        {"asset_id": "fx-orientation-journey", "role": "lesson diagram"}
    ],
    "pg-join-tables-core": [
        {"asset_id": "fx-join-matching", "role": "lesson diagram"}
    ],
    "pg-outer-joins-core": [
        {"asset_id": "fx-left-join-contrast", "role": "lesson diagram"}
    ],
    "pg-group-by-core": [
        {"asset_id": "fx-group-by-buckets", "role": "lesson diagram"}
    ],
    "pg-having-core": [
        {"asset_id": "fx-where-having-pipeline", "role": "lesson diagram"}
    ],
    "pg-safe-changes-core": [
        {"asset_id": "fx-transaction-window", "role": "lesson diagram"}
    ],
}

KP_EXAMPLE_MEDIA = {
    "pg-orientation-core": [
        {
            "example_index": 0,
            "media": [
                {"asset_id": "fx-orientation-journey", "role": "worked example diagram"}
            ],
        },
        {
            "example_index": 2,
            "media": [
                {"asset_id": "fx-orientation-journey", "role": "worked example diagram"}
            ],
        },
    ],
}


def prereq(from_id: str, to_id: str, label: str) -> dict:
    return {
        "from": from_id,
        "to": to_id,
        "kind": "prerequisite",
        "weight": 1,
        "metadata": {"label": label},
    }


def enc(from_id: str, to_id: str, weight: float, label: str) -> dict:
    return {
        "from": from_id,
        "to": to_id,
        "kind": "encompassing",
        "weight": weight,
        "metadata": {"label": label},
    }


def assoc(from_id: str, to_id: str, label: str) -> dict:
    return {
        "from": from_id,
        "to": to_id,
        "kind": "association",
        "weight": 1,
        "metadata": {"label": label},
    }


EDGES = [
    # Prerequisites (each label is the dependency witness from the backward chain).
    prereq("pg-orientation", "pg-define-tables",
           "Declaring a column list means reading records as named columns that each hold one kind of value — the orientation's table-reading capability."),
    prereq("pg-first-session", "pg-define-tables",
           "CREATE TABLE is typed into a live psql session and isn't sent until its terminating semicolon; the session mechanics come first."),
    prereq("pg-define-tables", "pg-insert-rows",
           "Writing VALUES requires matching each value against the target table's declared column order and types."),
    prereq("pg-define-tables", "pg-read-columns",
           "Naming output columns in a select list requires knowing that tables expose named, typed columns."),
    prereq("pg-read-columns", "pg-filter-rows",
           "A filtered question still projects its output columns: WHERE attaches to a SELECT the learner must already write."),
    prereq("pg-read-columns", "pg-sort-results",
           "ORDER BY arranges a projected result list; without a SELECT there is nothing to sort."),
    prereq("pg-read-columns", "pg-deduplicate-results",
           "DISTINCT collapses duplicates of the projected result row, so choosing the select list is the prior step."),
    prereq("pg-filter-rows", "pg-missing-values",
           "Predicting which rows a WHERE keeps is exactly the skill that null comparisons disrupt."),
    prereq("pg-insert-rows", "pg-missing-values",
           "Where nulls come from: recognizing that a named-column INSERT's omitted column leaves the value unrecorded requires the named-column form."),
    prereq("pg-filter-rows", "pg-join-tables",
           "The join's pairing rule is a comparison condition — the older join spelling literally writes it in the WHERE clause."),
    prereq("pg-filter-rows", "pg-aggregate-functions",
           "Aggregate questions restrict their input rows first (June's total, one cart's average); WHERE runs before the aggregate."),
    prereq("pg-insert-rows", "pg-update-rows",
           "SET's right-hand values use the same typed, single-quoted literal syntax as VALUES."),
    prereq("pg-filter-rows", "pg-update-rows",
           "The WHERE that scopes an UPDATE is the row-targeting skill; a mistargeted predicate rewrites the wrong rows."),
    prereq("pg-filter-rows", "pg-delete-rows",
           "Choosing which rows are removed is a predicate, and the audition SELECT is a filter."),
    prereq("pg-join-tables", "pg-outer-joins",
           "Reading a left join's output requires first identifying which rows are ordinary matched pairs."),
    prereq("pg-missing-values", "pg-outer-joins",
           "The preserved rows' filled-in columns are null and must be read as unknown and tested with IS NULL."),
    prereq("pg-aggregate-functions", "pg-aggregate-subqueries",
           "The subquery computes an aggregate, and understanding why the outer WHERE refuses to hold one motivates the whole shape."),
    prereq("pg-aggregate-functions", "pg-group-by",
           "Each group's summary value is computed by an aggregate the learner must already command."),
    prereq("pg-group-by", "pg-having",
           "HAVING's condition tests per-group summaries, which exist only after grouping and aggregation."),
    prereq("pg-update-rows", "pg-safe-changes",
           "The guarded change verified inside the transaction window is an UPDATE."),
    prereq("pg-delete-rows", "pg-safe-changes",
           "The rehearsed rollback save is a DELETE whose WHERE proved too broad on inspection."),
    prereq("pg-deduplicate-results", "pg-month-end-report",
           "The report's flavor list is a DISTINCT projection."),
    prereq("pg-sort-results", "pg-month-end-report",
           "Report lists are presented in a deliberate order with ORDER BY."),
    prereq("pg-group-by", "pg-month-end-report",
           "Revenue per cart — the report's centerpiece — is a per-group summary."),
    prereq("pg-join-tables", "pg-month-end-report",
           "Attaching each sale's home town requires pairing rows across the two tables."),
    prereq("pg-aggregate-subqueries", "pg-month-end-report",
           "The best-single-sale line compares rows against a computed maximum benchmark."),
    # Associations (related, non-gating).
    assoc("pg-deduplicate-results", "pg-group-by",
          "Both collapse many rows — DISTINCT to unique result rows, GROUP BY to per-group summaries; learners often reach for one when the question wants the other."),
    assoc("pg-update-rows", "pg-delete-rows",
          "Both are predicate-targeted writes sharing the audition-SELECT habit; neither is needed to learn the other."),
    # Encompassing edges (review credit), derived from the authored problem banks.
    enc("pg-insert-rows", "pg-define-tables", 0.7,
        "Most INSERT problems read a declared schema to match values against columns and types (nursery, sightings, refills banks)."),
    enc("pg-filter-rows", "pg-read-columns", 0.9,
        "Every filtering problem also projects a select list over the supplied table."),
    enc("pg-sort-results", "pg-read-columns", 0.8,
        "Sorting problems project result lists before arranging them; several also use expression select lists."),
    enc("pg-deduplicate-results", "pg-read-columns", 0.8,
        "DISTINCT problems all hinge on choosing the projected row that defines what counts as a duplicate."),
    enc("pg-missing-values", "pg-filter-rows", 0.8,
        "Null problems evaluate WHERE conditions row by row (seedlings, couriers, blood-drive banks)."),
    enc("pg-join-tables", "pg-filter-rows", 0.6,
        "Join problems evaluate the ON comparison per row and several add WHERE restrictions on top (vet, hives banks)."),
    enc("pg-outer-joins", "pg-join-tables", 0.8,
        "Every outer-join problem also reads the matched pairs an inner join would produce (guides, routes, flu-shot banks)."),
    enc("pg-outer-joins", "pg-missing-values", 0.7,
        "Outer-join problems interpret null-filled columns and apply IS NULL absence tests (feeding, volunteers banks)."),
    enc("pg-aggregate-functions", "pg-filter-rows", 0.8,
        "Aggregate problems filter input rows with WHERE before summarizing (tips, gates, gusts banks)."),
    enc("pg-aggregate-subqueries", "pg-aggregate-functions", 1.0,
        "Every subquery problem computes an aggregate benchmark — max, min, or avg — inside the subquery."),
    enc("pg-group-by", "pg-aggregate-functions", 1.0,
        "Every grouped problem computes sum, count, or max per group."),
    enc("pg-having", "pg-group-by", 1.0,
        "Every HAVING problem builds groups and per-group aggregates before filtering them."),
    enc("pg-update-rows", "pg-filter-rows", 0.8,
        "Update problems target rows with WHERE predicates and audition them under SELECT (meter, roster, badges banks)."),
    enc("pg-update-rows", "pg-insert-rows", 0.4,
        "SET clauses reuse typed literal syntax — quoted text and dates, bare numbers (badges, fares banks)."),
    enc("pg-delete-rows", "pg-filter-rows", 0.8,
        "Delete problems choose victims by predicate and audition the WHERE first (trials, wind, nests banks)."),
    enc("pg-safe-changes", "pg-update-rows", 0.7,
        "Transaction problems wrap and verify UPDATEs (ritual, kits, remorse banks)."),
    enc("pg-safe-changes", "pg-delete-rows", 0.5,
        "The rollback-save and Friday-sessions problems guard DELETE statements."),
    enc("pg-month-end-report", "pg-filter-rows", 0.8,
        "Nearly every capstone query scopes its rows with date-window or value predicates."),
    enc("pg-month-end-report", "pg-group-by", 0.7,
        "The per-horse, per-crew, and per-booth report lines are grouped sums (stable, harbor, fair banks)."),
    enc("pg-month-end-report", "pg-aggregate-subqueries", 0.6,
        "The largest-sale report lines compute benchmark subqueries with scoped bounds (harbor, fair banks)."),
    enc("pg-month-end-report", "pg-join-tables", 0.5,
        "The with-its-home-port and row-label report lines join the two tables (harbor, fair banks)."),
    enc("pg-month-end-report", "pg-deduplicate-results", 0.5,
        "The once-each rider and pastry-type lines are DISTINCT projections."),
    enc("pg-month-end-report", "pg-sort-results", 0.4,
        "The alphabetized rider list orders its output; other capstone lines leave order unspecified."),
]

COURSE = {
    "id": "postgresql-tutorial-fable-xhigh-v0",
    "title": "Your Own Numbers: PostgreSQL from Zero",
    "description": (
        "Stop asking someone else for your own numbers. Starting from spreadsheet "
        "instincts and a terminal, you build and load a small PostgreSQL database, "
        "then answer real business questions with SQL — choosing rows, sorting and "
        "de-duplicating, joining two tables, summarizing with aggregates and GROUP BY "
        "— and finally repair bad data safely inside a transaction. Taught through one "
        "running story: a three-cart ice-cream fleet's month-end report. Deliberately "
        "deferred: views, constraints, indexes, window functions, and administration."
    ),
    "source": (
        "course-sources/tutorial.md and course-sources/tutorial-sql.md — navigation "
        "indexes into the PostgreSQL tutorial (Part I and Chapter 2). Claims are "
        "grounded against the version-pinned PostgreSQL 18 pages those indexes link "
        "to (§§1.2–1.4, 2.1–2.9, 3.4) plus three narrowly required reference "
        "sections (§7.5 Sorting Rows, §9.2 Comparison Functions and Operators, and "
        "the UPDATE reference page); see the companion source map."
    ),
    "media_assets": MEDIA_ASSETS,
    "nodes": NODES,
    "edges": EDGES,
    "inter_course_edges": [],
}


def main() -> None:
    for node_obj in NODES:
        for kp_obj in node_obj["knowledge_points"]:
            if kp_obj["id"] in KP_MEDIA:
                kp_obj["media"] = KP_MEDIA[kp_obj["id"]]
            if kp_obj["id"] in KP_EXAMPLE_MEDIA:
                kp_obj["example_media"] = KP_EXAMPLE_MEDIA[kp_obj["id"]]
    OUT.write_text(json.dumps(COURSE, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"wrote {OUT}")


if __name__ == "__main__":
    main()
