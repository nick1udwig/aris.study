#!/usr/bin/env python3
"""Compare two aris.study course graphs and report revision and migration impact."""

from __future__ import annotations

import argparse
import json
import sys
from difflib import SequenceMatcher
from pathlib import Path
from typing import Any, Iterable


STATEFUL_ENTITY_LABELS = {
    "nodes": "node",
    "knowledge_points": "knowledge point",
    "problems": "problem",
    "capabilities": "capability",
}


def _load_json(path: Path) -> Any:
    with path.open("r", encoding="utf-8") as handle:
        return json.load(handle)


def _is_record(value: Any) -> bool:
    return isinstance(value, dict)


def _string(value: Any) -> str:
    return value.strip() if isinstance(value, str) else ""


def _canonical(value: Any) -> str:
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"))


def _issue(
    issues: list[dict[str, str]],
    severity: str,
    code: str,
    entity: str,
    message: str,
) -> None:
    issues.append(
        {
            "severity": severity,
            "code": code,
            "entity": entity,
            "message": message,
        }
    )


def _records_by_id(
    values: Any,
    location: str,
    issues: list[dict[str, str]],
) -> dict[str, dict[str, Any]]:
    result: dict[str, dict[str, Any]] = {}
    if not isinstance(values, list):
        _issue(issues, "ERROR", "invalid_collection", location, "must be an array")
        return result
    for index, value in enumerate(values):
        entity = f"{location}[{index}]"
        if not _is_record(value):
            _issue(issues, "ERROR", "invalid_entity", entity, "must be an object")
            continue
        identifier = _string(value.get("id"))
        if not identifier:
            _issue(issues, "ERROR", "missing_id", entity, "is missing an id")
            continue
        if identifier in result:
            _issue(issues, "ERROR", "duplicate_id", entity, f"duplicates id {identifier!r}")
            continue
        result[identifier] = value
    return result


def _capabilities_by_id(
    values: Any,
    location: str,
    issues: list[dict[str, str]],
) -> dict[str, dict[str, Any]]:
    result: dict[str, dict[str, Any]] = {}
    if not isinstance(values, list):
        _issue(issues, "ERROR", "invalid_collection", location, "must be an array")
        return result
    for index, value in enumerate(values):
        entity = f"{location}[{index}]"
        if not _is_record(value):
            _issue(issues, "ERROR", "invalid_entity", entity, "must be an object")
            continue
        reference = value.get("ref")
        identifier = _string(reference.get("capability_id")) if _is_record(reference) else ""
        if not identifier:
            _issue(issues, "ERROR", "missing_id", entity, "is missing ref.capability_id")
            continue
        if identifier in result:
            _issue(issues, "ERROR", "duplicate_id", entity, f"duplicates capability id {identifier!r}")
            continue
        result[identifier] = value
    return result


