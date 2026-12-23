import { create, toBinary } from "@bufbuild/protobuf";
import { test as base, expect, type Page } from "@playwright/test";
import { TITLES } from "../../src/shared/ranks/titles";
import type { RaceTitle } from "../../src/shared/api/client";
import {
  ErrorCode,
  RacePhase,
  ServerMessageSchema,
} from "../../src/features/race/gen/combatkeys/race/v1/race_pb";
import { runTestRaces } from "../support/backend";
import {
  agreeToGhosts,
  API,
  attribute,
  breakableConnection,
  existingAccount,
  expectNoSidewaysScroll,
  finishRace,
  ghostMarks,
  members,
  passage,
  pretendServer,
  refuse,
  seedRecordings,
  type ServerBody,
  signInAs,
  waitForStart,
} from "../support/helpers";

const FIND = "**/v1/quick-race";
const UPDATING = "The site is being updated. Try again in a minute.";
const SOCKET = /\/v1\/ws$/;

const test = base.extend<{ rival: Page }>({
  rival: async ({ browser }, provide) => {
    const context = await browser.newContext();
    await provide(await context.newPage());
    await context.close();
  },
});

test.setTimeout(120_000);
test.beforeAll(() => seedRecordings([45, 50, 55]));

function flag(page: Page) {
  return page.getByRole("banner").getByRole("link", { name: "Quick race" });
}

function notice(page: Page) {
  return page.getByRole("main").getByRole("alert");
}

function findButton(page: Page) {
  return page.getByRole("button", { name: "Find a race" });
}

async function enterQuickRace(page: Page) {
  await page.goto("/race");
  await findButton(page).click();
  await agreeToGhosts(page);
}

async function findFromNavbar(page: Page) {
  await flag(page).click();
  await findButton(page).click();
}

async function expectWaiting(page: Page, people: number) {
  await expect(page.getByTestId("racers")).toHaveText(`${people} / 4`);
  await expect(page.getByTestId("ghosts-join-in")).toHaveText(/^[1-5]s$/);
  await expect(members(page)).toHaveCount(4);
  await expect(page.getByRole("cell", { name: "open", exact: true })).toHaveCount(4 - people);
}

async function typeLikeAPerson(page: Page) {
  const text = await attribute(page, "data-text");
  for (const [i, key] of [...text].entries()) {
    await page.keyboard.type(key, { delay: 0 });
    await page.waitForTimeout(i % 3 === 0 ? 70 : 25);
  }
}

test("opening the page finds no race and makes no guest until the button is pressed", async ({
  page,
}) => {
  const asked: string[] = [];
  page.on("request", (request) => {
    if (request.method() === "POST") asked.push(new URL(request.url()).pathname);
  });
  await page.goto("/race");
  await flag(page).click();
  await expect(page.getByRole("heading", { name: "quick race" })).toBeVisible();
  const races = page.getByRole("region", { name: "races" });
  await expect(races).toContainText("no rank yet");
  await expect(races.getByRole("link", { name: "Create an account" })).toHaveAttribute(
    "href",
    "/sign-in?next=/race",
  );
  await page.waitForTimeout(1000);
  await expect(page.getByTestId("ghost-consent")).toHaveCount(0);
  expect(asked).toEqual([]);

  await findButton(page).click();
  await agreeToGhosts(page);
  await expectWaiting(page, 1);
  expect(asked).toEqual(["/v1/session", "/v1/quick-race"]);
});

test("the flag leads back to the start page, from the wait and from the results", async ({
  page,
}) => {
  await enterQuickRace(page);
  await expectWaiting(page, 1);
  await flag(page).click();
  await expect(findButton(page)).toBeVisible();
  await expect(page.getByTestId("race-room")).toHaveCount(0);

  await findButton(page).click();
  await expectWaiting(page, 1);
  await finishRace(page);
  await flag(page).click();
  await expect(findButton(page)).toBeVisible();
  await expect(page.getByTestId("race-results")).toHaveCount(0);
});

