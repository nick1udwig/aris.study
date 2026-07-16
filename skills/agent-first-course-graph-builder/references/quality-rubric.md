# Course Graph Quality Rubric

Use this rubric before finalizing a generated or revised graph. Judge semantic quality before counts.

## Automatic Rejection Gates

Reject the graph or affected lesson when any of these conditions holds:

- The teaching blueprint was derived from source headings, order, or atom inventory before the learner destination and course spine were frozen.
- A final node or knowledge point has no verified citation in the user-provided evidence corpus.
- A cited passage is merely topically adjacent, supports only part of the taught claim, or fails to preserve a material condition, qualifier, uncertainty, unit, exception, or scope boundary.
- Citation search introduced a lesson that has no learner-need rationale, authentic target task, or role in the promised destination.
- Grounding rewrites left the course sounding like a chapter summary or annotated bibliography instead of direct teaching.
- Learner-facing text addresses a course author, reviewer, evaluator, grader, or validator instead of helping the learner understand or act; exposes machinery such as “this course requires,” “a reviewer can audit,” or “this lesson stays intentionally narrow”; or ends with an author-facing scope note instead of a useful learner cue. A role name is allowed only when that role is genuinely part of the domain task.
- The course has no brief opening motivation node tagged `course-orientation`, a motivation node is blocked behind another lesson or used as a prerequisite/encompassing skill, or the opening substitutes an implementation inventory or terminology dump for a useful high-level foundation.
- A root or prerequisite lesson bundles independently learnable definitions or representations without giving each its own aligned examples, acquisition evidence, and reserved-review evidence. A zero-problem motivation node is exempt only because it teaches no mastery target.
- A knowledge point permits independent success and failure on different advertised objectives, or a lesson groups knowledge points with incompatible entry prerequisites or modalities.
- A knowledge-point title, exposition claim, example, or problem targets content not taught and assessed by that knowledge point, or a node title/summary does not match its knowledge points.
- An “example” contains no concrete domain instance and worked consequence.
- A worked example merely reiterates a concrete case already solved in exposition, including reuse of the same input, artifact, transformation, and outcome with only a story wrapper or explanatory paraphrase.
- A problem can be answered without doing the domain task, copies exposition, or merely replays a worked example.
- A problem, choice set, rubric, or sample answer is a lesson-title substitution template or tautological placeholder.
- A prompt depends on the rubric or sample answer to reveal what quantity, claim, representation, or repair the learner is supposed to produce.
- A problem is not independently understandable when the course/node/knowledge-point title, exposition, examples, neighboring pages, rubric, and prior conversation are hidden.
- A careful learner can defend materially different interpretations of a prompt, but the wording does not disambiguate them and the rubric does not accept them.
- A problem requires an undeclared fact, notation, operation, representation, modality, or downstream concept.
- A learner-facing technical term, abbreviation, symbol, representation, or repository-specific name is used before it is defined locally, supplied for the task, explicitly assumed, or taught on a prerequisite path.
- A node makes an externally checkable claim that its cited material does not support, or labels a multi-source synthesis as direct support.
- A meaning-bearing symbol, unit, date, qualifier, diacritic, quotation status, or uncertainty is lost.
- An attached artifact is decorative, inaccessible, factually inconsistent with its prompt, visibly reveals the answer, or is required but lacks a usable static/text alternative.
- A concept has a meaningful spatial, quantitative, temporal, architectural, causal, or transformational representation, but the course supplies neither a useful visual nor a documented reason that structured text is clearer.
- Learner-facing prose hides a meaningful sequence, comparison, mapping, hierarchy, literal artifact, or mathematical relationship in a dense paragraph when a smaller list, table, code block, equation, or visual would make it materially easier to understand and retrieve.
- An assessable knowledge point omits explicit acquisition/review flags, has an empty partition, or discloses a reserved case during exposition, examples, placement, or initial practice. An entirely zero-problem motivation node is exempt.
- An ID is duplicated or dangling, the prerequisite graph cycles, or an encompassing edge points from an earlier prerequisite toward its dependent.
- An inter-course endpoint is dangling, an inter-course edge is declared more than once, a node ID collides elsewhere in the catalog, or prerequisite edges form a cycle only visible after courses are assembled.

