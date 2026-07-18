# LLVM Kaleidoscope Frontend Course Graph

This directory contains the source-grounded Aristutor course built from LLVM's
*My First Language Frontend with LLVM* tutorial. The upstream source begins at
[`index.rst`](https://raw.githubusercontent.com/llvm/llvm-project/main/llvm/docs/tutorial/MyFirstLanguageFrontend/index.rst),
and the local snapshot is pinned to llvm-project commit
`0730f680b6ac237ee1c81b2c55a741ba7065ee97` under
`course-sources/llvm-kaleidoscope/`.

## Published files

- `llvm-kaleidoscope-sol-u-v0.json` is the course graph.
- `llvm-kaleidoscope-sol-u-v0.source-map.json` is the learner contract and
  coverage ledger.
- `build-course-graph.js` and `lessons/` are the reproducible authoring source
  for both JSON files.

## Course inventory

- Course ID: `llvm-kaleidoscope-frontend`
- 75 lesson nodes and 75 minimum knowledge points
- 300 problems: four complementary application problems per knowledge point
- 75 multiple-choice and 225 written problems
- Correct-choice positions: A 19, B 19, C 19, D 18
- 112 source-to-dependent prerequisite edges
- One root: `llvm-kaleidoscope-value-model`
- Three inter-course edges connecting the simpler Super Tiny Compiler course
  to Kaleidoscope: one prerequisite, one encompassing edge, and one association

The graph covers the complete `index.rst` scope and `LangImpl01.rst` through
`LangImpl10.rst`, including the Chapter 2 through Chapter 9 C++ files brought
into the rendered text by `literalinclude`. The source ledger contains 84
taught entries, one explicit assumed-knowledge entry, and two excluded entries
for navigational metadata and the tutorial's deliberate production-software
architecture caveat. Those exclusions do not remove any advertised compiler
capability.

## Learner contract

The target learner is a C++ programmer with no prior compiler-construction
experience. The course assumes C++ classes, standard containers, smart
pointers, move semantics, functions, recursion, basic shell compilation and
linking concepts, ASCII notation, and double arithmetic. Problems use text,
short C++ and Kaleidoscope snippets, LLVM IR fragments, token streams, and CFG
traces. They do not require an installed compiler or JIT.

No extra domain curriculum was introduced as an inferred prerequisite. The
prerequisite graph orders source-backed skills from task-level dependencies.
The source CFG image remains in the pinned checkout but is not needed to solve
any graph problem, so the course declares no media asset.

The cross-course prerequisite is deliberately narrow rather than a blanket
gate on Kaleidoscope. `tiny-compiler-stage-composition` must be completed before
`llvm-kaleidoscope-extension-slice`, because every extension-slice problem asks
the learner to trace or diagnose a feature across stage contracts. Earlier
Kaleidoscope lessons remain available, while this advanced vertical-slice node
now follows the simpler compiler's end-to-end pipeline work. The reciprocal
encompassing edge records that the richer task re-exercises that skill, and a
soft association contrasts string code generation with stateful LLVM IR
construction.

## Validation

Run the strict pedagogical audit and application validators with:

```sh
node course-graphs/llvm-kaleidoscope/build-course-graph.js

python3 skills/course-graph-builder/scripts/audit_course_graph.py \
  course-graphs/llvm-kaleidoscope/llvm-kaleidoscope-sol-u-v0.json \
  --min-problems 4 \
  --source-map \
    course-graphs/llvm-kaleidoscope/llvm-kaleidoscope-sol-u-v0.source-map.json \
  --strict --max-diagnostics 0

go run ./cmd/aristutor validate-course \
  --file course-graphs/llvm-kaleidoscope/llvm-kaleidoscope-sol-u-v0.json

go run ./cmd/aristutor validate-catalog --courses course-graphs
```

The strict audit reports zero errors and zero warnings. Application validation
loads all nodes, problems, and edges, and catalog validation reports no node-ID
collision or cross-course prerequisite cycle. No lesson is marked thin and no
uncertain inter-course edge remains. The new prerequisite can relock only
`llvm-kaleidoscope-extension-slice` and its descendants until
`tiny-compiler-stage-composition` is mastered; it does not change the
Kaleidoscope root frontier. Building the tutorial code itself still
requires LLVM APIs and documentation matching the chosen LLVM release, as the
upstream tutorial cautions.