def _index_course(course: dict[str, Any], side: str, issues: list[dict[str, str]]) -> dict[str, Any]:
    nodes = _records_by_id(course.get("nodes"), f"{side}.nodes", issues)
    capabilities = _capabilities_by_id(
        course.get("capabilities"), f"{side}.capabilities", issues
    )
    activities = _records_by_id(
        course.get("activities"), f"{side}.activities", issues
    )
    assets = _records_by_id(course.get("media_assets", []), f"{side}.media_assets", issues)
    knowledge_points: dict[str, dict[str, Any]] = {}
    problems: dict[str, dict[str, Any]] = {}

    for node_id, node in nodes.items():
        raw_points = node.get("knowledge_points")
        if not isinstance(raw_points, list):
            _issue(
                issues,
                "ERROR",
                "invalid_collection",
                f"{side}.node:{node_id}.knowledge_points",
                "must be an array",
            )
            continue
        for point_index, point in enumerate(raw_points):
            entity = f"{side}.node:{node_id}.knowledge_points[{point_index}]"
            if not _is_record(point):
                _issue(issues, "ERROR", "invalid_entity", entity, "must be an object")
                continue
            point_id = _string(point.get("id"))
            if not point_id:
                _issue(issues, "ERROR", "missing_id", entity, "is missing an id")
                continue
            if point_id in knowledge_points:
                _issue(issues, "ERROR", "duplicate_id", entity, f"duplicates id {point_id!r}")
                continue
            knowledge_points[point_id] = {"owner": node_id, "raw": point}

            raw_problems = point.get("problems", [])
            if not isinstance(raw_problems, list):
                _issue(
                    issues,
                    "ERROR",
                    "invalid_collection",
                    f"{entity}.problems",
                    "must be an array",
                )
                continue
            for problem_index, problem in enumerate(raw_problems):
                problem_entity = f"{entity}.problems[{problem_index}]"
                if not _is_record(problem):
                    _issue(issues, "ERROR", "invalid_entity", problem_entity, "must be an object")
                    continue
                problem_id = _string(problem.get("id"))
                if not problem_id:
                    _issue(issues, "ERROR", "missing_id", problem_entity, "is missing an id")
                    continue
                if problem_id in problems:
                    _issue(issues, "ERROR", "duplicate_id", problem_entity, f"duplicates id {problem_id!r}")
                    continue
                problems[problem_id] = {
                    "owner": point_id,
                    "node": node_id,
                    "raw": problem,
                }

    capability_edges: dict[tuple[str, str, str], dict[str, Any]] = {}
    raw_capability_edges = course.get("capability_edges")
    if not isinstance(raw_capability_edges, list):
        _issue(issues, "ERROR", "invalid_collection", f"{side}.capability_edges", "must be an array")
    else:
        for edge_index, edge in enumerate(raw_capability_edges):
            entity = f"{side}.capability_edges[{edge_index}]"
            if not _is_record(edge):
                _issue(issues, "ERROR", "invalid_entity", entity, "must be an object")
                continue
            key = (
                _capability_ref_name(edge.get("from")),
                _capability_ref_name(edge.get("to")),
                _string(edge.get("kind")),
            )
            if not all(key):
                _issue(
                    issues,
                    "ERROR",
                    "invalid_capability_edge",
                    entity,
                    "must define release-qualified from, release-qualified to, and kind",
                )
                continue
            if key[2] == "association" and key[1] < key[0]:
                key = (key[1], key[0], key[2])
            if key in capability_edges:
                _issue(issues, "ERROR", "duplicate_capability_edge", entity, f"duplicates edge {_edge_name(key)}")
                continue
            capability_edges[key] = edge

    return {
        "course": course,
        "nodes": nodes,
        "knowledge_points": knowledge_points,
        "problems": problems,
        "capabilities": capabilities,
        "activities": activities,
        "capability_edges": capability_edges,
        "media_assets": assets,
    }


def _changed_fields(before: dict[str, Any], after: dict[str, Any], ignored: Iterable[str] = ()) -> list[str]:
    ignored_set = set(ignored)
    fields = (set(before) | set(after)) - ignored_set
    return sorted(field for field in fields if before.get(field) != after.get(field))


def _entity_diff(
    baseline: dict[str, dict[str, Any]],
    candidate: dict[str, dict[str, Any]],
    ignored: Iterable[str] = (),
) -> dict[str, Any]:
    baseline_ids = set(baseline)
    candidate_ids = set(candidate)
    changed = []
    for identifier in sorted(baseline_ids & candidate_ids):
        fields = _changed_fields(baseline[identifier], candidate[identifier], ignored)
        if fields:
            changed.append({"id": identifier, "fields": fields})
    return {
        "added": sorted(candidate_ids - baseline_ids),
        "removed": sorted(baseline_ids - candidate_ids),
        "changed": changed,
    }


