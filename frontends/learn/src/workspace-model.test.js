import test from "node:test";
import assert from "node:assert/strict";

import {
  activityStageState,
  activityArtifactForStage,
  annotationCountForStage,
  currentArtifactRevision,
  horizontalSwipeDirection,
  readingCitationOptions,
  readingCitationSelectionKeys,
  readingPageState,
  selectedPacketCitations,
  selectedReadingCitations,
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
    stages: [
      { id: "initial", title: "Initial", kind: "attempt", required: true },
      { id: "transfer", title: "Transfer", kind: "transfer", independent: true, closed_book: true, required: true },
    ],
  },
};

test("activity stage state is bounded and reports progress", () => {
  assert.deepEqual(activityStageState(attempt), {
    stages: attempt.definition.stages,
    index: 1,
    stage: attempt.definition.stages[1],
    complete: false,
    stagesComplete: false,
    terminal: false,
    readyToFinalize: false,
    percent: 50,
  });
});

test("submitted final stages remain recoverable until the server finalizes them", () => {
  const terminalAttempt = { ...attempt, current_stage_index: attempt.definition.stages.length };
  assert.deepEqual(activityStageState(terminalAttempt), {
    stages: attempt.definition.stages,
    index: 2,
    stage: null,
    complete: false,
    stagesComplete: true,
    terminal: true,
    readyToFinalize: true,
    percent: 100,
  });
  const pendingHTML = renderActivityWorkspace({ attempt: terminalAttempt });
  assert.match(pendingHTML, /data-action="finalize-activity"/);
  assert.match(pendingHTML, /Your final response is saved/);

  const completedHTML = renderActivityWorkspace({ attempt: { ...terminalAttempt, status: "completed" } });
  assert.doesNotMatch(completedHTML, /data-action="finalize-activity"/);
  assert.match(completedHTML, /Your work is preserved/);
});

test("closed-book independent work hides sources and builds stable citations", () => {
  const packet = { segments: [{ id: "s1", edition_id: "e1", stable_locator: "§1" }] };
  assert.equal(sourcesAreVisible(attempt, packet), false);
  assert.deepEqual(selectedPacketCitations(packet, ["s1"]), [{ edition_id: "e1", segment_id: "s1", locator: "§1" }]);
});

test("reading citations preserve exact highlighted-note anchors", () => {
  const packet = { segments: [{ id: "s1", edition_id: "e1", stable_locator: "§1", body: "alpha βeta gamma" }] };
  const annotations = [{
    id: "note-1", edition_id: "e1", segment_id: "s1", locator: "§1",
    start_offset: 6, end_offset: 10, body: "The middle term is the hinge.",
  }];
  const options = readingCitationOptions(packet, annotations);
  assert.equal(options[1].quote, "βeta");
  assert.deepEqual(selectedReadingCitations(packet, annotations, ["annotation:note-1"]), [{
    edition_id: "e1", segment_id: "s1", locator: "§1", annotation_id: "note-1",
    start_offset: 6, end_offset: 10, quote: "βeta", note: "The middle term is the hinge.",
  }]);
  assert.deepEqual(readingCitationSelectionKeys(packet, annotations, [options[1].citation]), ["annotation:note-1"]);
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

test("reading pages open on the current revealed segment and clamp stale indexes", () => {
  const packet = { segments: [{ id: "p1" }, { id: "p2" }, { id: "p3" }] };
  assert.deepEqual(readingPageState(packet, { segment_ids: ["p2"] }).page, { id: "p2" });
  assert.equal(readingPageState(packet, { segment_ids: ["p2"] }, 99).index, 2);
  assert.equal(readingPageState(packet, { segment_ids: ["p2"] }, 0).canPrevious, false);
  assert.equal(readingPageState(packet, { segment_ids: ["p2"] }, 0).canNext, true);
});

test("horizontal swipe intent ignores vertical scrolling and short drags", () => {
  assert.equal(horizontalSwipeDirection(300, 100, 180, 112), "left");
  assert.equal(horizontalSwipeDirection(20, 100, 120, 105), "right");
  assert.equal(horizontalSwipeDirection(20, 100, 60, 102), "");
  assert.equal(horizontalSwipeDirection(20, 100, 110, 240), "");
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

test("workspace rendering restores a stage-scoped draft and its evidence metadata", () => {
  const draftingAttempt = {
    id: "draft-attempt",
    status: "active",
    current_stage_index: 0,
    definition: {
      kind: "studio",
      title: "Draft studio",
      support: { max_assistance_level: 3 },
      stages: [{ id: "draft", title: "Draft", kind: "attempt", requires_artifact: true }],
    },
  };
  const html = renderActivityWorkspace({
    attempt: draftingAttempt,
    packet: { segments: [{ id: "source-1", stable_locator: "§1", title: "Claim", body: "Source" }] },
    workspaceResponseDraft: {
      attemptID: "draft-attempt",
      stageID: "draft",
      response: "Unsaved <argument>",
      citationSegments: ["source-1"],
      assistanceCost: 2,
    },
  });
  assert.match(html, /Unsaved &lt;argument&gt;/);
  assert.match(html, /name="citation_segment" value="source-1" checked/);
  assert.match(html, /option value="2" selected/);
  assert.match(html, /data-attempt-id="draft-attempt" data-stage-id="draft"/);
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
  assert.match(gated, /press and hold a word/);
  assert.match(gated, /data-reading-selection-action/);
  assert.match(gated, /data-reading-segment-body/);
  assert.doesNotMatch(gated, /annotation-kind/);
  assert.match(gated, /Add 1 more note before turning the page/);
  assert.doesNotMatch(gated, /FUTURE SPOILER/);
  const ready = renderActivityWorkspace({ attempt: readingAttempt, packet, guide, annotations: [{ id: "note", step_id: "during-1", segment_id: "s1", start_offset: 0, end_offset: 7, kind: "claim", body: "My note" }] });
  assert.doesNotMatch(ready, /Add 1 more anchored annotation/);
  assert.match(ready, /My note/);
});

test("activity library never resumes an attempt from a different published version", () => {
  const html = renderActivityLibrary({
    activities: [
      { id: "studio", version: "v1", kind: "studio", title: "First edition", stages: [] },
      { id: "studio", version: "v2", kind: "studio", title: "Second edition", stages: [] },
    ],
    attempts: [{ id: "attempt-v1", activity_id: "studio", activity_version: "v1", status: "active" }],
  });
  const first = html.indexOf("First edition");
  const second = html.indexOf("Second edition");
  assert.match(html.slice(first, second), /data-action="open-attempt"[^>]+data-attempt-id="attempt-v1"/);
  assert.match(html.slice(second), /data-action="start-activity"[^>]+data-attempt-id=""[^>]+data-activity-version="v2"/);
});
