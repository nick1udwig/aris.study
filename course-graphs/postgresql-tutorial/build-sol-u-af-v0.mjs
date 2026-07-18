import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { assert, renderVisual, sha256, validateLessonSpec } from './af-course-helpers.mjs';
import { queryLessons } from './af-lessons-query.mjs';
import { joinSchemaLessons } from './af-lessons-joins-schema.mjs';
import { writeCapstoneLessons } from './af-lessons-write-capstones.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const repositoryRoot = path.resolve(here, '../..');
const suffix = 'sol-u-af-v0';
const graphFilename = 'postgresql-tutorial-agent-first-sol-u-v0.json';
const sourceMapFilename = 'postgresql-tutorial-agent-first-sol-u-v0.source-map.json';
const assetDirectoryName = `assets-${suffix}`;
const assetDirectory = path.join(here, assetDirectoryName);

const lessons = [...queryLessons, ...joinSchemaLessons, ...writeCapstoneLessons].map(validateLessonSpec);

function prerequisite(from, to, label) {
  return { from, to, kind: 'prerequisite', weight: 1, metadata: { label } };
}

function association(from, to, label) {
  return { from, to, kind: 'association', weight: 0.5, metadata: { label } };
}

function encompassing(from, to, weight, label) {
  return { from, to, kind: 'encompassing', weight, metadata: { label } };
}

