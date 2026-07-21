import { test, expect } from "@playwright/test";

import { readingSelectionOffsets, renderActivityLibrary, renderActivityWorkspace, toggleReadingHighlight } from "../src/activity-workspace.js";

test("Studio and Reading uses a floating back control and exposes the Iliad source", async ({ page }) => {
  await page.setContent(renderActivityLibrary({
    works: [{
      work: { title: "The Iliad", creator: "Homer · translated by William Cullen Bryant" },
      editions: [{ source_url: "https://github.com/standardebooks/homer_the-iliad_william-cullen-bryant" }],
    }],
    readingRecommendations: {
      recommended: {
        readiness: "ready now",
        why: "A built-in guided opening.",
        estimated_minutes: 36,
        guide: { title: "The Iliad: Wrath at the beginning", activity_id: "reading:iliad", activity_version: "v1" },
      },
    },
  }));

  const libraryBack = page.getByRole("button", { name: "Back to Today" });
  await expect(libraryBack).toBeVisible();
  await expect(libraryBack.locator("svg")).toHaveCount(1);
  await expect(page.locator(".workspace-back-header")).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Choose a workspace" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Begin guided reading" })).toBeEnabled();
  await expect(page.getByRole("link", { name: /Source edition/ })).toHaveAttribute("href", "https://github.com/standardebooks/homer_the-iliad_william-cullen-bryant");
});

test("activity workspace exposes a keyboard-usable closed-book boundary", async ({ page }) => {
  const html = renderActivityWorkspace({
    attempt: {
      id: "attempt-1",
      status: "active",
      current_stage_index: 1,
      definition: {
        id: "studio-1",
        kind: "studio",
        title: "Argument studio",
        stages: [
          { id: "draft", kind: "attempt", title: "Initial draft", required: true },
          { id: "transfer", kind: "transfer", title: "Delayed transfer", independent: true, closed_book: true, required: true },
        ],
      },
    },
    packet: {
      id: "packet-1",
      title: "Packet",
      version: "v1",
      closed_book: true,
      segments: [{ id: "segment-1", body: "WITHHELD DURING TRANSFER" }],
    },
  });
  await page.setContent(html);

  await expect(page.getByRole("main")).toHaveAttribute("id", "main-content");
  await expect(page.getByRole("complementary", { name: "Activity stages" })).toBeVisible();
  await expect(page.locator('[aria-current="step"]')).toContainText("Delayed transfer");
  await expect(page.getByLabel("Your response")).toBeEditable();
  await expect(page.getByText("Sources closed for this stage")).toBeVisible();
  await expect(page.getByText("WITHHELD DURING TRANSFER")).toHaveCount(0);

  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: /Workspaces/ })).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(page.getByLabel("Your response")).toBeFocused();
});

test("source packet controls have programmatic names", async ({ page }) => {
  const html = renderActivityWorkspace({
    attempt: {
      id: "attempt-2",
      status: "active",
      current_stage_index: 0,
      definition: {
        kind: "source_response",
        title: "Source lab",
        support: {},
        stages: [{ id: "response", kind: "attempt", title: "Response", requires_artifact: true, required: true }],
      },
    },
    packet: {
      id: "packet-2",
      title: "Short source",
      version: "v1",
      segments: [{ id: "s1", edition_id: "e1", stable_locator: "§1", title: "Opening", body: "Visible source" }],
    },
  });
  await page.setContent(html);

  await expect(page.getByRole("textbox", { name: "Create your artifact" })).toBeVisible();
  await expect(page.getByRole("group", { name: "Cite the source segments you used" })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: /§1 Opening/ })).toBeVisible();
  await expect(page.getByRole("button", { name: "Save and continue" })).toBeEnabled();
});

