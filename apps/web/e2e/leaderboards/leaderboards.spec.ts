import { expect, test, type Page } from "@playwright/test";
import { runTestRaces } from "../support/backend";
import {
  API,
  existingAccount,
  expectNoSidewaysScroll,
  saveTest,
  signInAs,
  typeForFiveMinutes,
} from "../support/helpers";

const PAGE_SIZE = 50;
const TIME_60 = { mode: "time", length: 60 } as const;
const SLOW_GAPS_MS = [90, 160, 120, 240, 110, 190, 140];
const FAST_GAPS_MS = [40, 55, 35, 70, 45, 60, 50, 85];
const FASTEST_GAPS_MS = [38, 52, 33, 66, 43, 57, 47, 80];
const GOLD = "rgb(183, 151, 106)";
const SILVER = "rgb(190, 190, 190)";
const BRONZE = "rgb(165, 99, 63)";

type Account = Awaited<ReturnType<typeof existingAccount>>;
let champion: Account;
let runnerUp: Account;
let others: Account[] = [];
let racers: Account[] = [];

test.setTimeout(60_000);

async function placedAccount(gaps: readonly number[]) {
  const account = await existingAccount();
  await typeForFiveMinutes(account.request);
  await saveTest(account.request, TIME_60, gaps);
  return account;
}

test.beforeAll(async () => {
  test.setTimeout(120_000);
  [champion, runnerUp] = await Promise.all([
    placedAccount(FASTEST_GAPS_MS),
    placedAccount(FAST_GAPS_MS),
  ]);
  while (others.length < PAGE_SIZE) {
    const more = Array.from({ length: 10 }, () => placedAccount(SLOW_GAPS_MS));
    others = others.concat(await Promise.all(more));
  }
  racers = await Promise.all(Array.from({ length: 6 }, () => existingAccount()));
  await runTestRaces(30, ...racers.map(({ username }) => username));
});

test.afterAll(async () => {
  for (const { request } of [champion, runnerUp, ...others, ...racers]) {
    const hidden = await request.patch(`${API}/v1/me`, { data: { hiddenFromLeaderboards: true } });
    await expect(hidden).toBeOK();
  }
});

function row(page: Page, name: string) {
  return page.getByRole("row").filter({ has: page.getByRole("link", { name, exact: true }) });
}

function list(page: Page, name: string) {
  return page.getByRole("main").getByRole("link", { name, exact: true });
}

function pages(page: Page) {
  return page.getByRole("navigation", { name: "Pages" });
}

test("the header's crown opens time 60 of all time", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("banner").getByRole("link", { name: "Leaderboards" }).click();

  await expect(page).toHaveURL("/leaderboards");
  await expect(page).toHaveTitle("Leaderboards · CombatKeys");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("leaderboards");
  await expect(page.getByRole("main")).toContainText(
    "Accounts appear after 5 minutes of typing. Today starts at midnight Philippine time.",
  );
  await expect(page.getByRole("columnheader")).toHaveText([
    "#",
    "name",
    "wpm",
    "accuracy",
    "raw",
    "consistency",
    "date",
  ]);
  await expect(list(page, "60 seconds")).toHaveAttribute("aria-current", "true");
  await expect(list(page, "all time")).toHaveAttribute("aria-current", "true");
  await expect(page.getByRole("main").locator('[aria-current="true"]')).toHaveCount(2);
});

