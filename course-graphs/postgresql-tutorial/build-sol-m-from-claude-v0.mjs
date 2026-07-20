import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { assert, renderVisual, sha256, validateLessonSpec } from './af-course-helpers.mjs';
import { claudeFoundationLessons } from './claude-m-foundations.mjs';
import { claudeQueryLessons } from './claude-m-query.mjs';
import { claudeChangeLessons } from './claude-m-change.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const repositoryRoot = path.resolve(here, '../..');
const suffix = 'sol-m-from-claude-v0';
// Runtime discovery publishes files ending in -sol-u-v0. Keep the original
// Claude comparison label in the provenance metadata and asset paths while
// emitting a canonical graph that appears in the learner course library.
const graphFilename = 'postgresql-tutorial-from-claude-sol-u-v0.json';
const sourceMapFilename = 'postgresql-tutorial-from-claude-sol-u-v0.source-map.json';
const teachingDraftFilename = `postgresql-tutorial-${suffix}.teaching-draft.md`;
const assetDirectoryName = `assets-${suffix}`;
const assetDirectory = path.join(here, assetDirectoryName);

const lessons = [
  ...claudeFoundationLessons,
  ...claudeQueryLessons,
  ...claudeChangeLessons,
].map(validateLessonSpec);

function prerequisite(from, to, label) {
  return { from, to, kind: 'prerequisite', weight: 1, metadata: { label } };
}

function encompassing(from, to, weight, label) {
  return { from, to, kind: 'encompassing', weight, metadata: { label } };
}

const edges = [
  prerequisite('cpg-table-shape', 'cpg-create-table', 'A CREATE TABLE task translates a supplied row shape into named typed column definitions.'),
  prerequisite('cpg-session-target', 'cpg-create-table', 'Executing a CREATE TABLE safely requires identifying the database targeted by the current client session.'),
  prerequisite('cpg-create-table', 'cpg-insert-rows', 'An explicit INSERT maps values into columns declared by the target table.'),
  prerequisite('cpg-insert-rows', 'cpg-select-list', 'The authored projection traces use concrete rows whose values were mapped into the table.'),
  prerequisite('cpg-select-list', 'cpg-filter-predicate', 'A filtered query still needs an explicit SELECT/FROM result shape before WHERE controls row membership.'),
  prerequisite('cpg-filter-predicate', 'cpg-order-rows', 'ORDER BY rearranges the complete row set produced after filtering, so membership must be formed first.'),
  prerequisite('cpg-select-list', 'cpg-join-match', 'A join report selects fields from a combined row shape and therefore reuses explicit projection.'),
  prerequisite('cpg-join-match', 'cpg-left-join', 'Left-join preservation extends ordinary ON matching by retaining unmatched left rows.'),
  prerequisite('cpg-filter-predicate', 'cpg-aggregate-measure', 'A filtered aggregate must form its exact input row set before compressing it to one measure.'),
  prerequisite('cpg-aggregate-measure', 'cpg-group-summary', 'GROUP BY runs the already understood aggregate operation independently inside each key bucket.'),
  prerequisite('cpg-group-summary', 'cpg-having-stage', 'HAVING can be interpreted only after groups and their aggregate results have been formed.'),
  prerequisite('cpg-filter-predicate', 'cpg-update-guard', 'An UPDATE WHERE guard selects target rows by the same row-by-row Boolean rule used in SELECT.'),
  prerequisite('cpg-update-guard', 'cpg-transaction-decision', 'The transaction cases group multiple targeted updates whose row effects must already be traceable.'),
  prerequisite('cpg-left-join', 'cpg-report-capstone', 'The report bank requires choosing between matching-only output and preserving every reporting-side row.'),
  prerequisite('cpg-having-stage', 'cpg-report-capstone', 'Summary reports must separate pre-group membership from aggregate thresholds.'),
  prerequisite('cpg-order-rows', 'cpg-report-capstone', 'Every finished report must request the presentation order named by its contract.'),
  prerequisite('cpg-transaction-decision', 'cpg-atomic-return-capstone', 'The final workflow must choose one all-or-nothing finish after tracing its related statements.'),

  encompassing('cpg-report-capstone', 'cpg-join-match', 0.7, 'Most authored capstone reports construct or diagnose an explicit equality join while preserving the requested result grain.'),
  encompassing('cpg-report-capstone', 'cpg-having-stage', 0.6, 'Several capstone problems form WHERE-filtered groups and apply a HAVING threshold, though left-join and grain-diagnosis cases do not.'),
  encompassing('cpg-atomic-return-capstone', 'cpg-transaction-decision', 0.9, 'Every atomic-return problem requires selecting COMMIT or ROLLBACK for a complete multi-statement unit.'),
  encompassing('cpg-atomic-return-capstone', 'cpg-update-guard', 0.8, 'Every atomic-return construction or diagnosis traces the supplied loan update guard.'),
  encompassing('cpg-atomic-return-capstone', 'cpg-insert-rows', 0.7, 'Every atomic-return case checks the event column-to-value mapping, though insertion is not the terminal decision.'),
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
      generation_method: 'deterministic SVG using bounded flow cards or row-pair diagrams with fixed connector lanes',
      source_node: lesson.id,
      instructional_use: 'worked-example evidence',
      color_dependency: 'none; text, geometry, line style, and numbered stages carry all meaning',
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
  if (lesson.kp.keyPrerequisites?.length) {
    knowledgePoint.key_prerequisites = lesson.kp.keyPrerequisites;
  }
  return {
    id: lesson.id,
    title: lesson.title,
    summary: lesson.summary,
    media: [],
    knowledge_points: [knowledgePoint],
    tags: lesson.tags,
  };
}

