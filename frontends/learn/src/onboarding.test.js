import assert from "node:assert/strict";
import test from "node:test";

import { ONBOARDING_STEP_COUNT, onboardingRequired, renderOnboarding, requestedCourseValues } from "./onboarding.js";

test("onboarding is required until a durable completion timestamp exists", () => {
  assert.equal(onboardingRequired(null), false);
  assert.equal(onboardingRequired({ onboarding: {} }), true);
  assert.equal(onboardingRequired({ onboarding: { completed_at: "0001-01-01T00:00:00Z" } }), true);
  assert.equal(onboardingRequired({ onboarding: { completed: true } }), false);
  assert.equal(onboardingRequired({ onboarding: { completed_at: "2026-07-20T12:00:00Z" } }), false);
});

test("the tour stays at three steps and ends with the learner interview", () => {
  assert.equal(ONBOARDING_STEP_COUNT, 3);
  const html = renderOnboarding({
    step: 2,
    courses: [{ id: "latin", title: "Latin", source: "D'Ooge" }],
    draft: { goal: "Read Latin", courseIDs: new Set(["latin"]), requestedCourses: "Greek" },
  });
  assert.match(html, /Step 3 of 3/);
  assert.match(html, /What would make learning here worthwhile/);
  assert.match(html, /value="latin" checked/);
  assert.match(html, /Finish and see Today/);
});

test("the reading curriculum is introduced on the first tour step", () => {
  const firstStep = renderOnboarding({ step: 0 });
  const secondStep = renderOnboarding({ step: 1 });

  assert.match(firstStep, /There’s a reading curriculum, too\./);
  assert.doesNotMatch(secondStep, /There’s a reading curriculum, too\./);
});

test("requested course ideas are trimmed and deduplicated", () => {
  assert.deepEqual(requestedCourseValues("Greek\n Rhetoric, greek\n"), ["Greek", "Rhetoric"]);
});