const edges = [
  prerequisite('pg-sql-expression-result', 'pg-sql-project-columns', 'Selecting stored columns reuses the SELECT target-list mapping first practiced with literal expressions.'),
  prerequisite('pg-sql-project-columns', 'pg-sql-filter-rows', 'A filtering task first forms a SELECT-FROM result whose source rows the WHERE predicate tests.'),
  prerequisite('pg-sql-filter-rows', 'pg-sql-combine-predicates', 'A compound WHERE rule combines individual row predicates that the learner must already evaluate.'),
  prerequisite('pg-sql-filter-rows', 'pg-sql-test-null', 'IS NULL and IS NOT NULL are used as predicates in the established WHERE row-filtering procedure.'),
  prerequisite('pg-sql-test-null', 'pg-sql-top-n', 'The authored top-N tasks impose explicit NULL placement before applying a unique multi-key order and LIMIT.'),
  prerequisite('pg-sql-filter-rows', 'pg-sql-aggregate-rows', 'The authored aggregate tasks first establish the exact input set, then choose one aggregate that reduces those rows to the requested scalar measure.'),
  prerequisite('pg-sql-aggregate-rows', 'pg-sql-group-summaries', 'Each GROUP BY bucket is reduced with an aggregate operation already understood on one input set.'),
  prerequisite('pg-sql-group-summaries', 'pg-sql-filter-groups', 'HAVING can be interpreted only after groups and their aggregate results have been formed.'),
  prerequisite('pg-sql-test-null', 'pg-sql-filter-groups', 'The authored group-filter tasks use IS NULL to remove completed rows before forming and testing current-record groups.'),
  prerequisite('pg-sql-project-columns', 'pg-sql-inner-join', 'A join report still has to project qualified output columns from its two table sources.'),
  prerequisite('pg-sql-inner-join', 'pg-sql-left-join', 'Outer-join preservation extends the already mastered equality-pairing model of an inner join.'),
  prerequisite('pg-sql-test-null', 'pg-sql-left-join', 'Interpreting NULL-extended right-side columns for an unmatched left row requires distinguishing SQL NULL from an ordinary value.'),
  prerequisite('pg-sql-create-table', 'pg-sql-enforce-table-rules', 'A PRIMARY KEY identity rule is declared on a column or table inside a CREATE TABLE definition.'),
  prerequisite('pg-sql-create-table', 'pg-sql-require-values', 'A NOT NULL presence rule is declared on a column inside a CREATE TABLE definition.'),
  prerequisite('pg-sql-test-null', 'pg-sql-require-values', 'The learner must distinguish a missing SQL NULL from an ordinary supplied value before requiring column presence.'),
  prerequisite('pg-sql-enforce-table-rules', 'pg-sql-enforce-relationships', 'The introductory foreign-key tasks always target a supplied PRIMARY KEY, so parent row identity comes first.'),
  prerequisite('pg-sql-require-values', 'pg-sql-enforce-relationships', 'The foreign-key tasks distinguish optional child references from required references declared NOT NULL.'),
  prerequisite('pg-sql-create-table', 'pg-sql-insert-rows', 'An explicit INSERT mapping uses the supplied table columns and types established by a table definition.'),
  prerequisite('pg-sql-filter-rows', 'pg-sql-target-data-changes', 'An UPDATE WHERE guard targets the same evaluated row set as a SELECT WHERE filter before assigning new values.'),
  prerequisite('pg-sql-filter-rows', 'pg-sql-delete-rows', 'A DELETE WHERE guard targets the same evaluated row set as a SELECT WHERE filter before removing it.'),
  prerequisite('pg-sql-target-data-changes', 'pg-sql-atomic-transactions', 'The transaction tasks bundle multiple guarded UPDATE statements whose intended row effects must already be understood.'),
  prerequisite('pg-sql-atomic-transactions', 'pg-sql-verify-tentative-changes', 'Tentative command tags and keyed values can gate a finish only after the learner understands the open transaction and its mutually exclusive outcomes.'),
  prerequisite('pg-sql-inner-join', 'pg-sql-report-capstone', 'The capstone must pair loan rows with member rows to return human-readable member names.'),
  prerequisite('pg-sql-filter-groups', 'pg-sql-report-capstone', 'The capstone first filters source rows and then keeps groups by their aggregate count.'),
  prerequisite('pg-sql-combine-predicates', 'pg-sql-report-capstone', 'An overdue-loan input set must require both an unreturned row and a due date before the supplied cutoff.'),
  prerequisite('pg-sql-top-n', 'pg-sql-report-capstone', 'The final report must impose a unique ranking and return only the requested number of groups.'),
  prerequisite('pg-sql-verify-tentative-changes', 'pg-sql-safe-change-capstone', 'The safe-change workflow must read both command tags and keyed tentative records before choosing its single transaction finish.'),
  prerequisite('pg-sql-insert-rows', 'pg-sql-safe-change-capstone', 'Every safe-change case inserts an audit row with an explicit column-to-value mapping inside the transaction.'),
  prerequisite('pg-sql-combine-predicates', 'pg-sql-safe-change-capstone', 'The guarded return update must match both the supplied loan key and its still-open state before recording a return.'),
  prerequisite('pg-sql-test-null', 'pg-sql-safe-change-capstone', 'The guarded return workflow tests returned_on IS NULL before changing the loan and inserting its audit row.'),

  association('pg-sql-enforce-relationships', 'pg-sql-inner-join', 'A foreign key documents an intended parent-child relationship, while an INNER JOIN can use a supplied key mapping without requiring the learner to declare that constraint.'),

  encompassing('pg-sql-report-capstone', 'pg-sql-inner-join', 0.8, 'Every capstone report pairs related rows with an explicit ON condition, substantially rehearsing inner-join construction.'),
  encompassing('pg-sql-report-capstone', 'pg-sql-filter-groups', 0.8, 'Every capstone report separates pre-group WHERE filtering from an aggregate HAVING threshold.'),
  encompassing('pg-sql-report-capstone', 'pg-sql-top-n', 0.7, 'Every capstone report ends with a deterministic multi-key order and a requested LIMIT.'),
  encompassing('pg-sql-safe-change-capstone', 'pg-sql-atomic-transactions', 0.9, 'Every safe-change problem opens one transaction, verifies tentative state, and chooses COMMIT or ROLLBACK.'),
  encompassing('pg-sql-safe-change-capstone', 'pg-sql-verify-tentative-changes', 0.9, 'Every safe-change problem combines command-tag evidence with keyed tentative-state checks before its finish.'),
  encompassing('pg-sql-safe-change-capstone', 'pg-sql-target-data-changes', 0.8, 'Every safe-change problem performs a guarded UPDATE and reasons about its exact target rows.'),
  encompassing('pg-sql-safe-change-capstone', 'pg-sql-insert-rows', 0.7, 'Every safe-change problem inserts a related audit row with an explicit column list, though insertion is not the main decision.'),
];

