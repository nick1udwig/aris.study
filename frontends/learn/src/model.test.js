import assert from "node:assert/strict";
import test from "node:test";

import {
  buildWorkScreens,
  coverImageSize,
  containImageSize,
  courseProgress,
  examplesFor,
  imageZoomLayout,
  mediaReferencesForScreen,
  nextPendingRecoveryReview,
  nodeReadyToLayer,
  pinchImageZoom,
  previousScreenIndex,
  problemIsCompleted,
  queueItemIsFinished,
} from "./model.js";

test("buildWorkScreens gives lessons, examples, and problems distinct pages", () => {
  const screens = buildWorkScreens({
    knowledge_points: [
      {
        id: "kp-1",
        example: "A first example.",
        examples: ["A second example."],
        problems: [{ id: "p-1" }, { id: "p-2" }],
      },
    ],
  });

  assert.deepEqual(screens.map((screen) => screen.kind), [
    "lesson",
    "example",
    "example",
    "problem",
    "problem",
  ]);
  assert.deepEqual(screens.filter((screen) => screen.kind === "problem").map((screen) => screen.problemNumber), [1, 2]);
});

test("buildWorkScreens makes reviews retrieval-only", () => {
  const screens = buildWorkScreens({ knowledge_points: [{ id: "kp", exposition: "Read me", example: "Example", problems: [{ id: "p" }] }] }, { retrievalOnly: true });
  assert.deepEqual(screens.map((screen) => screen.kind), ["problem"]);
});

test("examplesFor removes blank and duplicate examples", () => {
  assert.deepEqual(
    examplesFor({ example: "  One  ", examples: ["One", "", "Two"] }),
    ["One", "Two"],
  );
});

test("media references follow lesson, example, and problem page scope", () => {
  const work = { node: { media: [{ asset_id: "node-image" }] } };
  const knowledgePoint = {
    media: [{ asset_id: "lesson-image" }],
    example_media: [
      { example_index: 0, media: [{ asset_id: "first-example" }] },
      { example_index: 1, media: [{ asset_id: "second-example" }] },
    ],
  };
  assert.deepEqual(
    mediaReferencesForScreen(work, { kind: "lesson", knowledgePointIndex: 0, knowledgePoint }),
    [{ asset_id: "node-image" }, { asset_id: "lesson-image" }],
  );
  assert.deepEqual(
    mediaReferencesForScreen(work, { kind: "example", exampleIndex: 1, knowledgePoint }),
    [{ asset_id: "second-example" }],
  );
  assert.deepEqual(
    mediaReferencesForScreen(work, { kind: "problem", problem: { media: [{ asset_id: "problem-image" }] } }),
    [{ asset_id: "problem-image" }],
  );
});

test("courseProgress derives node readiness from every authored capability target", () => {
  const course = {
    id: "course",
    nodes: [{ id: "one" }, { id: "two" }, { id: "orientation" }],
    capabilities: [
      { ref: { course_id: "course", release_id: "v1", capability_id: "one-a" }, rollup_node: { course_id: "course", node_id: "one" } },
      { ref: { course_id: "course", release_id: "v1", capability_id: "one-b" }, rollup_node: { course_id: "course", node_id: "one" } },
      { ref: { course_id: "course", release_id: "v1", capability_id: "two-a" }, rollup_node: { course_id: "course", node_id: "two" } },
    ],
  };
  const profile = {
    capability_state: {
      "course::v1::one-a": { ready_to_layer: true },
      "course::v1::one-b": { ready_to_layer: true },
      "course::v1::two-a": { ready_to_layer: false },
    },
    placement_hypotheses: {
      "course::v1::two-a": {
        capability: { course_id: "course", release_id: "v1", capability_id: "two-a" },
        confirm_by: "2099-01-01T00:00:00Z",
      },
    },
    activity_progress: {
      "lesson:course:orientation::v1": { course_id: "course", node_id: "orientation", completions: 1 },
    },
  };
  assert.equal(nodeReadyToLayer(course, profile, "one"), true);
  assert.equal(nodeReadyToLayer(course, profile, "two"), true);
  assert.deepEqual(courseProgress(course, profile), { ready: 3, total: 3, percent: 100 });
});

