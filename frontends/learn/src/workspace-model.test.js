import test from "node:test";
import assert from "node:assert/strict";

import {
  activityStageState,
  activityArtifactForStage,
  annotationCountForStage,
  currentArtifactRevision,
  selectedPacketCitations,
  sourcesAreVisible,
} from "./workspace-model.js";
import { renderActivityLibrary, renderActivityWorkspace } from "./activity-workspace.js";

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

test("reading retrieval starts from a blank independent artifact and counts only current annotations", () => {
  const reading = {
    id: "reading-attempt",
    current_stage_index: 1,
    definition: {
      kind: "reading",
      stages: [{ id: "after" }, { id: "delayed", independent: true }],
    },
  };
  const after = { artifact: { current_revision_id: "after-r" }, revisions: [{ id: "after-r", stage_id: "after", body: "Do not prefill me" }] };
  assert.equal(activityArtifactForStage(reading, [after]), null);
  assert.equal(annotationCountForStage([{ step_id: "during-1" }, { step_id: "during-2" }], "during-2"), 1);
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

test("reading workspace exposes recommendation rationale and gates progression on anchored notes", () => {
  const recommendationHTML = renderActivityLibrary({
    readingRecommendations: {
      policy_version: "reading-next-work-v1",
      explanation: "Goals plus prerequisite readiness.",
      recommended: {
        guide: { id: "g1", activity_id: "reading:g1", activity_version: "v1", title: "The Odyssey" },
        readiness: "ready now", why: "Advances your literature goal.", estimated_minutes: 45,
      },
    },
  });
  assert.match(recommendationHTML, /A useful work to read next/);
  assert.match(recommendationHTML, /Goals plus prerequisite readiness/);
  assert.match(recommendationHTML, /Begin guided reading/);

  const readingAttempt = {
    id: "read-1", status: "active", current_stage_index: 0,
    definition: {
      kind: "reading", title: "Guided reading", support: {},
      stages: [{ id: "during-1", kind: "attempt", title: "Opening", requires_annotations: 1 }],
    },
  };
  const packet = { title: "Edition", version: "v1", withheld_count: 2, segments: [{ id: "s1", stable_locator: "book-1", title: "Opening", body: "Visible only" }] };
  const guide = { steps: [{ id: "during-1", segment_ids: ["s1"], annotation_prompts: ["What changes your prediction?"] }] };
  const gated = renderActivityWorkspace({ attempt: readingAttempt, packet, guide });
  assert.match(gated, /What changes your prediction/);
  assert.match(gated, /data-reading-annotation-form/);
  assert.match(gated, /Add 1 more anchored annotation/);
  assert.doesNotMatch(gated, /FUTURE SPOILER/);
  const ready = renderActivityWorkspace({ attempt: readingAttempt, packet, guide, annotations: [{ step_id: "during-1", segment_id: "s1", kind: "claim", body: "My note" }] });
  assert.doesNotMatch(ready, /Add 1 more anchored annotation/);
  assert.match(ready, /My note/);
});
