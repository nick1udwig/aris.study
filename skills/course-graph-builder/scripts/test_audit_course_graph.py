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
    return {
        "id": "test-course",
        "title": "Test course",
        "description": "A test course.",
        "source": "test source",
        "media_assets": [],
        "nodes": nodes,
        "edges": edges or [],
        "inter_course_edges": [],
    }


class CourseOpeningAuditTests(unittest.TestCase):
    def audit(self, data):
        auditor = Auditor(Path("course.json"), min_problems=2, min_review_problems=1)
        auditor.audit(data)
        return auditor.diagnostics

    def test_missing_orientation_is_visible(self):
        diagnostics = self.audit(course([node("ordinary-lesson")]))
        self.assertTrue(any("missing a gentle lesson" in item.message for item in diagnostics))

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
            any("multiple candidate mastery targets" in item.message for item in diagnostics)
        )

    def test_orientation_rejects_incoming_inter_course_prerequisite(self):
        data = course([node("welcome-lesson", tags=["course-orientation"])])
        data["inter_course_edges"] = [
            {
                "from": {"course_id": "other-course", "node_id": "other-foundation"},
                "to": {"course_id": "test-course", "node_id": "welcome-lesson"},
                "kind": "prerequisite",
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
            or "multiple candidate mastery targets" in item.message
        ]
        self.assertEqual(opening_messages, [])


if __name__ == "__main__":
    unittest.main()
