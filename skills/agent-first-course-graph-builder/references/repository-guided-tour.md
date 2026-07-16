# Repository Guided Tour

Use this reference when a source is a software repository and the course should onboard a developer. The result should feel like a repository owner welcoming a new maintainer: first give them a durable mental map, then show how the important parts cooperate, then help them trace real behavior and make a safe first change. Do not make detailed implementation knowledge the entrance fee for understanding the system.

## Design the owner journey first

Before inventorying the repository, write a provisional owner brief from the user's goal:

- the kind of maintainer being onboarded and their assumed tools;
- the user or system outcome they should learn to protect;
- one terminal performance, normally tracing a representative behavior and planning a safe bounded change;
- the high-level capability progression: purpose, executable shape, ownership boundaries, one golden path, one central invariant, verification workflow, and first contribution;
- what implementation detail should remain deferred.

Freeze capability-level node intentions with `why_now`, representative task forms, likely maintainer errors, and prerequisite witnesses. Use placeholders such as “trace one central input to its output”; do not guess component names or architectural facts. This provisional blueprint decides what an owner needs to learn before the repository decides how those capabilities are instantiated.

## Pin and map the evidence

After freezing the owner journey:

1. Record the repository root, remote URL, and exact commit SHA. Prefer a commit over a moving branch as the source revision.
2. Read the owner-facing overview and build manifests, then inventory files with `rg --files`.
3. Locate executable entry points, central domain types, configuration, persistence boundaries, external adapters, tests, build/release paths, and generated code.
4. Run the ordinary build or tests when practical. Observe one representative execution path rather than inferring the runtime solely from filenames.
5. Build a focused repository map. Exclude vendored, generated, build-output, fixture-volume, and incidental utility files unless they are necessary to an important flow.

Search from each frozen owner capability into the repository. Do not turn the file tree into the syllabus. A file deserves lesson space only when it supports the system outcome, architecture, invariant, critical behavior, or day-one workflow already justified by learner need. Revise or remove a planned target the code cannot support; record any source-discovered addition and prove why a maintainer needs it.

## Use owner-quality grounding questions

The tour must let a new developer answer:

- What user or system outcome does this repository produce?
- What starts the program, and what is the runtime shape?
- Which components own the central decisions and state?
- How does a representative input become an output?
- Where are persistence, network, process, and trust boundaries?
- Which invariants must a change preserve?
- How are changes built, tested, debugged, and released?
- Where should a developer begin reading for a specific kind of change?
- What is a small, safe first contribution, and how would they verify it?

Use these as evidence questions after the blueprint is frozen. If the repository does not answer one, mark the gap and revise the tour rather than inventing an architectural rationale.

## Shape the tour around useful flows

Use this default capability progression as the provisional blueprint, then instantiate and revise it from pinned evidence. The first lesson path is an orientation, not a code-reading test:

1. **Owner welcome and system purpose:** the user/system outcome, why the repository exists, what is in and out of scope, and one representative input/output or maintainer outcome. Keep this opening to one or two short paragraphs, tag it `course-orientation`, and leave it non-assessable unless it genuinely teaches a separate capability.
2. **Executable shape:** the major runtime pieces, what starts them, and the shortest path to run the system. Name responsibilities before filenames.
3. **Architecture and ownership map:** a selective diagram of the important boundaries, state owners, and external systems. Give a new maintainer a place to hang later details.
4. **One end-to-end golden path:** trace one representative input to its visible output at component granularity. Only after the whole path is clear should the lesson open the key source lines.
5. **Critical data flows:** add two to five deeper traces such as request-to-response, command-to-state-change, parse-to-output, queue selection, background work, or persistence/replay.
6. **Core model and invariants:** teach the types, schemas, and state transitions that constrain changes, defining every technical term locally or through an earlier prerequisite.
7. **Change workflow:** tests, local debugging, configuration, generated artifacts, and failure signals.
8. **First contribution:** one bounded change path with the files and verification steps it would touch.

Add optional deeper nodes only when they unlock a common maintenance task. Avoid alphabetical package tours, exhaustive directory narration, and trivia about isolated helpers.

Keep the tagged motivation node as an isolated root; the queue presents it before other frontier roots. It may omit examples and problems, is excluded from placement, and must not become a prerequisite or encompassing endpoint because reading an overview is not mastery evidence. Placement problems may probe later knowledge, but each prompt must carry its own code/system context and cannot assume the learner just read the tour. Repeat the minimal non-target context locally where it becomes useful.

