import { expect, test, type Page } from "@playwright/test";
import { expectNoSidewaysScroll, openTypingTest } from "../support/helpers";

test.describe.configure({ mode: "parallel" });

const CHOICES = [
  "15 seconds",
  "30 seconds",
  "60 seconds",
  "10 words",
  "25 words",
  "50 words",
  "Passage",
];

function picker(page: Page) {
  return page.getByRole("group", { name: "Kind of test" });
}

function choice(page: Page, name: string) {
  return picker(page).getByRole("button", { name, exact: true });
}

async function expectChosen(page: Page, name: string) {
  await expect(choice(page, name)).toHaveAttribute("aria-pressed", "true");
  await expect(picker(page).locator('[aria-pressed="true"]')).toHaveCount(1);
}

async function expectWords(page: Page, count: number) {
  await expect(page.getByTestId("typing-area").locator("[data-place]")).toHaveCount(count);
}

async function modeCookie(page: Page) {
  const cookies = await page.context().cookies();
  return cookies.find((cookie) => cookie.name === "mode")?.value;
}

test("a first visit gives 60 seconds of random words", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByTestId("typing-area")).toHaveAttribute("data-ready", "true");
  await expectChosen(page, "60 seconds");
  await expectWords(page, 420);

  const request = page.waitForRequest("**/v1/words?**");
  await page.keyboard.press("Escape");
  const query = new URL((await request).url()).searchParams;
  expect([query.get("mode"), query.get("length")]).toEqual(["time", "60"]);
});

test("a picked test is still there after a reload", async ({ page, baseURL }) => {
  await openTypingTest(page, "time-60");
  await choice(page, "25 words").click();
  await expectWords(page, 25);
  await expectChosen(page, "25 words");
  expect(await modeCookie(page)).toBe("words-25");

  const html = await (await page.request.get(baseURL!)).text();
  expect(html.match(/data-place=/g)).toHaveLength(25);
  await page.reload();
  await expectChosen(page, "25 words");
  await expectWords(page, 25);
});

test("every choice loads its own test", async ({ page }) => {
  const { area } = await openTypingTest(page);
  await expect(picker(page).getByRole("button")).toHaveText([
    "15",
    "30",
    "60",
    "10",
    "25",
    "50",
    "passage",
  ]);
  for (const [i, words] of [105, 210, 420, 10, 25, 50].entries()) {
    await choice(page, CHOICES[i]).click();
    await expectWords(page, words);
    await expectChosen(page, CHOICES[i]);
  }
  await choice(page, "Passage").click();
  await expectChosen(page, "Passage");
  await expect(area).toHaveAttribute("data-text-id", /.+/);
  await expect(area.locator("[data-place]")).toHaveCount(0);
});

test("a picked passage shows its source and asks about ghosts at the end", async ({ page }) => {
  await page.route("**/v1/texts/random*", async (route) => {
    const response = await route.fetch();
    const source = "Metropolis (1927 film), Fritz Lang (https://en.wikisource.org/wiki/Metropolis)";
    await route.fulfill({ response, json: { ...(await response.json()), source } });
  });
  const { area } = await openTypingTest(page, "words-10");
  await choice(page, "Passage").click();
  await expect(area).toHaveAttribute("data-text-id", /.+/);
  await expect(
    page.getByRole("main").getByRole("link", { name: "Metropolis (1927 film), Fritz Lang" }),
  ).toHaveAttribute("href", "https://en.wikisource.org/wiki/Metropolis");
  await page.keyboard.type((await area.getAttribute("data-text"))!);
  await expect(page.getByTestId("ghost-consent")).toBeVisible();
});

test("the picker is centered, hides while typing and comes back", async ({ page }) => {
  const { text } = await openTypingTest(page, "words-10");
  const box = (await picker(page).boundingBox())!;
  expect(box.x + box.width / 2).toBeCloseTo(page.viewportSize()!.width / 2, 0);

  await page.keyboard.type(text.slice(0, 3));
  await expect(picker(page)).toBeHidden();
  await page.mouse.move(100, 400);
  await page.mouse.move(120, 420);
  await expect(picker(page)).toBeVisible();
  await page.keyboard.type(text.slice(3, 5));
  await expect(picker(page)).toBeHidden();
  await page.keyboard.type(text.slice(5));
  await expect(page.getByTestId("instruments")).toHaveAttribute("data-finished", "true");
  await expect(picker(page)).toBeVisible();
});

test("typing works right after a pick, and Space and Enter don't pick again", async ({ page }) => {
  const { area } = await openTypingTest(page, "time-60");
  await choice(page, "25 words").click();
  await expectWords(page, 25);
  await expect(area).toHaveCSS("opacity", "1");
  const text = (await area.getAttribute("data-text"))!;
  const [first, second] = text.split(" ");
  await page.keyboard.press("Enter");
  await page.keyboard.type(`${first} ${second}`);
  await expect(area.locator('[data-place="current"]')).toHaveText(second);
  await expect(area.locator('[data-place="done"]')).toHaveCount(1);
  await expect(area).toHaveAttribute("data-text", text);
});

