import { readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { expect, test } from "@playwright/test";

const courseDirectory = fileURLToPath(
  new URL(
    "../../../course-graphs/function-prediction-lab-claude-2-experiment/",
    import.meta.url,
  ),
);
const graph = JSON.parse(
  readFileSync(
    join(
      courseDirectory,
      "function-prediction-lab-claude-2-experiment-sol-u-v0.json",
    ),
    "utf8",
  ),
);
const mediaByID = new Map(graph.media_assets.map((asset) => [asset.id, asset]));

async function expectFrameToFit(frame) {
  await expect.poll(async () => frame.locator("html").evaluate((html) => ({
    fitsHorizontally: html.scrollWidth <= window.innerWidth + 1,
    fitsVertically: html.scrollHeight <= window.innerHeight + 1,
  }))).toEqual({
    fitsHorizontally: true,
    fitsVertically: true,
  });
}

function learnerProfile(queue) {
  return {
    learner_id: "learner",
    capability_state: {},
    placement_hypotheses: {},
    activity_progress: {},
    queues: { [graph.id]: queue },
    remediations: {},
    rewards: {},
    metadata: {},
    onboarding: { completed: true, completed_at: "2026-07-23T12:00:00Z" },
  };
}

test("the Claude 2 course predicts before reveal on desktop and mobile", async ({ page }) => {
  const queueItem = {
    type: "lesson",
    node_id: graph.nodes[0].id,
    activity_id: graph.activities[0].id,
    activity_version: graph.activities[0].version,
  };
  const queue = {
    id: "function-prediction-lab-queue",
    course_id: graph.id,
    session_id: "function-prediction-lab-session",
    items: [queueItem],
  };
  const work = {
    queue,
    item: queueItem,
    media_assets: graph.media_assets,
    activities: graph.activities,
    node: graph.nodes[0],
    position: {
      queue_id: queue.id,
      node_id: graph.nodes[0].id,
      screen_index: 0,
      completed_problems: [],
    },
  };
  const responses = new Map([
    ["/auth/session", { username: "learner", learner_id: "learner", onboarding_required: false }],
    ["/catalog", [graph]],
    ["/runtime-config", {}],
    ["/learners/learner", learnerProfile(queue)],
    ["/learners/learner/today", { items: [], alternatives: [] }],
    ["/learners/learner/weekly-outlook", {}],
    ["/learners/learner/learning-contract", {}],
    ["/activities", { activities: graph.activities }],
    ["/learners/learner/activity-attempts", { attempts: [] }],
    ["/works", { works: [] }],
    ["/reading-guides", { reading_guides: [] }],
    ["/learners/learner/reading-recommendations", {}],
    [`/learners/learner/courses/${graph.id}/next`, work],
  ]);

  await page.route("**/*", async (route) => {
    const pathname = new URL(route.request().url()).pathname;
    const mediaPrefix = `/courses/${graph.id}/media/`;
    if (pathname.startsWith(mediaPrefix)) {
      const assetID = decodeURIComponent(pathname.slice(mediaPrefix.length));
      const asset = mediaByID.get(assetID);
      if (!asset) {
        await route.fulfill({ status: 404, body: "missing test asset" });
        return;
      }
      await route.fulfill({
        status: 200,
        body: readFileSync(join(courseDirectory, asset.src)),
        contentType: asset.mime_type,
        headers: asset.kind === "interactive"
          ? {
              "content-security-policy":
                "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; media-src data: blob:; connect-src 'none'; frame-ancestors 'self'; base-uri 'none'; object-src 'none'",
              "x-content-type-options": "nosniff",
            }
          : { "x-content-type-options": "nosniff" },
      });
      return;
    }
    if (pathname === `/learners/learner/courses/${graph.id}/progress`) {
      await route.fulfill({ json: {} });
      return;
    }
    const response = responses.get(pathname);
    if (response !== undefined) {
      await route.fulfill({ json: response });
      return;
    }
    await route.continue();
  });

  await page.goto(`/?course=${graph.id}`);

  const identity = page.frameLocator(
    'iframe[title^="Prediction lab for f of x equals x."]',
  );
  await expect(
    page.locator('iframe[title^="Prediction lab for f of x equals x."]'),
  ).toHaveAttribute("sandbox", "allow-scripts");
  await expect(identity.locator("html")).toHaveAttribute(
    "data-function-prediction-lab-ready",
    "true",
  );
  await expect(identity.locator("html")).toHaveAttribute(
    "data-resize-protocol",
    "aris-study-v1",
  );
  await expectFrameToFit(identity);
  await expect(identity.locator("#output-value")).toHaveText("f(x) = ?");
  await expect(identity.locator("#point-value")).toHaveText("(2, ?)");

  const identityPlot = identity.locator("#plot");
  await identityPlot.focus();
  await identityPlot.press("ArrowRight");
  await expect(identity.locator("#point-value")).toHaveText("(3, ?)");
  await identity.locator("#prediction-input").fill("3");
  await expect(identity.locator("#prediction-input")).toHaveValue("3");
  const checkButton = identity.getByRole("button", { name: "Check prediction" });
  await checkButton.click();
  await expect(identity.locator("#prediction-feedback")).toContainText(
    "your prediction matches",
  );
  await expect(identity.locator("#point-value")).toHaveText("(3, 3)");

  await identityPlot.press("ArrowLeft");
  await expect(identity.locator("#point-value")).toHaveText("(2, ?)");
  await expect(identity.locator("#prediction-input")).toHaveValue("");
  await identity.locator("#prediction-input").fill("99");
  await identity.getByRole("button", { name: "Check prediction" }).click();
  await expect(identity.locator("#prediction-feedback")).toContainText(
    "you predicted 99",
  );
  await expect(identity.locator("#point-value")).toHaveText("(2, 2)");

  await page.getByRole("button", { name: "Next" }).click();
  const double = page.frameLocator(
    'iframe[title^="Prediction lab for f of x equals two x."]',
  );
  await expect(double.locator("#point-value")).toHaveText("(−2, ?)");
  await double.locator("#prediction-input").fill("-4");
  await double.locator("#prediction-input").press("Enter");
  await expect(double.locator("#calculation")).toHaveText(
    "f(−2) = 2(−2) = −4",
  );
  await expect(double.locator("#point-value")).toHaveText("(−2, −4)");

  await page.getByRole("button", { name: "Next" }).click();
  const square = page.frameLocator(
    'iframe[title^="Prediction lab for f of x equals x squared."]',
  );
  for (const viewport of [
    { width: 320, height: 740 },
    { width: 360, height: 780 },
    { width: 390, height: 844 },
  ]) {
    await page.setViewportSize(viewport);
    await expectFrameToFit(square);
  }
  await expect(square.locator("#point-value")).toHaveText("(−3, ?)");
  await square.locator("#prediction-input").fill("9");
  await square.getByRole("button", { name: "Check prediction" }).click();
  await expect(square.locator("#point-value")).toHaveText("(−3, 9)");

  const squareSlider = square.locator("#x-control");
  await squareSlider.focus();
  for (let index = 0; index < 6; index += 1) {
    await squareSlider.press("ArrowRight");
  }
  await expect(square.locator("#point-value")).toHaveText("(3, ?)");
  await square.locator("#prediction-input").fill("9");
  await square.getByRole("button", { name: "Check prediction" }).click();
  await expect(square.locator("#point-value")).toHaveText("(3, 9)");
  await expectFrameToFit(square);

  const touchTargets = await square.locator(
    "#x-control, #prediction-input, #check-prediction",
  ).evaluateAll((elements) =>
    elements.map((element) => ({
      width: element.getBoundingClientRect().width,
      height: element.getBoundingClientRect().height,
    })),
  );
  for (const target of touchTargets) {
    expect(target.width).toBeGreaterThanOrEqual(44);
    expect(target.height).toBeGreaterThanOrEqual(44);
  }

  const expandButton = page.getByRole("button", {
    name: /^Expand interactive: Prediction lab for f of x equals x squared\./,
  });
  const interactiveShell = page.locator("[data-interactive-shell]");
  await expandButton.click();
  await expect(interactiveShell).toHaveClass(/is-expanded/);
  await expect(square.locator("#point-value")).toHaveText("(3, 9)");
  const expandedFrame = page.locator(
    'iframe[title^="Prediction lab for f of x equals x squared."]',
  );
  const expandedBox = await expandedFrame.boundingBox();
  expect(expandedBox).not.toBeNull();
  expect(expandedBox.width).toBeGreaterThanOrEqual(380);
  expect(expandedBox.height).toBeGreaterThan(740);
  await page.keyboard.press("Escape");
  await expect(interactiveShell).not.toHaveClass(/is-expanded/);

  await page.locator(".media-fallback summary").click();
  await expect(
    page.getByRole("button", {
      name: /Open full-screen image: f\(x\) = x² on labeled input and output axes/,
    }),
  ).toBeVisible();
});
