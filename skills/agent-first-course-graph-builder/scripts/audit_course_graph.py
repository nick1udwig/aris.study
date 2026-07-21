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
FENCED_BLOCK_RE = re.compile(r"```[^\n]*\n(.*?)```", re.DOTALL)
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

AUTHOR_FACING_PATTERNS: tuple[tuple[str, re.Pattern[str]], ...] = (
    (
        "course-policy language addresses course machinery instead of the learner",
        re.compile(
            r"\b(?:this|the) course (?:requires?|expects?|mandates?|insists on|"
            r"focuses on|will (?:only )?(?:cover|use|focus on))\b",
            re.I,
        ),
    ),
    (
        "lesson-scope language addresses authoring decisions instead of the learner",
        re.compile(
            r"\b(?:this|the) lesson (?:stays|covers?|focuses on|will (?:cover|focus on)|"
            r"is (?:intentionally )?(?:narrow|limited|focused))\b",
            re.I,
        ),
    ),
    (
        "reviewer-facing rationale should become a learner action and payoff",
        re.compile(
            r"\b(?:an?|the) (?:reviewer|grader|evaluator|auditor) "
            r"(?:can|could|may|will|to) (?:audit|check|verify|inspect|grade)\b",
            re.I,
        ),
    ),
    (
        "course-authoring machinery appears in learner-facing text",
        re.compile(
            r"\b(?:to satisfy|for|because of) (?:the )?(?:rubric|validator|auditor|"
            r"source map|course graph|problem bank)\b",
            re.I,
        ),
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
        self.motivation_node_ids: set[str] = set()
        self.inter_course_prerequisite_targets: set[str] = set()
        self.inter_course_skill_edge_nodes: set[str] = set()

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

        self._audit_unused_media_assets()

        edges = data.get("edges")
        if not isinstance(edges, list):
            self.error("$.edges", "must be an array")
            edges = []
        self._audit_edges(edges)
        self._audit_inter_course_edges(data.get("inter_course_edges", []), data.get("id"))
        self._audit_graph_invariants()
        self._audit_course_orientation(nodes)
        self._audit_prerequisite_definition_bundles()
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
        self._audit_media_assets(data.get("media_assets", []))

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
        else:
            self._scan_learner_voice(title, f"{location}.title")
            if CONJUNCTION_RE.search(title):
                self.warn(
                    f"{location}.title",
                    "title may advertise multiple targets; verify they are atomic knowledge points in one coherent lesson",
                )

        summary = node.get("summary")
        if summary is not None and not isinstance(summary, str):
            self.error(f"{location}.summary", "must be a string when present")
        elif not _nonempty_string(summary):
            self.warn(f"{location}.summary", "write one observable learner capability")
        else:
            self._scan_learner_voice(summary, f"{location}.summary")

        tags = node.get("tags", [])
        if not isinstance(tags, list) or not all(isinstance(item, str) for item in tags):
            self.error(f"{location}.tags", "must be an array of strings")
        is_motivation = isinstance(tags, list) and COURSE_ORIENTATION_TAG in tags
        if is_motivation and isinstance(node_id, str):
            self.motivation_node_ids.add(node_id)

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
                is_motivation,
            )

    def _audit_knowledge_point(
        self,
        kp: Any,
        location: str,
        node_id: str,
        node_title: str,
        is_motivation: bool,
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
        else:
            self._scan_learner_voice(kp_title, f"{location}.title")
            if CONJUNCTION_RE.search(kp_title):
                self.warn(
                    f"{location}.title",
                    "knowledge-point title may combine independently assessable concepts",
                )

        exposition = kp.get("exposition")
        if not _nonempty_string(exposition):
            self.error(f"{location}.exposition", "non-empty exposition is required")
        else:
            self._scan_generic(exposition, f"{location}.exposition")
            self._scan_learner_voice(exposition, f"{location}.exposition")
            definition_targets = _definition_targets(exposition)
            if len(definition_targets) >= 2:
                self.definition_bundles.append(
                    (node_id, f"{location}.exposition", tuple(definition_targets))
                )

        raw_problems = kp.get("problems", [])
        is_non_assessable_motivation = (
            is_motivation and isinstance(raw_problems, list) and not raw_problems
        )

        canonical_example = kp.get("example")
        if not _nonempty_string(canonical_example) and not is_non_assessable_motivation:
            self.error(f"{location}.example", "a concrete canonical worked example is required")
        elif _nonempty_string(canonical_example):
            self._scan_generic(canonical_example, f"{location}.example")
            self._scan_learner_voice(canonical_example, f"{location}.example")
            self._remember_example(canonical_example, location, node_title, kp_title)
            if _nonempty_string(exposition):
                self._audit_example_novelty(
                    exposition,
                    canonical_example,
                    f"{location}.example",
                )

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
                    self._scan_learner_voice(example, f"{location}.examples[{index}]")
                    if index > 0:
                        if _nonempty_string(exposition) and _nonempty_string(example):
                            self._audit_example_novelty(
                                exposition,
                                example,
                                f"{location}.examples[{index}]",
                            )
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
        if not isinstance(key_prerequisites, list) or not all(
            isinstance(item, str) for item in key_prerequisites
        ):
            self.error(f"{location}.key_prerequisites", "must be an array of node IDs")
        else:
            for prereq in key_prerequisites:
                self.key_prerequisites.append((prereq, node_id, f"{location}.key_prerequisites"))

        if "questions" in kp:
            self.error(
                f"{location}.questions",
                "unsupported legacy field; migrate every assessment to a structured problem",
            )

        problems = raw_problems
        if not isinstance(problems, list):
            self.error(f"{location}.problems", "must be an array")
            return
        if is_non_assessable_motivation:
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
            self._scan_learner_voice(prompt, f"{location}.prompt")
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
                if field == "sample_answer":
                    self._scan_learner_voice(value, f"{location}.{field}")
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
                self._scan_learner_voice(choice_text, f"{choice_location}.text")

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
            if kind in {"prerequisite", "encompassing"}:
                if from_course == declaring_course_id and isinstance(from_node, str):
                    self.inter_course_skill_edge_nodes.add(from_node)
                if to_course == declaring_course_id and isinstance(to_node, str):
                    self.inter_course_skill_edge_nodes.add(to_node)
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
            self.error(
                "$.nodes",
                "missing an opening motivation node tagged 'course-orientation'; add why the course matters before implementation detail",
            )
            return
        incoming = {
            to_id
            for _, to_id, _ in self.prerequisite_edges
            if isinstance(to_id, str)
        } | self.inter_course_prerequisite_targets
        outgoing = {
            from_id
            for from_id, _, _ in self.prerequisite_edges
            if isinstance(from_id, str)
        }
        encompassing_nodes = {
            endpoint
            for from_id, to_id, _ in self.encompassing_edges
            for endpoint in (from_id, to_id)
        }

        for expected_index, (index, node) in enumerate(orientations):
            location = f"$.nodes[{index}]"
            node_id = node.get("id")
            if index != expected_index:
                self.error(
                    location,
                    "course-orientation motivation nodes must form the opening block of the node array",
                )
            if node_id in incoming:
                self.error(
                    location,
                    "course-orientation has an incoming prerequisite and cannot be the learner's opening frontier page",
                )
            if node_id in outgoing:
                self.error(
                    location,
                    "course-orientation must not be a prerequisite; reading motivation is not skill evidence",
                )
            if node_id in encompassing_nodes:
                self.error(
                    location,
                    "course-orientation must not participate in an encompassing edge or receive review credit",
                )
            if node_id in self.inter_course_skill_edge_nodes and node_id not in incoming:
                self.error(
                    location,
                    "course-orientation must not participate in an inter-course prerequisite or encompassing edge",
                )

            knowledge_points = node.get("knowledge_points")
            if isinstance(knowledge_points, list) and len(knowledge_points) != 1:
                self.warn(
                    f"{location}.knowledge_points",
                    "course-orientation should contain one lightweight motivation point, not a compressed syllabus",
                )
            if not isinstance(knowledge_points, list) or not knowledge_points:
                continue
            first_kp = knowledge_points[0]
            if not isinstance(first_kp, dict):
                continue
            exposition = first_kp.get("exposition")
            if not isinstance(exposition, str):
                continue
            exposition_location = f"{location}.knowledge_points[0].exposition"
            paragraph_count = len(
                [block for block in re.split(r"\n\s*\n", exposition.strip()) if block.strip()]
            )
            if paragraph_count > 2:
                self.error(
                    exposition_location,
                    f"course-orientation uses {paragraph_count} blocks; keep motivation to one or two short paragraphs",
                )
            word_count = len(re.findall(r"\b\w+[\w'-]*\b", exposition))
            if word_count > 225:
                self.warn(
                    exposition_location,
                    f"course-orientation is {word_count} words; keep the opening near one short screen and defer detail",
                )
            emphasized_terms = {
                _normalize_text(match)
                for match in re.findall(r"\*\*([^*]+)\*\*", exposition)
                if match.strip()
            }
            if len(emphasized_terms) > 3:
                self.warn(
                    exposition_location,
                    f"course-orientation emphasizes {len(emphasized_terms)} technical terms; avoid a front-loaded glossary",
                )
            inline_identifiers = {
                match.strip()
                for match in re.findall(r"(?<!`)`([^`\n]+)`(?!`)", exposition)
                if match.strip()
            }
            if len(inline_identifiers) > 8:
                self.warn(
                    exposition_location,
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
            if node_id in self.motivation_node_ids:
                self.warn(
                    location,
                    "motivation exposition defines multiple candidate mastery targets "
                    f"({preview}{suffix}); defer those definitions to assessable lessons",
                )
                continue
            self.warn(
                location,
                "root or prerequisite exposition defines multiple candidate mastery targets "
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

    def _scan_learner_voice(self, text: str, location: str) -> None:
        for label, pattern in AUTHOR_FACING_PATTERNS:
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

    def _audit_example_novelty(
        self,
        exposition: str,
        example: str,
        location: str,
    ) -> None:
        repeated_artifact = _repeated_fenced_artifact(exposition, example)
        if repeated_artifact is None:
            return
        preview = repeated_artifact
        if len(preview) > 90:
            preview = preview[:87] + "..."
        self.warn(
            location,
            "worked example repeats a fenced artifact already presented in exposition "
            f"({preview!r}); keep exposition general or use a materially new example case",
        )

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


def _fenced_artifact_fingerprints(text: str) -> list[str]:
    fingerprints: list[str] = []
    for match in FENCED_BLOCK_RE.finditer(text):
        fingerprint = _normalize_text(match.group(1))
        if len(fingerprint) >= 20 and len(re.findall(r"[a-z0-9]+", fingerprint)) >= 3:
            fingerprints.append(fingerprint)
    return fingerprints


def _repeated_fenced_artifact(exposition: str, example: str) -> str | None:
    for exposition_artifact in _fenced_artifact_fingerprints(exposition):
        exposition_tokens = set(re.findall(r"[a-z0-9]+", exposition_artifact))
        for example_artifact in _fenced_artifact_fingerprints(example):
            if exposition_artifact == example_artifact:
                return example_artifact
            example_tokens = set(re.findall(r"[a-z0-9]+", example_artifact))
            smaller = min(len(exposition_tokens), len(example_tokens))
            if smaller < 5:
                continue
            overlap = len(exposition_tokens & example_tokens) / smaller
            if overlap >= 0.8:
                return example_artifact
    return None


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
    parser.add_argument("course", type=Path, help="aris.study course JSON")
    parser.add_argument(
        "--source-map",
        type=Path,
        help="companion source-map JSON (required with --strict)",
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
    if args.strict and not args.source_map:
        auditor.error(
            f"source-map:{args.course}",
            "agent-first strict validation requires --source-map so every node and knowledge point has grounding evidence",
        )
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
