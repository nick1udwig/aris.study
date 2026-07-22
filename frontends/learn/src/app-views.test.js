import assert from "node:assert/strict";
import test from "node:test";

import { createAppState } from "./app-state.js";
import { createAppViews } from "./app-views.js";

function escapeHTML(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

test("profile rendering reads current runtime identity", () => {
  const state = createAppState();
  state.product.profile = {
    capability_state: {},
    placement_hypotheses: {},
    queues: {},
    remediations: {},
    rewards: {},
  };
  let learnerID = "first<learner";
  const views = createAppViews({
    state,
    getLearnerID: () => learnerID,
    helpers: {
      escapeAttribute: escapeHTML,
      escapeHTML,
    },
  });

  assert.match(views.renderProfilePage(), /Profile · first&lt;learner/);

  learnerID = "second-learner";
  assert.match(views.renderProfilePage(), /Profile · second-learner/);
});

test("login rendering remains available before runtime helpers initialize", () => {
  const state = createAppState();
  state.auth.loginUsername = 'learner"name';
  state.auth.loginError = "Try <again>";
  const views = createAppViews({
    state,
    getLearnerID: () => "",
    helpers: {
      escapeAttribute: escapeHTML,
      escapeHTML,
    },
  });

  const html = views.renderLoginPage();
  assert.match(html, /value="learner&quot;name"/);
  assert.match(html, /Try &lt;again&gt;/);
});
