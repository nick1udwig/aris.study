#!/usr/bin/env python3
"""Compatibility entry point for the canonical course-graph auditor."""

import importlib.util
from pathlib import Path
import sys


CANONICAL = (
    Path(__file__).resolve().parents[2]
    / "course-graph-builder"
    / "scripts"
    / "audit_course_graph.py"
)
SPEC = importlib.util.spec_from_file_location("_canonical_course_graph_auditor", CANONICAL)
if SPEC is None or SPEC.loader is None:
    raise ImportError(f"cannot load canonical course graph auditor at {CANONICAL}")
MODULE = importlib.util.module_from_spec(SPEC)
sys.modules[SPEC.name] = MODULE
SPEC.loader.exec_module(MODULE)

Auditor = MODULE.Auditor


def main() -> int:
    return MODULE.main()


if __name__ == "__main__":
    raise SystemExit(main())
