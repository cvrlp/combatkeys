import { expect, test, type Page } from "@playwright/test";
import { API, openTypingTest, saveTest } from "../support/helpers";

test.describe.configure({ mode: "parallel" });

const TEN_WORDS = { mode: "words", length: 10 } as const;

function mark(page: Page) {
  return page.getByTestId("speed-mark");
}

test("a faster test is a new best", async ({ page }) => {
  await openTypingTest(page, "words-10");
  await saveTest(page.request, TEN_WORDS, [300]);
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text, { delay: 60 });

  await expect(page.getByTestId("new-best")).toBeVisible();
  await expect(mark(page)).toHaveText(/^best 4\d$/);
  const best = Number((await mark(page).textContent())!.replace("best ", ""));
  const wpm = page.getByTestId("result-wpm");
  await expect(page.getByTestId("instruments")).toContainText("+");
  await page.waitForTimeout(800);
  const gained = Number(await wpm.textContent()) - best;
  await expect(page.getByTestId("instruments")).toContainText(`+${gained}`);

  await page.keyboard.press("Escape");
  await expect(page.getByTestId("speed-line")).toHaveCount(0);
  await expect(page.getByTestId("new-best")).toHaveCount(0);
});

test("a slower test shows the best to beat", async ({ page }) => {
  await openTypingTest(page, "words-10");
  await saveTest(page.request, TEN_WORDS, [45, 50]);
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text, { delay: 90 });
  await expect(mark(page)).toHaveText(/^best 2\d\d$/);
  await expect(page.getByTestId("new-best")).toHaveCount(0);
});

test("the speed line waits for the save, and shows the average without a best", async ({ page }) => {
  let answer = () => {};
  const answered = new Promise<void>((resolve) => {
    answer = resolve;
  });
  await page.route(`${API}/v1/results`, async (route) => {
    await answered;
    await route.abort();
  });
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text, { delay: 60 });
  await expect(page.getByTestId("save-status")).toHaveText("Saving...");
  await expect(page.getByTestId("speed-line")).toHaveCount(0);
  const wpm = page.getByTestId("result-wpm");
  await page.waitForTimeout(800);

  answer();
  await expect(page.getByTestId("save-status")).toHaveText("Couldn't save your result.");
  await expect(mark(page)).toHaveText(`average ${await wpm.textContent()}`);
});

test("pointing at the speed line tells the speed", async ({ page }) => {
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text, { delay: 60 });
  await page.getByTestId("speed-line").hover();
  await expect(page.getByTestId("speed-at")).toHaveText(/^\d+ wpm at \d+s$/);
  await page.mouse.move(0, 0);
  await expect(page.getByTestId("speed-at")).toHaveCount(0);
});
