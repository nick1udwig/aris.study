# Course Graph Quality Rubric

Use this rubric before finalizing a generated or revised graph. Judge semantic quality before counts.

## Automatic Rejection Gates

Reject the graph or affected lesson when any of these conditions holds:

- The declared scope is broader than the material actually inventoried.
- An in-scope rule, procedure, distinction, or exercise demand has no coverage-ledger disposition.
- A knowledge point permits independent success and failure on different advertised objectives, or a lesson groups knowledge points with incompatible entry prerequisites or modalities.
- A knowledge-point title, exposition claim, example, or problem targets content not taught and assessed by that knowledge point, or a node title/summary does not match its knowledge points.
- An “example” contains no concrete domain instance and worked consequence.
- A problem can be answered without doing the domain task, copies exposition, or merely replays a worked example.
- A problem, choice set, rubric, or sample answer is a lesson-title substitution template or tautological placeholder.
- A problem requires an undeclared fact, notation, operation, representation, modality, or downstream concept.
- A node invents source claims without labeling them as synthesis or inference.
- A meaning-bearing symbol, unit, date, qualifier, diacritic, quotation status, or uncertainty is lost.
- An ID is duplicated or dangling, the prerequisite graph cycles, or an encompassing edge points from an earlier prerequisite toward its dependent.

## Source Coverage and Grounding

Build and reconcile a coverage ledger for every instruction-bearing source unit:

- definitions and factual propositions;
- contrasts, categories, and exceptions;
- rule conditions and consequences;
- procedure steps and representations;
- evidentiary or interpretive moves;
- examples that reveal a new boundary;
- exercises and prompts that demand an unstated skill.

Give each unit one disposition: `teach`, `assumed`, `excluded-with-reason`, or `inferred-prerequisite`. Also label its source role `direct`, `synthesis`, or `inferred`. Map taught and inferred units to a node and knowledge point. Record a stable heading, section, page, line range, URL, or short quote fragment.

Use source exercises as capability specifications, not as text to copy. Decompose what a learner must do to solve them, teach missing operations, and author new cases with changed data, context, representation, or error.

Pass the audit only when:

- every in-scope unit has exactly one disposition;
- every node has an anchor or an explicit inferred-prerequisite rationale;
- omitted material is visible rather than silently compressed;
- the course title, description, and `source` range match actual coverage;
- a revision does not claim structural improvement when only wording or counts changed.

## Minimum-Concept and Alignment Audit

Treat a knowledge point as the minimum independently assessable proposition, procedure, contrast, representation, or interpretive move. Treat a lesson node as the smallest coherent sequence of knowledge points worth unlocking, teaching, mastering, and reviewing as one unit.

Apply these tests to split candidate knowledge points:

1. **Independent failure:** Can a learner master A and fail B?
2. **Prerequisite divergence:** Do A and B require different earlier knowledge?
3. **Error divergence:** Do mistakes on A and B imply different remediation?
4. **Task divergence:** Do A and B need materially different evidence of mastery?
5. **Condition divergence:** Can a rule condition or procedure step be isolated in a problem?

If any answer is yes, split. A conjunction, comma, slash, or “versus” in a title is a prompt to run the tests, not proof by itself.

Merge source atoms into one knowledge point only when the parts:

- instantiate the same generative rule or capability;
- share the same prerequisite set;
- are necessarily exercised together;
- have the same likely failure and remediation;
- cannot support separate mastery evidence.

Do not create a knowledge point for every sentence or surface example. Keep interchangeable cases together. Split individual facts, dates, terms, symbols, forms, or vocabulary items only when the course expects independent retrieval or production of each.

Group knowledge points into one lesson only when they scaffold one lesson-level capability, share essentially the same entry prerequisites and modality, form a short ordered progression, and benefit from one node-level mastery signal. Split the lesson when grouping would over-gate an easier point, prevent independent scheduling or review, or make mastery ambiguous. Use per-knowledge-point `key_prerequisites` to localize remediation inside a coherent lesson, not to hide unrelated topics in one node.

Create a claim-to-assessment matrix for each knowledge point. Every claim in its title and exposition must appear in at least one concrete example and authentic problem. Remove, rename, or split unassessed claims. Confirm that the lesson title and summary encompass all of its knowledge points without advertising anything else. Do not let one assessed clause conceal several untouched clauses.

## Worked-Example Quality

Count an example only if it contains:

- a concrete domain input, artifact, evidence set, passage, expression, observation, or situation;
- the reasoning, transformation, or decision that uses the target concept;
- a resolved outcome.