## Agent-First Design and Grounding Audit

Audit the order of creation before judging the final artifact. Require a frozen teaching brief and blueprint that existed before instructional source mining. The record must show:

- a target learner, motivation, modalities, tools, and explicit assumed knowledge;
- a one-sentence promise and authentic terminal performance;
- a representative destination case and motivating throughline;
- assessable candidate nodes with `why_now`, one observable target, a representative task, likely errors, prerequisite witnesses, and what each node unlocks, plus a separate motivation-node purpose and destination;
- planned ordinary, boundary, and transfer cases plus representation intentions.

Reject candidates selected only because the source mentioned them. Keep an assessable target only when it serves the destination, is independently diagnosable, and can support six nonredundant application cases without padding. Judge the motivation node by orientation value rather than assessability. Treat incidental facts or vocabulary as supplied context unless independent retrieval or use is genuinely part of the learner destination.

After freezing, build a course-to-source evidence matrix. For every knowledge point and every material factual, causal, historical, quantitative, technical, or source-specific teaching claim, record:

- the instructional claim and its conditions;
- one or more exact anchors in the user-provided materials;
- what those anchors actually support;
- `direct` or documented `synthesis` support;
- a verdict of `supported`, `supported-after-revision`, `conflict`, or `unsupported`.

Pass a citation only when the cited material entails the taught claim at its stated strength and scope. Reject keyword overlap, topical proximity, whole-chapter citations when narrower anchors exist, citations that support an example but not its generalized rule, and citations that support only one part of a compound target.

Require every final node and knowledge point to have at least one verified source-map entry from the provided corpus. A taught inferred prerequisite is not exempt. If a target is unsupported, find a valid corpus anchor, narrow or replace it, merge it without breaking atomicity, remove it and repair dependencies, or request more material. Never silently add an outside source to the corpus.

Author fresh examples and problems. They need not reproduce source cases, but any real-world fact, datum, quotation, code behavior, or historical detail they rely on must be grounded; otherwise frame the case explicitly as hypothetical. Preserve meaning-bearing qualifications, uncertainty, units, and boundaries.

Then run the pedagogy-preservation audit:

1. Hide citations. The course must still have a natural learner journey and direct teacher voice.
2. Compare node titles and sequence with source headings. Explain every close match through learner need and prerequisite logic.
3. Search learner-facing text for repetitive attributional framing such as “the source says” or “the author argues.” Keep it only when interpreting that source is the target.
4. Verify that grounding-driven changes did not break motivation, the throughline, alignment, prerequisite witnesses, or progressive disclosure.
5. Verify that no lesson was added merely because citation search exposed an interesting passage.

When the user explicitly requests source-complete coverage, run a separate reconciliation only after the grounded learner-first spine is stable. Give each remaining source unit a disposition and integrate it only as support for an existing capability, a real prerequisite or boundary, or a new independently useful target. `excluded-with-reason` is valid; comprehensive means no silent omission, not one node per source atom.

## Minimum-Concept and Alignment Audit

Treat a knowledge point as the minimum independently assessable proposition, procedure, contrast, representation, or interpretive move. Treat a lesson node as the smallest coherent sequence of knowledge points worth unlocking, teaching, mastering, and reviewing as one unit.

Apply these tests to split candidate knowledge points:

1. **Independent failure:** Can a learner master A and fail B?
2. **Prerequisite divergence:** Do A and B require different earlier knowledge?
3. **Error divergence:** Do mistakes on A and B imply different remediation?
4. **Task divergence:** Do A and B need materially different evidence of mastery?
5. **Condition divergence:** Can a rule condition or procedure step be isolated in a problem?

If any answer is yes, split. A conjunction, comma, slash, or “versus” in a title is a prompt to run the tests, not proof by itself.

