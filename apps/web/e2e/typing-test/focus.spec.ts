import { expect, test } from "@playwright/test";
import { openTypingTest } from "../support/helpers";

test("readouts appear on the first key and the page fades while typing", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  const instruments = page.getByTestId("instruments");
  await expect(instruments).toBeHidden();
  await expect(page.locator("header")).toBeVisible();
  const before = await area.boundingBox();
  await page.keyboard.type(text[0]);
  await expect(instruments).toBeVisible();
  await expect(page.locator("header")).toBeHidden();
  await expect(page.locator("footer")).toBeHidden();
  await expect(page.getByTestId("restart")).toBeHidden();
  expect(await area.boundingBox()).toEqual(before);
});

test("moving the mouse brings the page back until the next key", async ({ page }) => {
  const { text } = await openTypingTest(page);
  await page.keyboard.type(text.slice(0, 3));
  await expect(page.locator("header")).toBeHidden();
  await page.mouse.move(100, 100);
  await page.mouse.move(120, 120);
  await expect(page.locator("header")).toBeVisible();
  await expect(page.getByTestId("restart")).toBeVisible();
  await page.keyboard.type(text[3]);
  await expect(page.locator("header")).toBeHidden();
});

test("a mouse event without movement doesn't bring the page back", async ({ page }) => {
  const { text } = await openTypingTest(page);
  await page.keyboard.type(text.slice(0, 3));
  await expect(page.locator("header")).toBeHidden();
  await page.evaluate(() => window.dispatchEvent(new MouseEvent("mousemove")));
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
  await expect(page.locator("header")).toBeHidden();
});

test("finishing brings the page back and keeps the result", async ({ page }) => {
  const { text } = await openTypingTest(page);
  await page.keyboard.type(text);
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await expect(page.getByTestId("instruments")).toBeVisible();
  await expect(page.locator("header")).toBeVisible();
  await expect(page.getByTestId("restart")).toBeVisible();
});

test("Esc mid-test hides the readouts and brings the page back", async ({ page }) => {
  const { text } = await openTypingTest(page);
  await page.keyboard.type(text.slice(0, 3));
  await page.keyboard.press("Escape");
  await expect(page.getByTestId("instruments")).toBeHidden();
  await expect(page.locator("header")).toBeVisible();
});
