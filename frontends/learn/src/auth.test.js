import assert from "node:assert/strict";
import { webcrypto } from "node:crypto";
import test from "node:test";

import { hashPasswordForLogin } from "./auth.js";

test("hashPasswordForLogin returns the lowercase SHA-256 digest of UTF-8 input", async () => {
  assert.equal(
    await hashPasswordForLogin("correct horse battery staple", webcrypto),
    "c4bbcb1fbec99d65bf59d85c8cb62ee2db963f0fe106f483d9afa73bd4e39a8a",
  );
});

test("hashPasswordForLogin preserves Unicode password input", async () => {
  assert.equal(
    await hashPasswordForLogin("café 🔐", webcrypto),
    "288b0200db21ee3277629fa955ac8b340ceb775fcc303f89d90a4d1245309093",
  );
});

test("hashPasswordForLogin falls back when Web Crypto is unavailable", async () => {
  assert.equal(
    await hashPasswordForLogin("correct horse battery staple", null),
    "c4bbcb1fbec99d65bf59d85c8cb62ee2db963f0fe106f483d9afa73bd4e39a8a",
  );
});