Use an ordinary case and the important boundaries or transfers the concept needs, normally two or three examples. Do not pad a target count.

- A boundary example must name the changed condition and show how the outcome changes.
- A transfer example must change context, representation, structure, or required decision—not merely nouns or numbers.
- A non-application must explain why the rule does not fire.
- The canonical `example` must equal `examples[0]` when both fields are present.
- Reserve assessment cases. Problems must not reuse the example's artifact and reasoning with superficial renaming.

Reject strings such as “the learner checks the relevant condition,” “this is a boundary example,” or “choose the idea in mixed review” when they provide no actual case.

## Problem Quality Score

Score every problem from 0 to 3.

### 3 — Strong application

- Requires doing the target domain capability on a genuinely fresh case.
- Makes the learner calculate, classify, interpret, translate, order, infer, diagnose, repair, predict, compare, construct, or justify.
- Has a clear expected answer or concept-specific rubric.
- Exposes a named misconception, boundary, or transfer failure.
- Uses plausible distractors when multiple choice.

### 2 — Acceptable application

- Requires a small but real inference, classification, calculation, construction, or comparison.
- Changes the task enough that copying or replaying an example fails.
- Has a useful rubric or plausible distractors.

### 1 — Weak recognition or recall

- Mostly asks for a definition, list, slogan, or restatement.
- Uses the worked example with only cosmetic changes.
- Makes the correct choice obvious through vocabulary, length, or tone.
- Would reveal little about whether knowledge is usable.

### 0 — Invalid

- The answer is copied or lightly paraphrased from exposition or a worked example.
- The prompt asks which generic response “uses the concept,” when to “choose the idea,” or how to construct an unspecified “fresh example.”
- The task contains no domain case or can be answered from generic test-taking knowledge.
- It depends on hidden or forward prerequisites.
- It is ambiguous, has multiple unacknowledged answers, or lacks a usable rubric.
- Its distractors are jokes, caricatures, or stylistically mismatched.
- Its rubric or sample answer only restates the prompt's conditions.

Require at least two complementary problems scored 2 or 3 when the material supports assessment: normally one discrimination or diagnosis task and one construction, prediction, or transfer task. Add more only for a distinct boundary, representation, or error model. A single strong problem is a thin draft; several templated problems are still invalid.

## Copyability and Replay Tests

For each problem:

1. Find the shortest sentence in the exposition that resembles the answer.
2. Find the closest worked example and attempt to replay its steps without understanding the new case.
3. If copying, light paraphrase, keyword matching, or replay earns full credit, score the problem 0 or 1 and rewrite it.
4. Repair it with new evidence, constraints, a changed condition, an error trace, a confusable neighbor, or a representation change.

Do not ask learners to describe active learning instead of performing it. A meta-question is valid only when learning behavior is itself the domain content, and it must still provide a concrete scenario or evidence trace.

## Domain-Appropriate Active Learning

Require the learner to manipulate evidence natural to the domain:

- **Mathematics:** calculate, model, prove, choose a representation, analyze an error, construct an example or counterexample, or interpret an equation/graph/table/diagram.
- **Science:** predict from a model, control variables, interpret measurements, evaluate a claim-evidence link, design or diagnose an experiment, or distinguish observation from inference.
- **History:** establish chronology, use a map/timeline/record, corroborate or contextualize sources, weigh causal explanations, or argue from supplied evidence.
- **Literature:** annotate a passage, infer from diction/form/structure, compare readings, select textual evidence, revise an interpretation under counterevidence, or imitate a constrained technique.
- **Language:** parse, inflect, translate, produce, repair, or disambiguate a sentence/dialogue using supplied incidental vocabulary.
- **Programming or systems:** trace code/state, diagnose a failure, choose an API or data-model action, repair a snippet, or predict behavior from a request/response or log.

Artifacts must be short and self-contained. The correct answer must require inspecting them; decoration does not count.

## Strong Problem Forms

Prefer concrete versions of these forms:

- Apply the concept to a new case.
- Choose and justify the next procedure step.
- Diagnose a plausible learner or practitioner error.
- Construct an instance satisfying explicit constraints.
- Produce a counterexample to a bounded claim.
- Predict the consequence of one changed condition.
- Compare confusable cases using decisive evidence.
- Translate between representations.
- Interpret a small artifact.
- Solve a synthesis task that necessarily exercises mastered prerequisites.

“Construct a fresh example” is not concrete until the prompt supplies constraints that make success and failure judgeable.

## Multiple-Choice Audit

Require:

