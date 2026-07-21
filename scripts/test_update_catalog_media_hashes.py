#!/usr/bin/env python3

from __future__ import annotations

import hashlib
import json
import pathlib
import tempfile
import unittest

import update_catalog_media_hashes


def digest(path: pathlib.Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


class UpdateCatalogMediaHashesTest(unittest.TestCase):
    def test_upgrade_verifies_release_and_pins_unique_media(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            catalog = pathlib.Path(temporary)
            topic = catalog / "topic"
            assets = topic / "assets"
            assets.mkdir(parents=True)
            first = assets / "a.svg"
            second = assets / "b.svg"
            first.write_text("<svg>a</svg>", encoding="utf-8")
            second.write_text("<svg>b</svg>", encoding="utf-8")
            graph = topic / "course-sol-u-v0.json"
            graph.write_text(
                json.dumps(
                    {
                        "media_assets": [
                            {"id": "b", "src": "assets/b.svg"},
                            {"id": "a", "src": "assets/a.svg"},
                            {"id": "a-again", "src": "assets/a.svg"},
                        ]
                    }
                ),
                encoding="utf-8",
            )
            source_map = topic / "course-sol-u-v0.source-map.json"
            source_map.write_text("{}", encoding="utf-8")
            manifest_path = catalog / "catalog-manifest.json"
            manifest_path.write_text(
                json.dumps(
                    {
                        "schema_version": 3,
                        "releases": [
                            {
                                "release_id": "course@0",
                                "graph_path": "topic/course-sol-u-v0.json",
                                "source_map_path": "topic/course-sol-u-v0.source-map.json",
                                "graph_sha256": digest(graph),
                                "source_map_sha256": digest(source_map),
                            }
                        ],
                    }
                ),
                encoding="utf-8",
            )

            self.assertEqual(update_catalog_media_hashes.upgrade(catalog), 2)

            manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
            self.assertEqual(manifest["schema_version"], 4)
            self.assertEqual(
                manifest["releases"][0]["media"],
                [
                    {"path": "topic/assets/a.svg", "sha256": digest(first)},
                    {"path": "topic/assets/b.svg", "sha256": digest(second)},
                ],
            )

    def test_upgrade_refuses_to_repin_a_stale_release(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            catalog = pathlib.Path(temporary)
            graph = catalog / "course-sol-u-v0.json"
            source_map = catalog / "course-sol-u-v0.source-map.json"
            graph.write_text(json.dumps({"media_assets": []}), encoding="utf-8")
            source_map.write_text("{}", encoding="utf-8")
            manifest_path = catalog / "catalog-manifest.json"
            original = {
                "schema_version": 3,
                "releases": [
                    {
                        "release_id": "course@0",
                        "graph_path": graph.name,
                        "source_map_path": source_map.name,
                        "graph_sha256": "0" * 64,
                        "source_map_sha256": digest(source_map),
                    }
                ],
            }
            manifest_path.write_text(json.dumps(original), encoding="utf-8")

            with self.assertRaisesRegex(ValueError, "graph hash is already stale"):
                update_catalog_media_hashes.upgrade(catalog)

            self.assertEqual(
                json.loads(manifest_path.read_text(encoding="utf-8")), original
            )


if __name__ == "__main__":
    unittest.main()
