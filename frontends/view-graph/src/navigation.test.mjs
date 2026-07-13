import assert from "node:assert/strict";
import test from "node:test";

import { courseAPIURL, viewerNavigation } from "./navigation.ts";

test("reads the requested course and safe return URL", () => {
  const returnURL = "http://127.0.0.1:5173/?learner=ada&course=linear-algebra";
  const navigation = viewerNavigation(`?course=linear-algebra&return=${encodeURIComponent(returnURL)}`);
  assert.equal(navigation.courseID, "linear-algebra");
  assert.equal(navigation.returnURL, returnURL);
});

test("rejects non-web return URLs and escapes course API paths", () => {
  assert.equal(viewerNavigation("?return=javascript%3Aalert(1)").returnURL, "");
  assert.equal(
    courseAPIURL("course/with spaces", "http://127.0.0.1:5174/view"),
    "http://127.0.0.1:5174/courses/course%2Fwith%20spaces",
  );
});
