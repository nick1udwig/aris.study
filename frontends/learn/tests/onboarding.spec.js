import { expect, test } from "@playwright/test";

test("a first login completes the three-step course and goals interview", async ({ page }) => {
  const courses = [
    { id: "latin", title: "Latin for Beginners", source: "D'Ooge", description: "Read and reason about early Latin." },
    { id: "compiler", title: "The Super Tiny Compiler", source: "JavaScript", description: "Trace a small compiler from input to output." },
  ];
  let onboardingRequest = null;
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
    ["/learners/learner/today", { items: [], alternatives: [], explanation: "Choose a course to continue." }],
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
    if (pathname === "/learners/learner/onboarding") {
      onboardingRequest = request.postDataJSON();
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

  await dialog.getByRole("button", { name: /Next: getting help/ }).click();
  await expect(page.getByRole("dialog", { name: "The tutor is always one tap away." })).toBeVisible();
  await expect(page.getByText("The tutor pauses during questions so the answer stays yours.")).toBeVisible();
  await expect(page.locator(".app-tutor-control")).toBeVisible();
  await expect(page.locator(".app-tutor-control")).toHaveAttribute("aria-label", "Chat with Tutor");

  await page.getByRole("button", { name: /Next: your goals/ }).click();
  await expect(page.getByRole("dialog", { name: "What would make learning here worthwhile?" })).toBeVisible();
  await page.getByLabel("What do you want to learn or be able to do?").fill("Read Latin with confidence");
  await page.locator('input[name="course_ids"][value="latin"]').check();
  await page.getByLabel("Anything missing that you’d like us to offer?").fill("Ancient Greek\nRhetoric");
  await page.getByRole("button", { name: /Finish and explore courses/ }).click();

  await expect(page.locator("[data-onboarding-dialog]")).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Courses", exact: true })).toBeVisible();
  expect(onboardingRequest).toEqual({
    goal: "Read Latin with confidence",
    course_ids: ["latin"],
    requested_courses: ["Ancient Greek", "Rhetoric"],
  });
});
