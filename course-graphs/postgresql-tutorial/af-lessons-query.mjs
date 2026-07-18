import { multipleChoice, written, validateLessonSpec } from './af-course-helpers.mjs';

const lines = (...parts) => parts.join('\n');

export const queryLessons = [
  validateLessonSpec({
    id: 'pg-sql-expression-result',
    title: 'Your First PostgreSQL Result',
    summary: 'Compute one literal numeric expression with SELECT and give its result column a useful name.',
    tags: ['course-orientation', 'sql', 'postgresql', 'select'],
    kp: {
      id: 'pg-sql-expression-result-core',
      title: 'SELECT can turn one literal numeric expression into a named result',
      exposition: lines(
        'A numeric **literal** is a number written directly in SQL. An **expression** applies an arithmetic operator to numeric literals. PostgreSQL can evaluate one such expression before you have any stored tables.',
        '',
        'A table-free numeric request has three parts:',
        '',
        '1. `SELECT` introduces the expression to evaluate.',
        '2. The numeric literals and operator determine one result value.',
        '3. `AS` assigns a column **alias**, the requested heading for that result.',
        '',
        'Because the request names no table, PostgreSQL evaluates the expression once and returns one row under that heading. The worked example applies this structure to an actual fee calculation.',
        '',
        'Why this matters: in a tool-library setting, the course grows from this tiny named result into a trustworthy overdue-loan report and a verified, all-or-nothing return update. Along the way you will shape rows and columns, connect tables, summarize groups, and check a change before finishing it; each move is unpacked later, while this opening task stays focused on one numeric expression and its heading. Constructing text, Boolean, and date literal tokens is deferred; later prompts supply an exact token whenever they need one.'
      ),
      examples: [
        lines(
          'A hypothetical tool library charges `1.50` per late day. For four days:',
          '',
          '```sql',
          'SELECT 4 * 1.50 AS estimated_fee;',
          '```',
          '',
          'The multiplication produces `6.00`, and the alias makes `estimated_fee` the result heading.'
        ),
        lines(
          'A hypothetical desk starts with 18 passes and receives 7 more:',
          '',
          '```sql',
          'SELECT 18 + 7 AS available_passes;',
          '```',
          '',
          'The addition produces `25` under the single heading `available_passes`.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-expression-result-acq-predict',
          'Hypothetical setup: there is no schema and there are no stored rows. A fee is 2.25 per day for 6 days. What value is returned under `fee` by `SELECT 6 * 2.25 AS fee;`?',
          ['13.50', '8.25', '6 * 2.25', '2.25'],
          0,
          'The numeric literals are multiplied once, so the named result value is 13.50.'
        ),
        written(
          'pg-sql-expression-result-acq-sum',
          'Hypothetical setup: there is no schema and there are no stored rows. A workshop has 14 safety glasses and receives 9 more. Write one PostgreSQL SELECT, with no FROM clause, that adds the two numeric literals and names the one result column `glasses_available`.',
          'The answer must use SELECT with an addition expression containing both supplied literals and `AS glasses_available`; either operand order is accepted. Returning only the already-computed literal 23 does not demonstrate the required expression operation.',
          'SELECT 14 + 9 AS glasses_available;'
        ),
        multipleChoice(
          'pg-sql-expression-result-acq-repair-alias',
          'Hypothetical setup: there is no schema and there are no stored rows. A draft `SELECT 18 / 3;` calculates the requested value but omits the required heading `team_size`. Which repair preserves the division and supplies that heading?',
          [
            'SELECT 18 / 3 AS team_size;',
            'SELECT 18 / 3;',
            'SELECT 6 AS team_size;',
            '18 / 3 AS team_size;',
          ],
          0,
          '`SELECT 18 / 3 AS team_size;` keeps the required division expression and uses AS to name its one result column.'
        ),
        written(
          'pg-sql-expression-result-acq-difference',
          'Hypothetical setup: there is no schema and there are no stored rows. A class has 32 seats and 5 are unavailable. Write one PostgreSQL SELECT that subtracts the numeric literals and names the one result column `usable_seats`.',
          'The answer must use SELECT with the subtraction expression `32 - 5` and `AS usable_seats`; merely selecting the final literal 27 does not satisfy the requested operation.',
          'SELECT 32 - 5 AS usable_seats;'
        ),
        written(
          'pg-sql-expression-result-review-remaining',
          'Delayed-review transfer: there is no schema and there are no stored rows. A lab prepares 3 trays of 8 tubes plus 2 spare tubes. Write one PostgreSQL SELECT that computes the complete amount in one expression and returns it under `tubes_prepared`.',
          'The answer must use one numeric expression equivalent to `3 * 8 + 2` with `AS tubes_prepared`; selecting only the already-computed value 26 does not demonstrate the requested operations.',
          'SELECT 3 * 8 + 2 AS tubes_prepared;',
          true
        ),
        multipleChoice(
          'pg-sql-expression-result-review-repair-operator',
          'Delayed-review diagnosis: there is no schema and there are no stored rows. A floor is 12 meters by 7 meters, but the draft `SELECT 12 + 7 AS floor_area;` returns 19. Which revision computes the requested area while keeping the heading?',
          [
            'SELECT 12 * 7 AS floor_area;',
            'SELECT 12 + 7 AS floor_area;',
            'SELECT 84;',
            '12 * 7 AS floor_area;',
          ],
          0,
          'Area requires multiplication; the complete SELECT keeps the required operation and column alias.',
          true
        ),
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial-sql.md:11 → PostgreSQL 18 SELECT, “Omitted FROM Clauses” (https://www.postgresql.org/docs/18/sql-select.html#SQL-SELECT-OMITTED-FROM)',
        source_atom: 'PostgreSQL permits an omitted FROM clause for computing simple expressions and shows SELECT 2+2 producing one result row.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.3.1–7.3.2 (https://www.postgresql.org/docs/18/queries-select-lists.html#QUERIES-SELECT-LIST-ITEMS)',
        source_atom: 'A select list can contain constant arithmetic expressions, and AS assigns output-column labels.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §9.3 (https://www.postgresql.org/docs/18/functions-math.html#FUNCTIONS-MATH-OP-TABLE)',
        source_atom: 'PostgreSQL provides arithmetic operators for numeric expressions, including addition, subtraction, multiplication, and division.',
        source_role: 'direct',
        verdict: 'supported',
      },
    ],
    representation: {
      relationship: 'The one numeric expression becomes one result value, and its alias supplies the result-column heading.',
      decision: 'Write the requested arithmetic operation after SELECT and the requested heading after AS.',
      learner_action: 'Trace the numeric operation to its value and then to its alias in the one-row result.',
      text_alternative: 'Each short worked query is paired with a one-column result and prose naming its operation, value, and heading.',
      source_anchor: 'PostgreSQL 18 SELECT “Omitted FROM Clauses” and §7.3 “Select Lists”',
      reason: 'A separate diagram would duplicate the direct expression-to-value-to-heading trace already visible in each one-column result table.',
    },
    terms: [
      {
        term: 'literal',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'A number written directly in SQL for this orientation lesson.',
      },
      {
        term: 'expression',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'A combination of values and operators that produces another value.',
      },
      {
        term: 'alias',
        first_use: 'Exposition after the first result table',
        classification: 'defined-locally',
        definition_or_anchor: 'A result-column heading chosen for this query with AS.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-project-columns',
    title: 'Return Only the Requested Columns',
    summary: 'Use the SELECT list to choose result columns and put them in the required order.',
    tags: ['sql', 'postgresql', 'select', 'projection'],
    kp: {
      id: 'pg-sql-project-columns-core',
      title: 'The SELECT list defines the result’s column shape',
      exposition: lines(
        'A stored table can contain more fields than an answer needs. The comma-separated expressions after `SELECT` form the **select list**, which determines both the number of result columns and their left-to-right order.',
        '',
        'Treat a requested output shape as a contract. Read its fields from left to right, name the matching source expression for each field, and omit fields the contract does not request. Unless a later operation changes row cardinality, each source row contributes its selected values in that declared order.',
        '',
        '`SELECT *` instead emits every column produced by the table expression, so it does not meet a fixed two-column contract and can change shape if the table later gains a column.',
        '',
        'PostgreSQL can treat a bare table name in the select list as a whole-row composite value. A request such as `SELECT inventory FROM inventory;` might therefore be valid, but it produces one composite column—not separate requested fields. Diagnose that as the wrong result shape, not necessarily invalid syntax. The worked example applies these rules to a concrete four-column source and a two-column contract.'
      ),
      examples: [
        lines(
          'Use the attached diagram as evidence. Trace the source shape `tools(tool_id, tool_name, category, replacement_cost)` through the two-item select list, which chooses `tool_id` first and `tool_name` second:',
          '',
          '```sql',
          'SELECT tool_id, tool_name FROM tools;',
          '```',
          '',
          'The diagram shows the resulting two-column shape as `tool_id`, then `tool_name`; the other source columns do not appear as separate result columns.'
        ),
        lines(
          'Hypothetical `members(member_id integer, member_name text, neighborhood text)` contains `(3, \'Ari\', \'north\')` and `(7, \'Bo\', \'south\')`. The requested order is name first, ID second:',
          '',
          '```sql',
          'SELECT member_name, member_id FROM members;',
          '```',
          '',
          'The result headings are `member_name`, then `member_id`, even though the table definition lists the ID first.'
        ),
        lines(
          'For the supplied `tools` table, an export contract asks for `category` followed by `replacement_cost`:',
          '',
          '```sql',
          'SELECT category, replacement_cost FROM tools;',
          '```',
          '',
          'Each source row contributes exactly those two values; tool identifiers and names are deliberately absent.'
        ),
      ],
      problems: [
        written(
          'pg-sql-project-columns-acq-products',
          'Hypothetical schema: `products(product_id integer, product_name text, price numeric, aisle text)`. Rows are `(1, \'Tape\', 3.50, \'A\')` and `(2, \'Glue\', 4.25, \'B\')`. Write a query returning only `product_name` then `price`, in that order, for every row.',
          'The query must use `SELECT product_name, price FROM products;` or an equivalent statement with exactly those output columns in that order.',
          'SELECT product_name, price FROM products;'
        ),
        multipleChoice(
          'pg-sql-project-columns-acq-students',
          'Hypothetical schema: `students(student_id integer, full_name text, cohort text)`. Rows are `(8, \'Mina\', \'red\')` and `(9, \'Omar\', \'blue\')`. The output contract is `cohort` then `full_name`, with no ID. Which query matches it?',
          [
            'SELECT cohort, full_name FROM students;',
            'SELECT full_name, cohort FROM students;',
            'SELECT * FROM students;',
            'SELECT students FROM students;',
          ],
          0,
          '`SELECT cohort, full_name FROM students;` has exactly the two requested columns in the requested order.'
        ),
        written(
          'pg-sql-project-columns-acq-parcels',
          'Hypothetical schema: `parcels(parcel_id integer, destination text, mass_kg numeric, status text)`. Rows are `(41, \'Oak\', 2.2, \'ready\')` and `(42, \'Pine\', 3.1, \'held\')`. Write a query whose result contains only `parcel_id` and then `status`, in that order, for each row.',
          'The answer must list `parcel_id, status` after SELECT and use `FROM parcels`; it must omit destination and mass_kg.',
          'SELECT parcel_id, status FROM parcels;'
        ),
        multipleChoice(
          'pg-sql-project-columns-acq-instruments',
          'Hypothetical schema: `instruments(code text, family text, insured_value numeric)`. The row is `(\'V7\', \'strings\', 900.00)`. What is the result shape of `SELECT family, code FROM instruments;`?',
          [
            'Two columns, `family` then `code`, containing `(strings, V7)`',
            'Two columns, `code` then `family`, containing `(V7, strings)`',
            'All three table columns',
            'One composite column named `instruments`',
          ],
          0,
          'The select-list order determines the two output columns and their corresponding values.'
        ),
        written(
          'pg-sql-project-columns-review-observatory',
          'Delayed-review repair. Hypothetical schema: `observations(observation_id integer, star_name text, magnitude numeric, observed_on date)`. An export requires the stable shape `observed_on`, then `star_name`, but the draft uses `SELECT * FROM observations;`. Rewrite the query and explain why the draft could violate the contract if a new source column were added.',
          'The repair must select exactly `observed_on, star_name` in that order from observations and explain that `*` returns every source column, so its output shape can expand.',
          'SELECT observed_on, star_name FROM observations; The draft returns all source columns and would also expose a later-added column, while the explicit select list keeps the two-column contract.',
          true
        ),
        multipleChoice(
          'pg-sql-project-columns-review-campsite',
          'Delayed-review diagnosis. Hypothetical schema: `campsites(site_no integer, loop_name text, nightly_fee numeric, has_power boolean)` with row `(4, \'cedar\', 28.00, true)`. A result inspector reports one composite column containing the entire row, but the contract requires two separate columns headed `has_power` then `site_no`. Which query repairs that result representation?',
          [
            'SELECT has_power, site_no FROM campsites;',
            'SELECT site_no, has_power FROM campsites;',
            'SELECT * FROM campsites;',
            'SELECT campsites FROM campsites;',
          ],
          0,
          '`SELECT has_power, site_no FROM campsites;` produces the two requested separate columns in the requested order; a bare table name produces one composite value.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-expression-result'],
    },
    visual: {
      type: 'flow',
      id: 'pg-sql-project-columns-flow',
      title: 'Source Columns Become a Smaller Result',
      alt: 'Three stages show a four-column tools schema or source shape, a two-item SELECT list, and a two-column result in the same requested order.',
      subtitle: 'The select list controls both membership and left-to-right result order.',
      caption: 'Omitted source columns do not appear as separate columns in this result, although an expression could still use their values.',
      stages: [
        { heading: 'Source table', body: 'tool_id, tool_name, category, replacement_cost' },
        { heading: 'SELECT list', body: 'Choose tool_id first and tool_name second' },
        { heading: 'Result shape', body: 'Two columns: tool_id, then tool_name' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial-sql.md:11 → PostgreSQL 18 §2.5 (https://www.postgresql.org/docs/18/tutorial-select.html#TUTORIAL-SELECT)',
        source_atom: 'The tutorial defines the select list as the columns to return, shows an explicit ordered column list, and defines * as all columns.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.3.1 (https://www.postgresql.org/docs/18/queries-select-lists.html#QUERIES-SELECT-LIST-ITEMS)',
        source_atom: 'The select list determines output columns and is an ordered comma-separated list of value expressions or column names.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'A bare table name can be a valid whole-row composite expression in PostgreSQL, but it does not satisfy a contract for separate named columns.',
      },
    ],
    representation: {
      relationship: 'Many source columns map through an ordered select list into a smaller ordered result.',
      decision: 'Use explicit column names when the requested output contract names specific fields; avoid * for a fixed shape.',
      learner_action: 'Mark each surviving source column and trace its select-list position into the result.',
      text_alternative: 'The worked examples show complete source schemas, exact select lists, and resulting headings in prose and tables.',
      source_anchor: 'PostgreSQL 18 §2.5 “Querying a Table” and §7.3.1 “Select-List Items”',
    },
    terms: [
      {
        term: 'select list',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'The comma-separated output expressions written after SELECT.',
      },
      {
        term: 'composite value',
        first_use: 'Final exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'One row-shaped value containing a table row’s fields rather than several separate result columns.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-filter-rows',
    title: 'Keep Rows That Meet One Condition',
    summary: 'Use one WHERE comparison to retain exactly the rows that satisfy a stated cutoff or category.',
    tags: ['sql', 'postgresql', 'where', 'filtering'],
    kp: {
      id: 'pg-sql-filter-rows-core',
      title: 'WHERE evaluates a condition for every source row',
      exposition: lines(
        'A **predicate** is a condition whose outcome determines whether a row is kept. A `WHERE` clause applies its predicate to every row produced by `FROM` and retains the rows for which the condition is true.',
        '',
        'Trace a filter row by row: read the row’s value, evaluate the predicate, and mark the row kept only when the result is true. The comparison operator encodes the boundary rule. A strict `<` excludes a value equal to the cutoff, while `<=` includes that equality case.',
        '',
        'Match the comparison value to the column type. Write numeric literals without quotes; PostgreSQL may coerce a quoted constant when a numeric column supplies enough type context, but quoting hides the intended numeric type. A real `date` column instead needs a date-valued expression.',
        '',
        'Putting a comparison in the select list returns a Boolean value for each row; it does not remove rows. Row selection belongs in `WHERE`. The worked example supplies actual rows and requires the boundary trace.'
      ),
      examples: [
        lines(
          'Use the attached diagram as evidence. Trace loans 201, 202, and 203 with `due_day` values 18, 20, and 23 through the predicate `due_day < 20`:',
          '',
          '```sql',
          'SELECT loan_id, due_day FROM loans WHERE due_day < 20;',
          '```',
          '',
          'The diagram tests the predicate separately for all three source rows and shows only loan 201 reaching the result; the boundary row at 20 is discarded.'
        ),
        lines(
          'Hypothetical `tools(tool_id integer, replacement_cost numeric)` contains `(1, 49.99)`, `(2, 50.00)`, and `(3, 75.00)`. To keep costs at least 50:',
          '',
          '```sql',
          'SELECT tool_id, replacement_cost',
          'FROM tools',
          'WHERE replacement_cost >= 50;',
          '```',
          '',
          'Rows 2 and 3 survive. `>=` deliberately includes the 50.00 boundary.'
        ),
        lines(
          'Hypothetical `members(member_id integer, category text)` contains `(4, \'adult\')`, `(5, \'youth\')`, and `(6, \'adult\')`. To keep the exact supplied category value:',
          '',
          '```sql',
          "SELECT member_id FROM members WHERE category = 'adult';",
          '```',
          '',
          'The result contains member IDs 4 and 6. The dataset stipulates ordinary case-sensitive category values.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-filter-rows-acq-batches',
          'Hypothetical schema: `batches(batch_id integer, weight_kg numeric)`. Rows are `(1, 9.5)`, `(2, 10.0)`, `(3, 12.0)`. Requirement: return IDs whose weight is strictly below 10.0. Which WHERE clause is correct?',
          ['WHERE weight_kg < 10.0', 'WHERE weight_kg <= 10.0', 'WHERE weight_kg > 10.0', 'SELECT weight_kg < 10.0'],
          0,
          'Strictly below requires <, so only batch 1 survives and the boundary row is excluded.'
        ),
        written(
          'pg-sql-filter-rows-acq-rooms',
          'Hypothetical schema: `rooms(room_id integer, capacity integer, wing text)`. Rows are `(10, 20, \'east\')`, `(11, 35, \'west\')`, `(12, 35, \'east\')`. Write a complete query returning `room_id` and `capacity` for every room whose capacity is at least 35.',
          'The answer must select the two requested columns from rooms and use `WHERE capacity >= 35`; rows 11 and 12 should qualify.',
          'SELECT room_id, capacity FROM rooms WHERE capacity >= 35;'
        ),
        multipleChoice(
          'pg-sql-filter-rows-acq-tickets',
          'Hypothetical schema: `tickets(ticket_id integer, priority text)`. Rows are `(31, \'high\')`, `(32, \'low\')`, `(33, \'high\')`. Requirement: return ticket IDs whose priority equals the supplied text `high`. Which query does that?',
          [
            "SELECT ticket_id FROM tickets WHERE priority = 'high';",
            "SELECT ticket_id, priority = 'high' FROM tickets;",
            'SELECT ticket_id FROM tickets WHERE priority > 0;',
            'SELECT high FROM tickets;',
          ],
          0,
          'The equality predicate belongs in WHERE and the text constant is single-quoted.'
        ),
        written(
          'pg-sql-filter-rows-acq-readings',
          'Hypothetical schema: `readings(reading_id integer, temperature_c numeric)`. Rows are `(51, 17.5)`, `(52, 18.0)`, `(53, 19.2)`. Write a query returning both columns for readings at or below 18.0, and state which IDs survive.',
          'The query must use `WHERE temperature_c <= 18.0`; the stated surviving IDs must be 51 and 52.',
          'SELECT reading_id, temperature_c FROM readings WHERE temperature_c <= 18.0; IDs 51 and 52 survive.'
        ),
        written(
          'pg-sql-filter-rows-review-archive',
          'Delayed-review case. Hypothetical schema: `archive_boxes(box_id integer, year_end integer)`. Rows are `(81, 1999)`, `(82, 2000)`, `(83, 2001)`. Write a query returning both columns only for boxes whose `year_end` is earlier than 2000, and identify the result row.',
          'The answer must use `WHERE year_end < 2000` and identify box 81 as the sole result.',
          'SELECT box_id, year_end FROM archive_boxes WHERE year_end < 2000; The result is (81, 1999).',
          true
        ),
        multipleChoice(
          'pg-sql-filter-rows-review-trains',
          'Delayed-review case. Hypothetical schema: `trains(train_no integer, platform integer)`. Rows are `(7, 4)`, `(8, 5)`, `(9, 6)`. Requirement: retain trains assigned to platform 5 exactly. Which condition has the requested boundary?',
          ['WHERE platform = 5', 'WHERE platform >= 5', 'WHERE platform < 5', 'SELECT platform = 5'],
          0,
          'Equality in WHERE retains only train 8, whose supplied platform is exactly 5.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-project-columns'],
    },
    visual: {
      type: 'flow',
      id: 'pg-sql-filter-rows-flow',
      title: 'A WHERE Predicate Tests Every Row',
      alt: 'Three stages show source loan rows, evaluation of due_day less than 20 for each row, and retention of only loan 201.',
      subtitle: 'The comparison is applied row by row before the result is projected.',
      caption: 'Changing < to <= changes the fate of the boundary row with due_day 20.',
      stages: [
        { heading: 'Source rows', body: 'Loans 201, 202, 203 have due_day 18, 20, 23' },
        { heading: 'Test predicate', body: 'Evaluate due_day < 20 separately for each loan' },
        { heading: 'Keep matches', body: 'Only loan 201 satisfies the strict cutoff' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial-sql.md:11 → PostgreSQL 18 §2.5 (https://www.postgresql.org/docs/18/tutorial-select.html#TUTORIAL-SELECT)',
        source_atom: 'A WHERE qualification contains a Boolean expression and returns only rows for which it is true.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.2.2 (https://www.postgresql.org/docs/18/queries-table-expressions.html#QUERIES-WHERE)',
        source_atom: 'Each row from FROM is checked against the search condition and qualifying rows are retained.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Example column types are stated; integer due_day comparisons cannot be silently transferred to date columns. Exact quoted text tokens appear in complete examples or multiple-choice options, so learners are not asked to construct their quoting.',
      },
      {
        source_anchor: 'PostgreSQL 18 §10.2, operator type resolution (https://www.postgresql.org/docs/18/typeconv-oper.html)',
        source_atom: 'During operator resolution, an unknown-type literal can be assumed to have the same type as the known operand, which explains why a quoted numeric constant can be coerced in a numeric comparison.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The coercion depends on operator/type context; writing numeric constants as numeric literals communicates intent directly.',
      },
    ],
    representation: {
      relationship: 'One source row enters one predicate evaluation, which decides whether that row reaches the result.',
      decision: 'Choose the comparison operator whose inclusive or exclusive boundary matches the requirement.',
      learner_action: 'Evaluate the predicate against every supplied row and mark each row kept or discarded.',
      text_alternative: 'The worked examples and exercises list every source row, the exact comparison, and the surviving IDs.',
      source_anchor: 'PostgreSQL 18 §2.5 “Querying a Table” and §7.2.2 “The WHERE Clause”',
    },
    terms: [
      {
        term: 'predicate',
        first_use: 'Opening exposition sentence',
        classification: 'defined-locally',
        definition_or_anchor: 'A condition whose outcome determines whether a row is kept.',
      },
      {
        term: 'WHERE',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'The query clause that applies a predicate to source rows and retains those satisfying it; defined in the opening exposition.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-combine-predicates',
    title: 'Match a Multi-Condition Rule',
    summary: 'Translate a multi-part rule into an explicitly grouped PostgreSQL WHERE predicate.',
    tags: ['sql', 'postgresql', 'where', 'boolean-logic'],
    kp: {
      id: 'pg-sql-combine-predicates-core',
      title: 'Parentheses make a multi-condition business rule explicit',
      exposition: lines(
        'PostgreSQL combines Boolean predicates with `AND`, `OR`, and `NOT`. `AND` requires both sides, `OR` requires at least one side, and `NOT` reverses a Boolean condition. **Precedence** is the built-in grouping used when parentheses are absent: PostgreSQL applies `NOT` before `AND`, and `AND` before `OR`.',
        '',
        'Use parentheses to show the business rule instead of relying on a reader to remember precedence. Every tested field in the supplied practice rows has a concrete value, so each atomic test here is either true or false:',
        '',
        '`loan_flags(loan_id integer, status text, days_late integer, urgent boolean)`',
        '',
        'The rule is “keep open loans that are either overdue or urgent”:',
        '',
        '```sql',
        'SELECT loan_id',
        'FROM loan_flags',
        "WHERE status = 'open'",
        '  AND (days_late > 0 OR urgent = true);',
        '```',
        '',
        'Without the parentheses, `status = \'open\' AND days_late > 0 OR urgent = true` is parsed as `(open AND overdue) OR urgent`. That broader rule admits an urgent closed row. Parentheses preserve the stated cohort.',
        '',
        '`NOT` can cover one test or a parenthesized group. For example, `NOT (category = \'power\' OR category = \'garden\')` excludes both named categories. Every listed practice row supplies a value for every tested field.'
      ),
      examples: [
        lines(
          'Hypothetical `member_flags(member_id integer, active boolean, neighborhood text)` contains `(1, true, \'north\')`, `(2, true, \'east\')`, `(3, false, \'south\')`, and `(4, true, \'south\')`; every field shown has a supplied value.',
          '',
          '```sql',
          'SELECT member_id FROM member_flags',
          "WHERE active = true AND (neighborhood = 'north' OR neighborhood = 'south');",
          '```',
          '',
          'Members 1 and 4 satisfy both the active requirement and one allowed-neighborhood alternative. Member 3 is south but fails the active requirement.'
        ),
        lines(
          'Hypothetical `supply_items(item_id integer, category text, cost numeric)` contains categories `office`, `power`, and `garden`, with a supplied category and cost on every row. The rule is “cost at most 100 and category is neither power nor garden”:',
          '',
          '```sql',
          'SELECT item_id FROM supply_items',
          "WHERE cost <= 100",
          "  AND NOT (category = 'power' OR category = 'garden');",
          '```',
          '',
          'The parentheses make `NOT` apply to the complete disallowed-category group.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-combine-predicates-acq-shipments',
          'Hypothetical schema: `shipments(shipment_id integer, status text, fragile boolean, weight_kg numeric)`. Every listed field has a value. Rows: `(1, \'ready\', true, 8)`, `(2, \'ready\', false, 25)`, `(3, \'held\', true, 7)`, `(4, \'ready\', false, 10)`. Requirement: keep ready shipments that are fragile or weigh more than 20 kg. Which predicate matches exactly?',
          [
            "WHERE status = 'ready' AND (fragile = true OR weight_kg > 20)",
            "WHERE status = 'ready' AND fragile = true OR weight_kg > 20",
            "WHERE status = 'ready' OR (fragile = true AND weight_kg > 20)",
            "WHERE NOT status = 'ready' AND (fragile = true OR weight_kg > 20)",
          ],
          0,
          'The status requirement must hold together with either alternative; the explicit parentheses encode that grouping.'
        ),
        written(
          'pg-sql-combine-predicates-acq-events',
          'Hypothetical schema: `events(event_id integer, registration_open boolean, region text)`. Every listed field has a value. Rows: `(10, true, \'west\')`, `(11, true, \'central\')`, `(12, false, \'east\')`, `(13, true, \'east\')`. Write a complete query returning IDs for events whose registration is open and whose region is west or east. Use the exact supplied atomic predicate tokens `registration_open = true`, `region = \'west\'`, and `region = \'east\'`; your task is to combine and group them. State the surviving IDs.',
          'Using the supplied atomic predicate tokens, the query must make open registration mandatory across both region alternatives and identify IDs 10 and 13. The canonical `open AND (west OR east)` grouping or a logically equivalent distributed form is accepted. Do not separately score Boolean or text-literal token construction because those tokens are supplied.',
          "SELECT event_id FROM events WHERE registration_open = true AND (region = 'west' OR region = 'east'); IDs 10 and 13 survive."
        ),
        written(
          'pg-sql-combine-predicates-acq-devices',
          'Hypothetical schema: `devices(device_id integer, kind text, voltage integer)`. Every listed field has a value. Rows: `(21, \'sensor\', 12)`, `(22, \'motor\', 12)`, `(23, \'heater\', 24)`, `(24, \'sensor\', 30)`. Requirement: keep devices at no more than 24 volts while excluding both motor and heater kinds. Use the exact supplied text comparisons `kind = \'motor\'` and `kind = \'heater\'`. Write the query and state the result IDs.',
          'The answer must combine the numeric cutoff with exclusion of both supplied kind comparisons; only ID 21 survives. Accept either one NOT over their parenthesized OR or two separately negated comparisons. Grade Boolean meaning and result, not construction of the supplied quoted tokens.',
          "SELECT device_id FROM devices WHERE voltage <= 24 AND NOT (kind = 'motor' OR kind = 'heater'); Only ID 21 survives."
        ),
        multipleChoice(
          'pg-sql-combine-predicates-acq-diagnose',
          'Hypothetical schema: `requests(request_id integer, state text, delayed boolean, priority text)`. Every listed field has a value. Rows: `(31, \'open\', true, \'normal\')`, `(32, \'closed\', false, \'urgent\')`, `(33, \'open\', false, \'urgent\')`. Requirement: open requests that are delayed or urgent. The proposed predicate is `state = \'open\' AND delayed = true OR priority = \'urgent\'`. Which row demonstrates the grouping bug?',
          ['Request 32, because urgent makes it pass despite being closed', 'Request 31, because delayed rows can never pass', 'Request 33, because OR always excludes urgent rows', 'No row; the proposed predicate is exact'],
          0,
          'AND binds before OR, so the unparenthesized urgent alternative admits request 32 without enforcing open state.'
        ),
        written(
          'pg-sql-combine-predicates-review-lab',
          'Delayed-review case. Hypothetical schema: `lab_samples(sample_id integer, sealed boolean, hazard_level integer, rush boolean)`. Every listed field has a value. Rows: `(41, true, 1, false)`, `(42, true, 3, false)`, `(43, false, 1, true)`, `(44, true, 1, true)`. Write a query for sealed samples that either have hazard level at least 3 or are rush samples. Use the exact supplied Boolean comparisons `sealed = true` and `rush = true`, then name the surviving IDs.',
          'The answer must keep the supplied sealed comparison mandatory across both alternatives; IDs 42 and 44 survive and ID 43 must not. Accept the canonical `sealed AND (hazard OR rush)` grouping or a logically equivalent distributed form. Do not separately grade construction of the supplied Boolean token.',
          'SELECT sample_id FROM lab_samples WHERE sealed = true AND (hazard_level >= 3 OR rush = true); IDs 42 and 44 survive.',
          true
        ),
        multipleChoice(
          'pg-sql-combine-predicates-review-bookings',
          'Delayed-review case. Hypothetical schema: `bookings(booking_id integer, confirmed boolean, channel text)`. Every listed field has a value. Rows: `(51, true, \'web\')`, `(52, true, \'phone\')`, `(53, false, \'desk\')`, `(54, true, \'desk\')`. Requirement: confirmed bookings whose channel is neither phone nor desk. Which predicate is exact?',
          [
            "WHERE confirmed = true AND NOT (channel = 'phone' OR channel = 'desk')",
            "WHERE confirmed = true AND channel = 'phone' OR channel = 'desk'",
            "WHERE NOT confirmed = true OR channel = 'web'",
            "WHERE confirmed = true OR NOT (channel = 'phone' OR channel = 'desk')",
          ],
          0,
          'The predicate combining `confirmed = true` with `NOT (channel = ... OR channel = ...)` keeps confirmation mandatory and negates the complete disallowed-channel group, leaving booking 51.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-filter-rows'],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial-sql.md:11 → PostgreSQL 18 §2.5 (https://www.postgresql.org/docs/18/tutorial-select.html#TUTORIAL-SELECT)',
        source_atom: 'The tutorial permits AND, OR, and NOT in a WHERE qualification.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.6 (https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-PRECEDENCE)',
        source_atom: 'PostgreSQL precedence places NOT above AND and AND above OR; parentheses request a different explicit grouping.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Every instructional operand has an explicitly supplied concrete value, so the acquisition cases require only two-valued Boolean reasoning. Exact text and Boolean predicate tokens are supplied in construction prompts; grading targets Boolean grouping rather than literal syntax.',
      },
    ],
    representation: {
      relationship: 'Parentheses bind alternatives into one sub-rule before AND enforces the mandatory condition.',
      decision: 'Identify which conditions are mandatory, which are alternatives, and how far NOT should reach before writing SQL.',
      learner_action: 'Translate the prose rule into grouped Boolean parts and test each supplied row against the complete predicate.',
      text_alternative: 'Worked row lists explicitly compare the parenthesized rule with the broader unparenthesized interpretation.',
      source_anchor: 'PostgreSQL 18 §2.5 and §4.1.6 “Operator Precedence”',
      reason: 'A separate visual would add little beyond the parenthesized SQL and supplied truth cases, which expose the grouping boundary directly.',
    },
    terms: [
      {
        term: 'precedence',
        first_use: 'Opening exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'The built-in grouping order PostgreSQL uses when an expression has no overriding parentheses.',
      },
      {
        term: 'Boolean predicate',
        first_use: 'Opening exposition sentence',
        classification: 'defined-locally',
        definition_or_anchor: 'A true-or-false condition in this lesson’s practice data, where every tested field has a supplied value.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-test-null',
    title: 'Test Whether a Scalar Value Is Missing',
    summary: 'Use IS NULL and IS NOT NULL instead of ordinary equality to classify missing scalar values.',
    tags: ['sql', 'postgresql', 'null', 'where'],
    kp: {
      id: 'pg-sql-test-null-core',
      title: 'Use NULL tests for missing scalar values',
      exposition: lines(
        '`NULL` marks an unknown or missing value. It is not the number zero, an empty string, or a special date. Ordinary comparisons involving `NULL`, including `= NULL` and `<> NULL`, produce the logical result unknown rather than true or false. A `WHERE` clause does not retain an unknown result.',
        '',
        'Use the scalar predicate `IS NULL` to recognize a missing value and `IS NOT NULL` to recognize a present one. Put the chosen predicate in `WHERE` when the request is to retain rows in one of those states.',
        '',
        'For this hypothetical course schema, the data contract explicitly says `returned_on NULL` means the loan has not yet been returned. That domain meaning comes from the schema description; PostgreSQL itself does not know what a missing return date means.',
        '',
        'An empty text value `\'\'` is present text of length zero and is distinct from `NULL`. Result displays must label null explicitly—for example as `NULL`—because a blank display can otherwise make the two states look alike. This lesson tests scalar columns; PostgreSQL has additional edge rules for row-valued null tests that are outside this introductory task.'
      ),
      examples: [
        lines(
          'Hypothetical `loans(loan_id integer, returned_on date)` contains `(1, NULL)`, `(2, DATE \'2026-06-10\')`, and `(3, NULL)`. The schema contract defines a missing return date as current:',
          '',
          '```sql',
          'SELECT loan_id FROM loans WHERE returned_on IS NULL;',
          '```',
          '',
          'The result is IDs 1 and 3. `returned_on = NULL` would not find them.'
        ),
        lines(
          'Hypothetical `checkins(checkin_id integer, note text)` contains `(8, NULL)`, `(9, \'\')`, and `(10, \'verified\')`:',
          '',
          '`WHERE note IS NULL` returns ID 8. `WHERE note = \'\'` returns ID 9. `WHERE note IS NOT NULL` returns IDs 9 and 10. The three stored states remain distinct.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-test-null-acq-retired',
          'Hypothetical schema: `tools(tool_id integer, retired_on date)`. Contract: NULL means the tool is not retired. Rows: `(1, NULL)`, `(2, DATE \'2025-12-01\')`, `(3, NULL)`. Which predicate returns the retired tool?',
          ['WHERE retired_on IS NOT NULL', 'WHERE retired_on <> NULL', 'WHERE retired_on = NULL', "WHERE retired_on = ''"],
          0,
          'A present retirement date is classified with IS NOT NULL; ordinary comparisons to NULL produce unknown.'
        ),
        written(
          'pg-sql-test-null-acq-contacts',
          'Hypothetical schema: `contacts(contact_id integer, middle_name text)`. Contract: NULL means no middle name was recorded; an empty string is a recorded empty value. Rows: `(11, NULL)`, `(12, \'\')`, `(13, \'Lee\')`. Write a query returning IDs with no recorded middle name and state the result.',
          'The query must use `middle_name IS NULL`, not equality; only contact 11 is returned.',
          'SELECT contact_id FROM contacts WHERE middle_name IS NULL; The result is contact 11.'
        ),
        multipleChoice(
          'pg-sql-test-null-acq-delivery',
          'Hypothetical schema: `deliveries(delivery_id integer, delivered_on date)`. Contract: NULL means still in transit. Rows: `(21, NULL)`, `(22, DATE \'2026-07-01\')`, `(23, DATE \'2026-07-02\')`. Which query returns completed deliveries?',
          [
            'SELECT delivery_id FROM deliveries WHERE delivered_on IS NOT NULL;',
            'SELECT delivery_id FROM deliveries WHERE delivered_on <> NULL;',
            'SELECT delivery_id FROM deliveries WHERE delivered_on IS NULL;',
            'SELECT delivery_id, delivered_on IS NOT NULL FROM deliveries;',
          ],
          0,
          'Completed rows have present dates, so IS NOT NULL returns IDs 22 and 23.'
        ),
        written(
          'pg-sql-test-null-acq-inspections',
          'Hypothetical schema: `inspections(inspection_id integer, comment text)`. Rows: `(31, NULL)`, `(32, \'\')`, `(33, \'ok\')`. Write two queries using the exact supplied predicate forms `comment IS NULL` and `comment = \'\'`: map one to the missing-comment request and the other to the recorded-empty-text request, then identify each ID.',
          'The learner must map `comment IS NULL` to ID 31 and the supplied `comment = \'\'` predicate to ID 32. Grade the missing-versus-empty distinction and returned IDs, not quote construction.',
          "SELECT inspection_id FROM inspections WHERE comment IS NULL; returns 31. SELECT inspection_id FROM inspections WHERE comment = ''; returns 32."
        ),
        written(
          'pg-sql-test-null-review-warranty',
          'Delayed-review case. Hypothetical schema: `warranty_claims(claim_id integer, resolved_on date)`. Contract: NULL means unresolved. Rows: `(41, DATE \'2026-01-02\')`, `(42, NULL)`, `(43, DATE \'2026-01-04\')`. Write a query for unresolved claim IDs and explain why `resolved_on = NULL` is not equivalent.',
          'The query must use `IS NULL`, return claim 42, and explain that ordinary equality with NULL yields unknown.',
          'SELECT claim_id FROM warranty_claims WHERE resolved_on IS NULL; It returns 42. `resolved_on = NULL` yields unknown rather than true.',
          true
        ),
        multipleChoice(
          'pg-sql-test-null-review-orchard',
          'Delayed-review case. Hypothetical schema: `orchard_rows(row_id integer, caretaker_note text)`. Rows: `(51, NULL)`, `(52, \'\')`, `(53, \'pruned\')`. Requirement: return every row for which a note value is present, including the empty string. Which condition is correct?',
          ['WHERE caretaker_note IS NOT NULL', "WHERE caretaker_note <> ''", 'WHERE caretaker_note <> NULL', 'WHERE caretaker_note IS NULL'],
          0,
          'IS NOT NULL returns IDs 52 and 53; the empty string is a present value.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-filter-rows'],
    },
    sourceEntries: [
      {
        source_anchor: 'PostgreSQL 18 §9.2 (https://www.postgresql.org/docs/18/functions-comparison.html#FUNCTIONS-COMPARISON)',
        source_atom: 'Ordinary comparisons with a null input yield unknown; scalar missingness is tested with IS NULL or IS NOT NULL.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The introductory inverse relationship is restricted to scalar columns; row-valued expressions have additional documented behavior.',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.2.1 (https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-STRINGS)',
        source_atom: 'Single quotes delimit a string constant, including the distinct zero-character string written as two adjacent quotes.',
        source_role: 'synthesis',
        verdict: 'supported-with-conditions',
        conditions: 'Meanings such as “not returned” or “unresolved” are explicitly stipulated by each hypothetical schema rather than inferred from SQL NULL itself. The exact empty-string token is supplied where needed; grading targets the missing-versus-empty distinction rather than quote construction.',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.2.2, WHERE clause (https://www.postgresql.org/docs/18/queries-table-expressions.html#QUERIES-WHERE)',
        source_atom: 'A WHERE search condition retains a row only when its result is true; rows producing false or null are discarded.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.2.7 typed constants (https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-GENERIC) and §8.5 date/time types (https://www.postgresql.org/docs/18/datatype-datetime.html)',
        source_atom: 'DATE followed by a single-quoted value is an explicit typed date constant used by the supplied rows.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The exact DATE literal tokens are supplied; learners are assessed on NULL predicates rather than typed-literal syntax.',
      },
    ],
    representation: {
      relationship: 'Each scalar value state—missing, empty text, or present nonempty value—maps to different null and equality test outcomes.',
      decision: 'Use IS NULL for missing values, IS NOT NULL for present values, and ordinary equality only for an actual non-null value such as the empty string.',
      learner_action: 'Classify each supplied scalar state and predict which null test retains its row.',
      text_alternative: 'The examples spell out the three stored states and name the exact IDs returned by each predicate.',
      source_anchor: 'PostgreSQL 18 §9.2 “Comparison Functions and Operators”',
      reason: 'The three-state row tables and explicit returned-ID traces make NULL, empty text, and present text distinguishable without a separate diagram.',
    },
    terms: [
      {
        term: 'NULL',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'A marker for an unknown or missing value, distinct from zero and empty text.',
      },
      {
        term: 'unknown',
        first_use: 'Opening exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'The third logical result produced when an ordinary comparison cannot determine truth because an operand is NULL.',
      },
      {
        term: 'empty string',
        first_use: 'Final exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'A present text value of length zero, written as two single quotes.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-top-n',
    title: 'Build a Deterministic Top-N Result',
    summary: 'Sort with explicit directions and a unique tie-break key before applying LIMIT.',
    tags: ['sql', 'postgresql', 'order-by', 'limit'],
    kp: {
      id: 'pg-sql-top-n-core',
      title: 'ORDER BY establishes a unique order before LIMIT cuts the result',
      exposition: lines(
        'Rows have no dependable presentation order unless a query requests one with `ORDER BY`. A top-N output is **deterministic** when the same unchanged input produces the same ordered rows because the complete `ORDER BY` list uniquely orders them. `ASC` places smaller values first and `DESC` places larger values first under the data type’s ordering rules.',
        '',
        '`LIMIT 3` keeps at most three rows from the ordered result. For a predictable top three, the complete `ORDER BY` list must establish a unique order. A later **tie-breaker** is an ordering expression that sorts rows whose earlier values are equal.',
        '',
        'Hypothetical schema: `tools(tool_id integer, replacement_cost numeric)`. Tool IDs are unique and non-null; replacement cost may be missing. Rows are `(10, 85.00)`, `(11, 120.00)`, `(12, 120.00)`, `(13, NULL)`, and `(14, 60.00)`:',
        '',
        '```sql',
        'SELECT tool_id, replacement_cost',
        'FROM tools',
        'ORDER BY replacement_cost DESC NULLS LAST, tool_id ASC',
        'LIMIT 3;',
        '```',
        '',
        'The result IDs are 11, 12, and 10. `tool_id` is unique, so it resolves the equal 120.00 costs. `NULLS LAST` keeps the missing cost after known costs; PostgreSQL’s default for `DESC` would otherwise put nulls first. If the course data instead guaranteed every cost was present, that clause would be unnecessary.',
        '',
        'Text order follows the applicable **collation**, the database rule for comparing strings. A requirement such as “alphabetically first” must accept the configured collation or name a specific one. Determinism also assumes the compared data are unchanged; a later insert can legitimately change a later query’s top rows.'
      ),
      examples: [
        lines(
          'Hypothetical `loans(loan_id integer, borrowed_on date)` contains `(31, DATE \'2026-07-10\')`, `(32, DATE \'2026-07-12\')`, `(33, DATE \'2026-07-12\')`, and `(34, DATE \'2026-07-09\')`. Loan IDs are unique and non-null, and every borrowed date shown has a present value:',
          '',
          '```sql',
          'SELECT loan_id, borrowed_on FROM loans',
          'ORDER BY borrowed_on DESC, loan_id ASC',
          'LIMIT 3;',
          '```',
          '',
          'The IDs are 32, 33, and 31. The unique ID makes the equal-date ordering deterministic.'
        ),
        lines(
          'Hypothetical `labels(label_id integer, label_text text)` contains `(1, \'Zed\')`, `(2, \'Amy\')`, `(3, \'Amy\')`. Label IDs are unique and non-null, every label text has a present value, and the collation is explicitly stipulated as `C`:',
          '',
          '```sql',
          'SELECT label_id, label_text FROM labels',
          'ORDER BY label_text COLLATE "C" ASC, label_id ASC',
          'LIMIT 2;',
          '```',
          '',
          'The two `Amy` rows are first, and `label_id` orders their tie as 2 then 3.'
        ),
      ],
      problems: [
        multipleChoice(
          'pg-sql-top-n-acq-scores',
          'Hypothetical schema: `scores(entry_id integer, points integer)`. The prompt stipulates that every `entry_id` is unique and non-null and every `points` value is non-null. Rows: `(1, 90)`, `(2, 95)`, `(3, 95)`, `(4, 80)`. Requirement: return exactly two highest-point rows, resolving ties by lower entry_id first. Which suffix is correct?',
          [
            'ORDER BY points DESC, entry_id ASC LIMIT 2',
            'ORDER BY points ASC, entry_id ASC LIMIT 2',
            'ORDER BY points DESC LIMIT 2',
            'LIMIT 2',
          ],
          0,
          'Descending points ranks high scores first, and the unique ascending ID deterministically orders the tie.'
        ),
        written(
          'pg-sql-top-n-acq-departures',
          'Hypothetical schema: `departures(departure_id integer, departs_at timestamp)`. The prompt stipulates that every `departure_id` is unique and non-null and every `departs_at` value is non-null. Rows: `(10, TIMESTAMP \'2026-08-01 09:00\')`, `(11, TIMESTAMP \'2026-08-01 08:30\')`, `(12, TIMESTAMP \'2026-08-01 08:30\')`, `(13, TIMESTAMP \'2026-08-01 10:00\')`. Write a query returning the earliest three departures, breaking equal times by departure_id ascending, and state the ID order.',
          'The query must order departs_at ASC then departure_id ASC and LIMIT 3; the IDs must be 11, 12, 10.',
          'SELECT departure_id, departs_at FROM departures ORDER BY departs_at ASC, departure_id ASC LIMIT 3; IDs: 11, 12, 10.'
        ),
        multipleChoice(
          'pg-sql-top-n-acq-null-costs',
          'Hypothetical schema: `parts(part_id integer, price numeric)`. The prompt stipulates that every `part_id` is unique and non-null; `price` may be null. Rows: `(21, 40)`, `(22, NULL)`, `(23, 60)`, `(24, 60)`. Requirement: return two highest known prices, lower part_id first on ties. Which ordering prevents the missing price from ranking first?',
          [
            'ORDER BY price DESC NULLS LAST, part_id ASC LIMIT 2',
            'ORDER BY price DESC, part_id ASC LIMIT 2',
            'ORDER BY price ASC NULLS LAST, part_id ASC LIMIT 2',
            'ORDER BY part_id ASC LIMIT 2',
          ],
          0,
          'DESC NULLS LAST ranks known high prices first, and the stipulated unique part_id resolves the 60-price tie.'
        ),
        written(
          'pg-sql-top-n-acq-queues',
          'Hypothetical schema: `queue_items(item_id integer, priority integer)`. The prompt stipulates that every `item_id` is unique and non-null and every `priority` value is non-null. Rows: `(31, 3)`, `(32, 5)`, `(33, 5)`, `(34, 4)`. Requirement: return the highest three priorities, and for equal priorities put the higher item_id first. Write the query and state the ID order.',
          'The answer must order priority DESC and item_id DESC, limit 3, and give IDs 33, 32, 34.',
          'SELECT item_id, priority FROM queue_items ORDER BY priority DESC, item_id DESC LIMIT 3; IDs: 33, 32, 34.'
        ),
        written(
          'pg-sql-top-n-review-drones',
          'Delayed-review error trace. Hypothetical schema: `drone_checks(check_id integer, checked_on date)`. The prompt stipulates that every `check_id` is unique and non-null and every `checked_on` value is non-null. Rows: `(41, DATE \'2026-05-03\')`, `(42, DATE \'2026-05-05\')`, `(43, DATE \'2026-05-05\')`, `(44, DATE \'2026-05-01\')`. The unchanged data produced IDs 42 then 43 on one run and 43 then 42 on another for `ORDER BY checked_on DESC LIMIT 2`. Diagnose the incomplete order and write a deterministic repair that prefers lower check IDs.',
          'The answer must identify the equal-date tie as unresolved and repair the query with `checked_on DESC, check_id ASC, LIMIT 2`; the repaired order is IDs 42 then 43.',
          'The date key ties rows 42 and 43, so it does not uniquely order them. Use SELECT check_id, checked_on FROM drone_checks ORDER BY checked_on DESC, check_id ASC LIMIT 2; the repaired order is 42, 43.',
          true
        ),
        multipleChoice(
          'pg-sql-top-n-review-theater',
          'Delayed-review boundary case. Hypothetical schema: `performances(performance_id integer, title text)`. The prompt stipulates that every `performance_id` is unique and non-null; `title` may be null. Rows: `(51, \'Beta\')`, `(52, NULL)`, `(53, \'Alpha\')`, `(54, \'Alpha\')`. Under the stipulated `C` collation, return the two highest known titles, placing lower performance IDs first when titles tie. Which query prevents the missing title from occupying the first position and fully resolves ties?',
          [
            'SELECT performance_id, title FROM performances ORDER BY title COLLATE "C" DESC NULLS LAST, performance_id ASC LIMIT 2;',
            'SELECT performance_id, title FROM performances ORDER BY title COLLATE "C" DESC, performance_id ASC LIMIT 2;',
            'SELECT performance_id, title FROM performances LIMIT 2;',
            'SELECT performance_id, title FROM performances ORDER BY title COLLATE "C" ASC NULLS LAST, performance_id ASC LIMIT 2;',
          ],
          0,
          'DESC ranks Beta before Alpha, NULLS LAST excludes the missing title from the front, and the unique ID resolves the Alpha tie.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-project-columns', 'pg-sql-test-null'],
    },
    sourceEntries: [
      {
        source_anchor: 'PostgreSQL 18 §7.5 (https://www.postgresql.org/docs/18/queries-order.html#QUERIES-ORDER)',
        source_atom: 'Without ORDER BY row order is unspecified; later sort expressions order rows tied on earlier expressions, and each direction and null placement can be stated.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Text order depends on collation, and DESC defaults to NULLS FIRST unless NULLS LAST is stated or the course data guarantees every value is present.',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.6 (https://www.postgresql.org/docs/18/queries-limit.html#QUERIES-LIMIT)',
        source_atom: 'LIMIT returns only part of the result and needs an ORDER BY that constrains rows into a unique order to avoid an unpredictable subset.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The tie-break key must actually be unique, and repeatability assumes the compared data have not changed between executions.',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.2.10, collation expressions (https://www.postgresql.org/docs/18/sql-expressions.html#SQL-SYNTAX-COLLATE-EXPRS)',
        source_atom: 'A COLLATE clause overrides the collation used by an order-sensitive expression, including an ORDER BY expression.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.2.7 typed constants (https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-GENERIC) and §8.5 date/time types (https://www.postgresql.org/docs/18/datatype-datetime.html)',
        source_atom: 'DATE and TIMESTAMP followed by single-quoted values are explicit typed constants, and PostgreSQL defines date and timestamp ordering over their respective data types.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Prompts supply the exact DATE and TIMESTAMP literal tokens; learners are assessed on ordering and tie-breaking rather than literal syntax.',
      },
    ],
    representation: {
      relationship: 'Primary sort keys establish rank, later keys resolve ties, and LIMIT cuts the uniquely ordered sequence.',
      decision: 'Choose direction, explicit null placement when needed, a unique final key, and a stated collation for text contracts.',
      learner_action: 'Sort the supplied rows key by key, confirm uniqueness, then draw the LIMIT boundary.',
      text_alternative: 'Each example lists every source row and gives the exact final ID order after all sort keys and LIMIT.',
      source_anchor: 'PostgreSQL 18 §7.5 “Sorting Rows” and §7.6 “LIMIT and OFFSET”',
      reason: 'The small row lists and explicit key-by-key traces expose tie, null, and LIMIT boundaries more precisely than an additional diagram would.',
    },
    terms: [
      {
        term: 'tie-breaker',
        first_use: 'Second exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'A later sort key that orders rows equal on earlier keys; the final one is unique here.',
      },
      {
        term: 'collation',
        first_use: 'Final exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'The database rule used to compare and order text values.',
      },
      {
        term: 'deterministic',
        first_use: 'Lesson title and opening exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'For unchanged input, the complete unique sort order yields the same ordered top-N rows.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-aggregate-rows',
    title: 'Compress an Input Set into One Measure',
    summary: 'Choose COUNT, SUM, AVG, MIN, or MAX to answer a one-value question about the rows entering an aggregate.',
    tags: ['sql', 'postgresql', 'aggregate-functions', 'count'],
    kp: {
      id: 'pg-sql-aggregate-rows-core',
      title: 'Choose the aggregate that answers one scalar question',
      exposition: lines(
        'An **aggregate function** combines many input rows into one result value. The **input set** is the exact collection of rows that reaches the aggregate after an earlier `WHERE` filter, if any. Choose the function that matches one scalar question: `COUNT(*)` for how many rows, `SUM` for a total, `AVG` for a mean, `MIN` for the smallest value, or `MAX` for the largest value. Every column supplied to an aggregate in this lesson is stipulated to have a present value.',
        '',
        'Read an aggregate query as a pipeline. `FROM` supplies rows, an optional `WHERE` narrows them, and only then does the aggregate compress that input set. `COUNT(*)` counts surviving rows rather than a particular field; the other functions consume the requested numeric or ordered expression.',
        '',
        'The input set can stay the same while the question changes. A total calls for `SUM`, a mean calls for `AVG`, and an extreme calls for `MIN` or `MAX`. A different aggregate can be valid SQL yet answer the wrong scalar question. The worked example provides a filtered row set to trace and a count to justify.'
      ),
      examples: [
        lines(
          'Use the attached diagram as evidence. Trace four loan rows through `WHERE status = \'current\'`; rows 1, 3, and 4 form the three-row input set:',
          '',
          '```sql',
          "SELECT COUNT(*) AS current_loan_count FROM loans WHERE status = 'current';",
          '```',
          '',
          'The diagram shows the filter before the aggregate and the final scalar result `3`, so the count is evidence about the surviving input set.'
        ),
        lines(
          'Hypothetical `tools(tool_id integer)` contains four rows with IDs 11, 12, 13, and 14:',
          '',
          '```sql',
          'SELECT COUNT(*) AS tool_count FROM tools;',
          '```',
          '',
          'The complete four-row table is the input set, so the one-row result is `tool_count = 4`.'
        ),
        lines(
          'Hypothetical `shipments(shipment_id integer, mass_kg numeric)` contains masses 12, 18, and 40, and every mass has a present value. Match each one-scalar question to its aggregate:',
          '',
          '`SELECT SUM(mass_kg) AS total_mass FROM shipments;` returns 70 for the total. `SELECT MIN(mass_kg) AS lightest_mass FROM shipments;` returns 12 for the smallest value. `SELECT MAX(mass_kg) AS heaviest_mass FROM shipments;` returns 40 for the largest value.',
          '',
          'Each query asks one question and returns one measure; choosing the function changes the meaning of that measure.'
        ),
        lines(
          'Hypothetical `materials(material_id integer, category text, unit_cost numeric)` contains `(1, \'wood\', 12.00)`, `(2, \'wood\', 18.00)`, `(3, \'wood\', 24.00)`, and `(4, \'metal\', 40.00)`. Every category and cost shown has a present value:',
          '',
          '```sql',
          "SELECT AVG(unit_cost) AS average_wood_cost FROM materials WHERE category = 'wood';",
          '```',
          '',
          'The earlier filter forms a three-row wood input set, and `AVG` answers its mean-cost question with `18.00`.'
        ),
      ],
      problems: [
        written(
          'pg-sql-aggregate-rows-acq-pages',
          'Hypothetical schema: `books(book_id integer, pages integer)`. Every page count shown has a present value. Rows: `(1, 120)`, `(2, 180)`, `(3, 200)`. Requirement: return one value named `total_pages` containing the sum of all page counts. Write the query and state the value.',
          'The answer must use `SUM(pages) AS total_pages` over books and state 500.',
          'SELECT SUM(pages) AS total_pages FROM books; The value is 500.'
        ),
        multipleChoice(
          'pg-sql-aggregate-rows-acq-sensors',
          'Hypothetical schema: `sensor_samples(sample_id integer, reading numeric)`. Every reading shown has a present value. Rows: `(1, 10)`, `(2, 15)`, `(3, 20)`. Requirement: compute the mean reading. What does `SELECT AVG(reading) AS mean_reading FROM sensor_samples;` return?',
          ['15', '10', '20', '45'],
          0,
          'AVG matches the mean question and averages 10, 15, and 20 to produce 15.'
        ),
        written(
          'pg-sql-aggregate-rows-acq-incidents',
          'Hypothetical schema: `incidents(incident_id integer, status text)`. Every status shown has a present value. Rows: `(11, \'open\')`, `(12, \'closed\')`, `(13, \'open\')`, `(14, \'open\')`. The exact supplied row-filter fragment is `WHERE status = \'open\'`. Use it, then choose and apply `COUNT(*)` under alias `open_count`. Write the query and state the result.',
          'Using the supplied WHERE fragment to define the input set, the answer must choose COUNT(*), alias it open_count, and state 3. Grade aggregate selection/application and the result, not construction of the quoted text token.',
          "SELECT COUNT(*) AS open_count FROM incidents WHERE status = 'open'; The result is 3."
        ),
        multipleChoice(
          'pg-sql-aggregate-rows-acq-shape',
          'Hypothetical schema: `payments(payment_id integer, amount numeric)`. Every amount shown has a present value. Rows: `(21, 5.00)`, `(22, 8.00)`. Requirement: answer the one scalar question “what is the largest amount?” Which query chooses the matching aggregate?',
          [
            'SELECT MAX(amount) AS largest_amount FROM payments;',
            'SELECT MIN(amount) AS largest_amount FROM payments;',
            'SELECT SUM(amount) AS largest_amount FROM payments;',
            'SELECT AVG(amount) AS largest_amount FROM payments;',
          ],
          0,
          'MAX is the aggregate whose meaning matches a largest-value question.'
        ),
        written(
          'pg-sql-aggregate-rows-review-recycling',
          'Delayed-review transfer. Hypothetical schema: `recycling_loads(load_id integer, kilograms numeric)`. Every weight shown has a present value. Rows: `(31, 12.5)`, `(32, 10.0)`, `(33, 7.5)`. The pickup limit is set by the lightest load. Write a query returning that one value as `lightest_kg`, and state the result.',
          'The answer must match the smallest-value question with `MIN(kilograms) AS lightest_kg` and state 7.5.',
          'SELECT MIN(kilograms) AS lightest_kg FROM recycling_loads; The value is 7.5.',
          true
        ),
        multipleChoice(
          'pg-sql-aggregate-rows-review-weather',
          'Delayed-review diagnosis. Hypothetical schema: `weather_readings(reading_id integer, rainfall_mm numeric)`. Every rainfall value shown has a present value. Rows: `(41, 4)`, `(42, 0)`, `(43, 7)`. A draft uses `SUM(rainfall_mm)` but the requirement asks “how many reading rows were recorded?” Which replacement matches that scalar question?',
          ['SELECT COUNT(*) AS readings_seen FROM weather_readings;', 'SELECT SUM(rainfall_mm) AS readings_seen FROM weather_readings;', 'SELECT AVG(rainfall_mm) AS readings_seen FROM weather_readings;', 'SELECT MAX(rainfall_mm) AS readings_seen FROM weather_readings;'],
          0,
          'COUNT(*) matches the row-count question and returns 3; SUM would answer a different question about total rainfall.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-project-columns', 'pg-sql-filter-rows'],
    },
    visual: {
      type: 'flow',
      id: 'pg-sql-aggregate-rows-flow',
      title: 'Many Input Rows Become One Measure',
      alt: 'Four stages show loan rows, a status equals current filter, three current rows, and COUNT star producing the scalar value three.',
      subtitle: 'Name the input set before interpreting the aggregate result.',
      caption: 'COUNT(*) summarizes the rows that survive WHERE, not an abstract whole table.',
      stages: [
        { heading: 'Source rows', body: 'Four loan rows enter the query' },
        { heading: 'WHERE filter', body: 'Keep rows whose status is current' },
        { heading: 'Input set', body: 'Three current-loan rows remain' },
        { heading: 'COUNT result', body: 'COUNT(*) returns one value: 3' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial-sql.md:13 → PostgreSQL 18 §2.7 (https://www.postgresql.org/docs/18/tutorial-agg.html#TUTORIAL-AGG)',
        source_atom: 'An aggregate computes one result from multiple input rows; PostgreSQL supplies count, sum, avg, max, and min.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §9.21 (https://www.postgresql.org/docs/18/functions-aggregate.html#FUNCTIONS-AGGREGATE-TABLE)',
        source_atom: 'COUNT(*) counts input rows, SUM totals a numeric input, AVG computes its mean, and MIN or MAX selects an extreme.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'All column inputs in this lesson are explicitly stipulated present; missing-input and empty-input behavior is deferred. The one text row-filter fragment is supplied exactly, so grading targets aggregate selection and application rather than literal syntax.',
      },
    ],
    representation: {
      relationship: 'An optional row filter forms the aggregate input set, then one aggregate function compresses it into one result value.',
      decision: 'Match the one scalar question to row count, total, average, minimum, or maximum.',
      learner_action: 'Circle the input rows, name the aggregate operation, and compute the single output.',
      text_alternative: 'Each worked example enumerates the input rows and calculates the exact one-row aggregate result in prose.',
      source_anchor: 'PostgreSQL 18 §2.7 and §9.21 “Aggregate Functions”',
    },
    terms: [
      {
        term: 'aggregate function',
        first_use: 'Opening exposition sentence',
        classification: 'defined-locally',
        definition_or_anchor: 'A function that combines many input rows into one result value.',
      },
      {
        term: 'input set',
        first_use: 'Lesson title',
        classification: 'defined-locally',
        definition_or_anchor: 'The exact rows reaching an aggregate after any earlier row filter.',
      },
      {
        term: 'COUNT(*)',
        first_use: 'Opening exposition paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'The aggregate form that counts every input row.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-group-summaries',
    title: 'Produce One Summary per Group',
    summary: 'Partition input rows by a group key and compute a separate aggregate for each distinct key.',
    tags: ['sql', 'postgresql', 'group-by', 'aggregate-functions'],
    kp: {
      id: 'pg-sql-group-summaries-core',
      title: 'GROUP BY creates one aggregate input set per distinct key',
      exposition: lines(
        'Choose a **group key** to partition input rows. `GROUP BY` gathers rows that share the same key value and gives each resulting bucket its own aggregate computation.',
        '',
        'Trace a grouped query in stages: first form the input set, including any earlier row filter; next assign every surviving row to its key bucket; then run the aggregate independently inside each bucket. Each distinct key represented in the input set produces one summary row. A key with no surviving input row produces no group when the grouped table is the query source.',
        '',
        'The select list may contain the group key and aggregate expressions. A different ordinary column generally has no single value for the group, so introductory queries should group it or aggregate it. Every group-key value in this lesson is explicitly supplied. The worked example applies this pipeline to a filtered set whose buckets have different sizes.'
      ),
      examples: [
        lines(
          'Use the attached diagram as evidence. Trace current loan rows 1 and 2 into the member 10 bucket and current loan row 4 into the member 20 bucket:',
          '',
          '```sql',
          'SELECT member_id, COUNT(*) AS current_loan_count',
          "FROM loans WHERE status = 'current'",
          'GROUP BY member_id;',
          '```',
          '',
          'The diagram shows `COUNT(*)` running once inside each bucket and supports the two summaries `(10, 2)` and `(20, 1)`, ignoring output row order.'
        ),
        lines(
          'Hypothetical `tools(tool_id integer, category text)` contains `(1, \'garden\')`, `(2, \'power\')`, `(3, \'garden\')`, `(4, \'hand\')`, and `(5, \'garden\')`; every category shown has a present value:',
          '',
          '```sql',
          'SELECT category, COUNT(*) AS tool_count',
          'FROM tools',
          'GROUP BY category;',
          '```',
          '',
          'Ignoring output row order, the groups summarize as garden 3, hand 1, and power 1. The singleton groups still produce one summary row each.'
        ),
        lines(
          'Hypothetical `stock(item_id integer, category text, replacement_cost numeric)` contains garden costs 20 and 40 and power costs 70 and 90; every category and cost has a present value:',
          '',
          '```sql',
          'SELECT category, AVG(replacement_cost) AS average_cost',
          'FROM stock',
          'GROUP BY category;',
          '```',
          '',
          'The garden bucket supplies 20 and 40 to its aggregate, producing 30; the power bucket supplies 70 and 90, producing 80.'
        ),
      ],
      problems: [
        written(
          'pg-sql-group-summaries-acq-orders',
          'Hypothetical schema: `orders(order_id integer, customer_id integer)`. Every customer ID shown has a present value. Rows: `(1, 7)`, `(2, 8)`, `(3, 7)`, `(4, 7)`. Write a query using `COUNT(*) AS order_count` to return one row per customer. State both result rows, ignoring their output order.',
          'The query must group by customer_id, use COUNT(*) AS order_count, and report (7, 3) and (8, 1) without requiring an output order.',
          'SELECT customer_id, COUNT(*) AS order_count FROM orders GROUP BY customer_id; Ignoring order, the results are (7, 3) and (8, 1).'
        ),
        multipleChoice(
          'pg-sql-group-summaries-acq-departments',
          'Hypothetical schema: `inventory(item_id integer, department text, quantity integer)`. Every department and quantity shown has a present value. Rows: `(1, \'A\', 2)`, `(2, \'A\', 6)`, `(3, \'B\', 9)`. Requirement: one average quantity per department. Which query is valid?',
          [
            'SELECT department, AVG(quantity) FROM inventory GROUP BY department;',
            'SELECT item_id, department, AVG(quantity) FROM inventory GROUP BY department;',
            'SELECT department, AVG(quantity) FROM inventory;',
            'SELECT AVG(department), quantity FROM inventory GROUP BY quantity;',
          ],
          0,
          'The group label is grouped and quantity is aggregated; the other select lists contain unsupported ordinary values or wrong roles.'
        ),
        written(
          'pg-sql-group-summaries-acq-calls',
          'Hypothetical schema: `calls(call_id integer, agent_id integer, completed boolean)`. Every agent ID and completion flag shown has a present value. Rows: `(11, 2, true)`, `(12, 2, false)`, `(13, 3, true)`, `(14, 3, true)`. The exact supplied row-filter fragment is `WHERE completed = true`. Use it, then use `COUNT(*)` to count completed calls per agent. Write the query and state results, ignoring output row order.',
          'Using the supplied WHERE fragment, the query must group by agent_id and apply COUNT(*); results are (2,1) and (3,2) without an ordering requirement. Grade partitioning and per-group aggregation, not Boolean-token construction.',
          'SELECT agent_id, COUNT(*) AS completed_count FROM calls WHERE completed = true GROUP BY agent_id; Ignoring order, the results are (2, 1) and (3, 2).'
        ),
        multipleChoice(
          'pg-sql-group-summaries-acq-singleton',
          'Hypothetical schema: `rentals(rental_id integer, plan text)`. Every plan shown has a present value. Rows: `(21, \'basic\')`, `(22, \'basic\')`, `(23, \'plus\')`. Query: `SELECT plan, COUNT(*) FROM rentals GROUP BY plan;`. Which summary is correct, ignoring row order?',
          ['basic = 2 and plus = 1', 'basic = 2 only', 'three result rows, one per rental', 'one result row with count 3'],
          0,
          'Rows sharing basic collapse into one group; the singleton plus group still produces its own summary row.'
        ),
        written(
          'pg-sql-group-summaries-review-shelters',
          'Delayed-review diagnosis. Hypothetical schema: `shelter_animals(animal_id integer, species text)`. Every species shown has a present value. Rows: `(31, \'cat\')`, `(32, \'dog\')`, `(33, \'cat\')`, `(34, \'rabbit\')`. The draft `SELECT species, animal_id, COUNT(*) FROM shelter_animals GROUP BY species;` is rejected. Explain which ordinary selected column lacks one value per species group, then repair the query to return `species` and `COUNT(*) AS animal_count`. State the summaries without assuming row order.',
          'The answer must identify ungrouped `animal_id` as the invalid ordinary selected column, remove it, group by species, use COUNT(*) AS animal_count, and state cat 2, dog 1, rabbit 1 without requiring an order.',
          'animal_id has no single value for the cat group. Use SELECT species, COUNT(*) AS animal_count FROM shelter_animals GROUP BY species; ignoring order, the summaries are cat 2, dog 1, and rabbit 1.',
          true
        ),
        multipleChoice(
          'pg-sql-group-summaries-review-vineyard',
          'Delayed-review representation case. Hypothetical schema: `grape_lots(lot_id integer, block text, sugar numeric)`. Every block and sugar value shown has a present value. Rows: `(41, \'north\', 20)`, `(42, \'north\', 24)`, `(43, \'south\', 18)`. The query is `SELECT block, SUM(sugar) AS total_sugar FROM grape_lots GROUP BY block;`. Which pair of summary rows follows, ignoring output order?',
          ['north = 44 and south = 18', 'north = 20 and south = 42', 'one row = 62', 'three rows, one per grape lot'],
          0,
          'The two north rows enter one bucket and sum to 44; the singleton south bucket sums to 18.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-aggregate-rows', 'pg-sql-filter-rows'],
    },
    visual: {
      type: 'flow',
      id: 'pg-sql-group-summaries-flow',
      title: 'Partition Rows, Then Aggregate Each Group',
      alt: 'Four stages show status-filtered current loan rows, partitioning by member ID, counting each member bucket, and producing one row per member.',
      subtitle: 'The same aggregate runs independently over every distinct group key.',
      caption: 'A member with no input row forms no group when the query starts from loans.',
      stages: [
        { heading: 'Input rows', body: 'Three current loans reach grouping' },
        { heading: 'Partition keys', body: 'Member 10 gets two rows; member 20 gets one' },
        { heading: 'Aggregate groups', body: 'COUNT(*) runs once inside each member bucket' },
        { heading: 'Summary rows', body: 'Return (10, 2) and (20, 1)' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial-sql.md:13 → PostgreSQL 18 §2.7 (https://www.postgresql.org/docs/18/tutorial-agg.html#TUTORIAL-AGG)',
        source_atom: 'GROUP BY with aggregates produces one output row per key, and each aggregate uses rows matching that key.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.2.3 (https://www.postgresql.org/docs/18/queries-table-expressions.html#QUERIES-GROUP)',
        source_atom: 'Rows sharing grouped values become one group row; grouped select lists use grouping columns or aggregate expressions.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'This introduction supplies every group-key value and requires ordinary selected labels to appear explicitly in GROUP BY; advanced dependency exceptions are deferred. Any Boolean row-filter token in a construction prompt is supplied exactly, so grading remains on partitioning.',
      },
    ],
    representation: {
      relationship: 'Distinct key values partition one input set into buckets, and each bucket produces one aggregate summary row.',
      decision: 'Choose the requested group label and apply the requested aggregate independently to each key bucket.',
      learner_action: 'Assign every input row to a key bucket, compute the aggregate in each bucket, and list the summary rows.',
      text_alternative: 'The worked example enumerates every input loan, bucket membership, and resulting key/count pair.',
      source_anchor: 'PostgreSQL 18 §2.7 and §7.2.3 “GROUP BY and HAVING”',
    },
    terms: [
      {
        term: 'group key',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'The value used by GROUP BY to partition input rows.',
      },
      {
        term: 'group',
        first_use: 'Lesson title',
        classification: 'defined-locally',
        definition_or_anchor: 'The bucket of input rows sharing one group-key value and receiving one aggregate computation.',
      },
    ],
  }),

  validateLessonSpec({
    id: 'pg-sql-filter-groups',
    title: 'Place Each Filter at Its Query Stage',
    summary: 'Place source-row conditions in WHERE and aggregate-result thresholds in HAVING.',
    tags: ['sql', 'postgresql', 'where', 'group-by', 'having'],
    kp: {
      id: 'pg-sql-filter-groups-core',
      title: 'WHERE shapes group membership; HAVING decides which summaries survive',
      exposition: lines(
        'A grouped query has two different filtering stages. `WHERE` evaluates source rows before groups exist, so it controls which rows become group members. `HAVING` evaluates group rows after aggregates have been computed, so it can enforce a threshold such as `COUNT(*) >= 2`.',
        '',
        'Decide placement by asking when the referenced value exists. A condition on a source-row field is available before grouping and belongs in `WHERE`. A threshold on `COUNT`, `AVG`, or another aggregate exists only after the groups have been computed and belongs in `HAVING`.',
        '',
        '`WHERE COUNT(*) >= 2` is invalid because no count exists at the row-filter stage. Conversely, `HAVING returned_on IS NULL` is invalid here because `returned_on` is neither grouped nor aggregated. A nonaggregate condition on a group key can be legal in `HAVING`, but placing a source-row restriction in `WHERE` usually states the intended input set more clearly and avoids unnecessary grouping work.',
        '',
        'Write the aggregate expression itself in `HAVING`, not the select-list alias. PostgreSQL permits unusual `HAVING` forms without an aggregate or explicit `GROUP BY`, but those advanced cases do not change this row-stage versus group-stage decision. The worked example introduces actual rows and traces how the two filters remove different kinds of records.'
      ),
      examples: [
        lines(
          'Use the attached diagram as evidence. Trace all seven supplied loan rows: `WHERE returned_on IS NULL` removes returned loans 3 and 5, grouping forms member buckets, and `COUNT(*)` gives counts 2, 1, and 2. Then trace `HAVING COUNT(*) >= 2` removing the member 20 summary:',
          '',
          '```sql',
          'SELECT member_id, COUNT(*) AS current_loan_count',
          'FROM loans WHERE returned_on IS NULL',
          'GROUP BY member_id HAVING COUNT(*) >= 2;',
          '```',
          '',
          'The diagram supports the surviving summaries `(10, 2)` and `(30, 2)` by exposing the row-filter and group-filter stages separately.'
        ),
        lines(
          'Hypothetical `catalog(item_id integer, category text)` contains three garden rows, two power rows, and one hand row; every category has a present value. To keep categories having at least three items:',
          '',
          '```sql',
          'SELECT category, COUNT(*) AS item_count',
          'FROM catalog',
          'GROUP BY category',
          'HAVING COUNT(*) >= 3',
          'ORDER BY category ASC;',
          '```',
          '',
          'Only the garden group survives. No source-row filter was needed because every catalog row belongs in its category count.'
        ),
        lines(
          'Hypothetical `fees(fee_id integer, neighborhood text, active boolean, amount numeric)` contains active north fees 8 and 12, inactive north fee 100, and active south fees 4 and 6. Every neighborhood, active flag, and amount has a present value. Requirement: among active rows, keep neighborhoods whose average fee exceeds 7:',
          '',
          '```sql',
          'SELECT neighborhood, AVG(amount) AS average_fee',
          'FROM fees',
          'WHERE active = true',
          'GROUP BY neighborhood',
          'HAVING AVG(amount) > 7',
          'ORDER BY neighborhood ASC;',
          '```',
          '',
          'WHERE prevents the inactive 100 from changing north membership. North averages 10 and survives; south averages 5 and is removed by HAVING.'
        ),
      ],
      problems: [
        written(
          'pg-sql-filter-groups-acq-tasks',
          'Hypothetical schema: `tasks(task_id integer, team_id integer, state text)`. Every team ID and state shown has a present value. Rows: `(1, 7, \'open\')`, `(2, 7, \'open\')`, `(3, 7, \'done\')`, `(4, 8, \'open\')`, `(5, 9, \'open\')`, `(6, 9, \'open\')`. The exact supplied source-row fragment is `WHERE state = \'open\'`. Use it with `COUNT(*)` to return teams having at least two open tasks, with `open_count`, ordered by team_id. Write the query and state results.',
          'The supplied WHERE fragment must act before grouping, while HAVING COUNT(*) >= 2 must act on completed groups; results are (7,2) and (9,2) in team_id order. Grade stage placement and results, not quoted-token construction.',
          "SELECT team_id, COUNT(*) AS open_count FROM tasks WHERE state = 'open' GROUP BY team_id HAVING COUNT(*) >= 2 ORDER BY team_id ASC; Results: (7, 2), (9, 2)."
        ),
        multipleChoice(
          'pg-sql-filter-groups-acq-sales',
          'Hypothetical schema: `sales(sale_id integer, store_id integer, completed boolean, amount numeric)`. Every store ID, completion flag, and amount shown has a present value. Rows: `(1, 10, true, 60)`, `(2, 10, false, 200)`, `(3, 20, true, 40)`. Requirement: exclude incomplete rows before computing each store average, then retain averages above 50. Which clause placement is correct?',
          [
            'WHERE completed = true GROUP BY store_id HAVING AVG(amount) > 50',
            'WHERE AVG(amount) > 50 GROUP BY store_id HAVING completed = true',
            'GROUP BY store_id HAVING completed = true AND AVG(amount) > 50',
            'WHERE completed = true AND AVG(amount) > 50 GROUP BY store_id',
          ],
          0,
          'Completion is a source-row condition for WHERE; the computed average threshold belongs in HAVING.'
        ),
        multipleChoice(
          'pg-sql-filter-groups-acq-diagnose',
          'Hypothetical schema: `registrations(registration_id integer, course_id integer, canceled boolean)`. Every course ID and cancellation flag shown has a present value. Rows: `(11, 2, false)`, `(12, 2, false)`, `(13, 2, true)`, `(14, 3, false)`. Requirement: courses with at least two non-canceled registrations. Why is `WHERE COUNT(*) >= 2` invalid?',
          ['COUNT(*) does not exist until after rows have been grouped', 'WHERE can only compare text', 'COUNT(*) always returns NULL', 'GROUP BY cannot follow WHERE'],
          0,
          'WHERE is evaluated before grouping and aggregate computation, so the group count is unavailable there.'
        ),
        written(
          'pg-sql-filter-groups-acq-machines',
          'Hypothetical schema: `machine_runs(run_id integer, machine_id integer, passed boolean, duration_min numeric)`. Every machine ID, pass flag, and duration shown has a present value. Rows: `(21, 1, true, 8)`, `(22, 1, true, 12)`, `(23, 1, false, 100)`, `(24, 2, true, 5)`, `(25, 2, true, 7)`. The exact supplied source-row fragment is `WHERE passed = true`. Use only those rows, then return machines whose average passed duration exceeds 9. Write the query and state results.',
          'The supplied WHERE fragment must act before grouping, and HAVING AVG(duration_min) > 9 must act on group averages; only machine 1 survives with average 10. Grade filter-stage placement and result, not Boolean-token construction.',
          'SELECT machine_id, AVG(duration_min) AS average_duration FROM machine_runs WHERE passed = true GROUP BY machine_id HAVING AVG(duration_min) > 9; Only machine 1 survives with average 10.'
        ),
        written(
          'pg-sql-filter-groups-review-makerspaces',
          'Delayed-review case. Hypothetical schema: `workshop_signups(signup_id integer, makerspace_id integer, withdrew_on date)`. Every makerspace ID shown has a present value; a missing withdrawal date means the signup is active. Rows: `(31, 4, NULL)`, `(32, 4, NULL)`, `(33, 4, DATE \'2026-04-01\')`, `(34, 5, NULL)`, `(35, 6, NULL)`, `(36, 6, NULL)`, `(37, 6, NULL)`. The exact supplied source-row fragment is `WHERE withdrew_on IS NULL`. Use it with `COUNT(*)` to return makerspaces having at least two active signups, ordered by makerspace_id, and state results.',
          'The supplied WHERE fragment must act before grouping, while HAVING COUNT(*) >= 2 must act on group counts; results are (4,2) and (6,3) in makerspace_id order. Grade stage placement and results, not NULL-predicate token construction.',
          'SELECT makerspace_id, COUNT(*) AS active_count FROM workshop_signups WHERE withdrew_on IS NULL GROUP BY makerspace_id HAVING COUNT(*) >= 2 ORDER BY makerspace_id ASC; Results: (4, 2), (6, 3).',
          true
        ),
        multipleChoice(
          'pg-sql-filter-groups-review-grants',
          'Delayed-review case. Hypothetical schema: `grant_scores(score_id integer, program text, eligible boolean, score numeric)`. Every program, eligibility flag, and score shown has a present value. Rows: `(41, \'A\', true, 80)`, `(42, \'A\', true, 100)`, `(43, \'A\', false, 0)`, `(44, \'B\', true, 70)`, `(45, \'B\', true, 72)`. Requirement: among eligible rows only, retain programs whose average score is at least 85. Which query is exact?',
          [
            'SELECT program, AVG(score) FROM grant_scores WHERE eligible = true GROUP BY program HAVING AVG(score) >= 85;',
            'SELECT program, AVG(score) FROM grant_scores WHERE AVG(score) >= 85 GROUP BY program;',
            'SELECT program, AVG(score) FROM grant_scores GROUP BY program HAVING eligible = true;',
            'SELECT program, AVG(score) FROM grant_scores WHERE eligible = true HAVING score >= 85;',
          ],
          0,
          'Eligibility shapes group membership in WHERE, while the computed average threshold belongs in HAVING; only program A survives.',
          true
        ),
      ],
      keyPrerequisites: ['pg-sql-group-summaries', 'pg-sql-filter-rows', 'pg-sql-test-null'],
    },
    visual: {
      type: 'flow',
      id: 'pg-sql-filter-groups-flow',
      title: 'WHERE and HAVING Act at Different Stages',
      alt: 'Five stages show source loans, WHERE removing returned rows, GROUP BY forming member buckets, COUNT computing summaries, and HAVING retaining counts of at least two.',
      subtitle: 'Row conditions shape groups; aggregate conditions select completed groups.',
      caption: 'A condition belongs at the earliest stage where its referenced value exists and matches the stated rule.',
      stages: [
        { heading: 'FROM rows', body: 'Seven loan rows enter the pipeline' },
        { heading: 'WHERE rows', body: 'Remove rows with a recorded return date' },
        { heading: 'GROUP BY', body: 'Partition current loans by member_id' },
        { heading: 'Compute counts', body: 'Each member group receives COUNT(*)' },
        { heading: 'HAVING groups', body: 'Keep only counts greater than or equal to 2' },
      ],
    },
    sourceEntries: [
      {
        source_anchor: 'course-sources/tutorial-sql.md:13 → PostgreSQL 18 §2.7 (https://www.postgresql.org/docs/18/tutorial-agg.html#TUTORIAL-AGG)',
        source_atom: 'WHERE selects aggregate input rows before grouping; HAVING selects group rows after groups and aggregates are computed.',
        source_role: 'direct',
        verdict: 'supported',
      },
      {
        source_anchor: 'PostgreSQL 18 §7.2.3 (https://www.postgresql.org/docs/18/queries-table-expressions.html#QUERIES-GROUP)',
        source_atom: 'After WHERE, GROUP BY forms groups and HAVING eliminates group rows that do not satisfy its condition.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'Nonaggregate group-key conditions can be legal in HAVING, but ungrouped source columns cannot be referenced there; HAVING need not always contain an aggregate. Construction prompts supply exact text, Boolean, or NULL row-filter fragments, so grading targets WHERE-versus-HAVING placement.',
      },
      {
        source_anchor: 'PostgreSQL 18 SELECT, HAVING clause (https://www.postgresql.org/docs/18/sql-select.html)',
        source_atom: 'HAVING filters group rows and can turn a query into a grouped query even without explicit GROUP BY.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The introductory decision rule intentionally excludes advanced implicit-single-group HAVING forms.',
      },
      {
        source_anchor: 'PostgreSQL 18 §4.1.2.7 typed constants (https://www.postgresql.org/docs/18/sql-syntax-lexical.html#SQL-SYNTAX-CONSTANTS-GENERIC) and §8.5 date/time types (https://www.postgresql.org/docs/18/datatype-datetime.html)',
        source_atom: 'DATE followed by a single-quoted value is an explicit typed date constant used by the supplied row data.',
        source_role: 'direct',
        verdict: 'supported-with-conditions',
        conditions: 'The exact DATE literal tokens are supplied in prompts; learners use them only as fixed row values while deciding WHERE and HAVING placement.',
      },
    ],
    representation: {
      relationship: 'WHERE changes the rows inside each future group; HAVING later removes complete group summaries by aggregate result.',
      decision: 'Ask whether a condition refers to a source-row value or to a value that exists only after aggregation.',
      learner_action: 'Place each stated condition at its valid stage and compute the intermediate rows and groups.',
      text_alternative: 'The worked example traces all seven loans through row removal, member grouping, count computation, and final group removal.',
      source_anchor: 'PostgreSQL 18 §2.7 and §7.2.3 “GROUP BY and HAVING”',
    },
    terms: [
      {
        term: 'HAVING',
        first_use: 'Lesson summary',
        classification: 'defined-locally',
        definition_or_anchor: 'The clause that evaluates and filters group rows after aggregate values have been computed.',
      },
      {
        term: 'row-filter stage',
        first_use: 'Exposition error-model paragraph',
        classification: 'defined-locally',
        definition_or_anchor: 'The WHERE stage before groups and aggregate results exist.',
      },
    ],
  }),
];
