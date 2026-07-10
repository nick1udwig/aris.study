#!/usr/bin/env python3
"""Lint Aristutor course JSON for structural and recurring quality failures."""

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
    def __init__(self, source: Path) -> None:
        self.source = source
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

        self._collect_node_ids(nodes)
        for index, node in enumerate(nodes):
            self._audit_node(node, f"$.nodes[{index}]")

        edges = data.get("edges")
        if not isinstance(edges, list):
            self.error("$.edges", "must be an array")
            edges = []
        self._audit_edges(edges)
        self._audit_graph_invariants()
        self._audit_cross_node_templates()

    def _audit_course_fields(self, data: dict[str, Any]) -> None:
        self._audit_id(data.get("id"), "$.id", "course")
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

        key_prerequisites = kp.get("key_prerequisites", [])
        if not isinstance(key_prerequisites, list) or not all(
            isinstance(item, str) for item in key_prerequisites
        ):
            self.error(f"{location}.key_prerequisites", "must be an array of node IDs")
        else:
            for prereq in key_prerequisites:
                self.key_prerequisites.append((prereq, node_id, f"{location}.key_prerequisites"))

        questions = kp.get("questions", [])
        if not isinstance(questions, list) or not all(isinstance(item, str) for item in questions):
            self.error(f"{location}.questions", "must be an array of strings")
        else:
            for index, question in enumerate(questions):
                question_location = f"{location}.questions[{index}]"
                self._scan_generic(question, question_location)
                if RECALL_STEM_RE.search(question):
                    self.warn(
                        question_location,
                        "legacy recall-style question lacks a structured application rubric",
                    )
            if questions:
                self.warn(
                    f"{location}.questions",
                    "legacy questions are present; prefer structured problems for new work",
                )

        problems = kp.get("problems", [])
        if not isinstance(problems, list):
            self.error(f"{location}.problems", "must be an array")
            return
        if len(problems) < 2:
            self.warn(
                f"{location}.problems",
                "fewer than two complementary application problems; mark as thin rather than pad",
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
    if data.get("course_id") != course.get("id"):
        auditor.error(f"{location}.course_id", "must match the course ID")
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
    parser.add_argument("course", type=Path, help="Aristutor course JSON")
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

    auditor = Auditor(args.course)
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
