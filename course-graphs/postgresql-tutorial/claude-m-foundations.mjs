import { multipleChoice, validateLessonSpec, written } from './af-course-helpers.mjs';

const lines = (...parts) => parts.join('\n');

export const claudeFoundationLessons = [
  validateLessonSpec({
    id: 'cpg-orientation-result-contract',
    title: 'Decide What One Answer Row Means',
    summary: 'Turn a plain-language request into a result grain, displayed fields, and inclusion rule before writing SQL.',
    tags: ['course-orientation', 'postgresql', 'query-planning'],
    kp: {
      id: 'cpg-orientation-result-contract-core',
      title: 'A result contract fixes what each answer row means',
      exposition: lines(
        'A query is useful only when its rows mean what the requester thinks they mean. Before choosing SQL clauses, write a three-part result contract: **grain** states what one result row represents; **fields** name the facts that must appear, in order; and **membership** says which source cases belong, including boundary cases.',
        '',
        'This contract becomes your test for every later clause. It also exposes a common mistake early: one row per loan, one row per member, and one row per member summary are three different answers even when they use the same tables.'
      ),
      examples: [
        lines(
          'A repair desk asks: “List each uncollected repair, its customer, and promised date.” The grain is one row per uncollected repair, not one per customer, because a customer can own two repairs. The fields are repair ID, customer name, and promised date. Membership requires the collected date to be missing.',
          '',
          'That contract lets us reject a customer-summary query before worrying about its syntax.'
        ),
        lines(
          'A lending desk asks: “Count active loans for each member.” The grain changes to one summary row per member represented among active loans. Member ID and the count are displayed fields; individual loan IDs are inputs, not output rows. Membership includes active loans only.'
        ),
      ],
      problems: [
        written(
          'cpg-orientation-acq-repair-grain',
          'A bike shop asks: “Show every unfinished service job, the bike tag, and its promised date.” A customer can have several jobs. State the result grain, the three displayed fields, and the membership rule.',
          'The response must specify one row per unfinished service job; display job identifier, bike tag, and promised date; and include only unfinished jobs. It must not collapse rows to one per customer.',
          'One row represents one unfinished service job. Display job ID, bike tag, and promised date. Include a job only while it is unfinished.'
        ),
        multipleChoice(
          'cpg-orientation-acq-summary-grain',
          'A request says, “For each neighborhood represented among open requests, show the neighborhood and number of open requests.” What is the result grain?',
          ['One row per represented neighborhood', 'One row per open request', 'One row per requester', 'One row for the whole table'],
          0,
          'The phrase “for each neighborhood” and the per-neighborhood count define one summary row per represented neighborhood.'
        ),
        written(
          'cpg-orientation-acq-boundary',
          'A coordinator asks for reservations “before 2026-09-01,” showing reservation ID and start date. State the grain, fields, and whether a reservation starting exactly on 2026-09-01 belongs.',
          'The response must state one row per matching reservation, fields reservation ID and start date, and exclude the equality-boundary date because “before” is strict.',
          'Use one row per matching reservation with reservation ID and start date. A reservation on 2026-09-01 does not belong.'
        ),
        multipleChoice(
          'cpg-orientation-acq-field-role',
          'A request says, “List tool names for loans whose status is open.” Which result contract is exact?',
          [
            'One row per matching loan; display tool name; use status only for membership',
            'One row per status; display status; use tool name only for membership',
            'One row per tool table; display every tool column; ignore status',
            'One row total; display the number of open loans',
          ],
          0,
          'The loan is the repeated case, tool name is requested output, and status controls inclusion without needing display.'
        ),
        written(
          'cpg-orientation-review-inspections',
          'During mixed review, an inspector asks: “For every failed inspection, show site code, inspection date, and inspector name.” A site may fail more than once. Write the three-part result contract.',
          'The answer must state one row per failed inspection, the three requested displayed fields, and failed-only membership. It must not choose one row per site.',
          'Grain: one row per failed inspection. Fields: site code, inspection date, inspector name. Membership: failed inspections only.',
          true
        ),
        multipleChoice(
          'cpg-orientation-review-inventory',
          'A warehouse request says, “Show each aisle represented among low-stock items and the smallest remaining quantity in that aisle.” Which grain matches the request?',
          ['One summary row per represented aisle', 'One row per low-stock item', 'One row per quantity value', 'One row for the warehouse'],
          0,
          'The output groups low-stock items by aisle and reports one measure for each represented aisle.',
          true
        ),
      ],
      keyPrerequisites: [],
    },
    visual: {
      type: 'flow',
      id: 'cpg-result-contract-flow',
      title: 'Turn a Request into a Result Contract',
      subtitle: 'Fix the answer before choosing SQL clauses.',
      eyebrow: 'PLAN THE ANSWER',
      accent: '#7a4db5',
      alt: 'A three-stage flow: identify what one answer row represents, list displayed fields in order, and state the inclusion rule with its boundary.',
      caption: 'Trace a request through grain, fields, and membership; later SQL choices must preserve all three.',
      stages: [
        { heading: 'Choose grain', body: 'What does one answer row represent?' },
        { heading: 'Name fields', body: 'Which facts appear, and in what order?' },
        { heading: 'Set membership', body: 'Which cases pass, including boundaries?' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:11-13 → PostgreSQL 18 §2.5 and §2.7 (https://www.postgresql.org/docs/18/tutorial-select.html; https://www.postgresql.org/docs/18/tutorial-agg.html)',
      source_atom: 'SELECT defines returned columns and row restrictions, while GROUP BY changes output to one row per represented key; the result-contract routine is a pedagogical synthesis of those documented behaviors.',
      source_role: 'synthesis',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'A request maps to grain, fields, and membership.',
      learner_action: 'Trace each phrase in a request to one part of the contract.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-session-target',
    title: 'Aim the Client at the Intended Database',
    summary: 'Distinguish the PostgreSQL server, database, client, and current session target in a supplied setup.',
    tags: ['postgresql', 'client-server', 'psql'],
    kp: {
      id: 'cpg-session-target-core',
      title: 'A client session sends statements to one selected database',
      exposition: lines(
        'PostgreSQL uses a client/server model. The server manages database files, accepts connections, and performs requested database actions. A **client** such as `psql` is the program through which you send commands.',
        '',
        'One server can manage multiple databases. Starting `psql` with a database name opens a session aimed at that database. Quitting `psql` ends the client session; deleting a database is a separate, explicit operation. Before running a statement, identify the database named by the connection—not merely the machine running the server.'
      ),
      examples: [
        lines(
          'Sam runs `psql tool_lab`, creates a table, and later enters `\\q`. The client session ends. Reconnecting with `psql tool_lab` targets the same database, so quitting the earlier client did not itself remove the table.'
        ),
        lines(
          'One PostgreSQL server manages `practice` and `operations`. A prompt for a session connected to `practice` means the next SQL statement targets `practice`; naming the server alone does not switch the statement to `operations`.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-session-acq-role',
          'A learner types SQL into `psql`, which sends it to PostgreSQL for execution. Which component is the client?',
          ['psql', 'The database files', 'The PostgreSQL server process', 'The table named in the SQL'],
          0,
          'psql is the frontend client application; the server accepts its connection and performs database actions.'
        ),
        written(
          'cpg-session-acq-target',
          'One server manages databases `sandbox` and `billing`. The learner starts `psql sandbox`. State which database receives the next SQL statement and why.',
          'The answer must name sandbox and connect that target to the database argument supplied to psql, not merely to the shared server.',
          'The statement goes to sandbox because `psql sandbox` opened the session to that database.'
        ),
        multipleChoice(
          'cpg-session-acq-quit',
          'A learner enters `\\q` at a `psql` prompt after creating a table. What does `\\q` do?',
          ['Ends the psql client session', 'Drops the current database', 'Deletes the newest table', 'Stops every PostgreSQL server connection'],
          0,
          '`\\q` quits the psql client and returns control to the command shell; it does not delete database objects.'
        ),
        written(
          'cpg-session-acq-diagnose',
          'Mina intended to practice in database `lab` but the connection command shown in her notes is `psql live`. Identify the execution-boundary problem and give the corrected command using the supplied name `lab`.',
          'The response must state that the session would target live and repair the command to `psql lab`; no installation or permission diagnosis is required.',
          'The shown command targets live. Use `psql lab` to open the intended practice session.'
        ),
        multipleChoice(
          'cpg-session-review-frontend',
          'During delayed review, a graphical application connects to a PostgreSQL server and submits a query. In the client/server model, what role does the graphical application play?',
          ['Client application', 'Database cluster', 'Stored table', 'Server process'],
          0,
          'Clients can be text tools, graphical applications, web servers, or other programs that request database operations.',
          true
        ),
        written(
          'cpg-session-review-reconnect',
          'A user exits a client connected to database `events`, then opens a new client session to `events`. Explain what changed and what target stayed the same.',
          'The answer must distinguish the ended/new client sessions from the unchanged named database target. It must not claim that quitting removed the database.',
          'The first client session ended and a new session began. Both sessions target the database named events; quitting the client did not drop that database.',
          true
        ),
      ],
      keyPrerequisites: [],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial.md:13-15 → PostgreSQL 18 §§1.2 and 1.4 (https://www.postgresql.org/docs/18/tutorial-arch.html; https://www.postgresql.org/docs/18/tutorial-accessdb.html)',
      source_atom: 'PostgreSQL follows a client/server model; psql is an interactive client opened for a named database, and \\q quits psql.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'One client session connects through a server to one named database.',
      learner_action: 'Map each supplied label to client, server, database, or session.',
      no_visual_reason: 'A four-row role table in problems is clearer than an additional architecture diagram for this binary identification target.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-table-shape',
    title: 'Read a Table as Repeated Typed Rows',
    summary: 'Identify what one supplied row represents and check that every row follows the same named, typed column shape.',
    tags: ['postgresql', 'relational-data', 'tables'],
    kp: {
      id: 'cpg-table-shape-core',
      title: 'A table repeats one declared row shape',
      exposition: lines(
        'A PostgreSQL table is a named collection of rows. Every row in that table has the same named columns, and each column has a specific data type. Read the table definition as a reusable row shape: column names tell you what each position means, and types constrain the kind of value stored there.',
        '',
        'Row order is not part of the stored table contract. If an answer needs a particular display order, a later query must request it explicitly.'
      ),
      examples: [
        lines(
          'For `loans(loan_id integer, borrower varchar(80), due_on date)`, row `(7, \'Ari\', \'2026-08-05\')` follows the shape: integer ID, character name, and date. A second loan uses the same three columns in the same declared positions.'
        ),
        lines(
          'A proposed row `(\'drill\', 9, \'2026-09-01\')` does not match `tools(tool_id integer, tool_name varchar(80), acquired_on date)`: the text tool name occupies the integer ID position. The table definition, not the row’s visual spacing, reveals the mismatch.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-table-shape-acq-row',
          'Given `members(member_id integer, member_name varchar(80))`, which supplied row follows the declared column types and order?',
          ["(4, 'Bo')", "('Bo', 4)", "(4, 'Bo', 'north')", "('4', 12)"],
          0,
          'The first value is an integer ID and the second is character data for the name.'
        ),
        written(
          'cpg-table-shape-acq-meaning',
          'A table is declared as `shipments(shipment_id integer, mass integer, shipped_on date)`. State what one row represents and name the meaning and broad type of each position.',
          'The response must describe one shipment row and map shipment_id to integer, mass to integer, and shipped_on to date.',
          'One row represents one shipment: an integer shipment ID, an integer mass, and a shipment date.'
        ),
        multipleChoice(
          'cpg-table-shape-acq-order',
          'A table contains valid rows but no query has requested an order. Which statement is supported?',
          ['SQL does not guarantee the table rows are returned in a particular order', 'Rows are always returned by the first integer column', 'Rows are always returned in insertion order', 'Rows are automatically sorted by every date column'],
          0,
          'The relational concepts page explicitly says table row order is not guaranteed unless results are sorted for display.'
        ),
        written(
          'cpg-table-shape-acq-repair',
          'Schema: `visits(visit_id integer, city varchar(80), visited_on date)`. Draft row: `(\'Portland\', 12, \'2026-05-09\')`. Diagnose the positional mismatch and rewrite the row using the same supplied values in schema order.',
          'The answer must identify that city and visit_id are swapped and produce `(12, \'Portland\', \'2026-05-09\')`.',
          "The text city is in the integer ID position. Use `(12, 'Portland', '2026-05-09')`."
        ),
        multipleChoice(
          'cpg-table-shape-review-sensors',
          'During mixed review, schema `samples(sample_id integer, reading real, observed_on date)` is supplied. Which value belongs in the third column of a row?',
          ["'2026-11-04'", '18.5', '72', "'sensor-a'"],
          0,
          'The third declared column is observed_on of type date, so the supplied date-form value belongs there.',
          true
        ),
        written(
          'cpg-table-shape-review-columns',
          'A supplied table definition is `bookings(booking_id integer, guest varchar(80), nights integer)`. A learner says each row can omit `nights` and shift later values left because rows may have different shapes. Correct the claim using the table contract.',
          'The response must state that rows in a table share the same named columns and types. It may note that missing values require SQL-supported handling, but it must reject arbitrary shape shifting.',
          'Every bookings row uses the same three named columns with their declared types; values cannot change meaning by shifting positions.',
          true
        ),
      ],
      keyPrerequisites: [],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:8 → PostgreSQL 18 §2.2 (https://www.postgresql.org/docs/18/tutorial-concepts.html)',
      source_atom: 'A table is a named collection of same-shaped rows with named typed columns, and SQL does not guarantee table-row order without explicit sorting.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'A schema maps each repeated row position to a name and type.',
      learner_action: 'Trace supplied row values to the corresponding schema columns.',
      no_visual_reason: 'Exact schema-to-row mappings are more inspectable as inline schemas and small tables than as a separate image.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-create-table',
    title: 'Create an Empty Table from a Supplied Shape',
    summary: 'Write CREATE TABLE with a table name and complete column-name/type pairs.',
    tags: ['postgresql', 'create-table', 'ddl'],
    kp: {
      id: 'cpg-create-table-core',
      title: 'CREATE TABLE materializes a supplied row shape',
      exposition: lines(
        '`CREATE TABLE` turns a supplied row shape into an empty table. After the table name, parentheses contain comma-separated column definitions. Each definition pairs one column name with one data type. A semicolon ends the statement.',
        '',
        'Creation establishes structure; it does not insert rows. Check the statement against the schema card before loading data: every requested column appears once, with its supplied type.'
      ),
      examples: [
        lines(
          'Schema card: `members(member_id integer, member_name varchar(80))`.',
          '',
          '```sql',
          'CREATE TABLE members (',
          '  member_id integer,',
          '  member_name varchar(80)',
          ');',
          '```',
          '',
          'The statement creates the two-column structure with zero member rows.'
        ),
        lines(
          'Draft: `CREATE TABLE visits (visit_id, visited_on date);`. The first definition lacks a type. With the supplied schema `visit_id integer`, repair it to `visit_id integer`; no visit row is created by that repair.'
        ),
      ],
      problems: [
        written(
          'cpg-create-table-acq-tools',
          'Write a PostgreSQL statement for the supplied schema `tools(tool_id integer, tool_name varchar(80), acquired_on date)`. Create only the empty structure.',
          'The response must use CREATE TABLE tools, declare all three columns with the supplied types, separate definitions correctly, and end the statement. It must not insert data.',
          'CREATE TABLE tools (tool_id integer, tool_name varchar(80), acquired_on date);'
        ),
        multipleChoice(
          'cpg-create-table-acq-missing-type',
          'Which draft is incomplete for schema `events(event_id integer, event_on date)`?',
          ['CREATE TABLE events (event_id, event_on date);', 'CREATE TABLE events (event_id integer, event_on date);', 'CREATE TABLE events (event_on date, event_id integer);', 'CREATE TABLE events (event_id int, event_on date);'],
          0,
          'The first draft gives event_id no data type; the other forms declare both columns, though one uses a different allowed order or integer spelling.'
        ),
        written(
          'cpg-create-table-acq-state',
          'After `CREATE TABLE lockers (locker_id integer, label varchar(80));` succeeds, how many rows does the statement itself add, and what structure now exists?',
          'The response must state zero rows and identify the two declared columns/types.',
          'It adds zero rows. The empty lockers table has integer locker_id and varchar(80) label columns.'
        ),
        multipleChoice(
          'cpg-create-table-acq-types',
          'A supplied schema needs one integer count, one character label up to 80 characters, and one calendar date. Which definitions match?',
          ['count integer, label varchar(80), recorded_on date', 'count date, label integer, recorded_on varchar(80)', 'count varchar(80), label date, recorded_on integer', 'count integer, label integer, recorded_on integer'],
          0,
          'The first mapping assigns integer to the count, varchar(80) to the bounded character label, and date to the calendar date.'
        ),
        written(
          'cpg-create-table-review-deliveries',
          'During delayed review, construct the empty table for `deliveries(delivery_id integer, destination varchar(80), due_on date)`.',
          'The answer must create deliveries and include exactly the three supplied name/type definitions. Equivalent whitespace and line breaks are acceptable.',
          'CREATE TABLE deliveries (delivery_id integer, destination varchar(80), due_on date);',
          true
        ),
        multipleChoice(
          'cpg-create-table-review-punctuation',
          'Which statement correctly separates three supplied column definitions?',
          ['CREATE TABLE readings (reading_id integer, low real, observed_on date);', 'CREATE TABLE readings reading_id integer, low real, observed_on date;', 'CREATE TABLE readings (reading_id integer low real observed_on date);', 'CREATE readings TABLE (reading_id integer, low real, observed_on date);'],
          0,
          'Column definitions belong inside parentheses, are comma-separated, and follow CREATE TABLE plus the table name.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-table-shape'],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:9 → PostgreSQL 18 §2.3 (https://www.postgresql.org/docs/18/tutorial-table.html)',
      source_atom: 'CREATE TABLE specifies the table name together with column names and their data types; SQL commands can span lines and terminate at a semicolon.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'A supplied schema maps directly to comma-separated column definitions.',
      learner_action: 'Check each schema field against one declaration.',
      no_visual_reason: 'The literal SQL block is the exact representation learners must construct and inspect.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-insert-rows',
    title: 'Insert a Row with an Explicit Mapping',
    summary: 'Map one supplied value to each named destination column in an INSERT statement.',
    tags: ['postgresql', 'insert', 'data'],
    kp: {
      id: 'cpg-insert-rows-core',
      title: 'INSERT maps VALUES to an explicit column list by position',
      exposition: lines(
        '`INSERT` populates a table with rows. Make one row’s mapping inspectable by listing destination columns explicitly, then supplying one value per column in the same order. Write supplied numeric inputs as numbers, and put supplied character and `YYYY-MM-DD` date inputs in single quotes.',
        '',
        'Before executing, draw positional pairs: first column to first value, second to second, and so on. Equal counts are necessary, but the meanings must also line up.'
      ),
      examples: [
        lines(
          'For `tools(tool_id integer, tool_name varchar(80))`, insert one supplied tool:',
          '',
          '```sql',
          "INSERT INTO tools (tool_id, tool_name) VALUES (7, 'drill');",
          '```',
          '',
          '`7` maps to `tool_id`; the supplied character value maps to `tool_name`.'
        ),
        lines(
          'Columns `(event_id, loan_id, returned_on)` and values `(31, \'2026-08-02\', 14)` have equal counts but wrong meanings: the date occupies `loan_id`. The corrected tuple `(31, 14, \'2026-08-02\')` follows the named mapping.'
        ),
      ],
      problems: [
        written(
          'cpg-insert-acq-member',
          'Table `members(member_id integer, member_name varchar(80))` exists. Insert the supplied row with ID 12 and exact name token `\'Noor\'` using an explicit column list.',
          'The answer must use INSERT INTO members, explicit columns member_id and member_name, and map 12 and the supplied name token in that order.',
          "INSERT INTO members (member_id, member_name) VALUES (12, 'Noor');"
        ),
        multipleChoice(
          'cpg-insert-acq-order',
          'For columns `(visit_id, city, visited_on)`, which tuple maps ID 8, city token `\'Salem\'`, and date token `\'2026-07-04\'` correctly?',
          ["(8, 'Salem', '2026-07-04')", "('Salem', 8, '2026-07-04')", "(8, '2026-07-04', 'Salem')", "('2026-07-04', 'Salem', 8)"],
          0,
          'VALUES map to the named columns by position, so ID, city, and date must follow that order.'
        ),
        written(
          'cpg-insert-acq-diagnose-count',
          'A draft says `INSERT INTO bins (bin_id, label, checked_on) VALUES (4, \'east\');`. Diagnose the mapping failure. Do not invent a date; state what information is missing.',
          'The response must identify three destination columns but only two supplied values and state that a checked_on value (or a deliberately omitted column using a revised explicit list) is required. It must not fabricate one.',
          'The three-column list has only two values, so checked_on has no mapped value. Supply its value or revise the explicit column list if omission is intended and allowed.'
        ),
        multipleChoice(
          'cpg-insert-acq-explicit-benefit',
          'Why does `INSERT INTO weather (date, city, temp_hi, temp_lo) VALUES (...)` remain inspectable even though its order differs from the table declaration?',
          ['The explicit column list defines the positional mapping', 'PostgreSQL sorts values by type', 'Dates always move to the first column', 'Column order is ignored during INSERT'],
          0,
          'An explicit list permits a different order because each VALUES position maps to the corresponding named column.'
        ),
        written(
          'cpg-insert-review-shipment',
          'During mixed review, table `shipments(shipment_id integer, destination varchar(80), shipped_on date)` exists. Insert ID 44 with supplied exact tokens `\'Reno\'` and `\'2026-12-03\'`, using an explicit column list.',
          'The answer must map the three supplied values to shipment_id, destination, and shipped_on. Equivalent whitespace is acceptable.',
          "INSERT INTO shipments (shipment_id, destination, shipped_on) VALUES (44, 'Reno', '2026-12-03');",
          true
        ),
        multipleChoice(
          'cpg-insert-review-remap',
          'Columns are explicitly listed as `(observed_on, reading_id, city)`. Which tuple correctly maps date `\'2027-01-05\'`, ID 3, and city `\'Mesa\'`?',
          ["('2027-01-05', 3, 'Mesa')", "(3, 'Mesa', '2027-01-05')", "('Mesa', '2027-01-05', 3)", "('2027-01-05', 'Mesa', 3)"],
          0,
          'The VALUES order follows the explicit column list, even when that list differs from the table declaration.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-create-table'],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:10 → PostgreSQL 18 §2.4 (https://www.postgresql.org/docs/18/tutorial-populate.html)',
      source_atom: 'INSERT populates tables; explicit column lists define value order, and the tutorial uses single-quoted nonnumeric inputs with an unambiguous date format.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Each named destination column maps positionally to one supplied value.',
      learner_action: 'Draw or state the column-to-value pairs before accepting an INSERT.',
      no_visual_reason: 'Parallel column and value lists in fenced SQL plus explicit prose mappings are more exact than an additional diagram.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-select-list',
    title: 'Return Exactly the Requested Columns',
    summary: 'Use the SELECT list to control result headings and their left-to-right order.',
    tags: ['postgresql', 'select', 'projection'],
    kp: {
      id: 'cpg-select-list-core',
      title: 'The SELECT list defines the result columns',
      exposition: lines(
        'A `SELECT` statement retrieves data. Its **select list** names the columns or expressions returned, in result order; `FROM` names the source table. Use explicit fields when an answer has a fixed shape. `*` means all columns and is convenient for quick inspection, but adding a table column would then change the result shape.',
        '',
        'A select-list expression can also compute a value, and `AS` can give that output a useful heading. Keep row membership out of the select list; a later `WHERE` stage decides which source rows belong.'
      ),
      examples: [
        lines(
          'From `tools(tool_id, tool_name, category, replacement_cost)`, a sheet requests tool name followed by cost:',
          '',
          '```sql',
          'SELECT tool_name, replacement_cost FROM tools;',
          '```',
          '',
          'Each source row contributes those two result values in that order; ID and category remain undisplayed.'
        ),
        lines(
          'A temperature report needs city and the midpoint of high and low readings. `SELECT city, (temp_hi + temp_lo) / 2 AS temp_avg FROM weather;` computes the expression for each row and labels the result `temp_avg`.'
        ),
      ],
      problems: [
        written(
          'cpg-select-acq-members',
          'Table `members(member_id, member_name, neighborhood)` exists. Write a query returning `member_name` first and `member_id` second for every row.',
          'The answer must select member_name, member_id in that order from members. Extra result columns do not satisfy the fixed shape.',
          'SELECT member_name, member_id FROM members;'
        ),
        multipleChoice(
          'cpg-select-acq-heading',
          'What heading does `SELECT temp_hi - temp_lo AS spread FROM weather;` request for the computed column?',
          ['spread', 'temp_hi', 'temp_lo', 'weather'],
          0,
          'AS relabels the expression output with the requested heading spread.'
        ),
        written(
          'cpg-select-acq-star',
          'An export contract requires exactly `tool_id` and `tool_name`, but a draft uses `SELECT * FROM tools;`. Explain the shape risk and write the explicit replacement.',
          'The response must say * returns all columns and can change if columns are added, then provide SELECT tool_id, tool_name FROM tools.',
          'The star returns every table column, not the fixed two-column contract. Use SELECT tool_id, tool_name FROM tools;.'
        ),
        multipleChoice(
          'cpg-select-acq-order',
          'Which query returns `destination` followed by `shipment_id`?',
          ['SELECT destination, shipment_id FROM shipments;', 'SELECT shipment_id, destination FROM shipments;', 'SELECT * FROM shipments;', 'SELECT destination FROM shipment_id;'],
          0,
          'Select-list order is result-column order.'
        ),
        written(
          'cpg-select-review-expression',
          'During delayed review, table `stock(item_id, quantity, reserved)` is supplied. Write a query returning item_id and the expression `quantity - reserved` under heading `available`.',
          'The answer must select item_id plus the supplied subtraction expression aliased available from stock.',
          'SELECT item_id, quantity - reserved AS available FROM stock;',
          true
        ),
        multipleChoice(
          'cpg-select-review-contract',
          'A result contract asks only for `city` and `observed_on`, in that order. Which select list is exact?',
          ['city, observed_on', 'observed_on, city', '*', 'city, observed_on, reading'],
          0,
          'The exact list contains only the two requested fields in their requested order.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-table-shape', 'cpg-insert-rows'],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:11 → PostgreSQL 18 §2.5, paragraphs on SELECT lists and expressions (https://www.postgresql.org/docs/18/tutorial-select.html)',
      source_atom: 'SELECT retrieves data; its select list controls returned columns or expressions, AS relabels expression output, and SELECT * is unstable for fixed production shapes.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'An ordered source-column subset maps into ordered result headings.',
      learner_action: 'Cross out undisplayed fields and trace selected fields left to right.',
      no_visual_reason: 'Inline schemas and literal SELECT blocks show the exact mapping without redundant imagery.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-filter-predicate',
    title: 'Keep Rows That Pass a Condition',
    summary: 'Apply a WHERE Boolean expression to every source row and trace strict or inclusive boundaries.',
    tags: ['postgresql', 'where', 'filtering'],
    kp: {
      id: 'cpg-filter-predicate-core',
      title: 'WHERE retains only rows whose condition is true',
      exposition: lines(
        '`WHERE` restricts a query to wanted rows. Its Boolean expression is evaluated for every source row, and only rows for which it is true are returned. Operators carry boundary meaning: `<` excludes equality, while `<=` includes it. `AND`, `OR`, and `NOT` combine or reverse conditions.',
        '',
        'Trace filters before reading the final output: write each source value, evaluate the condition, and mark the row kept or discarded. A comparison in the select list would display a truth value; it would not perform this membership step.'
      ),
      examples: [
        lines(
          'Use the diagram to trace due days 10, 12, and 15 through `due_day < 12`. Day 10 passes. Day 12 is equal to the strict cutoff and fails. Day 15 fails. Only the row with day 10 reaches the result.'
        ),
        lines(
          'Rows `(north, 4)`, `(north, 0)`, and `(south, 7)` are tested by `region = \'north\' AND quantity > 0`. Only `(north, 4)` makes both conditions true.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-filter-acq-boundary',
          'Rows have `score` values 8, 10, and 13. Which values survive `WHERE score < 10`?',
          ['8 only', '8 and 10', '10 and 13', 'All three'],
          0,
          'The strict less-than condition excludes the equality-boundary value 10.'
        ),
        written(
          'cpg-filter-acq-query',
          'Table `tools(tool_id, category)` exists. Write a query returning tool_id for rows whose category equals supplied token `\'garden\'`.',
          'The answer must select tool_id from tools and place category = \'garden\' in WHERE.',
          "SELECT tool_id FROM tools WHERE category = 'garden';"
        ),
        multipleChoice(
          'cpg-filter-acq-and',
          'Rows are `(open, 5)`, `(open, 12)`, and `(closed, 4)` as `(status, due_day)`. Which row survives `status = \'open\' AND due_day < 10`?',
          ['(open, 5)', '(open, 12)', '(closed, 4)', 'All three'],
          0,
          'Both predicates must be true; only the open row with due_day 5 passes.'
        ),
        written(
          'cpg-filter-acq-repair-projection',
          'A draft intended to remove expensive rows but says `SELECT item_id, cost > 50 FROM items;`. Diagnose what it returns and repair it to return item_id only for costs above 50.',
          'The answer must state that the draft displays a Boolean expression for every row and move cost > 50 into WHERE.',
          'The draft returns item_id plus a true/false column. Use SELECT item_id FROM items WHERE cost > 50;.'
        ),
        multipleChoice(
          'cpg-filter-review-inclusive',
          'During mixed review, a rule says “include capacities up to and including 20.” Which predicate matches?',
          ['capacity <= 20', 'capacity < 20', 'capacity > 20', 'capacity = 0'],
          0,
          '“Including 20” requires the inclusive <= boundary.',
          true
        ),
        written(
          'cpg-filter-review-or',
          'Table `requests(request_id, priority)` exists. Using supplied exact tokens `\'urgent\'` and `\'high\'`, write a query returning request_id when priority equals either value.',
          'The answer must select request_id from requests and use a WHERE condition combining the two supplied equality tests with OR. Equivalent parentheses are accepted.',
          "SELECT request_id FROM requests WHERE priority = 'urgent' OR priority = 'high';",
          true
        ),
      ],
      keyPrerequisites: ['cpg-select-list'],
    },
    visual: {
      type: 'flow',
      id: 'cpg-filter-row-gate',
      title: 'A WHERE Condition Gates Each Row',
      subtitle: 'Evaluate first; keep only true rows.',
      eyebrow: 'TRACE MEMBERSHIP',
      accent: '#2d7f6f',
      alt: 'A four-stage flow shows source due-day rows, evaluating due_day less than 12, marking true or false for each row, and returning only due day 10.',
      caption: 'Use the boundary row at 12 to verify that strict less-than excludes equality.',
      stages: [
        { heading: 'Source rows', body: 'due_day values 10, 12, and 15 enter' },
        { heading: 'Ask each row', body: 'Is due_day strictly less than 12?' },
        { heading: 'Mark truth', body: '10 true; 12 false; 15 false' },
        { heading: 'Return survivors', body: 'Only the due_day 10 row remains' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:11 → PostgreSQL 18 §2.5, WHERE qualification (https://www.postgresql.org/docs/18/tutorial-select.html)',
      source_atom: 'WHERE contains a Boolean expression; only rows for which it is true are returned, and AND, OR, and NOT are available.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Each source row passes through a true/false membership gate.',
      learner_action: 'Trace the boundary row and mark each source row kept or discarded.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-order-rows',
    title: 'Request the Display Order Explicitly',
    summary: 'Use one or more ORDER BY keys to make the complete result appear in the required order.',
    tags: ['postgresql', 'order-by', 'sorting'],
    kp: {
      id: 'cpg-order-rows-core',
      title: 'ORDER BY controls result order with successive keys',
      exposition: lines(
        'SQL does not guarantee table-row order. `ORDER BY` requests an order for the query result. `ASC` means ascending and is the default; `DESC` reverses the key. When rows tie on the first key, a second key decides their order, and later keys continue the same way.',
        '',
        'Sorting changes presentation, not membership. Form the wanted row set first, then order those rows. If a request needs a fully repeatable order, include enough keys to resolve every tie in the supplied data.'
      ),
      examples: [
        lines(
          'Three open loans are `(L3, 2026-08-02)`, `(L1, 2026-07-30)`, and `(L2, 2026-08-01)`. `ORDER BY due_on ASC` returns L1, L2, L3 from earliest to latest.'
        ),
        lines(
          'Rows `(B, 2026-09-01)`, `(A, 2026-09-01)`, and `(C, 2026-08-31)` sorted by `due_on ASC, loan_id ASC` yield C first, then A, then B. The second key resolves the shared September date.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-order-acq-direction',
          'A queue must show latest timestamp first. Which direction matches?',
          ['ORDER BY recorded_at DESC', 'ORDER BY recorded_at ASC', 'WHERE recorded_at DESC', 'SELECT DESC recorded_at'],
          0,
          'Descending order places larger/later timestamp values first.'
        ),
        written(
          'cpg-order-acq-query',
          'Table `loans(loan_id, due_on)` exists. Write a query returning both fields, ordered from earliest due date to latest.',
          'The answer must select loan_id and due_on from loans and order by due_on ascending; explicit ASC is preferred but optional because it is the default.',
          'SELECT loan_id, due_on FROM loans ORDER BY due_on ASC;'
        ),
        multipleChoice(
          'cpg-order-acq-tie',
          'Rows are `(3, north)`, `(1, north)`, `(2, south)` as `(item_id, region)`. What order follows `ORDER BY region ASC, item_id ASC`?',
          ['(1,north), (3,north), (2,south)', '(3,north), (1,north), (2,south)', '(2,south), (1,north), (3,north)', '(1,north), (2,south), (3,north)'],
          0,
          'Region orders north before south; item_id then orders the two north rows 1 before 3.'
        ),
        written(
          'cpg-order-acq-membership',
          'A query correctly filters three urgent tickets, then orders them by ticket_id. Explain whether ORDER BY can add a non-urgent ticket and why.',
          'The response must state that ORDER BY rearranges the already selected result and does not change row membership.',
          'No. WHERE determines the three survivors; ORDER BY only rearranges those result rows.'
        ),
        multipleChoice(
          'cpg-order-review-readings',
          'During delayed review, rows tie on `city`. Which clause sorts city alphabetically and then higher reading first within each city?',
          ['ORDER BY city ASC, reading DESC', 'ORDER BY reading DESC, city ASC', 'ORDER BY city DESC, reading ASC', 'WHERE city ASC, reading DESC'],
          0,
          'The first key is city ascending; reading descending is applied only within city ties.',
          true
        ),
        written(
          'cpg-order-review-full-sequence',
          'Rows `(R2, 4)`, `(R1, 4)`, `(R3, 2)` are `(request_id, priority_number)`. State the sequence produced by `ORDER BY priority_number ASC, request_id DESC`.',
          'The answer must put R3 first for priority 2, then resolve the priority-4 tie in descending request_id order as R2 then R1.',
          'R3, R2, R1.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-filter-predicate'],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:11 → PostgreSQL 18 §§2.2 and 2.5, ORDER BY examples (https://www.postgresql.org/docs/18/tutorial-concepts.html; https://www.postgresql.org/docs/18/tutorial-select.html)',
      source_atom: 'Table row order is not guaranteed; ORDER BY requests sorted output, and additional keys resolve rows tied on earlier keys.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Successive sort keys refine order only within earlier-key ties.',
      learner_action: 'Partition ties by the first key, then order within each tie by the next key.',
      no_visual_reason: 'Short ordered row lists make successive-key traces more exact and accessible than a separate image.',
    },
  }),
];
