import { expect, test } from "@playwright/test";

test("asks for a keyboard on touch devices, and can be dismissed", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByTestId("keyboard-required")).toBeVisible();
  await page.getByRole("button", { name: "I have a keyboard" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
});

test("asks for a keyboard before a quick race too", async ({ page }) => {
  await page.goto("/race");
  await expect(page.getByTestId("keyboard-required")).toBeVisible();
  await page.getByRole("button", { name: "I have a keyboard" }).click();
  await expect(page.getByRole("button", { name: "Find a race" })).toBeVisible();
});

test("the page fits a small phone screen without sideways scrolling", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 780 });
  await page.goto("/");
  await page.getByRole("button", { name: "I have a keyboard" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBe(0);
});
