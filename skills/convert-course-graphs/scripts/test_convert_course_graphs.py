from __future__ import annotations

import hashlib
import json
import pathlib
import sys
import tempfile
import unittest


SCRIPT_DIR = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPT_DIR))

from convert_course_graphs import (  # noqa: E402
    ConversionError,
    convert_graph,
    execute,
    plan_catalog,
)


def old_graph() -> dict:
    return {
        "id": "logic",
        "title": "Logic",
        "nodes": [
            {
                "id": "claims",
                "title": "Claims",
                "summary": "Distinguish a claim from a question.",
                "knowledge_points": [
                    {
                        "id": "claim-core",
                        "title": "Recognize claims",
                        "exposition": "A claim can be true or false.",
                        "example": "Snow is white.",
                        "problems": [{"id": "p1"}, {"id": "p2"}],
                    }
                ],
            }
        ],
        "edges": [],
    }


def write_json(path: pathlib.Path, value: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, indent=2) + "\n", encoding="utf-8")


class ConvertCourseGraphsTest(unittest.TestCase):
    def test_graph_conversion_is_explicit_and_idempotent(self) -> None:
        converted = convert_graph(old_graph(), "logic@0")
        self.assertEqual(converted["schema_version"], 3)
        self.assertEqual(converted["release_id"], "logic@0")
        self.assertEqual(converted["capabilities"][0]["ref"]["release_id"], "logic@0")
        self.assertEqual(converted["capabilities"][0]["criteria"][0]["id"], "correctness")
        self.assertEqual(converted["capability_edges"], [])
        self.assertEqual(converted["activities"][0]["id"], "lesson:logic:claims")
        converted["activities"][0]["estimated_minutes"] = 30
        self.assertIs(convert_graph(converted, "logic@0"), converted)

    def test_current_graph_with_missing_contract_is_rejected(self) -> None:
        graph = old_graph()
        graph["schema_version"] = 3
        graph["release_id"] = "logic@0"
        with self.assertRaisesRegex(ConversionError, "capabilities"):
            convert_graph(graph, "logic@0")

    def test_catalog_conversion_updates_sidecars_hashes_and_status(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            graph_path = root / "logic-sol-u-v0.json"
            source_path = root / "logic-sol-u-v0.source-map.json"
            write_json(graph_path, old_graph())
            write_json(source_path, {"course_id": "logic", "entries": []})
            write_json(
                root / "catalog-manifest.json",
                {
                    "schema_version": 1,
                    "canonical_builder": "skills/course-graph-builder",
                    "quality_policy": {
                        "minimum_problems_per_capability": 6,
                        "minimum_review_problems": 2,
                        "strict": True,
                    },
                    "releases": [
                        {
                            "course_id": "logic",
                            "release_id": "logic@0",
                            "graph_path": graph_path.name,
                            "source_map_path": source_path.name,
                            "status": "grandfathered",
                            "graph_sha256": "0" * 64,
                            "source_map_sha256": "1" * 64,
                            "quality_exceptions": ["content-debt:logic:problem-bank"],
                        }
                    ],
                },
            )

            self.assertEqual(execute(plan_catalog(root), check=False), 0)
            self.assertEqual(execute(plan_catalog(root), check=True), 0)
            manifest = json.loads((root / "catalog-manifest.json").read_text())
            release = manifest["releases"][0]
            self.assertEqual(manifest["schema_version"], 4)
            self.assertEqual(release["status"], "alpha")
            self.assertEqual(release["media"], [])
            self.assertEqual(
                release["graph_sha256"], hashlib.sha256(graph_path.read_bytes()).hexdigest()
            )
            self.assertEqual(
                release["source_map_sha256"], hashlib.sha256(source_path.read_bytes()).hexdigest()
            )
            source = json.loads(source_path.read_text())
            self.assertEqual(source["release_id"], "logic@0")


if __name__ == "__main__":
    unittest.main()
