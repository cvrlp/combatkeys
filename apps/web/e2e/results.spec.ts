import { expect, test, type Page } from "@playwright/test";
import { RacePhase, RaceTitle } from "../src/race/gen/combatkeys/race/v1/race_pb";
import {
  API,
  attribute,
  createRoom,
  openRoom,
  openTypingTest,
  pretendServer,
  saveTest,
  type ServerBody,
  waitForStart,
} from "./helpers";

test.describe.configure({ mode: "parallel" });
test.setTimeout(60_000);

type RaceResults = Extract<ServerBody, { case: "raceResults" }>["value"];
type Outcome = NonNullable<RaceResults["mine"]>;

const TEN_WORDS = { mode: "words", length: 10 } as const;
const RIVAL = { playerId: "rival", nickname: "Rival", durationMs: 9000, accuracy: 0.95 };
const PAST = { bestWpm: 90, lastWpm: 90, weekAccuracy: 0.99 };

const TYPIST = { title: RaceTitle.TYPIST, from: 750, rating: 900 };
const WORDSMITH = { title: RaceTitle.WORDSMITH, from: 900, rating: 1050 };
const TYPEMASTER = { title: RaceTitle.TYPEMASTER, from: 1050, rating: 1250 };

async function endRace(page: Page, position: number, mine: Outcome, wpm = 80) {
  const send = await pretendServer(page);
  await createRoom(page);
  const { id } = await (await page.request.get(`${API}/v1/me`)).json();
  const me = { playerId: id, nickname: "Me", durationMs: 9500, accuracy: 0.96 };
  const placings =
    position === 1
      ? [{ ...me, position: 1, wpm }, { ...RIVAL, position: 2, wpm: 70 }]
      : [{ ...RIVAL, position: 1, wpm: 99 }, { ...me, position, wpm }];
  send({ case: "raceResults", value: { placings, mine } });
  send({
    case: "roomState",
    value: { code: "K7M2QX", phase: RacePhase.FINISHED, members: [me], hostPlayerId: id },
  });
  await expect(page.getByTestId("race-results")).toBeVisible();
}

function rating(page: Page) {
  return page.getByTestId("rating-change");
}

function burst(page: Page) {
  return page.getByTestId("burst");
}

test("a real race celebrates the winner only", async ({ page: winner, browser }) => {
  const loser = await (await browser.newContext()).newPage();
  const link = await createRoom(winner);
  await openRoom(loser, link);
  await winner.getByTestId("start-race").click();
  await Promise.all([typeTheRace(winner, 50), typeTheRace(loser, 75)]);

  for (const page of [winner, loser]) {
    await expect(page.getByTestId("race-results")).toBeVisible();
    await expect(page.getByText("your first race")).toBeVisible();
    await expect(rating(page)).toHaveCount(0);
  }
  await expect(burst(winner)).toHaveCount(1);
  await expect(burst(loser)).toHaveCount(0);
  await loser.context().close();
});

async function typeTheRace(page: Page, delay: number) {
  await waitForStart(page);
  await page.keyboard.type(await attribute(page, "data-text"), { delay });
}

test("a rank up plays through to the new rank", async ({ page }) => {
  await endRace(page, 1, {
    before: { races: 14, rating: 1041, title: RaceTitle.TYPIST, next: WORDSMITH },
    after: { races: 15, rating: 1057, title: RaceTitle.WORDSMITH, next: TYPEMASTER },
    past: PAST,
  });
  await expect(rating(page)).toHaveAttribute("data-stage", "after");
  await expect(rating(page)).toContainText("Wordsmith");
  await expect(rating(page)).toContainText("193 points to Typemaster");
  await expect(rating(page)).toContainText("1057");
  await expect(page.getByTestId("rating-gained")).toHaveText("+16");
  await expect(burst(page)).toHaveCount(1);
  await expect(rating(page).getByTestId("burst")).toHaveCount(1);
});

test("the tenth rated race reveals the first rank", async ({ page }) => {
  await endRace(page, 2, {
    before: { races: 9 },
    after: { races: 10, rating: 890, title: RaceTitle.KEYSTARTER, next: TYPIST },
    past: PAST,
  });
  await expect(rating(page)).toContainText("no rank yet");
  await expect(rating(page)).toContainText("Keystarter");
  await expect(rating(page)).toContainText("10 points to Typist");
  await expect(page.getByTestId("rating-gained")).toHaveCount(0);
  await expect(rating(page).getByTestId("burst")).toHaveCount(1);
});

test("losing a rank is said plainly", async ({ page }) => {
  await endRace(page, 2, {
    before: { races: 14, rating: 1052, title: RaceTitle.WORDSMITH, next: TYPEMASTER },
    after: { races: 15, rating: 1041, title: RaceTitle.TYPIST, next: WORDSMITH },
    past: PAST,
  });
  await expect(rating(page)).toContainText("Typist");
  await expect(rating(page)).toContainText("down from Wordsmith");
  await expect(page.getByTestId("rating-gained")).toHaveText("−11");
  await expect(rating(page)).toContainText("10 wpm from your fastest race");
  await expect(burst(page)).toHaveCount(0);
});

test("a fastest race is celebrated without a win", async ({ page }) => {
  await endRace(page, 2, { past: PAST }, 94);
  await expect(page.getByText("your fastest race yet")).toBeVisible();
  await expect(burst(page)).toHaveCount(1);
});

test("nothing moves for people who turned motion off", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await endRace(page, 1, {
    before: { races: 14, rating: 1041, title: RaceTitle.TYPIST, next: WORDSMITH },
    after: { races: 15, rating: 1057, title: RaceTitle.WORDSMITH, next: TYPEMASTER },
    past: PAST,
  });
  await expect(rating(page)).toHaveAttribute("data-stage", "after", { timeout: 1 });
  const moving = await page.evaluate(
    () => document.getAnimations().filter((a) => a.effect!.getComputedTiming().duration !== 0).length,
  );
  expect(moving).toBe(0);
  await expect(burst(page)).toBeHidden();
});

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

test("the results fit a phone without sideways scrolling", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  await endRace(page, 1, {
    before: { races: 14, rating: 1041, title: RaceTitle.TYPIST, next: WORDSMITH },
    after: { races: 15, rating: 1057, title: RaceTitle.WORDSMITH, next: TYPEMASTER },
    past: PAST,
  });
  const widest = await page.evaluate(async () => {
    let most = 0;
    const end = performance.now() + 3000;
    while (performance.now() < end) {
      const { scrollWidth, clientWidth } = document.documentElement;
      most = Math.max(most, scrollWidth - clientWidth);
      await new Promise(requestAnimationFrame);
    }
    return most;
  });
  expect(widest).toBe(0);
});
