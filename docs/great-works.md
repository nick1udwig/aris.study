# Great Works reading experience

Proposal 3 turns literature, history, and philosophy into guided reading and
retrieval rather than an unconstrained conversation about a book.

## Rights and immutable text

A `Work` may have multiple immutable editions. Publication records language,
source, version, content hash, and one of `public_domain`, `licensed`,
`rights_cleared`, or `restricted`. Learner routes never serve a restricted
edition. Text is divided into ordered segments with stable locators, individual
hashes, and spoiler levels.

Source packets select the exact segments an activity may use. The server—not
the model—enforces closed-book state and staged spoiler access. Unified catalog
search indexes work and guide metadata but never source bodies, quotations, or
answer-bearing hidden material.

`POST /admin/works`, `/admin/source-packets`, and `/admin/reading-guides`
publish the content. A guide publication atomically creates its immutable
`ActivityDefinition`, so a guide cannot point at a missing or mutable workspace
contract.

## Guided cycle

A reading guide declares prerequisite and target capabilities, themes,
difficulty, a structured rubric, and ordered stages. The standard learner cycle
is:

1. receive a purpose, context, and questions before reading;
2. reveal only the bounded source segments for the current step;
3. make anchored marginalia, questions, claims, evidence notes, or vocabulary
   notes while reading;
4. produce an after-reading artifact using immutable source citations;
5. receive blind rubric assessment whose feedback remains sealed; and
6. after at least 72 hours, answer an independent closed-book retrieval or
   transfer prompt before the earlier feedback becomes visible.

The Reading Room implements selection-based annotation. Anchors store edition,
segment, stable locator, Unicode rune offsets, and a hash of the exact quote.
The server recomputes and validates the anchor, so a browser cannot attach a
note to invented or stale text. Required annotations and artifacts are checked
server-side before a stage advances.

## Assessment and recommendations

The blind assessor receives the immutable artifact, rubric, and permitted
source packet only. It does not receive learner identity, chat history,
recommendation state, or prior score. Citation IDs must exist in the supplied
packet. Ambiguous, low-confidence, assisted, or abstaining judgments cannot
certify independent capability evidence.

`GET /learners/{learner}/reading-recommendations` combines guide prerequisites,
capability state, interests, difficulty, unfinished attempts, and conceptual
distance from recent work. Each recommendation explains its readiness and why
it is useful. Active reading attempts and delayed retrieval gates also appear
in the learner-wide Today plan. `GET /learners/{learner}/search?q=...` discovers
rights-cleared works alongside courses, lessons, and workspaces without leaking
the text itself.

This design gives the model useful roles—generating bounded coaching questions,
assessing an artifact, and explaining a recommendation—while authored content,
rights, source access, stage order, evidence qualification, and memory timing
remain deterministic product state.

## Authoring pipeline

Open-source texts become this content through reading bundles: one JSON file
per edition under `../courses/great-works/<work-id>/` holding the work
publication, its source packets, and its reading guides (see the
[`great-works` README](../../courses/great-works/README.md)). The
`great-works-reading-builder-claude` skill operationalizes the
transformation—rights vetting, journey-first design, verbatim segmentation
against a pinned snapshot, and packet/guide authoring under the stage
invariants.

`../courses/skills/great-works-reading-builder-claude/scripts/audit_reading_bundle.py`
lints a bundle offline, including verbatim-fidelity checks against
`--source-text` snapshots. `go run ./cmd/aris.study validate-work --file
<bundle>` runs the exact server publication chain without a server, and
`serve` idempotently publishes every `*.bundle.json` beneath its
`--great-works` directory at startup. `add-work` publishes a validated bundle
to an already-running remote server through the admin routes in dependency
order. The server has no compiled-in Great Works seed; the configured bundle
directory is the complete source of startup-published reading content.
