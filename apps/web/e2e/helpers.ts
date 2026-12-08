import { expect, type Page } from "@playwright/test";

export async function openTypingTest(page: Page) {
  await page.goto("/");
  const area = page.getByTestId("typing-area");
  await expect(area).toHaveAttribute("data-ready", "true");
  const text = await area.getAttribute("data-text");
  if (!text) throw new Error("typing area has no data-text");
  return { area, text };
}
