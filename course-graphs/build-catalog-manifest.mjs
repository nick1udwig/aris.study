#!/usr/bin/env node

import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const manifestNames = readdirSync(HERE, { withFileTypes: true })
  .filter((entry) => entry.isDirectory())
  .map((entry) => ({
    directory: entry.name,
    path: join(HERE, entry.name, "catalog-manifest.json"),
  }))
  .filter(({ path }) => {
    try {
      readFileSync(path);
      return true;
    } catch (error) {
      if (error?.code === "ENOENT") return false;
      throw error;
    }
  });

if (!manifestNames.length) {
  throw new Error("no course-local catalog manifests were found");
}

const manifests = manifestNames.map(({ directory, path }) => ({
  directory,
  manifest: JSON.parse(readFileSync(path, "utf8")),
}));
const [baseline] = manifests;
for (const { directory, manifest } of manifests) {
  if (manifest.schema_version !== 4) {
    throw new Error(`${directory}: expected catalog schema version 4`);
  }
  if (manifest.canonical_builder !== baseline.manifest.canonical_builder) {
    throw new Error(`${directory}: canonical_builder differs from the catalog baseline`);
  }
  if (
    JSON.stringify(manifest.quality_policy) !==
    JSON.stringify(baseline.manifest.quality_policy)
  ) {
    throw new Error(`${directory}: quality_policy differs from the catalog baseline`);
  }
}

const releaseIDs = new Set();
const releases = manifests.flatMap(({ directory, manifest }) =>
  manifest.releases.map((release) => {
    if (releaseIDs.has(release.release_id)) {
      throw new Error(`duplicate release_id: ${release.release_id}`);
    }
    releaseIDs.add(release.release_id);
    return {
      ...release,
      graph_path: `${directory}/${release.graph_path}`,
      source_map_path: `${directory}/${release.source_map_path}`,
      media: release.media.map((item) => ({
        ...item,
        path: `${directory}/${item.path}`,
      })),
    };
  }),
).sort((left, right) => left.release_id.localeCompare(right.release_id));

const catalog = {
  schema_version: 4,
  canonical_builder: baseline.manifest.canonical_builder,
  quality_policy: baseline.manifest.quality_policy,
  releases,
};
writeFileSync(
  join(HERE, "catalog-manifest.json"),
  `${JSON.stringify(catalog, null, 2)}\n`,
  "utf8",
);
console.log(`assembled ${releases.length} release(s) from ${manifests.length} course manifest(s)`);
