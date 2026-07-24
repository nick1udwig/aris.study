#!/usr/bin/env python3
"""Migrate aris.study problem banks to explicit acquisition/review partitions."""

from __future__ import annotations

import argparse
import json
import os
import stat
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Iterable


@dataclass(frozen=True)
class CourseMigration:
    path: Path
    data: dict[str, Any]
    changed: bool
    knowledge_points: int
    acquisition_problems: int
    review_problems: int
    thin_acquisition_banks: int
    thin_review_banks: int


class MigrationError(ValueError):
    """Raised when a course cannot be migrated without guessing."""


def discover_course_files(inputs: Iterable[Path], include: str) -> list[Path]:
    discovered: set[Path] = set()
    for candidate in inputs:
        if candidate.is_dir():
            matches = candidate.rglob(include)
        elif candidate.is_file():
            matches = (candidate,)
        else:
            raise MigrationError(f"input does not exist: {candidate}")
        for path in matches:
            if not path.is_file() or path.name.endswith(".source-map.json"):
                continue
            discovered.add(path.resolve())
    if not discovered:
        raise MigrationError(f"no course JSON files matched {include!r}")
    return sorted(discovered)


def load_course(path: Path) -> dict[str, Any]:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise MigrationError(f"{path}: {exc}") from exc
    if not isinstance(data, dict) or not isinstance(data.get("nodes"), list):
        raise MigrationError(f"{path}: not an aris.study course object")
    if not isinstance(data.get("id"), str) or not data["id"].strip():
        raise MigrationError(f"{path}: course id is required")
    return data


def migrate_course(
    path: Path,
    data: dict[str, Any],
    requested_review_count: int = 2,
    repartition: bool = False,
) -> CourseMigration:
    if requested_review_count < 1:
        raise MigrationError("requested review count must be at least one")

    changed = False
    knowledge_points = 0
    acquisition_problems = 0
    review_problems = 0
    thin_acquisition_banks = 0
    thin_review_banks = 0

    for node_index, node in enumerate(data["nodes"]):
        if not isinstance(node, dict) or not isinstance(node.get("knowledge_points"), list):
            raise MigrationError(f"{path}: nodes[{node_index}] has no knowledge_points array")
        for kp_index, knowledge_point in enumerate(node["knowledge_points"]):
            location = f"nodes[{node_index}].knowledge_points[{kp_index}]"
            if not isinstance(knowledge_point, dict):
                raise MigrationError(f"{path}: {location} must be an object")
            problems = knowledge_point.get("problems")
            if not isinstance(problems, list) or len(problems) < 2:
                raise MigrationError(
                    f"{path}: {location}.problems needs at least two problems "
                    "to form acquisition and review partitions"
                )
            if not all(isinstance(problem, dict) for problem in problems):
                raise MigrationError(f"{path}: {location}.problems must contain objects")

            explicit = ["reserved_for_review" in problem for problem in problems]
            if any(explicit) and not all(explicit) and not repartition:
                raise MigrationError(
                    f"{path}: {location}.problems is partially migrated; "
                    "use --repartition only after reviewing the intended split"
                )
            if all(explicit) and not repartition and not all(
                isinstance(problem.get("reserved_for_review"), bool) for problem in problems
            ):
                raise MigrationError(
                    f"{path}: {location}.problems has a non-boolean reserved_for_review value"
                )

            if repartition or not all(explicit):
                reserve_count = min(requested_review_count, len(problems) // 2)
                reserve_start = len(problems) - reserve_count
                for problem_index, problem in enumerate(problems):
                    reserved = problem_index >= reserve_start
                    if problem.get("reserved_for_review") is not reserved:
                        problem["reserved_for_review"] = reserved
                        changed = True

            acquisition_count = sum(
                problem.get("reserved_for_review") is False for problem in problems
            )
            review_count = sum(
                problem.get("reserved_for_review") is True for problem in problems
            )
            if acquisition_count == 0 or review_count == 0:
                raise MigrationError(
                    f"{path}: {location}.problems must contain at least one explicit "
                    "acquisition problem and one explicit review problem"
                )

            knowledge_points += 1
            acquisition_problems += acquisition_count
            review_problems += review_count
            thin_acquisition_banks += acquisition_count < 4
            thin_review_banks += review_count < 2

    if knowledge_points == 0:
        raise MigrationError(f"{path}: course has no knowledge points")
    return CourseMigration(
        path=path,
        data=data,
        changed=changed,
        knowledge_points=knowledge_points,
        acquisition_problems=acquisition_problems,
        review_problems=review_problems,
        thin_acquisition_banks=thin_acquisition_banks,
        thin_review_banks=thin_review_banks,
    )


def write_course(migration: CourseMigration) -> None:
    encoded = json.dumps(migration.data, ensure_ascii=False, indent=2) + "\n"
    mode = stat.S_IMODE(migration.path.stat().st_mode)
    with tempfile.NamedTemporaryFile(
        mode="w",
        encoding="utf-8",
        dir=migration.path.parent,
        prefix=f".{migration.path.name}.",
        suffix=".tmp",
        delete=False,
    ) as handle:
        temporary = Path(handle.name)
        handle.write(encoded)
        handle.flush()
        os.fsync(handle.fileno())
    try:
        os.chmod(temporary, mode)
        os.replace(temporary, migration.path)
    finally:
        if temporary.exists():
            temporary.unlink()


def format_summary(migration: CourseMigration) -> str:
    status = "changed" if migration.changed else "current"
    return (
        f"{status:7} {migration.path}: "
        f"{migration.knowledge_points} knowledge point(s), "
        f"{migration.acquisition_problems} acquisition, "
        f"{migration.review_problems} review, "
        f"{migration.thin_acquisition_banks} below 4 acquisition, "
        f"{migration.thin_review_banks} below 2 review"
    )


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("inputs", nargs="+", type=Path, help="course files or directories")
    parser.add_argument(
        "--include",
        default="*.json",
        help="recursive filename pattern for directory inputs (default: *.json)",
    )
    parser.add_argument(
        "--review-count",
        type=int,
        default=2,
        help="maximum tail problems to reserve per knowledge point (default: 2)",
    )
    parser.add_argument(
        "--repartition",
        action="store_true",
        help="replace an existing complete partition using the requested tail split",
    )
    parser.add_argument(
        "--check",
        action="store_true",
        help="verify that every bank has explicit acquisition and review problems without writing",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="show the planned migration without writing",
    )
    args = parser.parse_args(argv)

    if args.review_count < 1:
        parser.error("--review-count must be at least one")
    try:
        paths = discover_course_files(args.inputs, args.include)
        migrations = [
            migrate_course(
                path,
                load_course(path),
                requested_review_count=args.review_count,
                repartition=args.repartition,
            )
            for path in paths
        ]
    except MigrationError as exc:
        print(f"ERROR {exc}", file=sys.stderr)
        return 1

    if args.check and any(migration.changed for migration in migrations):
        for migration in migrations:
            print(format_summary(migration))
        print("ERROR one or more courses still require migration", file=sys.stderr)
        return 1

    for migration in migrations:
        print(format_summary(migration))
    if not args.check and not args.dry_run:
        for migration in migrations:
            if migration.changed:
                write_course(migration)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
