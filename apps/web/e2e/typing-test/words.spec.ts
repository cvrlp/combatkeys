import { expect, test, type Locator, type Page } from "@playwright/test";
import { API, openTypingTest } from "../support/helpers";

test.describe.configure({ mode: "parallel" });

async function openWithStoppedClock(page: Page, mode: string) {
  await page.clock.install({ time: new Date("2026-01-01T10:00:00Z") });
  const opened = await openTypingTest(page, mode);
  await page.clock.pauseAt(new Date("2026-01-01T11:00:00Z"));
  return opened;
}

async function savedResults(page: Page) {
  const response = await page.request.get(`${API}/v1/me/results`);
  return (await response.json()).results;
}

function currentWord(area: Locator) {
  return area.locator('[data-place="current"]');
}

function caret(area: Locator) {
  return area.locator('[data-status="current"]');
}

async function statuses(word: Locator) {
  return word
    .locator("[data-status]")
    .evaluateAll((letters) => letters.map((letter) => letter.getAttribute("data-status")));
}

async function currentLine(area: Locator) {
  const view = await area.boundingBox();
  const word = await currentWord(area).boundingBox();
  if (!view || !word) throw new Error("no layout");
  return (word.y - view.y) / word.height + 1;
}

async function firstWordOnLine(area: Locator, line: number) {
  return area.locator("[data-place]").evaluateAll((words, wanted) => {
    const tops = words.map((word) => Math.round(word.getBoundingClientRect().top));
    const lines = [...new Set(tops)];
    return tops.indexOf(lines[wanted - 1]);
  }, line);
}

test("a words test finishes at the last letter and saves without asking about ghosts", async ({
  page,
}) => {
  const { area, text } = await openTypingTest(page, "words-10");
  expect(text.split(" ")).toHaveLength(10);

  await page.keyboard.type(text.slice(0, -1), { delay: 50 });
  await expect(page.getByTestId("instruments")).toContainText("9 / 10");
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "false");
  await page.keyboard.type(text.slice(-1));
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await expect(caret(area)).toHaveCount(0);
  await expect(page.getByTestId("save-status")).toHaveText("Saved");
  await expect(page.getByTestId("ghost-consent")).toHaveCount(0);

  const results = await savedResults(page);
  expect(results).toHaveLength(1);
  expect(results[0]).toMatchObject({
    mode: "words",
    length: 10,
    textId: null,
    accuracy: 1,
    rulesVersion: 2,
  });
  await expect(page.getByTestId("result-wpm")).toHaveText(String(Math.round(results[0].wpm)));

  await page.getByTestId("restart").click();
  await expect(area).not.toHaveAttribute("data-text", text);
  await expect(page.getByTestId("save-status")).toHaveCount(0);
});

test("a time test counts down, ends by itself and saves the full time", async ({ page }) => {
  const { area, text } = await openWithStoppedClock(page, "time-15");
  await page.keyboard.type(text.slice(0, 1));
  await expect(page.getByTestId("result-time")).toHaveText("15");
  await page.clock.runFor(3000);
  await expect(page.getByTestId("result-time")).toHaveText("12");
  await page.clock.runFor(8000);
  await page.keyboard.type(text.slice(1, 50));
  await page.clock.runFor(3900);
  await expect(page.getByTestId("result-time")).toHaveText("1");
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "false");

  await page.clock.runFor(200);
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await expect(page.getByTestId("result-time")).toHaveText("15");
  await page.clock.runFor(1000);
  await expect(page.getByTestId("result-wpm")).toHaveText("40");
  await expect(caret(area)).toHaveCount(0);
  await expect(area.locator('[data-status="missed"]')).toHaveCount(0);
  const typedWords = await area.locator('[data-place="done"]').count();
  await page.keyboard.type(" more keys");
  await expect(area.locator('[data-place="done"]')).toHaveCount(typedWords);

  await expect(page.getByTestId("save-status")).toHaveText("Saved");
  expect(await savedResults(page)).toMatchObject([
    { mode: "time", length: 15, durationMs: 15_000, wpm: 40 },
  ]);
});

test("a time test that nobody finished typing isn't saved", async ({ page }) => {
  const { text } = await openWithStoppedClock(page, "time-15");
  let saves = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url() === `${API}/v1/results`) saves += 1;
  });
  await page.keyboard.type(text.slice(0, 3));
  await page.clock.runFor(15_000);
  await expect(page.getByTestId("save-status")).toHaveText(
    "Not saved: you stopped before the time ran out.",
  );
  await expect(page.getByRole("button", { name: "Retry" })).toHaveCount(0);
  expect(saves).toBe(0);
  expect(await savedResults(page)).toHaveLength(0);

  await page.keyboard.press("Escape");
  await page.clock.runFor(1000);
  await expect(page.getByTestId("save-status")).toHaveCount(0);
});

test("Esc in the last second throws the run away instead of saving it", async ({ page }) => {
  const { area, text } = await openWithStoppedClock(page, "time-15");
  let saves = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url() === `${API}/v1/results`) saves += 1;
  });
  let sendWords = () => {};
  const held = new Promise<void>((resolve) => (sendWords = resolve));
  await page.route("**/v1/words?**", async (route) => {
    await held;
    await route.continue();
  });

  await page.keyboard.type(text.slice(0, 1));
  await page.clock.runFor(14_500);
  await page.keyboard.type(text.slice(1, 5));
  await page.keyboard.press("Escape");
  await page.clock.runFor(2000);
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "false");

  sendWords();
  await expect(area).not.toHaveAttribute("data-text", text);
  await expect(page.getByTestId("save-status")).toHaveCount(0);
  expect(saves).toBe(0);
});