test("nextPendingRecoveryReview finds only future recovery checks for the course", () => {
  const now = Date.parse("2026-07-19T12:00:00Z");
  const profile = {
    capability_state: {
      "course::v1::later": {
        capability: { course_id: "course", release_id: "v1", capability_id: "later" },
        recovery_required: true,
        next_review_at: "2026-07-19T13:00:00Z",
      },
      "course::v1::sooner": {
        capability: { course_id: "course", release_id: "v1", capability_id: "sooner" },
        recovery_required: true,
        next_review_at: "2026-07-19T12:30:00Z",
      },
      "course::v1::ready": {
        capability: { course_id: "course", release_id: "v1", capability_id: "ready" },
        recovery_required: false,
        next_review_at: "2026-07-19T12:15:00Z",
      },
      "course::v1::clean": {
        capability: { course_id: "course", release_id: "v1", capability_id: "clean" },
        recovery_required: false,
        needs_clean_confirmation: true,
        next_review_at: "2026-07-19T12:20:00Z",
      },
      "other::v1::recovery": {
        capability: { course_id: "other", release_id: "v1", capability_id: "recovery" },
        recovery_required: true,
        next_review_at: "2026-07-19T12:10:00Z",
      },
    },
  };
  assert.equal(nextPendingRecoveryReview({ id: "course" }, profile, now)?.capability?.capability_id, "clean");
  assert.equal(nextPendingRecoveryReview({ id: "course" }, profile, Date.parse("2026-07-19T14:00:00Z")), null);
});

test("queueItemIsFinished uses the active queue attempt scope", () => {
  const profile = {
    metadata: {
      "finished_queue_item:course:queue-1:node": true,
    },
  };
  assert.equal(queueItemIsFinished(profile, "course", "queue-1", "node"), true);
  assert.equal(queueItemIsFinished(profile, "course", "queue-2", "node"), false);
  assert.equal(queueItemIsFinished(profile, "course", "queue-1", "other"), false);
});

test("problemIsCompleted is scoped by knowledge point and problem", () => {
  const position = {
    completed_problems: [{ knowledge_point_id: "kp-1", problem_id: "p-1" }],
  };
  assert.equal(problemIsCompleted(position, "kp-1", "p-1"), true);
  assert.equal(problemIsCompleted(position, "kp-2", "p-1"), false);
});

test("previousScreenIndex stops at the beginning", () => {
  assert.equal(previousScreenIndex(3, 5), 2);
  assert.equal(previousScreenIndex(0, 5), -1);
  assert.equal(previousScreenIndex(0, 0), -1);
});

test("coverImageSize fills the viewer and preserves image aspect ratio", () => {
  assert.deepEqual(coverImageSize(1200, 700, 390, 844), {
    width: 1446.857142857143,
    height: 844,
  });
  assert.deepEqual(coverImageSize(1200, 700, 1440, 800), {
    width: 1440,
    height: 840,
  });
  assert.deepEqual(coverImageSize(0, 700, 390, 844), { width: 0, height: 0 });
});

test("containImageSize keeps the entire image usable in a mobile viewport", () => {
  assert.deepEqual(containImageSize(1200, 700, 366, 760), {
    width: 366,
    height: 213.5,
  });
  assert.deepEqual(containImageSize(700, 1200, 366, 760), {
    width: 366,
    height: 627.4285714285714,
  });
  assert.deepEqual(containImageSize(0, 700, 366, 760), { width: 0, height: 0 });
});

test("pinchImageZoom scales continuously from fit and respects viewer limits", () => {
  assert.equal(pinchImageZoom(1, 100, 175), 1.75);
  assert.equal(pinchImageZoom(2, 100, 250), 4);
  assert.equal(pinchImageZoom(3, 100, 20), 1);
  assert.equal(pinchImageZoom(1.8, 0, 200), 1.8);
});

test("imageZoomLayout keeps the pinched image point beneath the gesture midpoint", () => {
  const fitted = imageZoomLayout(366, 213.5, 1, 390, 844);
  assert.deepEqual(fitted, {
    width: 366,
    height: 213.5,
    marginLeft: 12,
    marginTop: 315.25,
    scrollLeft: 0,
    scrollTop: 0,
  });

  const zoomed = imageZoomLayout(366, 213.5, 4, 390, 844, {
    imageX: 0.25,
    imageY: 0.5,
    viewportX: 100,
    viewportY: 422,
  });
  assert.deepEqual(zoomed, {
    width: 1464,
    height: 854,
    marginLeft: 0,
    marginTop: 0,
    scrollLeft: 266,
    scrollTop: 5,
  });
  assert.equal(0.25 * zoomed.width - zoomed.scrollLeft, 100);
  assert.equal(0.5 * zoomed.height - zoomed.scrollTop, 422);
});
