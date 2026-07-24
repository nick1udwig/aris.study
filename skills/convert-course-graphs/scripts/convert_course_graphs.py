#!/usr/bin/env python3
"""Convert obsolete aris.study course graphs to the capability-first v3 contract."""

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


COURSE_SCHEMA_VERSION = 3
SOURCE_MAP_SCHEMA_VERSION = 2
CATALOG_SCHEMA_VERSION = 4
OLD_COURSE_SCHEMA_VERSIONS = {None, 0, 1, 2}
OLD_CATALOG_SCHEMA_VERSIONS = {1, 2, 3}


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


def ref_key(reference: dict[str, Any]) -> tuple[str, str, str]:
    return (
        required_text(reference, "course_id"),
        required_text(reference, "release_id"),
        required_text(reference, "capability_id"),
    )


def capability_criteria_index(
    graph: dict[str, Any], release_id: str
) -> dict[tuple[str, str, str], list[str]]:
    if graph.get("schema_version") == COURSE_SCHEMA_VERSION:
        capabilities = required_list(graph, "capabilities")
    else:
        capabilities, _ = generated_contract(graph, release_id)
    result: dict[tuple[str, str, str], list[str]] = {}
    for capability in capabilities:
        if not isinstance(capability, dict) or not isinstance(capability.get("ref"), dict):
            raise ConversionError("capabilities must contain qualified refs")
        criteria = capability.get("criteria")
        if not isinstance(criteria, list) or not criteria:
            raise ConversionError("capabilities require authored criteria")
        result[ref_key(capability["ref"])] = [required_text(item, "id") for item in criteria]
    return result


def inferred_criterion_mappings(
    source: dict[str, Any],
    target: dict[str, Any],
    criteria_index: dict[tuple[str, str, str], list[str]],
) -> list[dict[str, str]]:
    source_ids = set(criteria_index.get(ref_key(source), []))
    target_ids = criteria_index.get(ref_key(target), [])
    if not target_ids or any(criterion not in source_ids for criterion in target_ids):
        raise ConversionError(
            "cannot infer encompassing criterion mapping; author it explicitly"
        )
    return [
        {"from_criterion": criterion, "to_criterion": criterion}
        for criterion in target_ids
    ]


