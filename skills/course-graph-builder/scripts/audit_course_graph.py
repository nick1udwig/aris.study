#!/usr/bin/env python3
"""Lint aris.study course JSON for structural and recurring quality failures."""

from __future__ import annotations

import argparse
import json
import re
import sys
from collections import Counter, defaultdict, deque
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Iterable


ID_RE = re.compile(r"^[a-z0-9]+(?:-[a-z0-9]+)*$")
CONJUNCTION_RE = re.compile(r"(?:\b(?:and|versus)\b|[,/&])", re.IGNORECASE)
RECALL_STEM_RE = re.compile(
    r"^\s*(?:define|list|state|what\s+is|what\s+does\b.+\bmean|according\s+to\b)",
    re.IGNORECASE,
)
COURSE_ORIENTATION_TAG = "course-orientation"
COURSE_SCHEMA_VERSION = 3
SOURCE_MAP_SCHEMA_VERSION = 2
DEFINITION_TARGET_RE = re.compile(
    r"(?:^|(?<=[.!?])\s+)(?:an?|the)\s+(?:\*\*)?"
    r"([A-Za-z][A-Za-z0-9 _/()\-]{1,45}?)(?:\*\*)?\s+"
    r"(?:is|are)\b",
    re.IGNORECASE,
)

GENERIC_PATTERNS: tuple[tuple[str, re.Pattern[str]], ...] = (
    (
        "generic boundary-example placeholder",
        re.compile(r"\bboundary example:\s*(?:a|the) learner (?:sees|encounters) a case", re.I),
    ),
    (
        "generic transfer-example placeholder",
        re.compile(r"\btransfer example:\s*in a mixed review", re.I),
    ),
    (
        "meta application template without a domain task",
        re.compile(r"\ba learner is working on a new item about\b", re.I),
    ),
    (
        "unconstrained generic construction template",
        re.compile(
            r"\bconstruct a fresh example that uses\b.{0,240}"
            r"\bthen construct a near miss that should not be handled the same way\b",
            re.I | re.S,
        ),
    ),
    (
        "generic mixed-review selection template",
        re.compile(r"\bin a mixed review,?\s*when should the learner choose\b", re.I),
    ),
    (
        "tautological condition-only sample",
        re.compile(r"\bone case should satisfy the condition\b", re.I),
    ),
    (
        "generic application choice",
        re.compile(r"\bapply the idea to the details of the new case and check the relevant condition\b", re.I),
    ),
    (
        "unspecified nearby-concept placeholder",
        re.compile(r"\bnearby prerequisite or confusable idea\b", re.I),
    ),
)


@dataclass(frozen=True)
class Diagnostic:
    severity: str
    location: str
    message: str


