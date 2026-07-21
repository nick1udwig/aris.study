import { expect, test } from "@playwright/test";

test("a first login completes the three-step course and goals interview", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 600 });
  const courses = [
    { id: "latin", title: "Latin for Beginners", source: "D'Ooge", description: "Read and reason about early Latin." },
    { id: "compiler", title: "The Super Tiny Compiler", source: "JavaScript", description: "Trace a small compiler from input to output." },
  ];
  let onboardingRequest = null;
  let todayRequestCount = 0;
  let releaseOnboardingResponse;
  const onboardingResponseGate = new Promise((resolve) => { releaseOnboardingResponse = resolve; });
  const profile = {
    learner_id: "learner",
    capability_state: {},
    placement_hypotheses: {},
    activity_progress: {},
    queues: {},
    remediations: {},
    rewards: {},
    metadata: {},
    onboarding: {},
  };
  const contract = { version: 1, weekly_minutes: 120, default_session_minutes: 20, goals: [] };
  const responses = new Map([
    ["/auth/session", { username: "learner", learner_id: "learner", onboarding_required: true }],
    ["/catalog", courses],
    ["/runtime-config", {}],
    ["/learners/learner", profile],
    ["/learners/learner/weekly-outlook", { remaining_minutes: 120 }],
    ["/learners/learner/learning-contract", contract],
    ["/activities", { activities: [] }],
    ["/learners/learner/activity-attempts", { attempts: [] }],
    ["/works", { works: [] }],
    ["/reading-guides", { reading_guides: [] }],
    ["/learners/learner/reading-recommendations", {}],
  ]);

  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === "/learners/learner/today") {
      todayRequestCount += 1;
      const selectedCourse = onboardingRequest ? courses.find((course) => course.id === "compiler") : courses.find((course) => course.id === "latin");
      await route.fulfill({ json: {
        policy_version: "durable-gain-budget-v2",
        requested_minutes: 20,
        available_minutes: 20,
        planned_minutes: 10,
        rolling_week_limit_minutes: 120,
        rolling_week_used_minutes: 0,
        explanation: "A refreshed plan for your enrolled courses.",
        items: [{
          id: `today|${selectedCourse.id}|lesson|root`,
          surface: "course",
          course_id: selectedCourse.id,
          course_title: selectedCourse.title,
          node_id: "root",
          node_title: `${selectedCourse.title} foundation`,
          item: { type: "lesson" },
          estimated_minutes: 10,
          prerequisite_status: "All prerequisite gates are satisfied.",
          why_now: "This is ready in an enrolled course.",
        }],
        alternatives: [],
      } });
      return;
    }
    if (pathname === "/learners/learner/onboarding") {
      onboardingRequest = request.postDataJSON();
      await onboardingResponseGate;
      const completed = {
        version: 1,
        completed: true,
        goal: onboardingRequest.goal,
        course_ids: onboardingRequest.course_ids,
        requested_courses: onboardingRequest.requested_courses,
        completed_at: "2026-07-20T16:30:00Z",
      };
      profile.onboarding = completed;
      contract.version = 2;
      contract.goals = [{ id: "goal-onboarding", title: onboardingRequest.goal, course_ids: onboardingRequest.course_ids, priority: 4 }];
      await route.fulfill({ json: { onboarding: completed, learning_contract: contract, interests: [onboardingRequest.goal] } });
      return;
    }
    const response = responses.get(pathname);
    if (response !== undefined) {
      await route.fulfill({ json: response });
      return;
    }
    await route.continue();
  });

  await page.goto("/");

  const dialog = page.getByRole("dialog", { name: "Courses teach one idea at a time." });
  await expect(dialog).toBeVisible();
  await expect(dialog.getByText("Step 1 of 3")).toBeVisible();
  await expect(page.locator("[data-onboarding-spotlight]")).toHaveClass(/is-positioned/);

  const tutorialCard = page.locator("[data-onboarding-dialog]");
  await expect.poll(() => tutorialCard.evaluate((element) => element.scrollHeight > element.clientHeight)).toBe(true);
  await tutorialCard.evaluate((element) => element.scrollTo({ top: element.scrollHeight, behavior: "instant" }));
  const clippingBounds = await tutorialCard.evaluate((element) => {
    const card = element.getBoundingClientRect();
    const heading = element.querySelector(".onboarding-heading")?.getBoundingClientRect();
    return heading ? {
      cardTop: card.top,
      cardLeft: card.left,
      cardRight: card.right,
      headingTop: heading.top,
      headingLeft: heading.left,
      headingRight: heading.right,
    } : null;
  });
  expect(clippingBounds).not.toBeNull();
  expect(clippingBounds.headingTop).toBeLessThanOrEqual(clippingBounds.cardTop + 2);
  expect(clippingBounds.headingLeft).toBeLessThanOrEqual(clippingBounds.cardLeft + 2);
  expect(clippingBounds.headingRight).toBeGreaterThanOrEqual(clippingBounds.cardRight - 2);
  await tutorialCard.evaluate((element) => element.scrollTo({ top: 0, behavior: "instant" }));

  await dialog.getByRole("button", { name: /Next: getting help/ }).click();
  await expect(page.getByRole("dialog", { name: "The tutor is always one tap away." })).toBeVisible();
  await expect(page.getByText("The tutor pauses during questions so the answer stays yours.")).toBeVisible();
  await expect(page.locator(".app-tutor-control")).toBeVisible();
  await expect(page.locator(".app-tutor-control")).toHaveAttribute("aria-label", "Chat with Tutor");

  await page.getByRole("button", { name: /Next: your goals/ }).click();
  await expect(page.getByRole("dialog", { name: "What would make learning here worthwhile?" })).toBeVisible();
  await page.getByLabel("What do you want to learn or be able to do?").fill("Understand a small compiler");
  await page.locator('input[name="course_ids"][value="compiler"]').check();
  await page.getByLabel("Anything missing that you’d like us to offer?").fill("Ancient Greek\nRhetoric");
  const submittedDialog = await page.locator("[data-onboarding-dialog]").elementHandle();
  await page.getByRole("button", { name: /Finish and see Today/ }).click();
  await expect(page.getByRole("button", { name: /Saving your plan/ })).toBeVisible();
  expect(await submittedDialog.evaluate((element) => element.isConnected)).toBe(true);
  releaseOnboardingResponse();

  await expect(page.locator("[data-onboarding-dialog]")).toHaveCount(0);
  await expect(page.locator(".dashboard-main")).toBeVisible();
  await expect(page.locator(".today-plan").getByText("The Super Tiny Compiler", { exact: true })).toBeVisible();
  await expect(page.locator(".today-plan").getByText("Latin for Beginners", { exact: true })).toHaveCount(0);
  expect(todayRequestCount).toBeGreaterThanOrEqual(2);
  expect(onboardingRequest).toEqual({
    goal: "Understand a small compiler",
    course_ids: ["compiler"],
    requested_courses: ["Ancient Greek", "Rhetoric"],
  });
});
