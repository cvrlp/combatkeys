import { expect, test } from "@playwright/test";
import { expectRealGaps, typeWhileFrozen } from "../support/frozen";
import { openTypingTest } from "../support/helpers";

test.setTimeout(120_000);

test("keys typed while the page is frozen keep their real times", async ({ page }) => {
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text.slice(0, 5), { delay: 50 });
  await typeWhileFrozen(page, text.slice(5, 11), 1000);
  const saving = page.waitForRequest(
    (request) => request.url().endsWith("/v1/results") && request.method() === "POST",
  );
  await page.keyboard.type(text.slice(11), { delay: 50 });

  const { events } = (await saving).postDataJSON();
  expect(events.map(({ key }: { key: string }) => key).join("")).toBe(text);
  expectRealGaps(events.slice(5, 11).map(({ t }: { t: number }) => t));
  await expect(page.getByTestId("save-status")).toHaveText("Saved");
});
