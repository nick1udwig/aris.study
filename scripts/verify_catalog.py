#!/usr/bin/env python3
"""Verify the immutable course-release manifest and publication quality gate."""

from __future__ import annotations

import argparse
import hashlib
import json
import pathlib
import subprocess
import sys


ROOT = pathlib.Path(__file__).resolve().parents[1]
COURSE_WORKSPACE = ROOT.parent / "courses"
DEFAULT_CATALOG = COURSE_WORKSPACE / "course-graphs"
AUDITOR = COURSE_WORKSPACE / "skills/course-graph-builder/scripts/audit_course_graph.py"


def sha256(path: pathlib.Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def confined(root: pathlib.Path, relative: str) -> pathlib.Path:
    if pathlib.Path(relative).is_absolute():
        raise ValueError(f"manifest path must be relative: {relative}")
    path = (root / relative).resolve(strict=True)
    try:
        path.relative_to(root.resolve(strict=True))
    except ValueError as exc:
        raise ValueError(f"manifest path escapes catalog root: {relative}") from exc
    return path


def canonical_graphs(root: pathlib.Path) -> set[str]:
    return {
        path.relative_to(root).as_posix()
        for path in root.rglob("*-sol-u-v0.json")
        if not path.name.endswith(".source-map.json")
    }


def verify(catalog: pathlib.Path, run_go_validation: bool = True) -> None:
    manifest_path = catalog / "catalog-manifest.json"
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    if manifest.get("schema_version") != 4:
        raise ValueError("catalog manifest schema_version must be 4")
    if manifest.get("canonical_builder") != "skills/course-graph-builder":
        raise ValueError("canonical_builder must be skills/course-graph-builder")
    quality = manifest.get("quality_policy", {})
    if not quality.get("strict"):
        raise ValueError("catalog quality policy must be strict")

    releases = manifest.get("releases")
    if not isinstance(releases, list) or not releases:
        raise ValueError("catalog manifest must include releases")
    seen_courses: set[str] = set()
    seen_releases: set[str] = set()
    declared_graphs: set[str] = set()

    for release in releases:
        course_id = release.get("course_id", "")
        release_id = release.get("release_id", "")
        if not course_id or course_id in seen_courses:
            raise ValueError(f"missing or duplicate course_id: {course_id!r}")
        if not release_id or release_id in seen_releases:
            raise ValueError(f"missing or duplicate release_id: {release_id!r}")
        seen_courses.add(course_id)
        seen_releases.add(release_id)

        graph_relative = release.get("graph_path", "")
        source_relative = release.get("source_map_path", "")
        graph_path = confined(catalog, graph_relative)
        source_path = confined(catalog, source_relative)
        declared_graphs.add(graph_relative)
        if sha256(graph_path) != release.get("graph_sha256"):
            raise ValueError(f"{release_id}: graph SHA-256 mismatch")
        if sha256(source_path) != release.get("source_map_sha256"):
            raise ValueError(f"{release_id}: source-map SHA-256 mismatch")
        graph = json.loads(graph_path.read_text(encoding="utf-8"))
        if graph.get("schema_version") != 3:
            raise ValueError(f"{release_id}: graph schema_version must be 3")

        if "edges" in graph or "inter_course_edges" in graph:
            raise ValueError(f"{release_id}: obsolete node-edge fields are forbidden")

        capabilities = graph.get("capabilities")
        activities = graph.get("activities")
        capability_edges = graph.get("capability_edges")
        if not isinstance(capabilities, list) or not isinstance(activities, list) or not isinstance(capability_edges, list):
            raise ValueError(f"{release_id}: capability-first contract is incomplete")
        if graph.get("id") != course_id:
            raise ValueError(f"{release_id}: graph course ID mismatch")
        if graph.get("release_id") != release_id:
            raise ValueError(f"{release_id}: graph release ID mismatch")

        expected_media: set[str] = set()
        for index, asset in enumerate(graph.get("media_assets", [])):
            if not isinstance(asset, dict) or not isinstance(asset.get("src"), str):
                raise ValueError(f"{release_id}: media asset {index + 1} has no src")
            source = pathlib.Path(asset["src"])
            if source.is_absolute():
                raise ValueError(f"{release_id}: media path must be relative")
            media_path = (graph_path.parent / source).resolve(strict=True)
            try:
                media_path.relative_to(graph_path.parent.resolve(strict=True))
                media_relative = media_path.relative_to(catalog.resolve(strict=True)).as_posix()
            except ValueError as exc:
                raise ValueError(f"{release_id}: media path escapes its graph directory") from exc
            if not media_path.is_file():
                raise ValueError(f"{release_id}: media path is not a regular file")
            expected_media.add(media_relative)

        declared_media: dict[str, str] = {}
        media_entries = release.get("media", [])
        if not isinstance(media_entries, list):
            raise ValueError(f"{release_id}: manifest media must be an array")
        for index, entry in enumerate(media_entries):
            if not isinstance(entry, dict):
                raise ValueError(f"{release_id}: manifest media {index + 1} must be an object")
            relative = entry.get("path", "")
            if relative in declared_media:
                raise ValueError(f"{release_id}: duplicate manifest media path {relative!r}")
            media_path = confined(catalog, relative)
            digest = entry.get("sha256", "")
            if sha256(media_path) != digest:
                raise ValueError(f"{release_id}: media SHA-256 mismatch for {relative}")
            declared_media[relative] = digest
        if set(declared_media) != expected_media:
            raise ValueError(
                f"{release_id}: media coverage mismatch; "
                f"undeclared={sorted(expected_media - set(declared_media))}, "
                f"unused={sorted(set(declared_media) - expected_media)}"
            )

        source_map = json.loads(source_path.read_text(encoding="utf-8"))
        if source_map.get("schema_version") != 2:
            raise ValueError(f"{release_id}: source-map schema_version must be 2")
        if source_map.get("course_id") != course_id:
            raise ValueError(f"{release_id}: source-map course ID mismatch")
        if source_map.get("release_id") != release_id:
            raise ValueError(f"{release_id}: source-map release ID mismatch")

        status = release.get("status")
        exceptions = release.get("quality_exceptions", [])
        if status == "published":
            if exceptions:
                raise ValueError(f"{release_id}: published release has quality exceptions")
            command = [
                sys.executable,
                str(AUDITOR),
                str(graph_path),
                "--source-map",
                str(source_path),
                "--strict",
                "--min-problems",
                str(quality["minimum_problems_per_capability"]),
                "--min-review-problems",
                str(quality["minimum_review_problems"]),
            ]
            subprocess.run(command, cwd=COURSE_WORKSPACE, check=True)
        elif status == "alpha":
            if not exceptions or any(
                not isinstance(item, str) or not item.startswith("content-debt:")
                for item in exceptions
            ):
                raise ValueError(
                    f"{release_id}: alpha release needs content-debt exceptions"
                )
        else:
            raise ValueError(f"{release_id}: unsupported release status {status!r}")

    actual_graphs = canonical_graphs(catalog)
    if declared_graphs != actual_graphs:
        missing = sorted(actual_graphs - declared_graphs)
        extra = sorted(declared_graphs - actual_graphs)
        raise ValueError(
            f"manifest coverage mismatch; undeclared={missing}, missing_files={extra}"
        )

    if run_go_validation:
        subprocess.run(
            [
                "go",
                "run",
                "./cmd/aris.study",
                "validate-catalog",
                "--courses",
                str(catalog),
            ],
            cwd=ROOT,
            check=True,
        )
    print(
        f"verified {len(releases)} immutable course release(s); "
        f"{sum(r['status'] == 'published' for r in releases)} published, "
        f"{sum(r['status'] == 'alpha' for r in releases)} alpha"
    )


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--courses", type=pathlib.Path, default=DEFAULT_CATALOG)
    parser.add_argument("--skip-go-validation", action="store_true")
    args = parser.parse_args()
    try:
        verify(args.courses.resolve(), not args.skip_go_validation)
    except (OSError, KeyError, ValueError, json.JSONDecodeError, subprocess.CalledProcessError) as exc:
        print(f"catalog verification failed: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
