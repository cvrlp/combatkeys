import { expect, test, type Page } from "@playwright/test";
import { openTypingTest } from "../support/helpers";

async function openWithStoppedClock(page: Page) {
  await page.clock.install({ time: new Date("2026-01-01T10:00:00Z") });
  const opened = await openTypingTest(page);
  await page.clock.pauseAt(new Date("2026-01-01T11:00:00Z"));
  return opened;
}

test("the clock runs and the WPM falls while nobody types", async ({ page }) => {
  const { text } = await openWithStoppedClock(page);
  await page.keyboard.type(text.slice(0, 1));
  await expect(page.getByTestId("result-time")).toHaveText("0");

  await page.clock.runFor(800);
  await page.keyboard.type(text.slice(1, 5));
  await expect(page.getByTestId("result-wpm")).toHaveText("75");

  await page.clock.runFor(9200);
  await expect(page.getByTestId("result-time")).toHaveText("10");
  await expect(page.getByTestId("result-wpm")).toHaveText("6");
});

test("the clock stops when the passage is finished", async ({ page }) => {
  const { text } = await openWithStoppedClock(page);
  await page.keyboard.type(text.slice(0, 1));
  await page.clock.runFor(60_000);
  await page.keyboard.type(text.slice(1));

  const wpm = String(Math.round(text.length / 5));
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await page.clock.runFor(10_000);
  await expect(page.getByTestId("result-time")).toHaveText("60");
  await expect(page.getByTestId("result-wpm")).toHaveText(wpm);
});

test("a new passage starts from zero", async ({ page }) => {
  const { area, text } = await openWithStoppedClock(page);
  await page.keyboard.type(text.slice(0, 3));
  await page.clock.runFor(20_000);
  await expect(page.getByTestId("result-time")).toHaveText("20");

  await page.keyboard.press("Escape");
  await page.clock.runFor(1000);
  await expect(area).not.toHaveAttribute("data-text", text);
  const next = await area.getAttribute("data-text");
  await page.clock.runFor(5000);
  await page.keyboard.type(next!.slice(0, 1));
  await expect(page.getByTestId("result-time")).toHaveText("0");
  await page.clock.runFor(3000);
  await expect(page.getByTestId("result-time")).toHaveText("3");
});

test("the readouts fit the narrowest window", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  const { area, text } = await openWithStoppedClock(page);
  await page.keyboard.type(text.slice(0, 1));
  await page.clock.runFor(14_000);
  await page.keyboard.type(text.slice(1));
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");

  const right = (box: { x: number; width: number } | null) => box!.x + box!.width;
  const readouts = await page.getByTestId("instruments").locator("dd").all();
  expect(readouts).toHaveLength(5);
  for (const readout of readouts) {
    expect(right(await readout.boundingBox())).toBeLessThanOrEqual(right(await area.boundingBox()));
  }
});
