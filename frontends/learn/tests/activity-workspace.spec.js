import { test, expect } from "@playwright/test";

import { readingSelectionOffsets, renderActivityWorkspace } from "../src/activity-workspace.js";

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
        support: { require_closed_book: true },
        stages: [
          { id: "draft", kind: "attempt", title: "Initial draft", required: true },
          { id: "transfer", kind: "transfer", title: "Delayed transfer", independent: true, required: true },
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
  const html = renderActivityWorkspace({
    attempt,
    packet: {
      id: "packet", title: "Rights-cleared edition", version: "v1", withheld_count: 2,
      segments: [{ id: "s1", edition_id: "edition", stable_locator: "book-1", title: "Opening", body: "💡μνήμη begins here" }],
    },
    guide: { steps: [{ id: "during-1", segment_ids: ["s1"], annotation_prompts: ["Which phrase changes your prediction?"] }] },
  });
  await page.setContent(html);

  await expect(page.getByText("Which phrase changes your prediction?")).toBeVisible();
  await expect(page.getByText("2 later segment(s) are intentionally withheld.")).toBeVisible();
  await expect(page.getByRole("group", { name: "Anchor a note to highlighted text" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Save and continue" })).toBeDisabled();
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
});

test("Reading Room visibly seals immediate feedback during delayed retrieval", async ({ page }) => {
  await page.setContent(renderActivityWorkspace({
    attempt: {
      id: "reading", status: "active", current_stage_index: 1,
      definition: {
        kind: "reading", title: "Great Work", support: { require_closed_book: true },
        stages: [{ id: "after", kind: "reflect", title: "Interpret" }, { id: "delayed", kind: "transfer", title: "Reconstruct", independent: true }],
      },
    },
    packet: { closed_for_stage: true, closed_reason: "Sources are closed during this independent stage.", segments: [] },
    assessment: { status: "completed", feedback_withheld: true },
  }));
  await expect(page.getByText("Your immediate interpretation is assessed and sealed.")).toBeVisible();
  await expect(page.getByText("Sources closed for this stage")).toBeVisible();
  await expect(page.getByLabel("Your response")).toBeEditable();
});
