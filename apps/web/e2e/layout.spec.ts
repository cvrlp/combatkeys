import { expect, test } from "@playwright/test";

test("every page has a home link in the header and key hints in the footer", async ({ page }) => {
  await page.goto("/");
  const home = page.getByRole("banner").getByRole("link", { name: "combatkeys" });
  await expect(home).toHaveAttribute("href", "/");
  await expect(page.getByRole("contentinfo")).toContainText("esc");
  await expect(page.getByRole("contentinfo")).toContainText("new passage");
});

test("the wordmark is bold and the same size as Monkeytype's", async ({ page }) => {
  await page.goto("/");
  const home = page.getByRole("banner").getByRole("link", { name: "combatkeys" });
  await expect(home).toHaveCSS("font-size", "32px");
  await expect(home).toHaveCSS("font-weight", "700");
  const mark = await home.locator("svg").boundingBox();
  expect(mark?.width).toBe(40);
});

test("the logo sits as far from the top as Monkeytype's", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.goto("/");
  const mark = await page.getByRole("banner").locator("svg").boundingBox();
  if (!mark) throw new Error("no layout");
  expect(mark.y + mark.height / 2).toBe(50);
});

test("the page column is 1536px wide on a big screen", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.goto("/");
  const header = await page.locator("header").boundingBox();
  expect(header?.width).toBe(1536);
});

test("the passage sits a little above the middle of the screen", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.goto("/");
  const area = page.getByTestId("typing-area");
  await expect(area).toHaveAttribute("data-ready", "true");
  const box = await area.boundingBox();
  if (!box) throw new Error("no layout");
  const middle = (box.y + box.height / 2) / 1080;
  expect(middle).toBeGreaterThan(0.42);
  expect(middle).toBeLessThan(0.48);
});

test("solo has no progress bar", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByTestId("typing-area")).toBeVisible();
  await expect(page.getByRole("progressbar")).toHaveCount(0);
});
