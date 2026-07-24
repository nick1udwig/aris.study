# Course Graph Quality Rubric

Use this rubric before finalizing a generated or revised graph. Judge semantic quality before counts. Two failure families are fatal here: teaching the source instead of the learner (voice/motivation failures), and teaching claims the declared materials do not support (grounding failures).

## Automatic Rejection Gates

Reject the graph or affected lesson when any of these conditions holds:

- A taught node or knowledge point has no verified citation from the declared evidence corpus, or a material instructional claim (rule, fact, procedure, quantity, term meaning, code behavior, boundary) is uncited after grounding.
- A citation fails entailment: it is topically adjacent, supports only an example or one conjunct, drops a condition the learner needs, anchors a whole chapter when a narrow locator exists, or launders an invented datum.
- Learner-facing text reads as source commentary — "the source states," "this chapter covers," retold source examples — where source interpretation is not the taught capability.
- The course's node inventory or ordering tracks the corpus's own organization without a recorded pedagogical justification for each match.
- The declared teaching scope, title, or description overclaims what the course actually teaches and grounds.
- The course has no brief `course-orientation` lesson, the orientation is blocked behind another lesson, or the opening substitutes an implementation inventory or terminology dump for motivation and a concrete destination.
- A root, orientation, or prerequisite lesson bundles independently learnable definitions or representations without giving each its own aligned examples, acquisition evidence, and reserved-review evidence.
- A knowledge point permits independent success and failure on different advertised objectives, or a lesson groups knowledge points with incompatible entry prerequisites or modalities.
- A knowledge-point title, exposition claim, example, or problem targets content not taught and assessed by that knowledge point, or a node title/summary does not match its knowledge points.
- An "example" contains no concrete domain instance and worked consequence.
- A problem can be answered without doing the domain task, copies exposition, or merely replays a worked example.
- A problem, choice set, rubric, or sample answer is a lesson-title substitution template or tautological placeholder.
- A prompt depends on the rubric or sample answer to reveal what quantity, claim, representation, or repair the learner is supposed to produce.
- A problem is not independently understandable when the course/node/knowledge-point title, exposition, examples, neighboring pages, rubric, and prior conversation are hidden.
- A careful learner can defend materially different interpretations of a prompt, but the wording does not disambiguate them and the rubric does not accept them.
- A problem requires an undeclared fact, notation, operation, representation, modality, or downstream concept.
- A learner-facing technical term, abbreviation, symbol, representation, or repository-specific name is used before it is defined locally, supplied for the task, explicitly assumed, or taught on a prerequisite path.
- A meaning-bearing symbol, unit, date, qualifier, diacritic, quotation status, or uncertainty is lost.
- An attached artifact is decorative, inaccessible, factually inconsistent with its prompt, visibly reveals the answer, or is required but lacks a usable static/text alternative.
- An interactive adds motion without a consequential learner decision, omits the versioned iframe resize handshake, produces an internal scrollbar after the handshake, has no host expansion path, overflows at 320–390px widths, depends on hover, or lacks equivalent keyboard and text-state access.
- A concept has a meaningful spatial, quantitative, temporal, architectural, causal, or transformational representation, but the course supplies neither a useful visual nor a documented reason that structured text is clearer.
- A knowledge point omits explicit acquisition/review flags, has an empty partition, or discloses a reserved case during exposition, examples, placement, or initial practice.
- An ID is duplicated or dangling, the prerequisite graph cycles, or an encompassing edge points from an earlier prerequisite toward its dependent.
- An inter-course endpoint is dangling, an inter-course edge is declared more than once, a node ID collides elsewhere in the catalog, or prerequisite edges form a cycle only visible after courses are assembled.

## Grounding and Citation Audit

