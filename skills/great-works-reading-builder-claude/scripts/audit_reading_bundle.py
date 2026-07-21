#!/usr/bin/env python3
"""Lint Great Works reading bundles for protocol and quality failures.

Mirrors the server-side publication invariants (WorkPublication.Prepare,
SourcePacket.Prepare, ReadingGuide.Prepare, rubric validation) and adds the
quality gates the server cannot check: source fidelity against pinned text
snapshots, spoiler discipline, provenance completeness, and prompt craft.
Run `go run ./cmd/aris.study validate-work --file <bundle>` as well; the Go
command executes the exact server code paths.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import Any

ID_RE = re.compile(r"^[a-z0-9]+(?:[.-][a-z0-9]+)*$")
RIGHTS = {"public_domain", "licensed", "rights_cleared", "restricted"}
PHASES = ("before", "during", "after", "delayed")
ANNOTATION_KINDS = {"marginalia", "question", "claim", "evidence", "vocabulary"}
RECOMMENDED_DELAYED_HOURS = 72.0

WORK_KEYS = {"id", "title", "creator", "kind", "description", "subjects", "created_at"}
EDITION_KEYS = {
    "id", "work_id", "title", "language", "publication_label", "rights",
    "rights_note", "source_url", "content_hash", "version", "created_at",
}
SEGMENT_KEYS = {
    "id", "edition_id", "parent_id", "ordinal", "title", "stable_locator",
    "body", "spoiler_level", "content_hash", "created_at",
}
PACKET_KEYS = {
    "id", "edition_id", "title", "version", "instructions", "citation_style",
    "closed_book", "allowed_segment_ids", "withheld_segment_ids",
    "fingerprint", "created_at",
}
GUIDE_KEYS = {
    "id", "version", "title", "description", "work_id", "edition_id",
    "activity_id", "activity_version", "source_packet_id", "course_id",
    "release_id", "node_id", "capability_targets", "prerequisite_capabilities",
    "themes", "difficulty", "steps", "rubric", "created_at",
}
STEP_KEYS = {
    "id", "phase", "title", "prompt", "segment_ids", "spoiler_ceiling",
    "annotation_prompts", "required_annotations", "estimated_minutes",
    "delayed_hours", "assess",
}
RUBRIC_KEYS = {"id", "version", "title", "criteria"}
CRITERION_KEYS = {
    "id", "title", "description", "weight", "capability",
    "capability_criterion_id", "levels",
}
LEVEL_KEYS = {"score", "label", "description"}

# Typographic substitutions that indicate a source snapshot saved with
# different quote/dash conventions than the segment body.
TYPOGRAPHY_MAP = str.maketrans({
    "‘": "'", "’": "'", "“": '"', "”": '"',
    "–": "-", "—": "-", "…": "...", " ": " ",
})


@dataclass
class Diagnostic:
    severity: str
    location: str
    message: str


class Auditor:
    def __init__(self, source: Path) -> None:
        self.source = source
        self.diagnostics: list[Diagnostic] = []

    def error(self, location: str, message: str) -> None:
        self.diagnostics.append(Diagnostic("ERROR", location, message))

    def warn(self, location: str, message: str) -> None:
        self.diagnostics.append(Diagnostic("WARN", location, message))

    # -- shared helpers ----------------------------------------------------

    def _check_keys(self, location: str, value: dict[str, Any], allowed: set[str]) -> None:
        for key in sorted(set(value) - allowed):
            self.warn(location, f"unknown field {key!r} (typo? the strict Go decoder will reject it)")

    def _check_id(self, location: str, value: Any, label: str) -> str:
        if not isinstance(value, str) or not value.strip():
            self.error(location, f"{label} is required")
            return ""
        if not ID_RE.fullmatch(value):
            self.warn(location, f"{label} {value!r} is not lowercase kebab-case")
        return value

    def _required_text(self, location: str, value: Any, label: str) -> str:
        if not isinstance(value, str) or not value.strip():
            self.error(location, f"{label} is required")
            return ""
        return value

    # -- audit entry point -------------------------------------------------

    def audit(self, bundle: Any, source_texts: dict[str, str] | None = None) -> None:
        if not isinstance(bundle, dict):
            self.error("bundle", "top level must be a JSON object")
            return
        self._check_keys("bundle", bundle, {"work_publication", "source_packets", "reading_guides"})
        publication = bundle.get("work_publication")
        if not isinstance(publication, dict):
            self.error("bundle", "work_publication is required")
            return
        segments = self._audit_publication(publication, source_texts or {})
        edition_id = publication.get("edition", {}).get("id", "") if isinstance(publication.get("edition"), dict) else ""
        work_id = publication.get("work", {}).get("id", "") if isinstance(publication.get("work"), dict) else ""
        packets = self._audit_packets(bundle.get("source_packets"), edition_id, segments)
        self._audit_guides(bundle.get("reading_guides"), work_id, edition_id, segments, packets)

    # -- work publication --------------------------------------------------

    def _audit_publication(
        self, publication: dict[str, Any], source_texts: dict[str, str]
    ) -> dict[str, dict[str, Any]]:
        self._check_keys("work_publication", publication, {"work", "edition", "segments"})
        work = publication.get("work")
        if not isinstance(work, dict):
            self.error("work", "work object is required")
            work = {}
        self._check_keys("work", work, WORK_KEYS)
        work_id = self._check_id("work", work.get("id"), "work id")
        self._required_text(f"work:{work_id}", work.get("title"), "work title")
        if not str(work.get("description") or "").strip():
            self.warn(f"work:{work_id}", "description is empty; catalog search and recommendations surface it")
        if not work.get("subjects"):
            self.warn(f"work:{work_id}", "subjects are empty; catalog search indexes them")

        edition = publication.get("edition")
        if not isinstance(edition, dict):
            self.error("edition", "edition object is required")
            edition = {}
        self._check_keys("edition", edition, EDITION_KEYS)
        edition_id = self._check_id("edition", edition.get("id"), "edition id")
        location = f"edition:{edition_id}"
        self._required_text(location, edition.get("title"), "edition title")
        self._required_text(location, edition.get("version"), "edition version")
        if edition.get("work_id") and edition.get("work_id") != work_id:
            self.error(location, f"work_id {edition.get('work_id')!r} does not match work {work_id!r}")
        rights = edition.get("rights")
        if rights not in RIGHTS:
            self.error(location, f"rights must be one of {sorted(RIGHTS)}, got {rights!r}")
        elif rights == "restricted":
            self.error(location, "restricted editions can never serve learner reading guides")
        if not str(edition.get("rights_note") or "").strip():
            self.warn(location, "rights_note is empty; record the provenance basis for the rights claim")
        if not str(edition.get("source_url") or "").strip():
            self.warn(location, "source_url is empty; pin the upstream source")

        raw_segments = publication.get("segments")
        if not isinstance(raw_segments, list) or not raw_segments:
            self.error(location, "edition requires at least one segment")
            return {}
        segments: dict[str, dict[str, Any]] = {}
        locators: set[str] = set()
        previous_spoiler = 0
        for index, segment in enumerate(raw_segments):
            if not isinstance(segment, dict):
                self.error(f"segment[{index}]", "segment must be an object")
                continue
            self._check_keys(f"segment[{index}]", segment, SEGMENT_KEYS)
            segment_id = self._check_id(f"segment[{index}]", segment.get("id"), "segment id")
            slocation = f"segment:{segment_id or index}"
            locator = self._required_text(slocation, segment.get("stable_locator"), "stable_locator")
            body = self._required_text(slocation, segment.get("body"), "body")
            if segment_id in segments:
                self.error(slocation, "duplicate segment id")
            if locator and locator in locators:
                self.error(slocation, f"duplicate stable_locator {locator!r}")
            locators.add(locator)
            if segment.get("edition_id") and segment.get("edition_id") != edition_id:
                self.error(slocation, "segment edition_id does not match the bundle edition")
            ordinal = segment.get("ordinal", 0)
            if not isinstance(ordinal, int) or ordinal < 0:
                self.error(slocation, "ordinal must be a nonnegative integer")
            spoiler = segment.get("spoiler_level", 0)
            if not isinstance(spoiler, int) or spoiler < 0:
                self.error(slocation, "spoiler_level must be a nonnegative integer")
                spoiler = 0
            if spoiler < previous_spoiler:
                self.warn(slocation, "spoiler_level decreases against segment order; later text usually reveals at least as much")
            previous_spoiler = max(previous_spoiler, spoiler)
            parent = segment.get("parent_id")
            if parent == segment_id and segment_id:
                self.error(slocation, "segment cannot parent itself")
            if body:
                if len(body) < 40:
                    self.warn(slocation, f"body is only {len(body)} characters; segments should be a bounded but substantial reading unit")
                if len(body) > 8000:
                    self.warn(slocation, f"body is {len(body)} characters; consider splitting into bounded reveals")
                self._check_fidelity(slocation, body, source_texts)
            if segment_id:
                segments[segment_id] = segment
        for segment_id, segment in segments.items():
            parent = segment.get("parent_id")
            if parent and parent not in segments:
                self.error(f"segment:{segment_id}", f"unknown parent {parent!r}")
        return segments

    def _check_fidelity(self, location: str, body: str, source_texts: dict[str, str]) -> None:
        if not source_texts:
            return
        normalized_body = body.replace("\r\n", "\n")
        for text in source_texts.values():
            if normalized_body in text:
                return
        flattened = re.sub(r"\s+", " ", normalized_body.translate(TYPOGRAPHY_MAP)).strip()
        for name, text in source_texts.items():
            if flattened in re.sub(r"\s+", " ", text.translate(TYPOGRAPHY_MAP)):
                self.error(
                    location,
                    f"body matches {name} only after normalizing whitespace, quotes, or dashes; "
                    "copy the source verbatim including its typography and line breaks",
                )
                return
        self.error(location, "body is not verbatim text from any supplied --source-text snapshot")

    # -- source packets ----------------------------------------------------

    def _audit_packets(
        self, raw_packets: Any, edition_id: str, segments: dict[str, dict[str, Any]]
    ) -> dict[str, dict[str, Any]]:
        if not isinstance(raw_packets, list) or not raw_packets:
            self.error("source_packets", "bundle requires at least one source packet")
            return {}
        packets: dict[str, dict[str, Any]] = {}
        for index, packet in enumerate(raw_packets):
            if not isinstance(packet, dict):
                self.error(f"source_packets[{index}]", "packet must be an object")
                continue
            self._check_keys(f"source_packets[{index}]", packet, PACKET_KEYS)
            packet_id = self._check_id(f"source_packets[{index}]", packet.get("id"), "packet id")
            location = f"packet:{packet_id or index}"
            if packet_id in packets:
                self.error(location, "duplicate source packet id")
            self._required_text(location, packet.get("title"), "packet title")
            self._required_text(location, packet.get("version"), "packet version")
            if packet.get("edition_id") != edition_id:
                self.error(location, f"edition_id {packet.get('edition_id')!r} does not match the bundle edition {edition_id!r}")
            if not str(packet.get("instructions") or "").strip():
                self.warn(location, "instructions are empty; tell the learner how to read and cite")
            if not str(packet.get("citation_style") or "").strip():
                self.warn(location, "citation_style is empty; name the locator scheme learners must cite")
            allowed = packet.get("allowed_segment_ids")
            if not isinstance(allowed, list) or not allowed:
                self.error(location, "allowed_segment_ids requires at least one segment")
                allowed = []
            seen: dict[str, str] = {}
            for label, ids in (("allowed", allowed), ("withheld", packet.get("withheld_segment_ids") or [])):
                for segment_id in ids:
                    if segment_id not in segments:
                        self.error(location, f"{label} segment {segment_id!r} is not in the edition")
                    if segment_id in seen:
                        self.error(location, f"segment {segment_id!r} is both {seen[segment_id]} and {label}")
                    seen[segment_id] = label
            if packet_id:
                packets[packet_id] = packet
        return packets

    # -- reading guides ----------------------------------------------------

    def _audit_guides(
        self,
        raw_guides: Any,
        work_id: str,
        edition_id: str,
        segments: dict[str, dict[str, Any]],
        packets: dict[str, dict[str, Any]],
    ) -> None:
        if not isinstance(raw_guides, list) or not raw_guides:
            self.error("reading_guides", "bundle requires at least one reading guide")
            return
        seen_guides: set[str] = set()
        for index, guide in enumerate(raw_guides):
            if not isinstance(guide, dict):
                self.error(f"reading_guides[{index}]", "guide must be an object")
                continue
            self._check_keys(f"reading_guides[{index}]", guide, GUIDE_KEYS)
            guide_id = self._check_id(f"reading_guides[{index}]", guide.get("id"), "guide id")
            location = f"guide:{guide_id or index}"
            if guide_id in seen_guides:
                self.error(location, "duplicate reading guide id")
            seen_guides.add(guide_id)
            self._required_text(location, guide.get("title"), "guide title")
            self._required_text(location, guide.get("version"), "guide version")
            if not str(guide.get("description") or "").strip():
                self.warn(location, "description is empty; recommendations explain guides with it")
            if guide.get("work_id") != work_id:
                self.error(location, f"work_id {guide.get('work_id')!r} does not match the bundle work {work_id!r}")
            if guide.get("edition_id") != edition_id:
                self.error(location, f"edition_id {guide.get('edition_id')!r} does not match the bundle edition {edition_id!r}")
            packet = packets.get(guide.get("source_packet_id") or "")
            if packet is None:
                self.error(location, f"source_packet_id {guide.get('source_packet_id')!r} is not in the bundle")
            difficulty = guide.get("difficulty")
            if not isinstance(difficulty, int) or not 1 <= difficulty <= 5:
                self.error(location, f"difficulty must be an integer between 1 and 5, got {difficulty!r}")
            themes = guide.get("themes") or []
            if not themes:
                self.warn(location, "themes are empty; recommendations match learner interests against them")
            for theme in themes:
                if isinstance(theme, str) and theme != theme.strip().lower():
                    self.warn(location, f"theme {theme!r} is not lowercase; the server normalizes it anyway")
            placement = [bool(guide.get(key)) for key in ("course_id", "release_id", "node_id")]
            if any(placement) and not all(placement):
                self.error(location, "course_id, release_id, and node_id must be supplied together")
            has_capabilities = bool(
                guide.get("capability_targets")
                or guide.get("prerequisite_capabilities")
                or any(
                    isinstance(criterion, dict) and criterion.get("capability")
                    for criterion in (guide.get("rubric") or {}).get("criteria", [])
                    if isinstance(guide.get("rubric"), dict)
                )
            )
            if has_capabilities and not (guide.get("course_id") and guide.get("node_id")):
                self.error(location, "capability evidence requires course and node placement")
            if has_capabilities:
                self.warn(location, "capability references are validated against the live catalog only at publish time")
            self._audit_steps(location, guide, packet, segments)
            self._audit_rubric(location, guide.get("rubric"))

    def _audit_steps(
        self,
        location: str,
        guide: dict[str, Any],
        packet: dict[str, Any] | None,
        segments: dict[str, dict[str, Any]],
    ) -> None:
        steps = guide.get("steps")
        if not isinstance(steps, list) or len(steps) < 4:
            self.error(location, "guide requires before, during (one or more), after, and delayed steps")
            return
        allowed_ids = list((packet or {}).get("allowed_segment_ids") or [])
        phase_counts = {phase: 0 for phase in PHASES}
        seen_steps: set[str] = set()
        seen_segments: set[str] = set()
        last_rank = -1
        last_ceiling = 0
        total_minutes = 0
        for index, step in enumerate(steps):
            if not isinstance(step, dict):
                self.error(f"{location} step[{index}]", "step must be an object")
                return
            self._check_keys(f"{location} step[{index}]", step, STEP_KEYS)
            step_id = self._check_id(f"{location} step[{index}]", step.get("id"), "step id")
            slocation = f"{location} step:{step_id or index}"
            if step_id in seen_steps:
                self.error(slocation, "duplicate step id")
            seen_steps.add(step_id)
            phase = step.get("phase")
            if phase not in PHASES:
                self.error(slocation, f"phase must be one of {list(PHASES)}, got {phase!r}")
                return
            rank = PHASES.index(phase)
            if rank < last_rank:
                self.error(slocation, f"phase {phase!r} appears after a later phase; order is before, during, after, delayed")
            last_rank = max(last_rank, rank)
            phase_counts[phase] += 1
            self._required_text(slocation, step.get("title"), "step title")
            self._required_text(slocation, step.get("prompt"), "step prompt")
            minutes = step.get("estimated_minutes")
            if not isinstance(minutes, int) or not 1 <= minutes <= 240:
                self.error(slocation, f"estimated_minutes must be between 1 and 240, got {minutes!r}")
            else:
                total_minutes += minutes
            segment_ids = step.get("segment_ids") or []
            required_annotations = step.get("required_annotations") or 0
            assess = bool(step.get("assess"))
            if not isinstance(required_annotations, int) or required_annotations < 0 or required_annotations > 50:
                self.error(slocation, "required_annotations must be between 0 and 50")
                required_annotations = 0
            if phase == "before":
                if segment_ids or required_annotations or assess:
                    self.error(slocation, "before-reading steps cannot reveal sources, require annotations, or assess")
            elif phase == "during":
                if not segment_ids:
                    self.error(slocation, "during-reading steps require segment_ids")
                ceiling = step.get("spoiler_ceiling", 0)
                if not isinstance(ceiling, int):
                    self.error(slocation, "spoiler_ceiling must be an integer")
                    ceiling = 0
                if ceiling < last_ceiling:
                    self.warn(slocation, "spoiler_ceiling decreases across during steps; later steps usually reveal at least as much")
                last_ceiling = max(last_ceiling, ceiling)
                for segment_id in segment_ids:
                    if segment_id not in segments:
                        self.error(slocation, f"segment {segment_id!r} is not in the edition")
                        continue
                    if packet is not None and segment_id not in allowed_ids:
                        self.error(slocation, f"segment {segment_id!r} is not allowed by the source packet")
                    if segment_id in seen_segments:
                        self.error(slocation, f"segment {segment_id!r} already revealed by an earlier step")
                    seen_segments.add(segment_id)
                    spoiler = segments[segment_id].get("spoiler_level", 0)
                    if isinstance(spoiler, int) and spoiler > ceiling:
                        self.error(slocation, f"segment {segment_id!r} spoiler level {spoiler} exceeds the step ceiling {ceiling}")
                if required_annotations > 0 and not step.get("annotation_prompts"):
                    self.error(slocation, "required annotations need at least one annotation prompt")
                if required_annotations == 0:
                    self.warn(slocation, "no required annotations; anchored notes are the during-reading evidence")
                if assess:
                    self.error(slocation, "during-reading steps cannot queue an artifact assessment")
            elif phase == "after":
                if segment_ids or required_annotations or not assess:
                    self.error(slocation, "the after step must assess an artifact without redefining source access")
            elif phase == "delayed":
                if segment_ids or required_annotations or not assess:
                    self.error(slocation, "the delayed step must assess closed-book retrieval without source access")
                delayed_hours = step.get("delayed_hours") or 0
                if not isinstance(delayed_hours, (int, float)) or delayed_hours < 24:
                    self.error(slocation, f"delayed_hours must be at least 24, got {delayed_hours!r}")
                elif delayed_hours < RECOMMENDED_DELAYED_HOURS:
                    self.warn(slocation, f"delayed_hours {delayed_hours} is below the recommended {RECOMMENDED_DELAYED_HOURS:g} in docs/great-works.md")
        if phase_counts["before"] != 1 or phase_counts["during"] < 1 or phase_counts["after"] != 1 or phase_counts["delayed"] != 1:
            self.error(location, f"guide requires exactly one before, one or more during, one after, and one delayed step, got {phase_counts}")
        elif steps and (steps[0].get("phase") != "before" or steps[-2].get("phase") != "after" or steps[-1].get("phase") != "delayed"):
            self.error(location, "steps must start with before and end with after then delayed")
        if packet is not None:
            unrevealed = [segment_id for segment_id in allowed_ids if segment_id not in seen_segments]
            if unrevealed:
                self.error(location, f"allowed packet segments never revealed by a during step: {unrevealed}")
        if not 1 <= total_minutes <= 480:
            self.error(location, f"total estimated minutes must be between 1 and 480, got {total_minutes}")

    def _audit_rubric(self, location: str, rubric: Any) -> None:
        if not isinstance(rubric, dict):
            self.error(location, "structured rubric is required")
            return
        self._check_keys(f"{location} rubric", rubric, RUBRIC_KEYS)
        self._check_id(f"{location} rubric", rubric.get("id"), "rubric id")
        self._required_text(f"{location} rubric", rubric.get("version"), "rubric version")
        self._required_text(f"{location} rubric", rubric.get("title"), "rubric title")
        criteria = rubric.get("criteria")
        if not isinstance(criteria, list) or not criteria:
            self.error(f"{location} rubric", "rubric requires at least one criterion")
            return
        seen: set[str] = set()
        total_weight = 0.0
        for index, criterion in enumerate(criteria):
            if not isinstance(criterion, dict):
                self.error(f"{location} rubric[{index}]", "criterion must be an object")
                continue
            self._check_keys(f"{location} rubric[{index}]", criterion, CRITERION_KEYS)
            criterion_id = self._check_id(f"{location} rubric[{index}]", criterion.get("id"), "criterion id")
            clocation = f"{location} rubric:{criterion_id or index}"
            if criterion_id in seen:
                self.error(clocation, "duplicate criterion id")
            seen.add(criterion_id)
            self._required_text(clocation, criterion.get("title"), "criterion title")
            self._required_text(clocation, criterion.get("description"), "criterion description")
            weight = criterion.get("weight")
            if not isinstance(weight, (int, float)) or not 0 < weight <= 1:
                self.error(clocation, f"weight must be in (0, 1], got {weight!r}")
            else:
                total_weight += float(weight)
            if bool(criterion.get("capability")) != bool(criterion.get("capability_criterion_id")):
                self.error(clocation, "capability and capability_criterion_id must be declared together")
            levels = criterion.get("levels")
            if not isinstance(levels, list) or len(levels) < 2:
                self.error(clocation, "criterion requires at least two anchored levels")
                continue
            last_score = -1.0
            for level_index, level in enumerate(levels):
                if not isinstance(level, dict):
                    self.error(clocation, f"level[{level_index}] must be an object")
                    continue
                self._check_keys(f"{clocation} level[{level_index}]", level, LEVEL_KEYS)
                score = level.get("score")
                if not isinstance(score, (int, float)) or not 0 <= score <= 1 or score <= last_score:
                    self.error(clocation, f"level[{level_index}] scores must strictly ascend within [0, 1]")
                else:
                    last_score = float(score)
                if not str(level.get("description") or "").strip():
                    self.error(clocation, f"level[{level_index}] requires a description the blind assessor can apply")
        if criteria and not 0.999 <= total_weight <= 1.001:
            self.error(f"{location} rubric", f"criterion weights must sum to 1, got {total_weight:.3f}")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("bundle", type=Path, help="Great Works reading bundle JSON")
    parser.add_argument(
        "--source-text",
        type=Path,
        action="append",
        default=[],
        help="pinned plain-text source snapshot; segment bodies must be verbatim substrings (repeatable)",
    )
    parser.add_argument("--strict", action="store_true", help="return nonzero when warnings remain")
    parser.add_argument(
        "--max-diagnostics",
        type=int,
        default=100,
        help="maximum diagnostics to print; use 0 for all (default: 100)",
    )
    args = parser.parse_args(argv)

    try:
        bundle = json.loads(args.bundle.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        print(f"ERROR {args.bundle}: {exc}", file=sys.stderr)
        return 1
    source_texts: dict[str, str] = {}
    for path in args.source_text:
        try:
            source_texts[str(path)] = path.read_text(encoding="utf-8").replace("\r\n", "\n")
        except OSError as exc:
            print(f"ERROR {path}: {exc}", file=sys.stderr)
            return 1

    auditor = Auditor(args.bundle)
    auditor.audit(bundle, source_texts)

    if args.max_diagnostics < 0:
        parser.error("--max-diagnostics must be nonnegative")
    shown = auditor.diagnostics if args.max_diagnostics == 0 else auditor.diagnostics[: args.max_diagnostics]
    for diagnostic in shown:
        print(f"{diagnostic.severity} {diagnostic.location}: {diagnostic.message}")
    omitted = len(auditor.diagnostics) - len(shown)
    if omitted:
        print(f"... {omitted} additional diagnostic(s) omitted; rerun with --max-diagnostics 0")

    errors = sum(item.severity == "ERROR" for item in auditor.diagnostics)
    warnings = sum(item.severity == "WARN" for item in auditor.diagnostics)
    print(f"{args.bundle}: {errors} error(s), {warnings} warning(s)")
    return 1 if errors or (args.strict and warnings) else 0


if __name__ == "__main__":
    raise SystemExit(main())
