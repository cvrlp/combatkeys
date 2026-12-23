import { expect, test } from "@playwright/test";
import { expectNoSidewaysScroll } from "../support/helpers";

test("the footer leads to the privacy page", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("contentinfo").getByRole("link", { name: "privacy" }).click();
  await expect(page).toHaveURL("/privacy");
  await expect(page).toHaveTitle("Privacy · CombatKeys");
  await expect(page.getByRole("heading", { level: 1, name: "privacy" })).toBeVisible();
  const main = page.getByRole("main");
  await expect(main).toContainText("180 days");
  await expect(main.getByRole("link", { name: /@/ })).toHaveAttribute("href", /^mailto:[^@\s]+@[^@\s]+$/);
});

test("the privacy page fits a phone", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await page.goto("/privacy");
  await expect(page.getByRole("heading", { level: 1, name: "privacy" })).toBeVisible();
  await expectNoSidewaysScroll(page);
  await expect(page.getByRole("contentinfo").getByRole("link", { name: "privacy" })).toBeVisible();
});
