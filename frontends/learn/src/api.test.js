import assert from "node:assert/strict";
import test from "node:test";

import { APIError, api } from "./api.js";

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

test("an ambiguous mutation retry reuses its idempotency key", async () => {
  const originalFetch = globalThis.fetch;
  const keys = [];
  let attempt = 0;
  globalThis.fetch = async (_path, options) => {
    keys.push(options.headers.get("Idempotency-Key"));
    attempt += 1;
    if (attempt === 1) {
      throw new TypeError("connection closed before a response arrived");
    }
    return new Response("{}", { status: 200, headers: { "Content-Type": "application/json" } });
  };
  try {
    await assert.rejects(api.next("retry-learner", "retry-course"), /connection closed/);
    await api.next("retry-learner", "retry-course");
  } finally {
    globalThis.fetch = originalFetch;
  }
  assert.equal(keys.length, 2);
  assert.ok(keys[0]);
  assert.equal(keys[1], keys[0]);
});

test("a mutation retry after a server failure reuses its idempotency key", async () => {
  const originalFetch = globalThis.fetch;
  const keys = [];
  globalThis.fetch = async (_path, options) => {
    keys.push(options.headers.get("Idempotency-Key"));
    const status = keys.length === 1 ? 500 : 200;
    return new Response(status === 500 ? '{"error":"response persistence failed"}' : "{}", {
      status,
      headers: { "Content-Type": "application/json" },
    });
  };
  try {
    await assert.rejects(api.next("server-retry-learner", "server-retry-course"), /response persistence failed/);
    await api.next("server-retry-learner", "server-retry-course");
  } finally {
    globalThis.fetch = originalFetch;
  }
  assert.equal(keys.length, 2);
  assert.equal(keys[1], keys[0]);
});

test("a failed hosted billing redirect can be retried with a fresh idempotency key", async () => {
  const originalFetch = globalThis.fetch;
  const keys = [];
  globalThis.fetch = async (_path, options) => {
    keys.push(options.headers.get("Idempotency-Key"));
    return new Response('{"error":"Stripe Checkout is temporarily unavailable"}', {
      status: 502,
      headers: { "Content-Type": "application/json" },
    });
  };
  try {
    await assert.rejects(api.createCheckout(), /temporarily unavailable/);
    await assert.rejects(api.createCheckout(), /temporarily unavailable/);
  } finally {
    globalThis.fetch = originalFetch;
  }
  assert.equal(keys.length, 2);
  assert.ok(keys[0]);
  assert.notEqual(keys[1], keys[0]);
});

test("structured backend error codes survive message copy changes", async () => {
  const originalFetch = globalThis.fetch;
  globalThis.fetch = async () => new Response(JSON.stringify({
    error: "There is currently nothing queued for this learner.",
    code: "queue_unavailable",
  }), {
    status: 409,
    headers: { "Content-Type": "application/json" },
  });
  try {
    await assert.rejects(api.next("learner", "course"), (error) => {
      assert.ok(error instanceof APIError);
      assert.equal(error.status, 409);
      assert.equal(error.code, "queue_unavailable");
      return true;
    });
  } finally {
    globalThis.fetch = originalFetch;
  }
});

test("a definitive queue conflict gets a new idempotency key after recovery", async () => {
  const originalFetch = globalThis.fetch;
  const keys = [];
  globalThis.fetch = async (_path, options) => {
    keys.push(options.headers.get("Idempotency-Key"));
    return new Response(JSON.stringify({
      error: "There is currently nothing queued for this learner.",
      code: "queue_unavailable",
    }), {
      status: 409,
      headers: { "Content-Type": "application/json" },
    });
  };
  try {
    await assert.rejects(api.next("recovered-learner", "recovered-course"), { code: "queue_unavailable" });
    await assert.rejects(api.next("recovered-learner", "recovered-course"), { code: "queue_unavailable" });
  } finally {
    globalThis.fetch = originalFetch;
  }
  assert.equal(keys.length, 2);
  assert.ok(keys[0]);
  assert.notEqual(keys[1], keys[0]);
});

test("an expired session raises a recoverable event without reloading the page", async () => {
  const originalFetch = globalThis.fetch;
  const originalWindow = globalThis.window;
  const browser = new EventTarget();
  let expired = 0;
  let reloads = 0;
  browser.location = { reload: () => { reloads += 1; } };
  browser.addEventListener("aris-study:session-expired", () => { expired += 1; });
  globalThis.window = browser;
  globalThis.fetch = async () => new Response('{"error":"session expired"}', {
    status: 401,
    headers: { "Content-Type": "application/json" },
  });
  try {
    await assert.rejects(api.learner("learner"), /session expired/);
  } finally {
    globalThis.fetch = originalFetch;
    if (originalWindow === undefined) delete globalThis.window;
    else globalThis.window = originalWindow;
  }
  assert.equal(expired, 1);
  assert.equal(reloads, 0);
});

test("a subscription gate raises a billing event without treating the session as expired", async () => {
  const originalFetch = globalThis.fetch;
  const originalWindow = globalThis.window;
  const browser = new EventTarget();
  let billingRequired = 0;
  let expired = 0;
  browser.addEventListener("aris-study:billing-required", () => { billingRequired += 1; });
  browser.addEventListener("aris-study:session-expired", () => { expired += 1; });
  globalThis.window = browser;
  globalThis.fetch = async () => new Response(JSON.stringify({
    error: "an active subscription is required",
    code: "subscription_required",
  }), { status: 402, headers: { "Content-Type": "application/json" } });
  try {
    await assert.rejects(api.courses(), (error) => error instanceof APIError && error.status === 402);
  } finally {
    globalThis.fetch = originalFetch;
    if (originalWindow === undefined) delete globalThis.window;
    else globalThis.window = originalWindow;
  }
  assert.equal(billingRequired, 1);
  assert.equal(expired, 0);
});
