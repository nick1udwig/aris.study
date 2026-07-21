import unittest
from pathlib import Path

from audit_reading_bundle import Auditor


def build_bundle():
    return {
        "work_publication": {
            "work": {
                "id": "sample-work",
                "title": "A Sample Work",
                "description": "A short public-domain sample.",
                "subjects": ["sampling"],
            },
            "edition": {
                "id": "sample-work-edition",
                "work_id": "sample-work",
                "title": "A Sample Work — test edition",
                "rights": "public_domain",
                "rights_note": "Published before 1900; verified against the scanned first edition.",
                "source_url": "https://example.org/sample-work",
                "version": "snapshot-abc123-v1",
            },
            "segments": [
                {
                    "id": "sample-seg-1",
                    "stable_locator": "ch-1.p-1",
                    "title": "Opening",
                    "spoiler_level": 0,
                    "body": "The opening paragraph of the sample work, quoted verbatim for testing.",
                },
                {
                    "id": "sample-seg-2",
                    "stable_locator": "ch-1.p-2",
                    "title": "Turn",
                    "spoiler_level": 1,
                    "body": "The second paragraph of the sample work, where the situation turns sharply.",
                },
            ],
        },
        "source_packets": [
            {
                "id": "sample-packet",
                "edition_id": "sample-work-edition",
                "title": "Sample opening packet",
                "version": "snapshot-abc123-v1",
                "instructions": "Read in two bounded passes and cite the paragraph locator.",
                "citation_style": "chapter.paragraph locator",
                "closed_book": True,
                "allowed_segment_ids": ["sample-seg-1", "sample-seg-2"],
            }
        ],
        "reading_guides": [
            {
                "id": "sample-guide",
                "version": "snapshot-abc123-v1",
                "title": "Reading the sample opening",
                "description": "Read the opening closely, then reconstruct it from memory.",
                "work_id": "sample-work",
                "edition_id": "sample-work-edition",
                "source_packet_id": "sample-packet",
                "themes": ["sampling"],
                "difficulty": 1,
                "steps": [
                    {
                        "id": "sample-before",
                        "phase": "before",
                        "title": "Before reading",
                        "prompt": "Predict what the opening will establish.",
                        "estimated_minutes": 2,
                    },
                    {
                        "id": "sample-read-1",
                        "phase": "during",
                        "title": "Read the opening",
                        "prompt": "Read the first paragraph and mark the framing phrase.",
                        "segment_ids": ["sample-seg-1"],
                        "spoiler_ceiling": 0,
                        "annotation_prompts": ["Which phrase frames the stakes?"],
                        "required_annotations": 1,
                        "estimated_minutes": 4,
                    },
                    {
                        "id": "sample-read-2",
                        "phase": "during",
                        "title": "Read the turn",
                        "prompt": "Read the second paragraph and revise your prediction.",
                        "segment_ids": ["sample-seg-2"],
                        "spoiler_ceiling": 1,
                        "annotation_prompts": ["Where exactly does the situation turn?"],
                        "required_annotations": 1,
                        "estimated_minutes": 4,
                    },
                    {
                        "id": "sample-after",
                        "phase": "after",
                        "title": "Interpret",
                        "prompt": "Explain the turn using at least one paragraph locator.",
                        "estimated_minutes": 8,
                        "assess": True,
                    },
                    {
                        "id": "sample-delayed",
                        "phase": "delayed",
                        "title": "Reconstruct",
                        "prompt": "Without the text, reconstruct the turn and apply its pattern elsewhere.",
                        "estimated_minutes": 8,
                        "delayed_hours": 72,
                        "assess": True,
                    },
                ],
                "rubric": {
                    "id": "sample-rubric",
                    "version": "v1",
                    "title": "Warranted interpretation",
                    "criteria": [
                        {
                            "id": "interpretation",
                            "title": "Warranted interpretation",
                            "description": "Makes a specific claim grounded in cited text.",
                            "weight": 1,
                            "levels": [
                                {"score": 0, "label": "Summary", "description": "Retells without a claim."},
                                {"score": 1, "label": "Warranted", "description": "Claims and grounds precisely."},
                            ],
                        }
                    ],
                },
            }
        ],
    }


def run_audit(bundle, source_texts=None):
    auditor = Auditor(Path("test.bundle.json"))
    auditor.audit(bundle, source_texts or {})
    return auditor


def messages(auditor, severity):
    return [f"{item.location}: {item.message}" for item in auditor.diagnostics if item.severity == severity]


class CleanBundleTest(unittest.TestCase):
    def test_valid_bundle_has_no_diagnostics(self):
        auditor = run_audit(build_bundle())
        self.assertEqual([], [f"{d.severity} {d.location}: {d.message}" for d in auditor.diagnostics])


