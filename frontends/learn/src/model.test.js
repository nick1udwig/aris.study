import assert from "node:assert/strict";
import test from "node:test";

import {
  buildWorkScreens,
  coverImageSize,
  courseProgress,
  examplesFor,
  mediaReferencesForScreen,
  previousScreenIndex,
  problemIsCompleted,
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

test("courseProgress reports mastered nodes without relying on color", () => {
  const course = { nodes: [{ id: "one" }, { id: "two" }, { id: "three" }] };
  const profile = { mastery: { one: { is_mastered: true }, two: { is_mastered: false } } };
  assert.deepEqual(courseProgress(course, profile), { mastered: 1, total: 3, percent: 33 });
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
