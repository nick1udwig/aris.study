import assert from "node:assert/strict";
import test from "node:test";

import {
  graphViewerCourseURL,
  learnerCourseURL,
  requestedCourseID,
} from "./dev-navigation.js";

test("builds a graph-viewer deep link with an explicit return course", () => {
  const href = graphViewerCourseURL(
    "http://127.0.0.1:5174",
    "http://127.0.0.1:5173/?learner=ada",
    "ada",
    "linear-algebra",
  );
  const url = new URL(href);
  assert.equal(url.origin, "http://127.0.0.1:5174");
  assert.equal(url.searchParams.get("course"), "linear-algebra");

  const returnURL = new URL(url.searchParams.get("return"));
  assert.equal(returnURL.origin, "http://127.0.0.1:5173");
  assert.equal(returnURL.searchParams.get("learner"), "ada");
  assert.equal(returnURL.searchParams.get("course"), "linear-algebra");
});

test("course URLs preserve unrelated query state and clear stale fragments", () => {
  const href = learnerCourseURL("http://localhost:8080/?theme=dark#page", "reader", "calculus");
  const url = new URL(href);
  assert.equal(url.searchParams.get("theme"), "dark");
  assert.equal(url.searchParams.get("learner"), "reader");
  assert.equal(url.searchParams.get("course"), "calculus");
  assert.equal(url.hash, "");

  assert.equal(requestedCourseID(url.search), "calculus");
  assert.equal(requestedCourseID("?course=%20%20"), "");
});

test("uses the learner hostname when development is opened from another device", () => {
  const href = graphViewerCourseURL(
    "http://127.0.0.1:5174",
    "http://devbox.local:5173/?learner=reader",
    "reader",
    "calculus",
  );
  assert.equal(new URL(href).host, "devbox.local:5174");
});
