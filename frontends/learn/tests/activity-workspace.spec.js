import { test, expect } from "@playwright/test";

import { renderActivityWorkspace } from "../src/activity-workspace.js";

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
