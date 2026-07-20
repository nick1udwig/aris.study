'use strict';

const fs = require('fs');
const path = require('path');

const chapterFiles = [
  'chapter01',
  'chapter02',
  'chapter03',
  'chapter04',
  'chapter05',
  'chapter06',
  'chapter07',
  'chapter08',
  'chapter09',
  'chapter10',
];

const lessons = chapterFiles.flatMap((name) => require(`./lessons/${name}`));

// Keep correct-choice positions balanced without weakening any distractor. These
// overrides swap the correct text with one existing distractor, preserving all
// four authored alternatives while avoiding a position cue across the course.
const answerPositionOverrides = new Map(Object.entries({
  'llvm-kaleidoscope-codegen-state-core-localize': 'D',
  'llvm-kaleidoscope-call-codegen-core-localize': 'D',
  'llvm-kaleidoscope-codegen-rollback-core-diagnose': 'D',
  'llvm-kaleidoscope-pass-kinds-core-classify': 'D',
  'llvm-kaleidoscope-jit-expression-lifecycle-core-order': 'D',
  'llvm-kaleidoscope-jit-module-lifetime-core-diagnose': 'D',
  'llvm-kaleidoscope-cross-module-prototypes-core-resolve': 'D',
  'llvm-kaleidoscope-host-symbol-resolution-core-diagnose': 'D',
  'llvm-kaleidoscope-extension-slice-core-localize': 'D',
  'llvm-kaleidoscope-for-semantics-core-predict': 'D',
  'llvm-kaleidoscope-loop-phi-core-trace': 'D',
  'llvm-kaleidoscope-operator-library-semantics-core-predict': 'D',
  'llvm-kaleidoscope-debug-aot-mode-core-select': 'D',
  'llvm-kaleidoscope-compile-unit-metadata-core-explain': 'D',
  'llvm-kaleidoscope-module-target-config-core-diagnose': 'C',
  'llvm-kaleidoscope-debug-scope-locations-core-scope': 'C',
}));

const balanceAnswerPosition = (problem) => {
  if (problem.type !== 'multiple_choice') return problem;
  const target = answerPositionOverrides.get(problem.id);
  if (!target || target === problem.correct_answer) return problem;
  const originalChoice = problem.choices.find((choice) => choice.id === problem.correct_answer);
  const targetChoice = problem.choices.find((choice) => choice.id === target);
  if (!originalChoice || !targetChoice) {
    throw new Error(`${problem.id}: answer-position override references a missing choice`);
  }
  [originalChoice.text, targetChoice.text] = [targetChoice.text, originalChoice.text];
  problem.correct_answer = target;
  return problem;
};

const nodeIds = new Set();
for (const lesson of lessons) {
  if (nodeIds.has(lesson.id)) throw new Error(`duplicate lesson ID: ${lesson.id}`);
  nodeIds.add(lesson.id);
  if (!Array.isArray(lesson.examples) || lesson.examples.length < 2) {
    throw new Error(`${lesson.id}: at least two worked examples are required`);
  }
  if (!Array.isArray(lesson.problems) || lesson.problems.length !== 4) {
    throw new Error(`${lesson.id}: exactly four complementary problems are required`);
  }
  if (!Array.isArray(lesson.sources) || lesson.sources.length === 0) {
    throw new Error(`${lesson.id}: at least one source-map entry is required`);
  }
}

const nodes = lessons.map((lesson) => {
  const kpId = `${lesson.id}-core`;
  return {
    id: lesson.id,
    title: lesson.title,
    summary: lesson.summary,
    media: [],
    knowledge_points: [
      {
        id: kpId,
        title: lesson.knowledgePointTitle,
        exposition: lesson.exposition,
        example: lesson.examples[0],
        examples: lesson.examples,
        problems: lesson.problems.map(({ slug, ...problem }) => balanceAnswerPosition({
          id: `${kpId}-${slug}`,
          ...problem,
          media: [],
        })),
        media: [],
        example_media: [],
        key_prerequisites: lesson.prerequisites.map((item) => item.id),
      },
    ],
    tags: lesson.tags,
  };
});

const edges = [];
for (const lesson of lessons) {
  for (const dependency of lesson.prerequisites) {
    if (!nodeIds.has(dependency.id)) {
      throw new Error(`${lesson.id}: unknown prerequisite ${dependency.id}`);
    }
    edges.push({
      from: dependency.id,
      to: lesson.id,
      kind: 'prerequisite',
      weight: 1,
      metadata: { label: dependency.label },
    });
  }
}

const sourceEntries = lessons.flatMap((lesson) =>
  lesson.sources.map((entry) => ({
    ...entry,
    node_id: lesson.id,
    knowledge_point_id: `${lesson.id}-core`,
  })),
);

