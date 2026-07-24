from __future__ import annotations

import json
import tempfile
import unittest
from copy import deepcopy
from pathlib import Path

from migrate_problem_partitions import (
    MigrationError,
    discover_course_files,
    load_course,
    migrate_course,
    write_course,
)


def sample_course(problem_count: int = 5) -> dict:
    return {
        "id": "sample-course",
        "title": "Sample",
        "nodes": [
            {
                "id": "sample-node",
                "knowledge_points": [
                    {
                        "id": "sample-core",
                        "problems": [
                            {
                                "id": f"sample-problem-{index + 1}",
                                "type": "written",
                                "prompt": f"Solve case {index + 1}.",
                                "rubric": "Require the solved case.",
                            }
                            for index in range(problem_count)
                        ],
                    }
                ],
            }
        ],
        "edges": [],
    }


class ProblemPartitionMigrationTests(unittest.TestCase):
    def test_unformatted_bank_reserves_tail_without_changing_problem_content(self) -> None:
        course = sample_course(5)
        original = deepcopy(course)
        migration = migrate_course(Path("course.json"), course)
        problems = migration.data["nodes"][0]["knowledge_points"][0]["problems"]
        self.assertEqual(
            [problem["reserved_for_review"] for problem in problems],
            [False, False, False, True, True],
        )
        for before, after in zip(
            original["nodes"][0]["knowledge_points"][0]["problems"], problems
        ):
            stripped = {key: value for key, value in after.items() if key != "reserved_for_review"}
            self.assertEqual(stripped, before)
        self.assertTrue(migration.changed)
        self.assertEqual(migration.acquisition_problems, 3)
        self.assertEqual(migration.review_problems, 2)

    def test_two_problem_bank_keeps_one_problem_in_each_partition(self) -> None:
        migration = migrate_course(Path("course.json"), sample_course(2))
        problems = migration.data["nodes"][0]["knowledge_points"][0]["problems"]
        self.assertEqual(
            [problem["reserved_for_review"] for problem in problems], [False, True]
        )
        self.assertEqual(migration.thin_acquisition_banks, 1)
        self.assertEqual(migration.thin_review_banks, 1)

    def test_complete_partition_is_idempotent(self) -> None:
        first = migrate_course(Path("course.json"), sample_course(4))
        second = migrate_course(Path("course.json"), deepcopy(first.data))
        self.assertFalse(second.changed)
        self.assertEqual(second.data, first.data)

    def test_partial_partition_is_rejected(self) -> None:
        course = sample_course(3)
        course["nodes"][0]["knowledge_points"][0]["problems"][0][
            "reserved_for_review"
        ] = False
        with self.assertRaisesRegex(MigrationError, "partially migrated"):
            migrate_course(Path("course.json"), course)

    def test_bank_without_two_problems_is_rejected(self) -> None:
        with self.assertRaisesRegex(MigrationError, "at least two"):
            migrate_course(Path("course.json"), sample_course(1))

    def test_discovery_excludes_source_maps_and_write_is_round_trippable(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            course_path = root / "sample-sol-u-v0.json"
            source_map_path = root / "sample-sol-u-v0.source-map.json"
            course_path.write_text(json.dumps(sample_course()), encoding="utf-8")
            source_map_path.write_text(json.dumps({"course_id": "sample-course"}), encoding="utf-8")
            self.assertEqual(
                discover_course_files([root], "*-sol-u*.json"), [course_path.resolve()]
            )
            migration = migrate_course(course_path, load_course(course_path))
            write_course(migration)
            reloaded = load_course(course_path)
            self.assertFalse(migrate_course(course_path, reloaded).changed)


if __name__ == "__main__":
    unittest.main()
