import { multipleChoice, validateLessonSpec, written } from './af-course-helpers.mjs';

const lines = (...parts) => parts.join('\n');

export const writeCapstoneLessons = [
  validateLessonSpec({
    id: 'pg-sql-target-data-changes',
    title: 'Guard an UPDATE with WHERE',
    summary: 'Write and trace an UPDATE whose single WHERE condition changes exactly the supplied row set.',
    tags: ['postgresql', 'sql', 'update', 'data-change'],
    kp: {
      id: 'pg-sql-target-data-changes-core',
      title: 'UPDATE assigns new values only to rows whose WHERE guard is true',
      exposition: lines(
        '`UPDATE` changes values in rows that already exist. Read its three roles in order: `UPDATE` names the target table, `SET` names each replacement value or expression, and `WHERE` selects the rows that receive those assignments.',
        '',
        'Treat the `WHERE` condition as a **guard**. Evaluate it against every source row first. Rows for which it is true receive the `SET` assignment; every other row keeps its previous values. The row itself remains in the table.',
        '',
        'For an exact-target exercise, the prompt states its data guarantee directly: every listed ID value is present, and no two rows share one. Equality on the supplied ID can therefore target at most one row in that bounded case. This is a fact about the supplied rows, not a schema-design rule the learner must infer.',
        '',
        'The boundary is serious: omitting `WHERE` updates every row in the table. PostgreSQL does not infer the row you intended. Before accepting a change, trace the guard over the supplied rows and calculate each selected row\'s new value. The worked example supplies a concrete table state, identifier, and date so that this trace has evidence not already resolved here.'
      ),
      examples: [
        lines(
          'Hypothetical `loans(loan_id text, returned_on date)` contains `(L417, null)`, `(L418, 2026-07-10)`, and `(L419, null)`. All listed loan IDs are present, and no two rows share one. The statement',
          '',
          '```sql',
          'UPDATE loans',
          "SET returned_on = DATE '2026-07-13'",
          "WHERE loan_id = 'L417';",
          '```',
          '',
          'makes the guard true only for L417. The resulting rows are `(L417, 2026-07-13)`, `(L418, 2026-07-10)`, and `(L419, null)`.'
        ),
        lines(
          'Hypothetical `stock(sku, quantity)` contains `(A1, 8)`, `(B2, 4)`, and `(C3, 8)`. `UPDATE stock SET quantity = quantity + 3 WHERE quantity = 8;` selects A1 and C3 because the single condition is true for both. Their quantities become 11; B2 remains 4. A guard may match several rows, but its target set must match the request.'
        ),
        lines(
          'Hypothetical `notices(notice_id text, archived boolean)` has three rows; all notice IDs are present, and no two rows share one. `UPDATE notices SET archived = true;` has no guard, so all three rows become archived. If the request named only notice N8, the repair is `UPDATE notices SET archived = true WHERE notice_id = \'N8\';`.'
        ),
      ],
      problems: [
        written(
          'pg-sql-target-data-changes-construct-key',
          'Hypothetical table `loans(loan_id text, returned_on date)` contains a still-open row with loan ID L205; every loan ID is present, and no two rows share one. Write one PostgreSQL UPDATE that sets only that row\'s `returned_on` using the supplied exact SQL tokens `DATE \'2026-08-04\'` and `\'L205\'`.',
          'The response must update loans, assign the supplied date token to returned_on, and use the single guard `loan_id = \'L205\'`. The rubric assesses UPDATE targeting and clause composition, not literal spelling. Equivalent whitespace and reversed literal/equality order are acceptable.',
          "UPDATE loans SET returned_on = DATE '2026-08-04' WHERE loan_id = 'L205';"
        ),
        written(
          'pg-sql-target-data-changes-trace-expression',
          'Hypothetical `meters(meter_id, reading)` contains `(M1, 12)`, `(M2, 7)`, and `(M3, 12)`. Trace `UPDATE meters SET reading = reading + 5 WHERE reading = 12;` and list all three resulting rows.',
          'The answer must change M1 and M3 from 12 to 17, leave M2 at 7, and explain that the single WHERE condition is true for the two rows initially reading 12.',
          '(M1, 17), (M2, 7), and (M3, 17). M1 and M3 satisfy the guard; M2 does not.'
        ),
        written(
          'pg-sql-target-data-changes-repair-missing-where',
          'Hypothetical `tickets(ticket_id text, status text)` contains 40 rows; every ticket ID is present, and no two rows share one. The request is “close ticket T9 only,” and the supplied exact ID token is `\'T9\'`, but the proposed SQL is `UPDATE tickets SET status = \'closed\';`. Diagnose the effect and write the repaired statement with one condition.',
          'The response must state that the proposed statement changes all 40 rows and repair it with `WHERE ticket_id = \'T9\'`. It must preserve the ticket row rather than describe deletion.',
          "Without WHERE, all 40 tickets become closed. Use: UPDATE tickets SET status = 'closed' WHERE ticket_id = 'T9';"
        ),
        multipleChoice(
          'pg-sql-target-data-changes-choose-id-guard',
          'Hypothetical `devices(device_id text, label text, active boolean)` contains two devices labeled `pump`; every device ID is present, and no two rows share one. The request names device ID D7. Which statement changes only the intended row?',
          [
            "UPDATE devices SET active = false WHERE device_id = 'D7';",
            "UPDATE devices SET active = false WHERE label = 'pump';",
            'UPDATE devices SET active = false;',
            "UPDATE devices WHERE device_id = 'D7' SET active = false;",
          ],
          0,
          'Under the supplied data guarantee, ID equality selects at most D7. The repeated label selects two rows, the unguarded form selects all rows, and SET must precede WHERE.'
        ),
        written(
          'pg-sql-target-data-changes-review-date-cutoff',
          'During delayed review, hypothetical `coupons(coupon_id, expires_on date, state text)` contains C1 expiring 2026-09-01, C2 expiring 2026-09-02, and C3 expiring 2026-08-20. Trace `UPDATE coupons SET state = \'expired\' WHERE expires_on < \'2026-09-01\';` and identify every changed coupon and the equality-boundary coupon that stays unchanged.',
          'The answer must change C3 only. C1 is equal to the strict cutoff and therefore does not satisfy `<`; C2 is later. It must not infer any additional condition.',
          'C3 changes to expired. C1 stays unchanged because its date equals, rather than precedes, the cutoff; C2 is later and also stays unchanged.',
          true
        ),
        written(
          'pg-sql-target-data-changes-review-repair-description',
          'During delayed review, hypothetical `members(member_id text, member_name text, tier text)` contains `(M4, Sam, bronze)` and `(M8, Sam, silver)`; both IDs are present and differ. A request uses the supplied SQL tokens `\'gold\'` and `\'M8\'` to change only M8, but a draft says `UPDATE members SET tier = \'gold\' WHERE member_name = \'Sam\';`. Explain the draft\'s target set and write a single-condition repair.',
          'The answer must say the repeated name targets both rows and replace that guard with equality on member_id using the supplied `\'M8\'` token. The rubric assesses the target repair, not literal spelling. Equivalent SQL formatting is accepted.',
          "The name guard matches M4 and M8. Use UPDATE members SET tier = 'gold' WHERE member_id = 'M8';",
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-filter-rows'],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:24; course-sources/tutorial-sql.md:14; PostgreSQL 18 §2.8 “Updates”; https://www.postgresql.org/docs/18/tutorial-update.html#TUTORIAL-UPDATE',
        source_atom: 'UPDATE changes existing rows, SET expressions provide replacement values, WHERE restricts the selected rows, and a later SELECT can inspect the new state.',
        source_role: 'direct',
        verdict: 'supported-after-revision',
        conditions: 'This successor is narrowed to guarded UPDATE only; DELETE has an independently assessed sibling.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 §6.2 “Updating Data”; https://www.postgresql.org/docs/18/dml-update.html#DML-UPDATE',
        source_atom: 'An UPDATE can affect an individual row, a subset, or all rows, and omitting WHERE updates all rows.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Exact-target problems separately stipulate that every listed ID is present and no two supplied rows share one.',
      },
      {
        source_anchor: 'PostgreSQL 18 §2.5 WHERE semantics synthesized with §2.8 UPDATE and the constructed examples; https://www.postgresql.org/docs/18/tutorial-select.html#TUTORIAL-SELECT',
        source_atom: 'The Boolean row-selection rule already used by SELECT can be applied before SET to trace exactly which hypothetical rows change.',
        source_role: 'synthesis',
        verdict: 'supported',
        conditions: 'All schemas, rows, dates, and operational requests in the lesson are explicitly hypothetical.',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.2.7 “Constants of Other Types”; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-GENERIC',
        source_atom: 'A typed date constant can be written as DATE followed by a quoted string, as in the exact DATE tokens supplied by the construction task.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Learners receive the complete date and text literal tokens; the assessed target is UPDATE targeting, not literal construction.',
      },
    ],
    representation: {
      relationship: 'A single WHERE predicate partitions supplied rows into changed and unchanged sets, after which SET transforms only the selected values.',
      decision: 'Use fenced SQL plus before/after row ledgers; those exact symbols and values are clearer than a separate image for one predicate and one assignment.',
      learner_action: 'Evaluate the guard for every row, then calculate the assignment only for true rows.',
      text_alternative: 'Every example explicitly lists the original rows, the selected set, and all resulting rows.',
      source_anchor: 'PostgreSQL 18 §2.8 and §6.2; https://www.postgresql.org/docs/18/tutorial-update.html#TUTORIAL-UPDATE',
      reason: 'Exact SQL and before/after row ledgers expose a one-predicate target set more precisely than an additional image.',
    },
    terms: [
      {
        term: 'guard',
        first_use: 'Knowledge-point title; defined in the second exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as the UPDATE WHERE condition evaluated before assignments to determine the affected row set.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-atomic-transactions',
    title: 'Keep Related Updates in One Transaction',
    summary: 'Place two guarded updates between BEGIN and exactly one terminal command so they are kept or canceled as one unit.',
    tags: ['postgresql', 'sql', 'transaction', 'atomicity', 'update'],
    kp: {
      id: 'pg-sql-atomic-transactions-core',
      title: 'A transaction finishes as one kept or canceled unit',
      exposition: lines(
        'A **transaction** bundles related statements into one unit. `BEGIN;` opens that unit. Statements run after it are **tentative** until one terminal command ends the transaction.',
        '',
        '```sql',
        'BEGIN;',
        '',
        'UPDATE bins SET quantity = quantity - 1',
        "WHERE bin_id = 'A';",
        '',
        'UPDATE bins SET quantity = quantity + 1',
        "WHERE bin_id = 'B';",
        '',
        'COMMIT;',
        '```',
        '',
        '`COMMIT;` keeps every statement in the open transaction. `ROLLBACK;` instead cancels every statement in that open transaction, including an earlier update that ran successfully. Execute exactly one of those terminal commands.',
        '',
        'The placement of the boundary matters. A `COMMIT;` between two related updates creates two transaction outcomes, so a later `ROLLBACK;` cannot undo the already committed first update. Keeping both writes inside one open block provides **atomicity**: the block is kept completely or canceled completely.',
        '',
        'Atomicity does not make a wrong `WHERE` correct or prove that the tentative values satisfy a business rule. This lesson controls the unit boundary; the next lesson verifies affected-row counts and tentative keyed values before choosing the finish.'
      ),
      examples: [
        lines(
          'Bounded hypothetical rows use present bin IDs that no two rows share. Bin A starts at 5 and bin B starts at 2. `BEGIN;`, the guarded subtraction from A, the guarded addition to B, and `COMMIT;` form one transaction. The committed result is A=4 and B=3 because COMMIT keeps both updates.'
        ),
        lines(
          'Bounded hypothetical rows use present tray IDs that no two rows share. T1 starts at 9 and T2 starts at 4. Inside one block, an update changes T1 to 7 and a second changes T2 to 6. `ROLLBACK;` cancels the whole open block, so the committed state remains T1=9 and T2=4. It does not keep the first tentative value.'
        ),
      ],
      problems: [
        written(
          'pg-sql-atomic-transactions-construct-success',
          'Bounded hypothetical `shelves(shelf_id text, item_count integer)` starts S1=8 and S2=3; both IDs are present and differ, and the supplied outcome is known to be valid. Wrap these supplied statements in one committed transaction: `UPDATE shelves SET item_count = item_count - 2 WHERE shelf_id = \'S1\';` and `UPDATE shelves SET item_count = item_count + 2 WHERE shelf_id = \'S2\';`.',
          'The response must put BEGIN before both supplied guarded updates, keep both updates in the same open block, and execute COMMIT as the only terminal command. The rubric assesses the transaction boundary, not SQL literal spelling. Equivalent whitespace is accepted.',
          "BEGIN;\nUPDATE shelves SET item_count = item_count - 2 WHERE shelf_id = 'S1';\nUPDATE shelves SET item_count = item_count + 2 WHERE shelf_id = 'S2';\nCOMMIT;"
        ),
        written(
          'pg-sql-atomic-transactions-trace-rollback',
          'Bounded hypothetical `crates(crate_id text, quantity integer)` starts C1=9 and C2=4; both IDs are present and differ. Trace this complete block and state the committed quantities: `BEGIN; UPDATE crates SET quantity = 5 WHERE crate_id = \'C1\'; UPDATE crates SET quantity = 8 WHERE crate_id = \'C2\'; ROLLBACK;`.',
          'The answer must give C1=9 and C2=4 and explain that ROLLBACK cancels both updates in the still-open transaction, not just the second update.',
          'The committed state is C1=9 and C2=4. Both assignments were tentative in the same open transaction, so ROLLBACK canceled both.'
        ),
        written(
          'pg-sql-atomic-transactions-repair-split-boundary',
          'Bounded hypothetical rows P1 and P2 have present, different IDs and must both change to `ready` as one unit. A draft runs `BEGIN; UPDATE pairs SET value = \'ready\' WHERE pair_id = \'P1\'; COMMIT; BEGIN; UPDATE pairs SET value = \'ready\' WHERE pair_id = \'P2\'; COMMIT;`. Diagnose the atomicity defect and rewrite the block after the first BEGIN so both supplied updates share one terminal command.',
          'The response must explain that the middle COMMIT splits the related updates into separate outcomes, then place both guarded updates between one BEGIN and one final COMMIT. It must preserve both supplied ID conditions.',
          "The middle COMMIT makes P1 permanent before P2 runs, so the pair is not atomic. Use:\nBEGIN;\nUPDATE pairs SET value = 'ready' WHERE pair_id = 'P1';\nUPDATE pairs SET value = 'ready' WHERE pair_id = 'P2';\nCOMMIT;"
        ),
        multipleChoice(
          'pg-sql-atomic-transactions-one-finish',
          'A bounded hypothetical transaction contains two related guarded updates. The supplied decision is to cancel the whole still-open unit. Which ending obeys that decision?',
          [
            'Execute ROLLBACK once, which cancels both updates in the open transaction',
            'Execute COMMIT and then ROLLBACK, which cancels the already committed updates',
            'Execute ROLLBACK after the first update, then run the second update outside a transaction',
            'Omit a terminal command because two UPDATE statements automatically cancel each other',
          ],
          0,
          'ROLLBACK is the one terminal command that cancels every statement in the still-open unit. A later rollback cannot undo an earlier commit.'
        ),
        written(
          'pg-sql-atomic-transactions-review-order-cards',
          'During delayed review, bounded hypothetical tanks T7 and T8 have present, different IDs and require two supplied guarded updates to be kept together. Put these statement cards in a valid execution order and state why your order is atomic: `COMMIT;`, `UPDATE tanks SET liters = liters + 6 WHERE tank_id = \'T8\';`, `BEGIN;`, `UPDATE tanks SET liters = liters - 6 WHERE tank_id = \'T7\';`.',
          'The answer must put BEGIN first, both updates before the sole COMMIT, and explain that no terminal boundary separates the related writes. The order of the two supplied updates may be reversed because this bounded case declares them independent within the unit.',
          "BEGIN;\nUPDATE tanks SET liters = liters - 6 WHERE tank_id = 'T7';\nUPDATE tanks SET liters = liters + 6 WHERE tank_id = 'T8';\nCOMMIT;\nBoth writes occur before the one terminal boundary, so they are kept as one unit.",
          true
        ),
        written(
          'pg-sql-atomic-transactions-review-commit-boundary',
          'During delayed review, bounded hypothetical counter X starts at 5, and the prompt guarantees exactly one row has ID X. Transaction one runs `BEGIN; UPDATE counters SET value = value + 1 WHERE counter_id = \'X\'; COMMIT;`. Transaction two then runs `BEGIN; UPDATE counters SET value = value + 10 WHERE counter_id = \'X\'; ROLLBACK;`. Compute the final committed value and explain which boundary controls each update.',
          'The answer must give X=6. It must explain that the first COMMIT keeps the +1 and the later ROLLBACK cancels only the +10 in the second transaction; rollback cannot cross an earlier committed boundary.',
          'X finishes at 6. The first COMMIT keeps 5+1. The second ROLLBACK cancels only its own tentative +10 and cannot undo the first transaction.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-target-data-changes'],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:30; PostgreSQL 18 §3.4 “Transactions”, atomicity and BEGIN/COMMIT/ROLLBACK paragraphs; https://www.postgresql.org/docs/18/tutorial-transactions.html#TUTORIAL-TRANSACTIONS',
        source_atom: 'A transaction bundles multiple steps into one all-or-nothing operation; BEGIN and COMMIT delimit a kept block, while ROLLBACK cancels all updates made so far in the block.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §3.4 transaction-boundary rules synthesized with the constructed two-update cases; https://www.postgresql.org/docs/18/tutorial-transactions.html#TUTORIAL-TRANSACTIONS',
        source_atom: 'Placing two related UPDATE statements after one BEGIN and before one terminal command lets the constructed pair be kept by COMMIT or canceled by ROLLBACK as one unit.',
        source_role: 'synthesis',
        verdict: 'supported-with-conditions',
        conditions: 'The cases are bounded and supply valid guarded updates; atomicity is not presented as proof that their targets or values are correct.',
      },
    ],
    representation: {
      relationship: 'One BEGIN and one terminal boundary enclose both related updates, while a terminal command placed between them splits the intended unit.',
      decision: 'Use short fenced SQL blocks and statement-order cards because exact boundary placement is clearer in executable order than in an additional image.',
      learner_action: 'Mark the BEGIN-to-terminal span and verify that both related writes fall inside it.',
      text_alternative: 'The exposition, examples, and problems show the complete statement order and compute committed state after each terminal command.',
      source_anchor: 'PostgreSQL 18 §3.4; https://www.postgresql.org/docs/18/tutorial-transactions.html#TUTORIAL-TRANSACTIONS',
      reason: 'The target is literal SQL boundary placement; a diagram would duplicate the same four-line sequence less precisely.',
    },
    terms: [
      {
        term: 'transaction',
        first_use: 'Lesson title; defined in the opening exposition sentence',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as several statements bundled into one all-or-nothing unit; PostgreSQL 18 §3.4.',
      },
      {
        term: 'tentative',
        first_use: 'Opening exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as statements in the still-open unit that have not yet been kept by COMMIT.',
      },
      {
        term: 'atomicity',
        first_use: 'Third exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as keeping or canceling the complete unit rather than preserving only part of it; PostgreSQL 18 §3.4.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-verify-tentative-changes',
    title: 'Verify Tentative Changes Before Finishing',
    summary: 'Compare write command tags with keyed in-transaction state, then choose COMMIT only for the supplied valid outcome.',
    tags: ['postgresql', 'sql', 'transaction', 'verification', 'update'],
    kp: {
      id: 'pg-sql-verify-tentative-changes-core',
      title: 'A verification gate compares affected-row counts with keyed tentative values',
      exposition: lines(
        'Inside an open transaction, PostgreSQL reports an UPDATE **command tag** such as `UPDATE 1`. Its number is the affected-row count. `UPDATE 0` is not itself an SQL error, so a statement can run successfully yet miss a required row.',
        '',
        'A keyed `SELECT` in the same transaction sees changes made earlier by that transaction. Use those queries to inspect the tentative values before any terminal command:',
        '',
        '```sql',
        "SELECT bin_id, quantity FROM bins WHERE bin_id = 'A';",
        "SELECT bin_id, quantity FROM bins WHERE bin_id = 'B';",
        '```',
        '',
        'Counts and values answer different questions. A command tag establishes how many rows changed; it does not prove which row changed or whether the new value is correct. A keyed query establishes the observed tentative value; it does not replace the affected-row count.',
        '',
        'For each bounded two-update case, pass all four parts of the **verification gate**:',
        '',
        '1. the first command changed the required number of rows;',
        '2. the second command changed the required number of rows;',
        '3. the first keyed row has its required tentative value;',
        '4. the second keyed row has its required tentative value.',
        '',
        'Execute `COMMIT;` only when all supplied checks pass. Otherwise execute `ROLLBACK;`. The checks must occur while the decision is still reversible, and exactly one terminal command follows.'
      ),
      examples: [
        lines(
          'Bounded hypothetical bins have present IDs that no two rows share and start A=5 and B=2. Trace the diagram after two guarded updates run inside BEGIN. Tags are `UPDATE 1` and `UPDATE 1`; keyed checks show A=4 and B=3, exactly the supplied requirement. Both counts and both values pass, so `COMMIT;` is the one terminal command.'
        ),
        lines(
          'In a bounded hypothetical, bucket A is the only row with ID A and starts at 10, while required bucket B is absent. Inside the open transaction, the A subtraction reports `UPDATE 1` and the B addition reports `UPDATE 0`. Keyed checks show tentative A=7 and no B row. The required two-sided result failed, so `ROLLBACK;` restores committed A=10.'
        ),
        lines(
          'Bounded hypothetical accounts have present IDs that no two rows share and start A=50, B=20, and C=10. A draft subtracts 5 from A but accidentally adds 5 to C. Both tags are `UPDATE 1`, yet the required keyed checks show A=45 and B=20 instead of B=25. Cardinalities pass while identity does not, so `ROLLBACK;` cancels both tentative updates.'
        ),
      ],
      problems: [
        written(
          'pg-sql-verify-tentative-changes-write-checks',
          'Bounded hypothetical `shelves(shelf_id text, item_count integer)` starts S1=8 and S2=3 with no competing changes; both IDs are present and differ. Inside an open transaction, supplied guarded updates subtract 2 from S1 and add 2 to S2; both tags are `UPDATE 1`. Write keyed SELECT checks using the supplied exact ID tokens `\'S1\'` and `\'S2\'` before the finish. The supplied check results are S1=6 and S2=5, exactly the required state. Name the single terminal command.',
          'The response must query both supplied IDs before finishing, accept one combined SELECT with an IN condition or two equality checks, and choose COMMIT only because both counts and both keyed values pass. The rubric does not assess literal spelling.',
          "SELECT shelf_id, item_count FROM shelves WHERE shelf_id = 'S1';\nSELECT shelf_id, item_count FROM shelves WHERE shelf_id = 'S2';\nBoth tags are 1 and the keyed values are S1=6 and S2=5, so execute COMMIT;"
        ),
        written(
          'pg-sql-verify-tentative-changes-rollback-zero',
          'In a bounded hypothetical, inventory slots D1 and D2 have present, different IDs and start D1=9 and D2=4. The required outcome is D1=6 and D2=7. Inside BEGIN, a draft first guards nonexistent D9 instead of D1 and reports `UPDATE 0`; its second update correctly adds 3 to D2 and reports `UPDATE 1`. Keyed checks show tentative D1=9 and D2=7. Choose exactly one terminal command and state both committed values afterward.',
          'The answer must choose ROLLBACK, use the first zero count and unchanged D1=9 as the failed evidence, and restore the successful-but-partial D2 change so the committed state is D1=9 and D2=4.',
          'Execute ROLLBACK;. The first tag and D1 check show that the required subtraction never happened. Rolling back also cancels the otherwise successful D2 update, leaving committed D1=9 and D2=4.'
        ),
        written(
          'pg-sql-verify-tentative-changes-repair-early-finish',
          'Bounded hypothetical table `pairs(pair_id text, value text)` has rows P1 and P2 with present, different IDs; both must become `ready`. A draft runs both guarded updates inside BEGIN and immediately executes COMMIT; only afterward does it query P1 and P2. Rewrite only the verification-and-finish tail using the supplied exact ID tokens `\'P1\'` and `\'P2\'` so the two keyed checks occur while the choice remains reversible. Show the two terminal commands as alternatives, not commands to execute sequentially.',
          'The response must put keyed SELECT checks for P1 and P2 before a conditional choice between COMMIT and ROLLBACK. It must explain that checks after COMMIT cannot choose the outcome of the already completed transaction.',
          "SELECT pair_id, value FROM pairs WHERE pair_id = 'P1';\nSELECT pair_id, value FROM pairs WHERE pair_id = 'P2';\n-- If both command counts and both values pass, execute COMMIT; otherwise execute ROLLBACK;. Do not run both.\nChecks performed after COMMIT cannot change the outcome because COMMIT has already ended and kept the transaction."
        ),
        multipleChoice(
          'pg-sql-verify-tentative-changes-wrong-guard',
          'Bounded hypothetical storage tanks have present IDs that no two rows share and start T4=30, T5=10, and T9=5. The supplied rule requires T4=26 and T5=14. Inside BEGIN, a draft accidentally subtracts 4 from T9, then correctly adds 4 to T5; both statements report `UPDATE 1`. Keyed checks show T4=30 and T5=14. Which terminal action is justified?',
          [
            'ROLLBACK, because successful counts do not repair the wrong target and the required T4 state failed',
            'COMMIT, because two UPDATE 1 tags prove the intended tanks changed',
            'COMMIT and then ROLLBACK, so PostgreSQL can compare both outcomes',
            'No terminal command, because two successful tags automatically finish BEGIN',
          ],
          0,
          'Both statements matched a row, but T4 staying at 30 exposes the wrong first target. ROLLBACK is the one valid finish for this supplied invariant.'
        ),
        written(
          'pg-sql-verify-tentative-changes-review-ledger',
          'During delayed review, bounded table `reservoirs(reservoir_id text, liters integer)` uses present IDs that no two rows share and requires R7=24 and R8=21. Inside BEGIN, the evidence ledger currently reads: first tag `UPDATE 1`; second tag `UPDATE 1`; keyed R7 row `(R7, 24)`; keyed R8 row `NOT CHECKED`. Is COMMIT justified yet? Write the missing keyed SQL check using the supplied exact ID token `\'R8\'`. The supplied result of that check is `(R8, 21)`; then name the single justified terminal command.',
          'The answer must reject COMMIT while one gate cell is unobserved, query R8 by the supplied ID, and then choose COMMIT after the supplied R8=21 result completes all four passing checks. The rubric does not assess literal spelling.',
          "COMMIT is not justified while R8 is unverified. Run SELECT reservoir_id, liters FROM reservoirs WHERE reservoir_id = 'R8';. The supplied R8=21 result completes the gate, so execute COMMIT;",
          true
        ),
        written(
          'pg-sql-verify-tentative-changes-review-wrong-value',
          'Bounded hypothetical counters have present IDs that no two rows share and start X=14 and Y=9. Inside BEGIN, two guarded updates each report `UPDATE 1`. The supplied requirement is X=12 and Y=11, but keyed checks show tentative X=12 and Y=10 because the second assignment added only 1. Choose exactly one terminal command and compute committed X and Y afterward.',
          'The answer must choose ROLLBACK despite both counts being one, identify Y=10 as the failed value check, and restore committed X=14 and Y=9.',
          'Execute ROLLBACK;. Both cardinalities pass, but keyed Y=10 fails the required Y=11 value. The rollback restores committed X=14 and Y=9.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-atomic-transactions'],
    },
    visual: {
      type: 'flow',
      id: 'postgresql-atomic-transaction-flow',
      title: 'Verification gate inside one transaction',
      subtitle: 'Counts and keyed values must agree before exactly one finish',
      eyebrow: 'TENTATIVE-STATE TRACE',
      accent: '#3468c0',
      caption: 'Trace two command counts and two keyed tentative rows before choosing COMMIT or ROLLBACK.',
      alt: 'A six-stage verification flow inside an open transaction. Read the first update count, read the second update count, query the first supplied ID, query the second supplied ID, compare all four observations with the required state, then execute exactly one finish: COMMIT only when every check passes or ROLLBACK otherwise.',
      stages: [
        { heading: 'First tag', body: 'Read the first affected-row count.' },
        { heading: 'Second tag', body: 'Read the second affected-row count.' },
        { heading: 'First key', body: 'Inspect its tentative row value.' },
        { heading: 'Second key', body: 'Inspect its tentative row value.' },
        { heading: 'Compare rule', body: 'Require all four checks to pass.' },
        { heading: 'Finish once', body: 'COMMIT if valid; otherwise ROLLBACK.' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 UPDATE “Outputs”; https://www.postgresql.org/docs/18/sql-update.html#SQL-UPDATE',
        source_atom: 'Successful UPDATE reports an UPDATE count, and count zero means no rows were updated but is not itself an error.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'A count proves affected-row cardinality, not that the intended key or resulting value was correct.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 §13.2.1 “Read Committed Isolation Level”; https://www.postgresql.org/docs/18/transaction-iso.html#XACT-READ-COMMITTED',
        source_atom: 'A SELECT sees effects of previous updates executed inside its own transaction even before those updates are committed.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The lesson uses this only for in-block verification and makes no broad concurrency-safety claim.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:30; PostgreSQL 18 §3.4 “Transactions”; https://www.postgresql.org/docs/18/tutorial-transactions.html#TUTORIAL-TRANSACTIONS',
        source_atom: 'COMMIT keeps all changes in the open transaction, while ROLLBACK cancels the changes made so far.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 transaction-control, UPDATE-output, and own-visibility rules synthesized with bounded hypothetical two-row invariants; https://www.postgresql.org/docs/18/tutorial-transactions.html#TUTORIAL-TRANSACTIONS; https://www.postgresql.org/docs/18/sql-update.html#SQL-UPDATE; https://www.postgresql.org/docs/18/transaction-iso.html#XACT-READ-COMMITTED',
        source_atom: 'Given supplied required counts and values, the learner can compare affected-row counts with keyed tentative state before choosing COMMIT for a fully valid outcome or ROLLBACK otherwise.',
        source_role: 'synthesis',
        verdict: 'supported-with-conditions',
        conditions: 'Every case supplies the bounded guarantee that listed IDs are present and no two rows share one, plus starting state, required tentative state, command tags, keyed observations, and absence of competing changes when that assumption matters.',
      },
    ],
    representation: {
      relationship: 'Two command counts and two keyed tentative values pass through one four-part verification gate before a mutually exclusive finish.',
      decision: 'Use a six-stage flow because the learner must preserve the order and distinct evidentiary roles of counts, keyed values, comparison, and finish.',
      learner_action: 'Trace the four observations, mark the first failed or missing gate cell, and choose one finish only after the comparison.',
      text_alternative: 'The exposition numbers all four checks; every example enumerates both tags, both keyed records, and the justified terminal outcome.',
      source_anchor: 'PostgreSQL 18 §3.4 plus UPDATE Outputs and §13.2.1 own-transaction visibility',
    },
    terms: [
      {
        term: 'command tag',
        first_use: 'Lesson summary; defined in the opening exposition sentence',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as PostgreSQL command output whose UPDATE number reports affected rows; PostgreSQL 18 UPDATE Outputs.',
      },
      {
        term: 'verification gate',
        first_use: 'Knowledge-point title; defined in the paragraph before the numbered checks',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined by two required affected-row counts and two required keyed tentative values that must all pass before COMMIT.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-delete-rows',
    title: 'Remove Only the Intended Rows',
    summary: 'Write and trace a DELETE whose single WHERE condition removes exactly the supplied row set.',
    tags: ['postgresql', 'sql', 'delete', 'data-change'],
    kp: {
      id: 'pg-sql-delete-rows-core',
      title: 'DELETE removes every row whose WHERE guard is true',
      exposition: lines(
        '`DELETE FROM table_name WHERE condition;` removes existing rows for which its `WHERE` condition is true. Rows for which the condition is false or unknown remain, and the table itself stays available:',
        '',
        '```sql',
        'DELETE FROM reservations',
        "WHERE reservation_id = 'R12';",
        '```',
        '',
        'Trace a deletion by separating the original rows into a removed set and a survivor set. Each exact-target case states its data guarantee directly: every listed ID value is present, and no two rows share one. Equality on that supplied ID can therefore target at most one row in the bounded case. A repeated value, such as `state = \'canceled\'`, can remove several rows when that is the stated request.',
        '',
        'An omitted qualification is the dangerous boundary: `DELETE FROM reservations;` removes every row and leaves an empty table. PostgreSQL does not request confirmation. The command does not remove the table definition; it removes the rows.'
      ),
      examples: [
        lines(
          'Hypothetical `reservations(reservation_id text, state text)` contains `(R10, held)`, `(R11, canceled)`, and `(R12, held)`; all IDs are present and differ. `DELETE FROM reservations WHERE reservation_id = \'R12\';` removes R12 only. R10 and R11 survive, and the `reservations` table still exists.'
        ),
        lines(
          'Hypothetical `imports(batch_id, state)` contains `(B1, accepted)`, `(B2, rejected)`, and `(B3, rejected)`. `DELETE FROM imports WHERE state = \'rejected\';` removes B2 and B3 because the one condition is true for both. B1 is the only survivor.'
        ),
        lines(
          'Hypothetical `scratch_rows(scratch_id text, note text)` contains five rows whose present IDs do not repeat. `DELETE FROM scratch_rows;` has no qualification, so all five rows are removed without a confirmation step. If only row S3 was erroneous, the repair needs `WHERE scratch_id = \'S3\'`.'
        ),
      ],
      problems: [
        written(
          'pg-sql-delete-rows-construct-key',
          'Hypothetical table `maintenance_notes(note_id text, note text)` contains one erroneous row with note ID N44; every note ID is present, and no two rows share one. Write one PostgreSQL DELETE that removes only N44 using the supplied exact ID token `\'N44\'` in a single WHERE condition.',
          'The response must use `DELETE FROM maintenance_notes` with `WHERE note_id = \'N44\'`. The rubric assesses DELETE targeting and clause composition, not literal spelling. Equivalent whitespace and reversed equality operands are acceptable.',
          "DELETE FROM maintenance_notes WHERE note_id = 'N44';"
        ),
        written(
          'pg-sql-delete-rows-trace-survivors',
          'Hypothetical `alerts(alert_id, severity)` contains `(A1, low)`, `(A2, high)`, `(A3, low)`, and `(A4, medium)`. Trace `DELETE FROM alerts WHERE severity = \'low\';` and list the survivor rows.',
          'The answer must remove A1 and A3 and list `(A2, high)` and `(A4, medium)` as survivors. Any survivor order is acceptable.',
          '(A2, high) and (A4, medium) survive; A1 and A3 are removed.'
        ),
        written(
          'pg-sql-delete-rows-repair-unqualified',
          'Hypothetical `sessions(session_id text, expired boolean)` has 300 rows whose present IDs do not repeat. The request removes session S8 only, using supplied exact ID token `\'S8\'`, but a draft says `DELETE FROM sessions;`. State the draft\'s effect and write the repaired statement with one condition.',
          'The response must say the draft removes all 300 rows without confirmation and repair it with `WHERE session_id = \'S8\'`.',
          "The draft removes every row. Use DELETE FROM sessions WHERE session_id = 'S8';"
        ),
        multipleChoice(
          'pg-sql-delete-rows-table-boundary',
          'Hypothetical table `queue` contains six rows. What is the exact result of successful `DELETE FROM queue;` in PostgreSQL?',
          [
            'All six rows are removed, the table remains empty, and no confirmation is requested',
            'The table definition is removed together with all six rows',
            'Only rows whose values are null are removed',
            'PostgreSQL pauses and asks which row should be removed',
          ],
          0,
          'An unqualified DELETE removes all rows without confirmation but leaves a valid empty table.'
        ),
        written(
          'pg-sql-delete-rows-review-date-boundary',
          'During delayed review, hypothetical `exports(export_id, created_on date)` contains E1 on 2026-01-01, E2 on 2025-12-31, and E3 on 2026-01-02. Trace `DELETE FROM exports WHERE created_on < \'2026-01-01\';` and list both the removed and surviving IDs.',
          'The answer must remove E2 only. E1 survives because equality does not satisfy the strict `<` condition, and E3 is later.',
          'E2 is removed. E1 and E3 survive.',
          true
        ),
        written(
          'pg-sql-delete-rows-review-id-repair',
          'During delayed review, hypothetical `drafts(draft_id text, title text)` contains `(D2, Plan)`, `(D5, Plan)`, and `(D7, Notes)`; all IDs are present and differ. A request removes D5 only using supplied exact ID token `\'D5\'`, but a proposal uses `WHERE title = \'Plan\'`. Explain the proposal\'s effect and write a single-condition repair.',
          'The answer must say both D2 and D5 match the repeated title and replace the guard with equality on draft_id using the supplied `\'D5\'` token.',
          "The proposal removes D2 and D5. Use DELETE FROM drafts WHERE draft_id = 'D5';",
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-filter-rows'],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:25; course-sources/tutorial-sql.md:15; PostgreSQL 18 §2.9 “Deletions”; https://www.postgresql.org/docs/18/tutorial-delete.html#TUTORIAL-DELETE',
        source_atom: 'DELETE removes rows selected by its WHERE qualification; without a qualification it removes every row, leaves the table empty, and requests no confirmation.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 DELETE, Description and condition parameter; https://www.postgresql.org/docs/18/sql-delete.html#SQL-DELETE',
        source_atom: 'Only rows for which the Boolean DELETE condition is true are removed, and the table remains valid when all rows are deleted.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §2.9 governing deletion rule synthesized with constructed row ledgers; https://www.postgresql.org/docs/18/tutorial-delete.html#TUTORIAL-DELETE; https://www.postgresql.org/docs/18/sql-delete.html#SQL-DELETE',
        source_atom: 'The generic qualification rule can be used to partition hypothetical rows into removed and survivor sets.',
        source_role: 'synthesis',
        verdict: 'supported',
        conditions: 'All schemas, records, dates, and deletion requests are explicitly hypothetical.',
      },
    ],
    representation: {
      relationship: 'A single WHERE predicate partitions original rows into a removed set and a survivor set; an omitted predicate makes the removed set the whole table.',
      decision: 'Use literal DELETE code and exact before/after row lists because removal membership is clearer there than in a decorative image.',
      learner_action: 'Evaluate the condition for each original row and enumerate every survivor before accepting the statement.',
      text_alternative: 'Each example names every original row or row count, the removed set, and the survivor set.',
      source_anchor: 'PostgreSQL 18 §2.9; https://www.postgresql.org/docs/18/tutorial-delete.html#TUTORIAL-DELETE',
      reason: 'Literal DELETE code and exact survivor ledgers show a one-predicate partition more precisely than an additional image.',
    },
    terms: [
      {
        term: 'qualification',
        first_use: 'Final exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'Used as the source term for the DELETE WHERE condition that restricts removal; PostgreSQL 18 §2.9.',
      },
      {
        term: 'survivor set',
        first_use: 'Second exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as the original rows whose DELETE condition is not true and which therefore remain.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-report-capstone',
    title: 'Build a Deterministic Overdue-Loans Report',
    summary: 'Join, filter, group, threshold, rank, and limit supplied loan data into an actionable overdue-member report.',
    tags: ['postgresql', 'sql', 'capstone', 'report', 'join', 'aggregate', 'top-n'],
    kp: {
      id: 'pg-sql-report-capstone-core',
      title: 'A trustworthy top-N report preserves every query-stage condition',
      exposition: lines(
        'This capstone combines earlier query moves into one operational answer. Every case guarantees that each member ID is present and no two member rows share one, every loan matches exactly one member, and `returned_on` is null only while a loan remains open. For a supplied cutoff, an **overdue loan** must satisfy both conditions:',
        '',
        '1. `returned_on IS NULL` — it is still open.',
        '2. `due_on < cutoff` — its due date is strictly earlier than the cutoff. Equality is not overdue.',
        '',
        'A report for up to three members with at least two overdue loans has this shape:',
        '',
        '```sql',
        'SELECT m.member_name,',
        '       count(*) AS overdue_loan_count',
        'FROM members AS m',
        'JOIN loans AS l',
        '  ON l.member_id = m.member_id',
        'WHERE l.returned_on IS NULL',
        "  AND l.due_on < DATE '2026-07-01'",
        'GROUP BY m.member_id, m.member_name',
        'HAVING count(*) >= 2',
        'ORDER BY overdue_loan_count DESC, m.member_id ASC',
        'LIMIT 3;',
        '```',
        '',
        'Trace the query as a pipeline. The join creates member-loan rows. `WHERE` removes returned, on-cutoff, and later loans before counting. `GROUP BY` keeps distinct member identities separate even when two members share a name. `HAVING` keeps only groups meeting the count threshold. `ORDER BY` ranks larger counts first, then the supplied nonrepeating member ID makes equal counts deterministic. `LIMIT` returns no more than the requested number; it can return fewer when fewer groups qualify.',
        '',
        'Each clause protects a different part of the question. A correct join cannot compensate for a missing open-loan test, and a correct count cannot compensate for an incomplete tie order.'
      ),
      examples: [
        lines(
          'Hypothetical members have present, nonrepeating IDs `(M1, Aria)`, `(M2, Bo)`, `(M3, Cy)`, `(M4, Dee)`, and `(M5, Eli)`. Before cutoff `2026-07-01`, M1 has three open overdue loans, M2 has two, and M3 has two. M4 has one open loan due exactly on the cutoff, and M5 has an earlier loan whose `returned_on` is present.',
          '',
          'Tracing the diagram: JOIN pairs each loan with its member; WHERE leaves counts M1=3, M2=2, M3=2; GROUP BY forms one group per ID and name; HAVING keeps all three; ORDER BY places M1 first and resolves the M2/M3 tie by ID; LIMIT 3 returns `(Aria, 3)`, `(Bo, 2)`, `(Cy, 2)`.'
        ),
        lines(
          'Hypothetical members have present IDs that no two rows share. `(P2, Robin)` and `(P4, Robin)` each have two open loans due before cutoff `2026-11-15`; member P9 has only one. Grouping by both ID and name produces separate P2 and P4 groups rather than one merged “Robin” group of four. With `HAVING count(*) >= 2`, `ORDER BY count(*) DESC, member_id ASC`, and `LIMIT 5`, the report returns only two qualifying rows—P2 first and P4 second—even though the limit is five.'
        ),
      ],
      problems: [
        written(
          'pg-sql-report-capstone-construct-readers',
          'Hypothetical schema: `readers(reader_id text, reader_name text)` and `borrows(borrow_id text, reader_id text, due_on date, returned_on date)`. Reader IDs are present and no two reader rows share one; every borrow matches exactly one reader; null returned_on means still open. Write one PostgreSQL query that returns `reader_name` and `overdue_count` for up to four readers with at least three open overdue borrows. Use this explicit clause pipeline: equality JOIN, two-condition WHERE, identity-safe GROUP BY, aggregate HAVING, deterministic ORDER BY, then LIMIT. Rank larger counts first, break equal counts by reader_id ascending, and use the supplied exact cutoff token `DATE \'2026-08-01\'`.',
          'The query must join on reader_id; use `returned_on IS NULL AND due_on < DATE \'2026-08-01\'` in WHERE; group by reader_id and reader_name; use `HAVING count(*) >= 3`; alias the count as overdue_count; order by overdue_count DESC then reader_id ASC; and use LIMIT 4. The rubric assesses the query pipeline, not literal spelling. Equivalent aliases and ordering by `count(*) DESC` are accepted.',
          "SELECT r.reader_name, count(*) AS overdue_count\nFROM readers AS r\nJOIN borrows AS b ON b.reader_id = r.reader_id\nWHERE b.returned_on IS NULL AND b.due_on < DATE '2026-08-01'\nGROUP BY r.reader_id, r.reader_name\nHAVING count(*) >= 3\nORDER BY overdue_count DESC, r.reader_id ASC\nLIMIT 4;"
        ),
        written(
          'pg-sql-report-capstone-repair-stages',
          'Hypothetical customer IDs are present and no two customer rows share one, and every rental matches one customer. Tables are `customers(customer_id, customer_name)` and `rentals(rental_id, customer_id, due_on, returned_on)`, where null returned_on means open. The required report is up to two customers with at least two overdue open rentals before the supplied exact cutoff token `DATE \'2026-09-01\'`, ranked by count descending and customer_id ascending. Repair this query completely: `SELECT c.customer_name, count(*) AS overdue_count FROM customers c JOIN rentals r ON r.customer_id = c.customer_id WHERE r.due_on < DATE \'2026-09-01\' GROUP BY c.customer_name HAVING r.returned_on IS NULL AND count(*) >= 2 ORDER BY overdue_count DESC LIMIT 2;`',
          'The corrected query must keep the existing equality join, move `r.returned_on IS NULL` into WHERE alongside the supplied strict due-date condition, group by both customer_id and customer_name, keep the aggregate threshold in HAVING, add customer_id ASC as a tie-breaker, and retain LIMIT 2. The rubric does not assess literal spelling.',
          "SELECT c.customer_name, count(*) AS overdue_count\nFROM customers AS c\nJOIN rentals AS r ON r.customer_id = c.customer_id\nWHERE r.returned_on IS NULL AND r.due_on < DATE '2026-09-01'\nGROUP BY c.customer_id, c.customer_name\nHAVING count(*) >= 2\nORDER BY overdue_count DESC, c.customer_id ASC\nLIMIT 2;"
        ),
        written(
          'pg-sql-report-capstone-trace-same-name',
          'Hypothetical agents have present IDs that no two rows share: `(A2, Noor)`, `(A5, Noor)`, `(A7, Paz)`, and `(A9, Quinn)`. Each case matches one agent. Before cutoff `2026-10-01`: A2 has two open earlier cases; A5 has two open earlier cases plus one open case due exactly on the cutoff; A7 has one open earlier case and one earlier returned case; A9 has three open earlier cases. For a query that joins agents/cases, filters `closed_on IS NULL AND due_on < cutoff`, groups by agent_id and name, keeps `count(*) >= 2`, orders count DESC then agent_id ASC, and limits to 2, give the ordered displayed `(agent_name, overdue_count)` rows and identify the IDs behind them.',
          'The answer must compute qualifying counts A2=2, A5=2, and A9=3; exclude A7; return `(Quinn, 3)` from A9 first and `(Noor, 2)` from A2 second because A2 wins the ID tie under LIMIT 2. It must not merge A2 and A5 merely because they share a name.',
          'The qualifying counts are A2=2, A5=2, and A9=3; A7 has only one open earlier case and is excluded. The output is (Quinn, 3) from A9, then (Noor, 2) from A2. A5 falls after A2 on the supplied ID tie-break and beyond LIMIT 2.'
        ),
        multipleChoice(
          'pg-sql-report-capstone-select-complete-query',
          'Hypothetical `teams(team_id text, team_name text)` and `requests(request_id text, team_id text, due_on date, completed_on date)` have present team IDs that no two team rows share and one matching team per request; null completed_on means open. Which query returns up to three teams with at least two open requests due before the supplied exact cutoff token `DATE \'2026-12-01\'`, ranked by count descending and then team_id ascending?',
          [
            "SELECT t.team_name, count(*) AS n FROM teams t JOIN requests r ON r.team_id=t.team_id WHERE r.completed_on IS NULL AND r.due_on<DATE '2026-12-01' GROUP BY t.team_id,t.team_name HAVING count(*)>=2 ORDER BY n DESC,t.team_id ASC LIMIT 3;",
            "SELECT t.team_name, count(*) AS n FROM teams t JOIN requests r ON r.team_id=t.team_id WHERE count(*)>=2 AND r.due_on<DATE '2026-12-01' GROUP BY t.team_id,t.team_name ORDER BY n DESC,t.team_id ASC LIMIT 3;",
            "SELECT t.team_name, count(*) AS n FROM teams t JOIN requests r ON r.team_id=t.team_id WHERE r.completed_on IS NULL OR r.due_on<DATE '2026-12-01' GROUP BY t.team_name HAVING count(*)>=2 ORDER BY n DESC LIMIT 3;",
            "SELECT t.team_name, count(*) AS n FROM teams t JOIN requests r ON r.team_id=t.team_id WHERE r.completed_on IS NULL AND r.due_on<DATE '2026-12-01' GROUP BY t.team_id,t.team_name HAVING count(*)>=2 LIMIT 3;",
          ],
          0,
          'The query with the two-condition WHERE, identity-safe GROUP BY, HAVING threshold, two-key ORDER BY, and LIMIT preserves the complete required pipeline.'
        ),
        written(
          'pg-sql-report-capstone-review-stage-cards',
          'During delayed review, hypothetical `owners(owner_id text, owner_name text)` and `jobs(job_id text, owner_id text, due_on date, completed_on date)` have present owner IDs that no two owner rows share and one owner match per job; null completed_on means open. The report needs up to two owners with at least two open jobs due before the supplied exact cutoff token `DATE \'2027-01-10\'`. These clause cards are out of order, and the GROUP BY card is incomplete: `LIMIT 2`; `HAVING count(*) >= 2`; `GROUP BY o.owner_name`; `WHERE j.completed_on IS NULL AND j.due_on < DATE \'2027-01-10\'`; `ORDER BY late_count DESC, o.owner_id ASC`; `FROM owners o JOIN jobs j ON j.owner_id = o.owner_id`; `SELECT o.owner_name, count(*) AS late_count`. Reorder the cards into one PostgreSQL query and repair identity-safe grouping.',
          'The answer must order SELECT, FROM/JOIN, WHERE, GROUP BY, HAVING, ORDER BY, and LIMIT; repair GROUP BY to include owner_id and owner_name; preserve both overdue row conditions, the threshold, the supplied ID tie-break, and LIMIT 2. The rubric does not assess literal spelling.',
          "SELECT o.owner_name, count(*) AS late_count\nFROM owners AS o\nJOIN jobs AS j ON j.owner_id = o.owner_id\nWHERE j.completed_on IS NULL AND j.due_on < DATE '2027-01-10'\nGROUP BY o.owner_id, o.owner_name\nHAVING count(*) >= 2\nORDER BY late_count DESC, o.owner_id ASC\nLIMIT 2;",
          true
        ),
        written(
          'pg-sql-report-capstone-review-up-to-limit',
          'During delayed review, hypothetical clinicians have present IDs that no two rows share: `(C1, Ivo)`, `(C2, Jae)`, and `(C3, Kim)`; every visit row matches one clinician. Before cutoff `2027-02-01`, C1 and C2 each have two unresolved earlier visits. C3 has one unresolved earlier visit, one resolved earlier visit, and one unresolved visit due exactly on the cutoff. A report joins clinicians/visits, filters `resolved_on IS NULL AND due_on < cutoff`, groups by ID and name, keeps counts at least 2, orders count DESC then clinician_id ASC, and uses LIMIT 4. Give the ordered output and explain why it has fewer than four rows.',
          'The answer must return `(Ivo, 2)` then `(Jae, 2)`, use C1 before C2 for the tie, exclude all nonqualifying C3 rows correctly, and explain that LIMIT 4 is a maximum rather than a promise of four qualifying groups.',
          '(Ivo, 2), then (Jae, 2). C3 has only one unresolved visit strictly before the cutoff, so only two groups qualify; LIMIT 4 returns both and no invented rows.',
          true
        ),
      ],
      keyPrerequisites: [
        'pg-sql-inner-join',
        'pg-sql-filter-groups',
        'pg-sql-combine-predicates',
        'pg-sql-top-n',
      ],
    },
    visual: {
      type: 'flow',
      id: 'postgresql-overdue-report-pipeline',
      title: 'Overdue report: protect every stage',
      subtitle: 'Each clause transforms the intermediate rows needed by the next decision',
      eyebrow: 'QUERY PIPELINE',
      accent: '#6b4cc2',
      caption: 'Trace joined loan rows through the two-part overdue filter, grouped threshold, complete tie order, and final limit.',
      alt: 'A six-stage overdue report flow. JOIN pairs loans and members. WHERE keeps rows with no return date and a due date before the cutoff. GROUP BY forms one group per member ID and name. HAVING keeps groups meeting the count threshold. ORDER BY sorts count descending and supplied nonrepeating member ID ascending. LIMIT returns up to the requested number.',
      stages: [
        { heading: 'JOIN', body: 'Pair each loan with its matching member.' },
        { heading: 'WHERE', body: 'Keep open rows due before the cutoff.' },
        { heading: 'GROUP BY', body: 'Form one group per member ID and name.' },
        { heading: 'HAVING', body: 'Keep groups meeting the count threshold.' },
        { heading: 'ORDER BY', body: 'Rank count down, then supplied ID up.' },
        { heading: 'LIMIT', body: 'Return up to the requested number.' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:21-23; course-sources/tutorial-sql.md:11-13; PostgreSQL 18 §§2.5-2.7; https://www.postgresql.org/docs/18/tutorial-select.html#TUTORIAL-SELECT; https://www.postgresql.org/docs/18/tutorial-join.html#TUTORIAL-JOIN; https://www.postgresql.org/docs/18/tutorial-agg.html#TUTORIAL-AGG',
        source_atom: 'SELECT and WHERE shape rows, an explicit equality join combines matching table rows, GROUP BY produces per-key summaries, and HAVING filters completed groups after aggregation.',
        source_role: 'synthesis',
        verdict: 'supported-with-conditions',
        conditions: 'Every prompt supplies member IDs that are present and do not repeat plus exactly one member match per loan, so count(*) counts loans rather than duplicated join matches.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 §9.2 “Comparison Functions and Operators”; https://www.postgresql.org/docs/18/functions-comparison.html#FUNCTIONS-COMPARISON',
        source_atom: 'IS NULL tests whether a value is null, and ordinary less-than comparison supplies the strict due-date boundary.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The hypothetical schema defines a null return date as still open and every task supplies the cutoff date.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 §7.2.3 “The GROUP BY and HAVING Clauses”; https://www.postgresql.org/docs/18/queries-table-expressions.html#QUERIES-GROUP',
        source_atom: 'Grouped selected columns must have one value per group; grouping by both identity and label keeps distinct identities separate and makes the selected label valid.',
        source_role: 'direct',
        verdict: 'supported-after-revision',
        conditions: 'The capstone uses the beginner-explicit `GROUP BY id, name` form rather than relying on PostgreSQL functional-dependency inference.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 §§7.5-7.6; https://www.postgresql.org/docs/18/queries-order.html#QUERIES-ORDER; https://www.postgresql.org/docs/18/queries-limit.html#QUERIES-LIMIT',
        source_atom: 'Later ORDER BY expressions resolve earlier ties; LIMIT returns no more than its count and needs a fully determined order for a predictable subset.',
        source_role: 'direct',
        verdict: 'supported-after-revision',
        conditions: 'Every task uses descending aggregate count plus an ascending supplied ID that is present and does not repeat, and describes LIMIT as “up to N,” not exactly N.',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.2.7 “Constants of Other Types”; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-GENERIC',
        source_atom: 'A typed date constant can be written as DATE followed by a quoted string, matching the complete cutoff tokens supplied in query-construction tasks.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Learners receive every complete cutoff token; the assessed target is query-stage composition rather than literal construction.',
      },
      {
        source_anchor: 'PostgreSQL 18 query-stage rules synthesized with the hypothetical community-report invariant; https://www.postgresql.org/docs/18/tutorial-select.html#TUTORIAL-SELECT; https://www.postgresql.org/docs/18/tutorial-join.html#TUTORIAL-JOIN; https://www.postgresql.org/docs/18/tutorial-agg.html#TUTORIAL-AGG; https://www.postgresql.org/docs/18/queries-order.html#QUERIES-ORDER; https://www.postgresql.org/docs/18/queries-limit.html#QUERIES-LIMIT',
        source_atom: 'The grounded clauses can be composed to rank constructed identities by counts of rows satisfying both supplied overdue conditions.',
        source_role: 'synthesis',
        verdict: 'supported',
        conditions: 'The operational schemas, names, rows, thresholds, and cutoffs are explicitly hypothetical or supplied within each problem.',
      },
    ],
    representation: {
      relationship: 'Joined rows pass through a two-part row filter, identity grouping, aggregate threshold, completely specified ranking, and maximum-row cutoff.',
      decision: 'Use a six-stage data-flow visual because an omitted or misplaced clause changes a specific intermediate relation.',
      learner_action: 'Predict the intermediate rows or groups at each card and locate the first stage where a broken report diverges.',
      text_alternative: 'The exposition numbers both overdue conditions and describes every JOIN-through-LIMIT transformation; examples enumerate input counts and ordered outputs.',
      source_anchor: 'PostgreSQL 18 §§2.5-2.7 and §§7.2.3, 7.5, 7.6',
    },
    terms: [
      {
        term: 'overdue loan',
        first_use: 'Lesson title; defined in the opening exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined for each supplied scenario as returned_on IS NULL together with due_on strictly earlier than the supplied cutoff.',
      },
      {
        term: 'cutoff',
        first_use: 'Opening exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'A prompt-supplied comparison date; the numbered rule explicitly excludes equality.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-safe-change-capstone',
    title: 'Pass the Safe-Change Verification Gate',
    summary: 'Update one still-open keyed loan, insert its explicit audit row, verify both tentative records, and choose one transaction outcome.',
    tags: ['postgresql', 'sql', 'capstone', 'transaction', 'update', 'insert', 'verification'],
    kp: {
      id: 'pg-sql-safe-change-capstone-core',
      title: 'Commit only a verified return transaction',
      exposition: lines(
        'The final workflow records one return in two related places: it closes the existing loan row and adds an **audit row**, a new event record describing that return. Every case guarantees that its loan and event IDs are present where stated and no two listed rows share an ID, supplies one intended loan that begins open and an unused event ID, and gives a bounded single-scenario invariant. It makes no general claim about production concurrency.',
        '',
        '```sql',
        'BEGIN;',
        '',
        'UPDATE loans',
        "SET returned_on = DATE '2026-07-13'",
        "WHERE loan_id = 'L417'",
        '  AND returned_on IS NULL;',
        '',
        'INSERT INTO return_events (event_id, loan_id, returned_on)',
        "VALUES ('E900', 'L417', DATE '2026-07-13');",
        '',
        'SELECT loan_id, returned_on',
        "FROM loans WHERE loan_id = 'L417';",
        '',
        'SELECT event_id, loan_id, returned_on',
        "FROM return_events WHERE event_id = 'E900';",
        '```',
        '',
        'The update guard checks both identity and still-open state. The explicit insert column list makes each audit value\'s destination visible. Before any terminal command, inspect both command tags—normally `UPDATE 1` and `INSERT 0 1` here—and both keyed tentative rows.',
        '',
        'Those four checks form a **verification gate**:',
        '',
        '1. exactly one still-open loan row was updated;',
        '2. exactly one event row was inserted;',
        '3. the keyed loan now has the supplied return date;',
        '4. the keyed event names that same loan and date.',
        '',
        'Execute `COMMIT;` only when every supplied check passes. Otherwise execute `ROLLBACK;`, which cancels both the update and the insert. A successful SQL statement or correct row count alone is not proof that the two records agree.'
      ),
      examples: [
        lines(
          'Bounded hypothetical start: L417 is the only loan row with that present ID and has `returned_on = null`; event ID E900 is unused; and no other workflow changes these rows. Trace the diagram: BEGIN; guarded update L417; explicit-column insert E900; tags `UPDATE 1` and `INSERT 0 1`; keyed loan `(L417, 2026-07-13)`; keyed event `(E900, L417, 2026-07-13)`. All four checks agree, so the single terminal command is `COMMIT;` and both records become the committed outcome.'
        ),
        lines(
          'Bounded hypothetical start: L620 is the only loan row with that present ID and is open, but a draft update accidentally guards nonexistent L629. The audit insert still adds `(E620, L620, 2026-08-02)` under unused event ID E620. PostgreSQL reports `UPDATE 0` and `INSERT 0 1`; keyed checks show `(L620, null)` and `(E620, L620, 2026-08-02)`. The event claims a return that the loan does not record, so `ROLLBACK;` removes E620 and leaves L620 open.'
        ),
        lines(
          'Bounded hypothetical start: open loans L511 and L512 have present, different IDs, and event ID E902 is unused. The update correctly closes L511 and reports `UPDATE 1`, but the inserted event accidentally names L512 and reports `INSERT 0 1`. Keyed checks show `(L511, 2026-09-04)` and `(E902, L512, 2026-09-04)`. Counts pass but the IDs disagree, so `ROLLBACK;` cancels both tentative records.'
        ),
      ],
      problems: [
        written(
          'pg-sql-safe-change-capstone-construct-return',
          'Bounded hypothetical case with no competing changes: `loans(loan_id text, returned_on date)` contains open loan Q41 as the only row with that ID; `return_events(event_id text, loan_id text, returned_on date)` has no E41 and no two event rows share an ID. Write one PostgreSQL transaction that sets Q41 returned_on only while it is still open, inserts event E41 with an explicit `(event_id, loan_id, returned_on)` column list, and queries both records before finishing. Use the supplied exact SQL tokens `\'Q41\'`, `\'E41\'`, and `DATE \'2026-10-06\'`. The supplied execution reports `UPDATE 1`, `INSERT 0 1`, `(Q41, 2026-10-06)`, and `(E41, Q41, 2026-10-06)`.',
          'The response must include BEGIN; a compound update guard on Q41 and returned_on IS NULL; a one-row explicit-column INSERT for E41; keyed SELECT checks for both records before the end; and COMMIT as the only executed terminal command. The rubric assesses workflow composition and verification, not literal spelling. Equivalent formatting and one SELECT per table with extra displayed columns are acceptable.',
          "BEGIN;\nUPDATE loans SET returned_on = DATE '2026-10-06' WHERE loan_id = 'Q41' AND returned_on IS NULL;\nINSERT INTO return_events (event_id, loan_id, returned_on) VALUES ('E41', 'Q41', DATE '2026-10-06');\nSELECT loan_id, returned_on FROM loans WHERE loan_id = 'Q41';\nSELECT event_id, loan_id, returned_on FROM return_events WHERE event_id = 'E41';\nCOMMIT;"
        ),
        written(
          'pg-sql-safe-change-capstone-rollback-wrong-update-key',
          'Bounded hypothetical case with no competing changes: R70 is the only loan row with that present ID and begins open, while event ID EV70 is unused. Inside BEGIN, a draft runs `UPDATE loans SET returned_on = DATE \'2026-11-03\' WHERE loan_id = \'R79\' AND returned_on IS NULL;`, then explicitly inserts `(EV70, R70, 2026-11-03)` into `(event_id, loan_id, returned_on)`. Supplied tags are `UPDATE 0` and `INSERT 0 1`; keyed in-block checks show `(R70, null)` and `(EV70, R70, 2026-11-03)`. Choose exactly one terminal command, state the committed result, and repair the update guard for a later retry using supplied exact token `\'R70\'`.',
          'The response must choose ROLLBACK, state that R70 remains open and EV70 is absent afterward, and repair the key with the supplied `\'R70\'` token while retaining the already supplied date assignment and `AND returned_on IS NULL`. It must use both tags and both keyed rows as evidence; literal spelling is not assessed.',
          "UPDATE 0 and keyed (R70, null) show that no loan return was recorded; INSERT 0 1 and keyed (EV70, R70, 2026-11-03) show a tentative event that disagrees with the loan state. Run ROLLBACK;, leaving R70 open and no EV70 row. Retry with UPDATE loans SET returned_on = DATE '2026-11-03' WHERE loan_id = 'R70' AND returned_on IS NULL;"
        ),
        written(
          'pg-sql-safe-change-capstone-repair-event-mismatch',
          'Bounded hypothetical case with no competing changes: open loans B12 and B13 have present, different IDs, and event ID EA12 is unused. One transaction updates B12 with `WHERE loan_id = \'B12\' AND returned_on IS NULL`, then runs supplied SQL `INSERT INTO return_events (event_id, loan_id, returned_on) VALUES (\'EA12\', \'B13\', DATE \'2026-12-08\');`. Supplied tags are `UPDATE 1` and `INSERT 0 1`; keyed checks show `(B12, 2026-12-08)` and `(EA12, B13, 2026-12-08)`. Choose one terminal command and give the corrected INSERT for a later retry using supplied replacement token `\'B12\'`.',
          'The answer must choose ROLLBACK because the keyed records name different loans, and replace only the explicit VALUES loan_id with supplied token `\'B12\'` while preserving the supplied event ID, date token, and column order. Literal spelling is not assessed.',
          "Run ROLLBACK;. Retry with INSERT INTO return_events (event_id, loan_id, returned_on) VALUES ('EA12', 'B12', DATE '2026-12-08');"
        ),
        multipleChoice(
          'pg-sql-safe-change-capstone-success-gate',
          'Bounded hypothetical case with no competing changes: H5 is the only loan row with that present ID, and event ID EH5 is unused. Inside BEGIN, the guarded update uses `loan_id = \'H5\' AND returned_on IS NULL`; the explicit INSERT maps `(event_id, loan_id, returned_on)` to `(EH5, H5, 2027-01-09)`. Supplied tags are `UPDATE 1` and `INSERT 0 1`. Keyed checks show `(H5, 2027-01-09)` and `(EH5, H5, 2027-01-09)`. Which single terminal command is justified?',
          [
            'COMMIT, because both cardinalities and both keyed values satisfy the supplied invariant',
            'ROLLBACK, because every multi-statement transaction must be canceled after verification',
            'COMMIT followed by ROLLBACK, so both possible outcomes are recorded',
            'No terminal command, because INSERT automatically commits the preceding UPDATE',
          ],
          0,
          'All four verification checks pass in the supplied bounded case, so COMMIT is the one justified terminal action.'
        ),
        written(
          'pg-sql-safe-change-capstone-review-incomplete-ledger',
          'During delayed review, tables are `rentals(rental_id text, returned_on date)` and `rental_return_audit(audit_id text, rental_id text, returned_on date)`. K88 is the only rental row with that present ID and begins open, while audit ID A88 is unused; no competing workflow changes them. Inside BEGIN, a guarded update and explicit audit insert have run. The verification ledger reads: update tag `UPDATE 1`; insert tag `INSERT 0 1`; keyed rental `(K88, 2027-03-14)`; keyed audit `NOT CHECKED`. A draft proposes COMMIT immediately. Explain why that finish is not yet justified and write the missing keyed SELECT using supplied exact token `\'A88\'`. Its supplied result is `(A88, K88, 2027-03-14)`; then name the one justified terminal command and committed outcome.',
          'The answer must reject COMMIT while the audit value is unobserved, query rental_return_audit by audit_id using supplied token `\'A88\'`, then use the supplied matching audit row with the other three passing checks to choose COMMIT. It must state that both the K88 return and matching A88 audit row become committed; literal spelling is not assessed.',
          "The gate is incomplete because no keyed audit row has been checked. Run SELECT audit_id, rental_id, returned_on FROM rental_return_audit WHERE audit_id = 'A88';. The supplied row matches K88 and the date, so all four checks pass; execute COMMIT;. K88's return and the matching A88 audit row both become committed.",
          true
        ),
        written(
          'pg-sql-safe-change-capstone-review-wrong-date',
          'During delayed review, Z31 is the only loan row with that present ID and begins open, while event ID EZ31 is unused; no competing changes occur. Inside BEGIN, the guarded update correctly matches `loan_id = \'Z31\' AND returned_on IS NULL` but assigns supplied token `DATE \'2027-04-18\'`; the explicit event INSERT records `(EZ31, Z31, 2027-04-19)`. Supplied tags are `UPDATE 1` and `INSERT 0 1`; keyed checks show those two different dates. Choose exactly one terminal command, state the committed outcome after it, and repair only the assignment using supplied required token `DATE \'2027-04-19\'`.',
          'The answer must choose ROLLBACK despite both counts being one, state that Z31 returns to open and EZ31 is absent, and substitute supplied token `DATE \'2027-04-19\'` in the UPDATE assignment while retaining the supplied key-and-NULL guard. Literal spelling is not assessed.',
          "Use ROLLBACK;, restoring Z31 to open and removing tentative EZ31. On retry, set returned_on = DATE '2027-04-19' with the same `loan_id = 'Z31' AND returned_on IS NULL` guard.",
          true
        ),
      ],
      keyPrerequisites: [
        'pg-sql-verify-tentative-changes',
        'pg-sql-insert-rows',
        'pg-sql-combine-predicates',
        'pg-sql-test-null',
      ],
    },
    visual: {
      type: 'flow',
      id: 'postgresql-safe-change-verification-gate',
      title: 'Verify both records before one finish',
      subtitle: 'The loan update and audit insert remain one tentative unit until every supplied check agrees',
      eyebrow: 'VERIFICATION GATE',
      accent: '#18836f',
      caption: 'Read both command counts and both keyed tentative records before choosing COMMIT or ROLLBACK.',
      alt: 'A six-stage safe-change flow. BEGIN opens one unit. A guarded update targets the supplied still-open loan ID. An explicit-column INSERT adds one audit event. The learner checks UPDATE and INSERT command counts. Keyed SELECT queries inspect both tentative records. Exactly one finish follows: COMMIT only when all checks agree, otherwise ROLLBACK.',
      stages: [
        { heading: 'BEGIN', body: 'Open one tentative change unit.' },
        { heading: 'Guarded UPDATE', body: 'Match the supplied open loan ID.' },
        { heading: 'Audit INSERT', body: 'Map one event through explicit columns.' },
        { heading: 'Read both tags', body: 'Require one updated and one inserted row.' },
        { heading: 'Check both rows', body: 'Compare the keyed loan and event values.' },
        { heading: 'Finish once', body: 'COMMIT if all agree; otherwise ROLLBACK.' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:24,30; course-sources/tutorial-sql.md:14; PostgreSQL 18 §§2.8 and 3.4; https://www.postgresql.org/docs/18/tutorial-update.html#TUTORIAL-UPDATE; https://www.postgresql.org/docs/18/tutorial-transactions.html#TUTORIAL-TRANSACTIONS',
        source_atom: 'A WHERE-qualified UPDATE changes selected existing rows, and a transaction can bundle related statements so COMMIT keeps all changes or ROLLBACK cancels them.',
        source_role: 'synthesis',
        verdict: 'supported-with-conditions',
        conditions: 'Atomic completion is taught separately from correct targeting; every case supplies the required business-state check.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:20; course-sources/tutorial-sql.md:10; PostgreSQL 18 §2.4 “Populating a Table With Rows”; https://www.postgresql.org/docs/18/tutorial-populate.html#TUTORIAL-POPULATE',
        source_atom: 'INSERT adds rows, and an explicit column list makes the left-to-right mapping from supplied values to target columns visible.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 UPDATE and INSERT “Outputs”; https://www.postgresql.org/docs/18/sql-update.html#SQL-UPDATE; https://www.postgresql.org/docs/18/sql-insert.html#SQL-INSERT',
        source_atom: 'UPDATE count reports rows updated and permits count zero without an error; INSERT oid count reports rows inserted, with oid zero in PostgreSQL 18.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The workflow expects one-row VALUES inserts and interprets `INSERT 0 1`; command counts are paired with value checks rather than treated as semantic proof.',
      },
      {
        source_anchor: 'course-sources/tutorial.md:7; PostgreSQL 18 §13.2.1 “Read Committed Isolation Level”; https://www.postgresql.org/docs/18/transaction-iso.html#XACT-READ-COMMITTED',
        source_atom: 'Queries in a transaction see effects of previous updates from that same transaction before commit.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'This supports keyed tentative verification only; the lesson expressly excludes a general production-concurrency guarantee.',
      },
      {
        source_anchor: 'PostgreSQL 18 update, insert, transaction, output, and own-visibility rules synthesized with the bounded hypothetical return invariant; https://www.postgresql.org/docs/18/tutorial-update.html#TUTORIAL-UPDATE; https://www.postgresql.org/docs/18/tutorial-populate.html#TUTORIAL-POPULATE; https://www.postgresql.org/docs/18/tutorial-transactions.html#TUTORIAL-TRANSACTIONS; https://www.postgresql.org/docs/18/sql-update.html#SQL-UPDATE; https://www.postgresql.org/docs/18/sql-insert.html#SQL-INSERT; https://www.postgresql.org/docs/18/transaction-iso.html#XACT-READ-COMMITTED',
        source_atom: 'When the prompt defines the required relationship between one loan row and one event row, counts plus keyed tentative values can gate the mutually exclusive COMMIT or ROLLBACK choice.',
        source_role: 'synthesis',
        verdict: 'supported-with-conditions',
        conditions: 'Every problem supplies bounded, nonrepeating IDs, starting state, unused event identity, expected date and relationship, and absence of competing changes.',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.2.7 “Constants of Other Types”; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-GENERIC',
        source_atom: 'A typed date constant can be written as DATE followed by a quoted string, matching the complete date tokens supplied in the safe-change construction and repair tasks.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Learners receive every complete text and date token; the assessed target is workflow composition and verification rather than literal construction.',
      },
    ],
    representation: {
      relationship: 'A guarded update and explicit audit insert remain tentative while two command counts and two keyed records pass through one verification gate.',
      decision: 'Use a six-stage flow because the learner must preserve ordering across two writes, two evidence types, and a mutually exclusive finish.',
      learner_action: 'Trace the intended loan and event through every stage, reject the block at the first failed count or value check, and choose one finish.',
      text_alternative: 'The exposition supplies the complete SQL skeleton, numbers the four checks, and states both terminal outcomes; each example enumerates tags, keyed records, and committed result.',
      source_anchor: 'PostgreSQL 18 §§2.4, 2.8, 3.4; UPDATE/INSERT Outputs; §13.2.1',
    },
    terms: [
      {
        term: 'audit row',
        first_use: 'Lesson summary; defined in the opening exposition sentence',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined immediately as a new event record describing the supplied return.',
      },
      {
        term: 'verification gate',
        first_use: 'Lesson title; defined in the exposition before the numbered checks',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined by the four required command-count and keyed-value checks that must all pass before COMMIT.',
      },
    ],
  }),
];
