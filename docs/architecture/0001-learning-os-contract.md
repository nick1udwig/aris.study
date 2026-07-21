# ADR 0001: One evidence-driven learning operating system

Status: accepted

aris.study implements the Daily Mastery Tutor, Great Works Academy, and Lyceum
Studio as activity surfaces over one deterministic learning core. They do not
own separate learner profiles or independent notions of mastery.

## Decisions

- A capability is the atomic unit of evidence, levels, and review. An activity
  is a versioned instructional workflow; a lesson node is presentation and
  activity roll-up only.
- Capability identity is qualified by course release:
  `course_id::release_id::capability_id`. Every schema-v3 graph explicitly declares the
  one-to-one mapping from knowledge points to capabilities.
- Course and source releases are immutable. Evidence always names the exact
  content, activity, rubric, assessor, and policy versions it observed.
- Learning-policy edges control eligibility and scheduling. Corpus semantic
  relations such as chronology, influence, and contrast live in a separate
  graph.
- Agents may propose explanations, scaffolds, activities, or criterion
  judgments. Deterministic services validate commands, append facts, project
  state, and schedule work. Agents cannot directly claim capability levels or bypass
  prerequisites.
- Coached success is useful learning evidence but cannot certify independent
  confirmation. Confirmation requires a fresh, no-help task and durable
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

Activity progress provides workflow summaries while capability observations
remain the sole source of knowledge-level and review claims. Diagnostic
placement is a separate time-bounded navigation hypothesis. Reading and studio features
use the same activity, source-packet, artifact, assistance, and evidence
contracts.
