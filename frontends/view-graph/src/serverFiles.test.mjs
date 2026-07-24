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
  const workspace = await fs.mkdtemp(path.join(os.tmpdir(), "aris-graph-files-"));
  context.after(() => fs.rm(workspace, { recursive: true, force: true }));
  const applicationRoot = path.join(workspace, "aristutor");
  const contentRoot = path.join(workspace, "courses");
  const courseRoot = path.join(contentRoot, "course-graphs");
  const historicalRoot = path.join(contentRoot, "historical-course-graphs");
  const privateFile = path.join(applicationRoot, ".aris.study", "users.json");
  await fs.mkdir(courseRoot, { recursive: true });
  await fs.mkdir(historicalRoot, { recursive: true });
  await fs.mkdir(path.dirname(privateFile), { recursive: true });
  await fs.writeFile(path.join(courseRoot, "safe.json"), "{}\n");
  await fs.writeFile(path.join(historicalRoot, "old.json"), "{}\n");
  await fs.writeFile(privateFile, "{}\n");
  await fs.symlink(privateFile, path.join(courseRoot, "leak.json"));
  const roots = {
    "course-graphs": courseRoot,
    "historical-course-graphs": historicalRoot,
  };

  assert.equal(
    await resolveGraphFile(roots, "course-graphs/safe.json"),
    path.join(await fs.realpath(courseRoot), "safe.json"),
  );
  assert.equal(
    await resolveGraphFile(roots, "historical-course-graphs/old.json"),
    path.join(await fs.realpath(historicalRoot), "old.json"),
  );
  await assert.rejects(
    resolveGraphFile(roots, ".aris.study/users.json"),
    /not an allowed graph asset/,
  );
  await assert.rejects(
    resolveGraphFile(roots, "course-graphs/leak.json"),
    /escapes file root/,
  );
});
