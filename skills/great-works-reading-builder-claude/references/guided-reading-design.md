# Guided Reading Design

The reading cycle turns literature, history, and philosophy into guided
reading and retrieval rather than an unconstrained conversation about a book.
The server enforces the stage machine; this reference is how to fill it with
a journey worth taking.

## The cycle and what each stage is for

**Before (orient).** Purpose, context, and a prediction — never text. The
learner should finish this step wanting to read and holding a falsifiable
expectation the text will confront. Give minimal context (what kind of work,
what situation the reader is entering) and ask for a commitment: "predict
what kind of conflict the poem will put at its center." Do not summarize
what is about to happen; the during steps exist to let the text do that.

**During (attempt, one step per reveal).** Each step reveals fresh bounded
segments and directs attention with a task, not a lecture: mark the phrase,
trace the shift, find where the speech turns. Reading direction plus
anchored annotation is the whole pedagogy here — the learner does the
noticing. Order the reveals as drama: establish, complicate, pay off. A
step's prompt may recall earlier revealed text ("revise your prediction")
but never later text.

**After (reflect, assessed).** The destination artifact: an interpretation,
reconstruction, or comparison that must cite stable locators from the
packet. Require synthesis across reveals — a prompt answerable from one
segment wastes the journey. Feedback from the blind assessment stays sealed
until the delayed stage completes; tell no one the score.

**Delayed (transfer, closed-book, 72+ hours).** An independent, fresh
artifact — not a revision of the after artifact — reconstructing the
reading's central pattern from memory and applying it to a new case
("apply its pattern to a different leadership decision"). This is retrieval
practice: the prompt must be answerable without the text, so ask for the
pattern and its application, not for quotations.

## Annotation prompts

Annotations are the during-reading evidence: anchored `marginalia`,
`question`, `claim`, `evidence`, or `vocabulary` notes tied to exact quotes.

- Ask for selection plus judgment: "Which phrase frames the cause or cost of
  the story?" forces choosing an anchor and defending it. "What do you think
  of this passage?" forces nothing.
- One strong prompt per step beats three vague ones; set
  `required_annotations` to what the step genuinely needs (usually 1–2).
- Target the weak readings you anticipated: if the failure mode is importing
  the work's reputation, ask for evidence *in this passage*; if it is
  summary, ask where the text surprises.
- A during step with `required_annotations: 0` is an audit warning — reading
  without anchored noticing is unguided reading.

## Artifact and transfer prompts

- Name the artifact's form and its evidence bar in the prompt: "using your
  annotations and at least two paragraph locators, explain how the opening
  connects wrath, authority, and consequences."
- The after prompt may assume the learner's annotations; the delayed prompt
  may assume nothing but memory.
- For transfer, supply the fresh case in the prompt itself (a different
  leadership decision, a modern dispute, another text the learner names) so
  the closed-book artifact still has something concrete to work on.

## Rubric craft

The assessor is blind: artifact, rubric, packet — no learner identity, no
chat, no history. Write for that judge.

- Derive criteria from the interpretive destination and the anticipated weak
  readings. The canonical great-works criterion separates summary from
  warranted interpretation; add criteria (evidence use, reconstruction
  accuracy) only when they are independently observable in the artifact.
- Level descriptions must be decidable from the artifact against the packet:
  "makes a specific claim and explains how precise evidence supports it" is
  decidable; "shows deep engagement" is not.
- Citation validity is checked against the packet automatically; the rubric
  should still reward *why the evidence matters*, not citation count.
- Keep one rubric per guide doing honest work across both assessed stages —
  the after artifact and the delayed reconstruction are scored with the same
  instrument, so anchors must fit both an open-book interpretation and a
  closed-book reconstruction.

## Difficulty, themes, and the recommendation surface

`GET /learners/{learner}/reading-recommendations` scores guides by
prerequisite readiness, learning-contract goals, interest–theme matches,
challenge fit against established capabilities, and completion state; the
Today plan surfaces active attempts and due delayed gates.

- `difficulty` 1–5 is challenge, honestly assessed: length and density of
  the reading span, abstraction of the interpretive task, distance of the
  transfer. The recommender steers learners toward difficulty near their
  established-capability level — inflated difficulty hides your guide from
  the readers it fits.
- `themes` are the interest hooks (lowercase): name what the reading is
  actually about (wrath, honor, leadership) plus its form (epic poetry).
  Themes appear in recommendations' "why" lines; keep them spoiler-safe.
- `description` explains the journey's promise in one or two sentences and
  is quoted by recommendation explanations — write it for a reader deciding
  whether to start, without revealing what the reveals reveal.
- Estimated minutes per step should be honest reading-pace estimates; their
  sum is the guide's advertised time commitment.

## Capability placement

A standalone guide (no `course_id`) recommends and assesses on its own.
Attach capability evidence only when the guide genuinely certifies a
capability inside an existing course: supply `course_id`, `release_id`, and
`node_id` together, use release-qualified capability refs that exist in the
live catalog, and expect delayed, independent, unassisted artifacts to be
the only evidence that counts toward independent confirmation. When in
doubt, ship standalone; placement can arrive in a later guide version.
