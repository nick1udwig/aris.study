from __future__ import annotations

import contextlib
import io
import json
import tempfile
import unittest
from copy import deepcopy
from pathlib import Path

from audit_course_diff import _build_report, main
from audit_course_graph import Auditor


def sample_course() -> dict:
    course = {
        "schema_version": 3,
        "id": "sample-course",
        "release_id": "sample-course@0",
        "title": "Sample Course",
        "description": "A course used to test revisions.",
        "source": "sample.md",
        "media_assets": [
            {
                "id": "diagram",
                "kind": "image",
                "src": "assets/diagram.svg",
                "alt": "A labeled diagram.",
            }
        ],
        "nodes": [
            {
                "id": "first-node",
                "title": "First Capability",
                "summary": "Apply the first capability.",
                "media": [{"asset_id": "diagram"}],
                "knowledge_points": [
                    {
                        "id": "first-core",
                        "title": "First core idea",
                        "exposition": "A concrete explanation.",
                        "example": "A concrete worked example reaches an outcome.",
                        "problems": [
                            {
                                "id": "first-problem",
                                "type": "written",
                                "prompt": "Apply the first capability to this case.",
                                "rubric": "Require the relevant evidence.",
                                "sample_answer": "A supported answer.",
                                "reserved_for_review": False,
                            },
                            {
                                "id": "first-review",
                                "type": "written",
                                "prompt": "Apply the first capability to a delayed case.",
                                "rubric": "Require the relevant delayed evidence.",
                                "reserved_for_review": True,
                            },
                        ],
                    }
                ],
            },
            {
                "id": "second-node",
                "title": "Second Capability",
                "summary": "Apply the second capability after the first.",
                "knowledge_points": [
                    {
                        "id": "second-core",
                        "title": "Second core idea",
                        "exposition": "Another concrete explanation.",
                        "example": "Another worked example reaches an outcome.",
                        "problems": [
                            {
                                "id": "second-problem",
                                "type": "written",
                                "prompt": "Apply the second capability to this case.",
                                "rubric": "Require the second form of evidence.",
                                "reserved_for_review": False,
                            },
                            {
                                "id": "second-review",
                                "type": "written",
                                "prompt": "Apply the second capability to a delayed case.",
                                "rubric": "Require delayed second-form evidence.",
                                "reserved_for_review": True,
                            },
                        ],
                    }
                ],
            },
        ],
        "capability_edges": [],
        "capabilities": [],
        "activities": [],
    }
    for lesson in course["nodes"]:
        targets = []
        for point in lesson["knowledge_points"]:
            reference = {
                "course_id": course["id"],
                "release_id": course["release_id"],
                "capability_id": point["id"],
            }
            targets.append(reference)
            course["capabilities"].append({
                "ref": reference,
                "type": "knowledge_point",
                "title": point["title"],
                "description": point["title"],
                "rollup_node": {"course_id": course["id"], "node_id": lesson["id"]},
                "criteria": [{
                    "id": "correctness", "title": "Correctness",
                    "description": "The response satisfies the authored rubric.",
                    "minimum_score": 0.7,
                }],
                "evidence_policy": {
                    "minimum_ready_observations": 1,
                    "minimum_independent_confirmations": 1,
                    "minimum_acquisition": 0.7,
                    "minimum_confidence": 0.5,
                    "minimum_retention": 0.65,
                    "minimum_transfer": 0.75,
                    "minimum_fluency": 0.7,
                },
            })
        course["activities"].append({
            "id": f"lesson:{course['id']}:{lesson['id']}",
            "version": course["release_id"], "kind": "lesson", "title": lesson["title"],
            "course_id": course["id"], "release_id": course["release_id"], "node_id": lesson["id"],
            "capability_targets": targets,
            "stages": [{"id": "practice", "kind": "attempt", "title": lesson["title"], "required": True}],
            "support": {"max_assistance_level": 3}, "estimated_minutes": 10,
        })
    course["capability_edges"].append({
        "from": course["capabilities"][0]["ref"],
        "to": course["capabilities"][1]["ref"],
        "kind": "prerequisite", "minimum_level": "ready_to_layer",
    })
    return course


