# Math Academy Learning-Design Basis

Use this reference to preserve the learning-science constraints of *The Math Academy Way* while designing the teaching arc independently of source organization.

The direct local source is [`course-sources/the-math-academy-way.md`](../../../course-sources/the-math-academy-way.md). Line anchors below refer to that file. The aris.study 4+2 problem-bank policy and JSON protocol are repository decisions derived from these principles; do not misattribute them as exact Math Academy rules.

## Why agent-first design is faithful to the source

- Lines 4983-4989 say material organized for reference lookup is not necessarily organized in the best teaching order. Effective instruction may need to shuffle topics while preserving prerequisites.
- Lines 5029-5041 describe an accountable tutor starting from what the learner must be able to do, giving quick relevant demonstrations, moving immediately into adaptive practice, mixing topics, using a minimal effective dose of review, and retesting after correction.
- Lines 6899-6903 say Math Academy creates its content and exercises in-house, then performs curriculum comparisons for comprehensiveness. The comparison materials are a check on the designed curriculum, not its generative outline.

Therefore, design the destination and teaching route first. Then compare, ground, and revise against the provided materials.

## Directly supported design principles

### Active, direct, deliberate learning

Lines 3043-3075 define active learning as learner performance rather than passive consumption. Lines 3269-3287 reject the false choice between active and direct instruction: alternate small doses of explicit guidance with active practice and corrective feedback. Lines 3291-3408 characterize deliberate practice as individualized work on specific weaknesses, near the edge of reliable performance, with feedback and successive refinement.

Apply this by:

- teaching only enough before asking the learner to do the target action;
- using worked examples as guidance, not as the bulk of the lesson;
- making every assessable target require domain performance;
- designing cases around plausible errors and feedback needs;
- increasing challenge after success rather than extending repetitive blocked work.

### Prerequisite mastery and graph semantics

Lines 1538-1658 explain prerequisite arrows, frontier learning, lesson knowledge points, key prerequisites for precise remediation, and encompassing relationships where richer tasks genuinely exercise earlier skills. Lines 3513-3601 describe granular mastery: present new work only when its prerequisites are mastered, while allowing progress on other available branches.

Apply this by:

- adding a prerequisite edge only when a concrete downstream task contains a step that requires the earlier skill;
- keeping the prerequisite graph acyclic;
- localizing likely failure with knowledge-point `key_prerequisites`;
- letting unrelated frontier branches remain available;
- deriving encompassing credit from actual richer problems, not topical mention.

### Small steps and progressive scaffolding

Lines 3629-3685 describe the learning staircase, small knowledge-point steps, worked examples, subgoal labeling, diagrams, practice to mastery, and the gradual removal of scaffolding as expertise grows. Lines 6719-6725 describe typical Math Academy lessons as short but numerous, with roughly three to four increasingly difficult knowledge points and two to five adaptive acquisition questions per knowledge point.

Apply this by:

- splitting a target when learners can fail its parts independently;
- minimizing simultaneous new information;
- using concrete cases and named subgoals;
- using diagrams or structured representations when they reduce load;
- removing cues in later review and transfer problems.

aris.study uses the lesson node as its unit of unlocking, mastery, scheduling, and review. Defaulting to one minimum knowledge point per node can therefore be more diagnostically precise than Math Academy's typical multi-part lesson. Group several only when they share the same gate, modality, mastery decision, and remediation.

### Layering and concrete-to-abstract progression

Lines 3958-4004 describe layering: move forward after mastery and deliberately make later applications exercise earlier component skills. Lines 6751-6769 describe concepts and procedures as mutually reinforcing. Lines 6789-6797 argue that concrete procedural experience supplies the examples and intuition that later abstraction compresses.

Apply this by:

- choosing later tasks that naturally reuse mastered capabilities;
- including application and connection nodes when they advance the destination;
- introducing abstraction after learners have a meaningful set of concrete cases;
- avoiding “deep understanding” claims that are not exercised through examples and problems.

### Non-interference and interleaving

Lines 4022-4046 say closely related new material can interfere when learned together and that varied, dissimilar frontier tasks can reduce confusion and sustain engagement. Lines 4313-4475 distinguish acquisition from review: a small amount of blocking helps initial learning, while mixed review improves selection, discrimination, retention, and transfer. Atomic lessons also enable breadth-first macro-interleaving.

Apply this by:

- not making source adjacency a prerequisite or delivery order;
- separating easily confused new targets when simultaneous acquisition would interfere;
- keeping initial practice focused enough to form the capability;
- reserving later cases for mixed, reduced-cue review;
- using contrasts and confusable neighbors once each target has enough independent footing.

### Spaced retrieval and reserved review

Lines 4060-4268 explain that appropriately spaced successful review restores and strengthens memory, that intervals should adapt, and that richer tasks can compress repetitions when they truly encompass earlier skills. Lines 4535-4579 explain retrieval practice: effortful recall with feedback is more effective than rereading, especially when repeated across time and varied applications.

aris.study operationalizes this with explicit acquisition and reserved-review partitions. For new or materially rebuilt content, keep:

- at least four fresh acquisition cases with `reserved_for_review: false`;
- at least two different, undisclosed retrieval cases with `reserved_for_review: true`;
- no reserved case in exposition, examples, placement, or initial practice;
- reduced scaffolding and changed evidence, context, or representation in review cases.

The 4+2 authored bank is an aris.study quality policy, not a literal count prescribed by *The Math Academy Way*. It provides enough distinct cases for initial evidence and later retrieval while the runtime selects subsets adaptively.

### Targeted remediation and content accountability

Lines 4729-4808 describe high-granularity remediation that keeps the success bar fixed, gives additional practice or later retries, uses exact key prerequisites after repeated localized failure, and treats widespread struggle as evidence that the content itself may need repair. Lines 4790-4798 also describe letting learners begin with desired in-course work that does not depend on missing foundations, building motivation before unavoidable foundational remediation.

Apply this by:

- keeping targets narrow enough that failure points somewhere useful;
- attaching only the most relevant key prerequisites;
- not lowering rubrics to conceal bad scaffolding;
- revising explanations, examples, intermediate steps, or node structure when many learners fail;
- avoiding unnecessary front-loaded prerequisite tours when an authentic destination case can be approached safely now.

## Constraint summary

Preserve these non-negotiable consequences in every course:

1. A motivating destination and an early authentic learner action.
2. Minimum effective doses of direct explanation followed by active practice.
3. Minimum independently diagnosable knowledge points and coherent scheduled lessons.
4. True prerequisite gates, frontier availability, and precise key prerequisites.
5. Concrete worked examples before unsupported abstraction.
6. Enough fresh application cases to reveal different errors.
7. Separate acquisition and delayed-review banks for spacing and retrieval.
8. Interleaving and reduced scaffolding in later review, not chaotic initial instruction.
9. Encompassing credit only when richer tasks actually perform earlier skills.
10. Content revision when learner evidence reveals a poor scaffold.

These constraints govern how to teach. They do not require the course to mirror a book, cover every source fact, speak in the source's voice, or use source examples as its motivating context.
