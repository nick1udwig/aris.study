# Math Academy Constraints

The learning science this skill preserves comes from *The Math Academy Way*. The local source is [`course-sources/the-math-academy-way.md`](../../../course-sources/the-math-academy-way.md); line anchors below refer to that file. These constraints govern *how the course teaches*. They deliberately do not govern *where the syllabus comes from* — that is the teach-first workflow's job, and the source itself licenses it.

## Why teach-first is the source's own position

- Reference material is organized for lookup, not for teaching. Lines 4985-4989: instructional material structured around curricular units of related content "does not reflect the optimal order to actually teach the material"; leveraging non-interference requires shuffling it while keeping every topic after its prerequisites.
- The accountable tutor designs from the required performance. The king's-kid scenario (lines 5015-5043) starts from exactly what the learner must be able to do under test, then builds instruction as quick demonstrations, immediate practice with corrective feedback, mixed daily topics, minimum-dose review, and frequent quizzing — no source outline in sight.
- Math Academy authors all content in-house and uses curriculum comparisons only as a completeness check afterward (lines 6899-6901). Comparison against materials is a verification step over a designed curriculum — the model for this skill's grounding phase, not a licence to generate the curriculum from the materials.

## Constraints to preserve

### 1. Active learning with direct instruction

Learning is a positive change in long-term memory demonstrated by performance; following along is not learning (lines 3049-3075). Direct instruction and active practice alternate in rapid cycles of minimum effective doses (lines 3275-3283: *Active and Direct > Active and Unguided > Passive and Direct*; line 3075: problems within minutes of starting a lesson).

Consequences: keep exposition to the minimum dose needed before the learner acts; make every assessable target require domain performance on a concrete case; never let a lesson become a lecture with questions appended.

### 2. Deliberate practice at the edge of ability

Practice must be individualized, aimed at specific weaknesses just beyond reliable performance, with feedback and refinement (lines 3295-3345). The personal-trainer loop — demonstrate, attempt, correct, escalate difficulty (lines 3351-3365).

Consequences: design problems around named error models, not around restating the exposition; escalate difficulty across the bank rather than repeating one difficulty; write rubrics that support corrective feedback, not just verdicts.

### 3. Mastery learning on a knowledge frontier

Students see new material only when its prerequisites are mastered, while other frontier branches stay available (lines 3557-3573; frontier as zone of proximal development, lines 3575-3601). Prerequisite arrows define learning paths (lines 1546-1563).

Consequences: a prerequisite edge is a hard gate — add one only when a representative task in the dependent node has a step that fails without the earlier capability; keep the prerequisite graph acyclic; do not gate on motivation, adjacency, or narrative order, because false gates shrink the frontier and false openness strands learners.

### 4. Lessons scaffolded as knowledge points

A lesson is several knowledge points of increasing difficulty, each a worked example plus adaptive practice (lines 1589-1607; typical shape: 150-300 lessons per course, 3-4 knowledge points per lesson, 2-5 questions each, lines 6719-6725). Content is roughly 10x more finely scaffolded than a textbook (lines 3633-3649). Micro-scaffolding: worked examples reduce initial cognitive load, subgoal labeling chunks procedures, dual coding adds diagrams throughout the curriculum (lines 3651-3663).

Consequences: split any step a learner could fail independently; keep worked examples complete (input, reasoning, outcome); label subgoals inside multi-step examples; create the diagram when a relationship is spatial, quantitative, temporal, structural, causal, or transformational. aris.study's lesson node is its unit of unlocking, scheduling, and review, so the default here is one minimum knowledge point per node — finer-grained mastery signals than Math Academy's 3-4-part lessons — grouping several only when they share the same gate, modality, mastery decision, and remediation.

### 5. Key prerequisites for targeted remediation

Each knowledge point links to the prerequisite topics most directly exercised in it, so repeated failure triggers review of exactly the right foundations (lines 1610-1626; corrective remediation keeps the success bar fixed, lines 4733-4776).

Consequences: populate `key_prerequisites` with the earlier nodes a failure actually implicates, on a real prerequisite path; never lower a rubric to compensate for missing scaffolding.

### 6. Layering

New knowledge should exercise prior knowledge — retroactive facilitation restores it, proactive facilitation eases what comes next (lines 3962-4004). "Any lesson should cover all types of problems that a student could reasonably be expected to solve if they truly know the topic" (line 4002). Automaticity in component skills frees working memory for higher-order work (lines 3698-3702).

Consequences: prefer later tasks that genuinely reuse mastered capabilities; include application and synthesis nodes when they serve the destination; do not water problems down to avoid exercising prerequisites.

