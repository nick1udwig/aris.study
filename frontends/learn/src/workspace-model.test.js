import test from "node:test";
import assert from "node:assert/strict";

import {
  activityStageState,
  currentArtifactRevision,
  selectedPacketCitations,
  sourcesAreVisible,
} from "./workspace-model.js";
import { renderActivityWorkspace } from "./activity-workspace.js";

const attempt = {
  id: "attempt-1",
  status: "active",
  current_stage_index: 1,
  definition: {
    kind: "studio",
    title: "Argument studio",
    support: { require_closed_book: true },
    stages: [
      { id: "initial", title: "Initial", kind: "attempt", required: true },
      { id: "transfer", title: "Transfer", kind: "transfer", independent: true, required: true },
    ],
  },
};

test("activity stage state is bounded and reports progress", () => {
  assert.deepEqual(activityStageState(attempt), {
    stages: attempt.definition.stages,
    index: 1,
    stage: attempt.definition.stages[1],
    complete: false,
    percent: 50,
  });
});

test("closed-book independent work hides sources and builds stable citations", () => {
  const packet = { segments: [{ id: "s1", edition_id: "e1", stable_locator: "§1" }] };
  assert.equal(sourcesAreVisible(attempt, packet), false);
  assert.deepEqual(selectedPacketCitations(packet, ["s1"]), [{ edition_id: "e1", segment_id: "s1", locator: "§1" }]);
});

test("artifact current revision follows immutable lineage pointer", () => {
  const artifact = { artifact: { current_revision_id: "r2" }, revisions: [{ id: "r1" }, { id: "r2", body: "new" }] };
  assert.equal(currentArtifactRevision(artifact)?.body, "new");
});

test("workspace markup has landmarks, labels, progress semantics, and no hidden source text", () => {
  const html = renderActivityWorkspace({
    attempt,
    packet: { title: "Packet", version: "v1", closed_book: true, segments: [{ id: "s1", body: "SECRET" }] },
  });
  assert.match(html, /<main[^>]+id="main-content"/);
  assert.match(html, /aria-label="Activity stages"/);
  assert.match(html, /aria-current="step"/);
  assert.match(html, /<label for="workspace-response">/);
  assert.doesNotMatch(html, /SECRET/);
});