class ProtocolErrorTest(unittest.TestCase):
    def assert_error(self, mutate, fragment):
        bundle = build_bundle()
        mutate(bundle)
        auditor = run_audit(bundle)
        found = messages(auditor, "ERROR")
        self.assertTrue(any(fragment in message for message in found), f"{fragment!r} not in {found}")

    def test_restricted_rights_are_rejected(self):
        self.assert_error(
            lambda bundle: bundle["work_publication"]["edition"].update(rights="restricted"),
            "restricted",
        )

    def test_duplicate_locators_are_rejected(self):
        def mutate(bundle):
            segments = bundle["work_publication"]["segments"]
            segments[1]["stable_locator"] = segments[0]["stable_locator"]

        self.assert_error(mutate, "duplicate stable_locator")

    def test_packet_segment_must_exist(self):
        self.assert_error(
            lambda bundle: bundle["source_packets"][0]["allowed_segment_ids"].append("ghost"),
            "not in the edition",
        )

    def test_guide_covers_every_allowed_segment(self):
        def mutate(bundle):
            steps = bundle["reading_guides"][0]["steps"]
            bundle["reading_guides"][0]["steps"] = [step for step in steps if step["id"] != "sample-read-2"]

        self.assert_error(mutate, "never revealed by a during step")

    def test_spoiler_ceiling_gates_segments(self):
        self.assert_error(
            lambda bundle: bundle["reading_guides"][0]["steps"][2].update(spoiler_ceiling=0),
            "exceeds the step ceiling",
        )

    def test_segment_reuse_across_steps_is_rejected(self):
        self.assert_error(
            lambda bundle: bundle["reading_guides"][0]["steps"][2].update(segment_ids=["sample-seg-1"]),
            "already revealed",
        )

    def test_delayed_floor_is_24_hours(self):
        self.assert_error(
            lambda bundle: bundle["reading_guides"][0]["steps"][-1].update(delayed_hours=8),
            "at least 24",
        )

    def test_phase_order_is_enforced(self):
        def mutate(bundle):
            steps = bundle["reading_guides"][0]["steps"]
            steps[0], steps[1] = steps[1], steps[0]

        self.assert_error(mutate, "order is before, during, after, delayed")

    def test_before_step_cannot_reveal_sources(self):
        self.assert_error(
            lambda bundle: bundle["reading_guides"][0]["steps"][0].update(segment_ids=["sample-seg-1"]),
            "before-reading steps cannot",
        )

    def test_annotation_requirement_needs_prompts(self):
        self.assert_error(
            lambda bundle: bundle["reading_guides"][0]["steps"][1].update(annotation_prompts=[]),
            "need at least one annotation prompt",
        )

    def test_rubric_weights_must_sum_to_one(self):
        self.assert_error(
            lambda bundle: bundle["reading_guides"][0]["rubric"]["criteria"][0].update(weight=0.5),
            "sum to 1",
        )

    def test_capability_evidence_requires_placement(self):
        self.assert_error(
            lambda bundle: bundle["reading_guides"][0].update(
                capability_targets=[{"course_id": "c", "release_id": "r", "capability_id": "cap"}]
            ),
            "requires course and node placement",
        )

    def test_total_minutes_are_bounded(self):
        def mutate(bundle):
            for step in bundle["reading_guides"][0]["steps"]:
                step["estimated_minutes"] = 120

        self.assert_error(mutate, "total estimated minutes")


class QualityWarningTest(unittest.TestCase):
    def assert_warning(self, mutate, fragment):
        bundle = build_bundle()
        mutate(bundle)
        auditor = run_audit(bundle)
        found = messages(auditor, "WARN")
        self.assertTrue(any(fragment in message for message in found), f"{fragment!r} not in {found}")

    def test_short_delay_warns_against_docs(self):
        self.assert_warning(
            lambda bundle: bundle["reading_guides"][0]["steps"][-1].update(delayed_hours=48),
            "below the recommended 72",
        )

    def test_missing_rights_note_warns(self):
        self.assert_warning(
            lambda bundle: bundle["work_publication"]["edition"].update(rights_note=""),
            "rights_note",
        )

    def test_spoiler_regression_warns(self):
        def mutate(bundle):
            segments = bundle["work_publication"]["segments"]
            segments[0]["spoiler_level"] = 2
            steps = bundle["reading_guides"][0]["steps"]
            steps[1]["spoiler_ceiling"] = 2

        self.assert_warning(mutate, "spoiler_level decreases")

    def test_unknown_field_warns(self):
        self.assert_warning(
            lambda bundle: bundle["reading_guides"][0]["steps"][0].update(spoiler_celing=1),
            "unknown field",
        )

    def test_annotation_free_reading_warns(self):
        def mutate(bundle):
            bundle["reading_guides"][0]["steps"][1].update(required_annotations=0)
            bundle["reading_guides"][0]["steps"][1].pop("annotation_prompts")

        self.assert_warning(mutate, "no required annotations")


class FidelityTest(unittest.TestCase):
    def full_source(self):
        bundle = build_bundle()
        bodies = [segment["body"] for segment in bundle["work_publication"]["segments"]]
        return "PREFACE\n\n" + "\n\n".join(bodies) + "\n\nTHE END\n"

    def test_verbatim_bodies_pass(self):
        auditor = run_audit(build_bundle(), {"source.txt": self.full_source()})
        self.assertEqual([], messages(auditor, "ERROR"))

    def test_paraphrase_is_rejected(self):
        bundle = build_bundle()
        bundle["work_publication"]["segments"][0]["body"] = "A paraphrased opening that never appears in the source."
        auditor = run_audit(bundle, {"source.txt": self.full_source()})
        self.assertTrue(any("not verbatim" in message for message in messages(auditor, "ERROR")))

    def test_typography_drift_is_diagnosed(self):
        bundle = build_bundle()
        bundle["work_publication"]["segments"][1]["body"] = (
            bundle["work_publication"]["segments"][1]["body"].replace("turns sharply", "turns — sharply")
        )
        source = self.full_source().replace("turns sharply", "turns - sharply")
        auditor = run_audit(bundle, {"source.txt": source})
        self.assertTrue(
            any("normalizing whitespace, quotes, or dashes" in message for message in messages(auditor, "ERROR"))
        )


if __name__ == "__main__":
    unittest.main()