class Auditor:
    def __init__(
        self,
        source: Path,
        min_problems: int = 6,
        min_review_problems: int = 2,
    ) -> None:
        self.source = source
        self.min_problems = min_problems
        self.min_review_problems = min_review_problems
        self.diagnostics: list[Diagnostic] = []
        self.node_ids: set[str] = set()
        self.kp_owner: dict[str, str] = {}
        self.prerequisites: dict[str, set[str]] = defaultdict(set)
        self.problem_ids: set[str] = set()
        self.template_prompts: dict[str, list[str]] = defaultdict(list)
        self.choice_sets: dict[str, list[str]] = defaultdict(list)
        self.example_templates: dict[str, list[str]] = defaultdict(list)
        self.support_text_templates: dict[str, list[str]] = defaultdict(list)
        self.mc_answers: list[tuple[str, int]] = []
        self.key_prerequisites: list[tuple[str, str, str]] = []
        self.encompassing_edges: list[tuple[str, str, str]] = []
        self.prerequisite_edges: list[tuple[str, str, str]] = []
        self.media_assets: dict[str, dict[str, Any]] = {}
        self.referenced_media_assets: set[str] = set()
        self.definition_bundles: list[tuple[str, str, tuple[str, ...]]] = []
        self.inter_course_prerequisite_targets: set[str] = set()
        self.course_id: str | None = None
        self.release_id: str | None = None
        self.capability_owner: dict[str, str] = {}
        self.capability_criteria: dict[str, set[str]] = {}

    def error(self, location: str, message: str) -> None:
        self.diagnostics.append(Diagnostic("ERROR", location, message))

    def warn(self, location: str, message: str) -> None:
        self.diagnostics.append(Diagnostic("WARN", location, message))

    def audit(self, data: Any) -> None:
        if not isinstance(data, dict):
            self.error("$", "course JSON must be an object")
            return

        self._audit_course_fields(data)
        nodes = data.get("nodes")
        if not isinstance(nodes, list):
            self.error("$.nodes", "must be an array")
            nodes = []
        elif not nodes:
            self.error("$.nodes", "course must contain at least one lesson node")

        self._audit_release_contract(data, nodes)
        self._collect_node_ids(nodes)
        for index, node in enumerate(nodes):
            self._audit_node(node, f"$.nodes[{index}]")

        self._audit_unused_media_assets()

        if "edges" in data or "inter_course_edges" in data:
            self.error("$", "v3 graphs must use capability_edges; convert obsolete node-edge fields")
        capability_edges = data.get("capability_edges")
        if not isinstance(capability_edges, list):
            self.error("$.capability_edges", "must be an array")
            capability_edges = []
        self._audit_capability_edges(capability_edges)
        self._audit_graph_invariants()
        self._audit_course_orientation(nodes)
        self._audit_prerequisite_definition_bundles()
        self._audit_cross_node_templates()

    def _audit_course_fields(self, data: dict[str, Any]) -> None:
        if data.get("schema_version") != COURSE_SCHEMA_VERSION:
            self.error(
                "$.schema_version",
                f"must be {COURSE_SCHEMA_VERSION}; convert pre-v3 graphs before authoring",
            )
        self._audit_id(data.get("id"), "$.id", "course")
        self.course_id = data.get("id") if isinstance(data.get("id"), str) else None
        if not _nonempty_string(data.get("release_id")):
            self.error("$.release_id", "immutable release ID is required")
        self.release_id = data.get("release_id") if isinstance(data.get("release_id"), str) else None
        if not _nonempty_string(data.get("title")):
            self.error("$.title", "course title is required")
        description = data.get("description")
        if description is not None and not isinstance(description, str):
            self.error("$.description", "must be a string when present")
        source = data.get("source")
        if source is not None and not isinstance(source, str):
            self.error("$.source", "must be a string when present")
        elif not _nonempty_string(source):
            self.warn("$.source", "source path/citation and declared scope are missing")
        self._audit_media_assets(data.get("media_assets", []))

    def _audit_release_contract(self, data: dict[str, Any], nodes: list[Any]) -> None:
        course_id = data.get("id")
        release_id = data.get("release_id")
        expected: dict[str, tuple[str, Any]] = {}
        node_targets: dict[str, list[dict[str, Any]]] = {}
        for node in nodes:
            if not isinstance(node, dict) or not _nonempty_string(node.get("id")):
                continue
            node_id = node["id"]
            targets: list[dict[str, Any]] = []
            points = node.get("knowledge_points", [])
            if not isinstance(points, list):
                continue
            for point in points:
                if not isinstance(point, dict) or not _nonempty_string(point.get("id")):
                    continue
                problems = point.get("problems", [])
                if not isinstance(problems, list) or not problems:
                    continue
                point_id = point["id"]
                expected[point_id] = (node_id, point.get("title"))
                targets.append({
                    "course_id": course_id,
                    "release_id": release_id,
                    "capability_id": point_id,
                })
            node_targets[node_id] = targets

        capabilities = data.get("capabilities")
        if not isinstance(capabilities, list):
            self.error(
                "$.capabilities",
                "must explicitly declare one capability per knowledge point",
            )
            capabilities = []
        if len(capabilities) != len(expected):
            self.error(
                "$.capabilities",
                f"declares {len(capabilities)} capabilities for {len(expected)} knowledge points",
            )
        seen_capabilities: set[str] = set()
        for index, capability in enumerate(capabilities):
            location = f"$.capabilities[{index}]"
            if not isinstance(capability, dict):
                self.error(location, "capability must be an object")
                continue
            ref = capability.get("ref")
            if not isinstance(ref, dict):
                self.error(f"{location}.ref", "release-qualified capability reference is required")
                continue
            point_id = ref.get("capability_id")
            if not isinstance(point_id, str):
                self.error(f"{location}.ref.capability_id", "must be a string")
                continue
            if point_id in seen_capabilities:
                self.error(f"{location}.ref.capability_id", f"duplicate capability {point_id!r}")
            seen_capabilities.add(point_id)
            owner = expected.get(point_id)
            if owner is None:
                self.error(f"{location}.ref.capability_id", "must name an authored knowledge point")
                continue
            if ref.get("course_id") != course_id or ref.get("release_id") != release_id:
                self.error(f"{location}.ref", "must match the containing course release")
            if capability.get("type") != "knowledge_point":
                self.error(f"{location}.type", "must be 'knowledge_point'")
            if capability.get("title") != owner[1]:
                self.error(f"{location}.title", "must exactly match the knowledge-point title")
            if capability.get("rollup_node") != {
                "course_id": course_id,
                "node_id": owner[0],
            }:
                self.error(f"{location}.rollup_node", "must match the containing lesson node")
            criteria = capability.get("criteria")
            if not isinstance(criteria, list) or not criteria:
                self.error(f"{location}.criteria", "must declare at least one authored capability criterion")
            else:
                seen_criteria: set[str] = set()
                for criterion_index, criterion in enumerate(criteria):
                    criterion_location = f"{location}.criteria[{criterion_index}]"
                    if not isinstance(criterion, dict):
                        self.error(criterion_location, "criterion must be an object")
                        continue
                    criterion_id = criterion.get("id")
                    self._audit_id(criterion_id, f"{criterion_location}.id", "criterion")
                    if isinstance(criterion_id, str):
                        if criterion_id in seen_criteria:
                            self.error(f"{criterion_location}.id", f"duplicate criterion {criterion_id!r}")
                        seen_criteria.add(criterion_id)
                    for field in ("title", "description"):
                        if not _nonempty_string(criterion.get(field)):
                            self.error(f"{criterion_location}.{field}", "must be a non-empty string")
                    minimum = criterion.get("minimum_score")
                    if isinstance(minimum, bool) or not isinstance(minimum, (int, float)) or not 0 < minimum <= 1:
                        self.error(f"{criterion_location}.minimum_score", "must be in (0, 1]")
                self.capability_criteria[point_id] = seen_criteria
            policy = capability.get("evidence_policy")
            if not isinstance(policy, dict):
                self.error(f"{location}.evidence_policy", "authored evidence policy is required")
            else:
                for field in ("minimum_ready_observations", "minimum_independent_confirmations"):
                    value = policy.get(field)
                    if isinstance(value, bool) or not isinstance(value, int) or value < 1:
                        self.error(f"{location}.evidence_policy.{field}", "must be a positive integer")
                for field in ("minimum_acquisition", "minimum_confidence", "minimum_retention", "minimum_transfer", "minimum_fluency"):
                    value = policy.get(field)
                    if isinstance(value, bool) or not isinstance(value, (int, float)) or not 0 < value <= 1:
                        self.error(f"{location}.evidence_policy.{field}", "must be in (0, 1]")
            self.capability_owner[point_id] = owner[0]

        activities = data.get("activities")
        if not isinstance(activities, list):
            self.error(
                "$.activities", "must explicitly declare one lesson activity per node"
            )
            activities = []
        lessons: dict[str, list[tuple[int, dict[str, Any]]]] = defaultdict(list)
        for index, activity in enumerate(activities):
            if not isinstance(activity, dict):
                self.error(f"$.activities[{index}]", "activity must be an object")
                continue
            if activity.get("kind") == "lesson":
                node_id = activity.get("node_id")
                if not isinstance(node_id, str):
                    self.error(f"$.activities[{index}].node_id", "must be a string")
                    continue
                lessons[node_id].append((index, activity))
        for node_id, targets in node_targets.items():
            entries = lessons.get(node_id, [])
            if len(entries) != 1:
                self.error("$.activities", f"node {node_id!r} requires exactly one lesson activity")
                continue
            index, activity = entries[0]
            location = f"$.activities[{index}]"
            if activity.get("id") != f"lesson:{course_id}:{node_id}":
                self.error(f"{location}.id", "must use lesson:<course-id>:<node-id>")
            if (
                activity.get("version") != release_id
                or activity.get("release_id") != release_id
            ):
                self.error(location, "version and release_id must match the course release")
            if activity.get("course_id") != course_id:
                self.error(f"{location}.course_id", "must match the containing course")
            activity_targets = activity.get("capability_targets")
            if not isinstance(activity_targets, list) or sorted(
                activity_targets, key=lambda item: str(item)
            ) != sorted(targets, key=lambda item: str(item)):
                self.error(
                    f"{location}.capability_targets",
                    "must target exactly the node's capabilities",
                )
            self._audit_activity_prerequisites(activity, location, node_id)
        for node_id, entries in lessons.items():
            if node_id not in node_targets:
                for index, _ in entries:
                    self.error(f"$.activities[{index}].node_id", "lesson activity names an unknown node")

    def _audit_media_assets(self, assets: Any) -> None:
        if not isinstance(assets, list):
            self.error("$.media_assets", "must be an array")
            return
        for index, asset in enumerate(assets):
            location = f"$.media_assets[{index}]"
            if not isinstance(asset, dict):
                self.error(location, "media asset must be an object")
                continue
            asset_id = asset.get("id")
            self._audit_id(asset_id, f"{location}.id", "media asset")
            if isinstance(asset_id, str) and asset_id:
                if asset_id in self.media_assets:
                    self.error(f"{location}.id", f"duplicate media asset ID {asset_id!r}")
                self.media_assets[asset_id] = asset
            kind = asset.get("kind")
            if kind not in {"image", "video", "audio", "interactive"}:
                self.error(f"{location}.kind", f"unknown media kind {kind!r}")
            source = asset.get("src")
            if not _nonempty_string(source):
                self.error(f"{location}.src", "relative media file path is required")
            elif ":" in source or "\\" in source or Path(source).is_absolute() or ".." in Path(source).parts:
                self.error(f"{location}.src", "must be a confined path relative to the course graph")
            else:
                graph_directory = self.source.parent.resolve()
                candidate = (graph_directory / source).resolve()
                try:
                    candidate.relative_to(graph_directory)
                except ValueError:
                    self.error(f"{location}.src", "resolved path escapes the course graph directory")
                else:
                    if not candidate.is_file():
                        self.error(f"{location}.src", f"associated file does not exist: {source}")
            for field in ("mime_type", "alt", "caption", "transcript", "poster_asset_id", "fallback_asset_id"):
                value = asset.get(field)
                if value is not None and not isinstance(value, str):
                    self.error(f"{location}.{field}", "must be a string when present")
            if kind in {"image", "interactive"} and not _nonempty_string(asset.get("alt")):
                self.warn(f"{location}.alt", "instructional visual media should have meaningful alternative text")
            if kind in {"audio", "video"} and not _nonempty_string(asset.get("transcript")):
                self.warn(f"{location}.transcript", "add a transcript when sound or speech carries instructional meaning")
            metadata = asset.get("metadata")
            if metadata is not None and not isinstance(metadata, dict):
                self.error(f"{location}.metadata", "must be an object when present")

        for index, asset in enumerate(assets):
            if not isinstance(asset, dict):
                continue
            poster_id = asset.get("poster_asset_id")
            if _nonempty_string(poster_id):
                poster = self.media_assets.get(poster_id)
                if poster_id == asset.get("id"):
                    self.error(f"$.media_assets[{index}].poster_asset_id", "media asset cannot use itself as its poster")
                if poster is None:
                    self.error(f"$.media_assets[{index}].poster_asset_id", f"references missing media asset {poster_id!r}")
                elif poster.get("kind") != "image":
                    self.error(f"$.media_assets[{index}].poster_asset_id", "video poster must reference an image asset")
            fallback_id = asset.get("fallback_asset_id")
            if not _nonempty_string(fallback_id):
                continue
            fallback = self.media_assets.get(fallback_id)
            if fallback_id == asset.get("id"):
                self.error(f"$.media_assets[{index}].fallback_asset_id", "media asset cannot use itself as its fallback")
            if fallback is None:
                self.error(f"$.media_assets[{index}].fallback_asset_id", f"references missing media asset {fallback_id!r}")
            elif fallback.get("kind") != "image":
                self.error(f"$.media_assets[{index}].fallback_asset_id", "static fallback must reference an image asset")

    def _audit_media_references(self, references: Any, location: str) -> None:
        if not isinstance(references, list):
            self.error(location, "must be an array")
            return
        for index, reference in enumerate(references):
            reference_location = f"{location}[{index}]"
            if not isinstance(reference, dict):
                self.error(reference_location, "media reference must be an object")
                continue
            asset_id = reference.get("asset_id")
            if not isinstance(asset_id, str) or asset_id not in self.media_assets:
                self.error(f"{reference_location}.asset_id", f"references missing media asset {asset_id!r}")
            else:
                self.referenced_media_assets.add(asset_id)
            for field in ("role", "caption", "presentation"):
                value = reference.get(field)
                if value is not None and not isinstance(value, str):
                    self.error(f"{reference_location}.{field}", "must be a string when present")

    def _audit_unused_media_assets(self) -> None:
        used = set(self.referenced_media_assets)
        pending = list(used)
        while pending:
            asset_id = pending.pop()
            asset = self.media_assets.get(asset_id, {})
            for field in ("poster_asset_id", "fallback_asset_id"):
                related = asset.get(field)
                if isinstance(related, str) and related in self.media_assets and related not in used:
                    used.add(related)
                    pending.append(related)
        for asset_id in sorted(set(self.media_assets) - used):
            self.warn(
                f"$.media_assets[{asset_id!r}]",
                "declared media asset is unused by pages, posters, and fallbacks",
            )

    def _collect_node_ids(self, nodes: list[Any]) -> None:
        for index, raw_node in enumerate(nodes):
            location = f"$.nodes[{index}].id"
            if not isinstance(raw_node, dict):
                self.error(f"$.nodes[{index}]", "node must be an object")
                continue
            node_id = raw_node.get("id")
            if not isinstance(node_id, str) or not node_id:
                self.error(location, "node ID is required")
                continue
            if node_id in self.node_ids:
                self.error(location, f"duplicate node ID {node_id!r}")
            self.node_ids.add(node_id)

    def _audit_node(self, node: Any, location: str) -> None:
        if not isinstance(node, dict):
            return
        node_id = node.get("id") if isinstance(node.get("id"), str) else "<missing-node>"
        self._audit_id(node.get("id"), f"{location}.id", "node")

        title = node.get("title")
        if not _nonempty_string(title):
            self.error(f"{location}.title", "node title is required")
            title = ""
        elif CONJUNCTION_RE.search(title):
            self.warn(
                f"{location}.title",
                "title may advertise multiple targets; verify they are atomic knowledge points in one coherent lesson",
            )

        summary = node.get("summary")
        if summary is not None and not isinstance(summary, str):
            self.error(f"{location}.summary", "must be a string when present")
        elif not _nonempty_string(summary):
            self.warn(f"{location}.summary", "write one observable learner capability")

        tags = node.get("tags", [])
        if not isinstance(tags, list) or not all(isinstance(item, str) for item in tags):
            self.error(f"{location}.tags", "must be an array of strings")

        self._audit_media_references(node.get("media", []), f"{location}.media")

        knowledge_points = node.get("knowledge_points")
        if not isinstance(knowledge_points, list) or not knowledge_points:
            self.error(f"{location}.knowledge_points", "node must have at least one knowledge point")
            return

        for index, kp in enumerate(knowledge_points):
            self._audit_knowledge_point(
                kp,
                f"{location}.knowledge_points[{index}]",
                node_id,
                title,
            )

    def _audit_knowledge_point(
        self,
        kp: Any,
        location: str,
        node_id: str,
        node_title: str,
    ) -> None:
        if not isinstance(kp, dict):
            self.error(location, "knowledge point must be an object")
            return

        kp_id = kp.get("id")
        self._audit_id(kp_id, f"{location}.id", "knowledge point")
        if isinstance(kp_id, str) and kp_id:
            if kp_id in self.kp_owner:
                self.error(f"{location}.id", f"duplicate knowledge-point ID {kp_id!r}")
            self.kp_owner[kp_id] = node_id
        else:
            kp_id = "<missing-kp>"

        kp_title = kp.get("title")
        if not _nonempty_string(kp_title):
            self.error(f"{location}.title", "knowledge-point title is required")
            kp_title = ""
        elif CONJUNCTION_RE.search(kp_title):
            self.warn(
                f"{location}.title",
                "knowledge-point title may combine independently assessable concepts",
            )

        exposition = kp.get("exposition")
        if not _nonempty_string(exposition):
            self.error(f"{location}.exposition", "non-empty exposition is required")
        else:
            self._scan_generic(exposition, f"{location}.exposition")
            definition_targets = _definition_targets(exposition)
            if len(definition_targets) >= 2:
                self.definition_bundles.append(
                    (node_id, f"{location}.exposition", tuple(definition_targets))
                )

        canonical_example = kp.get("example")
        if not _nonempty_string(canonical_example):
            self.error(f"{location}.example", "a concrete canonical worked example is required")
        else:
            self._scan_generic(canonical_example, f"{location}.example")
            self._remember_example(canonical_example, location, node_title, kp_title)

        examples = kp.get("examples")
        if examples is not None:
            if not isinstance(examples, list) or not all(isinstance(item, str) for item in examples):
                self.error(f"{location}.examples", "must be an array of strings")
            else:
                if examples and canonical_example != examples[0]:
                    self.error(
                        f"{location}.examples[0]",
                        "must equal the canonical `example` field",
                    )
                for index, example in enumerate(examples):
                    self._scan_generic(example, f"{location}.examples[{index}]")
                    if index > 0:
                        self._remember_example(
                            example,
                            f"{location}.examples[{index}]",
                            node_title,
                            kp_title,
                        )

        self._audit_media_references(kp.get("media", []), f"{location}.media")
        example_media = kp.get("example_media", [])
        if not isinstance(example_media, list):
            self.error(f"{location}.example_media", "must be an array")
        else:
            normalized_examples = []
            for candidate in [canonical_example, *(examples if isinstance(examples, list) else [])]:
                if _nonempty_string(candidate) and candidate.strip() not in normalized_examples:
                    normalized_examples.append(candidate.strip())
            for index, attachment in enumerate(example_media):
                attachment_location = f"{location}.example_media[{index}]"
                if not isinstance(attachment, dict):
                    self.error(attachment_location, "example media attachment must be an object")
                    continue
                example_index = attachment.get("example_index")
                if isinstance(example_index, bool) or not isinstance(example_index, int) or not 0 <= example_index < len(normalized_examples):
                    self.error(f"{attachment_location}.example_index", "must name a zero-based normalized example index")
                self._audit_media_references(attachment.get("media", []), f"{attachment_location}.media")

        key_prerequisites = kp.get("key_prerequisites", [])
        if not isinstance(key_prerequisites, list):
            self.error(f"{location}.key_prerequisites", "must be an array of capability references")
        else:
            for index, prerequisite in enumerate(key_prerequisites):
                prerequisite_location = f"{location}.key_prerequisites[{index}]"
                parsed = self._audit_capability_ref(prerequisite, prerequisite_location)
                if parsed is None or parsed[0] != self.course_id:
                    continue
                prerequisite_node = self.capability_owner.get(parsed[2])
                if prerequisite_node is not None:
                    self.key_prerequisites.append((prerequisite_node, node_id, prerequisite_location))

        if "questions" in kp:
            self.error(
                f"{location}.questions",
                "unsupported legacy field; migrate every assessment to a structured problem",
            )

        problems = kp.get("problems", [])
        if not isinstance(problems, list):
            self.error(f"{location}.problems", "must be an array")
            return
        if len(problems) < self.min_problems:
            self.warn(
                f"{location}.problems",
                f"fewer than {self.min_problems} complementary application problems; mark as thin rather than pad",
            )
        review_problem_count = sum(
            isinstance(problem, dict) and problem.get("reserved_for_review") is True
            for problem in problems
        )
        acquisition_problem_count = sum(
            isinstance(problem, dict) and problem.get("reserved_for_review") is False
            for problem in problems
        )
        if review_problem_count < self.min_review_problems:
            self.error(
                f"{location}.problems",
                f"fewer than {self.min_review_problems} problems are reserved for spaced review",
            )
        if acquisition_problem_count == 0:
            self.error(
                f"{location}.problems",
                "no problems are explicitly available for initial acquisition",
            )
        minimum_acquisition_problems = max(1, self.min_problems - self.min_review_problems)
        if acquisition_problem_count < minimum_acquisition_problems:
            self.warn(
                f"{location}.problems",
                f"fewer than {minimum_acquisition_problems} problems remain available during initial learning",
            )
        for index, problem in enumerate(problems):
            self._audit_problem(
                problem,
                f"{location}.problems[{index}]",
                node_title,
                kp_title,
            )

    def _audit_problem(
        self,
        problem: Any,
        location: str,
        node_title: str,
        kp_title: str,
    ) -> None:
        if not isinstance(problem, dict):
            self.error(location, "problem must be an object")
            return

        problem_id = problem.get("id")
        self._audit_id(problem_id, f"{location}.id", "problem")
        if isinstance(problem_id, str) and problem_id:
            if problem_id in self.problem_ids:
                self.error(f"{location}.id", f"duplicate problem ID {problem_id!r}")
            self.problem_ids.add(problem_id)
        else:
            problem_id = "<missing-problem>"

        prompt = problem.get("prompt")
        if not _nonempty_string(prompt):
            self.error(f"{location}.prompt", "non-empty prompt is required")
            prompt = ""
        else:
            self._scan_generic(prompt, f"{location}.prompt")
            if RECALL_STEM_RE.search(prompt):
                self.warn(
                    f"{location}.prompt",
                    "recall-style stem; verify that a concrete case prevents copyable restatement",
                )
            fingerprint = _template_fingerprint(prompt, (node_title, kp_title))
            if len(fingerprint) >= 30:
                self.template_prompts[fingerprint].append(f"{location}.prompt")

        for field in ("correct_answer", "rubric", "sample_answer"):
            value = problem.get(field)
            if value is not None and not isinstance(value, str):
                self.error(f"{location}.{field}", "must be a string when present")

        reserved_for_review = problem.get("reserved_for_review")
        if not isinstance(reserved_for_review, bool):
            self.error(
                f"{location}.reserved_for_review",
                "must be explicitly set to true or false",
            )

        problem_type = problem.get("type")
        if problem_type == "multiple_choice":
            self._audit_multiple_choice(problem, location, problem_id, node_title, kp_title)
        elif problem_type == "written":
            choices = problem.get("choices")
            if choices is not None and not isinstance(choices, list):
                self.error(f"{location}.choices", "must be an array when present")
            elif choices:
                self.error(f"{location}.choices", "written problems must not define choices")
            if not _nonempty_string(problem.get("rubric")):
                self.error(f"{location}.rubric", "written problem requires a concept-specific rubric")
        else:
            self.error(
                f"{location}.type",
                "must be `multiple_choice` or `written`",
            )

        for field in ("rubric", "sample_answer"):
            value = problem.get(field)
            if isinstance(value, str):
                self._scan_generic(value, f"{location}.{field}")
                fingerprint = _template_fingerprint(value, (node_title, kp_title))
                if len(fingerprint) >= 30:
                    self.support_text_templates[fingerprint].append(f"{location}.{field}")

        self._audit_media_references(problem.get("media", []), f"{location}.media")

    def _audit_multiple_choice(
        self,
        problem: dict[str, Any],
        location: str,
        problem_id: str,
        node_title: str,
        kp_title: str,
    ) -> None:
        choices = problem.get("choices")
        if not isinstance(choices, list) or len(choices) < 2:
            self.error(f"{location}.choices", "multiple-choice problem needs at least two choices")
            return

        choice_ids: list[str] = []
        choice_positions: dict[str, int] = {}
        choice_texts: list[str] = []
        for index, choice in enumerate(choices):
            choice_location = f"{location}.choices[{index}]"
            if not isinstance(choice, dict):
                self.error(choice_location, "choice must be an object")
                continue
            choice_id = choice.get("id")
            choice_text = choice.get("text")
            if not _nonempty_string(choice_id):
                self.error(f"{choice_location}.id", "choice ID is required")
            else:
                choice_ids.append(choice_id)
                choice_positions[choice_id] = index + 1
            if not _nonempty_string(choice_text):
                self.error(f"{choice_location}.text", "choice text is required")
            else:
                choice_texts.append(choice_text)
                self._scan_generic(choice_text, f"{choice_location}.text")

        if len(choice_ids) != len(set(choice_ids)):
            self.error(f"{location}.choices", "choice IDs must be unique")
        normalized_texts = [_normalize_case_sensitive_text(text) for text in choice_texts]
        if len(normalized_texts) != len(set(normalized_texts)):
            self.error(f"{location}.choices", "choice texts must be unique")

        correct_answer = problem.get("correct_answer")
        if not isinstance(correct_answer, str) or correct_answer not in choice_ids:
            self.error(
                f"{location}.correct_answer",
                "must name one of the choice IDs",
            )
        else:
            self.mc_answers.append((problem_id, choice_positions[correct_answer]))

        if not _nonempty_string(problem.get("rubric")):
            self.error(f"{location}.rubric", "multiple-choice problem requires a rubric")

        if choice_texts:
            fingerprint = "\u241f".join(
                _template_fingerprint(text, (node_title, kp_title)) for text in choice_texts
            )
            self.choice_sets[fingerprint].append(f"{location}.choices")

    def _audit_capability_ref(
        self, value: Any, location: str
    ) -> tuple[str, str, str] | None:
        if not isinstance(value, dict):
            self.error(location, "must be a {course_id, release_id, capability_id} object")
            return None
        course_id = value.get("course_id")
        release_id = value.get("release_id")
        capability_id = value.get("capability_id")
        self._audit_id(course_id, f"{location}.course_id", "course")
        self._audit_id(capability_id, f"{location}.capability_id", "capability")
        if not _nonempty_string(release_id):
            self.error(f"{location}.release_id", "immutable release ID is required")
        if not all(isinstance(item, str) and item for item in (course_id, release_id, capability_id)):
            return None
        if course_id == self.course_id:
            if release_id != self.release_id:
                self.error(location, "local capability reference must use the containing course release")
            if capability_id not in self.capability_owner:
                self.error(f"{location}.capability_id", f"references missing local capability {capability_id!r}")
        return course_id, release_id, capability_id

    def _audit_activity_prerequisites(
        self, activity: dict[str, Any], location: str, target_node: str
    ) -> None:
        requirements = activity.get("prerequisite_capabilities", [])
        if not isinstance(requirements, list):
            self.error(f"{location}.prerequisite_capabilities", "must be an array")
            requirements = []
        for index, requirement in enumerate(requirements):
            requirement_location = f"{location}.prerequisite_capabilities[{index}]"
            if not isinstance(requirement, dict):
                self.error(requirement_location, "must be a capability requirement object")
                continue
            parsed = self._audit_capability_ref(
                requirement.get("capability"), f"{requirement_location}.capability"
            )
            if requirement.get("minimum_level") not in {
                "ready_to_layer", "independently_confirmed", "durable", "automatic"
            }:
                self.error(
                    f"{requirement_location}.minimum_level",
                    "must name an authored capability level",
                )
            if parsed is None:
                continue
            source_course, _, source_capability = parsed
            if source_course == self.course_id:
                source_node = self.capability_owner.get(source_capability)
                if source_node is not None:
                    self._record_projected_edge(source_node, target_node, "prerequisite", requirement_location)
            else:
                self.inter_course_prerequisite_targets.add(target_node)

        completions = activity.get("completion_prerequisites", [])
        if not isinstance(completions, list):
            self.error(f"{location}.completion_prerequisites", "must be an array")
            completions = []
        for index, completion in enumerate(completions):
            completion_location = f"{location}.completion_prerequisites[{index}]"
            if not isinstance(completion, dict):
                self.error(completion_location, "must be an activity reference object")
                continue
            activity_id = completion.get("id")
            version = completion.get("version")
            if not _nonempty_string(activity_id) or not _nonempty_string(version):
                self.error(completion_location, "completion prerequisite requires id and version")
                continue
            parts = activity_id.split(":")
            if len(parts) != 3 or parts[0] != "lesson":
                self.error(f"{completion_location}.id", "lesson completion prerequisite must use lesson:<course-id>:<node-id>")
                continue
            source_course, source_node = parts[1], parts[2]
            if source_course == self.course_id:
                if version != self.release_id:
                    self.error(f"{completion_location}.version", "local completion prerequisite must use the containing release")
                self._record_projected_edge(source_node, target_node, "prerequisite", completion_location)
            else:
                self.inter_course_prerequisite_targets.add(target_node)

    def _record_projected_edge(
        self, from_node: str, to_node: str, kind: str, location: str
    ) -> None:
        if from_node == to_node:
            self.error(location, f"{kind} relation projects to a self-dependent lesson node")
            return
        if kind == "prerequisite":
            if to_node not in self.prerequisites[from_node]:
                self.prerequisites[from_node].add(to_node)
                self.prerequisite_edges.append((from_node, to_node, location))
        elif kind == "encompassing":
            if not any(left == from_node and right == to_node for left, right, _ in self.encompassing_edges):
                self.encompassing_edges.append((from_node, to_node, location))

    def _audit_capability_edges(self, edges: list[Any]) -> None:
        seen: set[tuple[str, str, str]] = set()
        for index, edge in enumerate(edges):
            location = f"$.capability_edges[{index}]"
            if not isinstance(edge, dict):
                self.error(location, "capability edge must be an object")
                continue
            source = self._audit_capability_ref(edge.get("from"), f"{location}.from")
            target = self._audit_capability_ref(edge.get("to"), f"{location}.to")
            kind = edge.get("kind")
            if kind not in {"prerequisite", "association", "encompassing"}:
                self.error(f"{location}.kind", f"unknown edge kind {kind!r}")
                continue
            if source is None or target is None:
                continue
            if source == target:
                self.error(location, "self edge is not allowed")
            if self.course_id not in {source[0], target[0]}:
                self.error(location, "declaring course must contain one capability edge endpoint")
            if source[0] != target[0]:
                if kind == "prerequisite" and target[0] != self.course_id:
                    self.error(location, "cross-course prerequisite belongs to the dependent target course")
                elif kind == "encompassing" and source[0] != self.course_id:
                    self.error(location, "cross-course encompassing edge belongs to the richer source course")
                elif kind == "association" and self.course_id != min(source[0], target[0]):
                    self.error(location, "cross-course association belongs to the lexicographically first course")

            source_key = "\0".join(source)
            target_key = "\0".join(target)
            if kind == "association" and target_key < source_key:
                source_key, target_key = target_key, source_key
            key = (source_key, target_key, kind)
            if key in seen:
                self.error(location, f"duplicate capability edge {key!r}")
            seen.add(key)

            minimum_level = edge.get("minimum_level")
            if kind == "prerequisite":
                if minimum_level not in {
                    "ready_to_layer", "independently_confirmed", "durable", "automatic"
                }:
                    self.error(f"{location}.minimum_level", "prerequisite edge requires a valid capability level")
            elif minimum_level not in (None, ""):
                self.error(f"{location}.minimum_level", "only prerequisite edges may declare minimum_level")

            mappings = edge.get("criterion_mappings", [])
            if kind != "encompassing":
                if mappings not in (None, []):
                    self.error(f"{location}.criterion_mappings", "only encompassing edges may map criteria")
            elif not isinstance(mappings, list) or not mappings:
                self.error(f"{location}.criterion_mappings", "encompassing edge requires criterion mappings")
            else:
                seen_targets: set[str] = set()
                for mapping_index, mapping in enumerate(mappings):
                    mapping_location = f"{location}.criterion_mappings[{mapping_index}]"
                    if not isinstance(mapping, dict):
                        self.error(mapping_location, "criterion mapping must be an object")
                        continue
                    from_criterion = mapping.get("from_criterion")
                    to_criterion = mapping.get("to_criterion")
                    if not _nonempty_string(from_criterion) or not _nonempty_string(to_criterion):
                        self.error(mapping_location, "requires from_criterion and to_criterion")
                        continue
                    if to_criterion in seen_targets:
                        self.error(f"{mapping_location}.to_criterion", "target criterion may be mapped only once")
                    seen_targets.add(to_criterion)
                    if source[0] == self.course_id and from_criterion not in self.capability_criteria.get(source[2], set()):
                        self.error(f"{mapping_location}.from_criterion", "references an unknown source criterion")
                    if target[0] == self.course_id and to_criterion not in self.capability_criteria.get(target[2], set()):
                        self.error(f"{mapping_location}.to_criterion", "references an unknown target criterion")
                if target[0] == self.course_id and seen_targets != self.capability_criteria.get(target[2], set()):
                    self.error(f"{location}.criterion_mappings", "must cover every target criterion exactly once")

            weight = edge.get("weight", 0)
            if isinstance(weight, bool) or not isinstance(weight, (int, float)) or weight < 0:
                self.error(f"{location}.weight", "must be a non-negative number")
            elif kind == "encompassing" and weight > 1:
                self.error(f"{location}.weight", "encompassing weight must be at most 1")
            metadata = edge.get("metadata")
            if metadata is not None and not isinstance(metadata, dict):
                self.error(f"{location}.metadata", "must be an object when present")
            if kind in {"prerequisite", "encompassing"} and not _edge_label(edge):
                self.warn(f"{location}.metadata.label", f"{kind} edge lacks a dependency witness")

            if source[0] == self.course_id and target[0] == self.course_id:
                from_node = self.capability_owner.get(source[2])
                to_node = self.capability_owner.get(target[2])
                if from_node is not None and to_node is not None:
                    self._record_projected_edge(from_node, to_node, kind, location)
            elif kind == "prerequisite" and target[0] == self.course_id:
                target_node = self.capability_owner.get(target[2])
                if target_node is not None:
                    self.inter_course_prerequisite_targets.add(target_node)

    def _audit_edges(self, edges: list[Any]) -> None:
        seen: set[tuple[str, str, str]] = set()
        pair_kinds: dict[tuple[str, str], set[str]] = defaultdict(set)
        association_pairs: set[tuple[str, str]] = set()
        nonassociation_pairs: set[tuple[str, str]] = set()
        for index, edge in enumerate(edges):
            location = f"$.edges[{index}]"
            if not isinstance(edge, dict):
                self.error(location, "edge must be an object")
                continue
            from_id = edge.get("from")
            to_id = edge.get("to")
            kind = edge.get("kind")
            if not isinstance(from_id, str) or from_id not in self.node_ids:
                self.error(f"{location}.from", f"references missing node {from_id!r}")
            if not isinstance(to_id, str) or to_id not in self.node_ids:
                self.error(f"{location}.to", f"references missing node {to_id!r}")
            if kind not in {"prerequisite", "association", "encompassing"}:
                self.error(f"{location}.kind", f"unknown edge kind {kind!r}")
                continue
            if from_id == to_id and isinstance(from_id, str):
                self.error(location, "self edge is not allowed")

            from_key = str(from_id)
            to_key = str(to_id)
            unordered_pair = tuple(sorted((from_key, to_key)))
            if kind == "association":
                key = (unordered_pair[0], unordered_pair[1], kind)
                association_pairs.add(unordered_pair)
            else:
                key = (from_key, to_key, kind)
                nonassociation_pairs.add(unordered_pair)
            if key in seen:
                self.error(location, f"duplicate edge {key!r}")
            seen.add(key)
            pair_kinds[(from_key, to_key)].add(kind)

            metadata = edge.get("metadata")
            if metadata is not None and not isinstance(metadata, dict):
                self.error(f"{location}.metadata", "must be an object when present")
            elif isinstance(metadata, dict) and "label" in metadata and not isinstance(
                metadata["label"], str
            ):
                self.error(f"{location}.metadata.label", "must be a string when present")

            weight = edge.get("weight", 1)
            if not isinstance(weight, (int, float)) or isinstance(weight, bool) or weight <= 0:
                self.error(f"{location}.weight", "must be a positive number")
            elif kind == "encompassing" and weight > 1:
                self.error(f"{location}.weight", "encompassing weight must be at most 1")

            label = _edge_label(edge)
            if kind in {"prerequisite", "encompassing"} and not label:
                self.warn(f"{location}.metadata.label", f"{kind} edge lacks a dependency witness")

            if kind == "prerequisite" and isinstance(from_id, str) and isinstance(to_id, str):
                self.prerequisites[from_id].add(to_id)
                self.prerequisite_edges.append((from_id, to_id, location))
            elif kind == "encompassing" and isinstance(from_id, str) and isinstance(to_id, str):
                self.encompassing_edges.append((from_id, to_id, location))

        for pair, kinds in pair_kinds.items():
            if len(kinds) > 1:
                self.warn(
                    "$.edges",
                    f"node pair {pair[0]!r} -> {pair[1]!r} has multiple edge kinds {sorted(kinds)!r}",
                )
        for pair in sorted(association_pairs & nonassociation_pairs):
            self.warn(
                "$.edges",
                f"association coexists with a directed edge between {pair[0]!r} and {pair[1]!r}",
            )

    def _audit_inter_course_edges(self, edges: Any, declaring_course_id: Any) -> None:
        if not isinstance(edges, list):
            self.error("$.inter_course_edges", "must be an array")
            return
        seen: set[tuple[str, str, str]] = set()
        for index, edge in enumerate(edges):
            location = f"$.inter_course_edges[{index}]"
            if not isinstance(edge, dict):
                self.error(location, "inter-course edge must be an object")
                continue
            endpoints: dict[str, tuple[Any, Any]] = {}
            for field in ("from", "to"):
                endpoint = edge.get(field)
                endpoint_location = f"{location}.{field}"
                if not isinstance(endpoint, dict):
                    self.error(endpoint_location, "must be a {course_id, node_id} object")
                    endpoints[field] = (None, None)
                    continue
                course_id = endpoint.get("course_id")
                node_id = endpoint.get("node_id")
                self._audit_id(course_id, f"{endpoint_location}.course_id", "course")
                self._audit_id(node_id, f"{endpoint_location}.node_id", "node")
                endpoints[field] = (course_id, node_id)

            from_course, from_node = endpoints.get("from", (None, None))
            to_course, to_node = endpoints.get("to", (None, None))
            if isinstance(from_course, str) and isinstance(to_course, str):
                if from_course == to_course:
                    self.error(location, "inter-course edge must connect different courses")
                if declaring_course_id not in {from_course, to_course}:
                    self.error(
                        location,
                        "declaring course must contain one inter-course edge endpoint",
                    )
            if from_course == declaring_course_id and isinstance(from_node, str) and from_node not in self.node_ids:
                self.error(f"{location}.from.node_id", f"references missing local node {from_node!r}")
            if to_course == declaring_course_id and isinstance(to_node, str) and to_node not in self.node_ids:
                self.error(f"{location}.to.node_id", f"references missing local node {to_node!r}")

            kind = edge.get("kind")
            if kind not in {"prerequisite", "association", "encompassing"}:
                self.error(f"{location}.kind", f"unknown edge kind {kind!r}")
                continue
            if (
                kind == "prerequisite"
                and to_course == declaring_course_id
                and isinstance(to_node, str)
            ):
                self.inter_course_prerequisite_targets.add(to_node)
            from_key = f"{from_course}\0{from_node}"
            to_key = f"{to_course}\0{to_node}"
            if kind == "association" and to_key < from_key:
                from_key, to_key = to_key, from_key
            key = (from_key, to_key, kind)
            if key in seen:
                self.error(location, f"duplicate inter-course edge {key!r}")
            seen.add(key)

            weight = edge.get("weight", 1)
            if not isinstance(weight, (int, float)) or isinstance(weight, bool) or weight <= 0:
                self.error(f"{location}.weight", "must be a positive number")
            elif kind == "encompassing" and weight > 1:
                self.error(f"{location}.weight", "encompassing weight must be at most 1")

            metadata = edge.get("metadata")
            if metadata is not None and not isinstance(metadata, dict):
                self.error(f"{location}.metadata", "must be an object when present")
            elif isinstance(metadata, dict) and "label" in metadata and not isinstance(metadata["label"], str):
                self.error(f"{location}.metadata.label", "must be a string when present")
            if kind in {"prerequisite", "encompassing"} and not _edge_label(edge):
                self.warn(f"{location}.metadata.label", f"{kind} edge lacks a dependency witness")

            expected_owner = None
            if kind == "prerequisite":
                expected_owner = to_course
            elif kind == "encompassing":
                expected_owner = from_course
            elif isinstance(from_course, str) and isinstance(to_course, str):
                expected_owner = min(from_course, to_course)
            if expected_owner is not None and declaring_course_id != expected_owner:
                self.warn(
                    location,
                    f"single-owner convention places this {kind} edge in course {expected_owner!r}",
                )

    def _audit_graph_invariants(self) -> None:
        cycle_blocked = _cycle_blocked_nodes(self.node_ids, self.prerequisites)
        if cycle_blocked:
            preview = ", ".join(cycle_blocked[:10])
            suffix = "..." if len(cycle_blocked) > 10 else ""
            self.error(
                "$.edges",
                f"prerequisite graph contains a cycle; unresolved nodes: {preview}{suffix}",
            )

        for prereq, node_id, location in self.key_prerequisites:
            if prereq not in self.node_ids:
                self.error(location, f"dangling key prerequisite {prereq!r}")
            elif prereq == node_id:
                self.error(location, "knowledge point cannot remediate to its own node")
            elif not _has_path(self.prerequisites, prereq, node_id):
                self.error(
                    location,
                    f"key prerequisite {prereq!r} has no prerequisite path to {node_id!r}",
                )

        for from_id, to_id, location in self.encompassing_edges:
            if _has_path(self.prerequisites, from_id, to_id):
                self.error(
                    location,
                    "encompassing edge points from an earlier prerequisite toward its dependent; reverse or remove it",
                )
            elif not _has_path(self.prerequisites, to_id, from_id):
                self.warn(
                    location,
                    "encompassing target is not an earlier prerequisite; verify actual problem-level review evidence",
                )

        for from_id, to_id, location in self.prerequisite_edges:
            if _has_path(self.prerequisites, from_id, to_id, skip=(from_id, to_id)):
                self.warn(
                    location,
                    "direct prerequisite duplicates a transitive path; keep only with a remediation rationale",
                )

    def _audit_course_orientation(self, nodes: list[Any]) -> None:
        orientations: list[tuple[int, dict[str, Any]]] = []
        for index, node in enumerate(nodes):
            if not isinstance(node, dict):
                continue
            tags = node.get("tags", [])
            if isinstance(tags, list) and COURSE_ORIENTATION_TAG in tags:
                orientations.append((index, node))

        if not orientations:
            self.warn(
                "$.nodes",
                "missing a gentle lesson tagged 'course-orientation'; add one motivating destination before implementation detail",
            )
            return
        if len(orientations) > 1:
            locations = ", ".join(f"$.nodes[{index}]" for index, _ in orientations)
            self.error(
                locations,
                "exactly one lesson may be tagged 'course-orientation'",
            )

        index, node = orientations[0]
        location = f"$.nodes[{index}]"
        node_id = node.get("id")
        if index != 0:
            self.warn(
                location,
                "course-orientation should be the first node in the array for authoring and graph-viewer clarity",
            )
        incoming = {
            to_id
            for _, to_id, _ in self.prerequisite_edges
            if isinstance(to_id, str)
        } | self.inter_course_prerequisite_targets
        if node_id in incoming:
            self.error(
                location,
                "course-orientation has an incoming prerequisite and cannot be the learner's opening frontier lesson",
            )

        knowledge_points = node.get("knowledge_points")
        if isinstance(knowledge_points, list) and len(knowledge_points) != 1:
            self.warn(
                f"{location}.knowledge_points",
                "course-orientation should normally contain one real motivating capability, not a compressed syllabus",
            )
        if not isinstance(knowledge_points, list) or not knowledge_points:
            return
        first_kp = knowledge_points[0]
        if not isinstance(first_kp, dict):
            return
        exposition = first_kp.get("exposition")
        if not isinstance(exposition, str):
            return
        word_count = len(re.findall(r"\b\w+[\w'-]*\b", exposition))
        if word_count > 225:
            self.warn(
                f"{location}.knowledge_points[0].exposition",
                f"course-orientation is {word_count} words; keep the opening near one short screen and defer detail",
            )
        emphasized_terms = {
            _normalize_text(match)
            for match in re.findall(r"\*\*([^*]+)\*\*", exposition)
            if match.strip()
        }
        if len(emphasized_terms) > 3:
            self.warn(
                f"{location}.knowledge_points[0].exposition",
                f"course-orientation emphasizes {len(emphasized_terms)} technical terms; avoid a front-loaded glossary",
            )
        inline_identifiers = {
            match.strip()
            for match in re.findall(r"(?<!`)`([^`\n]+)`(?!`)", exposition)
            if match.strip()
        }
        if len(inline_identifiers) > 8:
            self.warn(
                f"{location}.knowledge_points[0].exposition",
                f"course-orientation introduces {len(inline_identifiers)} code fragments or identifiers; defer implementation detail",
            )

    def _audit_prerequisite_definition_bundles(self) -> None:
        prerequisite_sources = {from_id for from_id, _, _ in self.prerequisite_edges}
        prerequisite_targets = {to_id for _, to_id, _ in self.prerequisite_edges}
        roots = self.node_ids - prerequisite_targets
        early_gate_nodes = prerequisite_sources | roots
        for node_id, location, targets in self.definition_bundles:
            if node_id not in early_gate_nodes:
                continue
            preview = ", ".join(repr(target) for target in targets[:4])
            suffix = "..." if len(targets) > 4 else ""
            self.warn(
                location,
                "root or prerequisite exposition defines multiple candidate capability targets "
                f"({preview}{suffix}); apply the independent-failure test and give each split target its own examples and 4+2 problem bank",
            )

    def _audit_cross_node_templates(self) -> None:
        self._warn_repeated_fingerprints(
            self.template_prompts,
            "problem prompt template repeats across nodes",
        )
        self._warn_repeated_fingerprints(
            self.choice_sets,
            "choice set repeats across problems",
        )
        self._warn_repeated_fingerprints(
            self.example_templates,
            "example template repeats across nodes",
        )
        self._warn_repeated_fingerprints(
            self.support_text_templates,
            "rubric or sample-answer template repeats across problems",
        )

        if len(self.mc_answers) >= 8:
            counts = Counter(position for _, position in self.mc_answers)
            position, count = counts.most_common(1)[0]
            share = count / len(self.mc_answers)
            if share >= 0.70:
                self.warn(
                    "$.nodes[*].knowledge_points[*].problems",
                    f"correct choice is in position {position} for {count}/{len(self.mc_answers)} multiple-choice problems ({share:.0%})",
                )

    def _warn_repeated_fingerprints(
        self,
        groups: dict[str, list[str]],
        message: str,
    ) -> None:
        for locations in groups.values():
            if len(locations) < 2:
                continue
            preview = ", ".join(locations[:3])
            suffix = "..." if len(locations) > 3 else ""
            self.warn(preview, f"{message} ({len(locations)} occurrences){suffix}")

    def _scan_generic(self, text: str, location: str) -> None:
        for label, pattern in GENERIC_PATTERNS:
            if pattern.search(text):
                self.error(location, label)

    def _remember_example(
        self,
        example: str,
        location: str,
        node_title: str,
        kp_title: str,
    ) -> None:
        fingerprint = _template_fingerprint(example, (node_title, kp_title))
        if len(fingerprint) >= 30:
            self.example_templates[fingerprint].append(location)

    def _audit_id(self, value: Any, location: str, label: str) -> None:
        if not isinstance(value, str) or not value:
            self.error(location, f"{label} ID is required")
        elif not ID_RE.fullmatch(value):
            self.error(location, f"{label} ID must be lowercase hyphen-case, got {value!r}")


