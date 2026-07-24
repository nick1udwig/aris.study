#!/usr/bin/env python3
"""Upgrade a course catalog manifest with exact hashes for graph-declared media."""

from __future__ import annotations

import argparse
import hashlib
import json
import pathlib
import sys


ROOT = pathlib.Path(__file__).resolve().parents[1]
DEFAULT_CATALOG = ROOT.parent / "courses/course-graphs"


def sha256(path: pathlib.Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def confined(root: pathlib.Path, relative: str) -> pathlib.Path:
    if pathlib.Path(relative).is_absolute():
        raise ValueError(f"path must be relative: {relative}")
    path = (root / relative).resolve(strict=True)
    try:
        path.relative_to(root.resolve(strict=True))
    except ValueError as exc:
        raise ValueError(f"path escapes catalog root: {relative}") from exc
    if not path.is_file():
        raise ValueError(f"path is not a regular file: {relative}")
    return path


def upgrade(catalog: pathlib.Path) -> int:
    catalog = catalog.resolve(strict=True)
    manifest_path = catalog / "catalog-manifest.json"
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    if manifest.get("schema_version") not in {3, 4}:
        raise ValueError("catalog manifest must use schema version 3 or 4")
    releases = manifest.get("releases")
    if not isinstance(releases, list) or not releases:
        raise ValueError("catalog manifest must include releases")

    media_count = 0
    for release in releases:
        release_id = release.get("release_id", "")
        graph_path = confined(catalog, release.get("graph_path", ""))
        source_map_path = confined(catalog, release.get("source_map_path", ""))
        if sha256(graph_path) != release.get("graph_sha256"):
            raise ValueError(f"{release_id}: graph hash is already stale")
        if sha256(source_map_path) != release.get("source_map_sha256"):
            raise ValueError(f"{release_id}: source-map hash is already stale")
        graph = json.loads(graph_path.read_text(encoding="utf-8"))
        assets = graph.get("media_assets", [])
        if not isinstance(assets, list):
            raise ValueError(f"{release_id}: graph media_assets must be an array")
        paths: set[pathlib.Path] = set()
        for index, asset in enumerate(assets):
            if not isinstance(asset, dict) or not isinstance(asset.get("src"), str):
                raise ValueError(f"{release_id}: media asset {index + 1} has no src")
            source = pathlib.Path(asset["src"])
            if source.is_absolute():
                raise ValueError(f"{release_id}: media path must be relative: {source}")
            path = (graph_path.parent / source).resolve(strict=True)
            try:
                path.relative_to(graph_path.parent.resolve(strict=True))
                path.relative_to(catalog)
            except ValueError as exc:
                raise ValueError(f"{release_id}: media path escapes its graph directory: {source}") from exc
            if not path.is_file():
                raise ValueError(f"{release_id}: media path is not a regular file: {source}")
            paths.add(path)
        release["media"] = [
            {"path": path.relative_to(catalog).as_posix(), "sha256": sha256(path)}
            for path in sorted(paths)
        ]
        media_count += len(paths)

    manifest["schema_version"] = 4
    manifest_path.write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    return media_count


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--courses", type=pathlib.Path, default=DEFAULT_CATALOG)
    args = parser.parse_args()
    try:
        count = upgrade(args.courses)
    except (OSError, ValueError, json.JSONDecodeError) as exc:
        print(f"catalog media upgrade failed: {exc}", file=sys.stderr)
        return 1
    print(f"pinned {count} immutable media file(s)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
