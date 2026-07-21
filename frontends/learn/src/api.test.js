import assert from "node:assert/strict";
import test from "node:test";

import { api } from "./api.js";

test("next work item is requested as an idempotent mutation", async () => {
  const originalFetch = globalThis.fetch;
  let captured;
  globalThis.fetch = async (path, options) => {
    captured = { path, options };
    return new Response("{}", { status: 200, headers: { "Content-Type": "application/json" } });
  };
  try {
    await api.next("learner", "course");
  } finally {
    globalThis.fetch = originalFetch;
  }
  assert.equal(captured.path, "/learners/learner/courses/course/next");
  assert.equal(captured.options.method, "POST");
  assert.ok(captured.options.headers.get("Idempotency-Key"));
  assert.equal(captured.options.credentials, "same-origin");
});
