# Source Fidelity and Rights

The Great Works product serves immutable, rights-cleared text whose exact
bytes the server hashes and defends. This reference governs how open-source
text enters a bundle.

## Rights vetting

Vet the *edition*, not the work. The underlying work being ancient proves
nothing about a translation, critical apparatus, introduction, or footnotes,
each of which carries its own copyright.

- **Preferred sources.** Standard Ebooks (public-domain transcriptions,
  contributions CC0), Project Gutenberg (verify each ebook's license line),
  Wikisource (check the work's license template), Perseus Digital Library
  (check per-text licenses). For all: confirm the translator's publication
  date and the source's own rights statement.
- **Record the determination.** `rights` takes `public_domain`, `licensed`,
  `rights_cleared`, or `restricted`; `rights_note` states the basis in one
  or two sentences ("Bryant translation published 1870, US public domain;
  Standard Ebooks contributions dedicated CC0 1.0"). An empty rights note is
  an audit warning because an unrecorded determination cannot be reviewed.
- **When unclear, stop.** Mark nothing `rights_cleared` on hope. Escalate to
  the user with what you found; `restricted` exists only to stage text that
  must not reach learners and cannot ship in a bundle with guides.
- Exclude source-side front matter that carries separate rights (modern
  introductions, translator prefaces under copyright) from segments
  entirely.

## Pinning the snapshot

Fidelity is only auditable against a fixed target.

1. Choose one upstream revision: a git commit (Standard Ebooks), a release
   file with checksum, or a dated retrieval.
2. Encode it in the edition `version` (for example
   `standard-ebooks-3d6eb94-book-1-v1`) and set `source_url` to the
   upstream location.
3. Save the plain-text snapshot you carve from as
   `great-works/<work-id>/sources/<name>.txt` when the license permits
   redistribution, and pass it to the audit script with `--source-text`.
   Derive plain text deterministically (for example from the source EPUB or
   HTML with a stated tool) and note the derivation in the journey draft.

## Verbatim segmentation

Every segment body is a quotation, and the standard is byte-exactness.

- Copy the source's typography: curly quotes (’ “ ”), em dashes, ellipses,
  accents, and archaic spellings. The audit script distinguishes "not in the
  source" from "matches only after normalizing quotes/dashes/whitespace";
  both are failures, and the fix is always re-copying the source — never
  editing toward memory.
- Preserve the source's line breaks inside verse; for prose, keep the
  paragraph's internal lines as the snapshot has them.
- Never elide within a segment. If only parts of a passage matter, split
  into multiple segments with honest locators; a reader must never see a
  silently shortened "quotation".
- Never mix editions. One bundle, one edition, one snapshot; a better
  translation is a new edition ID.
- Text is served as-is to the Reading Room, where learners anchor
  annotations by Unicode rune offsets and the server recomputes quote
  hashes. Any post-publication edit orphans annotations, which is why
  editions are immutable and text changes require a new edition.

## Stable locators

`stable_locator` is the citation surface learners quote in artifacts and the
blind assessor checks against the packet.

- Derive locators from the edition's own structure: `book-1.p-1`,
  `ch-3.para-12`, `act-2.sc-1.l-33-60`, `letter-14`. Use ranges
  (`book-1.p-4-5`) when a segment spans units.
- Locators are stable identifiers, not prose: lowercase, digits, hyphens,
  dots; unique within the edition; meaningful against any printing of the
  edition, not against your segmentation choices.
- Name the scheme in the packet's `citation_style` so learners know exactly
  what to cite.

## Spoiler levels

`spoiler_level` orders narrative disclosure; step `spoiler_ceiling` gates it.

- Level 0 is what a reader may know before starting (invocations, openings,
  premise). Raise the level at each disclosure a reader would regret
  learning early; equal levels are fine for segments revealing equally much.
- Levels should not decrease with reading order — the audit warns on
  regressions.
- Spoilers live in prose too: segment titles, step prompts, guide
  descriptions, and themes must not reveal beyond their stage. "Agamemnon
  refuses" as a segment title is acceptable only because its segment carries
  the refusal itself; the before step's prompt must not mention it.