def sample_source_map() -> dict:
    return {
        "course_id": "sample-course",
        "scope": ["Chapter 1"],
        "target_learner": "Beginner",
        "available_modalities": ["text", "diagram"],
        "assumed_knowledge": [],
        "entries": [
            {
                "source_anchor": "Chapter 1, paragraph 1",
                "source_atom": "The first capability.",
                "learner_action": "Apply it.",
                "disposition": "teach",
                "source_role": "direct",
                "node_id": "first-node",
                "knowledge_point_id": "first-core",
            }
        ],
    }


class CourseDiffTests(unittest.TestCase):
    def test_identical_graph_has_no_impact_findings(self) -> None:
        course = sample_course()
        report = _build_report(
            Path("baseline.json"),
            Path("candidate.json"),
            course,
            deepcopy(course),
            None,
            None,
        )
        self.assertEqual(report["summary"]["nodes_added"], 0)
        self.assertEqual(report["issues"], [])

    def test_capability_policy_and_criteria_changes_are_release_impact(self) -> None:
        baseline = sample_course()
        candidate = deepcopy(baseline)
        capability = candidate["capabilities"][0]
        capability["evidence_policy"]["minimum_ready_observations"] = 3
        capability["criteria"].append({
            "id": "transfer",
            "title": "Transfers the method",
            "description": "Applies the method in a distinct context.",
            "minimum_score": 0.8,
        })

        report = _build_report(
            Path("baseline.json"), Path("candidate.json"),
            baseline, candidate, None, None,
        )
        self.assertEqual(report["summary"]["course_fields_changed"], 0)
        self.assertEqual(report["summary"]["capabilities_changed"], 1)
        self.assertEqual(
            report["changes"]["capabilities"]["changed"][0]["fields"],
            ["criteria", "evidence_policy"],
        )
        self.assertTrue(any(
            item["code"] == "capability_semantics_changed"
            for item in report["issues"]
        ))

    def test_activity_target_and_prerequisite_changes_are_release_impact(self) -> None:
        baseline = sample_course()
        candidate = deepcopy(baseline)
        activity = candidate["activities"][0]
        activity["capability_targets"] = [candidate["capabilities"][1]["ref"]]
        activity["prerequisite_capabilities"] = [{
            "capability": candidate["capabilities"][0]["ref"],
            "minimum_level": "ready_to_layer",
        }]

        report = _build_report(
            Path("baseline.json"), Path("candidate.json"),
            baseline, candidate, None, None,
        )
        self.assertEqual(report["summary"]["course_fields_changed"], 0)
        self.assertEqual(report["summary"]["activities_changed"], 1)
        self.assertEqual(
            report["changes"]["activities"]["changed"][0]["fields"],
            ["capability_targets", "prerequisite_capabilities"],
        )
        self.assertTrue(any(
            item["code"] == "activity_semantics_changed"
            for item in report["issues"]
        ))

    def test_json_cli_output_is_machine_readable(self) -> None:
        course = sample_course()
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            baseline_path = root / "baseline.json"
            candidate_path = root / "candidate.json"
            baseline_path.write_text(json.dumps(course), encoding="utf-8")
            candidate_path.write_text(json.dumps(course), encoding="utf-8")
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                self.assertEqual(main([str(baseline_path), str(candidate_path), "--json"]), 0)
            report = json.loads(output.getvalue())
            self.assertEqual(report["course_id"], "sample-course")

    def test_removed_stateful_entities_are_breaking_and_suggest_renames(self) -> None:
        baseline = sample_course()
        candidate = deepcopy(baseline)
        renamed = candidate["nodes"].pop()
        renamed["id"] = "renamed-second-node"
        renamed["knowledge_points"][0]["id"] = "renamed-second-core"
        renamed["knowledge_points"][0]["problems"][0]["id"] = "renamed-second-problem"
        candidate["nodes"].append(renamed)
        candidate["capability_edges"][0]["to"]["capability_id"] = "renamed-second-core"

        report = _build_report(
            Path("baseline.json"),
            Path("candidate.json"),
            baseline,
            candidate,
            None,
            None,
        )
        severities = {item["severity"] for item in report["issues"]}
        self.assertIn("BREAKING", severities)
        self.assertTrue(
            any(
                item["old_id"] == "second-node"
                and item["possible_replacement"] == "renamed-second-node"
                for item in report["possible_renames"]
            )
        )

    def test_dangling_candidate_media_reference_is_error(self) -> None:
        baseline = sample_course()
        candidate = deepcopy(baseline)
        candidate["nodes"][0]["media"] = [{"asset_id": "missing-diagram"}]
        report = _build_report(
            Path("baseline.json"),
            Path("candidate.json"),
            baseline,
            candidate,
            None,
            None,
        )
        self.assertTrue(
            any(item["code"] == "dangling_media_reference" for item in report["issues"])
        )

    def test_graph_auditor_warns_about_orphaned_media(self) -> None:
        course = sample_course()
        course["media_assets"].append(
            {"id": "orphan", "kind": "image", "src": "assets/orphan.svg", "alt": "Unused."}
        )
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "assets").mkdir()
            (root / "assets" / "diagram.svg").write_text("<svg/>", encoding="utf-8")
            (root / "assets" / "orphan.svg").write_text("<svg/>", encoding="utf-8")
            auditor = Auditor(root / "course.json")
            auditor.audit(course)
        self.assertTrue(
            any("declared media asset is unused" in item.message for item in auditor.diagnostics)
        )

    def test_graph_auditor_uses_configurable_problem_bank_floor(self) -> None:
        course = sample_course()
        auditor = Auditor(Path("course.json"), min_problems=4)
        auditor.audit(course)
        thin_bank_warnings = [
            item for item in auditor.diagnostics if "fewer than 4 complementary" in item.message
        ]
        self.assertEqual(len(thin_bank_warnings), 2)

    def test_graph_auditor_requires_a_separate_review_reserve(self) -> None:
        course = sample_course()
        for node in course["nodes"]:
            problems = node["knowledge_points"][0]["problems"]
            problems.extend(
                [
                    {
                        "id": f"{node['id']}-review-one",
                        "type": "written",
                        "prompt": "Solve a fresh delayed-retrieval case.",
                        "rubric": "Require a correct application to the fresh case.",
                        "reserved_for_review": True,
                    },
                    {
                        "id": f"{node['id']}-review-two",
                        "type": "written",
                        "prompt": "Diagnose a fresh misconception after a delay.",
                        "rubric": "Require the misconception and a valid correction.",
                        "reserved_for_review": True,
                    },
                ]
            )
        auditor = Auditor(Path("course.json"), min_problems=3, min_review_problems=2)
        auditor.audit(course)
        self.assertFalse(
            any("reserved for spaced review" in item.message for item in auditor.diagnostics)
        )

        course["nodes"][0]["knowledge_points"][0]["problems"][-2][
            "reserved_for_review"
        ] = False
        course["nodes"][0]["knowledge_points"][0]["problems"][-1][
            "reserved_for_review"
        ] = False
        auditor = Auditor(Path("course.json"), min_problems=3, min_review_problems=2)
        auditor.audit(course)
        self.assertTrue(
            any(
                item.severity == "ERROR" and "reserved for spaced review" in item.message
                for item in auditor.diagnostics
            )
        )

    def test_graph_auditor_rejects_non_boolean_review_reserve(self) -> None:
        course = sample_course()
        course["nodes"][0]["knowledge_points"][0]["problems"][0][
            "reserved_for_review"
        ] = "yes"
        auditor = Auditor(Path("course.json"))
        auditor.audit(course)
        self.assertTrue(
            any(
                item.location.endswith(".reserved_for_review")
                and item.severity == "ERROR"
                for item in auditor.diagnostics
            )
        )

    def test_graph_auditor_rejects_missing_review_reserve_flag(self) -> None:
        course = sample_course()
        course["nodes"][0]["knowledge_points"][0]["problems"][0].pop(
            "reserved_for_review"
        )
        auditor = Auditor(Path("course.json"), min_problems=2, min_review_problems=1)
        auditor.audit(course)
        self.assertTrue(
            any(
                item.location.endswith(".reserved_for_review")
                and "explicitly set" in item.message
                for item in auditor.diagnostics
            )
        )

    def test_graph_auditor_accepts_cross_course_capability_edge_shape(self) -> None:
        course = sample_course()
        course["capability_edges"].append({
            "from": {"course_id": "foundations", "release_id": "foundations@0", "capability_id": "number-sense-core"},
            "to": {"course_id": "sample-course", "release_id": "sample-course@0", "capability_id": "first-core"},
            "kind": "prerequisite", "minimum_level": "ready_to_layer",
            "metadata": {"label": "The first capability requires number sense."},
        })
        auditor = Auditor(Path("course.json"))
        auditor.audit(course)
        self.assertFalse(
            any(
                item.location.startswith("$.capability_edges")
                and item.severity == "ERROR"
                for item in auditor.diagnostics
            )
        )

    def test_graph_auditor_rejects_capability_edge_without_local_endpoint(self) -> None:
        course = sample_course()
        course["capability_edges"] = [
            {
                "from": {"course_id": "foundations", "release_id": "foundations@0", "capability_id": "number-sense-core"},
                "to": {"course_id": "algebra", "release_id": "algebra@0", "capability_id": "linear-equations-core"},
                "kind": "prerequisite",
                "minimum_level": "ready_to_layer",
            }
        ]
        auditor = Auditor(Path("course.json"))
        auditor.audit(course)
        self.assertTrue(
            any(
                "declaring course must contain" in item.message
                for item in auditor.diagnostics
            )
        )

    def test_source_map_scope_and_entry_additions_are_reported(self) -> None:
        course = sample_course()
        baseline_map = sample_source_map()
        candidate_map = deepcopy(baseline_map)
        candidate_map["scope"].append("Chapter 2")
        candidate_map["entries"].append(
            {
                "source_anchor": "Chapter 2, paragraph 1",
                "source_atom": "The second capability.",
                "learner_action": "Apply it.",
                "disposition": "teach",
                "source_role": "direct",
                "node_id": "second-node",
                "knowledge_point_id": "second-core",
            }
        )
        report = _build_report(
            Path("baseline.json"),
            Path("candidate.json"),
            course,
            deepcopy(course),
            baseline_map,
            candidate_map,
        )
        source = report["changes"]["source_map"]
        self.assertEqual(source["scope_added"], ["Chapter 2"])
        self.assertEqual(len(source["entries_added"]), 1)

    def test_cross_course_capability_edge_changes_are_reported(self) -> None:
        baseline = sample_course()
        candidate = deepcopy(baseline)
        candidate["capability_edges"].append({
            "from": {"course_id": "foundations", "release_id": "foundations@0", "capability_id": "number-sense-core"},
            "to": {"course_id": "sample-course", "release_id": "sample-course@0", "capability_id": "first-core"},
            "kind": "prerequisite", "minimum_level": "ready_to_layer",
        })
        report = _build_report(
            Path("baseline.json"),
            Path("candidate.json"),
            baseline,
            candidate,
            None,
            None,
        )
        self.assertEqual(report["summary"]["capability_edges_added"], 1)
        self.assertEqual(len(report["changes"]["capability_edges"]["added"]), 1)
        self.assertTrue(
            any(item["code"] == "capability_edge_added" for item in report["issues"])
        )

    def test_cli_requires_acknowledgement_for_breaking_changes(self) -> None:
        baseline = sample_course()
        candidate = deepcopy(baseline)
        candidate["nodes"].pop()
        candidate["capability_edges"] = []
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            baseline_path = root / "baseline.json"
            candidate_path = root / "candidate.json"
            baseline_path.write_text(json.dumps(baseline), encoding="utf-8")
            candidate_path.write_text(json.dumps(candidate), encoding="utf-8")
            with contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(main([str(baseline_path), str(candidate_path), "--json"]), 1)
                self.assertEqual(
                    main([str(baseline_path), str(candidate_path), "--json", "--allow-breaking"]),
                    0,
                )


if __name__ == "__main__":
    unittest.main()
