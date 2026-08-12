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
  state.auth.entryMode = "login";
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

test("public signup advertises the introductory price and payment boundary", () => {
  const state = createAppState();
  state.billing.mode = "test";
  state.auth.registerError = "Choose a <different> name";
  const views = createAppViews({
    state,
    getLearnerID: () => "",
    helpers: { escapeAttribute: escapeHTML, escapeHTML },
  });

  const html = views.renderLoginPage();
  assert.match(html, /Create your learning desk/);
  assert.match(html, /Introductory price/);
  assert.match(html, /\$<\/small>10/);
  assert.match(html, /Stripe test mode/);
  assert.match(html, /Choose a &lt;different&gt; name/);
});

test("billing gate offers Checkout and sandbox guidance without rendering content", () => {
  const state = createAppState();
  state.billing.mode = "test";
  state.billing.accessGranted = false;
  state.billing.canCheckout = true;
  const views = createAppViews({
    state,
    getLearnerID: () => "learner",
    helpers: { escapeAttribute: escapeHTML, escapeHTML },
  });

  const html = views.renderBillingPage();
  assert.match(html, /Unlock your learning desk/);
  assert.match(html, /Subscribe for \$10\/month/);
  assert.match(html, /4242 4242 4242 4242/);
  assert.doesNotMatch(html, /All Courses/);
});
