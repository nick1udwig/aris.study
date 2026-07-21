import assert from "node:assert/strict";
import test from "node:test";

import {
  clearStoredDraft,
  draftStorageKey,
  readStoredDraft,
  writeStoredDraft,
} from "./draft-storage.js";

class MemoryStorage {
  constructor() {
    this.values = new Map();
  }

  getItem(key) {
    return this.values.get(key) ?? null;
  }

  setItem(key, value) {
    this.values.set(key, String(value));
  }

  removeItem(key) {
    this.values.delete(key);
  }
}

const workspace = {
  learnerID: "learner",
  surface: "workspace",
  attemptID: "attempt",
  stageID: "draft",
};

test("workspace drafts survive a new UI state and preserve citations", () => {
  const storage = new MemoryStorage();
  writeStoredDraft(storage, workspace, {
    response: "A long-lived argument",
    citationKeys: ["annotation:one"],
    assistanceCost: 0,
  });

  assert.deepEqual(readStoredDraft(storage, workspace), {
    response: "A long-lived argument",
    citationKeys: ["annotation:one"],
    assistanceCost: 0,
  });
});

test("drafts are isolated by learner, tutor context, attempt, and stage", () => {
  assert.notEqual(draftStorageKey(workspace), draftStorageKey({ ...workspace, learnerID: "other" }));
  assert.notEqual(draftStorageKey(workspace), draftStorageKey({ ...workspace, attemptID: "other" }));
  assert.notEqual(draftStorageKey(workspace), draftStorageKey({ ...workspace, stageID: "transfer" }));
  assert.notEqual(
    draftStorageKey({ learnerID: "learner", surface: "tutor", context: "general" }),
    draftStorageKey({ learnerID: "learner", surface: "tutor", context: "course:one" }),
  );
});

test("clearing and malformed draft storage fail safely", () => {
  const storage = new MemoryStorage();
  storage.setItem(draftStorageKey(workspace), "not json");
  assert.equal(readStoredDraft(storage, workspace), null);

  writeStoredDraft(storage, workspace, { response: "Saved" });
  clearStoredDraft(storage, workspace);
  assert.equal(readStoredDraft(storage, workspace), null);
});
