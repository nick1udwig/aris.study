# Reading Bundle Schema

Use this reference when writing great-works bundle JSON. The protocol is a
fixed constraint implemented in `pkg/arisstudy/corpus.go`,
`pkg/arisstudy/reading.go`, and `pkg/arisstudy/learning_activity.go`: do not
add, rename, or repurpose fields. The Go loader rejects unknown fields and
trailing JSON. Server-computed values — content hashes, fingerprints,
activity identity, `created_at` stamps — are never authored; omit them.

## Bundle layout

One file per edition under `great-works/<work-id>/`:

```json
{
  "work_publication": {
    "work": { ... },
    "edition": { ... },
    "segments": [ ... ]
  },
  "source_packets": [ ... ],
  "reading_guides": [ ... ]
}
```

A bundle must contain at least one source packet and at least one reading
guide. Every packet and guide targets the bundle's single edition. IDs are
stable lowercase-hyphen strings, unique within their type; locators may also
use dots.

The worked example is
`great-works/homer-the-iliad/homer-the-iliad.bundle.json`. It uses the same
authored bundle path as every other Great Works publication; the server has no
compiled-in reading library.

## Work

```json
{
  "id": "homer-the-iliad",
  "title": "The Iliad",
  "creator": "Homer · translated by William Cullen Bryant",
  "kind": "great_work",
  "description": "An epic poem about wrath, honor, leadership, loss, and the costs of war.",
  "subjects": ["epic poetry", "wrath", "honor", "leadership", "war"]
}
```

`id` and `title` are required. `description` and `subjects` feed unified
catalog search and recommendations — write them spoiler-safe; search indexes
metadata but never source bodies.

## Edition

```json
{
  "id": "homer-the-iliad-bryant-standard-ebooks",
  "work_id": "homer-the-iliad",
  "title": "The Iliad — William Cullen Bryant translation (Book I)",
  "language": "en-US",
  "publication_label": "Standard Ebooks",
  "rights": "public_domain",
  "rights_note": "Upstream text is US public domain; Standard Ebooks contributions are CC0 1.0.",
  "source_url": "https://github.com/standardebooks/homer_the-iliad_william-cullen-bryant",
  "version": "standard-ebooks-3d6eb94-book-1-v1"
}
```

Rules:

- `id`, `title`, and `version` are required; `work_id` must match the
  bundle's work (it defaults to it when omitted).
- `rights` must be `public_domain`, `licensed`, `rights_cleared`, or
  `restricted`. Learner routes never serve a restricted edition, and a
  reading guide on one fails to publish — restricted exists for staging
  ingested text that is not yet cleared, never for bundles with guides.
- Encode the pinned upstream revision (commit, tag, or retrieval date) in
  `version`. The edition and its segments are immutable once published: any
  text change means a new edition ID and version.
- The server computes `content_hash` over the ordered segment IDs and their
  body hashes.

## Segment

```json
{
  "id": "homer-the-iliad-book-1-p1",
  "stable_locator": "book-1.p-1",
  "title": "The invocation",
  "spoiler_level": 0,
  "body": "O Goddess! Sing the wrath of Peleus’ son,\nAchilles; ..."
}
```

Rules:

- `id`, `stable_locator`, and non-empty `body` are required; IDs and
  locators are unique within the edition.
- `body` is verbatim text from the pinned snapshot — exact typography, line
  breaks, and spelling (see the fidelity reference). The server hashes each
  body and validates every learner annotation against Unicode rune offsets
  into it.
- `ordinal` defaults to file order (1-based); set it only when authoring out
  of order. `spoiler_level` is a nonnegative integer that should not
  decrease as the text advances.
- `parent_id` may name another segment in the same edition for hierarchy
  (a chapter parenting its paragraphs); no self-parenting.
- Omit `edition_id`; the server stamps it from the publication.

## Source packet

```json
{
  "id": "homer-the-iliad-book-1-opening-packet",
  "edition_id": "homer-the-iliad-bryant-standard-ebooks",
  "title": "The Iliad, Book I: the conflict begins",
  "version": "standard-ebooks-3d6eb94-book-1-v1",
  "instructions": "Read the opening in three bounded passes. Anchor notes to exact phrases and cite the stable paragraph locator.",
  "citation_style": "Standard Ebooks Book I paragraph locator",
  "closed_book": true,
  "allowed_segment_ids": ["homer-the-iliad-book-1-p1", "..."],
  "withheld_segment_ids": []
}
```

Rules:

- `id`, `edition_id`, `title`, and `version` are required;
  `allowed_segment_ids` needs at least one segment.
- Every listed segment must exist in the edition; no segment may be both
  allowed and withheld.
- The packet is the entire text surface an activity — and its blind
  assessor — may see. `closed_book: true` declares the default posture;
  stage order still controls when each allowed segment becomes visible.
- The server computes `fingerprint` from edition, version, segment lists,
  and closed-book state.

## Reading guide

```json
{
  "id": "homer-the-iliad-book-1-opening-guide",
  "version": "standard-ebooks-3d6eb94-book-1-v1",
  "title": "The Iliad: Wrath at the beginning",
  "description": "Read the opening of Book I closely, build an interpretation of authority and refusal, then reconstruct it later from memory.",
  "work_id": "homer-the-iliad",
  "edition_id": "homer-the-iliad-bryant-standard-ebooks",
  "source_packet_id": "homer-the-iliad-book-1-opening-packet",
  "themes": ["wrath", "honor", "leadership", "epic poetry"],
  "difficulty": 1,
  "steps": [ ... ],
  "rubric": { ... }
}
```

