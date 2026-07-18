# ADR 0002: Immutable, manifest-managed content publication

Status: accepted

`course-graphs/catalog-manifest.json` is the normative runtime catalog. It
declares each release, graph and source-map SHA-256, publication status,
quality policy, and canonical authoring workflow.

`skills/course-graph-builder` is the only normative builder. The other
checked-in builders are comparison artifacts and must not define publication
policy.

A `published` release passes the strict canonical audit and has no exceptions.
An `alpha` release may carry one or more tracked `content-debt:` identifiers.
Changing graph or source-map bytes requires a new release; managed catalogs
reject in-place `SaveCourse` writes.

The runtime accepts only course graph schema v2, source-map schema v2, and
catalog-manifest schema v2. It has no old-schema decoder or activity adapter.
Pre-v2 authored files are one-time inputs to
`skills/convert-course-graphs`, never runtime content.

The publication gate verifies manifest coverage, confined paths, hashes,
course IDs, catalog graph validity, and strict authoring quality for every
published release.
