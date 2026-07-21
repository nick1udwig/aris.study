---
name: great-works-reading-builder-claude
description: Transform open-source great works — literature, history, philosophy — into aris.study Great Works reading bundles: immutable works, editions, verbatim source segments, source packets, and staged reading guides. Use when converting a public-domain text (Standard Ebooks, Project Gutenberg, Wikisource, Perseus) into guided reading with before/during/after/delayed steps, anchored annotation prompts, blind-assessable rubrics, and delayed closed-book retrieval; when extending a published work with new packets or guides; or when validating and publishing great-works/ bundle JSON. This is guided reading, not course authoring — for lesson/problem course graphs use agent-first-course-graph-builder-claude.
---

# Great Works Reading Builder (Claude)

Author the journey; never the text.

A course author teaches in their own voice and proves every claim afterward.
A reading guide author does the opposite with the text and the same thing with
everything around it. The work itself is immutable evidence: segments are
verbatim quotations from a pinned edition, and inventing, trimming,
modernizing, or "fixing" even one character is corruption, not authoring. The
design freedom — and the entire value you add — lives in the journey around
the text: why the learner reads, what they read next, what they must notice,
what artifact proves they read well, and what they can reconstruct days later
without the book.

Require all of these outcomes:

1. Rights are vetted and recorded before any text is carved; a restricted
   edition never reaches a learner route.
2. Every segment body is verbatim text from one pinned source snapshot, with a
   stable locator drawn from the edition's own structure.
3. The guide is designed from an interpretive destination — a concrete
   artifact the finishing reader can produce — never from the book's table of
   contents walked front to back.
4. Every protocol invariant holds: one before step, one or more during steps
   that reveal each allowed segment exactly once within its spoiler ceiling,
   one assessed after step, one assessed closed-book delayed step of at least
   72 hours (the server floor is 24; the product design says 72).
5. The rubric is blind-assessable: a judge holding only the artifact, the
   rubric, and the permitted source packet can score it.
6. The output is a valid reading bundle under `great-works/`, passing the
   Python audit and the Go validator, publishable with `add-work`.

## Required references

Read before authoring:

- [reading-bundle-schema.md](references/reading-bundle-schema.md) — the bundle
  JSON shapes, every server-side validation rule, and the validate/publish
  commands.
- [source-fidelity-and-rights.md](references/source-fidelity-and-rights.md) —
  provenance vetting, rights recording, snapshot pinning, verbatim
  segmentation, locators, and spoiler levels.
- [guided-reading-design.md](references/guided-reading-design.md) — the
  before/during/after/delayed cycle, prompt and annotation craft, rubric
  design, difficulty, themes, and the recommendation surface.

## The two fidelities

Hold these apart at all times:

**Text fidelity is absolute.** Segments quote the pinned edition exactly:
its punctuation, its typography (curly quotes, em dashes), its line breaks,
its spelling. Never paraphrase, abridge silently, normalize, or translate.
If a passage is too long, split it into more segments; never elide inside
one. The server hashes every segment and the Reading Room validates learner
annotations against those exact bytes — edited text breaks anchoring for
every future reader.

**Journey authorship is yours.** Purposes, prompts, annotation questions,
artifact tasks, transfer cases, rubric anchors, themes, and difficulty are
authored in your own voice for this learner, exactly as a great seminar
leader would write them. Do not outsource them to the book's chapter
summaries or an introduction's talking points.

## Phase 0 — Provenance and rights gate

No text enters the repository until this passes.

1. Identify the work, the specific edition or translation, and its upstream
   source. Prefer sources with clean provenance: Standard Ebooks, Project
   Gutenberg, Wikisource, Perseus.
2. Determine rights for the *edition*, not the work: a 3,000-year-old poem in
   a 1950s translation is likely still in copyright, while its 1870s
   translation is public domain. Record `rights` plus a `rights_note` stating
   the basis for the claim, and stop to escalate anything unclear rather than
   publishing it.
3. Pin the snapshot: record `source_url` and encode the exact revision
   (commit hash, release tag, or retrieval date) in the edition `version`.
   Save the plain-text snapshot you carved from under the work's `sources/`
   directory when licensing permits, so the fidelity audit is reproducible.

## Phase 1 — Design the reading journey

Design before carving. Write the result to
`great-works/<work-id>/<guide-id>.journey-draft.md` before authoring any
segment, and log every post-draft change with its reason.

1. **Declare the reader contract.** Who is this reader, why this work now,
   what prior reading or knowledge is assumed, how many minutes per sitting,
   and the one-sentence promise naming what this guided reading gives them
   that unguided reading would not.
2. **Fix the interpretive destination.** One concrete artifact the finishing
   reader produces: a warranted interpretation, a reconstructed argument, a
   comparison grounded in cited passages. "Appreciates the poem" is not a
   destination; "explains, citing at least two locators, how the opening
   binds wrath to authority" is. Then fix the delayed transfer: what pattern
   from this reading must survive 72+ hours and apply to a fresh case?
3. **Choose the reading span and its arc.** Which bounded stretch of text
   serves the destination, where the reveals fall, and what question drives
   each reveal. The arc is dramatic and interpretive — prediction, evidence,
   revision, consequence — not "chapter one, then chapter two." Plan the
   spoiler staging: what must a reader not know before each reveal?