Merge planned facets or supporting source units into one knowledge point only when the parts:

- instantiate the same generative rule or capability;
- share the same prerequisite set;
- are necessarily exercised together;
- have the same likely failure and remediation;
- cannot support separate mastery evidence.

Do not create a knowledge point for every sentence or surface example. Keep interchangeable cases together. Split individual facts, dates, terms, symbols, forms, or vocabulary items only when the course expects independent retrieval or production of each.

Group knowledge points into one lesson only when they scaffold one lesson-level capability, share essentially the same entry prerequisites and modality, form a short ordered progression, and benefit from one node-level mastery signal. Split the lesson when grouping would over-gate an easier point, prevent independent scheduling or review, or make mastery ambiguous. Use per-knowledge-point `key_prerequisites` to localize remediation inside a coherent lesson, not to hide unrelated topics in one node.

Create a claim-to-assessment matrix for each assessable knowledge point. Every assessable claim in its title and exposition must appear in at least one concrete example and authentic problem. Remove, rename, or split unassessed claims. Audit the motivation point separately for grounded, concise orientation value without implying mastery. Confirm that the lesson title and summary encompass all of its knowledge points without advertising anything else. Do not let one assessed clause conceal several untouched clauses.

## Course Opening and Progressive Disclosure

Require at least one motivation node tagged `course-orientation`, normally one. Keep all tagged nodes contiguous at the start of the node array and give them no prerequisite or encompassing edges in either direction. The queue recognizes the tag and presents unmastered motivation nodes in array order before other frontier roots, so do not create a false learning dependency merely to impose chapter order.

Each motivation node should contain one lightweight knowledge point and no more than one or two short paragraphs. Together, the opening should fit on roughly one short learner screen and answer four questions in plain language:

1. Why is this course worth the learner's time?
2. What concrete capability or destination will the learner reach?
3. What representative case makes that destination visible now?
4. What small number of high-level moves will the course unpack later?

Prefer one motivating before/after case, phenomenon, question, or artifact. Name only the concepts needed to understand why the destination matters. Explicitly defer mechanism-level detail that the learner does not need yet.

Reject an opening that is a syllabus, file inventory, chapter summary, compressed glossary, exhaustive architecture diagram, or stage-by-stage implementation lecture. Technical correctness does not excuse excessive entrance complexity. As a warning heuristic, rework an orientation that exceeds about 225 words, introduces more than three emphasized technical terms, or displays more than eight distinct code identifiers before the first example.

A pure motivation node may omit `example`, `examples`, and `problems`. Do not manufacture a token worked example or quiz memory for the roadmap, lesson names, usefulness claims, or course marketing. Reading completes the page, but it supplies no placement, review, or mastery evidence. If the opening also teaches a genuine domain capability, split that capability into the first ordinary lesson and give it concrete examples plus complete acquisition/review partitions.

Apply a separate glossary-bundle test to every assessable root and prerequisite lesson. Underline each defined term, symbol, representation, and procedure. For each pair, ask whether a learner could use one correctly while failing the other, whether later failures would remediate them separately, and whether their problems need different evidence. Split on any yes. A prerequisite is complete only when every mastery target has its own exposition, ordinary and boundary examples, at least four fresh acquisition problems, and at least two undisclosed review problems. A definition embedded in a paragraph does not establish usable prerequisite knowledge. Motivation nodes must avoid teaching bundled definitions in the first place.

## Worked-Example Quality

Except for a non-assessable motivation node that legitimately omits examples, count an example only if it contains:

- a concrete domain input, artifact, evidence set, passage, expression, observation, or situation;
- the reasoning, transformation, or decision that uses the target concept;
- a resolved outcome.

Use an ordinary case and the important boundaries or transfers the concept needs, normally two or three examples. Do not pad a target count.

