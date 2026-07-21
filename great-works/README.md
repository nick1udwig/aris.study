# Great Works reading bundles

This directory holds the authored content for the Great Works reading
experience described in `docs/great-works.md`: immutable works, editions,
verbatim source segments, source packets, and reading guides.

Each work lives in its own directory named by work ID and contains one or more
bundle files:

```
great-works/
  <work-id>/
    <work-id>.bundle.json          one edition + its packets and guides
    <work-id>.journey-draft.md     the frozen reading-journey design (audit trail)
    sources/                       optional pinned plain-text source snapshots
```

A bundle file is a `ReadingBundle`: one `work_publication` (work, edition,
ordered segments), the `source_packets` scoped to that edition, and the
`reading_guides` built on those packets. The server recomputes every content
hash, fingerprint, and timestamp at publish time, so bundle files carry only
authored fields.

## Authoring

Use the `great-works-reading-builder-claude` skill in `skills/`. It
operationalizes the whole transformation: rights vetting, reading-journey
design, verbatim segmentation, packet and guide authoring, and validation.
Segment bodies must be verbatim text from the pinned edition — never
paraphrase, correct, or modernize the source.

## Validation

```sh
python3 skills/great-works-reading-builder-claude/scripts/audit_reading_bundle.py \
  great-works/<work-id>/<work-id>.bundle.json --strict
go run ./cmd/aris.study validate-work --file great-works/<work-id>/<work-id>.bundle.json
```

The Go command runs the exact server-side publication chain offline
(`WorkPublication.Prepare`, `SourcePacket.Prepare`, `ReadingGuide.Prepare`,
activity validation). The Python audit adds the quality gates the server
cannot check: source fidelity against pinned snapshots, spoiler discipline,
prompt and rubric craft.

## Publishing

On server startup, `serve` discovers every `*.bundle.json` recursively under
the `--great-works` directory (default `great-works/`) and idempotently makes
its work, source packets, and guides available. This is the normal path for
checked-in content; it keeps `example-iliad` and `homer-the-iliad` available
together. Use `--great-works ''` to disable discovery.

`add-work` is the explicit publication path for a running remote backend or
for content that is not mounted in its configured Great Works directory.

Publishing needs a running backend and a `content_admin` or `system_admin`
bearer token:

```sh
ARIS_STUDY_TOKEN=<token> go run ./cmd/aris.study add-work \
  --file great-works/<work-id>/<work-id>.bundle.json [--api URL]
```

`add-work` re-validates, then POSTs `/admin/works`, `/admin/source-packets`,
and `/admin/reading-guides` in dependency order. Editions are immutable: to
change segment text, publish a new edition ID and version. To ship only new or
revised guides against an already-published edition, bump each guide's
`version` and run with `--skip-work --skip-packets`.

## The worked example

`example-iliad/` mirrors the built-in example library
(`pkg/arisstudy/example_library.go`) that the server installs at startup —
publishing it again is unnecessary. A test keeps the file and the compiled
example identical; regenerate after changing the Go example with:

```sh
UPDATE_GREAT_WORKS_EXAMPLE=1 go test ./pkg/arisstudy -run TestGreatWorksIliadBundleMatchesCompiledExample
```
