---
name: convert-course-graphs
description: Convert pre-v3 aris.study course JSON or a manifest-managed course catalog to the mandatory capability-first v3 graph contract with release-qualified capabilities, authored evidence contracts, capability edges, and explicit activities. Use when a graph lacks schema_version 3, when a catalog must be migrated after the graph-contract cutover, or when validating that converted graph, source-map, manifest, and hash metadata are current. Do not add a runtime adapter or dual-read path.
---

# Convert Course Graphs

Convert obsolete authored files once, then let the normal runtime reject them. The bundled script is the only repository code that understands pre-v3 node-edge graph shapes.

## Non-negotiable boundary

- Never change `pkg/arisstudy` to decode, default, synthesize, or serve an old graph.
- Never add aliases, optional schema fallbacks, feature flags, or a second graph model.
- Preserve lesson, knowledge-point, problem, edge, media, and source-map content. The conversion adds release-qualified contract data; it does not rewrite teaching content.
- Treat the conversion as a breaking alpha migration. Replace or reset alpha data deliberately instead of carrying compatibility code.
- Commit each graph together with its source map and catalog-manifest hashes.

## Convert a manifest-managed catalog

Inspect the worktree and target manifest first. Preserve unrelated changes. Then run:

```sh
python3 skills/convert-course-graphs/scripts/convert_course_graphs.py \
  --catalog course-graphs
```

The command converts every release declared by `catalog-manifest.json`, preserves the v2 source-map contract, changes the manifest to schema v4, changes obsolete `grandfathered` quality status to `alpha`, and recomputes graph, source-map, and graph-declared media SHA-256 fields.

Confirm idempotence immediately:

```sh
python3 skills/convert-course-graphs/scripts/convert_course_graphs.py \
  --catalog course-graphs --check
```

`--check` exits nonzero if any file still needs conversion and never writes.

## Convert one graph

Supply the immutable release identity explicitly:

```sh
python3 skills/convert-course-graphs/scripts/convert_course_graphs.py \
  --graph path/to/course.json \
  --release-id course-id@0 \
  --source-map path/to/course.source-map.json
```

Add `--output path/to/converted.json` to preserve the input graph. Without `--output`, the graph is replaced atomically. A supplied source map is updated in place; omit it only for an unmanifested graph with no sidecar.

## Verify the result

Run all applicable checks after conversion:

```sh
python3 -m unittest skills/convert-course-graphs/scripts/test_convert_course_graphs.py
python3 scripts/verify_catalog.py --courses course-graphs
GOCACHE=/tmp/aris-study-go-cache go test ./...
GOCACHE=/tmp/aris-study-go-cache go vet ./...
```

For a single graph, also run:

```sh
go run ./cmd/aris.study validate-course --file path/to/course.json
```

If validation fails, repair the emitted v3 data or the original content. Do not make the runtime more permissive.

## Report the migration

Report the converted graph and source-map count, release IDs, manifest/hash changes, verification commands, and any content-quality exceptions that remain. State explicitly that old graph files are rejected by the runtime.