Require exposition-to-example novelty. Exposition may define the rule, model, syntax, procedure, or an unsolved schematic, but each worked example must add new concrete evidence or inputs and perform reasoning not already completed in exposition. If exposition contains a fully worked case, either move it into the example field and generalize the exposition or use a materially different example. Repeating the same code, numbers, table, passage, trace, result, and explanation with a narrative preface is an automatic rejection.

Apply the subtraction test: hide the example and inspect the exposition alone. If the exact example input and resolved reasoning are already present, the example contributes no instructional work. A valid novelty delta changes at least the evidence or inputs and requires an application, decision, trace, transformation, boundary, or representation that the exposition did not already resolve.

- A boundary example must name the changed condition and show how the outcome changes.
- A transfer example must change context, representation, structure, or required decision—not merely nouns or numbers.
- A non-application must explain why the rule does not fire.
- The canonical `example` must equal `examples[0]` when both fields are present.
- Reserve assessment cases. Problems must not reuse the example's artifact and reasoning with superficial renaming.

Reject strings such as “the learner checks the relevant condition,” “this is a boundary example,” or “choose the idea in mixed review” when they provide no actual case.

## Visual and Structured-Content Audit

Reconcile the representation ledger for every taught atom. Require an image, diagram, plot, animation, or interaction whenever it materially clarifies a spatial, quantitative, temporal, structural, causal, architectural, or transformational relationship. Accept a no-visual decision only when the ledger explains why prose, a list, a table, code, or KaTeX is clearer, less redundant, or more accessible.

Begin with the learner's intended understanding and action. Every paragraph or structured block must motivate, explain a relationship, distinguish cases, guide an action, connect knowledge, or provide a useful retrieval cue. Reject filler, repeated summaries, decorative formatting, and premature detail. Prefer the representation that makes the relationship easiest to inspect and remember with the least unnecessary cognitive work; do not convert concise narrative prose into fragments when prose is clearer.

Audit representation choice:

- sequences use numbered steps and, when several states or branches matter, a flow or state diagram;
- exact repeated mappings use a table;
- hierarchies and ownership use a selective tree or architecture diagram;
- multi-component data movement uses a data-flow or sequence diagram;
- changing quantities use labeled plots and, when manipulation teaches the relationship, a self-contained interactive plot with static fallback;
- literal code, commands, logs, and payloads use language-tagged fenced blocks;
- mathematical relations use KaTeX, aligned steps, a plot, or geometry as appropriate;
- prose remains available for narrative explanation and causal interpretation.

Reject a comma-separated process chain, dense mapping paragraph, or code description when a short list, table, code block, or diagram makes the same relationship materially easier to inspect. Reject decorative visuals and screenshots of code. For every instructional artifact, require an explicit learner action and at least one example or problem that uses it as evidence. Verify labels, values, units, axes, arrows, source identifiers, accessibility text, static fallback, desktop rendering, and narrow-layout rendering.

Treat artifact layout as part of correctness. Reject text that crosses a node boundary, connector, arrowhead, other label, or callout; reject clipped text and connectors that run through unrelated nodes. For generated SVG/HTML, require shape-boundary routing, reserved label lanes or label backgrounds, bounds checks, and a deterministic collision check when the generator controls the geometry. Still inspect a rendered desktop and narrow-layout result because approximate text metrics are not proof of legibility.

## Learner Voice and Retrieval Audit

Cold-read every learner-visible title, summary, exposition block, example, prompt, choice, and sample answer as the intended learner. Direct explanatory prose does not need to repeat “you,” but it must serve the learner rather than narrate course production. Reject or rewrite text that:

- explains what “this course” requires, what “this lesson” covers or deliberately omits, or what an author intended;
- justifies a representation because a reviewer, grader, rubric, auditor, validator, source map, graph, node, knowledge point, or problem bank needs it;
- talks about “the learner” from an observer's viewpoint when the same idea can be taught directly;
- closes with housekeeping, scope, or assessment policy after the useful idea has already ended; or
- adds no understanding, action, discrimination, connection, feedback check, or retrieval cue.