function assetForLesson(lesson) {
  if (!lesson.visual) return null;
  return {
    id: lesson.visual.id,
    kind: 'image',
    src: `${assetDirectoryName}/${lesson.visual.id}.svg`,
    mime_type: 'image/svg+xml',
    alt: lesson.visual.alt,
    caption: lesson.visual.caption,
    metadata: {
      generator: `course-graphs/postgresql-tutorial/build-${suffix}.mjs`,
      generation_method: 'deterministic SVG with bounded cards, fixed connector gutters, and line-count assertions',
      source_node: lesson.id,
      color_dependency: 'none; labels, table values, line styles, and numbered stages carry meaning',
      instructional_use: 'worked-example evidence',
      license: 'original course asset; repository policy applies',
    },
  };
}

function graphNode(lesson) {
  const knowledgePoint = {
    id: lesson.kp.id,
    title: lesson.kp.title,
    exposition: lesson.kp.exposition,
    example: lesson.kp.examples[0],
    examples: lesson.kp.examples,
    problems: lesson.kp.problems,
    media: [],
    example_media: lesson.visual ? [{
      example_index: 0,
      media: [{
        asset_id: lesson.visual.id,
        role: 'worked-example-diagram',
        caption: lesson.visual.caption,
        presentation: 'full-width',
      }],
    }] : [],
  };
  if (lesson.kp.keyPrerequisites?.length) knowledgePoint.key_prerequisites = lesson.kp.keyPrerequisites;
  return {
    id: lesson.id,
    title: lesson.title,
    summary: lesson.summary,
    media: [],
    knowledge_points: [knowledgePoint],
    tags: lesson.tags,
  };
}

const nodeIds = lessons.map((lesson) => lesson.id);
assert(nodeIds.length === 22, `expected 22 atomic lessons after four documented splits, received ${nodeIds.length}`);
assert(new Set(nodeIds).size === nodeIds.length, 'duplicate lesson ID');
assert(lessons[0].tags.includes('course-orientation'), 'orientation must be first');
assert(lessons.filter((lesson) => lesson.tags.includes('course-orientation')).length === 1, 'exactly one orientation is required');

const visualLessons = lessons.filter((lesson) => lesson.visual);
assert(new Set(visualLessons.map((lesson) => lesson.visual.id)).size === visualLessons.length, 'duplicate visual ID');
fs.mkdirSync(assetDirectory, { recursive: true });
for (const lesson of visualLessons) {
  fs.writeFileSync(path.join(assetDirectory, `${lesson.visual.id}.svg`), renderVisual(lesson.visual));
}

const course = {
  id: 'postgresql-tutorial-agent-first',
  title: 'PostgreSQL SQL: From Questions to Safe Changes',
  description: 'Turn small PostgreSQL tables into precise answers, trustworthy multi-table reports, and guarded all-or-nothing changes through a community tool-library case.',
  source: 'course-sources/tutorial.md; course-sources/tutorial-sql.md; version-pinned PostgreSQL 18 documentation sections resolved from those tutorial indexes and listed in the companion source map.',
  media_assets: visualLessons.map(assetForLesson),
  nodes: lessons.map(graphNode),
  edges,
  inter_course_edges: [],
};

const allKnowledgePointIds = lessons.map((lesson) => lesson.kp.id);
assert(new Set(allKnowledgePointIds).size === allKnowledgePointIds.length, 'duplicate knowledge-point ID');
const allProblems = lessons.flatMap((lesson) => lesson.kp.problems);
assert(allProblems.length === 132, `expected 132 authored problems, received ${allProblems.length}`);
assert(new Set(allProblems.map((problem) => problem.id)).size === allProblems.length, 'duplicate problem ID');

const sourceFiles = ['course-sources/tutorial.md', 'course-sources/tutorial-sql.md'];
const sourceManifest = sourceFiles.map((relativePath) => {
  const data = fs.readFileSync(path.join(repositoryRoot, relativePath));
  return { path: relativePath, sha256: sha256(data), bytes: data.length };
});
const assetManifest = visualLessons.map((lesson) => {
  const relativePath = `course-graphs/postgresql-tutorial/${assetDirectoryName}/${lesson.visual.id}.svg`;
  const data = fs.readFileSync(path.join(repositoryRoot, relativePath));
  return { path: relativePath, sha256: sha256(data), bytes: data.length };
});