def _nonempty_string(value: Any) -> bool:
    return isinstance(value, str) and bool(value.strip())


def _normalize_text(text: str) -> str:
    return re.sub(r"\s+", " ", text.strip().lower())


def _normalize_case_sensitive_text(text: str) -> str:
    return re.sub(r"\s+", " ", text.strip())


def _definition_targets(text: str) -> list[str]:
    targets: list[str] = []
    seen: set[str] = set()
    for match in DEFINITION_TARGET_RE.finditer(text):
        target = re.sub(r"\*\*", "", match.group(1)).strip(" `*_:-")
        normalized = _normalize_text(target)
        if normalized and normalized not in seen:
            seen.add(normalized)
            targets.append(target)
    return targets


def _template_fingerprint(text: str, labels: Iterable[str]) -> str:
    result = _normalize_text(text)
    normalized_labels = sorted(
        {_normalize_text(label) for label in labels if isinstance(label, str) and len(label.strip()) >= 4},
        key=len,
        reverse=True,
    )
    for label in normalized_labels:
        result = re.sub(rf"(?<![a-z0-9]){re.escape(label)}(?![a-z0-9])", "<target>", result)
    return result


def _edge_label(edge: dict[str, Any]) -> str:
    metadata = edge.get("metadata")
    if not isinstance(metadata, dict):
        return ""
    label = metadata.get("label")
    return label.strip() if isinstance(label, str) else ""