def _owned_entity_diff(
    baseline: dict[str, dict[str, Any]],
    candidate: dict[str, dict[str, Any]],
    owner_label: str,
    ignored: Iterable[str] = (),
) -> dict[str, Any]:
    baseline_ids = set(baseline)
    candidate_ids = set(candidate)
    moved = []
    changed = []
    for identifier in sorted(baseline_ids & candidate_ids):
        before = baseline[identifier]
        after = candidate[identifier]
        if before["owner"] != after["owner"]:
            moved.append(
                {
                    "id": identifier,
                    f"from_{owner_label}": before["owner"],
                    f"to_{owner_label}": after["owner"],
                }
            )
        fields = _changed_fields(before["raw"], after["raw"], ignored)
        if fields:
            changed.append({"id": identifier, "fields": fields})
    return {
        "added": sorted(candidate_ids - baseline_ids),
        "removed": sorted(baseline_ids - candidate_ids),
        "moved": moved,
        "changed": changed,
    }


def _edge_name(key: tuple[str, str, str]) -> str:
    return f"{key[0]} -> {key[1]} ({key[2]})"


def _capability_ref_name(value: Any) -> str:
    if not _is_record(value):
        return ""
    course_id = _string(value.get("course_id"))
    release_id = _string(value.get("release_id"))
    capability_id = _string(value.get("capability_id"))
    if not course_id or not release_id or not capability_id:
        return ""
    return f"{course_id}/{release_id}/{capability_id}"


def _edge_diff(
    baseline: dict[tuple[str, str, str], dict[str, Any]],
    candidate: dict[tuple[str, str, str], dict[str, Any]],
) -> dict[str, Any]:
    baseline_keys = set(baseline)
    candidate_keys = set(candidate)
    changed = []
    for key in sorted(baseline_keys & candidate_keys):
        fields = _changed_fields(baseline[key], candidate[key], ("from", "to", "kind"))
        if fields:
            changed.append({"edge": _edge_name(key), "fields": fields})
    return {
        "added": [_edge_name(key) for key in sorted(candidate_keys - baseline_keys)],
        "removed": [_edge_name(key) for key in sorted(baseline_keys - candidate_keys)],
        "changed": changed,
    }


def _reference_records(index: dict[str, Any]) -> list[dict[str, Any]]:
    records: list[dict[str, Any]] = []

    def add(location: str, references: Any) -> None:
        if not isinstance(references, list):
            return
        for reference in references:
            if not _is_record(reference):
                continue
            records.append(
                {
                    "location": location,
                    "asset_id": _string(reference.get("asset_id")),
                    "role": reference.get("role", ""),
                    "caption": reference.get("caption", ""),
                    "presentation": reference.get("presentation", ""),
                }
            )

    for node_id, node in index["nodes"].items():
        add(f"node:{node_id}", node.get("media", []))
    for point_id, point_record in index["knowledge_points"].items():
        point = point_record["raw"]
        add(f"knowledge-point:{point_id}", point.get("media", []))
        example_media = point.get("example_media", [])
        if isinstance(example_media, list):
            for attachment in example_media:
                if not _is_record(attachment):
                    continue
                example_index = attachment.get("example_index")
                add(f"knowledge-point:{point_id}:example:{example_index}", attachment.get("media", []))
    for problem_id, problem_record in index["problems"].items():
        add(f"problem:{problem_id}", problem_record["raw"].get("media", []))
    return sorted(records, key=_canonical)


def _media_reference_diff(baseline: list[dict[str, Any]], candidate: list[dict[str, Any]]) -> dict[str, Any]:
    baseline_map = {_canonical(record): record for record in baseline}
    candidate_map = {_canonical(record): record for record in candidate}
    return {
        "added": [candidate_map[key] for key in sorted(set(candidate_map) - set(baseline_map))],
        "removed": [baseline_map[key] for key in sorted(set(baseline_map) - set(candidate_map))],
    }


