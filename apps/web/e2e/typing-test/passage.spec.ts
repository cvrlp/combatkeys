import { expect, test } from "@playwright/test";
import { openTypingTest } from "../support/helpers";

test("typing the passage perfectly shows 100% accuracy", async ({ page }) => {
  const { text } = await openTypingTest(page);
  await page.keyboard.type(text);
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await expect(page.getByTestId("result-accuracy")).toHaveText("100%");
  await expect(page.getByTestId("result-wpm")).toBeVisible();
});

test("consistency shows once the test is finished, the same as the saved one", async ({ page }) => {
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text.slice(0, -1), { delay: 50 });
  await page.waitForTimeout(1500);
  await expect(page.getByTestId("result-wpm")).toBeVisible();
  await expect(page.getByTestId("result-consistency")).toHaveCount(0);

  const answer = page.waitForResponse(
    (response) => response.url().endsWith("/v1/results") && response.request().method() === "POST",
  );
  await page.keyboard.type(text.slice(-1));
  const saved = await (await answer).json();
  expect(saved.consistency).toBeLessThan(99);
  await expect(page.getByTestId("result-consistency")).toHaveText(
    `${Math.round(saved.consistency)}%`,
  );
});

test("a mistake blocks progress until it's fixed", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await page.keyboard.type(text[0] === "#" ? "%" : "#");
  await expect(area.locator("span").first()).toHaveAttribute("data-status", "incorrect");
  await page.keyboard.press("Backspace");
  await page.keyboard.type(text);
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await expect(page.getByTestId("result-accuracy")).toHaveText("99%");
});

test("pasting does nothing", async ({ page }) => {
  const { area } = await openTypingTest(page);
  await page.keyboard.press("Control+V");
  await expect(area.locator("span").first()).toHaveAttribute("data-status", "current");
});

test("clicking outside the text doesn't stop typing", async ({ page }) => {
  const { text } = await openTypingTest(page);
  await page.keyboard.type(text.slice(0, 5));
  await page.getByTestId("instruments").click();
  await page.keyboard.type(text.slice(5));
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
});

for (const mode of ["passage", "words-10"]) {
  test(`the new test button sits in the center under a ${mode} test`, async ({ page }) => {
    const { area } = await openTypingTest(page, mode);
    const button = await page.getByRole("button", { name: "New test" }).boundingBox();
    const words = await area.boundingBox();
    if (!button || !words) throw new Error("the button or the words aren't on the page");
    expect(button.x + button.width / 2).toBeCloseTo(words.x + words.width / 2, 0);
    expect(button.y).toBeGreaterThanOrEqual(words.y + words.height);
  });
}

test("typing works after clicking the new test button", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await page.getByRole("button", { name: "New test" }).click();
  await expect(area).not.toHaveAttribute("data-text", text);
  const next = await area.getAttribute("data-text");
  if (!next) throw new Error("typing area has no data-text");
  await page.keyboard.type(next);
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await expect(page.getByTestId("result-accuracy")).toHaveText("100%");
});

test("keys typed into a text field stay in that field", async ({ page }) => {
  const { area } = await openTypingTest(page);
  await page.evaluate(() => {
    const input = document.createElement("input");
    input.dataset.testid = "probe";
    document.body.append(input);
  });
  const probe = page.getByTestId("probe");
  await probe.click();
  await page.keyboard.type("ab");
  await expect(probe).toHaveValue("ab");
  await expect(area.locator("span").first()).toHaveAttribute("data-status", "current");
});
