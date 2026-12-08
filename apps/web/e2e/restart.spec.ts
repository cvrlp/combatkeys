import { expect, test } from "@playwright/test";
import { openTypingTest } from "./helpers";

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
