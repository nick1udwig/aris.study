import { expect, test } from "@playwright/test";

test("reading tutor stays page-scoped, returns to reading, and gives checkpoint feedback", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const definition = {
    id: "reading:iliad",
    version: "v1",
    kind: "reading",
    title: "The Iliad: the opening",
    stages: [
      { id: "during-1", kind: "attempt", title: "Opening passage", requires_annotations: 1, required: true },
      { id: "after", kind: "reflect", title: "Interpret", independent: true, requires_artifact: true, required: true },
    ],
  };
  const attempt = {
    id: "attempt-reading",
    learner_id: "reader",
    activity_id: definition.id,
    activity_version: definition.version,
    definition,
    source_packet_id: "packet-1",
    status: "active",
    current_stage_index: 0,
  };
  const segment = {
    id: "segment-1",
    edition_id: "edition-1",
    stable_locator: "book-1.12",
    title: "The appeal",
    body: "The suppliant waits beside the ships.",
  };
  const guide = {
    activity_id: definition.id,
    activity_version: definition.version,
    steps: [
      { id: "during-1", segment_ids: [segment.id], prompt: "Notice how status shapes the appeal.", annotation_prompts: ["What does the posture imply?"] },
      { id: "after", prompt: "Explain how status shapes the appeal." },
    ],
  };
  const tutorRequests = [];
  let stageRequest = null;
  const responses = new Map([
    ["/auth/session", { username: "reader", learner_id: "reader", onboarding_required: false }],
    ["/catalog", []],
    ["/runtime-config", {}],
    ["/learners/reader", {
      learner_id: "reader", capability_state: {}, placement_hypotheses: {}, activity_progress: {}, queues: {}, remediations: {}, rewards: {}, metadata: {},
      onboarding: { completed: true, completed_at: "2026-07-20T12:00:00Z" },
    }],
    ["/learners/reader/today", { items: [], alternatives: [] }],
    ["/learners/reader/weekly-outlook", {}],
    ["/learners/reader/learning-contract", {}],
    ["/activities", { activities: [definition] }],
    ["/learners/reader/activity-attempts", { attempts: [attempt] }],
    ["/works", { works: [] }],
    ["/reading-guides", { reading_guides: [guide] }],
    ["/learners/reader/reading-recommendations", {}],
    ["/learners/reader/activity-attempts/attempt-reading", { attempt, submissions: [] }],
    ["/learners/reader/artifacts", { artifacts: [] }],
    ["/learners/reader/assessments", { assessments: [] }],
    ["/learners/reader/activity-attempts/attempt-reading/source-packet", {
      available: true,
      packet: { id: "packet-1", edition_id: "edition-1", title: "The Iliad", version: "v1", segments: [segment], withheld_count: 2 },
    }],
    ["/learners/reader/activity-attempts/attempt-reading/annotations", {
      annotations: [{ id: "note-1", step_id: "during-1", segment_id: segment.id, start_offset: 4, end_offset: 13, body: "A ritual status, not just a mood." }],
    }],
  ]);

  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === "/learners/reader/activity-attempts/attempt-reading/ask") {
      const body = request.postDataJSON();
      tutorRequests.push(body);
      await route.fulfill({
        json: {
          answer: body.request_kind === "feedback"
            ? "You connect posture to status. Point to the exact word that makes the appeal ritual rather than merely emotional."
            : "A suppliant is someone who humbly asks another person for protection or help; here the posture makes that dependent status visible.",
          tutor: "test-tutor",
        },
      });
      return;
    }
    if (pathname === "/learners/reader/activity-attempts/attempt-reading/stages") {
      stageRequest = request.postDataJSON();
      await route.fulfill({ json: { ...attempt, current_stage_index: 1 } });
      return;
    }
    const response = responses.get(pathname);
    if (response === undefined) {
      await route.continue();
      return;
    }
    await route.fulfill({ json: response });
  });

  await page.goto("/");
  await page.getByRole("button", { name: "Open navigation" }).click();
  await page.locator(".mobile-primary-nav").getByRole("button", { name: /Studio & Reading/ }).click();
  await page.getByRole("button", { name: "Open workspace" }).click();
  await expect(page.getByText("The suppliant waits beside the ships.")).toBeVisible();
  const headerActions = await page.locator(".app-header-actions").boundingBox();
  const readingPrompt = await page.locator(".reading-prompt-bubble").boundingBox();
  expect(headerActions).not.toBeNull();
  expect(readingPrompt).not.toBeNull();
  expect(readingPrompt.y).toBeGreaterThanOrEqual(headerActions.y + headerActions.height);
  const promptHandle = await page.getByRole("button", { name: "Drag reading prompt" }).boundingBox();
  expect(promptHandle).not.toBeNull();
  await page.mouse.move(promptHandle.x + promptHandle.width / 2, promptHandle.y + promptHandle.height / 2);
  await page.mouse.down();
  await page.mouse.move(12, 4);
  await page.mouse.up();
  const draggedPrompt = await page.locator(".reading-prompt-bubble").boundingBox();
  expect(draggedPrompt.y).toBeGreaterThan(headerActions.y + headerActions.height);

  await page.getByRole("button", { name: "Chat with Tutor about this page" }).click();
  const tutor = page.getByRole("dialog", { name: "Ask about this reading page" });
  await expect(tutor.getByRole("button", { name: "Back to reading" })).toBeVisible();
  await tutor.getByLabel("Ask about this reading page").fill("What does suppliant mean?");
  await tutor.getByRole("button", { name: "Send question" }).click();
  await expect(tutor.getByText(/humbly asks another person for protection/)).toBeVisible();
  expect(tutorRequests[0]).toMatchObject({
    stage_id: "during-1",
    segment_id: "segment-1",
    page_index: 0,
    request_kind: "question",
    question: "What does suppliant mean?",
  });

  await tutor.getByRole("button", { name: "Back to reading" }).click();
  await expect(tutor).toHaveCount(0);
  await expect(page.getByText("The suppliant waits beside the ships.")).toBeVisible();

  await page.getByRole("button", { name: "Continue to the next reading page" }).click();
  await page.getByLabel("Your explanation").fill("The posture shows that the speaker depends on the listener's protection.");
  await page.getByRole("button", { name: "Get feedback" }).click();
  await expect(page.getByText(/connect posture to status/)).toBeVisible();
  expect(tutorRequests[1]).toMatchObject({
    stage_id: "during-1",
    segment_id: "segment-1",
    request_kind: "feedback",
    response: "The posture shows that the speaker depends on the listener's protection.",
  });

  await page.getByRole("button", { name: "Save and continue" }).click();
  await expect.poll(() => stageRequest).not.toBeNull();
  expect(stageRequest).toMatchObject({
    stage_id: "during-1",
    response: "The posture shows that the speaker depends on the listener's protection.",
  });
});
