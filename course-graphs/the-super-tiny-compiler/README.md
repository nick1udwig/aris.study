# The Super Tiny Compiler course graph

`the-super-tiny-compiler-sol-u-v0.json` is the published graph built from
Jamie Kyle's [The Super Tiny Compiler](https://github.com/jamiebuilds/the-super-tiny-compiler),
stored locally at `course-sources/the-super-tiny-compiler` and pinned to commit
`d8d40130459d1537f6117a927947cd46c83182b0`.

Its companion source map records the learner contract, exact source boundaries,
source-backed and synthesized behavior, assumptions, and explicit exclusions.

## Published graph

- Course ID: `the-super-tiny-compiler`
- 18 lesson nodes and 20 minimum knowledge points
- 81 concrete problems, with at least four complementary problems per knowledge
  point
- 22 task-witnessed internal prerequisite edges; the dependent Kaleidoscope
  graph owns three cross-course connections
- Three roots: source/target call syntax, compiler stage contracts, and fixed-width
  token scanning

## Scope and learner contract

The graph covers:

- `README.md` lines 3-38: project purpose, simplified scope, and test command;
- `the-super-tiny-compiler.js` lines 78-1053: syntax, pipeline model,
  tokenizer, parser, traverser, transformer, code generator, composition, and
  exports; and
- `test.js` lines 1-84: expected intermediate artifacts and staged assertions.

It targets a JavaScript programmer with no assumed compiler-construction
knowledge. It assumes the ability to trace ES2015 control flow, recursion,
arrays, objects, callbacks, regular-expression tests, `map`/`join`, exceptions,
and CommonJS modules. All course tasks are text/code based and require no
external tool; Node.js is optional for running the upstream test.

The graph explicitly exposes implementation boundaries that are easy to miss
in the tutorial prose: strings have no escape or unterminated-input guard; a
bare name at exact end-of-input does not terminate safely because
`/[a-z]/i.test(undefined)` matches the coerced word `undefined`; an empty token
array parses to an empty Program; and transformation builds a fresh target AST
while mutating source nodes with `_context` routing references.

This graph remains unchanged and owns no inter-course edge. Following the
catalog's single-owner convention, the dependent and richer
`llvm-kaleidoscope-frontend` graph stores the connections: Tiny Compiler stage
composition precedes Kaleidoscope's advanced extension-slice lesson, the richer
lesson encompasses that simpler pipeline skill, and a soft association links
the two code-generation models.

## Validation

```sh
python3 skills/course-graph-builder/scripts/audit_course_graph.py \
  course-graphs/the-super-tiny-compiler/the-super-tiny-compiler-sol-u-v0.json \
  --min-problems 4 \
  --source-map \
    course-graphs/the-super-tiny-compiler/the-super-tiny-compiler-sol-u-v0.source-map.json \
  --strict

go run ./cmd/aristutor validate-course \
  --file \
    course-graphs/the-super-tiny-compiler/the-super-tiny-compiler-sol-u-v0.json

go run ./cmd/aristutor validate-catalog --courses course-graphs
```

The strict course audit reports zero errors and zero warnings. The application
validator reports 18 nodes, 20 knowledge points, 81 problems, and 22 internal
edges. Catalog validation resolves the cross-course endpoints and reports no
catalog-wide node collision or prerequisite cycle.