test("an account's place on its profile is its place on the list", async ({ page }) => {
  const { username, email } = others[0];
  await expect(async () => {
    await page.goto(`/user/${username}`);
    const place = await page
      .getByRole("row", { name: /^time 60 / })
      .getByRole("cell")
      .nth(4)
      .textContent();
    const rank = Number(place?.match(/^#(\d+)$/)?.[1]);
    await page.goto(`/leaderboards?mode=time&length=60&page=${Math.ceil(rank / PAGE_SIZE)}`);
    await expect(row(page, username).getByRole("cell")).toHaveText(
      [String(rank), /^\d+$/, "100%", /^\d+$/, /^\d+%$/, /^\d+ [A-Z][a-z]+ \d{4}$/],
      { timeout: 2000 },
    );
  }).toPass();
  await expect(row(page, username)).not.toContainText("(you)");

  const listUrl = page.url();
  await signInAs(page, email);
  await page.goto(listUrl);
  await expect(row(page, username)).toContainText(`${username} (you)`);
  await expect(page.getByText("(you)")).toHaveCount(1);
  await row(page, username).getByRole("link").click();
  await expect(page).toHaveURL(`/user/${username}`);
});

test("the top three get gold, silver and bronze crowns, and the rest get their number", async ({
  page,
}) => {
  await signInAs(page, runnerUp.email);
  await page.goto("/leaderboards");

  const places = page.getByRole("row").locator("td:first-child");
  for (const [i, metal] of [GOLD, SILVER, BRONZE].entries()) {
    await expect(places.nth(i).locator("svg")).toHaveCSS("color", metal);
    await expect(places.nth(i)).toHaveText(String(i + 1));
  }
  await expect(places.nth(3)).toHaveText("4");
  await expect(places.nth(3).locator("svg")).toHaveCount(0);

  await expect(page.getByRole("row").nth(1)).toContainText(champion.username);
  await expect(page.getByRole("row").nth(2)).toContainText(`${runnerUp.username} (you)`);
  const accuracy = (n: number) => page.getByRole("row").nth(n).getByRole("cell").nth(2);
  await expect(accuracy(2)).toHaveCSS("color", GOLD);
  await expect(accuracy(1)).not.toHaveCSS("color", GOLD);
});

test("Next and Previous go through the pages, and the columns stay where they are", async ({
  page,
}) => {
  await page.goto("/leaderboards?mode=time&length=60&period=today");
  await expect(page.getByRole("row")).toHaveCount(PAGE_SIZE + 1);
  await expect(pages(page).getByRole("link")).toHaveText(["Next"]);

  const edges = () =>
    page
      .getByRole("columnheader")
      .evaluateAll((headers) => headers.map((header) => header.getBoundingClientRect().right));
  const before = await edges();

  await pages(page).getByRole("link", { name: "Next" }).click();
  await expect(page).toHaveURL("/leaderboards?mode=time&length=60&period=today&page=2");
  await expect(page.getByRole("row").nth(1).getByRole("cell").first()).toHaveText("51");
  await expect(page.getByRole("columnheader", { name: "#" })).toBeInViewport();
  expect(await edges()).toEqual(before);

  await pages(page).getByRole("link", { name: "Previous" }).click();
  await expect(page).toHaveURL("/leaderboards?mode=time&length=60&period=today");
  await expect(page.getByRole("row").nth(1)).toContainText(champion.username);
});

test("a page past the end goes back to the first", async ({ page }) => {
  await page.goto("/leaderboards?mode=time&length=60&period=today&page=100");
  await expect(page).toHaveURL("/leaderboards?mode=time&length=60&period=today");
  await expect(row(page, champion.username)).toBeVisible();
});

test("picking a test and a period keeps the other choice, starts at page 1 and shows in the address", async ({
  page,
}) => {
  await page.goto("/leaderboards?mode=time&length=60&page=2");
  await list(page, "today").click();
  await expect(page).toHaveURL("/leaderboards?mode=time&length=60&period=today");
  await expect(row(page, champion.username)).toBeVisible();

  await list(page, "10 words").click();
  await expect(page).toHaveURL("/leaderboards?mode=words&length=10&period=today");
  await expect(list(page, "10 words")).toHaveAttribute("aria-current", "true");
  await expect(list(page, "today")).toHaveAttribute("aria-current", "true");
  await expect(row(page, champion.username)).toHaveCount(0);

  await page.goBack();
  await expect(row(page, champion.username)).toBeVisible();
});

test("a list that can't be fetched says so, and Try again fetches it", async ({ page }) => {
  await page.route(`${API}/v1/leaderboards/**`, (route) => route.abort());
  await page.goto("/leaderboards");
  await expect(page.getByRole("main").getByRole("alert")).toHaveText("Couldn't load this list.");
  await expect(list(page, "60 seconds")).toHaveAttribute("aria-current", "true");

  await page.unroute(`${API}/v1/leaderboards/**`);
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(row(page, champion.username)).toBeVisible();
  await expect(page.getByRole("main").getByRole("alert")).toHaveCount(0);
});

test("an empty list says so", async ({ page }) => {
  const today = await page.request.get(`${API}/v1/leaderboards/words/50?period=today`);
  const { entries } = await today.json();
  test.skip(entries.length > 0, "someone is on this list");

  await page.goto("/leaderboards?mode=words&length=50&period=today");
  await expect(page.getByText("Nobody is on this list yet.")).toBeVisible();
  await expect(page.getByRole("table")).toHaveCount(0);
  await expect(pages(page)).toHaveCount(0);
});

test("the list fits the narrowest window", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 740 });
  await page.goto("/leaderboards");
  await expect(row(page, champion.username)).toBeVisible();
  await expectNoSidewaysScroll(page);

  await page.setViewportSize({ width: 360, height: 740 });
  await expectNoSidewaysScroll(page);
  await expect(page.getByRole("columnheader", { name: "wpm" })).toBeInViewport({ ratio: 1 });
});