def _has_path(
    adjacency: dict[str, set[str]],
    start: str,
    target: str,
    skip: tuple[str, str] | None = None,
) -> bool:
    if start == target:
        return True
    queue: deque[str] = deque([start])
    seen = {start}
    while queue:
        current = queue.popleft()
        for neighbor in adjacency.get(current, set()):
            if skip == (current, neighbor):
                continue
            if neighbor == target:
                return True
            if neighbor not in seen:
                seen.add(neighbor)
                queue.append(neighbor)
    return False


def _cycle_blocked_nodes(nodes: set[str], adjacency: dict[str, set[str]]) -> list[str]:
    indegree = {node: 0 for node in nodes}
    for from_id in nodes:
        for to_id in adjacency.get(from_id, set()):
            if to_id in indegree:
                indegree[to_id] += 1

    queue: deque[str] = deque(sorted(node for node, degree in indegree.items() if degree == 0))
    processed: set[str] = set()
    while queue:
        node = queue.popleft()
        processed.add(node)
        for neighbor in adjacency.get(node, set()):
            if neighbor not in indegree:
                continue
            indegree[neighbor] -= 1
            if indegree[neighbor] == 0:
                queue.append(neighbor)

    return sorted(nodes - processed)


def _load_json(path: Path) -> Any:
    with path.open("r", encoding="utf-8") as handle:
        return json.load(handle)