test("ranked accounts see their rank before the race, and each other's in the waiting room", async ({
  page,
  rival,
}) => {
  const [first, second] = [await existingAccount(), await existingAccount()];
  await runTestRaces(10, first.username, second.username);
  const [mine, theirs] = await Promise.all(
    [first, second].map(async ({ username }) => {
      const { race } = await (await page.request.get(`${API}/v1/players/${username}`)).json();
      return { rating: String(race.rating), title: TITLES[race.title as RaceTitle] };
    }),
  );
  expect(mine.title).not.toBe(theirs.title);
  await signInAs(page, first.email);
  await signInAs(rival, second.email);

  await page.goto("/race");
  const races = page.getByRole("region", { name: "races" });
  await expect(races).toContainText(mine.title);
  await expect(races).toContainText(mine.rating);
  await expect(races.getByRole("definition")).toHaveText([/^#\d+$/, "10", "10"]);

  await findButton(page).click();
  await agreeToGhosts(page);
  await enterQuickRace(rival);
  await expectWaiting(page, 2);
  await expect(members(page)).toContainText([
    `${mine.title}${mine.rating}`,
    `${theirs.title}${theirs.rating}`,
    "open",
    "open",
  ]);
});

test("a visitor who can't load their rank can still race", async ({ page }) => {
  const { username, email } = await existingAccount();
  await signInAs(page, email);
  await page.route(`${API}/v1/players/${username}`, (route) => route.abort());
  await page.goto("/race");
  await expect(page.getByRole("region", { name: "races" })).toHaveText("Couldn't load your rank.");
  await findButton(page).click();
  await agreeToGhosts(page);
  await expectWaiting(page, 1);
});

test("a lone visitor races three ghosts, and Esc starts another race", async ({ page }) => {
  let asked = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url().endsWith("/v1/quick-race")) asked++;
  });
  await page.goto("/");
  await flag(page).click();
  await expect(page).toHaveURL(/\/race$/);
  await findButton(page).click();
  await agreeToGhosts(page);
  await expectWaiting(page, 1);
  await expect(members(page).first()).toContainText("(you)");
  await expect(page.getByRole("main").getByRole("switch")).toHaveCount(0);
  for (const name of ["Copy link", "Start race"]) {
    await expect(page.getByRole("button", { name })).toHaveCount(0);
  }
  const askedOnce = asked;
  await page.keyboard.press("Escape");

  await waitForStart(page);
  await page.keyboard.press("Escape");
  await expect(page.getByTestId("race-place")).toHaveText("- / 4");
  await expect(ghostMarks(page)).toHaveCount(3);
  await finishRace(page);
  expect(asked).toBe(askedOnce);
  const rows = page.getByTestId("race-results").locator("tbody tr");
  await expect(rows).toHaveCount(4);
  await expect(rows.first()).toContainText("(you)");
  await expect(page.getByRole("main").locator("dl")).toHaveText(/1st.*wpm.*accuracy.*time/);
  await expect(rows.getByRole("cell", { name: "ghost", exact: true })).toHaveCount(3);
  const { results } = await (await page.request.get(`${API}/v1/me/results`)).json();
  expect(results).toMatchObject([{ mode: "race", vsGhosts: true }]);

  await page.getByRole("button", { name: "(you)" }).click();
  await expect(page.getByRole("textbox", { name: "Your name" })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("textbox", { name: "Your name" })).toHaveCount(0);
  await expect(rows).toHaveCount(4);

  await page.keyboard.press("Escape");
  await expectWaiting(page, 1);
  await waitForStart(page);
  await expect(page.getByTestId("race-place")).toHaveText("- / 4");
});

test("two visitors race each other and meet again, even if one clock is 30 s fast", async ({
  page,
  rival,
}) => {
  await rival.addInitScript(() => {
    const fast = performance.timeOrigin + 30_000;
    Object.defineProperty(performance, "timeOrigin", { value: fast });
  });
  for (const visitor of [page, rival]) {
    await visitor.goto("/race");
    await findButton(visitor).click();
    await expect(visitor.getByTestId("ghost-consent")).toBeVisible();
  }
  await agreeToGhosts(page);
  await agreeToGhosts(rival);
  await expectWaiting(page, 2);
  await expectWaiting(rival, 2);

  await waitForStart(page, rival);
  await expect(page.getByTestId("race-place")).toHaveText("- / 4");
  await expect(ghostMarks(page)).toHaveCount(2);
  const text = await attribute(page, "data-text");
  await Promise.all([
    page.keyboard.type(text, { delay: 50 }),
    rival.keyboard.type(text, { delay: 60 }),
  ]);
  for (const visitor of [page, rival]) {
    await expect(visitor.getByTestId("race-results").locator("tbody tr")).toHaveCount(4);
  }

  await page.getByRole("button", { name: "Race again" }).click();
  await expectWaiting(page, 1);
  await expect(rival.getByTestId("race-results")).toBeVisible();
  await findFromNavbar(rival);
  await expectWaiting(page, 2);
  await expectWaiting(rival, 2);
});