Direction matters: the audit runs from the course into the corpus. For every knowledge point, reconcile its claim inventory (see the teach-first reference's claim classes) against the grounding ledger and sidecar:

- every material claim has a verdict, and every surviving claim's verdict is `cited`;
- every `revise-then-cite` revision propagated to the examples, problems, rubrics, titles, and edges that depended on the stronger claim;
- every `conflict` was resolved in the corpus's favor, or the disagreement is itself taught with anchors for both positions;
- every `uncited` claim was rerouted, narrowed, removed with dependency repair, or escalated — and the escalations appear in the final report;
- constructed examples and problem cases cite their governing rule, and embedded real-world data are cited or expressly hypothetical;
- no anchor comes from outside the declared corpus, and `source_role: inferred` never stands in for a missing citation on a taught node;
- every node and knowledge point maps to at least one sidecar entry, and every reopened anchor still entails its claim at the final wording;
- corpus-discovered additions each record the learner need that admitted them.

Pass the audit only when the sidecar, the change log, and the shipped course tell one consistent story, and omissions from a source-complete contract are dispositioned rather than silent.

## Motivation and Voice Audit

Read the course as its intended learner, sidecar hidden:

- The orientation makes the destination concrete and desirable within roughly one short screen, shows one representative case, and defers everything the learner does not need yet.
- Each node answers "why now" from inside the learner's journey — the previous capability created the need this one meets — not from source succession.
- Examples are motivated: they serve the journey's recurring context or a deliberate transfer, rather than retelling the corpus's illustrations with renamed nouns.
- The prose passes the tutor-voice tests in the teach-first reference: direction-of-use explanations, payoff before machinery, error models anticipated in prose, no throat-clearing, no attributional framing.
- Run the source-shape audit from the teach-first reference and record its findings; a fluent voice over a source-shaped skeleton still fails.
- A newcomer finishing any lesson can say what they can now do and why the next lesson is worth unlocking.

## Minimum-Concept and Alignment Audit

Treat a knowledge point as the minimum independently assessable proposition, procedure, contrast, representation, or interpretive move. Treat a lesson node as the smallest coherent sequence of knowledge points worth unlocking, teaching, mastering, and reviewing as one unit.

Apply these tests to split candidate knowledge points:

1. **Independent failure:** Can a learner master A and fail B?
2. **Prerequisite divergence:** Do A and B require different earlier knowledge?
3. **Error divergence:** Do mistakes on A and B imply different remediation?
4. **Task divergence:** Do A and B need materially different evidence of mastery?
5. **Condition divergence:** Can a rule condition or procedure step be isolated in a problem?

If any answer is yes, split. A conjunction, comma, slash, or "versus" in a title is a prompt to run the tests, not proof by itself.

Merge atoms into one knowledge point only when the parts:

- instantiate the same generative rule or capability;
- share the same prerequisite set;
- are necessarily exercised together;
- have the same likely failure and remediation;
- cannot support separate mastery evidence.

Do not create a knowledge point for every sentence or surface example. Keep interchangeable cases together. Split individual facts, dates, terms, symbols, forms, or vocabulary items only when the course expects independent retrieval or production of each.

Group knowledge points into one lesson only when they scaffold one lesson-level capability, share essentially the same entry prerequisites and modality, form a short ordered progression, and benefit from one node-level mastery signal. Split the lesson when grouping would over-gate an easier point, prevent independent scheduling or review, or make mastery ambiguous. Use per-knowledge-point `key_prerequisites` to localize remediation inside a coherent lesson, not to hide unrelated topics in one node.

Create a claim-to-assessment matrix for each knowledge point. Every claim in its title and exposition must appear in at least one concrete example and authentic problem. Remove, rename, or split unassessed claims. Confirm that the lesson title and summary encompass all of its knowledge points without advertising anything else. Do not let one assessed clause conceal several untouched clauses.

## Course Opening and Progressive Disclosure

Require one lesson node tagged `course-orientation`. Keep it first in the node array and give it no incoming prerequisite edge. The queue recognizes the tag and presents the unmastered orientation before other frontier roots, so do not create a false prerequisite merely to impose chapter order.

The opening should fit on roughly one short learner screen and answer four questions in plain language:

1. Why is this course worth the learner's time?
2. What concrete capability or destination will the learner reach?
3. What representative case makes that destination visible now?
4. What small number of high-level moves will the course unpack later?

Prefer one motivating before/after case, phenomenon, question, or artifact plus a selective journey diagram. Name only the concepts needed to understand that case. Explicitly defer mechanism-level detail that the learner does not need yet.

Reject an opening that is a syllabus, file inventory, chapter summary, compressed glossary, exhaustive architecture diagram, or stage-by-stage implementation lecture. Technical correctness does not excuse excessive entrance complexity. As a warning heuristic, rework an orientation that exceeds about 225 words, introduces more than three emphasized technical terms, or displays more than eight distinct code identifiers before the first example.

The orientation still needs one genuine target, concrete examples, and a complete acquisition/review bank. Assess the motivating domain relationship—not memory for the roadmap, lesson names, or course marketing. If the opening cannot support authentic practice, move the non-assessable welcome into course-level product copy and let the first lesson teach one real capability.

Apply a separate glossary-bundle test to every root and prerequisite lesson. Underline each defined term, symbol, representation, and procedure. For each pair, ask whether a learner could use one correctly while failing the other, whether later failures would remediate them separately, and whether their problems need different evidence. Split on any yes. A prerequisite is complete only when every mastery target has its own exposition, ordinary and boundary examples, at least four fresh acquisition problems, and at least two undisclosed review problems. A definition embedded in a paragraph does not establish usable prerequisite knowledge.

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

Reject strings such as "the learner checks the relevant condition," "this is a boundary example," or "choose the idea in mixed review" when they provide no actual case.

## Visual and Structured-Content Audit

Reconcile the representation ledger for every taught atom. Require an image, diagram, plot, animation, or interaction whenever it materially clarifies a spatial, quantitative, temporal, structural, causal, architectural, or transformational relationship. Accept a no-visual decision only when the ledger explains why prose, a list, a table, code, or KaTeX is clearer, less redundant, or more accessible.

Audit representation choice:

- sequences use numbered steps and, when several states or branches matter, a flow or state diagram;
- exact repeated mappings use a table;
- hierarchies and ownership use a selective tree or architecture diagram;
- multi-component data movement uses a data-flow or sequence diagram;
- changing quantities use labeled plots and, when manipulation teaches the relationship, a self-contained interactive plot with static fallback;
- literal code, commands, logs, and payloads use language-tagged fenced blocks;
- mathematical relations use KaTeX, aligned steps, a plot, or geometry as appropriate;
- prose remains available for narrative explanation and causal interpretation.

For every interactive, also run the acceptance matrix in `interactive-experience-authoring.md`: verify the parameterized renderer/configuration boundary, natural-height `postMessage`, host-owned expansion without iframe replacement, 320/360/390px layouts, 44px touch targets, keyboard equivalence, live text state, reduced motion, no network request, and an accurate static fallback. A parent page scrollbar is acceptable; a nested iframe scrollbar after a successful resize handshake is not.

Reject a comma-separated process chain, dense mapping paragraph, or code description when a short list, table, code block, or diagram makes the same relationship materially easier to inspect. Reject decorative visuals and screenshots of code. For every instructional artifact, require an explicit learner action and at least one example or problem that uses it as evidence. Verify labels, values, units, axes, arrows, source identifiers, accessibility text, static fallback, desktop rendering, and narrow-layout rendering.

Treat artifact layout as part of correctness. Reject text that crosses a node boundary, connector, arrowhead, other label, or callout; reject clipped text and connectors that run through unrelated nodes. For generated SVG/HTML, require shape-boundary routing, reserved label lanes or label backgrounds, bounds checks, and a deterministic collision check when the generator controls the geometry. Still inspect a rendered desktop and narrow-layout result because approximate text metrics are not proof of legibility.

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
- The prompt asks which generic response "uses the concept," when to "choose the idea," or how to construct an unspecified "fresh example."
- The task contains no domain case or can be answered from generic test-taking knowledge.
- It depends on hidden or forward prerequisites.
- It is ambiguous, has multiple unacknowledged answers, or lacks a usable rubric.
- Its distractors are jokes, caricatures, or stylistically mismatched.
- Its rubric or sample answer only restates the prompt's conditions.

Require every problem to set `reserved_for_review` explicitly and every knowledge point to contain both partitions. For newly generated or materially rebuilt content, require a bank of at least six complementary problems scored 2 or 3 when the material supports assessment. Keep at least four available during initial learning—normally discrimination or diagnosis, construction or production, transfer or representation change, and a boundary or misconception—and set `reserved_for_review: true` on at least two additional fresh delayed-retrieval cases. Every item must contribute distinct evidence. Fewer than six is a thin bank that must be disclosed; several templated problems are still invalid regardless of count. Run the linter with `--min-problems 6 --min-review-problems 2`.

Compare the two partitions. Initial problems must establish the capability without leaking the reserved cases. Reserved problems must test the same knowledge point through new evidence, context, representation, boundary, or error model—not merely change numbers or nouns—and must survive mixed, unprimed presentation with reduced cues. Confirm reserved cases never appear in worked examples, lesson prose, or unreserved prompts.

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

"Construct a fresh example" is not concrete until the prompt supplies constraints that make success and failure judgeable.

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

Reject "a satisfactory answer applies the concept correctly" and samples such as "one case should satisfy the condition." The rubric and sample must be specific enough to distinguish a correct response from a plausible misconception.

## Prompt Clarity and Ambiguity Audit

Audit the prompt as if placement or review displayed it alone. Hide the course, node, and knowledge-point titles, exposition, examples, previous/next pages, prior conversation, rubric, and sample answer. Then:

1. Cold-solve it using only the prompt and its attached artifacts. Then verify that the required capability belongs to the containing lesson and declared prerequisite set; do not borrow wording or intent from pages the learner cannot see.
2. State exactly what action and output the prompt requests: quantity, variable, unit, claim, choice, expression, construction, trace, diagnosis, or repair. A lesson title such as "Solve an equation" does not repair a prompt that never says "solve for $n$."
3. Trace every symbol, pronoun, variable, unit, and phrase such as "the statement," "this value," or "for six" to one explicit referent.
4. For code and systems questions, confirm the prompt supplies the minimal relevant program, grammar, API contract, state, and observation point. Do not rely on phrases such as "the branch," "the final increment," or "the next failure" unless their referents and execution context appear in the prompt or attached artifact.
5. Enumerate materially different answers a careful learner could defend. Include alternate parses, scopes, units, variable choices, representations, and reasonable meanings of a requested "repair."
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

Rewrite any central rule scoring 0 or 1. Remember that a rule's boundary needs its own citation; grounding the rule does not ground its exceptions.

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

Maintain a terminology ledger for technical courses. For each first learner-visible use, record the term and one of: the local sentence/example that defines it, the prerequisite knowledge point that teaches it, the explicit learner-contract assumption, or the prompt-local information supplied without assessment. A name appearing in a heading, code sample, source link, diagram label, or repository README is still undefined unless the learner is told what it means in this course. Read root nodes especially harshly: they have no course-local prerequisite from which undefined vocabulary can be inherited. Watch for grounding-phase drift: source vocabulary imported during citation revisions is a common hidden-prerequisite source.

## Edge Audit

For each prerequisite `A -> B`, record a dependency witness:

- a minimal target task for B;
- the exact step in that task requiring A;
- why local teaching or supplied information is insufficient.

Backward-chained designs generate witnesses with their edges; verify each witness still holds against the problems actually authored. If B can be learned and assessed without A, use an association or no edge. Do not gate content on motivation, historical rationale, source order, topical similarity, or an optional enrichment example.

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

- Does the scope statement tell the truth about what is taught and what corpus grounds it?
- Does every taught node and knowledge point carry a verified, entailing citation from the declared corpus, with escalations reported rather than hidden?
- Read without its sidecar, does the course sound like one teacher leading a motivated journey, and does the source-shape audit come back clean?
- Does a brief tagged orientation motivate a concrete destination, remain gentle enough for a newcomer, and appear first without a fake prerequisite edge?
- Is each knowledge point a minimum diagnostic atom and each node a coherent scheduled lesson?
- Has every root and prerequisite lesson passed the glossary-bundle test, with complete examples and acquisition/review evidence for every independent target?
- Does each advertised claim receive authentic assessment?
- Are all examples concrete and all problems domain-active?
- Are assessment artifacts fresh relative to examples?
- Does every meaningful visual opportunity have a verified artifact or an explicit structured-text rationale, and does every artifact support a learner action?
- Does every meaningful interaction opportunity have a consequential interactive or a recorded static rationale, with resize, expansion, mobile, touch, keyboard, text-state, and fallback checks passing?
- Are at least four fresh cases available for initial learning and at least two undisclosed cases reserved for delayed review in new or rebuilt content?
- Can each problem be solved and graded fairly from its wording without consulting hidden rubric intent, with alternate defensible readings removed or accepted?
- Does each problem still say exactly what to do when displayed alone in placement or review, with every local referent and required code/system rule present?
- Is every technical first use defined, supplied, explicitly assumed, or taught on a prerequisite path?
- Are hidden and forward prerequisites eliminated?
- Is every hard edge backed by a task-level dependency witness that survives the authored problems?
- Are encompassing edges derived from actual problem work and directed later-to-earlier?
- Are all inter-course edges qualified, singly owned, endpoint-valid, and justified without forcing unrelated subjects into one component?
- Does structural validation pass without placeholders or dangling references?