def _audit_candidate_media(index: dict[str, Any], issues: list[dict[str, str]]) -> None:
    assets = index["media_assets"]
    used: set[str] = set()
    for reference in _reference_records(index):
        asset_id = reference["asset_id"]
        if not asset_id or asset_id not in assets:
            _issue(
                issues,
                "ERROR",
                "dangling_media_reference",
                reference["location"],
                f"references missing media asset {asset_id!r}",
            )
        else:
            used.add(asset_id)
    for asset_id, asset in assets.items():
        for field in ("poster_asset_id", "fallback_asset_id"):
            related = _string(asset.get(field))
            if not related:
                continue
            if related == asset_id:
                _issue(
                    issues,
                    "ERROR",
                    "recursive_media_dependency",
                    f"media:{asset_id}.{field}",
                    "cannot reference the same media asset",
                )
            elif related not in assets:
                _issue(
                    issues,
                    "ERROR",
                    "dangling_media_dependency",
                    f"media:{asset_id}.{field}",
                    f"references missing media asset {related!r}",
                )
            elif assets[related].get("kind") != "image":
                _issue(
                    issues,
                    "ERROR",
                    "invalid_media_dependency",
                    f"media:{asset_id}.{field}",
                    f"must reference an image asset, got {assets[related].get('kind')!r}",
                )
    pending = list(used)
    while pending:
        asset_id = pending.pop()
        asset = assets.get(asset_id, {})
        for field in ("poster_asset_id", "fallback_asset_id"):
            related = _string(asset.get(field))
            if related and related in assets and related not in used:
                used.add(related)
                pending.append(related)
    for asset_id in sorted(set(assets) - used):
        _issue(
            issues,
            "WARN",
            "unused_media_asset",
            f"media:{asset_id}",
            "is declared but is not used by a page, poster, or fallback",
        )


def _source_entry_key(entry: dict[str, Any]) -> tuple[str, str]:
    return (_string(entry.get("source_anchor")), _string(entry.get("source_atom")))


def _source_map_diff(baseline: dict[str, Any], candidate: dict[str, Any]) -> dict[str, Any]:
    baseline_scope = baseline.get("scope", []) if isinstance(baseline.get("scope"), list) else []
    candidate_scope = candidate.get("scope", []) if isinstance(candidate.get("scope"), list) else []
    baseline_entries = {
        _source_entry_key(entry): entry
        for entry in baseline.get("entries", [])
        if _is_record(entry) and all(_source_entry_key(entry))
    }
    candidate_entries = {
        _source_entry_key(entry): entry
        for entry in candidate.get("entries", [])
        if _is_record(entry) and all(_source_entry_key(entry))
    }
    baseline_keys = set(baseline_entries)
    candidate_keys = set(candidate_entries)
    changed = []
    for key in sorted(baseline_keys & candidate_keys):
        fields = _changed_fields(baseline_entries[key], candidate_entries[key], ("source_anchor", "source_atom"))
        if fields:
            changed.append({"source_anchor": key[0], "source_atom": key[1], "fields": fields})
    return {
        "scope_added": [item for item in candidate_scope if item not in baseline_scope],
        "scope_removed": [item for item in baseline_scope if item not in candidate_scope],
        "entries_added": [
            {"source_anchor": key[0], "source_atom": key[1]} for key in sorted(candidate_keys - baseline_keys)
        ],
        "entries_removed": [
            {"source_anchor": key[0], "source_atom": key[1]} for key in sorted(baseline_keys - candidate_keys)
        ],
        "entries_changed": changed,
    }


def _fingerprint(entity_type: str, record: dict[str, Any]) -> str:
    raw = record.get("raw", record)
    if entity_type == "nodes":
        fields = ("title", "summary")
    elif entity_type == "knowledge_points":
        fields = ("title", "exposition")
    elif entity_type == "problems":
        fields = ("prompt", "rubric", "sample_answer")
    elif entity_type == "capabilities":
        fields = ("title", "description")
    elif entity_type == "activities":
        fields = ("title", "instructions")
    else:
        fields = ("alt", "caption", "src")
    return " ".join(_string(raw.get(field)).lower() for field in fields if _string(raw.get(field)))


