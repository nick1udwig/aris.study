# ADR 0002: Immutable, manifest-managed content publication

Status: accepted

`course-graphs/catalog-manifest.json` is the normative runtime catalog. It
declares each release, graph and source-map SHA-256, publication status,
quality policy, and canonical authoring workflow.

`skills/course-graph-builder` is the only normative builder. The other
checked-in builders are comparison artifacts and must not define publication
policy.

A `published` release passes the strict canonical audit and has no
exceptions. A legacy release may be `grandfathered` only with one or more
tracked `content-debt:` identifiers. Changing graph or source-map bytes
requires a new release and an explicit alias or evidence migration; managed
catalogs reject in-place `SaveCourse` writes.

The publication gate verifies manifest coverage, confined paths, hashes,
course IDs, catalog graph validity, and strict authoring quality for every
published release.
