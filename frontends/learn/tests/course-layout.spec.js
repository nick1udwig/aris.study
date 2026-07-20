import { expect, test } from "@playwright/test";

import { renderAppHeader } from "../src/app-chrome.js";

const stylesheet = new URL("../src/styles.css", import.meta.url).pathname;

test("course content scrolls behind the transparent shared header", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.setContent(`${renderAppHeader({ xp: 42 })}
    <div class="course-workspace">
      <main class="course-stage">
        <article class="lesson-paper">
          <div class="page-progress"><span style="--page-progress: 25%"></span></div>
          <div class="lesson-content">
            <section class="reading-page"><h1>Learning behind the controls</h1><div style="height: 1400px">Long lesson</div></section>
          </div>
        </article>
      </main>
    </div>`);
  await page.addStyleTag({ path: stylesheet });

  const stage = page.locator(".course-stage");
  await expect(page.locator(".app-header")).toHaveCSS("position", "fixed");
  await expect(stage).toHaveCSS("overflow-y", "auto");
  await expect(page.locator(".lesson-paper")).toHaveCSS("overflow", "visible");
  await expect(page.locator(".lesson-content")).toHaveCSS("overflow", "visible");
  expect(await stage.evaluate((element) => element.scrollHeight > element.clientHeight)).toBe(true);

  const heading = page.getByRole("heading", { name: "Learning behind the controls" });
  const header = page.locator(".app-header");
  const initialHeadingTop = await heading.evaluate((element) => element.getBoundingClientRect().top);
  const headerBottom = await header.evaluate((element) => element.getBoundingClientRect().bottom);
  expect(initialHeadingTop).toBeGreaterThan(headerBottom);

  await stage.evaluate((element) => { element.scrollTop = 240; });
  const scrolledHeadingTop = await heading.evaluate((element) => element.getBoundingClientRect().top);
  const headerTop = await header.evaluate((element) => element.getBoundingClientRect().top);
  expect(scrolledHeadingTop).toBeLessThan(headerBottom);
  expect(headerTop).toBe(10);
});

test("course debug control remains visible on a phone-sized screen", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.setContent(renderAppHeader({
    xp: 42,
    courseActions: `
      <a class="app-circle-control app-course-tool" href="/graph" aria-label="View course graph">G</a>
      <button class="app-circle-control app-course-tool" type="button" aria-label="Report this course page">!</button>
      <button class="app-circle-control app-course-tool app-debug-tool" type="button" aria-label="Open raw course page data">{ }</button>
    `,
  }));
  await page.addStyleTag({ path: stylesheet });

  await expect(page.getByRole("button", { name: "Open raw course page data" })).toBeVisible();
  const navigationBox = await page.getByRole("button", { name: "Open navigation" }).boundingBox();
  const actionsBox = await page.locator(".app-header-actions").boundingBox();
  expect(navigationBox.x + navigationBox.width).toBeLessThan(actionsBox.x);
});
