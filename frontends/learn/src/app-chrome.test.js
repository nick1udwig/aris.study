import assert from "node:assert/strict";
import test from "node:test";

import { renderAppHeader } from "./app-chrome.js";

test("renders the standard menu, XP, and tutor controls", () => {
  const html = renderAppHeader({ xp: 37 });
  assert.match(html, /data-action="toggle-mobile-nav"/);
  assert.match(html, /aria-label="37 experience points\. Open progress\."/);
  assert.match(html, /data-action="open-general-tutor"/);
  assert.ok(html.indexOf('class="app-xp-control"') < html.indexOf('class="app-circle-control app-tutor-control"'));
});

test("supports a back control and course-only tools without changing the primary pair", () => {
  const html = renderAppHeader({
    navigation: { kind: "back", action: "activities", label: "Back to workspaces" },
    xp: 12,
    tutorAction: "open-tutor",
    courseActions: '<button data-action="open-report">Report</button>',
  });
  assert.match(html, /data-action="activities"/);
  assert.doesNotMatch(html, /aria-controls="mobile-dashboard-nav"/);
  assert.match(html, /class="app-course-actions"/);
  assert.match(html, /data-action="open-report"/);
  assert.match(html, /app-xp-control[\s\S]*app-tutor-control/);
});

test("escapes action and label values", () => {
  const html = renderAppHeader({
    navigation: { kind: "back", action: 'bad"action', label: "Back < now" },
    tutorLabel: 'Tutor "help"',
  });
  assert.match(html, /data-action="bad&quot;action"/);
  assert.match(html, /aria-label="Back &lt; now"/);
  assert.match(html, /title="Tutor &quot;help&quot;"/);
});

test("can pause tutor access while the learner is answering a question", () => {
  const html = renderAppHeader({ tutorDisabled: true, tutorLabel: "Tutor pauses during questions" });
  assert.match(html, /app-tutor-control[^>]*disabled/);
  assert.match(html, /aria-label="Tutor pauses during questions"/);
});
