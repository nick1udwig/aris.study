import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from audit_course_graph import Auditor


def problem(problem_id, reserved):
    return {
        "id": problem_id,
        "type": "written",
        "prompt": f"Apply the lesson to concrete case {problem_id} and justify the result.",
        "rubric": "The response must identify the supplied case, apply the target relation, and justify the resulting decision.",
        "sample_answer": "The supplied case satisfies the target relation because its stated condition leads to the requested result.",
        "reserved_for_review": reserved,
    }


def node(node_id, *, tags=None, exposition="One relation connects the supplied input to its outcome."):
    return {
        "id": node_id,
        "title": "One relation",
        "summary": "Apply one relation to a supplied case.",
        "tags": tags or [],
        "knowledge_points": [
            {
                "id": f"{node_id}-point",
                "title": "Input-to-outcome relation",
                "exposition": exposition,
                "example": "For input alpha, the stated relation produces outcome beta because the required condition holds.",
                "examples": [
                    "For input alpha, the stated relation produces outcome beta because the required condition holds."
                ],
                "problems": [
                    problem(f"{node_id}-acquisition", False),
                    problem(f"{node_id}-review", True),
                ],
            }
        ],
    }


def course(nodes, edges=None):
    data = {
        "schema_version": 3,
        "id": "test-course",
        "release_id": "test-course@0",
        "title": "Test course",
        "description": "A test course.",
        "source": "test source",
        "media_assets": [],
        "nodes": nodes,
        "capability_edges": [],
    }
    data["capabilities"] = []
    data["activities"] = []
    for lesson in nodes:
        targets = []
        for point in lesson["knowledge_points"]:
            ref = {
                "course_id": data["id"],
                "release_id": data["release_id"],
                "capability_id": point["id"],
            }
            data["capabilities"].append({
                "ref": ref,
                "type": "knowledge_point",
                "title": point["title"],
                "description": point["title"],
                "rollup_node": {"course_id": data["id"], "node_id": lesson["id"]},
                "criteria": [{
                    "id": "correctness",
                    "title": "Correctness",
                    "description": "The response satisfies the authored task rubric.",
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
            targets.append(ref)
        minutes = 2 + sum(
            2 + len(point.get("problems", [])) * 2
            for point in lesson["knowledge_points"]
        )
        data["activities"].append({
            "id": f"lesson:{data['id']}:{lesson['id']}",
            "version": data["release_id"],
            "kind": "lesson",
            "title": lesson["title"],
            "course_id": data["id"],
            "release_id": data["release_id"],
            "node_id": lesson["id"],
            "capability_targets": targets,
            "stages": [
                {
                    "id": "practice",
                    "kind": "attempt",
                    "title": lesson["title"],
                    "required": True,
                }
            ],
            "support": {"max_assistance_level": 3},
            "estimated_minutes": minutes,
        })
    node_capabilities = {
        lesson["id"]: [
            point["id"] for point in lesson["knowledge_points"]
            if point.get("problems")
        ]
        for lesson in nodes
    }
    for edge in edges or []:
        for source in node_capabilities.get(edge["from"], []):
            for target in node_capabilities.get(edge["to"], []):
                converted = {
                    "from": {
                        "course_id": data["id"], "release_id": data["release_id"],
                        "capability_id": source,
                    },
                    "to": {
                        "course_id": data["id"], "release_id": data["release_id"],
                        "capability_id": target,
                    },
                    "kind": edge["kind"],
                }
                if edge["kind"] == "prerequisite":
                    converted["minimum_level"] = "ready_to_layer"
                if edge["kind"] == "encompassing":
                    converted["weight"] = edge.get("weight", 1)
                    converted["criterion_mappings"] = edge.get(
                        "criterion_mappings",
                        [{"from_criterion": "correctness", "to_criterion": "correctness"}],
                    )
                if "metadata" in edge:
                    converted["metadata"] = edge["metadata"]
                data["capability_edges"].append(converted)
    return data


class CourseOpeningAuditTests(unittest.TestCase):
    def audit(self, data):
        auditor = Auditor(Path("course.json"), min_problems=2, min_review_problems=1)
        auditor.audit(data)
        return auditor.diagnostics

    def test_missing_orientation_is_visible(self):
        diagnostics = self.audit(course([node("ordinary-lesson")]))
        self.assertTrue(any("missing a gentle lesson" in item.message for item in diagnostics))

    def test_pre_v3_graph_is_rejected(self):
        data = course([node("ordinary-lesson")])
        del data["schema_version"]
        del data["release_id"]
        del data["capabilities"]
        del data["activities"]
        messages = [item.message for item in self.audit(data)]
        self.assertTrue(any("convert pre-v3" in message for message in messages))
        self.assertTrue(any("explicitly declare" in message for message in messages))

    def test_orientation_must_be_first_and_unblocked(self):
        diagnostics = self.audit(
            course(
                [
                    node("ordinary-lesson"),
                    node("welcome-lesson", tags=["course-orientation"]),
                ],
                [
                    {
                        "from": "ordinary-lesson",
                        "to": "welcome-lesson",
                        "kind": "prerequisite",
                        "metadata": {"label": "A deliberately invalid opening dependency."},
                    }
                ],
            )
        )
        messages = [item.message for item in diagnostics]
        self.assertTrue(any("should be the first node" in message for message in messages))
        self.assertTrue(any("incoming prerequisite" in message for message in messages))

    def test_root_glossary_bundle_gets_atomicity_warning(self):
        diagnostics = self.audit(
            course(
                [
                    node(
                        "welcome-lesson",
                        tags=["course-orientation"],
                        exposition=(
                            "A token is one labeled source piece. "
                            "An abstract syntax tree is a typed hierarchy of program structure."
                        ),
                    )
                ]
            )
        )
        self.assertTrue(
            any("multiple candidate capability targets" in item.message for item in diagnostics)
        )

    def test_orientation_rejects_incoming_inter_course_prerequisite(self):
        data = course([node("welcome-lesson", tags=["course-orientation"])])
        data["capability_edges"] = [
            {
                "from": {"course_id": "other-course", "release_id": "other-course@0", "capability_id": "other-foundation-point"},
                "to": {"course_id": "test-course", "release_id": "test-course@0", "capability_id": "welcome-lesson-point"},
                "kind": "prerequisite",
                "minimum_level": "ready_to_layer",
                "metadata": {"label": "A deliberately invalid external opening gate."},
            }
        ]
        diagnostics = self.audit(data)
        self.assertTrue(any("incoming prerequisite" in item.message for item in diagnostics))

    def test_atomic_orientation_passes_opening_checks(self):
        diagnostics = self.audit(
            course([node("welcome-lesson", tags=["course-orientation"])])
        )
        opening_messages = [
            item.message
            for item in diagnostics
            if "course-orientation" in item.message
            or "multiple candidate capability targets" in item.message
        ]
        self.assertEqual(opening_messages, [])

    def test_encompassing_edge_requires_complete_criterion_mapping(self):
        data = course(
            [node("component"), node("synthesis")],
            [
                {
                    "from": "synthesis",
                    "to": "component",
                    "kind": "encompassing",
                    "weight": 0.7,
                    "metadata": {"label": "Every synthesis task exposes the component criterion."},
                }
            ],
        )
        del data["capability_edges"][0]["criterion_mappings"]
        diagnostics = self.audit(data)
        self.assertTrue(
            any("requires criterion mappings" in item.message for item in diagnostics)
        )


class AuditorEntrypointTests(unittest.TestCase):
    def test_legacy_entrypoints_delegate_to_the_canonical_auditor(self):
        scripts = Path(__file__).resolve().parent
        skills = scripts.parents[1]
        entrypoints = [
            scripts / "audit_course_graph.py",
            skills / "agent-first-course-graph-builder" / "scripts" / "audit_course_graph.py",
            skills / "agent-first-course-graph-builder-claude" / "scripts" / "audit_course_graph.py",
        ]
        with tempfile.TemporaryDirectory() as directory:
            course_path = Path(directory) / "course.json"
            course_path.write_text(
                json.dumps(course([node("ordinary-lesson")])), encoding="utf-8"
            )

            def run(entrypoint):
                return subprocess.run(
                    [
                        sys.executable,
                        str(entrypoint),
                        str(course_path),
                        "--min-problems",
                        "2",
                        "--min-review-problems",
                        "1",
                        "--max-diagnostics",
                        "0",
                    ],
                    check=False,
                    capture_output=True,
                    text=True,
                )

            canonical = run(entrypoints[0])
            for entrypoint in entrypoints[1:]:
                delegated = run(entrypoint)
                self.assertEqual(delegated.returncode, canonical.returncode, entrypoint)
                self.assertEqual(delegated.stdout, canonical.stdout, entrypoint)
                self.assertEqual(delegated.stderr, canonical.stderr, entrypoint)


if __name__ == "__main__":
    unittest.main()