def capability_for(
    course_id: str, release_id: str, node: dict[str, Any], knowledge_point: dict[str, Any]
) -> dict[str, Any]:
    problems = knowledge_point.get("problems", [])
    if not isinstance(problems, list):
        raise ConversionError(
            f"knowledge point {knowledge_point.get('id')!r}: problems must be a list"
        )
    acquisition_cases = sum(
        1 for problem in problems
        if isinstance(problem, dict) and not bool(problem.get("reserved_for_review", False))
    )
    return {
        "ref": qualified_ref(course_id, release_id, required_text(knowledge_point, "id")),
        "type": "knowledge_point",
        "title": required_text(knowledge_point, "title"),
        "description": required_text(knowledge_point, "title"),
        "rollup_node": {"course_id": course_id, "node_id": required_text(node, "id")},
        "criteria": [
            {
                "id": "correctness",
                "title": "Correctness",
                "description": "The response is correct and satisfies the task's authored rubric.",
                "minimum_score": 0.7,
            }
        ],
        "evidence_policy": {
            "minimum_ready_observations": min(2, max(1, acquisition_cases)),
            "minimum_independent_confirmations": 1,
            "minimum_acquisition": 0.7,
            "minimum_confidence": 0.5,
            "minimum_retention": 0.65,
            "minimum_transfer": 0.75,
            "minimum_fluency": 0.7,
        },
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
        problems = point.get("problems", [])
        if not isinstance(problems, list):
            raise ConversionError(
                f"knowledge point {point.get('id')!r}: problems must be a list"
            )
        if problems:
            targets.append(qualified_ref(course_id, release_id, required_text(point, "id")))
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
            problems = point.get("problems", [])
            if not isinstance(problems, list):
                raise ConversionError(f"knowledge point {point_id!r}: problems must be a list")
            if problems:
                capabilities.append(capability_for(course_id, release_id, node, point))
        activities.append(lesson_activity_for(course_id, release_id, node))
    return capabilities, activities


def graph_capability_index(graph: dict[str, Any], release_id: str) -> dict[str, list[dict[str, str]]]:
    course_id = required_text(graph, "id")
    index: dict[str, list[dict[str, str]]] = {}
    for node in required_list(graph, "nodes"):
        if not isinstance(node, dict):
            raise ConversionError("course nodes must be objects")
        node_id = required_text(node, "id")
        refs: list[dict[str, str]] = []
        for point in required_list(node, "knowledge_points"):
            if not isinstance(point, dict):
                raise ConversionError(f"node {node_id!r}: knowledge points must be objects")
            problems = point.get("problems", [])
            if not isinstance(problems, list):
                raise ConversionError(f"knowledge point {point.get('id')!r}: problems must be a list")
            if problems:
                refs.append(qualified_ref(course_id, release_id, required_text(point, "id")))
        index[node_id] = refs
    return index


def converted_nodes(
    graph: dict[str, Any], course_id: str, release_id: str,
    node_capabilities: dict[str, list[dict[str, str]]],
) -> list[dict[str, Any]]:
    nodes = json.loads(json.dumps(required_list(graph, "nodes")))
    for node in nodes:
        for point in required_list(node, "knowledge_points"):
            converted: list[dict[str, str]] = []
            for prerequisite in point.get("key_prerequisites", []):
                if isinstance(prerequisite, str):
                    if prerequisite not in node_capabilities:
                        raise ConversionError(
                            f"knowledge point {point.get('id')!r}: unknown key prerequisite node {prerequisite!r}"
                        )
                    converted.extend(node_capabilities[prerequisite])
                elif isinstance(prerequisite, dict):
                    converted.append(prerequisite)
                else:
                    raise ConversionError("key prerequisites must be node ids or capability refs")
            if converted:
                unique = {json.dumps(item, sort_keys=True): item for item in converted}
                point["key_prerequisites"] = [unique[key] for key in sorted(unique)]
            else:
                point.pop("key_prerequisites", None)
    return nodes


def merge_lesson_activities(
    graph: dict[str, Any], generated: list[dict[str, Any]]
) -> list[dict[str, Any]]:
    existing = graph.get("activities")
    if not isinstance(existing, list):
        return generated
    expected = {item["node_id"]: item for item in generated}
    result: list[dict[str, Any]] = []
    seen: set[str] = set()
    for original in existing:
        if not isinstance(original, dict):
            raise ConversionError("activities must be objects")
        item = json.loads(json.dumps(original))
        if item.get("kind") == "lesson":
            node_id = item.get("node_id")
            contract = expected.get(node_id)
            if contract is None:
                raise ConversionError(f"lesson activity names unknown node {node_id!r}")
            for key in ("id", "version", "course_id", "release_id", "node_id", "capability_targets"):
                item[key] = contract[key]
            seen.add(node_id)
        result.append(item)
    for node_id, item in expected.items():
        if node_id not in seen:
            result.append(item)
    return result


def append_unique(values: list[dict[str, Any]], value: dict[str, Any]) -> None:
    encoded = json.dumps(value, sort_keys=True)
    if all(json.dumps(existing, sort_keys=True) != encoded for existing in values):
        values.append(value)


def convert_graph(
    graph: dict[str, Any], release_id: str,
    catalog_index: dict[str, tuple[str, dict[str, list[dict[str, str]]]]] | None = None,
    criteria_index: dict[tuple[str, str, str], list[str]] | None = None,
) -> dict[str, Any]:
    if not release_id.strip():
        raise ConversionError("release id must be a non-empty string")
    version = graph.get("schema_version")
    local_criteria = capability_criteria_index(graph, release_id)
    if criteria_index is None:
        criteria_index = local_criteria
    else:
        criteria_index = {**criteria_index, **local_criteria}
    if version == COURSE_SCHEMA_VERSION:
        normalized = json.loads(json.dumps(graph))
        for edge in normalized.get("capability_edges", []):
            if edge.get("kind") == "prerequisite":
                edge.setdefault("minimum_level", "ready_to_layer")
            elif edge.get("kind") == "encompassing" and not edge.get("criterion_mappings"):
                edge["criterion_mappings"] = inferred_criterion_mappings(
                    edge.get("from", {}), edge.get("to", {}), criteria_index
                )
        for activity in normalized.get("activities", []):
            requirements = activity.get("prerequisite_capabilities", [])
            for index, requirement in enumerate(requirements):
                if isinstance(requirement, dict) and "capability" not in requirement:
                    requirements[index] = {
                        "capability": requirement,
                        "minimum_level": "ready_to_layer",
                    }
        validate_current_graph(normalized, release_id, catalog_index)
        return graph if normalized == graph else normalized
    if version not in OLD_COURSE_SCHEMA_VERSIONS:
        raise ConversionError(f"unsupported input course schema version {version!r}")
    course_id = required_text(graph, "id")
    if version == 2 and graph.get("release_id") != release_id:
        raise ConversionError(f"course {course_id!r}: release_id mismatch")
    local_index = graph_capability_index(graph, release_id)
    if catalog_index is None:
        catalog_index = {course_id: (release_id, local_index)}
    capabilities, generated_activities = generated_contract(graph, release_id)
    activities = merge_lesson_activities(graph, generated_activities)
    activity_by_node = {
        item.get("node_id"): item for item in activities
        if isinstance(item, dict) and item.get("kind") == "lesson"
    }

    capability_edges: list[dict[str, Any]] = []
    old_edges: list[tuple[dict[str, Any], str]] = []
    for edge in graph.get("edges", []):
        old_edges.append((edge, course_id))
    for edge in graph.get("inter_course_edges", []):
        old_edges.append((edge, ""))
    for edge, local_course in old_edges:
        if not isinstance(edge, dict):
            raise ConversionError("course edges must be objects")
        if local_course:
            from_course = to_course = local_course
            from_node, to_node = edge.get("from"), edge.get("to")
        else:
            from_endpoint, to_endpoint = edge.get("from"), edge.get("to")
            if not isinstance(from_endpoint, dict) or not isinstance(to_endpoint, dict):
                raise ConversionError("inter-course edges require object endpoints")
            from_course, from_node = from_endpoint.get("course_id"), from_endpoint.get("node_id")
            to_course, to_node = to_endpoint.get("course_id"), to_endpoint.get("node_id")
        if from_course not in catalog_index or to_course not in catalog_index:
            raise ConversionError("edge references a course unavailable to the converter")
        _, from_nodes = catalog_index[from_course]
        _, to_nodes = catalog_index[to_course]
        if from_node not in from_nodes or to_node not in to_nodes:
            raise ConversionError("edge references an unknown node")
        from_refs, to_refs = from_nodes[from_node], to_nodes[to_node]
        kind = edge.get("kind")
        if kind == "prerequisite" and not from_refs:
            if to_course != course_id:
                raise ConversionError("completion-only cross-course prerequisites must be declared by the target course")
            target = activity_by_node.get(to_node)
            if target is None:
                raise ConversionError("missing target lesson for completion prerequisite")
            values = target.setdefault("completion_prerequisites", [])
            source_release = catalog_index[from_course][0]
            append_unique(values, {"id": f"lesson:{from_course}:{from_node}", "version": source_release})
            continue
        if kind == "prerequisite" and not to_refs:
            if to_course != course_id:
                raise ConversionError("capability-to-completion cross-course prerequisites must be declared by the target course")
            target = activity_by_node.get(to_node)
            if target is None:
                raise ConversionError("missing target lesson for capability prerequisite")
            values = target.setdefault("prerequisite_capabilities", [])
            for reference in from_refs:
                append_unique(values, {"capability": reference, "minimum_level": "ready_to_layer"})
            continue
        if not from_refs or not to_refs:
            continue
        for source in from_refs:
            for target in to_refs:
                converted_edge: dict[str, Any] = {"from": source, "to": target, "kind": kind}
                if kind == "prerequisite":
                    converted_edge["minimum_level"] = "ready_to_layer"
                elif kind == "encompassing":
                    converted_edge["criterion_mappings"] = inferred_criterion_mappings(
                        source, target, criteria_index
                    )
                if edge.get("weight") not in (None, 0):
                    converted_edge["weight"] = edge["weight"]
                if edge.get("metadata"):
                    converted_edge["metadata"] = edge["metadata"]
                append_unique(capability_edges, converted_edge)

    rebuilt: dict[str, Any] = {"schema_version": COURSE_SCHEMA_VERSION}
    for key, value in graph.items():
        if key in {"schema_version", "release_id", "capabilities", "activities", "nodes", "edges", "inter_course_edges", "capability_edges"}:
            continue
        rebuilt[key] = value
    rebuilt["id"] = course_id
    rebuilt["release_id"] = release_id
    rebuilt["capabilities"] = capabilities
    rebuilt["capability_edges"] = capability_edges
    rebuilt["activities"] = activities
    rebuilt["nodes"] = converted_nodes(graph, course_id, release_id, local_index)
    validate_current_graph(rebuilt, release_id, catalog_index)
    return rebuilt


def validate_current_graph(
    graph: dict[str, Any], release_id: str,
    catalog_index: dict[str, tuple[str, dict[str, list[dict[str, str]]]]] | None = None,
) -> None:
    if graph.get("schema_version") != COURSE_SCHEMA_VERSION:
        raise ConversionError(f"course schema_version must be {COURSE_SCHEMA_VERSION}")
    course_id = required_text(graph, "id")
    if graph.get("release_id") != release_id:
        raise ConversionError(
            f"course {course_id!r}: release_id is {graph.get('release_id')!r}, want {release_id!r}"
        )
    capabilities, lessons = generated_contract(graph, release_id)
    actual_capabilities = required_list(graph, "capabilities")
    expected_refs = {json.dumps(item["ref"], sort_keys=True) for item in capabilities}
    actual_refs = {
        json.dumps(item.get("ref"), sort_keys=True)
        for item in actual_capabilities if isinstance(item, dict)
    }
    if expected_refs != actual_refs:
        raise ConversionError(f"course {course_id!r}: explicit capabilities do not match assessable knowledge points")
    for capability in actual_capabilities:
        if not isinstance(capability, dict) or not isinstance(capability.get("criteria"), list) or not capability["criteria"]:
            raise ConversionError(f"course {course_id!r}: every capability requires authored criteria")
        policy = capability.get("evidence_policy")
        if not isinstance(policy, dict) or int(policy.get("minimum_ready_observations", 0)) < 1:
            raise ConversionError(f"course {course_id!r}: every capability requires an evidence policy")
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
    edges = required_list(graph, "capability_edges")
    if any(not isinstance(edge, dict) for edge in edges):
        raise ConversionError(f"course {course_id!r}: capability edges must be objects")
    if "edges" in graph or "inter_course_edges" in graph:
        raise ConversionError(f"course {course_id!r}: v3 graphs cannot contain node edges")
    for index, edge in enumerate(edges):
        if edge.get("kind") == "encompassing" and not edge.get("criterion_mappings"):
            raise ConversionError(
                f"course {course_id!r}: capability_edges[{index}] requires criterion_mappings"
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


def release_media_entries(
    catalog: pathlib.Path, graph_path: pathlib.Path, graph: dict[str, Any]
) -> list[dict[str, str]]:
    paths: set[pathlib.Path] = set()
    for index, asset in enumerate(graph.get("media_assets", [])):
        if not isinstance(asset, dict) or not isinstance(asset.get("src"), str):
            raise ConversionError(f"media asset {index + 1} requires src")
        source = pathlib.Path(asset["src"])
        if source.is_absolute():
            raise ConversionError(f"media asset {index + 1} src must be relative")
        path = (graph_path.parent / source).resolve(strict=True)
        try:
            path.relative_to(graph_path.parent.resolve(strict=True))
            relative = path.relative_to(catalog.resolve(strict=True))
        except ValueError as exc:
            raise ConversionError(f"media asset {index + 1} escapes its graph directory") from exc
        if not path.is_file():
            raise ConversionError(f"media asset {index + 1} is not a regular file")
        paths.add(path)
    return [
        {"path": path.relative_to(catalog.resolve(strict=True)).as_posix(), "sha256": sha256_bytes(path.read_bytes())}
        for path in sorted(paths)
    ]


def plan_catalog(catalog: pathlib.Path) -> list[PlannedWrite]:
    manifest_path = catalog / "catalog-manifest.json"
    manifest = load_object(manifest_path)
    version = manifest.get("schema_version")
    if version not in OLD_CATALOG_SCHEMA_VERSIONS | {CATALOG_SCHEMA_VERSION}:
        raise ConversionError(f"unsupported input catalog schema version {version!r}")
    releases = required_list(manifest, "releases")
    writes: list[PlannedWrite] = []
    converted_releases: list[dict[str, Any]] = []
    loaded: list[tuple[dict[str, Any], str, str, pathlib.Path, pathlib.Path]] = []
    catalog_index: dict[str, tuple[str, dict[str, list[dict[str, str]]]]] = {}
    criteria_index: dict[tuple[str, str, str], list[str]] = {}
    for release in releases:
        if not isinstance(release, dict):
            raise ConversionError("catalog releases must be objects")
        course_id = required_text(release, "course_id")
        release_id = required_text(release, "release_id")
        graph_path = confined(catalog, required_text(release, "graph_path"))
        source_path = confined(catalog, required_text(release, "source_map_path"))
        graph = load_object(graph_path)
        loaded.append((release, course_id, release_id, graph_path, source_path))
        catalog_index[course_id] = (release_id, graph_capability_index(graph, release_id))
        criteria_index.update(capability_criteria_index(graph, release_id))
    for release, course_id, release_id, graph_path, source_path in loaded:
        converted_graph = convert_graph(
            load_object(graph_path), release_id, catalog_index, criteria_index
        )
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
        converted_release["media"] = release_media_entries(catalog, graph_path, converted_graph)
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
