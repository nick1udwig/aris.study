# Course Graph Quality Rubric

Use this reference before finalizing generated or revised course graphs.

## Problem Quality

Score every problem from 0 to 3.

3 - Strong application:

- Requires using the concept in a fresh context.
- Cannot be answered by copying exposition.
- Has a clear expected answer or grading rubric.
- Reveals a misconception if answered incorrectly.

2 - Acceptable application:

- Requires a small inference, classification, calculation, construction, or comparison.
- Reuses some wording from the lesson but not the answer form.
- Has plausible distractors or a useful written-answer rubric.

1 - Weak recall:

- Mostly asks for a definition or restatement.
- Uses the same examples or wording as the exposition.
- Would not show whether the learner can use the concept.

0 - Invalid:

- Answer is directly copied from the immediately preceding text.
- Depends on hidden prerequisite knowledge.
- Is ambiguous, subjective without a rubric, or has multiple defensible answers not acknowledged by the rubric.

Require every knowledge point to have at least one problem scored 2 or 3. For MVP work, it is acceptable to include one warm-up problem only if it is followed by an application problem.

## Strong Problem Patterns

Use these patterns to rewrite weak recall questions:

- Application: "Given this new case, which concept applies?"
- Procedure: "What is the next step, and why?"
- Diagnosis: "What is wrong with this learner's answer?"
- Construction: "Create an example satisfying these constraints."
- Counterexample: "Give a case where this claim fails."
- Prediction: "What changes if this condition changes?"
- Comparison: "Which of these similar cases differs, and why?"
- Representation: "Translate this graph/table/text/equation into another form."
- Compression: "Solve one task that implicitly uses two earlier concepts."

## Multiple-Choice Rules

Good multiple-choice problems should:

- Use answer IDs such as `A`, `B`, `C`, `D`.
- Include one best answer.
- Make wrong choices plausible misconceptions.
- Avoid choices that are obviously silly, stylistically different, or much longer than the correct answer.
- Test application when possible, not vocabulary.

If distractors are hard to write, the concept may be too thin or the problem should be written-answer instead.

## Written-Answer Rules

Every written problem needs:

- a prompt that asks the learner to use the concept;
- a rubric describing what counts as satisfactory;
- a sample answer when evaluator calibration is likely to matter.

Rubrics should name the conceptual requirement, not merely say "answer correctly." Avoid revealing the full sample answer in learner-facing feedback when the learner is retrying.

## Hidden-Prerequisite Audit

For each node, make a checklist of required prior knowledge:

- vocabulary
- notation
- procedures
- representations
- domain conventions
- factual background
- reasoning patterns
- tool usage

Classify each item:

- `covered`: taught in an earlier prerequisite node;
- `local`: taught in this node before being used;
- `assumed`: appropriate for the declared target learner;
- `missing`: needs a new prerequisite node or an edge to an existing one.

No `missing` items are allowed in final output. Be skeptical with `assumed`; when in doubt, add a short prerequisite node.

## Edge Audit

Prerequisite edges should answer: "Would learning `to` be confusing or impossible without `from`?"

Association edges should answer: "Would knowing this relationship help scheduling, contrast, or future explanation without gating progress?"

Encompassing edges should answer: "Does practicing `from` actually exercise `to` enough to grant review credit?"

Reject edge clutter. A graph with fewer true edges is better than a dense graph that hides the real learning order.

## Source Grounding Audit

Each node should be traceable to source material or explicitly marked as an inferred prerequisite.

Acceptable source anchors:

- chapter and section;
- page range;
- heading path;
- stable URL;
- file name plus quoted phrase;
- "inferred prerequisite for X" when the node is needed for teachability but not directly taught in the source.

Do not make the course graph a summary-only artifact. The graph should encode what learners must learn and practice.
