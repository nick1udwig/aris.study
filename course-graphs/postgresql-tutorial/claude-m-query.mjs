import { multipleChoice, validateLessonSpec, written } from './af-course-helpers.mjs';

const lines = (...parts) => parts.join('\n');

export const claudeQueryLessons = [
  validateLessonSpec({
    id: 'cpg-join-match',
    title: 'Pair Related Rows with JOIN',
    summary: 'Trace an inner join by pairing rows whose supplied ON equality is true.',
    tags: ['postgresql', 'join', 'relational-data'],
    kp: {
      id: 'cpg-join-match-core',
      title: 'An inner join returns the row pairs that satisfy ON',
      exposition: lines(
        'A join query combines rows from two table sources. The `ON` expression says which rows are paired; for an equality join, a left row pairs with every right row whose key value is equal. Physical row position is irrelevant.',
        '',
        'An inner join returns matching pairs only. Qualify columns with their table names when the same column name could come from either table, and select only the fields required by the result contract. Think in pairings for correctness even though PostgreSQL can execute the join more efficiently than comparing every possible pair.'
      ),
      examples: [
        lines(
          'Use the diagram. Loan rows `(L2, 7)` and `(L3, 9)` carry tool IDs. Tool rows `(7, drill)` and `(8, rake)` are matched by `loans.tool_id = tools.tool_id`. L2 pairs with drill; L3 has no tool 9 partner and produces no inner-join row.'
        ),
        lines(
          'Sales rows `(S1, C1)` and `(S2, C1)` both match the one carts row `(C1, north)`. The join produces two rows—one for each matching sales/cart pair. Matching does not first collapse repeated key values.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-join-acq-pairs',
          'Left rows have keys A, B, B. Right rows have keys B and C. With equality on key, how many inner-join pairs are produced?',
          ['2', '1', '3', '4'],
          0,
          'Each of the two left B rows pairs with the one right B row; A and C are unmatched.'
        ),
        written(
          'cpg-join-acq-query',
          'Schemas are `loans(loan_id, member_id)` and `members(member_id, member_name)`. Write a query returning loan_id and member_name for matching IDs using explicit JOIN/ON syntax.',
          'The answer must join loans to members on equality of their qualified member_id columns and select loans.loan_id plus members.member_name. Equivalent table aliases are acceptable.',
          'SELECT loans.loan_id, members.member_name FROM loans JOIN members ON loans.member_id = members.member_id;'
        ),
        multipleChoice(
          'cpg-join-acq-unmatched',
          'An inner join begins with loan L8 carrying member_id 99, but no members row has ID 99. What happens to L8?',
          ['It produces no joined row', 'It appears with an invented member', 'It pairs with the first members row', 'It appears twice with blank member IDs'],
          0,
          'An inner join ignores a left row when no right row satisfies the ON condition.'
        ),
        written(
          'cpg-join-acq-diagnose-position',
          'A learner pairs the first loans row with the first tools row because both appear first, despite unequal tool_id values. Diagnose the rule error and state the evidence that should decide the pair.',
          'The response must reject positional matching and require the supplied ON expression/key equality to decide pairs.',
          'Row position does not establish a join. Compare the loan and tool key values and pair them only when the ON equality is true.'
        ),
        multipleChoice(
          'cpg-join-review-qualified',
          'During mixed review, both `orders` and `customers` contain `customer_id`. Which ON condition makes the intended sources explicit?',
          ['orders.customer_id = customers.customer_id', 'customer_id = customer_id', 'orders = customers', 'orders.customer_id = orders.customer_id'],
          0,
          'Qualified names show that the order key is compared with the customer key from the other table.',
          true
        ),
        written(
          'cpg-join-review-trace',
          'Left rows are shipments `(S1, R2)`, `(S2, R3)`, `(S3, R2)` as `(shipment_id, route_id)`. Right rows are routes `(R2, west)` and `(R4, east)`. List every inner-join result `(shipment_id, region)` for equality on route_id.',
          'The answer must return `(S1, west)` and `(S3, west)` only; S2 has no R3 match and R4 has no shipment match.',
          '(S1, west) and (S3, west).',
          true
        ),
      ],
      keyPrerequisites: ['cpg-select-list'],
    },
    visual: {
      type: 'join',
      id: 'cpg-inner-join-pairing',
      title: 'ON Equality Creates Matching Pairs',
      subtitle: 'Trace key values, not row positions.',
      alt: 'Two loan rows L2 tool 7 and L3 tool 9 appear left. Tool rows 7 drill and 8 rake appear right. A connector links L2 tool 7 to tool 7 drill. L3 is dashed as unmatched. The inner result contains only L2 and drill.',
      caption: 'Follow each loan key to every equal tool key; an unmatched loan contributes no inner-join row.',
      left: {
        heading: 'loans',
        rows: [{ label: 'L2 | tool 7' }, { label: 'L3 | tool 9', unmatched: true }],
      },
      right: {
        heading: 'tools',
        rows: [{ label: '7 | drill' }, { label: '8 | rake' }],
      },
      matches: [[0, 0]],
      result: {
        heading: 'inner-join result',
        rows: [{ label: 'L2 | drill' }],
      },
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:12 → PostgreSQL 18 §2.6, inner joins (https://www.postgresql.org/docs/18/tutorial-join.html)',
      source_atom: 'Join queries combine rows from table sources and use an expression to specify which rows are paired; unmatched rows are omitted from an inner join, and qualification disambiguates repeated column names.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Equality keys connect zero, one, or several matching row pairs.',
      learner_action: 'Follow the connector for each equal key and enumerate result pairs.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-left-join',
    title: 'Preserve Every Row from the Reporting Side',
    summary: 'Use a left outer join when unmatched rows from the named reporting side must remain visible.',
    tags: ['postgresql', 'left-join', 'outer-join'],
    kp: {
      id: 'cpg-left-join-core',
      title: 'A left join keeps unmatched left rows with null right fields',
      exposition: lines(
        'A left outer join performs the same `ON` matching as an inner join, then preserves every row from the table written on the left. If a left row has no right-side match, PostgreSQL substitutes empty, **null** values for the right-side columns.',
        '',
        'Choose the left side from the reporting promise. “Every member, with any matching loan” requires members on the left. In these results, read a null right-side field as the visible marker that no matching right row was found.'
      ),
      examples: [
        lines(
          'Use the diagram. Members `(1, Ada)` and `(2, Bo)` are on the left; only a loan for member 1 exists on the right. Member 1 returns with its loan. Member 2 also returns, with a null loan field, because every member was promised.'
        ),
        lines(
          'If the same sources use an inner join, member 2 disappears. The changed outcome is not a different match condition—it is the left join’s unmatched-row preservation.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-left-join-acq-side',
          'A report must show every warehouse and any matching shipment. Which table belongs on the left of a left join?',
          ['warehouses', 'shipments', 'Either side gives the same preservation', 'Only a third table'],
          0,
          'The table whose every row is promised—warehouses—must be the preserved left side.'
        ),
        written(
          'cpg-left-join-acq-trace',
          'Left rows are projects P1 and P2. Right rows contain task T7 for P1 only. List the left-join result as `(project, task)`, using `NULL` for the absent right value.',
          'The response must include `(P1, T7)` and `(P2, NULL)`; it must not omit P2 or invent a task.',
          '(P1, T7) and (P2, NULL).'
        ),
        multipleChoice(
          'cpg-left-join-acq-contrast',
          'Which result distinguishes a left join from an inner join when one left key has no match?',
          ['The unmatched left row remains with null right fields', 'The unmatched left row pairs with every right row', 'All matched rows disappear', 'The right table is deleted'],
          0,
          'Null-extended preservation of the unmatched left row is the defining changed outcome here.'
        ),
        written(
          'cpg-left-join-acq-query',
          'Schemas are `members(member_id, member_name)` and `loans(loan_id, member_id)`. Write a query returning every member name and any matching loan_id using a left join.',
          'The answer must place members on the left, join on qualified member_id equality, and select member_name plus loan_id. LEFT JOIN and LEFT OUTER JOIN are both acceptable.',
          'SELECT members.member_name, loans.loan_id FROM members LEFT JOIN loans ON members.member_id = loans.member_id;'
        ),
        multipleChoice(
          'cpg-left-join-review-roster',
          'During delayed review, a roster must include every instructor even if no class row matches. Which source order is exact?',
          ['instructors LEFT JOIN classes', 'classes LEFT JOIN instructors', 'instructors JOIN classes using an inner join', 'classes only'],
          0,
          'Every instructor is promised, so instructors must be the preserved left source.',
          true
        ),
        written(
          'cpg-left-join-review-multiple',
          'Left rows contain customer C1 and C2. Right rows contain orders O1 and O2 for C1 and none for C2. List all left-join `(customer, order)` rows.',
          'The answer must include two matched C1 rows and one null-extended C2 row: `(C1,O1)`, `(C1,O2)`, `(C2,NULL)`.',
          '(C1, O1), (C1, O2), and (C2, NULL).',
          true
        ),
      ],
      keyPrerequisites: ['cpg-join-match'],
    },
    visual: {
      type: 'join',
      id: 'cpg-left-join-preservation',
      title: 'LEFT JOIN Preserves the Left Side',
      subtitle: 'Matching still happens first; preservation handles no match.',
      alt: 'Members 1 Ada and 2 Bo appear on the left. One loan for member 1 appears on the right. A connector links member 1 to the loan. Member 2 is dashed as unmatched. The result contains Ada with L5 and Bo with NULL.',
      caption: 'Compare the unmatched left row with its null-extended result row; no right record is invented.',
      left: {
        heading: 'members (preserved)',
        rows: [{ label: '1 | Ada' }, { label: '2 | Bo', unmatched: true }],
      },
      right: {
        heading: 'loans',
        rows: [{ label: 'L5 | member 1' }],
      },
      matches: [[0, 0]],
      result: {
        heading: 'left-join result',
        rows: [{ label: 'Ada | L5' }, { label: 'Bo | NULL', nullExtended: true }],
      },
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:12 → PostgreSQL 18 §2.6, left outer joins (https://www.postgresql.org/docs/18/tutorial-join.html)',
      source_atom: 'A left outer join returns each left-table row at least once and substitutes null right-side fields when no matching right row exists.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Ordinary match pairs are supplemented by one null-extended result for each unmatched left row.',
      learner_action: 'Compare inner and left outputs and mark which reporting-side promise requires preservation.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-aggregate-measure',
    title: 'Compress Rows into One Requested Measure',
    summary: 'Choose COUNT, SUM, AVG, MIN, or MAX from the one-value question and compute it over the exact input set.',
    tags: ['postgresql', 'aggregate-functions', 'count'],
    kp: {
      id: 'cpg-aggregate-measure-core',
      title: 'An aggregate computes one result from multiple input rows',
      exposition: lines(
        'An aggregate function computes one result from multiple input rows. Choose the function from the question: `count` for how many rows, `sum` for a total, `avg` for a mean, `min` for the smallest value, and `max` for the largest.',
        '',
        'The **input set** matters as much as the function. An earlier `WHERE` condition decides which rows enter the aggregate; the aggregate cannot be used in that same `WHERE` stage because its value does not exist until after the input rows are selected.'
      ),
      examples: [
        lines(
          'Use the diagram. Four loan rows enter a filter; three have status `open`. Those three rows form the input set, so `SELECT count(*) FROM loans WHERE status = \'open\';` returns one value: `3`.'
        ),
        lines(
          'The values 10, 20, and 60 share one input set. `sum` gives 90, `avg` gives 30, `min` gives 10, and `max` gives 60. All are valid calculations; only `sum` answers “what is the total?”'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-aggregate-acq-function',
          'A request asks for the largest supplied reading. Which aggregate matches?',
          ['max(reading)', 'sum(reading)', 'avg(reading)', 'count(*)'],
          0,
          'MAX answers the largest-value question.'
        ),
        written(
          'cpg-aggregate-acq-count',
          'Table `tickets(ticket_id, status)` has statuses open, closed, open, open. Write a query returning one value named `open_count` for the number of open rows, using exact supplied token `\'open\'`, and state the value.',
          'The answer must filter status = \'open\', apply count(*), alias it open_count, and state 3.',
          "SELECT count(*) AS open_count FROM tickets WHERE status = 'open'; The value is 3."
        ),
        multipleChoice(
          'cpg-aggregate-acq-input',
          'Rows have amounts 5, 8, and 12; only the last two pass an earlier filter. What does `sum(amount)` over that input set return?',
          ['20', '25', '12', '2'],
          0,
          'The aggregate sees only the filtered input values 8 and 12, whose sum is 20.'
        ),
        written(
          'cpg-aggregate-acq-stage-error',
          'A draft says `SELECT city FROM weather WHERE temp_lo = max(temp_lo);`. Explain the stage problem without repairing it with a subquery.',
          'The response must say WHERE selects aggregate input rows before max is computed, so max(temp_lo) is unavailable in that WHERE. A subquery repair is explicitly not required.',
          'WHERE must choose the input rows before MAX is computed, so max(temp_lo) cannot be used there.'
        ),
        multipleChoice(
          'cpg-aggregate-review-average',
          'During mixed review, the values reaching an aggregate are 12, 18, and 30. What does `avg(value)` return?',
          ['20', '60', '12', '30'],
          0,
          'The arithmetic mean is (12 + 18 + 30) / 3 = 20.',
          true
        ),
        written(
          'cpg-aggregate-review-minimum',
          'Table `shipments(shipment_id, mass)` contains masses 42, 17, and 25. Write one query returning the smallest mass under heading `lightest_mass`, and state the result.',
          'The answer must use min(mass) AS lightest_mass from shipments and state 17.',
          'SELECT min(mass) AS lightest_mass FROM shipments; The result is 17.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-filter-predicate'],
    },
    visual: {
      type: 'flow',
      id: 'cpg-aggregate-input-pipeline',
      title: 'Form the Input Set, Then Aggregate',
      subtitle: 'The function sees only rows that survive earlier filtering.',
      eyebrow: 'TRACE THE MEASURE',
      accent: '#b35b2e',
      alt: 'A four-stage flow shows four loan rows, filtering status open, three surviving input rows, and count producing the scalar result 3.',
      caption: 'Circle the three surviving rows before computing the count; changing the input set changes the measure.',
      stages: [
        { heading: 'Source rows', body: 'Four loan rows enter the query' },
        { heading: 'Apply WHERE', body: 'Keep only rows with status open' },
        { heading: 'Input set', body: 'Three open rows reach the aggregate' },
        { heading: 'Compute count', body: 'One scalar result: 3' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:13 → PostgreSQL 18 §2.7, aggregate definition and WHERE timing (https://www.postgresql.org/docs/18/tutorial-agg.html)',
      source_atom: 'Aggregate functions compute one result from multiple rows; count, sum, avg, max, and min answer distinct questions, and WHERE selects rows before aggregate computation.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Filtering forms an input set that one aggregate compresses to a scalar.',
      learner_action: 'Mark the surviving rows, then compute the requested measure over exactly those values.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-group-summary',
    title: 'Compute One Measure per Group',
    summary: 'Partition input rows by a key and run the aggregate independently for every represented key.',
    tags: ['postgresql', 'group-by', 'aggregate-functions'],
    kp: {
      id: 'cpg-group-summary-core',
      title: 'GROUP BY produces one aggregate result per represented key',
      exposition: lines(
        '`GROUP BY` partitions the current input rows into buckets that share a key value. Each aggregate is computed separately over the rows in one bucket, producing one output row per represented key.',
        '',
        'The selected group key has one value for its bucket, and aggregate expressions have one result for that bucket. An unrelated detail column usually has several possible values and therefore does not belong in this grouped select list. A key with no input row forms no group when the query starts from the detail table.'
      ),
      examples: [
        lines(
          'Use the diagram. Open loan rows carry member IDs 4, 4, and 9. `GROUP BY member_id` forms a two-row bucket for 4 and a one-row bucket for 9. `count(*)` produces `(4, 2)` and `(9, 1)`.'
        ),
        lines(
          'If member 12 has no loan row in the input table, no member-12 bucket exists and no zero row appears. Producing a complete roster with zero cases would require starting from and preserving the roster, a different result contract.'
        ),
      ],
      problems: [
        written(
          'cpg-group-acq-orders',
          'Rows in `orders(order_id, customer_id)` have customer IDs 7, 8, 7, 7. Write a query returning customer_id and `count(*) AS order_count` per represented customer, and state results without assuming output order.',
          'The answer must group by customer_id, count each bucket, and state `(7,3)` and `(8,1)` in either order.',
          'SELECT customer_id, count(*) AS order_count FROM orders GROUP BY customer_id; Results are (7, 3) and (8, 1), in either order.'
        ),
        multipleChoice(
          'cpg-group-acq-buckets',
          'Group keys in the input are A, B, A, C, B. How many output rows does `GROUP BY key` produce before any HAVING filter?',
          ['3', '5', '2', '1'],
          0,
          'The represented distinct keys A, B, and C form three buckets and therefore three summary rows.'
        ),
        written(
          'cpg-group-acq-invalid-detail',
          'A draft says `SELECT category, item_id, count(*) FROM items GROUP BY category;`. Explain why `item_id` is not a well-defined ordinary result for a category containing several items, then remove it.',
          'The response must identify that a category group can contain several item_id values and repair the query to select category plus count(*) grouped by category.',
          'A category bucket can contain several item IDs, so no single item_id represents it. Use SELECT category, count(*) FROM items GROUP BY category;.'
        ),
        multipleChoice(
          'cpg-group-acq-no-zero',
          'A query starts from loans and groups by member_id. Member 5 has no loan row in the input. What summary row appears for member 5?',
          ['No group row appears', '(5, 0) appears automatically', '(5, NULL) always appears', 'One row appears for every possible integer ID'],
          0,
          'GROUP BY forms buckets from represented input keys; an absent key creates no bucket.'
        ),
        written(
          'cpg-group-review-regions',
          'During delayed review, sales regions in the input are north, south, north, north. Write a query returning region and `count(*) AS sale_count` per region, and state the two summaries without assuming order.',
          'The answer must group by region and state north 3 and south 1.',
          'SELECT region, count(*) AS sale_count FROM sales GROUP BY region; Results are north 3 and south 1.',
          true
        ),
        multipleChoice(
          'cpg-group-review-average',
          'Rows are `(garden, 20)`, `(garden, 40)`, `(power, 90)` as `(category, cost)`. What does grouping by category with `avg(cost)` produce?',
          ['garden 30 and power 90', 'one overall average 50', 'garden 60 and power 90', 'three detail rows'],
          0,
          'AVG runs independently over costs 20 and 40 in the garden bucket and over 90 in the power bucket.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-aggregate-measure'],
    },
    visual: {
      type: 'flow',
      id: 'cpg-group-bucket-flow',
      title: 'Partition Rows, Then Aggregate Each Bucket',
      subtitle: 'Every represented key gets its own aggregate input set.',
      eyebrow: 'TRACE GROUPS',
      accent: '#4267a8',
      alt: 'A four-stage flow shows three open loan rows with member IDs 4, 4, and 9, partitioning into member buckets, counting each bucket, and producing rows 4 count 2 and 9 count 1.',
      caption: 'Assign every row to a key bucket before running count inside each bucket.',
      stages: [
        { heading: 'Input rows', body: 'Member keys are 4, 4, and 9' },
        { heading: 'Partition keys', body: 'Two rows in bucket 4; one in bucket 9' },
        { heading: 'Aggregate buckets', body: 'COUNT runs once inside each group' },
        { heading: 'Summary rows', body: 'Return (4, 2) and (9, 1)' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:13 → PostgreSQL 18 §2.7, GROUP BY examples (https://www.postgresql.org/docs/18/tutorial-agg.html)',
      source_atom: 'GROUP BY with aggregates produces one output row per represented key, with each aggregate computed over rows matching that key.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Distinct keys partition one input set into independent aggregate buckets.',
      learner_action: 'Assign rows to buckets and compute one measure in each.',
    },
  }),

  validateLessonSpec({
    id: 'cpg-having-stage',
    title: 'Place Each Condition at Its Query Stage',
    summary: 'Place source-row conditions in WHERE and aggregate-result conditions in HAVING.',
    tags: ['postgresql', 'where', 'having', 'group-by'],
    kp: {
      id: 'cpg-having-stage-core',
      title: 'WHERE shapes aggregate inputs; HAVING selects completed groups',
      exposition: lines(
        'A grouped query has two filtering stages. `WHERE` selects source rows before groups and aggregates are computed, so it controls what enters each bucket. `HAVING` selects group rows after aggregate values exist, so it can test `count`, `max`, or another group result.',
        '',
        'Place a condition at the earliest stage where its referenced value exists. A row status exists before grouping and belongs in `WHERE`; a threshold such as `count(*) >= 2` exists only after grouping and belongs in `HAVING`. Trace the intermediate input rows and group summaries separately.'
      ),
      examples: [
        lines(
          'Use the diagram. Seven loans include five open rows. `WHERE status = \'open\'` removes two closed rows. Grouping the five survivors yields member counts 2, 1, and 2. `HAVING count(*) >= 2` removes the one-count summary, leaving two member groups.'
        ),
        lines(
          '`WHERE count(*) >= 2` is a stage error: no group count exists while source rows are being selected. Moving the threshold to `HAVING` lets it act on completed group rows.'
        ),
      ],
      problems: [
        multipleChoice(
          'cpg-having-acq-placement',
          'A grouped report should include only rows whose status is `open`, then retain groups whose count is at least 3. Which placement is correct?',
          ["WHERE status = 'open' GROUP BY key HAVING count(*) >= 3", "WHERE count(*) >= 3 GROUP BY key HAVING status = 'open'", "GROUP BY key WHERE status = 'open'", "HAVING status = 'open' AND count(*) >= 3"],
          0,
          'Status is a source-row condition for WHERE; count is a computed group value for HAVING.'
        ),
        written(
          'cpg-having-acq-query',
          'Table `tasks(task_id, team_id, state)` exists. Using exact token `\'open\'`, write a query returning team_id and `count(*) AS open_count` for teams represented by at least two open tasks.',
          'The answer must filter open rows in WHERE, group by team_id, and use HAVING count(*) >= 2. Output order is not assessed.',
          "SELECT team_id, count(*) AS open_count FROM tasks WHERE state = 'open' GROUP BY team_id HAVING count(*) >= 2;"
        ),
        multipleChoice(
          'cpg-having-acq-trace',
          'After WHERE, group counts are A=3, B=1, C=2. Which groups survive `HAVING count(*) > 2`?',
          ['A only', 'A and C', 'B and C', 'All groups'],
          0,
          'Only count 3 is strictly greater than 2; equality at C=2 does not pass.'
        ),
        written(
          'cpg-having-acq-stage-explain',
          'Explain why `max(score) >= 90` can be tested in HAVING after grouping but not in WHERE of that same grouped computation.',
          'The response must state that WHERE runs before aggregate computation while HAVING evaluates completed group rows after MAX exists.',
          'WHERE chooses the input rows before MAX is computed. HAVING runs after each group has a maximum, so it can test that value.'
        ),
        multipleChoice(
          'cpg-having-review-average',
          'During mixed review, a report keeps only completed rows and then regions whose average amount exceeds 50. Which clause tests the average?',
          ['HAVING avg(amount) > 50', 'WHERE avg(amount) > 50', 'WHERE amount = avg(amount)', 'ORDER BY avg(amount) > 50'],
          0,
          'The per-region average exists only after the groups are computed, so the threshold belongs in HAVING.',
          true
        ),
        written(
          'cpg-having-review-trace',
          'Rows `(north, active)`, `(north, inactive)`, `(south, active)`, `(south, active)` are filtered by `WHERE state = \'active\'`, grouped by region, then filtered by `HAVING count(*) >= 2`. State the intermediate group counts and final surviving summaries.',
          'The answer must remove north inactive, count north=1 and south=2, then keep south=2 only.',
          'After WHERE, north has 1 row and south has 2. HAVING keeps only `(south, 2)`.',
          true
        ),
      ],
      keyPrerequisites: ['cpg-filter-predicate', 'cpg-group-summary'],
    },
    visual: {
      type: 'flow',
      id: 'cpg-where-having-stages',
      title: 'WHERE and HAVING Filter Different Things',
      subtitle: 'Rows first; completed summaries later.',
      eyebrow: 'PLACE THE CONDITION',
      accent: '#8a5b22',
      alt: 'A five-stage flow shows seven source rows, WHERE keeping five open rows, GROUP BY forming three member buckets, count producing values 2, 1, and 2, and HAVING keeping the two groups whose count is at least 2.',
      caption: 'Name the value each condition references, then place it at the stage where that value exists.',
      stages: [
        { heading: 'Source rows', body: 'Seven loan rows begin the query' },
        { heading: 'WHERE rows', body: 'Keep five rows whose status is open' },
        { heading: 'GROUP BY', body: 'Form three member buckets' },
        { heading: 'Compute count', body: 'Group counts become 2, 1, and 2' },
        { heading: 'HAVING groups', body: 'Keep the two counts at least 2' },
      ],
    },
    sourceEntries: [{
      source_anchor: 'course-sources/tutorial-sql.md:13 → PostgreSQL 18 §2.7, WHERE/HAVING interaction (https://www.postgresql.org/docs/18/tutorial-agg.html)',
      source_atom: 'WHERE selects aggregate input rows before grouping, while HAVING selects group rows after groups and aggregates have been computed.',
      source_role: 'direct',
      verdict: 'cited',
    }],
    representation: {
      relationship: 'Two filters act on different representations at different stages.',
      learner_action: 'Trace row membership, group formation, aggregate values, and surviving summaries in order.',
    },
  }),
];