def _possible_renames(
    entity_type: str,
    baseline: dict[str, dict[str, Any]],
    candidate: dict[str, dict[str, Any]],
    removed: list[str],
    added: list[str],
) -> list[dict[str, Any]]:
    suggestions = []
    for old_id in removed:
        old_text = _fingerprint(entity_type, baseline[old_id])
        if not old_text:
            continue
        best_id = ""
        best_score = 0.0
        for new_id in added:
            new_text = _fingerprint(entity_type, candidate[new_id])
            score = SequenceMatcher(None, old_text, new_text).ratio() if new_text else 0.0
            if score > best_score:
                best_id, best_score = new_id, score
        if best_id and best_score >= 0.58:
            suggestions.append(
                {
                    "entity_type": entity_type,
                    "old_id": old_id,
                    "possible_replacement": best_id,
                    "similarity": round(best_score, 3),
                }
            )
    return suggestions


def _build_report(
    baseline_path: Path,
    candidate_path: Path,
    baseline_course: dict[str, Any],
    candidate_course: dict[str, Any],
    baseline_source_map: dict[str, Any] | None,
    candidate_source_map: dict[str, Any] | None,
) -> dict[str, Any]:
    issues: list[dict[str, str]] = []
    baseline = _index_course(baseline_course, "baseline", issues)
    candidate = _index_course(candidate_course, "candidate", issues)

    baseline_id = _string(baseline_course.get("id"))
    candidate_id = _string(candidate_course.get("id"))
    if baseline_id != candidate_id:
        _issue(
            issues,
            "ERROR",
            "course_id_changed",
            "course",
            f"course id changed from {baseline_id!r} to {candidate_id!r}",
        )

    course_changes = _changed_fields(
        baseline_course,
        candidate_course,
        ("nodes", "capabilities", "activities", "capability_edges", "media_assets"),
    )
    node_changes = _entity_diff(baseline["nodes"], candidate["nodes"], ("knowledge_points",))
    point_changes = _owned_entity_diff(
        baseline["knowledge_points"],
        candidate["knowledge_points"],
        "node",
        ("problems",),
    )
    problem_changes = _owned_entity_diff(
        baseline["problems"],
        candidate["problems"],
        "knowledge_point",
    )
    capability_changes = _entity_diff(
        baseline["capabilities"], candidate["capabilities"], ("ref",)
    )
    activity_changes = _entity_diff(
        baseline["activities"],
        candidate["activities"],
        ("version", "release_id", "created_at"),
    )
    capability_edge_changes = _edge_diff(
        baseline["capability_edges"], candidate["capability_edges"]
    )
    asset_changes = _entity_diff(baseline["media_assets"], candidate["media_assets"])
    reference_changes = _media_reference_diff(
        _reference_records(baseline),
        _reference_records(candidate),
    )

    for entity_type, changes in (
        ("nodes", node_changes),
        ("knowledge_points", point_changes),
        ("problems", problem_changes),
        ("capabilities", capability_changes),
    ):
        label = STATEFUL_ENTITY_LABELS[entity_type]
        for identifier in changes["removed"]:
            _issue(
                issues,
                "BREAKING",
                f"{entity_type}_removed",
                f"{label}:{identifier}",
                f"removing this {label} can invalidate saved learner state and requires migration or an intentional reset",
            )
        for move in changes.get("moved", []):
            identifier = move["id"]
            _issue(
                issues,
                "BREAKING",
                f"{entity_type}_moved",
                f"{label}:{identifier}",
                f"moving this {label} changes its scheduling/progress context and requires explicit review",
            )

    for identifier in capability_changes["added"]:
        _issue(
            issues,
            "WARN",
            "capability_added",
            f"capability:{identifier}",
            "adding a capability changes the release's mastery and scheduling surface",
        )
    for change in capability_changes["changed"]:
        _issue(
            issues,
            "WARN",
            "capability_semantics_changed",
            f"capability:{change['id']}",
            f"changed fields {', '.join(change['fields'])}; recheck criteria, evidence policy, and rollup semantics",
        )
    for identifier in activity_changes["added"]:
        _issue(
            issues,
            "INFO",
            "activity_added",
            f"activity:{identifier}",
            "adding an activity changes the release's learner work surface",
        )
    for identifier in activity_changes["removed"]:
        _issue(
            issues,
            "WARN",
            "activity_removed",
            f"activity:{identifier}",
            "removing an activity changes available work and may strand external references",
        )
    for change in activity_changes["changed"]:
        _issue(
            issues,
            "WARN",
            "activity_semantics_changed",
            f"activity:{change['id']}",
            f"changed fields {', '.join(change['fields'])}; recheck targets, prerequisites, stages, support, and assessment semantics",
        )

    baseline_edge_keys = set(baseline["capability_edges"])
    candidate_edge_keys = set(candidate["capability_edges"])
    for key in sorted(candidate_edge_keys - baseline_edge_keys):
        severity = "WARN" if key[2] in {"prerequisite", "encompassing"} else "INFO"
        message = "added edge changes curriculum relationships"
        if key[2] == "prerequisite":
            message = "added prerequisite can relock or delay existing content"
        elif key[2] == "encompassing":
            message = "added encompassing edge creates a mapped evidence route"
        _issue(issues, severity, "capability_edge_added", _edge_name(key), message)
    for key in sorted(baseline_edge_keys - candidate_edge_keys):
        severity = "WARN" if key[2] in {"prerequisite", "encompassing"} else "INFO"
        message = "removed edge changes curriculum relationships"
        if key[2] == "prerequisite":
            message = "removed prerequisite can expose content earlier"
        elif key[2] == "encompassing":
            message = "removed encompassing edge removes a mapped evidence route"
        _issue(issues, severity, "capability_edge_removed", _edge_name(key), message)

    for asset_id in asset_changes["removed"]:
        _issue(
            issues,
            "WARN",
            "media_asset_removed",
            f"media:{asset_id}",
            "removed media can make historical reports or cached page references harder to interpret",
        )
    for change in asset_changes["changed"]:
        if {"kind", "src", "fallback_asset_id", "poster_asset_id"} & set(change["fields"]):
            _issue(
                issues,
                "WARN",
                "media_delivery_changed",
                f"media:{change['id']}",
                f"changed fields {', '.join(change['fields'])}; recheck every referencing page and accessible alternative",
            )
    _audit_candidate_media(candidate, issues)

    source_changes = None
    if baseline_source_map is not None and candidate_source_map is not None:
        source_changes = _source_map_diff(baseline_source_map, candidate_source_map)
        if baseline_source_map.get("course_id") != baseline_id:
            _issue(issues, "ERROR", "source_map_course_mismatch", "baseline source map", "course_id does not match baseline course")
        if candidate_source_map.get("course_id") != candidate_id:
            _issue(issues, "ERROR", "source_map_course_mismatch", "candidate source map", "course_id does not match candidate course")
        for entry in source_changes["entries_removed"]:
            _issue(
                issues,
                "WARN",
                "source_coverage_removed",
                entry["source_anchor"],
                "source-map entry was removed; preserve it or record an explicit exclusion/reassignment",
            )
        for scope in source_changes["scope_removed"]:
            _issue(
                issues,
                "WARN",
                "declared_scope_reduced",
                "source-map.scope",
                f"declared source scope removed {scope!r}",
            )

    rename_suggestions = []
    for entity_type, before_records, after_records, changes in (
        ("nodes", baseline["nodes"], candidate["nodes"], node_changes),
        ("knowledge_points", baseline["knowledge_points"], candidate["knowledge_points"], point_changes),
        ("problems", baseline["problems"], candidate["problems"], problem_changes),
        ("capabilities", baseline["capabilities"], candidate["capabilities"], capability_changes),
        ("activities", baseline["activities"], candidate["activities"], activity_changes),
        ("media_assets", baseline["media_assets"], candidate["media_assets"], asset_changes),
    ):
        rename_suggestions.extend(
            _possible_renames(entity_type, before_records, after_records, changes["removed"], changes["added"])
        )

    severity_order = {"ERROR": 0, "BREAKING": 1, "WARN": 2, "INFO": 3}
    issues.sort(key=lambda item: (severity_order[item["severity"]], item["code"], item["entity"]))

    return {
        "baseline": str(baseline_path),
        "candidate": str(candidate_path),
        "course_id": candidate_id,
        "summary": {
            "course_fields_changed": len(course_changes),
            "nodes_added": len(node_changes["added"]),
            "nodes_removed": len(node_changes["removed"]),
            "nodes_changed": len(node_changes["changed"]),
            "knowledge_points_added": len(point_changes["added"]),
            "knowledge_points_removed": len(point_changes["removed"]),
            "knowledge_points_moved": len(point_changes["moved"]),
            "problems_added": len(problem_changes["added"]),
            "problems_removed": len(problem_changes["removed"]),
            "problems_moved": len(problem_changes["moved"]),
            "capabilities_added": len(capability_changes["added"]),
            "capabilities_removed": len(capability_changes["removed"]),
            "capabilities_changed": len(capability_changes["changed"]),
            "activities_added": len(activity_changes["added"]),
            "activities_removed": len(activity_changes["removed"]),
            "activities_changed": len(activity_changes["changed"]),
            "capability_edges_added": len(capability_edge_changes["added"]),
            "capability_edges_removed": len(capability_edge_changes["removed"]),
            "media_assets_added": len(asset_changes["added"]),
            "media_assets_removed": len(asset_changes["removed"]),
            "media_references_added": len(reference_changes["added"]),
            "media_references_removed": len(reference_changes["removed"]),
        },
        "changes": {
            "course_fields": course_changes,
            "nodes": node_changes,
            "knowledge_points": point_changes,
            "problems": problem_changes,
            "capabilities": capability_changes,
            "activities": activity_changes,
            "capability_edges": capability_edge_changes,
            "media_assets": asset_changes,
            "media_references": reference_changes,
            "source_map": source_changes,
        },
        "possible_renames": rename_suggestions,
        "issues": issues,
    }