sourceEntries.unshift(
  {
    source_anchor: 'index.rst lines 1-9, Requirements and tutorial overview',
    source_atom: 'The tutorial assumes C++ knowledge but no prior compiler experience.',
    learner_action: 'Use C++ syntax and ownership concepts while learning compiler concepts from first principles.',
    disposition: 'assumed',
    source_role: 'direct',
  },
  {
    source_anchor: 'index.rst lines 1-9, tutorial warning',
    source_atom: 'The tutorial deliberately uses globals and simplified architecture to focus on compiler techniques rather than production software-engineering practice.',
    learner_action: 'Keep tutorial implementation choices distinct from production architecture recommendations.',
    disposition: 'excluded-with-reason',
    source_role: 'direct',
    reason: 'The course assesses the compiler mechanisms in scope; production C++ architecture and design-pattern selection require a separate software-engineering source.',
  },
  {
    source_anchor: 'index.rst lines 3-9, chapter navigation and completion claim',
    source_atom: 'The index lists the ten incremental chapters and summarizes the completed frontend, JIT, static compiler, and debug-information result.',
    learner_action: 'Navigate the declared source scope and relate each chapter to the accumulated compiler pipeline.',
    disposition: 'excluded-with-reason',
    source_role: 'synthesis',
    reason: 'This entry is navigational metadata; each advertised implementation capability has a dedicated taught entry anchored in its chapter.',
  },
);

const listingMappings = [
  ['LangImpl02.rst lines 716-731 and llvm/examples/Kaleidoscope/Chapter2/toy.cpp', 'The complete Chapter 2 listing integrates the lexer, AST classes, recursive-descent parser, precedence parser, error recovery, and top-level driver.', 'Trace an input through the integrated parsing program and localize a defect at the responsible parser contract.', 'llvm-kaleidoscope-top-level-driver'],
  ['LangImpl03.rst lines 546-565 and llvm/examples/Kaleidoscope/Chapter3/toy.cpp', 'The complete Chapter 3 listing integrates AST-directed LLVM IR generation and module dumping.', 'Trace an AST through the integrated code generator and identify the emitted function structure.', 'llvm-kaleidoscope-function-codegen'],
  ['LangImpl04.rst lines 673-693 and llvm/examples/Kaleidoscope/Chapter4/toy.cpp', 'The complete Chapter 4 listing integrates the optimization pipeline, ORC JIT module lifecycle, and host symbol lookup.', 'Diagnose an execution or symbol-lifetime failure in the integrated JIT.', 'llvm-kaleidoscope-host-symbol-resolution'],
  ['LangImpl05.rst lines 795-810 and llvm/examples/Kaleidoscope/Chapter5/toy.cpp', 'The complete Chapter 5 listing integrates conditional and loop syntax with CFG and PHI generation.', 'Trace nested control flow through the integrated front end and verify its predecessor/value relationships.', 'llvm-kaleidoscope-loop-scope-cleanup'],
  ['LangImpl06.rst lines 741-763 and llvm/examples/Kaleidoscope/Chapter6/toy.cpp', 'The complete Chapter 6 listing integrates dynamically defined unary and binary operators.', 'Trace a new operator from prototype parsing through precedence registration and call emission.', 'llvm-kaleidoscope-composed-programs'],
  ['LangImpl07.rst lines 867-882 and llvm/examples/Kaleidoscope/Chapter7/toy.cpp', 'The complete Chapter 7 listing integrates assignment, local bindings, entry-block allocas, and promotion.', 'Diagnose mutable binding behavior across parsing, code generation, scope restoration, and optimization.', 'llvm-kaleidoscope-var-in-scope'],
  ['LangImpl08.rst lines 211-214 and llvm/examples/Kaleidoscope/Chapter8/toy.cpp', 'The complete Chapter 8 listing integrates target selection and object-file emission.', 'Configure the integrated static compiler for a target and verify its output by linking a caller.', 'llvm-kaleidoscope-object-linking'],
  ['LangImpl09.rst lines 449-464 and llvm/examples/Kaleidoscope/Chapter9/toy.cpp', 'The complete Chapter 9 listing integrates source locations, DWARF metadata, variable declarations, and ahead-of-time output.', 'Trace one source expression and function parameter into their attached debug metadata.', 'llvm-kaleidoscope-variable-debug-metadata'],
];

for (const [sourceAnchor, sourceAtom, learnerAction, nodeId] of listingMappings) {
  sourceEntries.push({
    source_anchor: sourceAnchor,
    source_atom: sourceAtom,
    learner_action: learnerAction,
    disposition: 'teach',
    source_role: 'synthesis',
    node_id: nodeId,
    knowledge_point_id: `${nodeId}-core`,
  });
}

