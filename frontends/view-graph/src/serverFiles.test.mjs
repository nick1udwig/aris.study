import assert from "node:assert/strict";
import fs from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { allowedGraphFileRoot } from "./serverFiles.ts";
import viteConfig, { resolveGraphFile } from "../vite.config.ts";

test("allows only JSON files beneath graph asset roots", () => {
  assert.equal(allowedGraphFileRoot("course-graphs/math/algebra.json"), "course-graphs");
  assert.equal(
    allowedGraphFileRoot("historical-course-graphs/math/algebra.source-map.json"),
    "historical-course-graphs",
  );

  assert.equal(allowedGraphFileRoot(".aris.study/aris.study.db"), null);
  assert.equal(allowedGraphFileRoot("course-graphs/.secrets/credentials.json"), null);
  assert.equal(allowedGraphFileRoot("course-graphs/math/notes.md"), null);
  assert.equal(allowedGraphFileRoot("course-graphs/../.aris.study/users.json"), null);
  assert.equal(allowedGraphFileRoot("course-graphs\\..\\.aris.study\\users.json"), null);
  assert.equal(allowedGraphFileRoot("package.json"), null);
});

test("development script binds the graph viewer to loopback", async () => {
  const packageJSON = JSON.parse(await fs.readFile(new URL("../package.json", import.meta.url), "utf8"));
  assert.match(packageJSON.scripts.dev, /--host 127\.0\.0\.1(?:\s|$)/);
  assert.doesNotMatch(packageJSON.scripts.dev, /0\.0\.0\.0/);
  assert.equal(viteConfig.server.host, "127.0.0.1");
  assert.equal(viteConfig.preview.host, "127.0.0.1");
  assert.equal(viteConfig.server.fs.strict, true);
  assert.ok(viteConfig.server.fs.allow.every((allowedPath) => !allowedPath.endsWith("/aristutor")));
});

test("resolver rejects repository data and symlink escapes", async (context) => {
  const root = await fs.mkdtemp(path.join(os.tmpdir(), "aris-graph-files-"));
  context.after(() => fs.rm(root, { recursive: true, force: true }));
  await fs.mkdir(path.join(root, "course-graphs"));
  await fs.mkdir(path.join(root, "historical-course-graphs"));
  await fs.mkdir(path.join(root, ".aris.study"));
  await fs.writeFile(path.join(root, "course-graphs", "safe.json"), "{}\n");
  await fs.writeFile(path.join(root, ".aris.study", "users.json"), "{}\n");
  await fs.symlink(path.join(root, ".aris.study", "users.json"), path.join(root, "course-graphs", "leak.json"));
  const rootReal = await fs.realpath(root);

  assert.equal(
    await resolveGraphFile(root, rootReal, "course-graphs/safe.json"),
    path.join(rootReal, "course-graphs", "safe.json"),
  );
  await assert.rejects(
    resolveGraphFile(root, rootReal, ".aris.study/users.json"),
    /not an allowed graph asset/,
  );
  await assert.rejects(
    resolveGraphFile(root, rootReal, "course-graphs/leak.json"),
    /escapes graph asset root/,
  );
});