test("the race list shows ranks and records, with crowns and the viewer's row in gold", async ({
  page,
}) => {
  const [winner, second, third, fourth] = racers;
  await signInAs(page, second.email);
  await page.goto("/leaderboards?mode=races");
  await expect(page.getByRole("main")).toContainText(
    "Accounts appear after 10 rated races. Quick races against other accounts are rated.",
  );
  await expect(page.getByRole("columnheader")).toHaveText([
    "#",
    "name",
    "rank",
    "rating",
    "races",
    "wins",
    "average wpm",
  ]);
  await expect(page.getByRole("row").getByRole("link")).toContainText(
    [winner, second, third, fourth].map(({ username }) => username),
  );

  const places = page.getByRole("row").locator("td:first-child");
  for (const [i, metal] of [GOLD, SILVER, BRONZE].entries()) {
    await expect(places.nth(i).locator("svg")).toHaveCSS("color", metal);
  }
  await expect(places.nth(3)).toHaveText("4");

  const answer = await page.request.get(`${API}/v1/players/${winner.username}`);
  const { race } = await answer.json();
  expect(race).toMatchObject({ rank: 1, title: "typemaster" });
  await expect(row(page, winner.username).getByRole("cell")).toHaveText([
    "1",
    "Typemaster",
    String(race.rating),
    "30",
    "30",
    /^\d+$/,
  ]);

  await expect(row(page, second.username)).toContainText(`${second.username} (you)`);
  const wins = (account: Account) => row(page, account.username).getByRole("cell").nth(4);
  await expect(wins(second)).toHaveCSS("color", GOLD);
  await expect(wins(third)).not.toHaveCSS("color", GOLD);
});

test("the races choice has no period, and picking a test brings all time back", async ({ page }) => {
  await page.goto("/leaderboards?mode=words&length=10&period=today");
  await list(page, "rating").click();
  await expect(page).toHaveURL("/leaderboards?mode=races");
  await expect(list(page, "rating")).toHaveAttribute("aria-current", "true");
  await expect(page.getByRole("main").locator('[aria-current="true"]')).toHaveCount(1);
  await expect(page.getByRole("group", { name: "Which period" })).toHaveCount(0);
  const across = (el: Element) => {
    const { left, right } = el.getBoundingClientRect();
    return [Math.round(left), Math.round(right)];
  };
  const chosen = await list(page, "rating").evaluate(across);
  await expect.poll(() => page.getByTestId("picker-mark").evaluate(across)).toEqual(chosen);

  await list(page, "15 seconds").click();
  await expect(page).toHaveURL("/leaderboards?mode=time&length=15&period=all");
  await expect(list(page, "all time")).toHaveAttribute("aria-current", "true");
});

test("a race page past the end goes back to the first", async ({ page }) => {
  await page.goto("/leaderboards?mode=races&page=100");
  await expect(page).toHaveURL("/leaderboards?mode=races");
  await expect(row(page, racers[0].username)).toBeVisible();
});

test("a hidden account leaves the race list, and the ones below move up", async ({ page }) => {
  const [, , , , hidden, last] = racers;
  const place = (account: Account) => row(page, account.username).getByRole("cell").first();
  const hide = (hiddenFromLeaderboards: boolean) =>
    hidden.request.patch(`${API}/v1/me`, { data: { hiddenFromLeaderboards } });
  await page.goto("/leaderboards?mode=races");
  const before = Number(await place(last).textContent());

  await expect(await hide(true)).toBeOK();
  await page.reload();
  await expect(row(page, last.username)).toBeVisible();
  await expect(row(page, hidden.username)).toHaveCount(0);
  expect(Number(await place(last).textContent())).toBeLessThan(before);
  await expect(await hide(false)).toBeOK();
});

test("on a phone the race list puts the rank under the name", async ({ page }) => {
  const winner = racers[0].username;
  for (const width of [360, 320]) {
    await page.setViewportSize({ width, height: 740 });
    await page.goto("/leaderboards?mode=races");
    const rank = row(page, winner).getByText("Typemaster").filter({ visible: true });
    await expect(rank).toHaveCount(1);
    await expect(page.getByRole("columnheader", { name: "rank" })).toHaveCount(0);
    await expectNoSidewaysScroll(page);
  }
  await page.setViewportSize({ width: 390, height: 740 });
  await expect(page.getByRole("columnheader", { name: "rating" })).toBeInViewport({ ratio: 1 });
});