Rules:

- `id`, `version`, and `title` are required; `work_id`, `edition_id`, and
  `source_packet_id` must identify one immutable publication within the
  bundle.
- `difficulty` is 1–5. `themes` are lowercase interest tags (the server
  normalizes, dedupes, and sorts them); recommendations match them against
  learner interests.
- Omit `activity_id`/`activity_version`: publication atomically creates the
  immutable `ActivityDefinition` as `reading:<guide-id>` at the guide's
  version.
- `course_id`, `release_id`, and `node_id` are supplied together or not at
  all. Any capability reference (`capability_targets`,
  `prerequisite_capabilities`, or a rubric criterion's `capability` +
  `capability_criterion_id`) requires that placement, must be
  release-qualified, and is validated against the live catalog only at
  publish time — offline validation defers it.
- Re-publishing a guide ID with a new `version` supersedes it for new
  attempts; recommendations use the latest version. Never repurpose an ID
  for a different journey.

## Steps

```json
{
  "id": "iliad-invocation",
  "phase": "during",
  "title": "Name the poem’s problem",
  "prompt": "Read only the invocation. Mark the phrase that most clearly tells you what the poem thinks matters.",
  "segment_ids": ["homer-the-iliad-book-1-p1"],
  "spoiler_ceiling": 0,
  "annotation_prompts": ["Which phrase frames the cause or cost of the story?"],
  "required_annotations": 1,
  "estimated_minutes": 4
}
```

Structural rules (enforced by `ReadingGuide.Prepare`):

- Phases run in order `before`, `during`, `after`, `delayed` — exactly one
  `before` first, one or more `during`, exactly one `after` second-to-last,
  exactly one `delayed` last.
- Every step: unique non-empty `id`, non-empty `title` and `prompt`,
  `estimated_minutes` 1–240. Guide total must stay within 1–480 (activity
  bound).
- `before`: no `segment_ids`, no `required_annotations`, no `assess`.
- `during`: `segment_ids` required; each must be allowed by the packet,
  appear in exactly one during step across the guide, and have
  `spoiler_level` ≤ the step's `spoiler_ceiling`. `required_annotations` (max
  50) needs at least one entry in `annotation_prompts`. Cannot `assess`.
- Every allowed packet segment must be revealed by exactly one during step.
- `after`: `assess: true`; no segments or annotation requirements. Becomes a
  reflect stage requiring an independent artifact assessed against the
  rubric with feedback sealed.
- `delayed`: `assess: true`, `delayed_hours` ≥ 24 — author ≥ 72 per
  `docs/great-works.md`; no segments or annotation requirements. Becomes a
  closed-book transfer stage requiring a fresh independent artifact (not a
  revision of the after artifact), with the earlier feedback withheld until
  it is submitted.

Annotation kinds available to learners in during steps: `marginalia`,
`question`, `claim`, `evidence`, `vocabulary`. Anchors store segment,
locator, rune offsets, and a quote hash the server recomputes — one more
reason bodies must be byte-exact.

## Rubric

```json
{
  "id": "iliad-interpretation-rubric",
  "version": "v1",
  "title": "Opening interpretation",
  "criteria": [
    {
      "id": "interpretation",
      "title": "Warranted interpretation",
      "description": "Makes a specific claim about wrath and authority, grounds it in the opening, and explains why the evidence matters.",
      "weight": 1,
      "levels": [
        {"score": 0, "label": "Summary", "description": "Retells events without a supported interpretive claim."},
        {"score": 0.5, "label": "Emerging", "description": "Makes a relevant claim with partial or weakly explained support."},
        {"score": 1, "label": "Warranted", "description": "Makes a specific claim and explains how precise evidence supports it."}
      ]
    }
  ]
}
```

Rules: rubric `id`, `version`, `title` required; at least one criterion;
criterion `id`/`title`/`description` required and unique; `weight` in
(0, 1] with all weights summing to 1 (±0.001); at least two levels per
criterion with strictly ascending scores in [0, 1] and non-empty
descriptions; `capability` and `capability_criterion_id` declared together
or not at all.

The blind assessor receives the artifact, this rubric, and the permitted
packet — nothing else. Citation IDs in artifacts must exist in the supplied
packet. Ambiguous, low-confidence, assisted, or abstaining judgments cannot
certify independent capability evidence.

## Validation and publication

```sh
python3 skills/great-works-reading-builder-claude/scripts/audit_reading_bundle.py \
  great-works/<work-id>/<work-id>.bundle.json \
  --source-text great-works/<work-id>/sources/<snapshot>.txt --strict
go run ./cmd/aris.study validate-work --file great-works/<work-id>/<work-id>.bundle.json
ARIS_STUDY_TOKEN=<token> go run ./cmd/aris.study add-work \
  --file great-works/<work-id>/<work-id>.bundle.json [--api URL] [--skip-work] [--skip-packets]
```

The Python audit mirrors the server invariants and adds fidelity, spoiler,
and provenance gates; resolve every warning for a new bundle. `validate-work`
runs the exact server publication chain offline. `add-work` re-validates and
POSTs `/admin/works`, `/admin/source-packets`, `/admin/reading-guides` in
dependency order; it needs a `content_admin` or `system_admin` bearer token
in `ARIS_STUDY_TOKEN`. Use the skip flags when the edition or packets are
already live. Publishing is not idempotent for works and editions — an
existing edition means you ship guides with `--skip-work --skip-packets`, or
a new edition version if the text itself changed.