test("mistakes don't stop you, Space moves on and Backspace goes back to a wrong word", async ({
  page,
}) => {
  const { area, text } = await openTypingTest(page, "words-25");
  const index = text.split(" ").findIndex((word) => word.length >= 4);
  const before = text.split(" ").slice(0, index).map((word) => `${word} `).join("");
  await page.keyboard.type(before);
  const word = area.locator("[data-place]").nth(index);
  const letters = text.split(" ")[index];

  await page.keyboard.type("#");
  await page.keyboard.type(letters[1]);
  expect((await statuses(word)).slice(0, 3)).toEqual(["incorrect", "correct", "current"]);
  await expect(word).toContainText(letters);

  await page.keyboard.press("Space");
  await expect(word).toHaveAttribute("data-place", "done");
  expect((await statuses(word)).slice(0, 3)).toEqual(["incorrect", "correct", "missed"]);

  await page.keyboard.press("Backspace");
  await expect(word).toHaveAttribute("data-place", "current");
  await page.keyboard.press("Backspace");
  await page.keyboard.press("Backspace");
  await page.keyboard.type(`${letters} `);
  await expect(word).toHaveAttribute("data-place", "done");
  await page.keyboard.press("Backspace");
  await expect(word).toHaveAttribute("data-place", "done");
});

test("at most 10 extra letters show, all of them as mistakes", async ({ page }) => {
  const { area, text } = await openTypingTest(page, "words-25");
  const [first] = text.split(" ");
  await page.keyboard.type(`${first}${"z".repeat(12)}`);
  const word = currentWord(area);
  await expect(caret(area)).toHaveText(" ");
  await expect(word).toHaveText(`${first}${"z".repeat(10)}`);
  expect((await statuses(word)).filter((status) => status === "extra")).toHaveLength(10);
});

test("only three lines show, and the line being typed stays in view", async ({ page }) => {
  const { area, text } = await openTypingTest(page, "time-60");
  const words = text.split(" ");
  const line = () => currentLine(area);
  const height = (await currentWord(area).boundingBox())!.height;
  expect((await area.boundingBox())!.height).toBeCloseTo(height * 3, 0);
  await expect(area).toHaveCSS("overflow", "hidden");

  const typeUpTo = (from: number, to: number) =>
    page.keyboard.type(words.slice(from, to).map((word) => `${word} `).join(""));
  const second = await firstWordOnLine(area, 2);
  const third = await firstWordOnLine(area, 3);
  const fourth = await firstWordOnLine(area, 4);
  await typeUpTo(0, second - 1);
  expect(await line()).toBeCloseTo(1, 1);
  await typeUpTo(second - 1, second);
  await expect.poll(line).toBeCloseTo(2, 1);
  await typeUpTo(second, third);
  await expect.poll(line).toBeCloseTo(2, 1);
  await typeUpTo(third, fourth - 1);
  await page.keyboard.type("z".repeat(20));
  await expect.poll(line).toBeCloseTo(2, 1);

  await page.setViewportSize({ width: 500, height: 720 });
  await expect.poll(line).toBeCloseTo(2, 1);

  await page.keyboard.press("Escape");
  await expect(area).not.toHaveAttribute("data-text", text);
  await expect.poll(line).toBeCloseTo(1, 1);
});

test("the lines jump instead of sliding with reduced motion", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  const { area, text } = await openTypingTest(page, "time-60");
  await page.keyboard.type(text.slice(0, 1));
  await expect(currentWord(area).locator("xpath=..")).toHaveCSS("transition-property", "none");
});

test("Esc gives new words of the same kind", async ({ page }) => {
  const { area, text } = await openTypingTest(page, "words-25");
  await page.keyboard.type(text.slice(0, 5));
  await page.keyboard.press("Escape");
  await expect(area).not.toHaveAttribute("data-text", text);
  expect((await area.getAttribute("data-text"))!.split(" ")).toHaveLength(25);
  await expect(area.locator('[data-place="done"]')).toHaveCount(0);
  await expect(area.locator("[data-status]").first()).toHaveAttribute("data-status", "current");
});

test("if new words can't load, the same ones start over", async ({ page }) => {
  const { area, text } = await openTypingTest(page, "words-25");
  await page.route("**/v1/words?**", (route) => route.abort());
  await page.keyboard.type(text.slice(0, 3));
  await page.keyboard.press("Escape");
  await expect(page.getByText("Couldn't load new words.")).toBeVisible();
  await expect(area).toHaveAttribute("data-text", text);
  await expect(area.locator("[data-status]").first()).toHaveAttribute("data-status", "current");
});

test("the readouts of a words test fit the narrowest window", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  const { area, text } = await openWithStoppedClock(page, "words-50");
  await page.keyboard.type(text.slice(0, 1));
  await page.clock.runFor(12_000);
  await page.keyboard.type(text.slice(1, -1));
  await expect(page.getByTestId("instruments")).toContainText("49 / 50");

  const right = (box: { x: number; width: number } | null) => box!.x + box!.width;
  const last = page.getByTestId("instruments").locator("dd").last();
  expect(right(await last.boundingBox())).toBeLessThanOrEqual(right(await area.boundingBox()));
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBe(0);
});