assert(lessons.length === 17, `expected 17 grounded atomic lessons, received ${lessons.length}`);
assert(new Set(lessons.map((lesson) => lesson.id)).size === lessons.length, 'duplicate lesson ID');
assert(lessons[0].tags.includes('course-orientation'), 'orientation must be the first lesson');
assert(lessons.filter((lesson) => lesson.tags.includes('course-orientation')).length === 1, 'exactly one orientation is required');

const visualLessons = lessons.filter((lesson) => lesson.visual);
assert(visualLessons.length === 10, `expected 10 instructional visuals, received ${visualLessons.length}`);
assert(new Set(visualLessons.map((lesson) => lesson.visual.id)).size === visualLessons.length, 'duplicate visual ID');
fs.mkdirSync(assetDirectory, { recursive: true });
for (const lesson of visualLessons) {
  fs.writeFileSync(path.join(assetDirectory, `${lesson.visual.id}.svg`), renderVisual(lesson.visual));
}

const course = {
  id: 'postgresql-tutorial-from-claude',
  title: 'PostgreSQL: From Questions to Atomic Changes',
  description: 'Learn PostgreSQL by turning operational questions into exact result contracts, building multi-table reports, and tracing guarded changes that commit together or not at all.',
  source: 'course-sources/tutorial.md and course-sources/tutorial-sql.md, resolved to the linked version-pinned PostgreSQL 18 tutorial pages listed in the companion source map.',
  media_assets: visualLessons.map(assetForLesson),
  nodes: lessons.map(graphNode),
  edges,
  inter_course_edges: [],
};

const allKnowledgePointIds = lessons.map((lesson) => lesson.kp.id);
assert(new Set(allKnowledgePointIds).size === allKnowledgePointIds.length, 'duplicate knowledge-point ID');
const allProblems = lessons.flatMap((lesson) => lesson.kp.problems);
assert(allProblems.length === 102, `expected 102 authored problems, received ${allProblems.length}`);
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

const entries = lessons.flatMap((lesson) => lesson.sourceEntries.map((entry) => ({
  source_anchor: entry.source_anchor,
  source_atom: entry.source_atom,
  learner_action: lesson.summary,
  disposition: 'teach',
  source_role: entry.source_role,
  node_id: lesson.id,
  knowledge_point_id: lesson.kp.id,
  verdict: entry.verdict,
})));