test("a race between two accounts counts for both, and the first one wins", async ({
  page,
  rival,
}) => {
  const [first, second] = [await existingAccount(), await existingAccount()];
  await signInAs(page, first.email);
  await signInAs(rival, second.email);
  await enterQuickRace(page);
  await enterQuickRace(rival);
  await expectWaiting(page, 2);

  await waitForStart(page, rival);
  await typeLikeAPerson(page);
  await typeLikeAPerson(rival);
  await expect(page.getByTestId("race-results")).toBeVisible();

  const races = page.getByRole("region", { name: "races" });
  for (const [{ username }, wins] of [
    [first, "1"],
    [second, "0"],
  ] as const) {
    await expect(async () => {
      await page.goto(`/user/${username}`);
      await expect(races).toContainText("9 more rated races to get a rank", { timeout: 1000 });
    }).toPass();
    await expect(races.getByRole("definition")).toHaveText(["1", wins]);
  }
});

test("a visitor whose race started without them gets another one", async ({ page, rival }) => {
  const found = rival.waitForResponse(FIND);
  await enterQuickRace(rival);
  const started = await (await found).json();
  await expect(rival.getByTestId("race-room")).toHaveAttribute("data-phase", "countdown", {
    timeout: 10_000,
  });

  await page.route(
    FIND,
    async (route) => route.fulfill({ response: await route.fetch(), json: started }),
    { times: 1 },
  );
  await enterQuickRace(page);
  await expectWaiting(page, 1);
});

test("a race that closed twice is no problem, but then the visitor has to ask again", async ({
  page,
}) => {
  const closed = { code: "222222", players: 0, maxPlayers: 4 };
  let times = 2;
  await page.route(FIND, async (route) => {
    if (times-- <= 0) return route.continue();
    return route.fulfill({ response: await route.fetch(), json: closed });
  });
  await enterQuickRace(page);
  await expectWaiting(page, 1);

  times = Infinity;
  await page.reload();
  await findButton(page).click();
  await expect(notice(page)).toHaveText("Couldn't find a race.");
  times = 0;
  await page.getByRole("button", { name: "Try again" }).click();
  await expectWaiting(page, 1);
});

