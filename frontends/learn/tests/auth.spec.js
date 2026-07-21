import { expect, test } from "@playwright/test";

test("the front page signs in with a browser-hashed password", async ({ page }) => {
  let loggedIn = false;
  let loginBody = null;
  const authenticatedResponses = new Map([
    ["/catalog", []],
    ["/runtime-config", {}],
    ["/learners/learner", { learner_id: "learner", capability_state: {}, queues: {}, rewards: {}, metadata: {}, onboarding: { completed: true, completed_at: "2026-07-20T12:00:00Z" } }],
    ["/learners/learner/today", { items: [], alternatives: [], explanation: "Choose a course to continue." }],
    ["/learners/learner/weekly-outlook", { remaining_minutes: 0 }],
    ["/learners/learner/learning-contract", {}],
    ["/activities", { activities: [] }],
    ["/learners/learner/activity-attempts", { attempts: [] }],
    ["/works", { works: [] }],
    ["/reading-guides", { reading_guides: [] }],
    ["/learners/learner/reading-recommendations", {}],
  ]);

  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (pathname === "/auth/session") {
      await route.fulfill(loggedIn
        ? { json: { username: "learner", learner_id: "learner" } }
        : { status: 401, json: { error: "authentication required" } });
      return;
    }
    if (pathname === "/auth/login") {
      loginBody = request.postDataJSON();
      loggedIn = true;
      await route.fulfill({ json: { username: "learner", learner_id: "learner" } });
      return;
    }
    const response = authenticatedResponses.get(pathname);
    if (response !== undefined) {
      await route.fulfill({ json: response });
      return;
    }
    await route.continue();
  });

  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Open your learning desk." })).toBeVisible();
  await page.getByLabel("Username").fill("learner");
  await page.getByLabel("Password").fill("secret");
  await page.getByRole("button", { name: "Sign in" }).click();

  await expect(page.getByRole("heading", { name: /minutes, chosen across your learning/i })).toBeVisible();
  expect(loginBody).toEqual({
    username: "learner",
    password_hash: "2bb80d537b1da3e38bd30361aa855686bde0eacd7162fef6a25fe97bf527a25b",
  });
});

test("an expired session preserves a tutor draft and returns to sign-in without reloading", async ({ page }) => {
  let sessionRequests = 0;
  const responses = new Map([
    ["/catalog", []],
    ["/runtime-config", {}],
    ["/learners/learner", { learner_id: "learner", capability_state: {}, queues: {}, rewards: {}, metadata: {}, onboarding: { completed: true } }],
    ["/learners/learner/today", { items: [], alternatives: [] }],
    ["/learners/learner/weekly-outlook", { remaining_minutes: 0 }],
    ["/learners/learner/learning-contract", {}],
    ["/activities", { activities: [] }],
    ["/learners/learner/activity-attempts", { attempts: [] }],
    ["/works", { works: [] }],
    ["/reading-guides", { reading_guides: [] }],
    ["/learners/learner/reading-recommendations", {}],
  ]);
  await page.route("**/*", async (route) => {
    const pathname = new URL(route.request().url()).pathname;
    if (pathname === "/auth/session") {
      sessionRequests += 1;
      await route.fulfill({ json: { username: "learner", learner_id: "learner" } });
      return;
    }
    if (pathname === "/learners/learner/ask") {
      await route.fulfill({ status: 401, json: { error: "session expired" } });
      return;
    }
    if (responses.has(pathname)) {
      await route.fulfill({ json: responses.get(pathname) });
      return;
    }
    await route.continue();
  });

  await page.goto("/");
  await page.getByRole("button", { name: "Chat with Tutor" }).click();
  const composer = page.getByLabel("Ask a general question");
  await composer.fill("Please do not lose this question.");
  await page.getByRole("button", { name: "Send question" }).click();

  await expect(page.getByRole("heading", { name: "Open your learning desk." })).toBeVisible();
  await expect(page.getByText(/Drafts from this device have been preserved/)).toBeVisible();
  expect(sessionRequests).toBe(1);
  expect(await page.evaluate(() => JSON.parse(localStorage.getItem("aris.study.drafts.v1:learner:tutor:general::"))?.question)).toBe("Please do not lose this question.");
});