const exclusions = [
  ['course-sources/tutorial.md:12; PostgreSQL 18 §1.1 Installation', 'Installation details are environment-specific and are excluded because the learner contract assumes an available PostgreSQL environment.'],
  ['course-sources/tutorial.md:14; PostgreSQL 18 §1.3 Creating a Database', 'Database creation, role permissions, and destructive dropdb operations are excluded; the course uses a supplied practice database.'],
  ['course-sources/tutorial-sql.md:10; PostgreSQL 18 §2.4 COPY', 'Bulk file loading is excluded because the terminal tasks need inspectable one-row INSERT mappings, not file-system administration.'],
  ['course-sources/tutorial-sql.md:11; PostgreSQL 18 §2.5 DISTINCT and subquery examples', 'Duplicate elimination and subqueries are valid follow-ons but are not required by the report or atomic-change destination.'],
  ['course-sources/tutorial-sql.md:12; PostgreSQL 18 §2.6 right/full/self joins', 'The course teaches inner matching and left-side preservation; other join variants are excluded to keep one independently assessed contrast.'],
  ['course-sources/tutorial-sql.md:13; PostgreSQL 18 §2.7 aggregate FILTER', 'Per-aggregate FILTER is excluded because WHERE/HAVING stage discrimination already reaches the terminal summary task.'],
  ['course-sources/tutorial-sql.md:15; PostgreSQL 18 §2.9 Deletions', 'DELETE is excluded because the promised operational change updates a loan and inserts an event; destructive removal would add an unused mastery target.'],
  ['course-sources/tutorial.md:28-29,31-32; views, foreign keys, window functions, inheritance', 'These advanced features are outside the bounded report-and-atomic-change destination and would require their own prerequisite ladders.'],
  ['course-sources/tutorial.md:30; PostgreSQL 18 §3.4 savepoints', 'Savepoints are excluded so the transaction target remains one whole-unit COMMIT-versus-ROLLBACK decision.'],
].map(([source_anchor, reason], index) => ({
  source_anchor,
  source_atom: `Excluded source unit ${index + 1}: ${reason}`,
  learner_action: 'No assessed action; this source unit is explicitly outside the bounded learner contract.',
  disposition: 'excluded-with-reason',
  source_role: 'direct',
  reason,
}));