test("when the server can't be reached, coming back later starts a race", async ({ page }) => {
  await page.route(FIND, (route) => route.abort());
  await enterQuickRace(page);
  await expect(notice(page)).toHaveText("Couldn't find a race.");
  await page.getByRole("banner").getByRole("link", { name: "Typing test" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
  await page.unroute(FIND);

  await findFromNavbar(page);
  await expectWaiting(page, 1);
});

for (const { when, code, text } of [
  { when: "during an update", code: "server_restarting", text: UPDATING },
  { when: "on a full server", code: "server_full", text: "Couldn't find a race." },
]) {
  test(`a search ${when} says so, and Try again searches again`, async ({ page }) => {
    await refuse(page, "/v1/quick-race", code);
    await enterQuickRace(page);
    await expect(notice(page)).toHaveText(text);
    await page.unroute(`${API}/v1/quick-race`);
    await page.getByRole("button", { name: "Try again" }).click();
    await expectWaiting(page, 1);
  });
}

test("an answer from before the visitor left doesn't disturb their next race", async ({ page }) => {
  let answer = () => {};
  await page.route(
    FIND,
    async (route) => {
      await new Promise<void>((resolve) => {
        answer = resolve;
      });
      await route.abort();
    },
    { times: 1 },
  );
  const asked = page.waitForRequest(FIND);
  await enterQuickRace(page);
  await asked;
  await page.getByRole("banner").getByRole("link", { name: "Typing test" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
  await findFromNavbar(page);
  await expectWaiting(page, 1);

  answer();
  await expect(page.getByTestId("race-room")).toHaveAttribute("data-phase", "countdown", {
    timeout: 10_000,
  });
});

test("a connection that stays lost offers another race", async ({ page }) => {
  const line = await breakableConnection(page);
  await page.clock.install();
  await enterQuickRace(page);
  await expectWaiting(page, 1);
  line.cut();
  await expect(page.getByText("Connection lost. Reconnecting...")).toBeVisible();
  await page.clock.fastForward(30_000);
  line.restore();
  await expect(notice(page)).toHaveText("Connection lost.");
  await page.getByRole("button", { name: "Race again" }).click();
  await expectWaiting(page, 1);
});

test("a race that closes under way says so instead of starting another", async ({ page }) => {
  const send = await pretendServer(page);
  await enterQuickRace(page);
  await waitForStart(page);
  send({ case: "error", value: { code: ErrorCode.ROOM_NOT_FOUND } });
  await expect(notice(page)).toHaveText("Connection lost.");
  await page.getByRole("button", { name: "Race again" }).click();
  await expectWaiting(page, 1);
});

function typed(page: Page) {
  return passage(page).locator("[data-status=correct]");
}

test("reloading a quick race brings you back to it", async ({ page }) => {
  await enterQuickRace(page);
  await expect(page.getByTestId("countdown")).toBeVisible({ timeout: 10_000 });
  const text = await attribute(page, "data-text");
  await page.reload();
  await expect(page.getByTestId("countdown")).toBeVisible();
  await waitForStart(page);
  await expect(passage(page)).toHaveAttribute("data-text", text);

  await page.keyboard.type(text.slice(0, 40), { delay: 60 });
  await expect(typed(page)).toHaveCount(40);
  await page.waitForTimeout(300);
  const ghost = ghostMarks(page).first();
  const before = Number(await ghost.getAttribute("aria-valuenow"));
  expect(before).toBeGreaterThan(0);
  await page.reload();
  await waitForStart(page);
  await expect(passage(page)).toHaveAttribute("data-text", text);
  await expect(typed(page)).toHaveCount(40);
  await expect(ghostMarks(page)).toHaveCount(3);
  await expect
    .poll(async () => Number(await ghost.getAttribute("aria-valuenow")))
    .toBeGreaterThanOrEqual(before);

  await page.keyboard.type(text.slice(40), { delay: 50 });
  const rows = page.getByTestId("race-results").locator("tbody tr");
  await expect(rows).toHaveCount(4, { timeout: 60_000 });
  await expect(rows.filter({ hasText: "(you)" })).not.toContainText("DNF");
  await page.reload();
  await expect(findButton(page)).toBeVisible();
});

test("coming back to a quick race too late shows how it ended", async ({ page }) => {
  await enterQuickRace(page);
  await waitForStart(page);
  await page.goto("about:blank");
  await page.waitForTimeout(16_500);
  await page.goto("/race");
  await expect(notice(page)).toHaveText(
    "You were away for more than 15 seconds, so this race doesn't count for you.",
  );
  await expect(page.getByTestId("race-results").locator("tbody tr")).toHaveCount(4, {
    timeout: 60_000,
  });
  await page.getByRole("button", { name: "Race again" }).click();
  await expectWaiting(page, 1);
});

test("reloading after the race has closed finds a new one", async ({ page }) => {
  await enterQuickRace(page);
  await expect(page.getByTestId("countdown")).toBeVisible({ timeout: 10_000 });
  let askedAgain = false;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url().endsWith("/v1/quick-race")) askedAgain = true;
  });
  await page.routeWebSocket(SOCKET, (socket) => {
    if (askedAgain) {
      socket.connectToServer();
      return;
    }
    const message = create(ServerMessageSchema, {
      body: { case: "error", value: { code: ErrorCode.ROOM_NOT_FOUND } },
    });
    socket.onMessage(() => socket.send(Buffer.from(toBinary(ServerMessageSchema, message))));
  });
  await page.reload();
  await expectWaiting(page, 1);
  await expect(notice(page)).toHaveCount(0);
});

test("leaving a quick race and coming back starts a new one", async ({ page }) => {
  await enterQuickRace(page);
  await expect(page.getByTestId("countdown")).toBeVisible({ timeout: 10_000 });
  await page.mouse.move(300, 300);
  await page.getByRole("banner").getByRole("link", { name: "Typing test" }).click();
  await expect(page.getByRole("heading", { name: "Typing test" })).toBeAttached();
  await findFromNavbar(page);
  await expectWaiting(page, 1);
});

test("an update while waiting looks for another race", async ({ page }) => {
  let asked = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url().endsWith("/v1/quick-race")) asked++;
  });
  const send = await pretendServer(page);
  await enterQuickRace(page);
  await expectWaiting(page, 1);
  const before = asked;
  send({ case: "error", value: { code: ErrorCode.RESTARTING } });
  await expect.poll(() => asked).toBe(before + 1);
  await expectWaiting(page, 1);
  await expect(notice(page)).toHaveCount(0);
});

