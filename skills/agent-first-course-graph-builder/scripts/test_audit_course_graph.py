import contextlib
import io
import json
import tempfile
import unittest
from pathlib import Path

from audit_course_graph import Auditor, main


def problem(problem_id, reserved):
    return {
        "id": problem_id,
        "type": "written",
        "prompt": f"Apply the lesson to concrete case {problem_id} and justify the result.",
        "rubric": f"For case {problem_id}, the response must identify the supplied case, apply the target relation, and justify the resulting decision.",
        "sample_answer": f"In case {problem_id}, the supplied condition maps the input to the requested result.",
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


def motivation_node(node_id="course-motivation", exposition=None):
    return {
        "id": node_id,
        "title": "Why this course matters",
        "summary": "See the useful destination before learning the details.",
        "tags": ["course-orientation"],
        "knowledge_points": [
            {
                "id": f"{node_id}-overview",
                "title": "A useful destination",
                "exposition": exposition
                or (
                    "Use this subject to make a useful class of decisions and connect its ideas "
                    "to practical work in neighboring domains."
                ),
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
        self.assertTrue(
            any(
                item.severity == "ERROR" and "missing an opening motivation node" in item.message
                for item in diagnostics
            )
        )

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
        self.assertTrue(any("opening block" in message for message in messages))
        self.assertTrue(any("incoming prerequisite" in message for message in messages))

    def test_non_assessable_motivation_may_omit_examples_and_problems(self):
        diagnostics = self.audit(course([motivation_node()]))
        self.assertFalse(
            any(
                item.severity == "ERROR"
                and (item.location.endswith(".example") or item.location.endswith(".problems"))
                for item in diagnostics
            ),
            diagnostics,
        )

    def test_multiple_motivation_nodes_may_form_the_opening_block(self):
        diagnostics = self.audit(
            course(
                [
                    motivation_node("first-motivation"),
                    motivation_node("second-motivation"),
                    node("ordinary-lesson"),
                ]
            )
        )
        self.assertFalse(
            any("exactly one" in item.message or "opening block" in item.message for item in diagnostics),
            diagnostics,
        )

    def test_motivation_is_limited_to_two_paragraphs(self):
        diagnostics = self.audit(
            course([motivation_node(exposition="Why this matters.\n\nWhere it connects.\n\nWhat comes next.")])
        )
        self.assertTrue(
            any(
                item.severity == "ERROR" and "one or two short paragraphs" in item.message
                for item in diagnostics
            )
        )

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
            any("defer those definitions to assessable lessons" in item.message for item in diagnostics)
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

    def test_motivation_cannot_gate_an_assessable_lesson(self):
        diagnostics = self.audit(
            course(
                [motivation_node(), node("ordinary-lesson")],
                [
                    {
                        "from": "course-motivation",
                        "to": "ordinary-lesson",
                        "kind": "prerequisite",
                        "metadata": {"label": "A motivation page is not skill evidence."},
                    }
                ],
            )
        )
        self.assertTrue(any("must not be a prerequisite" in item.message for item in diagnostics))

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


class WorkedExampleNoveltyAuditTests(unittest.TestCase):
    def audit(self, lesson):
        auditor = Auditor(Path("course.json"), min_problems=2, min_review_problems=1)
        auditor.audit(course([lesson]))
        return auditor.diagnostics

    def test_repeated_fenced_artifact_is_visible(self):
        lesson = node(
            "welcome-lesson",
            tags=["course-orientation"],
            exposition=(
                "A numeric expression produces one value.\n\n"
                "```sql\nSELECT 4 * 1.50 AS estimated_fee;\n```\n\n"
                "The result is 6.00 under estimated_fee."
            ),
        )
        knowledge_point = lesson["knowledge_points"][0]
        repeated_example = (
            "For four late days at 1.50 per day:\n\n"
            "```sql\nSELECT 4 * 1.50 AS estimated_fee;\n```\n\n"
            "The result is 6.00 under estimated_fee."
        )
        knowledge_point["example"] = repeated_example
        knowledge_point["examples"] = [repeated_example]

        diagnostics = self.audit(lesson)

        self.assertTrue(
            any(
                "repeats a fenced artifact already presented in exposition" in item.message
                for item in diagnostics
            )
        )

    def test_materially_different_example_artifact_passes_novelty_check(self):
        lesson = node(
            "welcome-lesson",
            tags=["course-orientation"],
            exposition=(
                "A numeric expression produces one value.\n\n"
                "```sql\nSELECT 2 + 2 AS total;\n```"
            ),
        )
        knowledge_point = lesson["knowledge_points"][0]
        fresh_example = (
            "A fee uses four days at 1.50 per day:\n\n"
            "```sql\nSELECT 4 * 1.50 AS estimated_fee;\n```\n\n"
            "The expression produces 6.00 under estimated_fee."
        )
        knowledge_point["example"] = fresh_example
        knowledge_point["examples"] = [fresh_example]

        diagnostics = self.audit(lesson)

        self.assertFalse(
            any(
                "repeats a fenced artifact already presented in exposition" in item.message
                for item in diagnostics
            )
        )

    def test_near_identical_query_with_one_extra_clause_is_visible(self):
        lesson = node(
            "welcome-lesson",
            tags=["course-orientation"],
            exposition=(
                "Row and group filters act at different stages.\n\n"
                "```sql\n"
                "SELECT member_id, COUNT(*) AS current_loan_count\n"
                "FROM loans\n"
                "WHERE returned_on IS NULL\n"
                "GROUP BY member_id\n"
                "HAVING COUNT(*) >= 2\n"
                "ORDER BY member_id ASC;\n"
                "```"
            ),
        )
        knowledge_point = lesson["knowledge_points"][0]
        repeated_example = (
            "Trace the same rows without requiring output order:\n\n"
            "```sql\n"
            "SELECT member_id, COUNT(*) AS current_loan_count\n"
            "FROM loans WHERE returned_on IS NULL\n"
            "GROUP BY member_id HAVING COUNT(*) >= 2;\n"
            "```"
        )
        knowledge_point["example"] = repeated_example
        knowledge_point["examples"] = [repeated_example]

        diagnostics = self.audit(lesson)

        self.assertTrue(
            any(
                "repeats a fenced artifact already presented in exposition" in item.message
                for item in diagnostics
            )
        )


class LearnerVoiceAuditTests(unittest.TestCase):
    def audit(self, exposition):
        auditor = Auditor(Path("course.json"), min_problems=2, min_review_problems=1)
        auditor.audit(course([motivation_node(exposition=exposition)]))
        return auditor.diagnostics

    def test_author_and_reviewer_facing_exposition_is_rejected(self):
        diagnostics = self.audit(
            "This course requires the explicit list so a reviewer can audit the mapping directly. "
            "The lesson stays intentionally narrow."
        )
        messages = [item.message for item in diagnostics]
        self.assertTrue(any("course-policy language" in message for message in messages))
        self.assertTrue(any("reviewer-facing rationale" in message for message in messages))
        self.assertTrue(any("lesson-scope language" in message for message in messages))

    def test_learner_action_and_retrieval_cue_pass(self):
        diagnostics = self.audit(
            "Name the columns explicitly, then check each name-value pair from left to right. "
            "This catches missing or out-of-order values before the row is inserted."
        )
        self.assertFalse(
            any(
                "course-policy language" in item.message
                or "reviewer-facing rationale" in item.message
                or "lesson-scope language" in item.message
                or "course-authoring machinery" in item.message
                for item in diagnostics
            ),
            diagnostics,
        )


class AgentFirstCLITests(unittest.TestCase):
    def test_strict_mode_requires_source_map(self):
        with tempfile.TemporaryDirectory() as temporary_directory:
            course_path = Path(temporary_directory) / "course.json"
            course_path.write_text(
                json.dumps(course([node("welcome-lesson", tags=["course-orientation"])])),
                encoding="utf-8",
            )
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                result = main(
                    [
                        str(course_path),
                        "--strict",
                        "--min-problems",
                        "2",
                        "--min-review-problems",
                        "1",
                    ]
                )
            self.assertEqual(result, 1)
            self.assertIn("strict validation requires --source-map", output.getvalue())

    def test_strict_mode_accepts_mapped_course(self):
        with tempfile.TemporaryDirectory() as temporary_directory:
            root = Path(temporary_directory)
            course_path = root / "course.json"
            source_map_path = root / "course.source-map.json"
            course_path.write_text(
                json.dumps(course([motivation_node()])),
                encoding="utf-8",
            )
            source_map_path.write_text(
                json.dumps(
                    {
                        "course_id": "test-course",
                        "scope": ["Orient a learner to one grounded course destination."],
                        "target_learner": "A learner deciding why the subject is useful",
                        "available_modalities": ["text"],
                        "tools_required": [],
                        "assumed_knowledge": [],
                        "entries": [
                            {
                                "source_anchor": "Provided material, purpose paragraph",
                                "source_atom": "The subject supports practical decisions and connects to neighboring domains.",
                                "learner_action": "Connect the course destination to a practical learning goal.",
                                "disposition": "teach",
                                "source_role": "direct",
                                "node_id": "course-motivation",
                                "knowledge_point_id": "course-motivation-overview",
                            }
                        ],
                    }
                ),
                encoding="utf-8",
            )
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                result = main(
                    [
                        str(course_path),
                        "--strict",
                        "--min-problems",
                        "2",
                        "--min-review-problems",
                        "1",
                        "--source-map",
                        str(source_map_path),
                    ]
                )
            self.assertEqual(result, 0, output.getvalue())


if __name__ == "__main__":
    unittest.main()
