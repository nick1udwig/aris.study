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
    media_assets: [
      { id: "lesson-diagram", kind: "image", alt: "Relevant evidence map" },
      { id: "example-diagram", kind: "image", alt: "Rainfall comparison" },
    ],
    node: {
      id: "supported-lesson",
      title: "Reasoning with support",
      knowledge_points: [{
        id: "reasoning",
        title: "Choose relevant evidence",
        exposition: "Relevant evidence directly bears on the claim being tested.",
        example: "For a claim about rainfall, compare measurements from the same place and period.",
        media: [{ asset_id: "lesson-diagram", caption: "Map evidence to the claim." }],
        example_media: [{ example_index: 0, media: [{ asset_id: "example-diagram" }] }],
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
  const scaffoldRequests = [];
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
    if (pathname === "/learners/learner/courses/support/scaffold") {
      scaffoldRequests.push(request.postDataJSON());
      await route.fulfill({
        json: {
          scaffold: "Start by restating the claim without the answer choices. Then ask of each observation: **would changing this fact change how strongly the claim is supported?**",
        },
      });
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
  await expect(support.getByText("Start by restating the claim without the answer choices", { exact: false })).toBeVisible();
  await expect(support.getByRole("button", { name: "Try another question" })).toBeVisible();
  expect(scaffoldRequests[0]).toMatchObject({
    queue_id: "queue",
    node_id: "supported-lesson",
    knowledge_point_id: "reasoning",
    problem_id: "first-question",
  });

  await support.getByRole("button", { name: "Review the lesson idea" }).click();
  await expect(page.getByText("For a claim about rainfall, compare measurements", { exact: false })).toBeVisible();
  const reference = page.locator(".reference-panel");
  await expect(reference.getByRole("button", { name: "Open full-screen image: Relevant evidence map" })).toBeVisible();
  await expect(reference.getByRole("button", { name: "Open full-screen image: Rainfall comparison" })).toBeVisible();
  expect(assistanceRequests[0]).toMatchObject({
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

test("course tutor follows the current page and accepted answers hide the open reference", async ({ page }) => {
  const queueItem = { type: "lesson", node_id: "context-lesson" };
  const course = {
    id: "context-course",
    title: "Context course",
    nodes: [{ id: "context-lesson", title: "Reasoning in context" }],
    capabilities: [],
  };
  const work = {
    queue: { id: "queue-context", course_id: course.id, session_id: "session-context", items: [queueItem] },
    item: queueItem,
    node: {
      id: "context-lesson",
      title: "Reasoning in context",
      knowledge_points: [{
        id: "context-kp",
        title: "Distinguish evidence",
        exposition: "Lesson-page context explains that relevant evidence bears directly on the claim.",
        example: "Example-page context compares rainfall from the same place and period.",
        problems: [{
          id: "context-problem",
          type: "multiple_choice",
          prompt: "Which observation is relevant?",
          choices: [{ id: "A", text: "Observation A" }, { id: "B", text: "Observation B" }],
        }],
      }],
    },
    position: { queue_id: "queue-context", node_id: "context-lesson", screen_index: 0, completed_problems: [] },
  };
  const tutorRequests = [];
  const responses = new Map([
    ["/auth/session", { username: "learner", learner_id: "learner", onboarding_required: false }],
    ["/catalog", [course]],
    ["/runtime-config", {}],
    ["/learners/learner", {
      learner_id: "learner", capability_state: {}, placement_hypotheses: {}, activity_progress: {}, queues: { [course.id]: work.queue }, remediations: {}, rewards: {}, metadata: {},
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
    ["/learners/learner/courses/context-course/next", work],
  ]);
  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === "/learners/learner/courses/context-course/ask") {
      tutorRequests.push(request.postDataJSON());
      await route.fulfill({ json: { answer: "I am using the current page context.", tutor: "test-tutor" } });
      return;
    }
    if (pathname === "/learners/learner/courses/context-course/progress") {
      await route.fulfill({ json: {} });
      return;
    }
    if (pathname === "/learners/learner/courses/context-course/assistance") {
      await route.fulfill({ status: 201, json: { id: "assistance" } });
      return;
    }
    if (pathname === "/learners/learner/courses/context-course/scaffold") {
      await route.fulfill({ json: { scaffold: "Separate what the claim asks from the observations before comparing them." } });
      return;
    }
    if (pathname === "/learners/learner/courses/context-course/answer") {
      await route.fulfill({ json: { satisfactory: true, feedback: "That evidence is relevant.", evaluator: "test" } });
      return;
    }
    const response = responses.get(pathname);
    if (response === undefined) {
      await route.continue();
      return;
    }
    await route.fulfill({ json: response });
  });

  await page.goto("/?course=context-course");
  await page.getByRole("button", { name: "Chat with Tutor about this page" }).click();
  let tutor = page.getByRole("dialog", { name: "Ask about this course page" });
  await expect(tutor.getByRole("button", { name: "Back to course" })).toBeVisible();
  await tutor.getByLabel("Ask about this lesson").fill("Clarify this lesson page.");
  await tutor.getByLabel("Ask about this lesson").press("Enter");
  await tutor.getByRole("button", { name: "Back to course" }).click();
  expect(tutorRequests[0]).toMatchObject({ screen_index: 0, knowledge_point_id: "context-kp", question: "Clarify this lesson page." });

  await page.getByRole("button", { name: "Next" }).click();
  await expect(page.getByText(/Example-page context compares rainfall/)).toBeVisible();
  await page.getByRole("button", { name: "Chat with Tutor about this page" }).click();
  tutor = page.getByRole("dialog", { name: "Ask about this course page" });
  await tutor.getByLabel("Ask about this lesson").fill("Clarify this example.");
  await tutor.getByRole("button", { name: "Send question" }).click();
  await tutor.getByRole("button", { name: "Back to course" }).click();
  expect(tutorRequests[1]).toMatchObject({ screen_index: 1, knowledge_point_id: "context-kp", question: "Clarify this example." });

  await page.getByRole("button", { name: "Next" }).click();
  await page.getByRole("button", { name: "I’m stuck" }).click();
  await page.getByRole("button", { name: "Review the lesson idea" }).click();
  await expect(page.locator(".reference-panel")).toBeVisible();
  await page.locator(".choice", { hasText: "Observation A" }).click();
  await page.getByRole("button", { name: /Next/ }).click();
  await expect(page.getByText("Satisfactory")).toBeVisible();
  await expect(page.locator(".reference-panel")).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Use reference/ })).toHaveCount(0);
});