for (const { when, code, text } of [
  {
    when: "an update",
    code: ErrorCode.RESTARTING,
    text: UPDATING,
  },
  { when: "a room that's gone", code: ErrorCode.ROOM_NOT_FOUND, text: "This room has closed." },
]) {
  test(`${when} after a quick race keeps the standings`, async ({ page }) => {
    const send = await pretendServer(page);
    await enterQuickRace(page);
    await finishRace(page);
    send({ case: "error", value: { code } });
    await expect(notice(page)).toHaveText(text);
    await expect(page.getByTestId("race-results")).toBeVisible();
    await page.getByRole("button", { name: "Race again" }).click();
    await expectWaiting(page, 1);
  });
}

test("a quick race in a second tab closes the first", async ({ page }) => {
  await enterQuickRace(page);
  await expectWaiting(page, 1);
  const second = await page.context().newPage();
  await second.goto("/race");
  await findButton(second).click();
  await expectWaiting(second, 1);
  await expect(notice(page)).toHaveText("You opened this race in another tab.");
  await second.close();
  await findFromNavbar(page);
  await expectWaiting(page, 1);
});

test("a race that couldn't start says so and counts down again", async ({ page }) => {
  const waitingUntil = (startsAt: number): ServerBody => ({
    case: "roomState",
    value: { phase: RacePhase.WAITING, startsAt: BigInt(startsAt) },
  });
  const send = await pretendServer(page);
  await enterQuickRace(page);
  await expectWaiting(page, 1);
  send(waitingUntil(1));
  await expect(page.getByTestId("ghosts-join-in")).toHaveText("0s");
  send({ case: "error", value: { code: ErrorCode.INTERNAL } });
  send(waitingUntil(Date.now() + 600_000));

  await expect(notice(page)).toHaveText("Couldn't start the race. Trying again...");
  await expect(page.getByTestId("ghosts-join-in")).toHaveText(/^[56]\d\ds$/);
});

test("a full race doesn't say that ghosts will join", async ({ page }) => {
  const names = ["Ana", "Ben", "Cat", "Dan"];
  const send = await pretendServer(page);
  await enterQuickRace(page);
  await expectWaiting(page, 1);
  send({
    case: "roomState",
    value: {
      phase: RacePhase.WAITING,
      members: names.map((nickname) => ({ playerId: nickname, nickname })),
      startsAt: BigInt(Date.now()),
    },
  });

  await expect(page.getByTestId("racers")).toHaveText("4 / 4");
  await expect(members(page)).toHaveText([/Ana/, /Ben/, /Cat/, /Dan/]);
  await expect(page.getByTestId("ghosts-join-in")).toHaveCount(0);
});

test("a quick race fits a narrow window without sideways scrolling", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 780 });
  await page.goto("/race");
  await expect(findButton(page)).toBeVisible();
  await expectNoSidewaysScroll(page);
  await enterQuickRace(page);
  await expectWaiting(page, 1);
  await expectNoSidewaysScroll(page);
  await finishRace(page);
  await expectNoSidewaysScroll(page);
});
