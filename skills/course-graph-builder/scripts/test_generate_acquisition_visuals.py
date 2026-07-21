import unittest
import xml.etree.ElementTree as ET

import generate_acquisition_visuals as visuals


class AcquisitionVisualLayoutTests(unittest.TestCase):
    def visual(self, asset_id):
        return next(visual for visual in visuals.VISUALS if visual.asset_id == asset_id)

    def test_reported_dense_flow_reserves_a_label_lane(self):
        visual = self.visual("tiny-compiler-pipeline-map")
        svg = visuals.render_flow(visual)
        root = ET.fromstring(svg)
        namespace = {"svg": "http://www.w3.org/2000/svg"}
        labels = {
            "".join(element.itertext()): float(element.attrib["y"])
            for element in root.findall("svg:text", namespace)
        }
        self.assertLess(labels["tokenizer"], 245)
        self.assertLess(labels["transformer"], 245)

    def test_graph_expands_canvas_to_keep_callout_below_nodes(self):
        visual = self.visual("aris-study-course-ownership-map")
        root = ET.fromstring(visuals.render_graph(visual))
        self.assertGreater(float(root.attrib["height"]), 700)

    def test_graph_rejects_overlapping_nodes(self):
        visual = visuals.Visual(
            course="aris-study",
            node="test",
            asset_id="overlap-test",
            title="Overlap test",
            subtitle="",
            caption="",
            alt="",
            lead="",
            kind="graph",
            data={
                "nodes": [
                    {"id": "one", "label": "One", "x": 300, "y": 300, "shape": "box"},
                    {"id": "two", "label": "Two", "x": 300, "y": 300, "shape": "box"},
                ],
                "edges": [],
            },
        )
        with self.assertRaisesRegex(ValueError, "overlap"):
            visuals.render_graph(visual)


if __name__ == "__main__":
    unittest.main()