const allowedSourceVerdicts = new Set(['supported', 'supported-after-revision', 'conflict', 'unsupported']);
function normalizedSourceVerdict(entry, lesson) {
  const verdict = entry.verdict === 'supported-with-conditions' ? 'supported' : entry.verdict;
  assert(allowedSourceVerdicts.has(verdict), `${lesson.id}: unsupported source verdict ${entry.verdict}`);
  return verdict;
}

const sourceEntries = lessons.flatMap((lesson) => lesson.sourceEntries.map((entry) => ({
  source_anchor: entry.source_anchor,
  source_atom: entry.source_atom,
  learner_action: lesson.summary,
  disposition: 'teach',
  source_role: entry.source_role,
  node_id: lesson.id,
  knowledge_point_id: lesson.kp.id,
  verdict: normalizedSourceVerdict(entry, lesson),
  ...(entry.conditions ? { conditions: entry.conditions } : {}),
})));

const externalSources = [...new Set(sourceEntries
  .flatMap((entry) => entry.source_anchor.match(/https:\/\/[^\s)]+/g) ?? [])
  .map((url) => url.replace(/[.,;:]$/, '')))].sort();

const sourceMap = {
  course_id: course.id,
  candidate_version: suffix,
  scope: [
    'Beginner PostgreSQL SQL for shaping, filtering, ordering, aggregating, grouping, and joining small relational tables, then creating a constrained schema and making guarded atomic changes.',
    'The two user-named local Markdown files are navigation indexes; technical claims are grounded in the version-pinned PostgreSQL 18 pages to which those indexes lead, plus narrowly required PostgreSQL 18 reference sections.',
  ],
  target_learner: 'An adult beginner comfortable with spreadsheet-like rows and columns but new to SQL and programming.',
  available_modalities: ['concise text', 'PostgreSQL SQL code', 'small source and result tables', 'exact SVG process and relationship diagrams'],
  tools_required: ['a PostgreSQL-compatible query client or practice environment'],
  assumed_knowledge: ['basic computer use', 'whole-number and decimal arithmetic', 'spreadsheet-like rows, columns, and column headings'],
  promise: 'Turn raw PostgreSQL tables into trustworthy answers and safe changes, culminating in an overdue-loans report and a verified all-or-nothing return workflow.',
  frozen_blueprint: 'postgresql-tutorial-agent-first-sol-u-v0.blueprint.yaml',
  source_manifest: sourceManifest,
  corpus_routing: [
    {
      source_anchor: 'course-sources/tutorial.md:5-7',
      source_atom: 'The supplied tutorial declares an introductory, hands-on, non-comprehensive scope and routes learners onward to the SQL-language documentation.',
      use: 'Learner-contract scope and authorization path to the linked PostgreSQL documentation; not used alone to entail SQL behavior.',
    },
    {
      source_anchor: 'course-sources/tutorial-sql.md:5-15',
      source_atom: 'The supplied Chapter 2 index links the official pages for concepts, tables, insertion, querying, joins, aggregates, updates, and deletions.',
      use: 'Stable local routing inventory for the user-named material; each taught claim cites the resolved version-pinned page.',
    },
    {
      source_anchor: 'course-sources/tutorial.md:26-31',
      source_atom: 'The supplied Part I index links advanced tutorial pages including foreign keys and transactions.',
      use: 'Stable local route for the two frozen beginner safety capabilities; unrelated advanced links were not converted into lessons.',
    },
  ],
  external_sources: externalSources,
  entries: sourceEntries,
  blueprint_change_log: [
    {
      change: 'Expanded evidence anchors from the two local tutorial indexes to version-pinned PostgreSQL 18 documentation.',
      reason: 'The local Markdown files contain only scope prose and linked tables of contents; they route to but do not entail SQL semantics. The user explicitly allowed PostgreSQL documentation when required.',
      learner_effect: 'No lesson was added from the documentation outline; every external page was opened to satisfy an already frozen claim packet.',
    },
    {
      change: 'Split pg-sql-enforce-relationships into pg-sql-enforce-table-rules plus a narrowed foreign-key pg-sql-enforce-relationships successor.',
      reason: 'Single-table rule selection and cross-table key direction have independent failure signatures, representations, prerequisites, and remediation.',
      learner_effect: 'Constraint discrimination can be remediated separately from parent-child relationship tracing.',
    },
    {
      change: 'Further narrowed pg-sql-enforce-table-rules to PRIMARY KEY identity and added pg-sql-require-values for NOT NULL presence; UNIQUE and CHECK were deferred from this introductory graph.',
      reason: 'Identity, required-value presence, duplicate-value policy, and arbitrary Boolean checks have different failure signatures. Keeping only the two constraints consumed by later foreign-key work and the beginner schema-design promise avoids bundling four remediation targets.',
      learner_effect: 'A learner can remediate row identity separately from missing required values, while UNIQUE and CHECK remain explicit out-of-scope follow-ons.',
    },
    {
      change: 'Split pg-sql-target-data-changes into a narrowed guarded-UPDATE node plus pg-sql-delete-rows.',
      reason: 'UPDATE assignment and retained-row reasoning diverge from DELETE removal semantics and its unqualified whole-table hazard.',
      learner_effect: 'A learner who can target one write form but not the other receives focused practice without blocking transaction work unnecessarily.',
    },
    {
      change: 'Narrowed the orientation to computing and naming one literal numeric expression, and narrowed INSERT to one explicit-column single-row mapping.',
      reason: 'String-literal boundaries, integer-division behavior, defaults, multi-row VALUES, and conversion failures were independently assessable topics that were not required by the promised destination.',
      learner_effect: 'The first lesson now establishes one clean success model, and insertion practice measures column/value mapping without hidden default or bulk-insert subskills.',
    },
    {
      change: 'Split pg-sql-atomic-transactions into atomic transaction control plus pg-sql-verify-tentative-changes for command-tag and keyed-state verification.',
      reason: 'Opening and finishing an all-or-nothing block has a different failure signature from interpreting affected-row counts and inspecting tentative values before that finish.',
      learner_effect: 'A learner can remediate transaction boundaries separately from the evidence gate that the final safe-change workflow consumes.',
    },
    {
      change: 'Added direct NULL prerequisites to top-N ordering, group filtering, LEFT JOIN preservation, presence constraints, and the safe-change capstone.',
      reason: 'The final task bank directly assesses explicit NULL placement, an IS NULL pre-group filter, NULL-extended join rows, missing required values, and an IS NULL write guard. The frozen blueprint treated some of these as optional associations or omitted them.',
      learner_effect: 'Learners encounter scalar NULL reasoning before any task that uses NULL as ordering, grouping input, preservation, presence, or targeting evidence.',
    },
    {
      change: 'Revised prerequisite witnesses after grounding: project→top-N became NULL→top-N; project→aggregate became filter→aggregate; NULL became a direct prerequisite of group filtering and safe-change; and compound-predicate prerequisites were added to both capstones.',
      reason: 'The authored tasks—not outline adjacency—determine the smallest prior capability actually consumed. Projecting columns reaches both top-N and aggregation transitively, while the direct edges protect the NULL ordering, selected aggregate input set, active-row group filter, and compound capstone guards that are assessed.',
      learner_effect: 'The graph prevents learners from reaching assessed NULL placement, input-set reduction, active-row grouping, or compound guards without the needed prior reasoning.',
    },
    {
      change: 'Narrowed LEFT JOIN to left-row preservation, match multiplicity, and NULL extension, and separated PRIMARY KEY and NOT NULL prerequisites before foreign-key work.',
      reason: 'ON-versus-WHERE placement is a distinct outer-join filtering target and was not required by the promised capstones, while foreign-key tasks independently consume eligible parent identity and optional-versus-required child presence.',
      learner_effect: 'The outer-join node now has one coherent trace target, and no learner is assessed on a required child reference before both of its prerequisite decisions have been practiced.',
    },
    {
      change: 'Narrowed scalar aggregation and grouped summaries to choosing one aggregate over present inputs; deferred aggregate NULL-skipping and mixed grouped-versus-ungrouped select-list diagnosis.',
      reason: 'Function choice, NULL-input policy, and select-list validity have different error signatures. Only function choice and one-row/per-group reduction are required by the report destination.',
      learner_effect: 'Beginners practice COUNT, SUM, AVG, MIN, and MAX as single-purpose reductions without an unannounced NULL or query-validity subtest.',
    },
    {
      change: 'Narrowed the report representative case from members with open loans to members with truly overdue loans.',
      reason: '“Overdue” requires both an unreturned row and a due date strictly before a supplied cutoff; open status alone did not entail the promised operational report.',
      learner_effect: 'Every report case now states and checks both overdue conditions before grouping, ranking, and limiting.',
    },
    {
      change: 'Reframed the safe-change representative case from a loan plus tool-availability update to one guarded loan update plus one explicit audit-event insert.',
      reason: 'The frozen two-update story did not exercise the promised insert dependency consistently. A keyed return event gives both statements a concrete relationship that can be verified before one finish.',
      learner_effect: 'Every capstone case verifies one update tag, one insert tag, and both keyed tentative records before choosing COMMIT or ROLLBACK.',
    },
  ],
  representation_ledger: lessons.map((lesson) => ({
    node_id: lesson.id,
    knowledge_point_id: lesson.kp.id,
    source_anchor: lesson.representation.source_anchor,
    relationship: lesson.representation.relationship,
    decision: lesson.visual ? 'instructional-svg' : 'structured-text',
    ...(lesson.visual ? { asset_id: lesson.visual.id } : { reason: lesson.representation.reason ?? lesson.representation.decision }),
    learner_action: lesson.representation.learner_action,
    text_alternative: lesson.representation.text_alternative,
  })),
  terminology_ledger: lessons.flatMap((lesson) => (lesson.terms ?? []).map((entry) => ({
    node_id: lesson.id,
    knowledge_point_id: lesson.kp.id,
    ...entry,
  }))),
  prerequisite_witnesses: edges.filter((edge) => edge.kind === 'prerequisite').map((edge) => ({
    from: edge.from,
    to: edge.to,
    witness: edge.metadata.label,
  })),
  encompassing_witnesses: edges.filter((edge) => edge.kind === 'encompassing').map((edge) => ({
    from: edge.from,
    to: edge.to,
    weight: edge.weight,
    witness: edge.metadata.label,
  })),
  problem_bank: {
    knowledge_points: lessons.length,
    acquisition_per_knowledge_point: 4,
    reserved_review_per_knowledge_point: 2,
    total_acquisition: lessons.length * 4,
    total_reserved_review: lessons.length * 2,
    policy: 'Reserved cases use new schemas, values, traces, or failure modes and are absent from exposition, examples, and acquisition prompts.',
  },
  asset_manifest: assetManifest,
  exclusions: [
    'installation, server administration, roles, permissions, backup, replication, and performance tuning',
    'indexes, query plans, views, recursive queries, window functions, inheritance, and procedural SQL',
    'production migrations, concurrency-control design beyond beginner transaction boundaries, and application-language APIs',
    'UNIQUE and CHECK constraint design, column-default semantics, multi-row INSERT, and bulk data loading',
    'independent construction or escaping of text, date, timestamp, and Boolean literal tokens; every such token needed by an assessed query is supplied',
    'aggregate NULL-skipping and mixed grouped-versus-ungrouped select-list diagnosis, plus ON-versus-WHERE outer-join filtering',
  ],
  unresolved_uncertainty: [],
};

fs.writeFileSync(path.join(here, graphFilename), `${JSON.stringify(course, null, 2)}\n`);
fs.writeFileSync(path.join(here, sourceMapFilename), `${JSON.stringify(sourceMap, null, 2)}\n`);

process.stdout.write(`${JSON.stringify({
  graph: path.relative(repositoryRoot, path.join(here, graphFilename)),
  source_map: path.relative(repositoryRoot, path.join(here, sourceMapFilename)),
  nodes: lessons.length,
  problems: allProblems.length,
  assets: assetManifest.length,
  edges: edges.length,
}, null, 2)}\n`);