test("Studio seals blind feedback and renders delayed transfer as a real gate", async ({ page }) => {
  const artifact = {
    artifact: { id: "a1", current_revision_id: "r1" },
    revisions: [{ id: "r1", body: "My revision", content_hash: "abcdef123456" }],
  };
  const stages = [
    { id: "initial", kind: "attempt", title: "Initial" },
    { id: "coach", kind: "coach", title: "Coach" },
    { id: "revision", kind: "revise", title: "Revision" },
    { id: "critic", kind: "reflect", title: "Critic" },
    { id: "blind", kind: "assess", title: "Blind assessment", requires_assessment: true },
    { id: "transfer", kind: "transfer", title: "Delayed transfer", independent: true },
  ];
  await page.setContent(renderActivityWorkspace({
    attempt: { id: "studio", status: "active", current_stage_index: 4, definition: { kind: "studio", title: "Studio", stages, support: {} } },
    artifact,
    assessment: { status: "completed", feedback_withheld: true, result: { summary: "SECRET SCORE FEEDBACK" } },
  }));
  await expect(page.getByText("Blind assessment sealed")).toBeVisible();
  await expect(page.getByText("SECRET SCORE FEEDBACK")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Continue to delayed transfer" })).toBeEnabled();

  await page.setContent(renderActivityWorkspace({
    attempt: {
      id: "studio", status: "active", current_stage_index: 5,
      stage_available_at: "2099-01-01T00:00:00Z",
      definition: { kind: "studio", title: "Studio", stages, support: {} },
    },
    artifact,
  }));
  await expect(page.getByText("Spacing interval in progress")).toBeVisible();
  await expect(page.getByRole("textbox")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Check availability" })).toBeEnabled();
});

test("Reading Room reveals bounded segments and creates Unicode-safe selection anchors", async ({ page }) => {
  const attempt = {
    id: "reading", status: "active", current_stage_index: 0,
    definition: {
      kind: "reading", title: "The Odyssey", support: {},
      stages: [{ id: "during-1", kind: "attempt", title: "Opening passage", requires_annotations: 1 }],
    },
  };
  const workspace = {
    attempt,
    packet: {
      id: "packet", title: "Rights-cleared edition", version: "v1", withheld_count: 2,
      segments: [{ id: "s1", edition_id: "edition", stable_locator: "book-1", title: "Opening", body: "💡μνήμη begins here" }],
    },
    guide: { steps: [{ id: "during-1", segment_ids: ["s1"], annotation_prompts: ["Which phrase changes your prediction?"] }] },
  };
  await page.setContent(renderActivityWorkspace(workspace));

  await expect(page.locator(".activity-toolbar")).toHaveCount(0);
  const readingBack = page.getByRole("button", { name: "Back to Workspaces" });
  await expect(readingBack).toBeVisible();
  await expect(readingBack.locator("svg")).toHaveCount(1);
  await expect(page.getByRole("progressbar", { name: "Reading progress" })).toHaveAttribute("aria-valuenow", "0");
  await expect(page.getByText("Which phrase changes your prediction?")).toBeVisible();
  await expect(page.getByText("2 later pages remain sealed")).toBeVisible();
  await expect(page.getByText(/press and hold a word/)).toBeVisible();
  await expect(page.getByRole("button", { name: "Add note" })).toBeHidden();
  await expect(page.getByRole("button", { name: "Continue to the next reading page" })).toBeDisabled();
  await expect(page.getByText("FUTURE SPOILER")).toHaveCount(0);

  const functionSource = readingSelectionOffsets.toString();
  const offsets = await page.locator("[data-reading-segment-body]").evaluate((node, source) => {
    const text = node.firstChild;
    const range = document.createRange();
    range.setStart(text, 0);
    range.setEnd(text, 7);
    const selection = window.getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
    const selectionOffsets = (0, eval)(`(${source})`);
    return selectionOffsets(node, selection);
  }, functionSource);
  expect(offsets).toEqual({ startOffset: 0, endOffset: 6, quote: "💡μνήμη" });

  await page.setContent(renderActivityWorkspace({
    ...workspace,
    readingAnnotationComposer: { segmentID: "s1", startOffset: 0, endOffset: 6, quote: "💡μνήμη" },
  }));
  await expect(page.getByRole("dialog", { name: /💡μνήμη/ })).toBeVisible();
  await expect(page.getByRole("button", { name: /reading prompt/i })).toHaveCount(0);
  await expect(page.getByLabel("Your note")).toBeEditable();
  await expect(page.getByRole("combobox")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Save note" })).toBeEnabled();

  await page.setContent(renderActivityWorkspace({ ...workspace, readingPromptCollapsed: true }));
  await expect(page.getByRole("button", { name: "Open reading prompt" })).toHaveAttribute("aria-expanded", "false");
  await expect(page.getByText("Which phrase changes your prediction?")).toBeHidden();

  await page.setContent(renderActivityWorkspace({
    ...workspace,
    annotations: [{ id: "note-1", step_id: "during-1", edition_id: "edition", segment_id: "s1", locator: "book-1", start_offset: 0, end_offset: 6, body: "A change in framing" }],
    readingStageResponseOpen: true,
    readingStageResponseDraft: { stageID: "during-1", response: "The wording turns memory into an obligation.", citationKeys: ["annotation:note-1"] },
  }));
  const checkpoint = page.getByRole("dialog", { name: "Which phrase changes your prediction?" });
  await expect(checkpoint).toBeVisible();
  await expect(checkpoint.locator("h2 + label + textarea")).toBeVisible();
  await expect(page.getByLabel("Your explanation")).toHaveValue("The wording turns memory into an obligation.");
  await expect(page.getByRole("group", { name: "Citations from the reading" })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: /book-1 · Opening · Highlighted note/ })).toBeChecked();
  await expect(page.getByRole("button", { name: /reading prompt/i })).toHaveCount(0);
});

test("Reading Room visibly seals immediate feedback during delayed retrieval", async ({ page }) => {
  const workspace = {
    attempt: {
      id: "reading", status: "active", current_stage_index: 1,
      definition: {
        kind: "reading", title: "Great Work",
        stages: [{ id: "after", kind: "reflect", title: "Interpret", requires_artifact: true }, { id: "delayed", kind: "transfer", title: "Reconstruct", independent: true, closed_book: true, requires_artifact: true }],
      },
    },
    packet: { closed_for_stage: true, closed_reason: "Sources are closed during this independent stage.", segments: [] },
    assessment: { status: "completed", feedback_withheld: true },
  };
  await page.setContent(renderActivityWorkspace(workspace));
  await expect(page.getByText("Your immediate interpretation is assessed and sealed.")).toBeVisible();
  await expect(page.getByText("Text closed for this response")).toBeVisible();
  await expect(page.getByRole("button", { name: "Retrieval response" })).toBeVisible();
  await page.setContent(renderActivityWorkspace({ ...workspace, readingResponseOpen: true }));
  await expect(page.getByRole("dialog", { name: "Reconstruct" })).toBeVisible();
  await expect(page.getByLabel("Retrieval response")).toBeEditable();
});

test("Reading notes toggle their anchored highlight in the source text", async ({ page }) => {
  await page.setContent(renderActivityWorkspace({
    attempt: {
      id: "reading-notes", status: "active", current_stage_index: 0,
      definition: { kind: "reading", title: "A short work", stages: [{ id: "during", kind: "attempt", title: "Read", requires_annotations: 1 }] },
    },
    packet: { id: "packet", segments: [{ id: "s1", stable_locator: "§1", title: "Opening", body: "alpha beta gamma" }] },
    guide: { steps: [{ id: "during", segment_ids: ["s1"], annotation_prompts: ["What matters?"] }] },
    annotations: [{ id: "note-middle", step_id: "during", segment_id: "s1", start_offset: 6, end_offset: 10, body: "The middle term changes the claim." }],
  }));

  const sourceHighlight = page.locator('[data-reading-highlight-id="note-middle"]');
  await expect(sourceHighlight).toHaveText("beta");
  await expect(sourceHighlight).not.toHaveClass(/is-visible/);
  await expect(page.getByRole("button", { name: "Show highlighted text" })).toHaveAttribute("aria-pressed", "false");
  const functionSource = toggleReadingHighlight.toString();
  await page.evaluate((source) => (0, eval)(`(${source})`)(document, "note-middle"), functionSource);
  await expect(sourceHighlight).toHaveClass(/is-visible/);
  await expect(page.getByRole("button", { name: "Hide highlight" })).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator(".reading-annotations blockquote")).toHaveCount(0);
});