Translate legitimate internal constraints into learner payoff. Name the action or observation, connect it to the reason it matters, and compress it into a cue that can be reconstructed after a delay. For example:

- **Author-facing:** “This course requires an explicit column list so a reviewer can audit the mapping. The lesson stays intentionally narrow.”
- **Learner-facing:** “Name the columns explicitly, then check each name-value pair from left to right. This catches missing or out-of-order values before the row is inserted.”

Run a deletion test on every sentence: if removing it loses no mental model, decision rule, worked reasoning, useful boundary, action, feedback check, or memory cue, delete it. Then run a delayed-retrieval test: name the smallest cue the learner should remember and confirm the wording and representation make that cue easier—not harder—to reconstruct.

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

Require every authored problem to set `reserved_for_review` explicitly and every assessable knowledge point to contain both partitions. The zero-problem motivation point is exempt. For newly generated or materially rebuilt content, require a bank of at least six complementary problems scored 2 or 3 when the material supports assessment. Keep at least four available during initial learning—normally discrimination or diagnosis, construction or production, transfer or representation change, and a boundary or misconception—and set `reserved_for_review: true` on at least two additional fresh delayed-retrieval cases. Every item must contribute distinct evidence. Fewer than six is a thin bank that must be disclosed; several templated problems are still invalid regardless of count. Run the linter with `--min-problems 6 --min-review-problems 2`.

Compare the two partitions. Initial problems must establish the capability without leaking the reserved cases. Reserved problems must test the same knowledge point through new evidence, context, representation, boundary, or error model—not merely change numbers or nouns. Confirm reserved cases never appear in worked examples, lesson prose, or unreserved prompts.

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

## Prompt Clarity and Ambiguity Audit

Audit the prompt as if placement or review displayed it alone. Hide the course, node, and knowledge-point titles, exposition, examples, previous/next pages, prior conversation, rubric, and sample answer. Then:

1. Cold-solve it using only the prompt and its attached artifacts. Then verify that the required capability belongs to the containing lesson and declared prerequisite set; do not borrow wording or intent from pages the learner cannot see.
2. State exactly what action and output the prompt requests: quantity, variable, unit, claim, choice, expression, construction, trace, diagnosis, or repair. A lesson title such as “Solve an equation” does not repair a prompt that never says “solve for $n$.”
3. Trace every symbol, pronoun, variable, unit, and phrase such as “the statement,” “this value,” or “for six” to one explicit referent.
4. For code and systems questions, confirm the prompt supplies the minimal relevant program, grammar, API contract, state, and observation point. Do not rely on phrases such as “the branch,” “the final increment,” or “the next failure” unless their referents and execution context appear in the prompt or attached artifact.
5. Enumerate materially different answers a careful learner could defend. Include alternate parses, scopes, units, variable choices, representations, and reasonable meanings of a requested “repair.”
6. Compare those answers with the rubric only after the cold read.

Reject or rewrite the problem when the rubric contains an intended goal absent from the prompt. A diagnosis-and-repair task must say what the repaired text is intended to communicate without stating the repair itself. For example, distinguish recording an item count from expressing a per-item price or a total cost.

If multiple formulations are harmless variations of the same target behavior, keep the prompt and make the rubric accept them explicitly. Accept equivalent variable names, algebraically equivalent expressions, valid methods, concise wording, and any alternate interpretation genuinely supported by the prompt. Do not make the sample answer the sole accepted path.

Apply a final learner-fairness test: if an answer would be correct after adding a plausible unstated intention to the prompt, the prompt is defective; if an answer is correct under the words already present, the evaluator must accept it. Wrong answers should still receive a productive redirect, never retroactive prompt intent.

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

Maintain a terminology ledger for technical courses. For each first learner-visible use, record the term and one of: the local sentence/example that defines it, the prerequisite knowledge point that teaches it, the explicit learner-contract assumption, or the prompt-local information supplied without assessment. A name appearing in a heading, code sample, source link, diagram label, or repository README is still undefined unless the learner is told what it means in this course. Read root nodes especially harshly: they have no course-local prerequisite from which undefined vocabulary can be inherited.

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