def _format_ids(values: list[str]) -> str:
    return ", ".join(values) if values else "none"


def _print_human(report: dict[str, Any]) -> None:
    print(f"Course revision impact: {report['baseline']} -> {report['candidate']}")
    print(f"Course: {report['course_id'] or '(missing id)'}")
    summary = report["summary"]
    print(
        "Summary: "
        f"nodes +{summary['nodes_added']}/-{summary['nodes_removed']}, "
        f"knowledge points +{summary['knowledge_points_added']}/-{summary['knowledge_points_removed']} "
        f"({summary['knowledge_points_moved']} moved), "
        f"problems +{summary['problems_added']}/-{summary['problems_removed']} "
        f"({summary['problems_moved']} moved), "
        f"capabilities +{summary['capabilities_added']}/-{summary['capabilities_removed']} "
        f"({summary['capabilities_changed']} changed), "
        f"activities +{summary['activities_added']}/-{summary['activities_removed']} "
        f"({summary['activities_changed']} changed), "
        f"capability edges +{summary['capability_edges_added']}/-{summary['capability_edges_removed']}, "
        f"media +{summary['media_assets_added']}/-{summary['media_assets_removed']}"
    )

    changes = report["changes"]
    for title, key in (
        ("Nodes", "nodes"),
        ("Knowledge points", "knowledge_points"),
        ("Problems", "problems"),
        ("Capabilities", "capabilities"),
        ("Activities", "activities"),
        ("Media assets", "media_assets"),
    ):
        change = changes[key]
        print(f"\n{title}:")
        print(f"  added: {_format_ids(change['added'])}")
        print(f"  removed: {_format_ids(change['removed'])}")
        if change.get("moved"):
            print(f"  moved: {_format_ids([item['id'] for item in change['moved']])}")
        if change["changed"]:
            formatted = [f"{item['id']} ({', '.join(item['fields'])})" for item in change["changed"]]
            print(f"  changed: {', '.join(formatted)}")

    print("\nCapability edges:")
    print(f"  added: {_format_ids(changes['capability_edges']['added'])}")
    print(f"  removed: {_format_ids(changes['capability_edges']['removed'])}")
    if changes["capability_edges"]["changed"]:
        formatted_edges = [f"{item['edge']} ({', '.join(item['fields'])})" for item in changes["capability_edges"]["changed"]]
        print(f"  changed: {', '.join(formatted_edges)}")

    if changes["source_map"] is not None:
        source = changes["source_map"]
        print("\nSource map:")
        print(f"  scope added: {_format_ids([str(item) for item in source['scope_added']])}")
        print(f"  scope removed: {_format_ids([str(item) for item in source['scope_removed']])}")
        print(f"  entries added: {len(source['entries_added'])}")
        print(f"  entries removed: {len(source['entries_removed'])}")
        print(f"  entries changed: {len(source['entries_changed'])}")

    if report["possible_renames"]:
        print("\nPossible replacements (review; not inferred migrations):")
        for suggestion in report["possible_renames"]:
            print(
                f"  {suggestion['entity_type']}:{suggestion['old_id']} -> "
                f"{suggestion['possible_replacement']} "
                f"(similarity {suggestion['similarity']:.3f})"
            )

    print("\nImpact findings:")
    if not report["issues"]:
        print("  none")
    for item in report["issues"]:
        print(f"  {item['severity']} {item['code']} {item['entity']}: {item['message']}")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path, help="published or pre-edit course JSON")
    parser.add_argument("candidate", type=Path, help="revised course JSON")
    parser.add_argument("--baseline-source-map", type=Path, help="baseline companion source map")
    parser.add_argument("--candidate-source-map", type=Path, help="candidate companion source map")
    parser.add_argument("--json", action="store_true", help="emit the complete report as JSON")
    parser.add_argument(
        "--allow-breaking",
        action="store_true",
        help="return success for state-sensitive removals/moves after migration or reset is documented",
    )
    parser.add_argument("--strict", action="store_true", help="return nonzero when warnings remain")
    args = parser.parse_args(argv)

    if bool(args.baseline_source_map) != bool(args.candidate_source_map):
        parser.error("provide both --baseline-source-map and --candidate-source-map")

    try:
        baseline_course = _load_json(args.baseline)
        candidate_course = _load_json(args.candidate)
        baseline_source_map = _load_json(args.baseline_source_map) if args.baseline_source_map else None
        candidate_source_map = _load_json(args.candidate_source_map) if args.candidate_source_map else None
    except (OSError, json.JSONDecodeError) as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2

    if not _is_record(baseline_course) or not _is_record(candidate_course):
        print("ERROR: baseline and candidate course JSON must be objects", file=sys.stderr)
        return 2
    if baseline_source_map is not None and (
        not _is_record(baseline_source_map) or not _is_record(candidate_source_map)
    ):
        print("ERROR: source maps must be JSON objects", file=sys.stderr)
        return 2

    report = _build_report(
        args.baseline,
        args.candidate,
        baseline_course,
        candidate_course,
        baseline_source_map,
        candidate_source_map,
    )
    if args.json:
        print(json.dumps(report, ensure_ascii=False, indent=2, sort_keys=True))
    else:
        _print_human(report)

    has_errors = any(item["severity"] == "ERROR" for item in report["issues"])
    has_breaking = any(item["severity"] == "BREAKING" for item in report["issues"])
    has_warnings = any(item["severity"] == "WARN" for item in report["issues"])
    if has_errors or (has_breaking and not args.allow_breaking) or (has_warnings and args.strict):
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
