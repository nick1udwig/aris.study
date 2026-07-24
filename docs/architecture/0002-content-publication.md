# ADR 0002: Immutable, manifest-managed content publication

Status: accepted

`../courses/course-graphs/catalog-manifest.json` is the normative runtime catalog. It
declares each release, graph, source-map, and graph-declared media SHA-256,
publication status, quality policy, and canonical authoring workflow.

`../courses/skills/course-graph-builder` is the only normative builder. The other
checked-in builders are comparison artifacts and must not define publication
policy.

A `published` release passes the strict canonical audit and has no exceptions.
An `alpha` release may carry one or more tracked `content-debt:` identifiers.
Changing graph, source-map, or media bytes requires a new release; managed
catalogs reject in-place `SaveCourse` writes.

The runtime accepts only course graph schema v3, source-map schema v2, and
catalog-manifest schema v4. It has no old-schema decoder or activity adapter.
Pre-v3 authored files are one-time inputs to
`../courses/skills/convert-course-graphs`, never runtime content.

The publication gate verifies manifest coverage, confined paths, exact media
coverage, hashes, course IDs, catalog graph validity, and strict authoring
quality for every published release. The runtime decodes the exact graph bytes
it hashed and serves verified media bytes from the immutable catalog snapshot.

Generated assessment items are immutable release adjuncts, not silent graph
revisions. Each adjunct targets one exact
`course_id::release_id::capability_id`, retains content-addressed model and
skill provenance, and leaves the authored capability criteria and evidence
policy unchanged. Only adjuncts that pass the generated-item contract may be
hydrated into the runtime problem bank. Rejected candidates remain separate
audit records. Creating, approving, or rejecting an adjunct never changes
learner state or backdates evidence.

Runtime replenishment uses the same publication boundary. Learner-facing
requests may enqueue a release- and capability-scoped job, but never call the
authoring model inline. The job persists exact model/effort settings and a
private snapshot of the selected skill tree. A leased worker publishes only
after the ordinary deterministic, independent-review, and evaluator gates.
Already-served attempts retain their frozen problem IDs; an approved adjunct is
visible only when a later attempt selects work from the bank.