Do not turn the owner welcome into a glossary. Give at most a one-sentence incidental gloss for a term that is not itself a mastery target. When a developer must later recognize, distinguish, trace, or manipulate a token, tree, request, event, process, schema, state transition, or other repository concept, teach it in its own minimum lesson with worked code/artifact examples, acquisition problems, and review reserves. Introduce component and function names only when the learner has a reason to use them.

Apply a progressive-disclosure budget to early lessons: identify no more components, directories, types, and functions than the learner needs to explain the system's purpose, runtime shape, ownership boundaries, and golden path. Defer helper functions, field-by-field schemas, edge cases, and secondary flows. A technically accurate first lesson still fails if a new maintainer cannot retell the high-level architecture after reading it.

Run an entrance-complexity check on the welcome: a newcomer should be able to retell the purpose, destination, and one representative flow without first memorizing the implementation's stages or vocabulary. If the opening reads like an architecture reference, move the details downstream.

## Ground every claim in code

Build the course-to-source matrix by searching for the code, tests, configuration, and owner documentation that support each frozen capability. Anchor each technical claim to a small, relevant line range. When the repository is hosted on GitHub, prefer immutable links:

```text
https://github.com/OWNER/REPOSITORY/blob/COMMIT/path/to/file.go#L20-L38
```

Convert an SSH GitHub remote to its HTTPS repository form when needed. Use the exact commit SHA, URL-encode paths when necessary, and verify that every linked line range matches the pinned revision. If a GitHub URL is unavailable, use a repository-relative path with exact line numbers in the companion source map and learner text.

Use inline links where they help the learner move from the tour into the source. Include a short fenced code block when the literal code is necessary to understand a type, branch, state transition, or API contract. Keep only the relevant lines, preserve language syntax, and explain:

- who calls or constructs it;
- what data enters and leaves;
- what decision or invariant it owns;
- where the flow continues;
- what would break if it changed incorrectly.

Do not paste whole files, duplicate generated source, or use code blocks as a substitute for explaining the design. Do not add package-tour nodes merely because source search revealed a subsystem; require a maintainer task and a role in the terminal performance.

## Visualize the repository

Apply the visual-authoring reference aggressively. A repository tour normally needs:

- one high-level architecture or ownership diagram;
- one diagram for each multi-component critical data flow;
- a state-machine or lifecycle diagram when state changes over time;
- a schema/entity or dependency view when relationships are otherwise hard to hold in working memory.

Use exact SVG or self-contained HTML rather than generated raster art for labeled code architecture. Keep diagrams selective: show the components involved in the flow, not every package. Link diagram labels and lesson text to the corresponding source anchors when practical.

## Author developer comprehension problems

Give the learner concrete code, configuration, request/response data, a short log, a failing test, or a proposed change. Strong tasks include:

- trace a value or control decision through several anchored functions;
- predict the next state or output for a specific input;
- identify the correct extension point for a bounded feature;
- diagnose a failure from a log and relevant code excerpt;
- choose which invariant and tests a proposed patch must preserve;
- compare two plausible change locations and justify the safer boundary;
- outline a small patch and its verification steps.

Avoid filename recall, directory trivia, and questions answerable by matching words from the overview. For every assessable knowledge point after the motivation page, reserve at least two fresh cases for delayed review by setting `reserved_for_review: true`; do not reveal those cases in exposition, examples, or initial-learning problems.

## Repository-tour acceptance test

The tour is ready only when a developer unfamiliar with the repository can:

1. explain the repository's purpose and runtime shape without naming implementation details that have not yet been introduced;
2. draw the important architecture and ownership boundaries from memory;
3. trace at least one central data flow first at component level and then through the pinned source links;
4. define every technical term used in that explanation or point to the earlier lesson that defines it;
5. explain the central model and one important invariant;
6. locate the likely files for a representative change without searching randomly;
7. name the tests and local commands that would verify that change;
8. continue reading the repository independently.

Reject the tour if it is mainly a summarized README, a long file inventory, a sequence of unrelated code facts, an immediate deep dive into parser/service/storage mechanics before purpose and ownership are clear, or an architectural story unsupported by pinned source lines.