test("Reading checkpoints show formative feedback before continuing", async ({ page }) => {
  await page.setContent(renderActivityWorkspace({
    attempt: {
      id: "reading-feedback", status: "active", current_stage_index: 0,
      definition: { kind: "reading", title: "A short work", stages: [{ id: "during", kind: "attempt", title: "Read" }] },
    },
    packet: { id: "packet", segments: [{ id: "s1", stable_locator: "§1", title: "Opening", body: "A promise becomes public." }] },
    guide: { steps: [{ id: "during", segment_ids: ["s1"], annotation_prompts: ["What changes?"] }] },
    readingStageResponseOpen: true,
    readingStageResponseDraft: { stageID: "during", response: "The promise changes from private to public.", citationIDs: ["s1"] },
    readingStageFeedback: { stageID: "during", feedback: "You identify the central shift. Which exact phrase marks the change?" },
  }));

  await expect(page.getByText("Reading tutor feedback")).toBeVisible();
  await expect(page.getByText("You identify the central shift. Which exact phrase marks the change?")).toBeVisible();
  await expect(page.getByLabel("Your explanation")).toHaveAttribute("readonly", "");
  await expect(page.getByRole("button", { name: "Revise answer" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Save and continue" })).toBeVisible();
  await expect(page.locator(".reading-stage-response-layer")).not.toHaveClass(/is-entering/);
});

test("Reading final response keeps the prompt first and restores citation choices", async ({ page }) => {
  const workspace = {
    attempt: {
      id: "reading-final", status: "active", current_stage_index: 0,
      definition: {
        kind: "reading", title: "The Iliad", support: {},
        stages: [{ id: "after", kind: "reflect", title: "Build an interpretation", instructions: "Explain the pattern.", requires_artifact: true }],
      },
    },
    packet: {
      id: "packet", title: "The Iliad", version: "v1",
      segments: [{ id: "s1", edition_id: "edition", stable_locator: "book-1.p-1", title: "Invocation", body: "Sing the wrath and its cost." }],
    },
    annotations: [{ id: "wrath-note", step_id: "during", edition_id: "edition", segment_id: "s1", locator: "book-1.p-1", start_offset: 9, end_offset: 14, body: "Wrath drives the widening conflict." }],
    guide: { steps: [{ id: "after", prompt: "Connect wrath, authority, and consequences." }] },
    artifact: {
      artifact: { id: "artifact", current_revision_id: "revision" },
      revisions: [{ id: "revision", body: "Wrath enlarges private conflict.", citations: [{ edition_id: "edition", segment_id: "s1", locator: "book-1.p-1", annotation_id: "wrath-note", start_offset: 9, end_offset: 14, quote: "wrath", note: "Wrath drives the widening conflict." }] }],
    },
    readingResponseOpen: true,
  };
  await page.setContent(renderActivityWorkspace(workspace));
  const response = page.getByRole("dialog", { name: "Build an interpretation" });
  await expect(response.getByText("Connect wrath, authority, and consequences.")).toBeVisible();
  await expect(response.locator(".reading-response-prompt ~ label + textarea")).toBeVisible();
  await expect(page.getByLabel("Final response")).toHaveValue("Wrath enlarges private conflict.");
  await expect(page.getByRole("group", { name: "Citations from the reading" })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: /book-1.p-1 · Invocation · Highlighted note/ })).toBeChecked();
  await expect(page.getByRole("button", { name: "Get feedback" })).toBeVisible();
});

test("Reading final responses remain in place until formative feedback is reviewed", async ({ page }) => {
  const base = {
    attempt: {
      id: "reading-final-feedback", status: "active", current_stage_index: 0,
      definition: { kind: "reading", title: "The Iliad", stages: [{ id: "after", kind: "reflect", title: "Interpret", requires_artifact: true }] },
    },
    packet: { segments: [{ id: "s1", edition_id: "edition", stable_locator: "§1", body: "A public promise binds the speaker." }] },
    guide: { steps: [{ id: "after", prompt: "What does the promise change?" }] },
    readingResponseOpen: true,
    readingStageResponseDraft: { stageID: "after", response: "It creates a public obligation.", citationKeys: ["segment:s1"] },
  };
  await page.setContent(renderActivityWorkspace(base));
  await expect(page.getByLabel("Final response")).toBeEditable();
  await expect(page.getByRole("button", { name: "Get feedback" })).toBeVisible();

  await page.setContent(renderActivityWorkspace({
    ...base,
    readingStageFeedback: { stageID: "after", feedback: "The public dimension is specific. Which word makes the obligation binding?", history: [] },
  }));
  await expect(page.getByLabel("Final response")).toHaveAttribute("readonly", "");
  await expect(page.getByText(/Which word makes the obligation binding/)).toBeVisible();
  await expect(page.getByRole("button", { name: "Revise answer" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Save and continue" })).toBeVisible();
});

test("Delayed reading announces the spacing gate before revealing the future prompt", async ({ page }) => {
  await page.setContent(renderActivityWorkspace({
    attempt: {
      id: "delayed-reading", status: "active", current_stage_index: 0,
      stage_available_at: "2099-01-01T00:00:00Z",
      definition: { kind: "reading", title: "A guide", stages: [{ id: "delayed", kind: "transfer", title: "Reconstruct the claim", instructions: "Explain the claim from memory." }] },
    },
    guide: { steps: [{ id: "delayed", prompt: "Explain the claim from memory." }] },
  }));
  const gateBeforePrompt = await page.locator(".reading-state-page").evaluate((node) => {
    const gate = node.querySelector(".delayed-stage");
    const heading = node.querySelector("h1");
    return Boolean(gate && heading && (gate.compareDocumentPosition(heading) & Node.DOCUMENT_POSITION_FOLLOWING));
  });
  expect(gateBeforePrompt).toBe(true);
});
