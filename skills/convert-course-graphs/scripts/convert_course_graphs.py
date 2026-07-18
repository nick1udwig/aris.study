#!/usr/bin/env python3
"""Convert obsolete Aristutor course graphs to the mandatory v2 contract."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import pathlib
import stat
import sys
import tempfile
from dataclasses import dataclass
from typing import Any, Sequence


COURSE_SCHEMA_VERSION = 2
SOURCE_MAP_SCHEMA_VERSION = 2
CATALOG_SCHEMA_VERSION = 2
OLD_COURSE_SCHEMA_VERSIONS = {None, 0, 1}
OLD_CATALOG_SCHEMA_VERSIONS = {1}


class ConversionError(ValueError):
    """The input is unsafe or cannot be converted deterministically."""


@dataclass(frozen=True)
class PlannedWrite:
    path: pathlib.Path
    data: dict[str, Any]

    @property
    def encoded(self) -> bytes:
        return (json.dumps(self.data, ensure_ascii=False, indent=2) + "\n").encode()

    @property
    def changed(self) -> bool:
        return not self.path.exists() or self.path.read_bytes() != self.encoded


def load_object(path: pathlib.Path) -> dict[str, Any]:
    try:
        value = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise ConversionError(f"cannot read JSON {path}: {exc}") from exc
    if not isinstance(value, dict):
        raise ConversionError(f"{path}: top-level JSON value must be an object")
    return value


def sha256_bytes(value: bytes) -> str:
    return hashlib.sha256(value).hexdigest()


def qualified_ref(course_id: str, release_id: str, capability_id: str) -> dict[str, str]:
    return {
        "course_id": course_id,
        "release_id": release_id,
        "capability_id": capability_id,
    }


def capability_for(
    course_id: str, release_id: str, node: dict[str, Any], knowledge_point: dict[str, Any]
) -> dict[str, Any]:
    return {
        "ref": qualified_ref(course_id, release_id, required_text(knowledge_point, "id")),
        "type": "knowledge_point",
        "title": required_text(knowledge_point, "title"),
        "rollup_node": {"course_id": course_id, "node_id": required_text(node, "id")},
    }


def lesson_activity_for(
    course_id: str, release_id: str, node: dict[str, Any]
) -> dict[str, Any]:
    node_id = required_text(node, "id")
    title = required_text(node, "title")
    points = required_list(node, "knowledge_points")
    targets: list[dict[str, str]] = []
    minutes = 2
    for point in points:
        if not isinstance(point, dict):
            raise ConversionError(f"node {node_id!r}: knowledge points must be objects")
        targets.append(qualified_ref(course_id, release_id, required_text(point, "id")))
        problems = point.get("problems", [])
        if not isinstance(problems, list):
            raise ConversionError(
                f"knowledge point {point.get('id')!r}: problems must be a list"
            )
        minutes += 2 + len(problems) * 2
    activity: dict[str, Any] = {
        "id": f"lesson:{course_id}:{node_id}",
        "version": release_id,
        "kind": "lesson",
        "title": title,
    }
    summary = node.get("summary")
    if isinstance(summary, str) and summary.strip():
        activity["instructions"] = summary
    activity.update(
        {
            "course_id": course_id,
            "release_id": release_id,
            "node_id": node_id,
            "capability_targets": targets,
            "stages": [
                {
                    "id": "practice",
                    "kind": "attempt",
                    "title": title,
                    "estimated_minutes": minutes,
                    "novelty": "acquisition",
                    "required": True,
                }
            ],
            "support": {
                "max_assistance_level": 3,
                "allowed_kinds": ["hint", "explanation", "example"],
            },
            "estimated_minutes": minutes,
        }
    )
    return activity


def required_text(value: dict[str, Any], key: str) -> str:
    item = value.get(key)
    if not isinstance(item, str) or not item.strip():
        raise ConversionError(f"{key} must be a non-empty string")
    return item


def required_list(value: dict[str, Any], key: str) -> list[Any]:
    item = value.get(key)
    if not isinstance(item, list):
        raise ConversionError(f"{key} must be a list")
    return item


def generated_contract(graph: dict[str, Any], release_id: str) -> tuple[list[Any], list[Any]]:
    course_id = required_text(graph, "id")
    nodes = required_list(graph, "nodes")
    capabilities: list[dict[str, Any]] = []
    activities: list[dict[str, Any]] = []
    seen_points: set[str] = set()
    seen_nodes: set[str] = set()
    for node in nodes:
        if not isinstance(node, dict):
            raise ConversionError("course nodes must be objects")
        node_id = required_text(node, "id")
        if node_id in seen_nodes:
            raise ConversionError(f"duplicate node id {node_id!r}")
        seen_nodes.add(node_id)
        for point in required_list(node, "knowledge_points"):
            if not isinstance(point, dict):
                raise ConversionError(f"node {node_id!r}: knowledge points must be objects")
            point_id = required_text(point, "id")
            if point_id in seen_points:
                raise ConversionError(f"duplicate knowledge-point id {point_id!r}")
            seen_points.add(point_id)
            capabilities.append(capability_for(course_id, release_id, node, point))
        activities.append(lesson_activity_for(course_id, release_id, node))
    return capabilities, activities


def convert_graph(graph: dict[str, Any], release_id: str) -> dict[str, Any]:
    if not release_id.strip():
        raise ConversionError("release id must be a non-empty string")
    version = graph.get("schema_version")
    if version == COURSE_SCHEMA_VERSION:
        validate_current_graph(graph, release_id)
        return graph
    if version not in OLD_COURSE_SCHEMA_VERSIONS:
        raise ConversionError(f"unsupported input course schema version {version!r}")
    if "capabilities" in graph or "activities" in graph or "release_id" in graph:
        raise ConversionError("partially converted graph; remove ambiguous contract fields or repair v2 explicitly")

    capabilities, activities = generated_contract(graph, release_id)
    result: dict[str, Any] = {"schema_version": COURSE_SCHEMA_VERSION}
    for key, value in graph.items():
        if key == "schema_version":
            continue
        result[key] = value
        if key == "id":
            result["release_id"] = release_id
    if "release_id" not in result:
        raise ConversionError("course id is required")
    rebuilt: dict[str, Any] = {}
    for key, value in result.items():
        if key == "nodes":
            rebuilt["capabilities"] = capabilities
            rebuilt["activities"] = activities
        rebuilt[key] = value
    if "nodes" not in result:
        raise ConversionError("nodes must be present")
    validate_current_graph(rebuilt, release_id)
    return rebuilt


def validate_current_graph(graph: dict[str, Any], release_id: str) -> None:
    if graph.get("schema_version") != COURSE_SCHEMA_VERSION:
        raise ConversionError(f"course schema_version must be {COURSE_SCHEMA_VERSION}")
    course_id = required_text(graph, "id")
    if graph.get("release_id") != release_id:
        raise ConversionError(
            f"course {course_id!r}: release_id is {graph.get('release_id')!r}, want {release_id!r}"
        )
    capabilities, lessons = generated_contract(graph, release_id)
    if graph.get("capabilities") != capabilities:
        raise ConversionError(f"course {course_id!r}: explicit capabilities do not match knowledge points")
    activities = required_list(graph, "activities")
    if any(not isinstance(item, dict) for item in activities):
        raise ConversionError(f"course {course_id!r}: activities must be objects")
    expected_lessons = {item["node_id"]: item for item in lessons}
    seen_lessons: set[str] = set()
    for item in activities:
        if item.get("kind") != "lesson":
            continue
        node_id = item.get("node_id")
        expected = expected_lessons.get(node_id)
        if expected is None:
            raise ConversionError(
                f"course {course_id!r}: lesson activity names unknown node {node_id!r}"
            )
        if node_id in seen_lessons:
            raise ConversionError(
                f"course {course_id!r}: duplicate lesson activity for node {node_id!r}"
            )
        seen_lessons.add(node_id)
        for key in ("id", "version", "course_id", "release_id", "node_id"):
            if item.get(key) != expected.get(key):
                raise ConversionError(
                    f"course {course_id!r}: lesson activity {key} mismatch for node {node_id!r}"
                )
        targets = item.get("capability_targets")
        if not isinstance(targets, list) or sorted(targets, key=str) != sorted(
            expected["capability_targets"], key=str
        ):
            raise ConversionError(
                f"course {course_id!r}: lesson activity targets mismatch for node {node_id!r}"
            )
    missing = sorted(set(expected_lessons) - seen_lessons)
    if missing:
        raise ConversionError(
            f"course {course_id!r}: missing lesson activities for nodes {missing}"
        )


def convert_source_map(
    source_map: dict[str, Any], course_id: str, release_id: str
) -> dict[str, Any]:
    version = source_map.get("schema_version")
    if version == SOURCE_MAP_SCHEMA_VERSION:
        if source_map.get("course_id") != course_id or source_map.get("release_id") != release_id:
            raise ConversionError("source-map course_id or release_id does not match its release")
        return source_map
    if version not in {None, 0, 1}:
        raise ConversionError(f"unsupported input source-map schema version {version!r}")
    if source_map.get("course_id") != course_id:
        raise ConversionError("source-map course_id does not match its release")
    if "release_id" in source_map:
        raise ConversionError("partially converted source map; repair v2 explicitly")
    result: dict[str, Any] = {
        "schema_version": SOURCE_MAP_SCHEMA_VERSION,
        "course_id": course_id,
        "release_id": release_id,
    }
    for key, value in source_map.items():
        if key not in {"schema_version", "course_id", "release_id"}:
            result[key] = value
    return result


def confined(catalog: pathlib.Path, relative: str) -> pathlib.Path:
    path_value = pathlib.Path(relative)
    if path_value.is_absolute():
        raise ConversionError(f"manifest path must be relative: {relative}")
    root = catalog.resolve(strict=True)
    candidate = (root / path_value).resolve(strict=True)
    try:
        candidate.relative_to(root)
    except ValueError as exc:
        raise ConversionError(f"manifest path escapes catalog root: {relative}") from exc
    return candidate


def plan_catalog(catalog: pathlib.Path) -> list[PlannedWrite]:
    manifest_path = catalog / "catalog-manifest.json"
    manifest = load_object(manifest_path)
    version = manifest.get("schema_version")
    if version not in OLD_CATALOG_SCHEMA_VERSIONS | {CATALOG_SCHEMA_VERSION}:
        raise ConversionError(f"unsupported input catalog schema version {version!r}")
    releases = required_list(manifest, "releases")
    writes: list[PlannedWrite] = []
    converted_releases: list[dict[str, Any]] = []
    for release in releases:
        if not isinstance(release, dict):
            raise ConversionError("catalog releases must be objects")
        course_id = required_text(release, "course_id")
        release_id = required_text(release, "release_id")
        graph_path = confined(catalog, required_text(release, "graph_path"))
        source_path = confined(catalog, required_text(release, "source_map_path"))
        converted_graph = convert_graph(load_object(graph_path), release_id)
        if converted_graph.get("id") != course_id:
            raise ConversionError(f"release {release_id!r}: graph course id mismatch")
        converted_source = convert_source_map(load_object(source_path), course_id, release_id)
        graph_write = PlannedWrite(graph_path, converted_graph)
        source_write = PlannedWrite(source_path, converted_source)
        writes.extend((graph_write, source_write))
        converted_release = dict(release)
        if converted_release.get("status") == "grandfathered":
            converted_release["status"] = "alpha"
        converted_release["graph_sha256"] = sha256_bytes(graph_write.encoded)
        converted_release["source_map_sha256"] = sha256_bytes(source_write.encoded)
        converted_releases.append(converted_release)
    converted_manifest = dict(manifest)
    converted_manifest["schema_version"] = CATALOG_SCHEMA_VERSION
    converted_manifest["releases"] = converted_releases
    writes.append(PlannedWrite(manifest_path, converted_manifest))
    return writes


def write_atomic(write: PlannedWrite) -> None:
    mode = stat.S_IMODE(write.path.stat().st_mode) if write.path.exists() else 0o644
    descriptor, temporary = tempfile.mkstemp(prefix=f".{write.path.name}.", dir=write.path.parent)
    try:
        with os.fdopen(descriptor, "wb") as handle:
            handle.write(write.encoded)
            handle.flush()
            os.fsync(handle.fileno())
        os.chmod(temporary, mode)
        os.replace(temporary, write.path)
    except BaseException:
        try:
            os.unlink(temporary)
        except FileNotFoundError:
            pass
        raise


def execute(writes: list[PlannedWrite], check: bool) -> int:
    changed = [write for write in writes if write.changed]
    for write in writes:
        print(f"{'needs conversion' if write.changed else 'current':16} {write.path}")
    if check:
        if changed:
            print(f"ERROR {len(changed)} file(s) require conversion", file=sys.stderr)
            return 1
        return 0
    for write in changed:
        write_atomic(write)
    print(f"converted {len(changed)} file(s)")
    return 0


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    target = parser.add_mutually_exclusive_group(required=True)
    target.add_argument("--catalog", type=pathlib.Path)
    target.add_argument("--graph", type=pathlib.Path)
    parser.add_argument("--release-id")
    parser.add_argument("--source-map", type=pathlib.Path)
    parser.add_argument("--output", type=pathlib.Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args(argv)
    if args.catalog and (args.release_id or args.source_map or args.output):
        parser.error("--release-id, --source-map, and --output are single-graph options")
    if args.graph and not args.release_id:
        parser.error("--release-id is required with --graph")
    if args.check and args.output:
        parser.error("--output cannot be combined with --check")
    return args


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    try:
        if args.catalog:
            writes = plan_catalog(args.catalog.resolve(strict=True))
        else:
            graph_path = args.graph.resolve(strict=True)
            converted = convert_graph(load_object(graph_path), args.release_id)
            writes = [PlannedWrite(args.output.resolve() if args.output else graph_path, converted)]
            if args.source_map:
                source_path = args.source_map.resolve(strict=True)
                writes.append(
                    PlannedWrite(
                        source_path,
                        convert_source_map(
                            load_object(source_path), required_text(converted, "id"), args.release_id
                        ),
                    )
                )
        return execute(writes, args.check)
    except (ConversionError, OSError) as exc:
        print(f"course graph conversion failed: {exc}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