4. **Anticipate weak readings.** Two or three plausible failure modes —
   summary instead of claim, quotation without warrant, theme imported from
   reputation rather than text. These become the rubric's lower anchors and
   the annotation prompts' targets.
5. **Set themes and difficulty honestly.** Themes are lowercase interest
   tags the recommender matches against learner interests; difficulty (1–5)
   gates challenge fit, not prestige.

## Phase 2 — Carve the immutable text

1. Extract the reading span from the pinned snapshot. Segment it into
   bounded reveals serving the Phase 1 arc — typically one to three
   paragraphs or a coherent verse passage each; substantial enough to reward
   annotation, small enough to read in one attentive pass.
2. Give every segment a `stable_locator` from the edition's own structure
   (`book-1.p-4-5`, `ch-3.para-12`, `act-2.sc-1.l-33-60`) and a
   `spoiler_level` that only rises with narrative disclosure.
3. Run the fidelity gate: every body must be a verbatim substring of the
   snapshot. `audit_reading_bundle.py --source-text` enforces this and
   distinguishes real paraphrase from typography drift (quotes, dashes,
   whitespace) — fix drift by re-copying the source, never by editing toward
   your memory of it.

## Phase 3 — Author packets and guides

1. **Source packets** scope exactly what an activity may quote: allowed
   segments, reading instructions, and the citation style naming the locator
   scheme. The server — not the model — enforces this boundary, so a packet
   is the whole of what the blind assessor will ever see of the text.
2. **Reading guides** stage the journey under the protocol: one before step
   (purpose and prediction; no text, no annotations, no assessment), during
   steps that each reveal fresh allowed segments within their spoiler
   ceiling and demand anchored annotations with real prompts, one after step
   producing the destination artifact with citations, and one delayed step
   (72+ hours) demanding closed-book reconstruction and transfer.
3. Write prompts that never leak later text: a before or during prompt must
   be answerable — and spoiler-safe — given only what is revealed so far.
   Keep titles, descriptions, and themes spoiler-safe too; catalog search
   indexes metadata, never source bodies, and metadata must honor that.
4. Build the rubric from Phase 1's weak readings: each criterion has 2+
   anchored levels with descriptions a blind assessor can apply to the
   artifact plus packet alone, weights summing to 1. Never write a level
   that requires knowing the learner, the chat, or text outside the packet.
5. Leave `course_id`, `release_id`, `node_id`, and capability references
   empty unless the guide certifies capability evidence inside an existing
   course; then supply all placement fields together and expect the server
   to re-validate them against the live catalog at publish time.

## Audits before shipping

1. **Reader cold-walk.** Walk the guide as the learner, stage by stage, with
   only what each stage reveals. The before step must intrigue without
   spoiling; every annotation prompt must be answerable from the segments
   revealed at that step; the after artifact must be producible from revealed
   text plus the learner's own annotations; the delayed prompt must be
   answerable from memory alone.
2. **Fidelity audit.** Re-run the audit script with every `--source-text`
   snapshot; zero tolerance for non-verbatim bodies.
3. **Spoiler audit.** Check segments *and prose*: locators, titles, prompts,
   and descriptions must not disclose beyond their stage's ceiling.
4. **Blind-assessment audit.** Score two imagined artifacts — one summary,
   one warranted interpretation — using only artifact, rubric, and packet.
   If the rubric cannot separate them, rewrite the anchors.
5. **Journey-shape audit.** Compare the guide's staging against the book's
   own divisions. Chapter boundaries may coincide with reveals only where
   the arc justifies them; kill any step that exists because a chapter
   exists.

## Output and validation

Emit the bundle as `great-works/<work-id>/<work-id>.bundle.json` (stable
lowercase-hyphen IDs; see the schema reference for layout and versioning),
then run:

```sh
python3 skills/great-works-reading-builder-claude/scripts/audit_reading_bundle.py \
  great-works/<work-id>/<work-id>.bundle.json \
  --source-text great-works/<work-id>/sources/<snapshot>.txt --strict
go run ./cmd/aris.study validate-work --file great-works/<work-id>/<work-id>.bundle.json
```

Publish with a `content_admin` or `system_admin` token:

```sh
ARIS_STUDY_TOKEN=<token> go run ./cmd/aris.study add-work --file great-works/<work-id>/<work-id>.bundle.json
```

Report: the reader contract and promise, the interpretive destination and
delayed transfer, the frozen journey draft and every post-freeze change with
its reason, the rights determination and pinned snapshot, segment count and
spoiler staging, rubric anchors, validation results, and remaining
uncertainty. Never call a bundle complete while any segment lacks a verified
verbatim match or the rights determination is unresolved.

## Extending a published work

Editions are immutable: changing or adding segment text means a new edition
ID and version, republished in full. New guides or packets against an
already-published edition keep the existing `work_publication` in the bundle,
bump each new guide's `version`, and publish with
`add-work --skip-work --skip-packets` (drop `--skip-packets` when packets are
new too). Never repurpose a published guide ID for a different journey —
learner attempts and delayed-retrieval gates key on it; revise the same
journey by bumping its `version`.
