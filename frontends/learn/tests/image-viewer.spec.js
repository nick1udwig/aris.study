import { expect, test } from "@playwright/test";

test("a fitted mobile image supports anchored pinch zoom and one-finger panning", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const course = {
    id: "pinch",
    title: "Image gestures",
    nodes: [{ id: "lesson", title: "Pinch to inspect" }],
    capabilities: [],
  };
  const queueItem = { type: "lesson", node_id: "lesson" };
  const responses = new Map([
	["/auth/session", { username: "learner", learner_id: "learner" }],
    ["/catalog", [course]],
    ["/runtime-config", {}],
    ["/learners/learner", {
      learner_id: "learner",
      capability_state: {},
      placement_hypotheses: {},
      activity_progress: {},
      queues: { pinch: { session_id: "session", items: [queueItem] } },
      remediations: {},
      rewards: {},
      metadata: {},
      onboarding: { completed: true, completed_at: "2026-07-20T12:00:00Z" },
    }],
    ["/learners/learner/today", { items: [], alternatives: [], explanation: "Choose a course to continue." }],
    ["/learners/learner/weekly-outlook", { remaining_minutes: 0 }],
    ["/learners/learner/learning-contract", {}],
    ["/activities", { activities: [] }],
    ["/learners/learner/activity-attempts", { attempts: [] }],
    ["/works", { works: [] }],
    ["/reading-guides", { reading_guides: [] }],
    ["/learners/learner/reading-recommendations", {}],
    ["/learners/learner/courses/pinch/next", {
      queue: { session_id: "session", items: [queueItem] },
      item: queueItem,
      node: {
        id: "lesson",
        title: "Pinch to inspect",
        media: [{ asset_id: "diagram" }],
        knowledge_points: [{ id: "image-kp", title: "Inspect the diagram", exposition: "Open the image and inspect its details.", problems: [] }],
      },
      media_assets: [{ id: "diagram", kind: "image", alt: "Pinch test image" }],
      position: { screen_index: 0, completed_problems: [] },
    }],
  ]);
  await page.route("**/*", async (route) => {
    const pathname = new URL(route.request().url()).pathname;
    if (pathname === "/courses/pinch/media/diagram") {
      const source = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="700" viewBox="0 0 1200 700"><rect width="1200" height="700" fill="#d9c8a3"/><circle cx="600" cy="350" r="80" fill="#8a3d2f"/></svg>`;
      await route.fulfill({ body: source, contentType: "image/svg+xml" });
      return;
    }
    const response = responses.get(pathname);
    if (response === undefined) {
      await route.continue();
      return;
    }
    await route.fulfill({ json: response });
  });
  await page.goto("/?course=pinch");
  await page.getByRole("button", { name: "Open full-screen image: Pinch test image" }).click();

  const viewport = page.locator("[data-image-pan-viewport]");
  const image = page.locator("[data-image-pan-source]");
  await expect(page.getByRole("dialog", { name: "Full-screen image: Pinch test image" })).toBeVisible();
  await expect(page.getByText("Fit to screen · pinch or use controls to zoom · drag to pan")).toBeVisible();
  await expect(viewport).toHaveCSS("touch-action", "none");
  await expect.poll(() => image.evaluate((element) => element.naturalWidth)).toBe(1200);

  const fitted = await image.boundingBox();
  expect(fitted.width).toBeLessThan(390);
  expect(fitted.height).toBeLessThan(844);
  await expect(page.getByRole("button", { name: "Fit image to screen" })).toBeDisabled();

  const dispatchPointer = (type, pointerId, x, y, buttons) => viewport.dispatchEvent(type, {
    pointerId,
    pointerType: "touch",
    isPrimary: pointerId === 1,
    button: 0,
    buttons,
    clientX: x,
    clientY: y,
  });
  await dispatchPointer("pointerdown", 1, 145, 422, 1);
  await dispatchPointer("pointerdown", 2, 245, 422, 1);
  await dispatchPointer("pointermove", 1, 95, 422, 1);
  await dispatchPointer("pointermove", 2, 295, 422, 1);

  const zoomed = await image.boundingBox();
  expect(zoomed.width).toBeGreaterThan(fitted.width * 1.95);
  expect(Math.abs((zoomed.x + zoomed.width / 2) - 195)).toBeLessThan(1);
  await expect(page.getByRole("button", { name: "Fit image to screen" })).toBeEnabled();

  await dispatchPointer("pointerup", 1, 95, 422, 0);
  await dispatchPointer("pointermove", 2, 245, 422, 1);
  const panned = await image.boundingBox();
  expect(panned.x).toBeLessThan(zoomed.x - 45);
  await dispatchPointer("pointerup", 2, 245, 422, 0);

  await page.getByRole("button", { name: "Fit image to screen" }).click();
  const reset = await image.boundingBox();
  expect(Math.abs(reset.width - fitted.width)).toBeLessThan(1);
  expect(Math.abs((reset.x + reset.width / 2) - 195)).toBeLessThan(1);
});
