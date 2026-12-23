import { expect, test } from "@playwright/test";
import { openTypingTest } from "../support/helpers";

test("keys pressed while the passage is changing are ignored", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await page.keyboard.press("Escape");
  await page.keyboard.type("#");
  await expect(area).not.toHaveAttribute("data-text", text);
  await expect(area).toHaveCSS("opacity", "1");
  await expect(area.locator("span").first()).toHaveAttribute("data-status", "current");
});

test("clicking the logo starts a new passage without reloading the page", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await page.evaluate(() => {
    document.body.dataset.probe = "kept";
  });
  await page.getByRole("banner").getByRole("link", { name: "combatkeys" }).click();
  await expect(area).not.toHaveAttribute("data-text", text);
  await expect(page.locator("body")).toHaveAttribute("data-probe", "kept");
});

test("a new passage is never the one just shown", async ({ page }) => {
  const { area } = await openTypingTest(page);
  const id = await area.getAttribute("data-text-id");
  expect(id).toBeTruthy();
  const request = page.waitForRequest("**/v1/texts/random?**");
  await page.keyboard.press("Escape");
  expect(new URL((await request).url()).searchParams.get("exclude")).toBe(id);
});

test("if a new passage can't load, the same one starts over", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await page.route("**/v1/texts/random**", (route) => route.abort());
  await page.keyboard.type(text.slice(0, 3));
  await page.keyboard.press("Escape");
  await expect(page.getByText("Couldn't load a new passage.")).toBeVisible();
  await expect(area).toHaveAttribute("data-text", text);
  await expect(area).toHaveCSS("opacity", "1");
  await expect(area.locator("span").first()).toHaveAttribute("data-status", "current");
});

test("the message goes away once a new passage loads", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await page.route("**/v1/texts/random**", (route) => route.abort(), { times: 1 });
  await page.keyboard.press("Escape");
  await expect(page.getByText("Couldn't load a new passage.")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(area).not.toHaveAttribute("data-text", text);
  await expect(page.getByText("Couldn't load a new passage.")).toHaveCount(0);
});
