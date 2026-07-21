#!/usr/bin/env python3
"""Compatibility entry point for the canonical course-graph auditor."""

from pathlib import Path
import runpy


def main() -> None:
    canonical = (
        Path(__file__).resolve().parents[2]
        / "course-graph-builder"
        / "scripts"
        / "audit_course_graph.py"
    )
    runpy.run_path(str(canonical), run_name="__main__")


if __name__ == "__main__":
    main()
