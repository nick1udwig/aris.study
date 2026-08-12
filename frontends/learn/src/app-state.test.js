import assert from "node:assert/strict";
import test from "node:test";

import { createAppState } from "./app-state.js";

test("app state is split into independently addressable domains", () => {
  const state = createAppState({ now: () => 1234 });

  assert.equal(state.auth.loading, true);
  assert.equal(state.auth.entryMode, "signup");
  assert.equal(state.billing.accessGranted, true);
  assert.equal(state.route.view, "dashboard");
  assert.equal(state.course.screenStartedAt, 1234);
  assert.equal(state.workspace.stageStartedAt, 1234);
  assert.equal(state.product.courses.length, 0);
  assert.equal(state.reading.visibleHighlightIDs.size, 0);
});

test("app instances do not share mutable state or request generations", () => {
  const first = createAppState();
  const second = createAppState();

  first.course.answers.set("problem", "answer");
  first.onboarding.draft.courseIDs.add("course");
  first.tutor.pending.add("general");
  first.reading.visibleHighlightIDs.add("highlight");

  assert.equal(second.course.answers.size, 0);
  assert.equal(second.onboarding.draft.courseIDs.size, 0);
  assert.equal(second.tutor.pending.size, 0);
  assert.equal(second.reading.visibleHighlightIDs.size, 0);

  const firstRequest = first.requests.course.begin();
  const secondRequest = second.requests.course.begin();
  first.requests.course.invalidate();
  assert.equal(first.requests.course.isCurrent(firstRequest), false);
  assert.equal(second.requests.course.isCurrent(secondRequest), true);
});