def _audit_source_map(path: Path, data: Any, course: dict[str, Any], auditor: Auditor) -> None:
    location = f"source-map:{path}"
    if not isinstance(data, dict):
        auditor.error(location, "source map must be an object")
        return
    if data.get("schema_version") != SOURCE_MAP_SCHEMA_VERSION:
        auditor.error(f"{location}.schema_version", f"must be {SOURCE_MAP_SCHEMA_VERSION}")
    if data.get("course_id") != course.get("id"):
        auditor.error(f"{location}.course_id", "must match the course ID")
    if data.get("release_id") != course.get("release_id"):
        auditor.error(f"{location}.release_id", "must match the course release ID")
    if not isinstance(data.get("scope"), list) or not data.get("scope"):
        auditor.error(f"{location}.scope", "must be a non-empty array")
    learner_contract = data.get("learner_contract")
    if not isinstance(learner_contract, dict):
        learner_contract = {}
    target_learner = data.get("target_learner", learner_contract.get("target"))
    if not _nonempty_string(target_learner):
        auditor.error(f"{location}.target_learner", "target learner is required")
    modalities = data.get(
        "available_modalities",
        data.get("modalities", learner_contract.get("modalities")),
    )
    if not isinstance(modalities, list) or not modalities or not all(
        _nonempty_string(item) for item in modalities
    ):
        auditor.error(
            f"{location}.available_modalities",
            "must be a non-empty array of strings",
        )
    assumptions = data.get("assumed_knowledge", learner_contract.get("assumed_knowledge"))
    if not isinstance(assumptions, list) or not all(
        _nonempty_string(item) for item in assumptions
    ):
        auditor.error(
            f"{location}.assumed_knowledge",
            "must be an array of strings (empty is allowed)",
        )
    tools_required = data.get("tools_required", [])
    if not isinstance(tools_required, list) or not all(
        _nonempty_string(item) for item in tools_required
    ):
        auditor.error(f"{location}.tools_required", "must be an array of strings")
    entries = data.get("entries")
    if not isinstance(entries, list) or not entries:
        auditor.error(f"{location}.entries", "must be a non-empty array")
        return

    valid_dispositions = {"teach", "assumed", "excluded-with-reason", "inferred-prerequisite"}
    valid_roles = {"direct", "synthesis", "inferred"}
    mapped_nodes: set[str] = set()
    mapped_kps: set[str] = set()
    source_units: dict[tuple[str, str], tuple[Any, str]] = {}
    for index, entry in enumerate(entries):
        entry_location = f"{location}.entries[{index}]"
        if not isinstance(entry, dict):
            auditor.error(entry_location, "entry must be an object")
            continue
        source_anchor = entry.get("source_anchor")
        source_atom = entry.get("source_atom")
        if not _nonempty_string(source_anchor):
            auditor.error(f"{entry_location}.source_anchor", "source anchor is required")
        if not _nonempty_string(source_atom):
            auditor.error(f"{entry_location}.source_atom", "source atom is required")
        if not _nonempty_string(entry.get("learner_action")):
            auditor.error(f"{entry_location}.learner_action", "observable learner action is required")
        disposition = entry.get("disposition")
        if disposition not in valid_dispositions:
            auditor.error(f"{entry_location}.disposition", "unknown disposition")
        if _nonempty_string(source_anchor) and _nonempty_string(source_atom):
            unit_key = (
                _normalize_case_sensitive_text(source_anchor),
                _normalize_case_sensitive_text(source_atom),
            )
            previous = source_units.get(unit_key)
            if previous:
                previous_disposition, previous_location = previous
                auditor.error(
                    entry_location,
                    "duplicate source unit; "
                    f"previously mapped at {previous_location} as {previous_disposition!r}",
                )
            else:
                source_units[unit_key] = (disposition, entry_location)
        source_role = entry.get("source_role")
        if source_role not in valid_roles:
            auditor.error(f"{entry_location}.source_role", "unknown source role")
        if disposition in {"teach", "inferred-prerequisite"}:
            node_id = entry.get("node_id")
            if node_id not in auditor.node_ids:
                auditor.error(f"{entry_location}.node_id", f"unknown node {node_id!r}")
            else:
                mapped_nodes.add(node_id)
            kp_id = entry.get("knowledge_point_id")
            if kp_id not in auditor.kp_owner:
                auditor.error(
                    f"{entry_location}.knowledge_point_id",
                    f"unknown knowledge point {kp_id!r}",
                )
            elif auditor.kp_owner[kp_id] != node_id:
                auditor.error(
                    f"{entry_location}.knowledge_point_id",
                    "knowledge point does not belong to node_id",
                )
            else:
                mapped_kps.add(kp_id)
        if disposition == "excluded-with-reason" and not _nonempty_string(entry.get("reason")):
            auditor.error(f"{entry_location}.reason", "excluded entry requires a reason")

    for node_id in sorted(auditor.node_ids - mapped_nodes):
        auditor.error(f"{location}.entries", f"node {node_id!r} has no source-map entry")
    for kp_id in sorted(set(auditor.kp_owner) - mapped_kps):
        auditor.error(f"{location}.entries", f"knowledge point {kp_id!r} has no source-map entry")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("course", type=Path, help="aris.study course JSON")
    parser.add_argument(
        "--source-map",
        type=Path,
        help="optional companion source-map JSON",
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="return nonzero when warnings remain",
    )
    parser.add_argument(
        "--min-problems",
        type=int,
        default=6,
        help="minimum complementary problem-bank size per knowledge point (default: 6)",
    )
    parser.add_argument(
        "--min-review-problems",
        type=int,
        default=2,
        help="minimum problems per knowledge point marked reserved_for_review (default: 2)",
    )
    parser.add_argument(
        "--max-diagnostics",
        type=int,
        default=100,
        help="maximum diagnostics to print; use 0 for all (default: 100)",
    )
    args = parser.parse_args(argv)

    try:
        course = _load_json(args.course)
    except (OSError, json.JSONDecodeError) as exc:
        print(f"ERROR {args.course}: {exc}", file=sys.stderr)
        return 1

    if args.min_problems < 1:
        parser.error("--min-problems must be at least 1")
    if args.min_review_problems < 1:
        parser.error("--min-review-problems must be at least 1")
    if args.min_review_problems >= args.min_problems:
        parser.error("--min-review-problems must be smaller than --min-problems")
    auditor = Auditor(
        args.course,
        min_problems=args.min_problems,
        min_review_problems=args.min_review_problems,
    )
    auditor.audit(course)
    if args.source_map:
        try:
            source_map = _load_json(args.source_map)
        except (OSError, json.JSONDecodeError) as exc:
            auditor.error(f"source-map:{args.source_map}", str(exc))
        else:
            if isinstance(course, dict):
                _audit_source_map(args.source_map, source_map, course, auditor)

    if args.max_diagnostics < 0:
        parser.error("--max-diagnostics must be nonnegative")
    shown = (
        auditor.diagnostics
        if args.max_diagnostics == 0
        else auditor.diagnostics[: args.max_diagnostics]
    )
    for diagnostic in shown:
        print(f"{diagnostic.severity} {diagnostic.location}: {diagnostic.message}")
    omitted = len(auditor.diagnostics) - len(shown)
    if omitted:
        print(f"... {omitted} additional diagnostic(s) omitted; rerun with --max-diagnostics 0")

    errors = sum(item.severity == "ERROR" for item in auditor.diagnostics)
    warnings = sum(item.severity == "WARN" for item in auditor.diagnostics)
    print(f"{args.course}: {errors} error(s), {warnings} warning(s)")
    return 1 if errors or (args.strict and warnings) else 0


if __name__ == "__main__":
    raise SystemExit(main())
