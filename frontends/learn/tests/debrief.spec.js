import { expect, test } from "@playwright/test";

test("the post-lesson debrief opens its recommended next step", async ({ page }) => {
  const completedItem = { type: "review", node_id: "completed-review" };
  const completedCourse = {
    id: "completed-course",
    title: "Completed course",
    nodes: [{ id: "completed-review", title: "Completed review" }],
    capabilities: [],
  };
  const nextItem = { type: "lesson", node_id: "next-lesson" };
  const nextCourse = {
    id: "next-course",
    title: "Recommended course",
    nodes: [{ id: "next-lesson", title: "Recommended lesson" }],
    capabilities: [],
  };
  const completedWork = {
    queue: { id: "completed-queue", course_id: completedCourse.id, session_id: "completed-session", items: [completedItem] },
    item: completedItem,
    node: {
      id: completedItem.node_id,
      title: "Completed review",
      knowledge_points: [{
        id: "review-kp",
        title: "Recall the distinction",
        exposition: "This text is skipped during retrieval practice.",
        problems: [{
          id: "review-problem",
          type: "multiple_choice",
          prompt: "Which statement recalls the distinction?",
          choices: [{ id: "A", text: "The recalled distinction" }, { id: "B", text: "A distractor" }],
        }],
      }],
    },
    position: { queue_id: "completed-queue", node_id: completedItem.node_id, screen_index: 0, completed_problems: [] },
  };
  const nextQueue = { id: "next-queue", course_id: nextCourse.id, session_id: "next-session", items: [nextItem] };
  const nextWork = {
    queue: nextQueue,
    item: nextItem,
    node: {
      id: nextItem.node_id,
      title: "Recommended lesson",
      knowledge_points: [{
        id: "next-kp",
        title: "The next idea",
        exposition: "Next-step exposition is now open.",
        problems: [],
      }],
    },
    position: { queue_id: nextQueue.id, node_id: nextItem.node_id, screen_index: 0, completed_problems: [] },
  };
  const nextCandidate = {
    surface: "course",
    id: "today|next-course|lesson|next-lesson|",
    course_id: nextCourse.id,
    course_title: nextCourse.title,
    node_id: nextItem.node_id,
    node_title: "Recommended lesson",
    item: nextItem,
    estimated_minutes: 12,
    why_now: "It extends the idea you just retrieved.",
  };
  let profile = {
    learner_id: "learner",
    capability_state: {},
    placement_hypotheses: {},
    activity_progress: {},
    queues: { [completedCourse.id]: completedWork.queue },
    remediations: {},
    rewards: {},
    metadata: {},
    onboarding: { completed: true, completed_at: "2026-07-20T12:00:00Z" },
  };
  let completedNextCalls = 0;
  let startRequest = null;

  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === "/auth/session") {
      await route.fulfill({ json: { username: "learner", learner_id: "learner", onboarding_required: false } });
      return;
    }
    if (pathname === "/catalog") {
      await route.fulfill({ json: [completedCourse, nextCourse] });
      return;
    }
    if (pathname === "/runtime-config") {
      await route.fulfill({ json: {} });
      return;
    }
    if (pathname === "/learners/learner") {
      await route.fulfill({ json: profile });
      return;
    }
    if (pathname === "/learners/learner/today") {
      await route.fulfill({ json: { requested_minutes: 20, items: [nextCandidate], alternatives: [] } });
      return;
    }
    if (pathname === "/learners/learner/weekly-outlook") {
      await route.fulfill({ json: {} });
      return;
    }
    if (pathname === "/learners/learner/learning-contract") {
      await route.fulfill({ json: { default_session_minutes: 20, goals: [] } });
      return;
    }
    if (pathname === "/activities") {
      await route.fulfill({ json: { activities: [] } });
      return;
    }
    if (pathname === "/learners/learner/activity-attempts") {
      await route.fulfill({ json: { attempts: [] } });
      return;
    }
    if (pathname === "/works") {
      await route.fulfill({ json: { works: [] } });
      return;
    }
    if (pathname === "/reading-guides") {
      await route.fulfill({ json: { reading_guides: [] } });
      return;
    }
    if (pathname === "/learners/learner/reading-recommendations") {
      await route.fulfill({ json: {} });
      return;
    }
    if (pathname === "/learners/learner/courses/completed-course/next") {
      completedNextCalls += 1;
      if (completedNextCalls === 1) {
        await route.fulfill({ json: completedWork });
      } else {
        await route.fulfill({
          status: 409,
          json: { code: "queue_unavailable", error: "no actionable remaining items" },
        });
      }
      return;
    }
    if (pathname === "/learners/learner/courses/completed-course/answer") {
      await route.fulfill({ json: { satisfactory: true, feedback: "Recalled independently.", evaluator: "test" } });
      return;
    }
    if (pathname === "/learners/learner/courses/completed-course/finish") {
      profile = { ...profile, queues: {} };
      await route.fulfill({ json: profile });
      return;
    }
    if (pathname === "/learners/learner/debrief") {
      await route.fulfill({
        json: {
          learner_id: "learner",
          session_id: "completed-session",
          active_minutes: 4,
          attempts: 1,
          satisfactory: 1,
          independent_evidence: 1,
          assisted_evidence: 0,
          capabilities: [],
          summary: "You completed one independent retrieval.",
          wins: ["The distinction was recalled without help."],
          next: nextCandidate,
        },
      });
      return;
    }
    if (pathname === "/learners/learner/today/start") {
      startRequest = request.postDataJSON();
      profile = { ...profile, queues: { [nextCourse.id]: nextQueue } };
      await route.fulfill({ json: { candidate: nextCandidate, queue: nextQueue, overrode: false } });
      return;
    }
    if (pathname === "/learners/learner/courses/next-course/next") {
      await route.fulfill({ json: nextWork });
      return;
    }
    await route.continue();
  });

  await page.goto("/?course=completed-course");
  await expect(page.getByText("Which statement recalls the distinction?")).toBeVisible();
  await page.locator(".choice", { hasText: "The recalled distinction" }).click();
  await page.getByRole("button", { name: /Next/ }).click();
  await expect(page.getByText("Satisfactory")).toBeVisible();
  await page.getByRole("button", { name: "Finish review" }).click();

  await expect(page.getByRole("heading", { name: "Your evidence, not just completion" })).toBeVisible();
  const nextRecommendation = page.getByRole("complementary").filter({ hasText: "Next recommendation" });
  await expect(nextRecommendation.getByRole("heading", { name: "Recommended lesson" })).toBeVisible();
  await nextRecommendation.getByRole("button", { name: "Start next step" }).click();

  await expect(page.getByText("Next-step exposition is now open.")).toBeVisible();
  expect(startRequest).toEqual({
    candidate_id: nextCandidate.id,
    plan_minutes: 0,
    override_reason: "Learner followed the post-lesson debrief recommendation.",
  });
});