const course = {
  id: 'llvm-kaleidoscope-frontend',
  title: 'LLVM Kaleidoscope Frontend',
  description: 'Build and reason about the Kaleidoscope language frontend from lexical analysis through parsing, LLVM IR, optimization, JIT execution, control flow, mutable state, object files, and source-level debug metadata.',
  source: 'course-sources/llvm-kaleidoscope/llvm/docs/tutorial/MyFirstLanguageFrontend/index.rst and LangImpl01.rst-LangImpl10.rst at llvm-project commit 0730f680b6ac237ee1c81b2c55a741ba7065ee97; embedded Kaleidoscope Chapter2-Chapter9 listings included',
  media_assets: [],
  nodes,
  edges,
  inter_course_edges: [
    {
      from: {
        course_id: 'the-super-tiny-compiler',
        node_id: 'tiny-compiler-stage-composition',
      },
      to: {
        course_id: 'llvm-kaleidoscope-frontend',
        node_id: 'llvm-kaleidoscope-extension-slice',
      },
      kind: 'prerequisite',
      metadata: {
        label: 'Every Kaleidoscope extension-slice problem requires tracing a construct across lexer, parser, AST, and code-generation handoffs and localizing the first broken contract; the Tiny Compiler stage-composition tasks establish that end-to-end artifact-flow diagnosis in the simpler pipeline first.',
      },
      weight: 1,
    },
    {
      from: {
        course_id: 'llvm-kaleidoscope-frontend',
        node_id: 'llvm-kaleidoscope-extension-slice',
      },
      to: {
        course_id: 'the-super-tiny-compiler',
        node_id: 'tiny-compiler-stage-composition',
      },
      kind: 'encompassing',
      metadata: {
        label: 'The Kaleidoscope extension-slice tasks substantially re-exercise the Tiny Compiler stage-composition skill in a richer frontend by coordinating lexical recognition, recursive parsing, AST representation, and LLVM IR generation.',
      },
      weight: 1,
    },
    {
      from: {
        course_id: 'the-super-tiny-compiler',
        node_id: 'tiny-compiler-code-generation',
      },
      to: {
        course_id: 'llvm-kaleidoscope-frontend',
        node_id: 'llvm-kaleidoscope-codegen-state',
      },
      kind: 'association',
      metadata: {
        label: 'Contrast recursive target-text printing in the Tiny Compiler with LLVM IR construction, where a context, insertion-point builder, module, and symbol table divide creation, placement, ownership, and lookup responsibilities.',
      },
      weight: 0.8,
    },
  ],
};

const sourceMap = {
  course_id: course.id,
  source_revision: 'llvm-project 0730f680b6ac237ee1c81b2c55a741ba7065ee97',
  upstream_index: 'https://raw.githubusercontent.com/llvm/llvm-project/main/llvm/docs/tutorial/MyFirstLanguageFrontend/index.rst',
  scope: [
    'index.rst and LangImpl01.rst through LangImpl10.rst in full',
    'literal-included Chapter2 through Chapter9 Kaleidoscope C++ listings',
    'The checked-out LangImpl05-cfg.png is available in the source snapshot but is not required by any course task',
  ],
  target_learner: 'A C++ programmer with no previous compiler-construction experience who wants to build and diagnose a small LLVM-based language frontend.',
  available_modalities: [
    'text',
    'short C++ snippets',
    'short Kaleidoscope programs',
    'LLVM IR fragments',
    'token streams and control-flow traces described in text',
  ],
  tools_required: [],
  assumed_knowledge: [
    'C++ syntax including classes, virtual methods, standard containers, smart pointers, move semantics, and basic casts',
    'functions, recursion, arithmetic expressions, and boolean branching',
    'basic command-line concepts such as standard input, files, compilation, and linking',
    'ASCII character notation and double-precision arithmetic',
  ],
  entries: sourceEntries,
};

const outputDir = __dirname;
const graphPath = path.join(outputDir, 'llvm-kaleidoscope-sol-u-v0.json');
const sourceMapPath = path.join(outputDir, 'llvm-kaleidoscope-sol-u-v0.source-map.json');
fs.writeFileSync(graphPath, `${JSON.stringify(course, null, 2)}\n`);
fs.writeFileSync(sourceMapPath, `${JSON.stringify(sourceMap, null, 2)}\n`);

const problemCount = nodes.reduce(
  (total, node) => total + node.knowledge_points.reduce((sum, kp) => sum + kp.problems.length, 0),
  0,
);
process.stdout.write(`wrote ${graphPath}\n`);
process.stdout.write(`nodes=${nodes.length} knowledge_points=${nodes.length} problems=${problemCount} edges=${edges.length} source_entries=${sourceEntries.length}\n`);
