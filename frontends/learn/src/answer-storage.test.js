import assert from "node:assert/strict";
import test from "node:test";

import {
  answerStorageKey,
  clearStoredAnswers,
  readStoredAnswers,
  writeStoredAnswer,
} from "./answer-storage.js";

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

const firstScope = {
  learnerID: "learner",
  courseID: "course",
  sessionID: "session",
  queueID: "queue-one",
  nodeID: "node",
  itemType: "lesson",
};

test("stored answers survive a new in-memory UI state", () => {
  const storage = new MemoryStorage();
  writeStoredAnswer(storage, firstScope, "kp:written", "A durable explanation");
  writeStoredAnswer(storage, firstScope, "kp:choice", "B");

  assert.deepEqual(
    [...readStoredAnswers(storage, firstScope)],
    [
      ["kp:written", "A durable explanation"],
      ["kp:choice", "B"],
    ],
  );
});

test("answer scopes do not cross queues or learners", () => {
  const storage = new MemoryStorage();
  writeStoredAnswer(storage, firstScope, "kp:written", "First queue");

  assert.equal(readStoredAnswers(storage, { ...firstScope, queueID: "queue-two" }).size, 0);
  assert.equal(readStoredAnswers(storage, { ...firstScope, learnerID: "other" }).size, 0);
  assert.notEqual(
    answerStorageKey(firstScope),
    answerStorageKey({ ...firstScope, itemType: "review" }),
  );
});

test("clearing and malformed browser data fail safely", () => {
  const storage = new MemoryStorage();
  storage.setItem(answerStorageKey(firstScope), "not json");
  assert.equal(readStoredAnswers(storage, firstScope).size, 0);

  writeStoredAnswer(storage, firstScope, "kp:written", "Answer");
  clearStoredAnswers(storage, firstScope);
  assert.equal(readStoredAnswers(storage, firstScope).size, 0);
});