test("if the picked test can't load, the old one and its choice stay", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await page.route("**/v1/words?**", (route) => route.abort());
  await choice(page, "25 words").click();
  await expect(page.getByText("Couldn't load new words.")).toBeVisible();
  await expectChosen(page, "Passage");
  await expect(area).toHaveAttribute("data-text", text);
  expect(await modeCookie(page)).toBe("passage");

  await page.unroute("**/v1/words?**");
  await choice(page, "25 words").click();
  await expectWords(page, 25);
  await expect(page.getByText("Couldn't load new words.")).toHaveCount(0);
});

test("the last of two quick picks wins, even if it loads first", async ({ page }) => {
  await openTypingTest(page);
  let sendTenWords = () => {};
  const held = new Promise<void>((resolve) => (sendTenWords = resolve));
  await page.route("**/v1/words?mode=words&length=10", async (route) => {
    await held;
    await route.continue();
  });
  await choice(page, "10 words").click();
  await expectChosen(page, "10 words");
  await choice(page, "25 words").click();
  await expectWords(page, 25);

  const late = page.waitForResponse("**/v1/words?mode=words&length=10");
  sendTenWords();
  await (await late).finished();
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
  await expectWords(page, 25);
  await expectChosen(page, "25 words");
  expect(await modeCookie(page)).toBe("words-25");
});

test("the picker fits the narrowest window", async ({ page }) => {
  for (const width of [360, 320]) {
    await page.setViewportSize({ width, height: 740 });
    await openTypingTest(page, "time-60");
    await expectNoSidewaysScroll(page);
    for (const name of CHOICES) await expect(choice(page, name)).toBeInViewport({ ratio: 1 });
    for (const label of ["time", "words", "text"]) {
      await expect(picker(page).getByText(label, { exact: true })).toBeInViewport({ ratio: 1 });
    }
  }
});

test("the picker and the readouts don't overlap in a low window", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 500 });
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text);
  const readouts = page.getByTestId("instruments");
  await expect(readouts).toHaveAttribute("data-finished", "true");
  const above = (await picker(page).boundingBox())!;
  const below = (await readouts.boundingBox())!;
  expect(above.y + above.height).toBeLessThanOrEqual(below.y);
});

test("the page doesn't scroll in a low window that has room for it", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 560 });
  await openTypingTest(page, "time-60");
  await expect(page.getByRole("contentinfo")).toBeInViewport({ ratio: 1 });
});

async function markPositions(page: Page, name: string) {
  return page.evaluate(async (label) => {
    const left = (element: Element) => element.getBoundingClientRect().left;
    const mark = document.querySelector("[data-testid=picker-mark]")!;
    const button = document.querySelector<HTMLElement>(`button[aria-label="${label}"]`)!;
    const start = left(mark);
    const seen: number[] = [];
    button.click();
    for (let frame = 0; frame < 40; frame++) {
      await new Promise((resolve) => requestAnimationFrame(resolve));
      seen.push(left(mark));
    }
    const between = seen.filter((x) => Math.abs(x - start) > 1 && Math.abs(x - left(button)) > 1);
    return { start, between, end: seen[seen.length - 1], target: left(button) };
  }, name);
}

test("the gold line slides across to the picked choice", async ({ page }) => {
  await openTypingTest(page, "time-15");
  const { start, between, end, target } = await markPositions(page, "Passage");
  expect(between.length).toBeGreaterThan(3);
  expect(between).toEqual(between.toSorted((a, b) => a - b));
  expect(between[0]).toBeGreaterThan(start);
  expect(end).toBeCloseTo(target, 0);

  const mark = (await page.getByTestId("picker-mark").boundingBox())!;
  const button = (await choice(page, "Passage").boundingBox())!;
  expect(mark.width).toBeCloseTo(button.width, 0);
  expect(mark.y + mark.height).toBeCloseTo(button.y + button.height, 0);
});

test("the gold line jumps with reduced motion", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await openTypingTest(page, "time-15");
  const { between, end, target } = await markPositions(page, "Passage");
  expect(between).toEqual([]);
  expect(end).toBeCloseTo(target, 0);
});

test("the picker is symmetrical, with equal groups around the middle one", async ({ page }) => {
  await openTypingTest(page, "time-60");
  for (const width of [1280, 360, 320]) {
    await page.setViewportSize({ width, height: 740 });
    const groups = await picker(page).evaluate((element) =>
      [...element.children]
        .filter((child) => child.querySelector("button"))
        .map((group) => {
          const { left, width } = group.getBoundingClientRect();
          const last = group.querySelector("button:last-child")!.getBoundingClientRect();
          return { left, width, spill: last.right - (left + width) };
        }),
    );
    expect(groups).toHaveLength(3);
    for (const group of groups) {
      expect(group.width).toBeCloseTo(groups[0].width, 0);
      expect(Math.abs(group.spill)).toBeLessThan(0.5);
    }
    expect(groups[1].left + groups[1].width / 2).toBeCloseTo(width / 2, 0);
  }
});