Run the same audit across course boundaries. Use qualified course/node endpoints, inspect both endpoint lessons and their problems, and declare the edge once in the prescribed owner course. A cross-course prerequisite is a hard gate and participates in the catalog-wide DAG; an encompassing edge must still be witnessed by actual richer-course problems. Leave courses in separate components when no defensible learning dependency or association exists.

## Structural and Revision Audit

Run the bundled linter and the application validator. Resolve or explicitly audit:

- invalid or duplicate IDs;
- missing node, edge, or `key_prerequisites` references;
- missing inter-course endpoints, duplicate inter-course declarations, or catalog-wide node-ID collisions;
- prerequisite cycles and self edges;
- reversed encompassing edges;
- `example`/`examples[0]` mismatch;
- invalid problem types, choices, answer IDs, rubrics, or duplicate problem IDs;
- invalid `reserved_for_review` values, insufficient acquisition banks, or missing delayed-review reserves;
- generic examples/problems and cross-node templates;
- suspicious correct-answer concentration;
- redundant hard prerequisites and missing edge labels.

When comparing versions, report changes in scope, node/KP inventory, edge set, examples, and authentic problems separately. More fields or higher counts do not prove better granularity, coverage, ordering, or active learning.

## Final Acceptance Checklist

Accept the graph only when all answers are yes:

- Does the scope statement tell the truth?
- Was the learner promise and teaching spine frozen before instructional source mining?
- Does every final node and knowledge point have a verified citation in the provided evidence corpus?
- Does every citation entail the taught claim without laundering missing conditions, qualifiers, or unsupported generalization?
- With citations hidden, does the course still read as a motivated teacher-led journey rather than a source outline?
- Does at least one brief tagged motivation node explain why the subject matters, its useful destination, domain connections, and practical value in no more than one or two paragraphs, while appearing first without any fake skill edge?
- If source-complete coverage was explicitly requested, was the remaining source reconciled only after the grounded teaching spine was stable, with no silent omissions?
- Is each assessable knowledge point a minimum diagnostic atom and each ordinary node a coherent scheduled lesson, while the motivation point stays explicitly non-assessable?
- Has every assessable root and prerequisite lesson passed the glossary-bundle test, with complete examples and acquisition/review evidence for every independent target, while motivation nodes avoid teaching such targets?
- Does each advertised claim receive authentic assessment?
- Are all authored examples concrete and all authored problems domain-active, with omissions confined to non-assessable motivation nodes?
- Does every example add a concrete case and reasoning that its exposition has not already resolved?
- Are assessment artifacts fresh relative to examples?
- Does every meaningful visual opportunity have a verified artifact or an explicit structured-text rationale, and does every artifact support a learner action?
- Does every page use prose, lists, steps, tables, code, mathematics, and visuals according to the meaning they carry, so the organization improves understanding, study efficiency, and later retrieval rather than merely decorating the text?
- Does every learner-visible sentence teach the learner directly, avoid course-authoring and reviewer-facing machinery, and contribute a useful model, action, distinction, check, connection, or retrieval cue?
- Are at least four fresh cases available for initial learning and at least two undisclosed cases reserved for delayed review in new or rebuilt content?
- Can each problem be solved and graded fairly from its wording without consulting hidden rubric intent, with alternate defensible readings removed or accepted?
- Does each problem still say exactly what to do when displayed alone in placement or review, with every local referent and required code/system rule present?
- Is every technical first use defined, supplied, explicitly assumed, or taught on a prerequisite path?
- Are hidden and forward prerequisites eliminated?
- Is every hard edge backed by a task-level dependency witness?
- Are encompassing edges derived from actual problem work and directed later-to-earlier?
- Are all inter-course edges qualified, singly owned, endpoint-valid, and justified without forcing unrelated subjects into one component?
- Does structural validation pass without placeholders or dangling references?
