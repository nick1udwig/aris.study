import assert from "node:assert/strict";
import test from "node:test";

import { createRequestGeneration } from "./request-generation.js";

test("only the newest request generation may commit", () => {
  const requests = createRequestGeneration();
  const first = requests.begin();
  const second = requests.begin();
  assert.equal(requests.isCurrent(first), false);
  assert.equal(requests.isCurrent(second), true);
});

test("route invalidation fences every request already in flight", () => {
  const requests = createRequestGeneration();
  const pending = requests.begin();
  requests.invalidate();
  assert.equal(requests.isCurrent(pending), false);
});
