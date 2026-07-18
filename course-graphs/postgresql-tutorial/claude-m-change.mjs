import { multipleChoice, validateLessonSpec, written } from './af-course-helpers.mjs';

const lines = (...parts) => parts.join('\n');

export const claudeChangeLessons = [
  validateLessonSpec({
    id: 'cpg-update-guard',
    title: 'Target an UPDATE with a Row Condition',
    summary: 'Use SET plus a supplied WHERE condition to change exactly the rows selected by that condition.',
    tags: ['postgresql', 'update', 'data-change'],
    kp: {
      id: 'cpg-update-guard-core',
      title: 'UPDATE assigns new values to rows selected by WHERE',
      exposition: lines(
        '`UPDATE` changes existing rows. It names the table, `SET` gives each replacement value or expression, and `WHERE` supplies the condition selecting recipient rows. Trace that condition against the supplied table state before predicting the result.',
        '',
        'A condition can combine identity and state. In the bounded course cases, the prompt tells you when IDs are present and unique; adding a required state such as `status = \'open\'` prevents a row in another state from satisfying the guard. After an update, a `SELECT` can inspect the new table state.'
      ),
      examples: [
        lines(
          'Rows are `(L7, open)`, `(L8, returned)`, and `(L9, open)`, with unique IDs. The statement',
          '',
          '```sql',
          "UPDATE loans SET status = 'returned'",
          "WHERE loan_id = 'L7' AND status = 'open';",
          '```',
          '',
          'selects only L7. The resulting statuses are returned, returned, open for L7, L8, L9.'
        ),
        lines(
          'Inventory rows `(A, 8)`, `(B, 4)`, `(C, 8)` are updated with `SET quantity = quantity - 1 WHERE quantity = 8`. A and C both satisfy the condition and become 7; B remains 4. A condition need not select exactly one row unless the supplied data makes it unique.'
        ),
      ],
      problems: [
        written(
          'cpg-update-acq-one-loan',
          'Table `loans(loan_id, status)` contains unique IDs, and L12 is currently open. Using exact supplied tokens `\'L12\'` and `\'returned\'`, write an UPDATE that changes L12 only while its status equals supplied token `\'open\'`.',
          'The answer must update loans, set status to returned, and use a compound WHERE condition matching loan_id L12 and status open. Equivalent condition order is accepted.',
          "UPDATE loans SET status = 'returned' WHERE loan_id = 'L12' AND status = 'open';"
        ),
        multipleChoice(
          'cpg-update-acq-trace',
          'Rows `(1, 5)`, `(2, 8)`, `(3, 5)` are `(item_id, quantity)`. What results from `UPDATE items SET quantity = quantity + 2 WHERE quantity = 5`?',
          ['(1,7), (2,8), (3,7)', '(1,7), (2,10), (3,7)', '(1,5), (2,10), (3,5)', '(1,2), (2,2), (3,2)'],
          0,
          'Rows 1 and 3 satisfy the supplied condition and apply the expression to their existing quantity; row 2 does not.'
        ),
        written(
          'cpg-update-acq-state-guard',
          'Unique loan L20 already has status `returned`. Trace `UPDATE loans SET status = \'returned\' WHERE loan_id = \'L20\' AND status = \'open\';` and state why no row changes.',
          'The response must evaluate the compound condition as false because L20 is not open and state that its returned status remains unchanged.',
          'The ID test is true, but the open-state test is false, so the compound guard selects no row and L20 remains returned.'
        ),
        multipleChoice(
          'cpg-update-acq-inspect',
          'After a targeted UPDATE, which statement can inspect the new state of the relevant rows?',
          ['SELECT the relevant rows', 'CREATE the table again', 'Quit the client without querying', 'Rename the database'],
          0,
          'A SELECT over the relevant rows displays their state after the update.'
        ),
        written(
          'cpg-update-review-readings',
          'During delayed review, `readings(reading_id, value)` contains `(R1,10)`, `(R2,15)`, `(R3,10)`. Trace `UPDATE readings SET value = value - 3 WHERE value = 10;` and list all resulting rows.',
          'The answer must change R1 and R3 to 7 and leave R2 at 15, explaining selection by the original value 10.',
          '(R1,7), (R2,15), and (R3,7). R1 and R3 satisfy the condition; R2 does not.',
          true
        ),
        multipleChoice(
          'cpg-update-review-identity',
          'A bounded table has unique device IDs D1 and D2, both labeled pump. The request is to deactivate D2 only. Which supplied condition identifies the intended row?',
          ["WHERE device_id = 'D2'", "WHERE label = 'pump'", "WHERE device_id = 'D1'", "WHERE label = 'D2'"],
          0,
          'Under the supplied uniqueness guarantee, the D2 ID condition selects the intended row; the repeated label selects two.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-filter-predicate'],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:14 → PostgreSQL 18 §2.8 (https://www.postgresql.org/docs/18/tutorial-update.html)',
      source_atom: 'UPDATE changes existing rows with SET expressions and a WHERE condition, and a later SELECT can inspect the new state.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'A WHERE condition selects a target set, then SET transforms each selected row.',
      learner_action: 'Evaluate the supplied guard for every row and write the resulting table state.',
      no_visual_reason: 'Small before/after row tables expose target selection and value transformation more precisely than a separate image.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-transaction-decision',
    title: 'Finish an All-or-Nothing Change Once',
    summary: 'Group supplied statements with BEGIN and choose COMMIT or ROLLBACK from the scenario’s intended outcome.',
    tags: ['postgresql', 'transactions', 'commit', 'rollback'],
    kp: {
      id: 'cpg-transaction-decision-core',
      title: 'A transaction makes several steps one all-or-nothing operation',
      exposition: lines(
        'A transaction bundles multiple database steps into one all-or-nothing operation. `BEGIN` opens the transaction block. `COMMIT` makes its changes permanent as a unit. `ROLLBACK`, used instead of `COMMIT`, cancels the transaction’s changes so none of those tentative steps affect the database.',
        '',
        'Open transactions also hide their incomplete changes from other concurrent transactions until completion. For these bounded exercises, trace every supplied statement against the starting rows, then execute exactly one terminal action: commit when the complete intended unit is correct, or roll back when a discovered mismatch means the unit must not take effect.'
      ),
      examples: [
        lines(
          'Use the diagram. A stock transfer subtracts 2 from bin A and adds 2 to bin B inside one transaction. Both statements target the intended rows and preserve the supplied total. `COMMIT` makes both changes permanent together.'
        ),
        lines(
          'A draft subtracts 2 from A but accidentally adds 2 to C instead of B. The learner notices before finishing. `ROLLBACK` cancels both tentative updates; the committed quantities return to their starting values.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-transaction-acq-success',
          'Inside a transaction, two supplied updates correctly move 5 units from source S to destination D. The full intended unit is correct. Which one terminal action makes both changes permanent?',
          ['COMMIT', 'ROLLBACK', 'BEGIN again', 'COMMIT followed by ROLLBACK'],
          0,
          'COMMIT completes the correct transaction as one permanent unit.'
        ),
        written(
          'cpg-transaction-acq-mismatch',
          'Starting balances are A=20, B=5, C=9. Inside `BEGIN`, a draft subtracts 4 from A and mistakenly adds 4 to C, though the request named B. Choose one terminal command and state the committed balances afterward.',
          'The answer must choose ROLLBACK because the destination is wrong and state that the committed balances remain A=20, B=5, C=9.',
          'Run ROLLBACK. The tentative changes are canceled, so committed balances remain A=20, B=5, C=9.'
        ),
        multipleChoice(
          'cpg-transaction-acq-atomic',
          'Four updates are grouped after BEGIN. A failure prevents the transaction from completing before COMMIT. Which database outcome matches the documented all-or-nothing rule?',
          ['None of the four updates take effect', 'At least one update must take effect', 'Each update commits immediately regardless of BEGIN', 'Only the first and last updates are canceled'],
          0,
          'A transaction that cannot complete has no partial permanent effect; the four-step unit does not take effect.'
        ),
        written(
          'cpg-transaction-acq-wrap',
          'Write only the transaction-control skeleton that surrounds two already supplied SQL statements, using placeholders `<statement 1>` and `<statement 2>`, for a successful all-or-nothing unit.',
          'The answer must place BEGIN before both placeholders and one COMMIT after both. It must not include ROLLBACK in the successful execution path.',
          'BEGIN;\n<statement 1>\n<statement 2>\nCOMMIT;'
        ),
        multipleChoice(
          'cpg-transaction-review-cancel',
          'During delayed review, three tentative updates are inside an open transaction. A supplied check reveals the second targeted the wrong account. Which action cancels all three tentative updates?',
          ['ROLLBACK', 'COMMIT', 'SELECT', 'A second BEGIN'],
          0,
          'ROLLBACK instead of COMMIT cancels all updates made so far in that transaction.',
          true
        ),
        written(
          'cpg-transaction-review-visibility',
          'Transaction T1 has performed two tentative updates but has not finished. Transaction T2 reads the same rows before and after T1 commits. State what T2 can see before T1 finishes and when T1’s completed changes become visible.',
          'The answer must state that incomplete changes are invisible to the other transaction and become visible together when the transaction completes/commits.',
          'The other transaction cannot see the incomplete changes. If the first transaction commits, its updates become visible together as one completed unit.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-update-guard'],
    },
    visual: {
      type: 'flow',
      id: 'cpg-transaction-atomicity-flow',
      title: 'One Transaction Has One Permanent Outcome',
      subtitle: 'Trace the complete unit before choosing its finish.',
      eyebrow: 'ALL OR NOTHING',
      accent: '#7e3e68',
      alt: 'A five-stage flow shows BEGIN, two tentative updates, checking whether the complete intended unit is correct, and one finish: COMMIT for all changes or ROLLBACK for no changes.',
      caption: 'The two terminal commands are alternatives: choose exactly one from the traced scenario.',
      stages: [
        { heading: 'BEGIN', body: 'Open one tentative change unit' },
        { heading: 'Run step one', body: 'Apply the first intended update' },
        { heading: 'Run step two', body: 'Apply the related second update' },
        { heading: 'Trace the unit', body: 'Do all targets and values match the request?' },
        { heading: 'Finish once', body: 'COMMIT if correct; otherwise ROLLBACK' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial.md:30 → PostgreSQL 18 §3.4 (https://www.postgresql.org/docs/18/tutorial-transactions.html)',
      source_atom: 'Transactions bundle steps into one all-or-nothing operation; BEGIN and COMMIT delimit a successful block, ROLLBACK cancels its updates, and incomplete changes remain invisible to other transactions until completion.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Several tentative state changes lead to one mutually exclusive terminal outcome.',
      learner_action: 'Trace every step, test the complete intended unit, and choose one finish.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-report-capstone',
    title: 'Compose a Multi-Table Operational Report',
    summary: 'Preserve the requested grain while joining, filtering, grouping when needed, and ordering a complete report.',
    tags: ['postgresql', 'capstone', 'reporting', 'joins'],
    kp: {
      id: 'cpg-report-capstone-core',
      title: 'Build each report clause from the frozen result contract',
      exposition: lines(
        'Compose a report in the direction of its result contract. Choose source rows whose grain can support the answer. Join the lookup facts the output needs. Apply row membership conditions in `WHERE`. If the answer is a per-key summary, group and apply any aggregate threshold in `HAVING`. Finally, request the display order.',
        '',
        'Read the query as a pipeline and inspect the intermediate representation after each stage. A polished final table cannot rescue the wrong grain, join key, input set, or group threshold. Different report contracts may call for an inner join or for preserving every left-side row; the request, not habit, decides.'
      ),
      examples: [
        lines(
          'Use the pipeline diagram for this request: “Among loans with supplied status `open` and due_day below 20, show each represented member name and overdue count when the count is at least 2, highest count first then name.” Loans provide the input grain; members supply names; WHERE forms overdue rows; GROUP BY forms member buckets; HAVING keeps qualifying counts; ORDER BY fixes presentation.'
        ),
        lines(
          'A different contract says “show every member and any matching loan.” Starting from loans with an inner join would omit members with no loan. Members must be the preserved left source in that report. The clause choice changes because the promise changed.'
        ),
      ],
      problems: [
        written(
          'cpg-report-acq-overdue-summary',
          'Schemas: `loans(loan_id, member_id, status, due_day)` and `members(member_id, member_name)`. Write one query for: among rows with supplied status token `\'open\'` and `due_day < 20`, return member_name and `count(*) AS overdue_count` for members with at least two matching loans, ordered by overdue_count descending then member_name ascending.',
          'The answer must inner-join on member_id, apply both row predicates in WHERE, group by member_name, use HAVING count(*) >= 2, and order by the aggregate count descending then name ascending. Equivalent qualification and formatting are accepted.',
          "SELECT members.member_name, count(*) AS overdue_count\nFROM loans JOIN members ON loans.member_id = members.member_id\nWHERE loans.status = 'open' AND loans.due_day < 20\nGROUP BY members.member_name\nHAVING count(*) >= 2\nORDER BY overdue_count DESC, members.member_name ASC;"
        ),
        multipleChoice(
          'cpg-report-acq-stage',
          'In the overdue-summary request, which stage must happen before grouping so returned loans do not enter member counts?',
          ["WHERE loans.status = 'open'", 'HAVING count(*) >= 2', 'ORDER BY overdue_count DESC', 'SELECT member_name'],
          0,
          'Status controls source-row membership, so WHERE must remove non-open rows before group counts are computed.'
        ),
        written(
          'cpg-report-acq-trace',
          'Members are `(1,Ada)`, `(2,Bo)`. Loans `(L1,1,open,10)`, `(L2,1,open,15)`, `(L3,1,returned,8)`, `(L4,2,open,9)` use `(id,member,status,due_day)`. For cutoff `< 20` and HAVING count >= 2, trace the member counts after WHERE and state the final result.',
          'The answer must remove returned L3, count Ada=2 and Bo=1, then keep Ada=2 only.',
          'After WHERE, Ada has L1 and L2 for count 2; Bo has L4 for count 1. HAVING keeps only `(Ada, 2)`.'
        ),
        multipleChoice(
          'cpg-report-acq-all-members',
          'A new request promises every member even when no loan matches. Which source choice preserves that promise?',
          ['members LEFT JOIN loans on member_id', 'loans JOIN members using an inner join', 'loans only', 'members JOIN loans using an inner join'],
          0,
          'Members are the promised complete roster, so they belong on the preserved left side.'
        ),
        written(
          'cpg-report-review-repairs',
          'During delayed review, schemas are `jobs(job_id, shop_id, state, hours)` and `shops(shop_id, shop_name)`. Write a query returning shop_name and `avg(hours) AS average_hours` for rows whose supplied state is `\'finished\'`, keeping shop groups with average_hours above 5, ordered by shop_name. Use the aggregate expression in HAVING.',
          'The answer must join shops by shop_id, filter finished rows in WHERE, group by shop_name, use HAVING avg(hours) > 5, and order by shop_name.',
          "SELECT shops.shop_name, avg(jobs.hours) AS average_hours FROM jobs JOIN shops ON jobs.shop_id = shops.shop_id WHERE jobs.state = 'finished' GROUP BY shops.shop_name HAVING avg(jobs.hours) > 5 ORDER BY shops.shop_name;",
          true
        ),
        multipleChoice(
          'cpg-report-review-wrong-grain',
          'A request needs one row per loan with member name. A draft groups by member_name and counts loans. What is the primary contract failure?',
          ['It changes the grain to one summary row per member', 'It fails because JOIN cannot use names', 'It returns too many columns automatically', 'It sorts rows without permission'],
          0,
          'Grouping and counting collapse detail loans into member summaries, which no longer match one row per loan.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-join-match', 'cpg-left-join', 'cpg-having-stage', 'cpg-order-rows'],
    },
    visual: {
      type: 'flow',
      id: 'cpg-operational-report-pipeline',
      title: 'Build the Report from Its Contract',
      subtitle: 'Inspect grain and membership after every transformation.',
      eyebrow: 'COMPOSE THE QUERY',
      accent: '#315f9a',
      alt: 'A six-stage report flow shows loans as source grain, joining member names, filtering open rows before a cutoff, grouping by member, keeping counts at least two, and ordering count descending then name.',
      caption: 'Trace the report’s grain through the pipeline; each clause exists to satisfy one part of the request.',
      stages: [
        { heading: 'Choose source grain', body: 'Loan rows can represent the input cases' },
        { heading: 'JOIN member facts', body: 'Pair each loan with its member name' },
        { heading: 'WHERE input rows', body: 'Keep open rows before the cutoff' },
        { heading: 'GROUP BY member', body: 'Build one bucket per represented member' },
        { heading: 'HAVING counts', body: 'Keep groups with at least two rows' },
        { heading: 'ORDER result', body: 'Highest count first, then member name' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:11-13 → PostgreSQL 18 §§2.5-2.7 (https://www.postgresql.org/docs/18/tutorial-select.html; https://www.postgresql.org/docs/18/tutorial-join.html; https://www.postgresql.org/docs/18/tutorial-agg.html)',
      source_atom: 'The capstone pipeline synthesizes documented select-list, WHERE, ORDER BY, JOIN/ON, GROUP BY, aggregate, and HAVING behaviors into one learner-designed report.',
      source_role: 'synthesis',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'A report transforms source grain through joins, row membership, grouping, group membership, and ordering.',
      learner_action: 'Name the intermediate row or group representation after every stage and trace a final row backward.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-atomic-return-capstone',
    title: 'Record a Return as One Atomic Unit',
    summary: 'Trace a guarded loan update and explicitly mapped event insert, then commit only the correct complete unit.',
    tags: ['postgresql', 'capstone', 'transactions', 'insert', 'update'],
    kp: {
      id: 'cpg-atomic-return-capstone-core',
      title: 'One return transaction has one permanent outcome',
      exposition: lines(
        'A returned tool creates two related facts in this bounded course model: the existing loan changes state, and a new event row records which loan returned on which date. Put both statements inside one transaction so the intended unit cannot become half permanent.',
        '',
        'Trace four things before finishing: the update guard selects the supplied open loan; the event’s explicit column list maps the supplied event ID, same loan ID, and same date; the two statements describe one coherent return; and the chosen terminal command matches that trace. `COMMIT` is justified only for the correct whole unit. A discovered key or date mismatch calls for `ROLLBACK`, followed by a later corrected attempt—not a partial commit.'
      ),
      examples: [
        lines(
          'Use the diagram. Q41 begins with status `open`, event E41 is unused, and the supplied date is `2026-10-06`. The guarded update targets Q41; the explicit insert maps E41, Q41, and the same date. The trace is coherent, so `COMMIT` makes both changes permanent together.'
        ),
        lines(
          'B12 begins open, but the draft event names B13 after correctly updating B12. The two tentative statements describe different loans. `ROLLBACK` cancels the whole unit; committed B12 remains open and no event is added. A later retry must replace the event’s loan ID with B12.'
        ),
      ],
      problems: [
        written(
          'cpg-atomic-return-acq-success',
          'Bounded case: `loans(loan_id, status)` has unique open loan Q8; `return_events(event_id, loan_id, returned_on)` has no event 80. Using exact supplied tokens `\'Q8\'`, `\'open\'`, `\'returned\'`, `80`, and `\'2026-11-02\'`, write one transaction that updates Q8 only while open, inserts event 80 with an explicit column list, and commits the coherent unit.',
          'The answer must use BEGIN; a loan update guarded by Q8 and open state; an explicit `(event_id, loan_id, returned_on)` insert mapping 80, Q8, and the supplied date; and COMMIT as the only terminal command.',
          "BEGIN;\nUPDATE loans SET status = 'returned' WHERE loan_id = 'Q8' AND status = 'open';\nINSERT INTO return_events (event_id, loan_id, returned_on) VALUES (80, 'Q8', '2026-11-02');\nCOMMIT;"
        ),
        multipleChoice(
          'cpg-atomic-return-acq-wrong-key',
          'Inside a transaction, the update correctly targets L4, but the event VALUES map the loan_id field to L9. Which terminal action is justified after discovering the mismatch?',
          ['ROLLBACK', 'COMMIT', 'COMMIT then ROLLBACK', 'No terminal action because INSERT commits automatically'],
          0,
          'The statements describe different loans, so the complete unit is wrong and must be canceled.'
        ),
        written(
          'cpg-atomic-return-acq-outcome',
          'Starting state: unique loan K2 is open and event 22 is absent. A transaction updates K2 but inserts event 22 for K3. State the committed state after the correct terminal action and name the one value to repair for a later retry.',
          'The answer must choose/imply ROLLBACK, state K2 remains open and event 22 remains absent, and repair the event loan_id from K3 to K2.',
          'ROLLBACK leaves K2 open and event 22 absent. On retry, map the event loan_id to K2 instead of K3.'
        ),
        multipleChoice(
          'cpg-atomic-return-acq-mapping',
          'The event columns are `(event_id, loan_id, returned_on)`. Which VALUES tuple coherently records event 51 for loan L51 on 2026-12-05?',
          ["(51, 'L51', '2026-12-05')", "('L51', 51, '2026-12-05')", "(51, '2026-12-05', 'L51')", "('2026-12-05', 'L51', 51)"],
          0,
          'The explicit positional mapping is event ID, loan ID, then return date.'
        ),
        written(
          'cpg-atomic-return-review-wrong-date',
          'During delayed review, unique loan M7 is open. A transaction sets its status to returned for the intended return date 2027-01-09, but the explicit event insert records M7 with date `\'2027-01-10\'`. Choose one terminal command, state the committed outcome, and identify the repair.',
          'The answer must choose ROLLBACK because the dates disagree, state M7 remains open and the event is absent, and change the inserted date to the supplied intended 2027-01-09 for a later retry.',
          'Run ROLLBACK. M7 remains open and no event is committed. Retry with the event date changed to 2027-01-09.',
          true
        ),
        multipleChoice(
          'cpg-atomic-return-review-all-agree',
          'Unique loan H3 begins open; event 303 is absent. The guarded update targets H3, and the explicit event mapping is `(303, H3, 2027-02-14)` for the same intended date. The complete trace is coherent. Which finish is justified?',
          ['COMMIT', 'ROLLBACK', 'BEGIN', 'Both COMMIT and ROLLBACK'],
          0,
          'All supplied identities, state, and date agree, so COMMIT makes the complete unit permanent.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-insert-rows', 'cpg-update-guard', 'cpg-transaction-decision'],
    },
    visual: {
      type: 'flow',
      id: 'cpg-atomic-return-flow',
      title: 'Trace One Return as a Complete Unit',
      subtitle: 'Loan state and event identity must describe the same return.',
      eyebrow: 'ATOMIC RETURN',
      accent: '#2f766d',
      alt: 'A six-stage flow shows BEGIN, guarding the supplied open loan, inserting an event through explicit columns, comparing loan identity and date across both statements, choosing COMMIT when coherent or ROLLBACK on mismatch, and one resulting permanent unit or no change.',
      caption: 'Compare identity, state, and date before selecting exactly one terminal action.',
      stages: [
        { heading: 'BEGIN', body: 'Open one tentative return unit' },
        { heading: 'Guarded UPDATE', body: 'Target the supplied loan only while open' },
        { heading: 'Explicit INSERT', body: 'Map event ID, same loan ID, and date' },
        { heading: 'Compare the facts', body: 'Do identity, state, and date agree?' },
        { heading: 'Finish once', body: 'COMMIT if coherent; else ROLLBACK' },
        { heading: 'Permanent outcome', body: 'Both facts together, or neither change' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial.md:20,24,30; course-sources/tutorial-sql.md:10,14 → PostgreSQL 18 §§2.4, 2.8, and 3.4 (https://www.postgresql.org/docs/18/tutorial-populate.html; https://www.postgresql.org/docs/18/tutorial-update.html; https://www.postgresql.org/docs/18/tutorial-transactions.html)',
      source_atom: 'The capstone synthesizes explicit-column INSERT mapping, WHERE-targeted UPDATE behavior, and BEGIN/COMMIT/ROLLBACK all-or-nothing control over related statements.',
      source_role: 'synthesis',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'A loan-state transformation and event-row insertion converge on one identity/date consistency decision and one atomic outcome.',
      learner_action: 'Trace both statements, compare their mapped facts, and select the justified terminal branch.',
    },
  }),
];