const sourceMap = {
  course_id: course.id,
  candidate_version: suffix,
  scope: [
    'A teach-first beginner course on PostgreSQL table/query fundamentals, multi-table operational reports, guarded updates, and whole-unit transaction decisions.',
    'The two user-named Markdown files are short official-tutorial indexes; technical claims are grounded only in the PostgreSQL 18 tutorial pages directly selected from those indexes.',
  ],
  target_learner: 'A complete SQL beginner who can read small tables, compare numbers and dates, and type supplied commands.',
  available_modalities: ['concise tutor prose', 'PostgreSQL SQL code', 'small exact tables', 'deterministic SVG flow and join diagrams'],
  tools_required: ['optional PostgreSQL psql client connected to a supplied practice database'],
  assumed_knowledge: ['basic computer use', 'whole-number arithmetic', 'reading rows and columns', 'calendar dates in YYYY-MM-DD form'],
  promise: 'Turn an operational question into a checked PostgreSQL report and record a related two-statement return as one atomic change.',
  evidence_corpus: [
    'course-sources/tutorial.md',
    'course-sources/tutorial-sql.md',
    'PostgreSQL 18 tutorial pages directly linked by those local indexes and named in each source anchor',
  ],
  frozen_teaching_draft: teachingDraftFilename,
  source_manifest: sourceManifest,
  asset_manifest: assetManifest,
  citation_verdict_counts: { cited: entries.length, revised_then_cited: 6, conflict: 0, uncited: 0 },
  entries: [...entries, ...exclusions],
  representation_ledger: lessons.map((lesson) => ({
    node_id: lesson.id,
    knowledge_point_id: lesson.kp.id,
    relationship: lesson.representation.relationship,
    learner_action: lesson.representation.learner_action,
    ...(lesson.visual ? {
      asset_id: lesson.visual.id,
      text_alternative: lesson.visual.alt,
    } : {
      no_visual_reason: lesson.representation.no_visual_reason,
    }),
  })),
  grounding_change_log: [
    {
      change: 'Removed the frozen cpg-null-state node and rewrote current-loan cases to use a supplied status value.',
      evidence: 'The selected PostgreSQL tutorial pages display nulls in outer joins but do not teach scalar IS NULL/IS NOT NULL predicates or ordinary comparison behavior with null.',
      learner_effect: 'No uncited three-valued-logic prerequisite remains; left-join null output is introduced locally as a missing-match marker only.',
    },
    {
      change: 'Retargeted cpg-order-limit to cpg-order-rows and removed every LIMIT claim.',
      evidence: 'PostgreSQL Tutorial §2.5 supports ORDER BY and successive sort keys but does not teach LIMIT.',
      learner_effect: 'Learners produce a completely ordered result without an unsupported top-N procedure.',
    },
    {
      change: 'Narrowed table shape from general entity/event decomposition to reading and repairing a supplied typed row shape.',
      evidence: 'PostgreSQL Tutorial §2.2 defines relations, rows, named columns, types, and unordered rows but does not teach normalization.',
      learner_effect: 'The course no longer presents an invented schema-design rule as tutorial-grounded fact.',
    },
    {
      change: 'Removed the whole-row composite SELECT example.',
      evidence: 'PostgreSQL Tutorial §2.5 grounds explicit select lists, expressions, aliases, and SELECT *, not PostgreSQL whole-row composite selection behavior.',
      learner_effect: 'Projection stays focused on the requested fixed result shape.',
    },
    {
      change: 'Removed command-tag cardinality checks and narrowed transaction verification to tracing supplied rows and statement mappings before one terminal action.',
      evidence: 'PostgreSQL Tutorial §§2.8 and 3.4 teach updated-state inspection and BEGIN/COMMIT/ROLLBACK atomicity but not a command-tag verification ledger.',
      learner_effect: 'The atomic capstone remains evidence-driven without claims outside the declared tutorial corpus.',
    },
    {
      change: 'Changed typed DATE literals to prompt-supplied quoted YYYY-MM-DD values and stopped assessing literal construction.',
      evidence: 'PostgreSQL Tutorial §2.4 uses single-quoted nonnumeric inputs and an unambiguous date format but does not teach typed DATE literal syntax.',
      learner_effect: 'Problems assess mapping, predicates, and transaction composition rather than an ungrounded literal subskill.',
    },
    {
      change: 'Retargeted the report capstone to include a per-member overdue summary plus a left-preservation contrast.',
      evidence: 'Backward closure showed that GROUP BY/HAVING and left-join lessons needed authentic terminal-task use rather than existing as source-outline artifacts.',
      learner_effect: 'Every query branch now contributes to choosing or constructing an operational report contract.',
    },
  ],
  source_shape_audit: {
    finding: 'Several prerequisite steps naturally resemble the official tutorial sequence (table → insert → select → join → aggregate → update), but each is justified by the terminal report/change dependency rather than by section order.',
    departures: [
      'The course begins with result-contract reasoning, not architecture or the tutorial table of contents.',
      'Session targeting is an independent root instead of a chapter gate.',
      'WHERE, ORDER BY, aggregate input sets, grouping, and HAVING are separate mastery atoms rather than one querying chapter.',
      'Two destination capstones integrate the selected capabilities; unrelated tutorial sections are explicitly excluded.',
      'All examples use invented operational contexts rather than the tutorial weather dataset.',
    ],
    contamination_disclosure: 'Before Phase 1, earlier workspace context had exposed filenames and broad topic labels from other PostgreSQL graph artifacts; the frozen draft records this and does not claim perfect blindness.',
  },
};

fs.writeFileSync(path.join(here, graphFilename), `${JSON.stringify(course, null, 2)}\n`);
fs.writeFileSync(path.join(here, sourceMapFilename), `${JSON.stringify(sourceMap, null, 2)}\n`);

console.log(JSON.stringify({
  graph: `course-graphs/postgresql-tutorial/${graphFilename}`,
  source_map: `course-graphs/postgresql-tutorial/${sourceMapFilename}`,
  teaching_draft: `course-graphs/postgresql-tutorial/${teachingDraftFilename}`,
  nodes: course.nodes.length,
  problems: allProblems.length,
  assets: course.media_assets.length,
  edges: course.edges.length,
}, null, 2));
