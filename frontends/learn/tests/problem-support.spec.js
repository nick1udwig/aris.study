import { expect, test } from "@playwright/test";

test("a stuck learner can scaffold, review the idea, and switch to an equivalent question", async ({ page }) => {
  const queueItem = { type: "lesson", node_id: "supported-lesson" };
  const course = {
    id: "support",
    title: "Supported practice",
    nodes: [{ id: "supported-lesson", title: "Reasoning with support" }],
    capabilities: [],
  };
  const work = {
    queue: { id: "queue", course_id: "support", session_id: "session", items: [queueItem] },
    item: queueItem,
    node: {
      id: "supported-lesson",
      title: "Reasoning with support",
      knowledge_points: [{
        id: "reasoning",
        title: "Choose relevant evidence",
        exposition: "Relevant evidence directly bears on the claim being tested.",
        example: "For a claim about rainfall, compare measurements from the same place and period.",
        problems: [
          {
            id: "first-question",
            type: "multiple_choice",
            prompt: "Which observation is relevant to the first claim?",
            choices: [{ id: "A", text: "Observation A" }, { id: "B", text: "Observation B" }],
          },
          {
            id: "alternative-question",
            type: "multiple_choice",
            prompt: "Which observation is relevant to the second claim?",
            choices: [{ id: "A", text: "Observation C" }, { id: "B", text: "Observation D" }],
          },
        ],
      }],
    },
    position: { queue_id: "queue", node_id: "supported-lesson", screen_index: 0, completed_problems: [] },
  };
  const assistanceRequests = [];
  let deferredRequest = null;
  const responses = new Map([
	["/auth/session", { username: "learner", learner_id: "learner" }],
    ["/catalog", [course]],
    ["/runtime-config", {}],
    ["/learners/learner", {
      learner_id: "learner",
      capability_state: {},
      placement_hypotheses: {},
      activity_progress: {},
      queues: { support: work.queue },
      remediations: {},
      rewards: {},
      metadata: {},
      onboarding: { completed: true, completed_at: "2026-07-20T12:00:00Z" },
    }],
    ["/learners/learner/today", { items: [], alternatives: [] }],
    ["/learners/learner/weekly-outlook", {}],
    ["/learners/learner/learning-contract", {}],
    ["/activities", { activities: [] }],
    ["/learners/learner/activity-attempts", { attempts: [] }],
    ["/works", { works: [] }],
    ["/reading-guides", { reading_guides: [] }],
    ["/learners/learner/reading-recommendations", {}],
    ["/learners/learner/courses/support/next", work],
  ]);
  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === "/learners/learner/courses/support/assistance") {
      assistanceRequests.push(request.postDataJSON());
      await route.fulfill({ status: 201, json: { id: `assistance-${assistanceRequests.length}` } });
      return;
    }
    if (pathname === "/learners/learner/courses/support/answer") {
      deferredRequest = request.postDataJSON();
      await route.fulfill({
        json: {
          satisfactory: false,
          deferred: true,
          evaluator: "learner-deferred",
          feedback: "Marked as not yet understood. You can continue with another question.",
        },
      });
      return;
    }
    if (pathname === "/learners/learner/courses/support/progress") {
      await route.fulfill({ json: {} });
      return;
    }
    const response = responses.get(pathname);
    if (response === undefined) {
      await route.continue();
      return;
    }
    await route.fulfill({ json: response });
  });

  await page.goto("/?course=support");
  await expect(page.getByText("Relevant evidence directly bears on the claim being tested.")).toBeVisible();
  await page.getByRole("button", { name: "Next" }).click();
  await expect(page.getByText("For a claim about rainfall, compare measurements", { exact: false })).toBeVisible();
  await page.getByRole("button", { name: "Next" }).click();
  await expect(page.getByText("Which observation is relevant to the first claim?")).toBeVisible();

  await page.getByRole("button", { name: "I’m stuck" }).click();
  const support = page.getByRole("complementary", { name: "You’re not trapped on this question." });
  await expect(support).toBeVisible();
  await expect(support.getByText("Say what a complete answer must establish", { exact: false })).toBeVisible();
  await expect(support.getByRole("button", { name: "Try another question" })).toBeVisible();
  expect(assistanceRequests[0]).toMatchObject({
    kind: "self_explanation_prompt",
    level: 1,
    problem_id: "first-question",
    content_revealed: false,
  });

  await support.getByRole("button", { name: "Review the lesson idea" }).click();
  await expect(page.getByText("For a claim about rainfall, compare measurements", { exact: false })).toBeVisible();
  expect(assistanceRequests[1]).toMatchObject({
    kind: "reference_opened",
    level: 3,
    problem_id: "first-question",
    content_revealed: true,
  });

  await support.getByRole("button", { name: "Try another question" }).click();
  await expect(page.getByText("Which observation is relevant to the second claim?")).toBeVisible();
  await expect(page.getByText("Supported attempt · recall credit disabled", { exact: true })).toBeVisible();
  await expect(page.getByText("Support remains active for this activity.", { exact: false })).toBeVisible();
  await expect(page.getByText("Closed book · tutor paused", { exact: true })).toHaveCount(0);
  expect(deferredRequest).toMatchObject({
    queue_id: "queue",
    problem_id: "first-question",
    answer: "",
    deferred: true,
  });
});
