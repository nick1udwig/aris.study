import {
  multipleChoice,
  validateLessonSpec,
  written,
} from './af-course-helpers.mjs';

const lines = (...parts) => parts.join('\n');

export const joinSchemaLessons = [
  validateLessonSpec({
    id: 'pg-sql-inner-join',
    title: 'Match Related Rows with an Inner Join',
    summary: 'Write and trace an explicit INNER JOIN whose ON equality keeps only related row pairs.',
    tags: ['postgresql', 'sql', 'query', 'inner-join'],
    kp: {
      id: 'pg-sql-inner-join-core',
      title: 'An inner join emits every row pair whose ON condition is true',
      exposition: lines(
        'An **inner join** reconnects facts stored in separate tables. PostgreSQL considers the row pairs described by the two table sources and emits a combined row for each pair whose `ON` expression is true. In this course, the supplied relationship is an equality such as `loans.member_id = members.member_id`.',
        '',
        '```sql',
        'SELECT loans.loan_id, members.member_name',
        'FROM loans',
        'INNER JOIN members',
        '  ON loans.member_id = members.member_id;',
        '```',
        '',
        '`INNER` is optional in PostgreSQL, so plain `JOIN` has the same inner-join meaning. This qualified join form requires `ON`, `USING`, or `NATURAL`; writing `INNER JOIN members` without one is a syntax error. A Cartesian result instead comes from an intentional `CROSS JOIN`, `ON TRUE`, or a comma-separated table list whose pairing predicate was omitted.',
        '',
        'An unmatched source row contributes no inner-join result row. One source row can nevertheless contribute several results when several rows on the other side have the same matching value. Qualify column names with their table or alias whenever both sources could supply the same name.',
        '',
        'Treat the pairing grid in this lesson as a **conceptual result model**. It explains which rows belong in the answer; it does not claim that PostgreSQL physically compares every possible pair while executing the query.'
      ),
      examples: [
        lines(
          'Use the attached pairing diagram as evidence and trace every connector. The left source has loans `L1 | member_id=M1`, `L2 | member_id=M1`, and unmatched `L3 | member_id=M9`; the right source has `M1 | Ada` and `M2 | Bo`. The two connectors both end at M1, so enumerate exactly `(L1, Ada)` and `(L2, Ada)` in the result. L3 has no connector and contributes no row; M2 also participates in no true pair.'
        ),
        lines(
          'The hypothetical `loans` table contains `(L1, member M1)`, `(L2, member M2)`, and `(L3, member M9)`. `members` contains `(M1, Ada)` and `(M2, Bo)`. Joining on equal member IDs yields `(L1, Ada)` and `(L2, Bo)`. L3 is omitted because M9 has no matching member row.'
        ),
        lines(
          'A hypothetical `articles` table has one article A4 with category C7. `category_labels` has two C7 rows, one in English and one in Spanish. An inner join on category code emits two rows for A4. Equality keeps every matching pair; it does not promise one output per left row.'
        ),
        lines(
          'Suppose `packages` has 3 rows and `depots` has 2. `FROM packages, depots` with no relationship predicate produces all 6 combinations. The repair is not merely adding the word `JOIN`; it is writing the supplied relationship explicitly, for example `FROM packages JOIN depots ON packages.depot_id = depots.depot_id`.'
        ),
      ],
      problems: [
        written(
          'pg-sql-inner-join-construct',
          'Hypothetical tables are `shipments(shipment_id, carrier_code)` and `carriers(code, carrier_name)`. Write a PostgreSQL query that returns each matched `shipment_id` with its `carrier_name` by pairing the supplied code columns.',
          'The response must select the two requested columns and use an explicit JOIN whose ON equality pairs carrier_code with code. Qualified or unqualified references are accepted when unambiguous; `JOIN` or `INNER JOIN`, aliases, formatting, and reversed equality order are also acceptable when meaning is preserved.',
          'SELECT shipments.shipment_id, carriers.carrier_name\nFROM shipments\nJOIN carriers ON shipments.carrier_code = carriers.code;'
        ),
        multipleChoice(
          'pg-sql-inner-join-cartesian-diagnosis',
          'Tables `readings` and `stations` were written as `FROM readings, stations` with no WHERE pairing predicate. The result contains every reading beside every station. Which diagnosis is correct?',
          [
            'The comma list without a pairing predicate formed a Cartesian product',
            'A valid INNER JOIN silently replaced missing stations with nulls',
            'PostgreSQL inferred the intended relationship and duplicated it',
            'The SELECT list permanently duplicated the source rows',
          ],
          0,
          'A comma-separated FROM list without its relationship predicate is equivalent to a cross join and yields every combination. It does not mutate either source.'
        ),
        written(
          'pg-sql-inner-join-duplicate-match',
          'Hypothetical `authors(author_id, name)` contains `(A1, Imani)`. `books(book_id, author_id)` contains `(B4, A1)`, `(B5, A1)`, and `(B6, A9)`. List the `(book_id, name)` result of an inner join on author ID and explain its row count.',
          'The result must contain `(B4, Imani)` and `(B5, Imani)`, omit B6, and explain that the one A1 author row matches two separate book rows. Any result order is acceptable.',
          '(B4, Imani) and (B5, Imani). A1 matches two book rows, so the joined author appears twice; B6 has no matching author.'
        ),
        multipleChoice(
          'pg-sql-inner-join-unmatched-boundary',
          'Hypothetical `tickets` contains queue codes Q1 and Q8, while `queues` contains only Q1. What happens to the Q8 ticket under `tickets INNER JOIN queues ON tickets.queue_code = queues.code`?',
          [
            'It is omitted from the result because no row pair makes the ON equality true',
            'It appears with null queue columns because every inner join preserves its left side',
            'It is deleted from tickets',
            'It is paired with Q1 because Q1 is the nearest code',
          ],
          0,
          'An inner join emits matching pairs only. Omission from a result does not delete the source ticket.'
        ),
        written(
          'pg-sql-inner-join-review-wrong-columns',
          'During delayed review, `registrations(registration_no, event_code)` contains `(R4, E2)`, and `events(code, title)` contains `(E1, Safety)` and `(E2, Repair)`. A query uses `ON registrations.registration_no = events.code` and returns no row. Trace the compared values, identify the wrong equality, and write the corrected ON clause.',
          'The response must show that R4 matches neither E1 nor E2 under the erroneous comparison and replace it with the supplied relationship between event_code and code. Qualified or unqualified references are accepted because the supplied names are unambiguous, and equality order may be reversed.',
          'The draft compares R4 with E1 and E2, so neither pair is true. Use `ON registrations.event_code = events.code`, which matches E2.',
          true
        ),
        multipleChoice(
          'pg-sql-inner-join-review-pairing-matrix',
          'During delayed review, a pairing matrix for left keys `[K1, K2]` and right keys `[K1, K1, K3]` marks true cells at `(left K1, first right K1)` and `(left K1, second right K1)`. What result-row count must an inner join emit from that evidence?',
          [
            'Two rows, one for each true matrix cell',
            'One row because the left K1 may appear only once',
            'Three rows because every right row is preserved',
            'Six rows because an inner join always keeps the full matrix',
          ],
          0,
          'Every true source-row pair produces a result row. The two distinct right K1 rows therefore produce two results; unmatched K2 and K3 contribute none.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-project-columns'],
    },
    visual: {
      type: 'join',
      id: 'postgresql-inner-join-pairing-map',
      title: 'Inner join: keep every matching pair',
      subtitle: 'Conceptual result model, not a physical execution plan',
      caption: 'Two loans match the same member key, so both matching pairs appear; the unmatched loan is omitted.',
      alt: 'A conceptual pairing diagram. Loans L1 and L2 both carry member ID M1 and connect to member M1 Ada, producing two result rows. Loan L3 carries M9, has no connector, and produces no inner-join result.',
      left: {
        heading: 'loans (left source)',
        rows: [
          { label: 'L1 | member_id=M1' },
          { label: 'L2 | member_id=M1' },
          { label: 'L3 | member_id=M9', unmatched: true },
        ],
      },
      right: {
        heading: 'members (right source)',
        rows: [
          { label: 'M1 | Ada' },
          { label: 'M2 | Bo' },
        ],
      },
      matches: [[0, 0], [1, 0]],
      result: {
        heading: 'matching-pair result',
        rows: [
          { label: 'L1 | Ada' },
          { label: 'L2 | Ada' },
        ],
      },
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:22; course-sources/tutorial-sql.md:12; PostgreSQL 18 §2.6 “Joins Between Tables”, paragraphs 1-8 and footnote 4; https://www.postgresql.org/docs/18/tutorial-join.html',
        source_atom: 'A join combines rows according to a pairing expression; an inner join omits unmatched rows, duplicate source names need qualification, and pairwise tracing is a conceptual result model rather than a physical-algorithm claim.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Teach every matching pair, including duplicate matches; label the row-pair diagram conceptual and not an execution plan.',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.2.1.1 “Joined Tables”, Cross join and Qualified joins; https://www.postgresql.org/docs/18/queries-table-expressions.html',
        source_atom: 'CROSS JOIN, INNER JOIN ON TRUE, and a two-table comma list are Cartesian forms, while a qualified INNER JOIN requires ON, USING, or NATURAL.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Do not claim that simply omitting ON from qualified INNER JOIN creates a Cartesian product; that fragment is a syntax error.',
      },
      {
        source_anchor: 'PostgreSQL 18 §2.6 governing join rule synthesized with the hypothetical tool-library throughline; https://www.postgresql.org/docs/18/tutorial-join.html',
        source_atom: 'The generic equality-pairing rule can be applied to constructed loans, members, tools, and other supplied schemas without treating those invented records as source facts.',
        source_role: 'synthesis',
        verdict: 'supported',
        conditions: 'Keep all domain tables and rows explicitly hypothetical or supplied in the task.',
      },
    ],
    representation: {
      relationship: 'Rows from two sources form semantic candidate pairs, and the ON equality retains every matching pair while unmatched rows contribute nothing.',
      decision: 'Use a small keyed pairing grid because multiplicity and omission are spatial relationships; explicitly deny that it depicts the physical join algorithm.',
      learner_action: 'Trace each equality connector, enumerate one result per connector, and identify the unmatched source row with no result.',
      text_alternative: 'The exposition and first two examples enumerate all source rows, both duplicate matches, and the unmatched row in text.',
      source_anchor: 'PostgreSQL 18 §2.6 inner-join example and footnote 4; https://www.postgresql.org/docs/18/tutorial-join.html',
    },
    terms: [
      {
        term: 'inner join',
        first_use: 'Lesson title',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as emitting a combined row for every source-row pair whose ON expression is true; PostgreSQL 18 §2.6.',
      },
      {
        term: 'conceptual result model',
        first_use: 'Final exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'A semantic pairing-grid account of which rows belong in the result, explicitly not a claim about PostgreSQL’s physical execution plan.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-left-join',
    title: 'Preserve Unmatched Rows with LEFT JOIN',
    summary: 'Use LEFT JOIN to keep every left-table row and trace matching multiplicity or null-extension.',
    tags: ['postgresql', 'sql', 'query', 'left-join', 'null'],
    kp: {
      id: 'pg-sql-left-join-core',
      title: 'LEFT JOIN emits at least one result for every left row',
      exposition: lines(
        'A **left join** starts with the matching pairs of an inner join. It then preserves each left-table row that found no match by adding one result row whose right-side columns are null. PostgreSQL accepts both `LEFT JOIN` and `LEFT OUTER JOIN`; `OUTER` is optional.',
        '',
        'The guarantee is **at least one** output row for every left row, not exactly one. A left row with two right matches appears twice. An unmatched left row appears once with null-extended right fields.',
        '',
        '```sql',
        'SELECT tools.tool_id, loans.loan_id',
        'FROM tools',
        'LEFT JOIN loans',
        '  ON tools.tool_id = loans.tool_id;',
        '```',
        '',
        'When a left row has no true pair, the nulls appear only in the join result as placeholders for the absent right row. The join does not insert a new right-table row or change either source table.',
        '',
        'The table written before `LEFT JOIN` is the preserved population. Put the source whose complete roster the report promises on that left side, then trace zero, one, or several equality matches for each of its rows.'
      ),
      examples: [
        lines(
          'Use the attached diagram as evidence and trace each connector from hypothetical `tools` T1, T2, and T3. `loans` contains `(L7, T1)`, `(L8, T1)`, and `(L9, T2)`. The three connectors yield `(T1, L7)`, `(T1, L8)`, and `(T2, L9)`; the unconnected left row yields `(T3, null)`. Thus T1 appears twice and T3 still appears once.'
        ),
        lines(
          'Hypothetical `departments` contains D1 and D2. `tickets` contains `(T4, D2)` and `(T5, D2)`. With departments on the left and equality on department ID, D1 follows one null-extended path, while D2 follows two matching paths. The result is `(D1, null)`, `(D2, T4)`, and `(D2, T5)`.'
        ),
        lines(
          'Hypothetical `reservations` contains R1, R2, and R3, while `payments` contains only `(P9, R2)`. A left join from reservations yields `(R1, null)`, `(R2, P9)`, and `(R3, null)`. The two null-extended outputs preserve unmatched reservations without adding rows to payments.'
        ),
      ],
      problems: [
        written(
          'pg-sql-left-join-construct',
          'Hypothetical tables are `projects(project_id)` and `assignments(assignment_id, project_id)`. Write a query returning every project ID with any matching assignment ID, including projects with no assignment.',
          'The answer must place projects on the left, use LEFT JOIN on equal project IDs, disambiguate the selected project_id, and select assignment_id. The unambiguous assignment_id may be qualified or unqualified; `LEFT OUTER JOIN`, aliases, and equivalent formatting are accepted.',
          'SELECT projects.project_id, assignments.assignment_id\nFROM projects\nLEFT JOIN assignments ON projects.project_id = assignments.project_id;'
        ),
        written(
          'pg-sql-left-join-compute-multiplicity',
          'Left table `accounts` has A1 and A2. Right table `alerts(alert_id, account_id)` has `(X1, A1)` and `(X2, A1)`. List `(account_id, alert_id)` from a left join on account ID.',
          'The answer must contain `(A1, X1)`, `(A1, X2)`, and `(A2, null)`. It must not collapse A1 to one row or omit A2. Any output order is acceptable.',
          '(A1, X1), (A1, X2), and (A2, null), in any order.'
        ),
        multipleChoice(
          'pg-sql-left-join-choose-left-population',
          'A report promises every `shelves` row and any matching `inspections` rows. Which FROM fragment puts the guaranteed population on the preserved side?',
          [
            '`FROM shelves LEFT JOIN inspections ON shelves.shelf_id = inspections.shelf_id`',
            '`FROM inspections LEFT JOIN shelves ON inspections.shelf_id = shelves.shelf_id`',
            '`FROM shelves INNER JOIN inspections ON shelves.shelf_id = inspections.shelf_id`',
            '`FROM shelves CROSS JOIN inspections`',
          ],
          0,
          'LEFT JOIN preserves the source written on its left. Shelves must therefore precede LEFT JOIN so a shelf with no inspection still contributes a null-extended row.'
        ),
        multipleChoice(
          'pg-sql-left-join-unmatched-source-boundary',
          'Hypothetical left source `jobs` contains J1, and right source `owners` is empty. What does `jobs LEFT JOIN owners ON jobs.owner_id = owners.owner_id` produce and change?',
          [
            'One result row for J1 with null right-side fields, and neither source table changes',
            'No result rows because an empty right source cancels the left side',
            'One new null-filled row inserted permanently into owners',
            'Two result rows for J1 because LEFT JOIN always duplicates unmatched rows',
          ],
          0,
          'An unmatched left row contributes exactly one null-extended result row. A SELECT join computes a result and does not mutate either source.'
        ),
        written(
          'pg-sql-left-join-review-reversed-sides',
          'During delayed review, hypothetical `workshops(workshop_id)` contains W1 and W2, while `registrations(registration_id, workshop_id)` contains only `(R8, W1)`. A draft starts `FROM registrations LEFT JOIN workshops ...` and therefore omits W2. Trace the preservation error and write the corrected FROM/JOIN fragment.',
          'The response must identify registrations as the wrongly preserved side and put workshops before LEFT JOIN, joined by equal workshop IDs. Aliases and reversed equality order are acceptable.',
          'The draft preserves every registration, not every workshop. Use `FROM workshops LEFT JOIN registrations ON workshops.workshop_id = registrations.workshop_id`.',
          true
        ),
        multipleChoice(
          'pg-sql-left-join-review-result-sketch',
          'During delayed review, a trace from `routes LEFT JOIN stops` explicitly marks `(R1, S1)` and `(R1, S2)` as matching-pair results and `(R2, NULL)` as a null-extended result. Which connector account is forced by this representation?',
          [
            'R1 has two matching stop connectors, while R2 has none and follows one null-extended path',
            'R1 has one connector that PostgreSQL duplicated without a second stop',
            'R2 has one hidden connector that LEFT JOIN replaced with a null result',
            'Every route has exactly one connector because LEFT JOIN is one-to-one',
          ],
          0,
          'Each matching pair produces a result, so the two R1 rows require two matches. The trace explicitly marks R2 as the unmatched null-extended path.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-inner-join', 'pg-sql-test-null'],
    },
    visual: {
      type: 'join',
      id: 'postgresql-outer-join-preservation-map',
      title: 'LEFT JOIN: preserve the left population',
      subtitle: 'At least one result per left row; matching rows can multiply',
      caption: 'T1 has two loan matches, T2 has one, and unmatched T3 is retained with a null loan ID.',
      alt: 'A left-join pairing diagram. Tools T1, T2, and T3 appear on the left. T1 connects to loans L7 and L8, T2 connects to L9, and T3 has no connector. The result contains four rows: T1 L7, T1 L8, T2 L9, and T3 null.',
      left: {
        heading: 'tools (guaranteed left side)',
        rows: [
          { label: 'T1 | drill' },
          { label: 'T2 | saw' },
          { label: 'T3 | plane', unmatched: true },
        ],
      },
      right: {
        heading: 'loans (optional right side)',
        rows: [
          { label: 'L7 | tool_id=T1' },
          { label: 'L8 | tool_id=T1' },
          { label: 'L9 | tool_id=T2' },
        ],
      },
      matches: [[0, 0], [0, 1], [1, 2]],
      result: {
        heading: 'left-join result',
        rows: [
          { label: 'T1 | L7' },
          { label: 'T1 | L8' },
          { label: 'T2 | L9' },
          { label: 'T3 | NULL', nullExtended: true },
        ],
      },
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:22; course-sources/tutorial-sql.md:12; PostgreSQL 18 §2.6 “Joins Between Tables”, outer-join paragraphs; https://www.postgresql.org/docs/18/tutorial-join.html',
        source_atom: 'A left outer join emits every left row at least once and substitutes nulls for the right-side columns when no match exists.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'State “at least once” and preserve every duplicate match in the result trace.',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.2.1.1 “Joined Tables”, left outer join definition; https://www.postgresql.org/docs/18/queries-table-expressions.html#QUERIES-JOIN',
        source_atom: 'LEFT OUTER JOIN first performs the inner join and then adds one null-extended result for each unmatched row of the left source; OUTER is optional syntax.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Keep the capability to left-side preservation, matching multiplicity, and null-extension.',
      },
      {
        source_anchor: 'PostgreSQL 18 outer-join preservation rule synthesized with hypothetical inventories and rosters; https://www.postgresql.org/docs/18/tutorial-join.html; https://www.postgresql.org/docs/18/queries-table-expressions.html#QUERIES-JOIN',
        source_atom: 'The preservation rule can support complete constructed inventories when the prompt identifies which source is the guaranteed left population.',
        source_role: 'synthesis',
        verdict: 'supported',
        conditions: 'Mark the domain records as hypothetical and state which population the result must preserve.',
      },
    ],
    representation: {
      relationship: 'A left row follows one output path for each match, or one null-extended path when it has no match.',
      decision: 'Use a pairing visual because it makes “at least one,” duplicate matches, and the preserved unmatched row visible in one compact trace.',
      learner_action: 'Count connectors per left row, then trace the unconnected left row to its null-extended result.',
      text_alternative: 'The first example enumerates the three source tools, three loans, and all four result rows explicitly.',
      source_anchor: 'PostgreSQL 18 §2.6 left-outer-join example plus §7.2.1.1 multiplicity semantics; https://www.postgresql.org/docs/18/tutorial-join.html',
    },
    terms: [
      {
        term: 'left join',
        first_use: 'Lesson title',
        classification: 'defined-locally',
        definition_or_anchor: 'Defined as inner matches plus preservation of unmatched left rows with null right fields; PostgreSQL 18 §2.6.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-create-table',
    title: 'Define a Typed PostgreSQL Table',
    summary: 'Translate a supplied record specification into a CREATE TABLE statement with named, correctly typed columns.',
    tags: ['postgresql', 'sql', 'schema', 'create-table', 'data-types'],
    kp: {
      id: 'pg-sql-create-table-core',
      title: 'CREATE TABLE binds every supplied field name to a PostgreSQL type',
      exposition: lines(
        'A table definition gives repeated records one durable shape. `CREATE TABLE` names the table and encloses a comma-separated definition for each column. Each definition pairs a column name with a PostgreSQL data type.',
        '',
        '```sql',
        'CREATE TABLE maintenance_log (',
        '    maintenance_id integer,',
        '    note text,',
        '    serviced_on date,',
        '    cost numeric(10, 2)',
        ');',
        '```',
        '',
        'Use the supplied field requirements rather than guessing from how one example value looks:',
        '',
        '| Requirement | Type used in this course |',
        '| --- | --- |',
        '| whole-number identifier or count | `integer` |',
        '| variable-length words or codes | `text` |',
        '| calendar date without a time | `date` |',
        '| exact decimal quantity | `numeric(precision, scale)` |',
        '',
        '`numeric(10, 2)` permits at most ten significant digits in total and coerces values to two fractional digits. PostgreSQL recommends `numeric` when exactness matters, such as monetary amounts; floating-point types are inexact. A code such as `0074` belongs in `text` when leading zeros are meaningful and arithmetic is not part of the requirement.',
        '',
        'Commas separate definitions; no comma follows the final definition. The closing parenthesis completes the column list, and the semicolon terminates the SQL command. Required-value and identity rules are added in later lessons, so this lesson assesses the typed table shape itself.'
      ),
      examples: [
        lines(
          'A hypothetical reservation specification requires `reservation_id` as a whole number, `guest_note` as unrestricted text, `arrival_on` as a calendar date, and `deposit` as an exact amount with two decimal places. A matching definition uses `integer`, `text`, `date`, and `numeric(8, 2)` in those four column definitions.'
        ),
        lines(
          'A hypothetical part code can be `0042` or `8100`, must preserve all four characters, and is never added or averaged. Although every character happens to be a digit, `text` matches the supplied meaning; `integer` would treat `0042` as the number 42 rather than preserve the code representation.'
        ),
        lines(
          'This fragment is malformed: `CREATE TABLE checks (check_id integer note text);`. The two definitions need a comma: `CREATE TABLE checks (check_id integer, note text);`. The repair changes the definition list, not either field type.'
        ),
      ],
      problems: [
        written(
          'pg-sql-create-table-construct',
          'Hypothetical design task: table `inspections` needs four supplied fields: `inspection_id integer`, `finding text`, `inspected_on date`, and exact `fee numeric(9, 2)`. Write the complete PostgreSQL CREATE TABLE statement.',
          'The response must use the exact table and column names, the four supplied types, commas between definitions, balanced parentheses, and a terminating semicolon. Keyword case and whitespace may vary.',
          'CREATE TABLE inspections (\n    inspection_id integer,\n    finding text,\n    inspected_on date,\n    fee numeric(9, 2)\n);'
        ),
        multipleChoice(
          'pg-sql-create-table-type-match',
          'A supplied field specification says `measured_on` is a calendar date without a time. Which column definition matches it?',
          [
            '`measured_on date`',
            '`measured_on integer`',
            '`measured_on text_amount`',
            '`date measured_on value`',
          ],
          0,
          'PostgreSQL date is the supplied type for a calendar date. A column definition places the name before the type.'
        ),
        written(
          'pg-sql-create-table-repair-syntax',
          'Repair this hypothetical definition without changing the supplied names or types: `CREATE TABLE notes (note_id integer note text, written_on date;`',
          'The response must insert the comma between the first two definitions, close the parenthesized list after the date definition, and place the semicolon after the closing parenthesis.',
          'CREATE TABLE notes (note_id integer, note text, written_on date);'
        ),
        multipleChoice(
          'pg-sql-create-table-leading-zero-boundary',
          'A supplied `locker_code` requirement allows values such as `0031`, requires all four characters to remain visible, and never uses arithmetic. Which definition best matches the requirement?',
          [
            '`locker_code text`',
            '`locker_code integer`',
            '`locker_code numeric(4, 0)`',
            '`integer locker_code text`',
          ],
          0,
          'This is a character code whose leading zeros carry meaning, so text matches the supplied semantics better than a numeric type.'
        ),
        written(
          'pg-sql-create-table-review-semantic-error',
          'During delayed review, a syntactically valid draft declares `occurred_on text` and `amount real`, where the prompt supplies that PostgreSQL `real` is an inexact floating-point type. The design instead requires a calendar date without a time and an exact decimal amount with nine total digits and two fractional digits. Diagnose the semantic mismatch and write the two corrected column definitions.',
          'The response must distinguish a valid SQL shape from wrong types and replace text with date plus real with numeric(9, 2). Equivalent keyword case is accepted.',
          'The statement may parse, but its types do not match the supplied meanings. Use `occurred_on date` and `amount numeric(9, 2)`.',
          true
        ),
        multipleChoice(
          'pg-sql-create-table-review-mapping-card',
          'During delayed review, a design card shows two arrows: `recorded_on → calendar date without time` and `serial_label → variable-length characters, never arithmetic`. Which pair preserves both arrows?',
          [
            '`recorded_on date, serial_label text`',
            '`recorded_on text, serial_label integer`',
            '`recorded_on numeric(8, 2), serial_label date`',
            '`date recorded_on text, integer serial_label date`',
          ],
          0,
          'The date requirement maps to date and the character label maps to text. The answer also preserves PostgreSQL’s column-name-then-type syntax.',
          true
        ),
      ],
      keyPrerequisites: [],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:18-19; course-sources/tutorial-sql.md:8-9; PostgreSQL 18 §2.2 “Concepts”, paragraph 2, and §2.3 “Creating a New Table”, paragraphs 1-6; https://www.postgresql.org/docs/18/tutorial-concepts.html; https://www.postgresql.org/docs/18/tutorial-table.html',
        source_atom: 'Every table row has the same named typed columns, and CREATE TABLE defines a table by listing its column names and data types.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Keep the capability to translating supplied field requirements; do not imply that one observed value is enough to infer a durable type.',
      },
      {
        source_anchor: 'PostgreSQL 18 §8.1 “Numeric Types”, Table 8.2 and §§8.1.1-8.1.3; https://www.postgresql.org/docs/18/datatype-numeric.html',
        source_atom: 'integer stores whole numbers, numeric stores exact selectable-precision decimals and is recommended when exactness is required, while real and double precision are inexact.',
        source_role: 'direct',
        verdict: 'supported',
        conditions: 'When precision and scale are assessed, supply both as part of the field requirement.',
      },
      {
        source_anchor: 'PostgreSQL 18 §8.3 “Character Types”, Table 8.4 and paragraphs 1-4; https://www.postgresql.org/docs/18/datatype-character.html',
        source_atom: 'PostgreSQL text is a general-purpose variable-length character type without a declared length limit.',
        source_role: 'direct',
        verdict: 'supported',
        conditions: 'Use text when the supplied field is character data; the documentation does not itself prescribe every domain-specific identifier choice.',
      },
      {
        source_anchor: 'PostgreSQL 18 §8.5 “Date/Time Types”, Table 8.9; https://www.postgresql.org/docs/18/datatype-datetime.html',
        source_atom: 'The PostgreSQL date type stores a calendar date with one-day resolution and no time-of-day field.',
        source_role: 'direct',
        verdict: 'supported',
        conditions: 'Use date only when the supplied requirement is a calendar date without a time; do not generalize it to timestamp requirements.',
      },
      {
        source_anchor: 'PostgreSQL 18 §§8.1 and 8.3 synthesized with an explicitly supplied leading-zero, no-arithmetic requirement; https://www.postgresql.org/docs/18/datatype-numeric.html; https://www.postgresql.org/docs/18/datatype-character.html',
        source_atom: 'When a supplied code must preserve leading zeros and will not participate in arithmetic, a character type preserves the required representation more directly than an integer type.',
        source_role: 'synthesis',
        verdict: 'supported-with-conditions',
        conditions: 'Require the prompt to state that leading zeros are meaningful and arithmetic is not needed; do not present digit-only appearance as sufficient evidence.',
      },
    ],
    representation: {
      relationship: 'Each field specification maps line by line to one `column_name data_type` entry inside the CREATE TABLE definition.',
      decision: 'Use a Markdown requirement-to-type table and literal SQL because exact names, types, commas, and parentheses are the evidence; a separate image would add no useful relation.',
      learner_action: 'Match each supplied requirement to one typed column, then audit separators and the enclosing statement.',
      text_alternative: 'The complete mapping and CREATE TABLE code are already available as structured text.',
      source_anchor: 'PostgreSQL 18 §§2.2-2.3 plus §§8.1, 8.3, and 8.5; version-pinned URLs in source entries.',
      reason: 'Literal SQL and a requirement-to-type table expose the exact names, type tokens, punctuation, and one-to-one mapping; an image would add no further spatial or temporal relationship.',
    },
    terms: [
      {
        term: 'data type',
        first_use: 'Opening paragraph of the exposition',
        classification: 'defined-locally',
        definition_or_anchor: 'A declaration controlling the kind of value a column stores; PostgreSQL 18 §§2.2-2.3 and Chapter 8.',
      },
      {
        term: 'precision',
        first_use: 'Requirement-to-type table',
        classification: 'defined-locally',
        definition_or_anchor: 'For numeric, the total count of significant digits; PostgreSQL 18 §8.1.2.',
      },
      {
        term: 'scale',
        first_use: 'Requirement-to-type table',
        classification: 'defined-locally',
        definition_or_anchor: 'For numeric, the count of fractional digits to the right of the decimal point; PostgreSQL 18 §8.1.2.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-enforce-table-rules',
    title: 'Declare a Primary Key for Row Identity',
    summary: 'Mark the supplied row identifier with PRIMARY KEY and predict rejection of duplicate or missing identifiers.',
    tags: ['postgresql', 'sql', 'schema', 'primary-key', 'integrity'],
    kp: {
      id: 'pg-sql-enforce-table-rules-core',
      title: 'PRIMARY KEY enforces row identity',
      exposition: lines(
        'A **primary key** marks the column supplied as the identity of each table row. In PostgreSQL, `PRIMARY KEY` makes that identifier both non-null and unique: every stored row must have an identifier, and no two rows may share it.',
        '',
        '```sql',
        'CREATE TABLE tools (',
        '    tool_id integer PRIMARY KEY,',
        '    tool_name text',
        ');',
        '```',
        '',
        'Choose the key from the supplied schema meaning, not from a value that merely happens to differ in a tiny sample. A display name can change or repeat, while a stated `tool_id` remains the row identifier. This lesson uses one-column keys so the declaration sits directly after the column type.',
        '',
        'A proposed row with a new non-null key may be stored. A row repeating an existing key or supplying null for the key violates the primary-key guarantee and PostgreSQL rejects that data change. The rejection protects the table; it does not choose a replacement identifier automatically.'
      ),
      examples: [
        lines(
          'A hypothetical `members` specification says `member_id integer` identifies each row, while names may repeat. Declare `member_id integer PRIMARY KEY`. With stored keys 20 and 21, a new member 22 is admissible, another 21 is rejected as a duplicate, and null is rejected as a missing identity.'
        ),
        lines(
          'A hypothetical `tools` table has both `tool_id integer` and `tool_name text`. The design card explicitly labels tool_id “stable row identifier” and says names can change. Put `PRIMARY KEY` on tool_id, not on the friendlier-looking name.'
        ),
        lines(
          'A draft `CREATE TABLE tickets (ticket_id integer, subject text);` omits the supplied identity rule. Repair only the relevant definition to `ticket_id integer PRIMARY KEY`; the subject column is not part of this guarantee.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-enforce-table-rules-select-key',
          'A hypothetical `badges` specification says `badge_id integer` is the stable identity of each row and `label text` may repeat. Which definition marks the supplied identity?',
          [
            '`badge_id integer PRIMARY KEY`',
            '`label text PRIMARY KEY`',
            '`PRIMARY KEY integer badge_id`',
            '`badge_id PRIMARY KEY text label`',
          ],
          0,
          'The specification names badge_id as the row identity, and the column form places PRIMARY KEY after its type.'
        ),
        written(
          'pg-sql-enforce-table-rules-construct',
          'Write a complete PostgreSQL definition for hypothetical table `lockers` with supplied fields `locker_id integer` as the row identifier and `location text` as descriptive data.',
          'The response must declare locker_id integer PRIMARY KEY, preserve location text without adding an unstated constraint, and use valid CREATE TABLE punctuation.',
          'CREATE TABLE lockers (\n    locker_id integer PRIMARY KEY,\n    location text\n);'
        ),
        written(
          'pg-sql-enforce-table-rules-evaluate-keys',
          'Hypothetical `bins.bin_id` is a primary key, and stored rows have IDs 4 and 7. Classify proposed IDs 9, 7, and null, explaining each database verdict.',
          'The response must accept 9 as a new non-null identity, reject 7 as a duplicate existing identity, and reject null because a primary key cannot be missing.',
          'ID 9 is accepted. ID 7 is rejected because it duplicates a stored key. NULL is rejected because every primary-key row needs a non-null identity.'
        ),
        written(
          'pg-sql-enforce-table-rules-repair-key',
          'A draft says `CREATE TABLE passes (pass_id integer, holder text);`, but the supplied design says pass_id identifies each row. Repair only the missing identity declaration and explain its two row-level guarantees.',
          'The response must change pass_id to integer PRIMARY KEY and state that stored identifiers must be non-null and cannot duplicate another row. The holder definition should remain unchanged.',
          'Use `pass_id integer PRIMARY KEY`. It requires an identifier on every row and rejects a repeated pass_id.'
        ),
        written(
          'pg-sql-enforce-table-rules-review-error-trace',
          'During delayed review, primary-key values K4 and K5 are already stored in hypothetical `crates`. A change proposing K5 fails. Trace the failure to the existing key set and state one key value that would pass this specific check.',
          'The response must identify the collision with stored K5 and propose a non-null value absent from `{K4, K5}`, such as K6. It must not claim that PostgreSQL renames the key automatically.',
          'K5 collides with the existing K5 row, so the primary key rejects it. A new non-null value such as K6 passes this identity check.',
          true
        ),
        written(
          'pg-sql-enforce-table-rules-review-revised-identity',
          'During delayed review, a schema card changes: `label` may now repeat, and `asset_no integer` is explicitly the row identifier. Rewrite the two definitions from the obsolete draft `label text PRIMARY KEY, asset_no integer`.',
          'The response must remove PRIMARY KEY from label and attach it to asset_no, preserving the supplied types. It should not invent extra constraints.',
          'label text,\nasset_no integer PRIMARY KEY',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-create-table'],
    },
    sourceEntries: [
      {
        source_anchor: 'PostgreSQL 18 §5.5 “Constraints”, opening paragraphs; https://www.postgresql.org/docs/18/ddl-constraints.html',
        source_atom: 'A PostgreSQL constraint gives the database a rule to enforce when data is inserted or updated.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Limit this lesson to the primary-key guarantee chosen for a supplied row identity.',
      },
      {
        source_anchor: 'PostgreSQL 18 §5.5.4 “Primary Keys”; https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-PRIMARY-KEYS',
        source_atom: 'A primary key identifies rows and requires constrained values to be unique and not null; a table can have at most one primary key.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Use a supplied single-column identity in this beginner lesson; do not infer identity merely from sample distinctness.',
      },
    ],
    representation: {
      relationship: 'The supplied identity field maps to one PRIMARY KEY declaration, which is tested against new, duplicate, and missing key cases.',
      decision: 'Use literal DDL plus a tiny set-membership trace because the exact declaration and key collision are the evidence.',
      learner_action: 'Locate the stated row identifier, attach PRIMARY KEY, then compare each proposed value with the stored non-null key set.',
      text_alternative: 'The examples enumerate the stored key set and all three acceptance boundaries directly.',
      source_anchor: 'PostgreSQL 18 §5.5.4; https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-PRIMARY-KEYS',
      reason: 'A separate image would duplicate a one-column declaration and a three-case key trace without exposing any additional spatial relationship.',
    },
    terms: [
      {
        term: 'primary key',
        first_use: 'Lesson title',
        classification: 'defined-locally',
        definition_or_anchor: 'A row identifier whose constrained values are unique and not null; PostgreSQL 18 §5.5.4.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-require-values',
    title: 'Require a Value with NOT NULL',
    summary: 'Attach NOT NULL to a supplied column that must have a value and distinguish missing values from present values such as zero or empty text.',
    tags: ['postgresql', 'sql', 'schema', 'not-null', 'null'],
    kp: {
      id: 'pg-sql-require-values-core',
      title: 'NOT NULL rejects missing column values',
      exposition: lines(
        'A column’s data type says what kind of value it can store, but it does not by itself say that a value must be present. Add a PostgreSQL **not-null constraint**, written `NOT NULL`, when the supplied rule requires every row to contain that field.',
        '',
        '```sql',
        'CREATE TABLE members (',
        '    member_id integer,',
        '    member_name text NOT NULL,',
        '    phone_note text',
        ');',
        '```',
        '',
        'Here a proposed null member_name is rejected, while phone_note may be null because the design says it is optional. Put `NOT NULL` after the column type. Apply it only to fields the specification actually marks required.',
        '',
        '`NOT NULL` tests presence, not usefulness or range. The integer 0 and the empty text value `\'\'` are both non-null and therefore pass this constraint. A separate domain rule would be needed if either value were forbidden. Repeated non-null values also pass this presence check; this lesson makes no distinctness guarantee.'
      ),
      examples: [
        lines(
          'A hypothetical inspection specification says every row must record `inspected_on date`, while `comment text` may be omitted. Use `inspected_on date NOT NULL` and `comment text`. A null date is rejected; a null comment remains admissible.'
        ),
        lines(
          'Hypothetical `quantity integer NOT NULL` receives proposed values 0, 8, and null. Zero and 8 are present integers, so they pass this constraint; null is missing and is rejected. NOT NULL does not impose a positive-number rule.'
        ),
        lines(
          'A draft says `display_name text` even though the design card marks display_name “required on every row.” Repair the declaration to `display_name text NOT NULL`. Do not add NOT NULL to the separately marked optional `nickname text`.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-require-values-select-declaration',
          'A hypothetical `shipments` design says every row must contain `sent_on`, a calendar date. Which declaration expresses exactly that presence rule?',
          [
            '`sent_on date NOT NULL`',
            '`sent_on date`',
            '`NOT NULL date sent_on`',
            '`sent_on NULL date`',
          ],
          0,
          'The supplied field is a date and required, so NOT NULL follows the date type in the column declaration.'
        ),
        written(
          'pg-sql-require-values-classify',
          'Hypothetical `attempt_count integer NOT NULL` receives proposed values 0, 3, and null in separate rows. Classify each value against this constraint and explain the boundary.',
          'The response must accept 0 and 3 because both are present integer values and reject null because it is missing. It must not invent a positive-number requirement.',
          '0 passes, 3 passes, and NULL is rejected. NOT NULL checks presence; zero is still a value.'
        ),
        written(
          'pg-sql-require-values-map-required-fields',
          'A hypothetical contact design supplies `contact_id integer`, required `full_name text`, and optional `note text`. Write the three column definitions, adding only the required-value constraint assessed here.',
          'The response must preserve all supplied names and types, add NOT NULL to full_name only, and leave contact_id and note without invented constraints.',
          'contact_id integer,\nfull_name text NOT NULL,\nnote text'
        ),
        written(
          'pg-sql-require-values-repair',
          'A draft column is `received_by text`, but the revised field card says every row must name who received it. Repair the declaration and state what proposed value PostgreSQL must reject.',
          'The response must write received_by text NOT NULL and identify null as the rejected value. It should not claim that empty text is rejected by this constraint alone.',
          'Use `received_by text NOT NULL`; PostgreSQL must reject a proposed NULL for received_by.'
        ),
        written(
          'pg-sql-require-values-review-error-trace',
          'During delayed review, hypothetical `route_assignments(route_no integer, lead_driver text NOT NULL, backup_driver text)` receives proposed row `(8, NULL, \'Kai\')`. The exact supplied replacement token for lead_driver is `\'Rina\'`. Trace the rejection to one field, then state whether that replacement crosses the assessed presence boundary.',
          'The response must identify lead_driver as the sole failing field because it is null, then accept the supplied non-null text token as present. It must not claim the optional backup_driver or the route number caused the rejection.',
          'The row is rejected because lead_driver is NULL despite its NOT NULL declaration. Replacing that field with the supplied token `\'Rina\'` gives it a present text value, so it passes this presence check.',
          true
        ),
        written(
          'pg-sql-require-values-review-revised-optionality',
          'During delayed review, a permit schema revision changes `secondary_contact` from required to optional while `site_address` remains required. Rewrite the obsolete definitions `site_address text NOT NULL, secondary_contact text NOT NULL`.',
          'The response must retain NOT NULL on site_address and remove it from secondary_contact, without changing either type or adding other constraints.',
          'site_address text NOT NULL,\nsecondary_contact text',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-create-table', 'pg-sql-test-null'],
    },
    sourceEntries: [
      {
        source_anchor: 'PostgreSQL 18 §5.5.2 “Not-Null Constraints”; https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-NOT-NULL',
        source_atom: 'A not-null constraint forbids a column from assuming the null value and is written after the column type.',
        source_role: 'direct',
        verdict: 'supported',
        conditions: 'Attach the constraint only when the supplied schema rule requires a value.',
      },
      {
        source_anchor: 'PostgreSQL 18 §§4.1.2.1 and 4.1.2.6 “String Constants” and “Numeric Constants”, plus §9.2 “Comparison Functions and Operators”; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-STRINGS; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-NUMERIC; https://www.postgresql.org/docs/18/functions-comparison.html',
        source_atom: 'PostgreSQL has ordinary string and numeric literal values distinct from NULL’s missing-or-unknown meaning, so zero and empty text are present values for a NOT NULL test.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Keep the assessed rule to presence. Do not imply that NOT NULL validates content, range, or distinctness.',
      },
    ],
    representation: {
      relationship: 'Each field card marked required maps to the NOT NULL token after its type; optional cards do not.',
      decision: 'Use side-by-side literal declarations and proposed-value traces because exact token placement and the null boundary are the relevant evidence.',
      learner_action: 'Mark supplied required fields, add NOT NULL only there, then classify null versus present proposed values.',
      text_alternative: 'The DDL and examples explicitly pair required and optional fields and enumerate null, zero, and empty-text cases.',
      source_anchor: 'PostgreSQL 18 §5.5.2 and null semantics; version-pinned URLs in source entries.',
      reason: 'A diagram would not clarify the one-token column mapping or the binary null-versus-present test beyond the structured declarations and value cases.',
    },
    terms: [
      {
        term: 'not-null constraint',
        first_use: 'Opening paragraph of the exposition',
        classification: 'defined-locally',
        definition_or_anchor: 'A column constraint that rejects the null value; PostgreSQL 18 §5.5.2.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-enforce-relationships',
    title: 'Enforce Parent–Child Relationships',
    summary: 'Declare a PostgreSQL foreign key in the child, point it at a supplied primary-key parent, and preserve the stated nullability.',
    tags: ['postgresql', 'sql', 'schema', 'foreign-key', 'referential-integrity'],
    kp: {
      id: 'pg-sql-enforce-relationships-core',
      title: 'A foreign key requires each non-null child key to match an eligible parent key',
      exposition: lines(
        'A **foreign key** lets PostgreSQL enforce a relationship rather than trusting every client to remember it. The child is the **referencing table** that stores the foreign-key value. The parent is the **referenced table** that owns the eligible target key.',
        '',
        '```sql',
        'CREATE TABLE members (',
        '    member_id integer PRIMARY KEY,',
        '    member_name text NOT NULL',
        ');',
        '',
        'CREATE TABLE loans (',
        '    loan_id integer PRIMARY KEY,',
        '    member_id integer NOT NULL REFERENCES members(member_id)',
        ');',
        '```',
        '',
        'Here `loans.member_id` is the child key and `members.member_id` is the parent target. PostgreSQL rejects a non-null loan member ID that is absent from the parent key set. PostgreSQL supports several eligible parent-key forms; this introductory lesson always supplies the parent column as a `PRIMARY KEY` so the target is unambiguous.',
        '',
        '`REFERENCES` alone does **not** require a child value. A null child key ordinarily avoids the match requirement. Add `NOT NULL` when every child must name a parent; omit it when the relationship is genuinely optional.',
        '',
        'A foreign key documents and enforces the permitted relationship, but it does not automatically run a join or copy parent values into the child. Queries still join the two tables explicitly when they need combined columns.'
      ),
      examples: [
        lines(
          'Use the attached foreign-key trace as evidence. Begin with hypothetical child value M2, pass its required-value stage, then find M2 in parent `members(member_id integer PRIMARY KEY)` keys M1 and M2; the row is accepted. Repeating the trace for M9 reaches no parent key and is rejected. A null child stops at the NOT NULL stage because this relationship is required.'
        ),
        lines(
          'A hypothetical `employees.manager_id` is optional and references `employees.employee_id`, which is a primary key. A top-level employee may have null manager_id. Any non-null manager_id must still match an existing employee. Adding NOT NULL would wrongly eliminate the stated top-level case.'
        ),
        lines(
          'A hypothetical `reservations.tool_id` is intended to reference `tools.tool_id`, but the supplied parent definition is only `tool_id integer`. In this introductory design, first repair the parent identifier to `tool_id integer PRIMARY KEY`; then declare the child reference in reservations.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-enforce-relationships-direction',
          'The parent is `CREATE TABLE departments (department_id integer PRIMARY KEY);`. Inside `CREATE TABLE employees (...)`, which unqualified child-column declaration has the matching type and points in the correct direction?',
          [
            '`department_id integer REFERENCES departments(department_id)`',
            '`department_id text REFERENCES departments(department_id)`',
            '`department_id integer REFERENCES employees(department_id)`',
            '`departments.department_id integer REFERENCES employees(department_id)`',
          ],
          0,
          'Inside CREATE TABLE employees, the child column name is unqualified. Its integer type matches the supplied integer parent key, and REFERENCES points to departments.'
        ),
        written(
          'pg-sql-enforce-relationships-construct',
          'Hypothetical design task: parent table `authors` needs `author_id integer` as its primary key. Child table `books` needs `book_id integer` as its primary key and required `author_id integer` referencing the parent. The prompt requires creating authors first and books second; write both CREATE TABLE statements in that supplied order.',
          'The response must create authors before books, make both supplied IDs primary keys, and declare `books.author_id integer NOT NULL REFERENCES authors(author_id)` or an equivalent table-level FOREIGN KEY. Whitespace and keyword case may vary.',
          'CREATE TABLE authors (\n    author_id integer PRIMARY KEY\n);\n\nCREATE TABLE books (\n    book_id integer PRIMARY KEY,\n    author_id integer NOT NULL REFERENCES authors(author_id)\n);'
        ),
        multipleChoice(
          'pg-sql-enforce-relationships-null-boundary',
          'Hypothetical `tasks.assignee_id` is nullable and declared `REFERENCES people(person_id)`. Parent keys are P1 and P2. Which proposed child value ordinarily avoids the foreign-key match requirement?',
          [
            '`NULL`',
            '`P9`',
            '`P0`',
            '`missing-person`',
          ],
          0,
          'A nullable foreign-key column ordinarily permits null. Each supplied non-null value must match a parent key and these three do not.'
        ),
        written(
          'pg-sql-enforce-relationships-eligible-target',
          'A hypothetical parent table is `zones(zone_code text, label text)`, with no constraints. Child `sensors.zone_code` must reference one uniquely identified zone. Explain why `REFERENCES zones(zone_code)` is not yet a valid target design and give the minimal parent-column repair used in this course.',
          'The answer must say the supplied ordinary parent column lacks the primary-key guarantee required by this introductory design and repair it to `zone_code text PRIMARY KEY`. It must not put the parent guarantee on the child.',
          '`zones.zone_code` is only an ordinary column in the draft. Declare it `zone_code text PRIMARY KEY`, then reference that parent key from the child.'
        ),
        multipleChoice(
          'pg-sql-enforce-relationships-review-required-child',
          'During delayed review, every hypothetical `payments` row must name an existing invoice. Which child declaration enforces both existence of a value and a matching parent?',
          [
            '`invoice_id integer REFERENCES invoices(invoice_id)`',
            '`invoice_id integer NOT NULL REFERENCES invoices(invoice_id)`',
            '`invoice_id integer NOT NULL`',
            '`invoice_id integer PRIMARY KEY REFERENCES payments(invoice_id)`',
          ],
          1,
          'NOT NULL enforces presence and REFERENCES enforces that the non-null value occurs in the eligible parent key.',
          true
        ),
        written(
          'pg-sql-enforce-relationships-review-evaluate',
          'During delayed review, hypothetical `venues(venue_code PRIMARY KEY)` contains V1 and V3. `events.venue_code` is nullable and references that key. Classify proposed event values V3, V8, and null, and explain each decision.',
          'The answer must accept V3 because it matches, reject V8 because it is a non-null absent key, and accept null because the child column was explicitly supplied as nullable. The three reasons must be distinguished.',
          'V3 is accepted because the parent key exists. V8 is rejected because no parent V8 exists. NULL is accepted because this foreign-key column is nullable, so the optional relationship is absent.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-enforce-table-rules', 'pg-sql-require-values'],
    },
    visual: {
      type: 'flow',
      id: 'postgresql-foreign-key-map',
      title: 'Trace a child key to its parent guarantee',
      subtitle: 'Presence and parent matching are separate checks',
      caption: 'A non-null child value must reach an eligible parent key; NOT NULL separately decides whether the child value may be absent.',
      alt: 'A four-stage foreign-key trace: read the child key, apply NOT NULL when the relationship is required, trace a non-null value to the supplied primary-key parent target, then accept a match or reject an absent parent key.',
      eyebrow: 'FOREIGN-KEY TRACE',
      accent: '#176b5b',
      stages: [
        {
          heading: 'Child key',
          body: 'Read the proposed value in the referencing table.',
        },
        {
          heading: 'NULL boundary',
          body: 'Optional: accept NULL. Required: NOT NULL rejects it.',
        },
        {
          heading: 'Eligible parent',
          body: 'Trace a non-null value to the supplied PRIMARY KEY target.',
        },
        {
          heading: 'Database verdict',
          body: 'Match: accept. No match: reject the proposed row.',
        },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:29; PostgreSQL 18 §3.3 “Foreign Keys”, complete section; https://www.postgresql.org/docs/18/tutorial-fk.html',
        source_atom: 'A primary-key parent and child REFERENCES declaration let PostgreSQL maintain referential integrity by rejecting a child key absent from the parent.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Keep the lesson focused on parent/child references; the tutorial’s simple example does not cover all other constraint families or advanced referential actions.',
      },
      {
        source_anchor: 'PostgreSQL 18 §5.5.5 “Foreign Keys”, opening through parent-key eligibility and nullability paragraphs; https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-FK',
        source_atom: 'A foreign key requires non-null referencing values to match referenced values; referenced columns need an eligible parent guarantee, while nullable child keys ordinarily need not match unless NOT NULL separately requires a value.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Teach child-to-parent direction, use the supplied primary-key parent form, and distinguish nullable from required child references.',
      },
      {
        source_anchor: 'PostgreSQL 18 §3.3 and §5.5.5 synthesized with constructed member, loan, reservation, and other parent/child schemas; https://www.postgresql.org/docs/18/tutorial-fk.html; https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-FK',
        source_atom: 'The generic referential-integrity rule transfers to hypothetical schemas when parent keys, child keys, and nullability are all supplied.',
        source_role: 'synthesis',
        verdict: 'supported',
        conditions: 'Do not claim a foreign key automatically executes a join or copies parent data into the child.',
      },
    ],
    representation: {
      relationship: 'A child key points toward the supplied primary-key parent; NOT NULL controls whether the pointer may be absent, while REFERENCES controls non-null parent existence.',
      decision: 'Use a short flow visual because direction and the two sequential guarantees are easier to trace than in a broad constraint-comparison table.',
      learner_action: 'Start at the child value, decide whether absence is permitted, and trace each non-null value to the eligible parent key set.',
      text_alternative: 'The exposition’s two CREATE TABLE statements and the first example name the child, parent, valid match, absent key, and null boundary explicitly.',
      source_anchor: 'PostgreSQL 18 §3.3 and §5.5.5; version-pinned URLs in source entries.',
    },
    terms: [
      {
        term: 'foreign key',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'A child-table constraint requiring its non-null key values to match an eligible parent target; PostgreSQL 18 §§3.3 and 5.5.5.',
      },
      {
        term: 'referencing table',
        first_use: 'Opening paragraph of the exposition',
        classification: 'defined-locally',
        definition_or_anchor: 'The child table that stores the foreign-key value; PostgreSQL 18 §5.5.5.',
      },
      {
        term: 'referenced table',
        first_use: 'Opening paragraph of the exposition',
        classification: 'defined-locally',
        definition_or_anchor: 'The parent table that owns the eligible target key; PostgreSQL 18 §5.5.5.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-insert-rows',
    title: 'Insert Rows with Explicit Column Mapping',
    summary: 'Write one-row INSERT statements whose explicit column lists align every supplied value deliberately.',
    tags: ['postgresql', 'sql', 'data-change', 'insert', 'column-mapping'],
    kp: {
      id: 'pg-sql-insert-rows-core',
      title: 'INSERT associates each value left-to-right with its named target column',
      exposition: lines(
        '`INSERT` creates a new table row. An **explicit column list** makes the mapping visible: PostgreSQL associates the first value with the first named column, the second value with the second column, and so on. The named order may differ from the table-definition order.',
        '',
        'Given this hypothetical schema:',
        '',
        '```sql',
        'CREATE TABLE tools (',
        '    tool_id integer,',
        '    tool_name text,',
        '    acquired_on date,',
        '    cost numeric(8, 2)',
        ');',
        '```',
        '',
        'this one-row statement supplies four visible column-to-value pairs:',
        '',
        '```sql',
        'INSERT INTO tools (tool_id, tool_name, acquired_on, cost)',
        'VALUES (17, \'hand drill\', DATE \'2026-07-13\', 18.50);',
        '```',
        '',
        'Read this as four arrows: `tool_id → 17`, `tool_name → \'hand drill\'`, `acquired_on → DATE \'2026-07-13\'`, and `cost → 18.50`. The list and tuple must contain the same number of positions. Each supplied value must sit opposite its intended named target.',
        '',
        'PostgreSQL permits INSERT without a column list, but then values depend on implicit table layout. This course requires the explicit list so a reviewer can audit the mapping directly. The lesson stays intentionally narrow: each task inserts one row and supplies every named target value.'
      ),
      examples: [
        lines(
          'Hypothetical table `maintenance_log(note text, serviced_on date, cost numeric(8, 2))` receives `INSERT INTO maintenance_log (cost, note, serviced_on) VALUES (42.75, \'replace belt\', DATE \'2026-06-10\');`. Trace positions to get cost 42.75, note “replace belt,” and serviced_on 2026-06-10 even though the explicit list differs from the schema order.'
        ),
        lines(
          'For hypothetical `rooms(room_no integer, label text)`, `INSERT INTO rooms (label, room_no) VALUES (\'studio\', 12);` is aligned even though its list reverses the table-definition order. Reading values in table order would be the mistake; read them against the explicit list.'
        ),
        lines(
          'For hypothetical `specimens(specimen_no integer, region text)`, the draft `INSERT INTO specimens (specimen_no, region) VALUES (\'north\', 41);` visibly points “north” at specimen_no and 41 at region. Repair the mapping as `(specimen_no, region) VALUES (41, \'north\')` or change both list order and value order consistently.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-insert-rows-positional-map',
          'For hypothetical `INSERT INTO samples (label, sample_id, measured_on) VALUES (\'north\', 41, DATE \'2026-05-03\');`, which value is stored in `sample_id`?',
          [
            '`41`',
            '`\'north\'`',
            '`DATE \'2026-05-03\'`',
            'The table’s first declared value, regardless of this list',
          ],
          0,
          'Values align left-to-right with the explicit list, so the second value 41 maps to the second named column sample_id.'
        ),
        written(
          'pg-sql-insert-rows-construct-request',
          'Hypothetical table `requests(request_id integer, detail text, priority integer)` needs one row using the supplied SQL tokens `8`, `\'calibrate scale\'`, and `2`. Write an INSERT with the explicit order `(detail, priority, request_id)`.',
          'The answer must name exactly detail, priority, request_id in that order and align the supplied tokens as `\'calibrate scale\'`, `2`, and `8`. Only the column-to-value mapping is graded; equivalent whitespace is accepted.',
          'INSERT INTO requests (detail, priority, request_id)\nVALUES (\'calibrate scale\', 2, 8);'
        ),
        written(
          'pg-sql-insert-rows-construct-delivery',
          'Hypothetical table `deliveries(delivery_id integer, destination text, due_on date)` needs one row using the supplied SQL tokens `29`, `\'annex\'`, and `DATE \'2026-08-01\'`. Write an INSERT whose explicit list intentionally uses `(due_on, delivery_id, destination)`.',
          'The answer must preserve the requested list order and align the supplied tokens as `DATE \'2026-08-01\'`, `29`, and `\'annex\'`. Only their mapping is graded.',
          'INSERT INTO deliveries (due_on, delivery_id, destination)\nVALUES (DATE \'2026-08-01\', 29, \'annex\');'
        ),
        written(
          'pg-sql-insert-rows-repair-count-map',
          'Hypothetical table `readings(reading_id integer, unit text, reading numeric(8, 2))` receives draft `INSERT INTO readings (unit, reading_id, reading) VALUES (\'C\', 31);`. Trace the mapping defect and repair the statement using the supplied numeric token `19.75`.',
          'The response must identify that three named columns have only two values and place `19.75` in the third position, preserving the supplied `\'C\'` and `31` mappings.',
          'The third named target has no value. Use `INSERT INTO readings (unit, reading_id, reading) VALUES (\'C\', 31, 19.75);`.'
        ),
        written(
          'pg-sql-insert-rows-review-error-trace',
          'During delayed review, draft `INSERT INTO inspections (inspected_on, inspection_id, finding) VALUES (44, \'loose hinge\', DATE \'2026-09-02\');` uses the supplied SQL tokens `DATE \'2026-09-02\'`, `44`, and `\'loose hinge\'` in the wrong positions. Trace where each currently points and rewrite the tuple.',
          'The response must state or demonstrate that `44` currently maps to inspected_on, `\'loose hinge\'` to inspection_id, and `DATE \'2026-09-02\'` to finding, then reorder those supplied tokens by target column. Literal construction is not assessed.',
          'The draft maps every value to the wrong target. Use `VALUES (DATE \'2026-09-02\', 44, \'loose hinge\')` with the same explicit list.',
          true
        ),
        multipleChoice(
          'pg-sql-insert-rows-review-arrow-card',
          'During delayed review, an arrow card requires `acquired_on → DATE \'2026-10-05\'`, `label → \'torque wrench\'`, `asset_id → 73`, and `cost → 64.20`. Which single-row mapping follows the displayed list `(label, cost, asset_id, acquired_on)`?',
          [
            '`VALUES (\'torque wrench\', 64.20, 73, DATE \'2026-10-05\')`',
            '`VALUES (DATE \'2026-10-05\', \'torque wrench\', 73, 64.20)`',
            '`VALUES (73, 64.20, \'torque wrench\', DATE \'2026-10-05\')`',
            '`VALUES (\'torque wrench\', 73, DATE \'2026-10-05\', 64.20)`',
          ],
          0,
          'Follow the explicit list left-to-right: label text, cost number, asset ID, then acquired date.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-create-table'],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial.md:20; course-sources/tutorial-sql.md:10; PostgreSQL 18 §2.4 “Populating a Table With Rows”, paragraphs 1-6; https://www.postgresql.org/docs/18/tutorial-populate.html',
        source_atom: 'INSERT adds rows, and an explicit column list allows the named target order to differ from the table-definition order.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Require the explicit list as a course convention without claiming that omission is invalid PostgreSQL syntax.',
      },
      {
        source_anchor: 'PostgreSQL 18 INSERT reference, Synopsis and Description paragraphs 1-3; https://www.postgresql.org/docs/18/sql-insert.html',
        source_atom: 'For INSERT, each expression in a VALUES row is associated left-to-right with the corresponding explicitly named target column.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Scope every lesson task to exactly one VALUES tuple with every named target supplied; do not assess defaults, multiple rows, or conversion behavior here.',
      },
      {
        source_anchor: 'PostgreSQL 18 §§4.1.2.1, 4.1.2.6, and 4.1.2.7 “String Constants”, “Numeric Constants”, and “Constants of Other Types”, plus §8.5.1 “Date/Time Input”; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-STRINGS; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-NUMERIC; https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-GENERIC; https://www.postgresql.org/docs/18/datatype-datetime.html#DATATYPE-DATETIME-INPUT',
        source_atom: 'PostgreSQL defines quoted string constants, numeric constants, and typed constants in the form `type \'string\'`; `DATE \'YYYY-MM-DD\'` supplies explicit date intent using the recommended ISO date order.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Supply the complete SQL literal tokens in every assessment and grade only their positional association with named columns, not literal construction or type conversion.',
      },
    ],
    representation: {
      relationship: 'Each position in the explicit INSERT column list maps left-to-right to the same position in its single VALUES tuple.',
      decision: 'Use aligned code and a positional mapping table in prose because exact token order and literal values are the evidence; a picture would make the mapping less precise.',
      learner_action: 'Draw one arrow from each named position to the value in the same position, then verify the counts and intended meanings.',
      text_alternative: 'The exposition and examples spell out every positional arrow and show complete single-row lists and tuples.',
      source_anchor: 'PostgreSQL 18 §2.4, INSERT Description, §§4.1.2.1/4.1.2.6/4.1.2.7, and §8.5.1; version-pinned URLs in source entries.',
      reason: 'Aligned SQL preserves the exact positional evidence better than an image, while the written arrow trace supplies an equivalent structured representation.',
    },
    terms: [
      {
        term: 'explicit column list',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'The parenthesized target-column names after the INSERT table name, aligned left-to-right with VALUES; PostgreSQL 18 §2.4 and INSERT Description.',
      },
    ],
  }),
];
