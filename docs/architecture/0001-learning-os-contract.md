# ADR 0001: One evidence-driven learning operating system

Status: accepted

Aristutor implements the Daily Mastery Tutor, Great Works Academy, and Lyceum
Studio as activity surfaces over one deterministic learning core. They do not
own separate learner profiles or independent notions of mastery.

## Decisions

- A capability is the atomic unit of evidence, review, and mastery. A lesson
  node remains an instructional bundle and roll-up.
- Capability identity is qualified by course release:
  `course_id@release_id/capability_id`. Every v2 graph explicitly declares the
  one-to-one mapping from knowledge points to capabilities.
- Course and source releases are immutable. Evidence always names the exact
  content, activity, rubric, assessor, and policy versions it observed.
- Learning-policy edges control eligibility and scheduling. Corpus semantic
  relations such as chronology, influence, and contrast live in a separate
  graph.
- Agents may propose explanations, scaffolds, activities, or criterion
  judgments. Deterministic services validate commands, append facts, project
  state, and schedule work. Agents cannot directly mark mastery or bypass
  prerequisites.
- Coached success is useful learning evidence but cannot certify independent
  mastery. Certification requires a fresh, no-help confirmation and durable
  claims require delayed retrieval or transfer.
- Lessons, reviews, remediations, readings, dialogues, and studio work compete
  in one learner-wide time budget. Hard eligibility constraints precede any
  model-generated explanation or tie-break.

## Evidence vocabulary

Every immutable observation records the qualified capability and criterion;
activity and content versions; outcome; latency; retrieval delay;
independence; assistance kind, level, and cost; novelty or transfer class;
assessor and confidence; and policy version. Projections retain acquisition,
retention, transfer, fluency, and independence separately.

## Consequences

Node projections provide lesson-level summaries while capability observations
remain the source of mastery and review claims. Reading and studio features
use the same activity, source-packet, artifact, assistance, and evidence
contracts.