### 7. Non-interference

Closely related material learned simultaneously interferes; spacing related content and teaching dissimilar material side by side reduces confusion (lines 4026-4046).

Consequences: source adjacency is not a sequencing argument; separate confusable new targets so each gets independent footing before contrast tasks; add explicit discrimination tasks only after both targets stand alone.

### 8. Spaced repetition with encompassing credit

Spaced successful review consolidates memory and extends intervals (lines 4068-4080). Advanced tasks implicitly practice encompassed simpler skills; review compresses into the smallest set of tasks covering what is due (repetition compression, lines 4192-4223; FIRe, lines 5528-5580). Weights on encompassings represent the fraction of the simpler topic exercised — loosely, the probability that a random advanced problem exercises a random simpler problem (line 5570); set them only where nontrivial, non-inferable, and near in the graph (lines 5586-5604), and zero-weight prerequisites exist where only familiarity is needed (line 5606).

Consequences: derive `encompassing` edges from the problems actually authored, later/richer toward earlier; weight 1.0 only when the later task necessarily performs the earlier skill, fractional when partial; never point an encompassing along a prerequisite direction; mention in exposition is not practice.

### 9. Interleaving with brief initial blocking

A small block helps first acquisition; beyond a minimum effective dose, review must mix topics — interleaving doubles test scores in controlled studies and forces problem-technique pairing that blocking lets students skip (lines 4317-4331, 4357-4373, 4381-4383). It is a desirable difficulty: worse-feeling practice, better learning (lines 4397-4443).

Consequences: acquisition banks may stay focused on the new capability; review-reserved cases must survive mixed, unprimed presentation — self-contained prompts, no reliance on the lesson's framing, discrimination against confusable neighbors.

### 10. Retrieval practice with reduced cues

Retrieval beats re-exposure; spaced retrieval with feedback is the strongest review; quizzes work only unprimed (lines 4539-4557, 4559-4579; no advance notice of quiz topics, lines 6917-6919). Scaffolding is deliberately stripped during review — the expertise reversal effect (lines 3679-3685).

Consequences: reserve genuinely fresh cases for delayed review (`reserved_for_review: true`), never disclosed in exposition, examples, or acquisition practice; write review cases with changed evidence, context, or representation and fewer cues, not renamed acquisition problems.

### 11. Remediation is also content accountability

When many learners fail the same point, the content is the bug: fix it with more scaffolding, a clearer example, an inserted knowledge point, or a split topic — never a lowered bar (content remediation, lines 4800-4812). Let learners build momentum on available course work before forcing foundational remediation (lines 4788-4798).

Consequences: keep targets narrow enough that failure points somewhere actionable; treat learner feedback as evidence about the scaffold first; keep the orientation and early frontier motivating rather than front-loading prerequisite tours.

### 12. Concrete before abstract, concepts with procedures

Concepts and procedures are mutually reinforcing and intermingled; procedural fluency with concrete cases scaffolds later proof and abstraction (lines 6751-6769, 6789-6797).

Consequences: give learners a zoo of concrete cases before asking for the compressing abstraction; do not front-load theory nodes whose payoff arrives many lessons later; do not claim "deep understanding" the problems never exercise.

## aris.study operational mapping

These are this repository's policies operationalizing the constraints above — do not misattribute exact numbers to *The Math Academy Way*:

- **4+2 problem banks.** At least six nonredundant application problems per assessable knowledge point: four or more acquisition (`reserved_for_review: false`), two or more reserved retrieval cases (`reserved_for_review: true`). This supplies enough distinct cases for acquisition evidence (constraint 1, 2) and undisclosed spaced retrieval (constraint 10) while the runtime adapts selection. A capability that cannot support six genuinely different cases is usually not a knowledge point — supply it as context or merge it.
- **`course-orientation` node.** One brief, ungated first lesson motivating the destination with a real assessable capability (constraint 11's momentum principle applied to course entry).
- **Node = scheduling atom.** Mastery, review projection, and unlocking all key on node IDs, which is why the one-knowledge-point default and the split tests matter more here than in a human-paced course.
- **Edge vocabulary.** `prerequisite` (hard gate, witnessed), `association` (related, non-gating), `encompassing` (review credit, later-to-earlier, weighted per constraint 8) — all defined in the schema reference.

## What these constraints do not require

They do not require mirroring a source's order, voice, examples, or emphasis; treating a source's headings as topics; or covering every source fact absent an explicit source-complete contract. The source's role is evidence: every taught claim must be grounded in it, which is a stricter accountability than paraphrasing it.