- one best answer with a valid answer ID;
- unique choice IDs and texts;
- distractors tied to named misconceptions, overgeneralizations, missing conditions, or tempting incomplete strategies;
- choices similar in seriousness, specificity, length, and style;
- case details, not target vocabulary, to determine the answer.

Compare the whole graph for duplicated choice sets, prompts that differ only by node title, and a dominant correct-choice position. Rewrite templates and vary positions. If useful distractors are hard to write, use a written, ordering, construction, or short-answer task instead of caricatures.

## Written-Answer Audit

Require every written problem to have:

- a concrete prompt that uses the target concept;
- a rubric naming required evidence, reasoning, and acceptable variation;
- a worked sample answer when calibration matters.

Reject “a satisfactory answer applies the concept correctly” and samples such as “one case should satisfy the condition.” The rubric and sample must be specific enough to distinguish a correct response from a plausible misconception.

## Rule-Consequence Audit

For each explicit or inferable rule, record:

- `condition`: when it applies;
- `consequence`: what follows;
- `boundary`: a nearby non-application or confusable rule;
- `representation`: how the learner recognizes the condition;
- `assessment`: which fresh problem tests use of the rule.

Score rule treatment:

- **3:** Concrete examples and problems test varied consequences, changed conditions, and boundaries.
- **2:** A concrete example and fresh problem apply the rule once.
- **1:** The lesson states the rule but practice repeats its canonical wording or example.
- **0:** Practice copies the rule, ignores a condition, or has no concrete case.

Rewrite any central rule scoring 0 or 1.

## Hidden-Prerequisite and Problem-Closure Audit

Inventory these for every example and problem:

- vocabulary and factual background;
- notation, symbols, diacritics, units, and conventions;
- operations and procedure steps;
- representations and reasoning patterns;
- tool or modality requirements;
- source-reading strategies.

Classify each requirement:

- `local`: taught before use in this node;
- `supplied`: included incidentally in the prompt;
- `covered`: mastered through a prerequisite path;
- `assumed`: named in the learner contract;
- `missing`: absent and must be taught, supplied, or removed;
- `forward`: taught only downstream and therefore invalid here.

Allow no `missing` or `forward` items. Gloss non-target vocabulary and provide non-target facts. Do not solve a skill prerequisite with a parenthetical definition when the learner must actively use it.

## Edge Audit

For each prerequisite `A -> B`, record a dependency witness:

- a minimal target task for B;
- the exact step in that task requiring A;
- why local teaching or supplied information is insufficient.

If B can be learned and assessed without A, use an association or no edge. Do not gate content on motivation, historical rationale, source order, topical similarity, or an optional enrichment example.

Then verify:

- prerequisite edges form a DAG;
- roots match declared assumed background and available modalities;
- every non-root unlocks when its prerequisites are mastered;
- transitive direct edges are removed unless needed for targeted remediation;
- `key_prerequisites` exist, precede the node, and lie on a prerequisite path;
- split siblings are rewired after splitting rather than inheriting coarse edges.

Use association for helpful contrast without gating.

Create encompassing edges only after problems exist. For `B -> A`, identify the B problems that necessarily perform A, estimate weight from actual task coverage, and confirm A is earlier than B. Mentioning A in exposition is not review. Reject an encompassing edge that points in the same direction as a prerequisite path or grants full-skill credit for a narrow subcase.

## Structural and Revision Audit

Run the bundled linter and the application validator. Resolve or explicitly audit:

- invalid or duplicate IDs;
- missing node, edge, or `key_prerequisites` references;
- prerequisite cycles and self edges;
- reversed encompassing edges;
- `example`/`examples[0]` mismatch;
- invalid problem types, choices, answer IDs, rubrics, or duplicate problem IDs;
- generic examples/problems and cross-node templates;
- suspicious correct-answer concentration;
- redundant hard prerequisites and missing edge labels.

When comparing versions, report changes in scope, node/KP inventory, edge set, examples, and authentic problems separately. More fields or higher counts do not prove better granularity, coverage, ordering, or active learning.

## Final Acceptance Checklist

Accept the graph only when all answers are yes:

- Does the scope statement tell the truth?
- Is every in-scope source atom accounted for?
- Is each knowledge point a minimum diagnostic atom and each node a coherent scheduled lesson?
- Does each advertised claim receive authentic assessment?
- Are all examples concrete and all problems domain-active?
- Are assessment artifacts fresh relative to examples?
- Are hidden and forward prerequisites eliminated?
- Is every hard edge backed by a task-level dependency witness?
- Are encompassing edges derived from actual problem work and directed later-to-earlier?
- Does structural validation pass without placeholders or dangling references?
