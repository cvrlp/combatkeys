import { expect, test, type Page } from "@playwright/test";
import { runTestRaces } from "../support/backend";
import {
  API,
  existingAccount,
  expectNoProfile,
  expectNoSidewaysScroll,
  newUsername,
  openTypingTest,
  saveTest,
  signInAs,
} from "../support/helpers";

const GUEST_LINE = "Create an account to keep your history and get on the leaderboards.";

function header(page: Page) {
  return page.getByTestId("profile-header");
}

function best(page: Page) {
  return page.getByRole("region", { name: "best results" });
}

function races(page: Page) {
  return page.getByRole("region", { name: "races" });
}

async function signedInAccount(page: Page) {
  const account = await existingAccount();
  await signInAs(page, account.email);
  return account;
}

async function expectNotFound(page: Page, name: string) {
  await expectNoProfile(page, name);
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute("content", /noindex/);
  await expect(page.getByRole("link", { name: "Back to the typing test" })).toHaveAttribute(
    "href",
    "/",
  );
}

async function finishWordsTest(page: Page) {
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text, { delay: 50 });
  await expect(page.getByTestId("save-status")).toHaveText("Saved");
}

test("anyone can see an account's best test, whatever case the name is typed in", async ({
  page,
}) => {
  const { username } = await signedInAccount(page);
  await saveTest(page.request, { mode: "time", length: 15 });
  await page.context().clearCookies();

  for (const name of [username, username.toUpperCase()]) {
    await page.goto(`/user/${name}`);
    await expect(page).toHaveTitle(`${username} · CombatKeys`);
    await expect(header(page).getByRole("heading", { name: username })).toBeVisible();
    await expect(header(page)).toContainText("tests completed1");
    await expect(header(page)).toContainText("wpm, last test");
    await expect(header(page)).toContainText("accuracy, last test100%");
    await expect(best(page).getByRole("columnheader")).toHaveText([
      "test",
      "wpm",
      "accuracy",
      "raw",
      "consistency",
      "place",
      "date",
    ]);
    await expect(
      best(page).getByRole("row", { name: /^time 15 \d+ 100% \d+ \d+% – \d+ [A-Z][a-z]+ \d{4}$/ }),
    ).toBeVisible();
    await expect(best(page).getByRole("row", { name: "time 30 –" })).toBeVisible();
  }
});

test("best results show leaderboard places, and a dash for an unknown consistency", async ({
  page,
}) => {
  await signedInAccount(page);
  await saveTest(page.request, { mode: "time", length: 15 });
  await saveTest(page.request, { mode: "words", length: 10 });
  await page.route(/\/v1\/players\/[^/]+$/, async (route) => {
    const response = await route.fetch();
    const profile = await response.json();
    profile.places = [
      { mode: "words", length: 15, rank: 8 },
      { mode: "time", length: 15, rank: 12 },
    ];
    for (const result of profile.best) if (result.mode === "words") result.consistency = null;
    await route.fulfill({ response, json: profile });
  });
  await page.goto("/account");

  const row = (name: RegExp) => best(page).getByRole("row", { name });
  await expect(row(/^time 15 /).getByRole("cell").nth(4)).toHaveText("#12");
  await expect(row(/^words 10 /).getByRole("cell").nth(3)).toHaveText("–");
  await expect(row(/^words 10 /).getByRole("cell").nth(4)).toHaveText("–");
});

test("dates show in the visitor's time zone", async ({ browser, baseURL }) => {
  const viewer = await browser.newContext({ baseURL });
  const page = await viewer.newPage();
  const { username } = await signedInAccount(page);
  await saveTest(page.request, { mode: "words", length: 10 });
  const profile = await (await page.request.get(`${API}/v1/players/${username}`)).json();
  await viewer.close();

  const created = new Date(profile.createdAt);
  const timezoneId = created.getUTCHours() >= 10 ? "Pacific/Kiritimati" : "Pacific/Pago_Pago";
  const local = (month: "long" | "short", timeZone: string) =>
    new Intl.DateTimeFormat("en-GB", { day: "numeric", month, year: "numeric", timeZone }).format(
      created,
    );
  expect(local("long", timezoneId)).not.toBe(local("long", "UTC"));

  const visitor = await browser.newContext({ baseURL, timezoneId });
  const away = await visitor.newPage();
  await away.goto(`/user/${username}`);
  await expect(header(away)).toContainText(`joined ${local("long", timezoneId)}`);
  await expect(best(away).getByRole("row", { name: /^words 10 / })).toContainText(
    local("short", timezoneId),
  );
  await visitor.close();
});

test("a name without an account shows the not-found page", async ({ page }) => {
  await expectNotFound(page, newUsername());
  const guest = await (await page.request.post(`${API}/v1/session`)).json();
  expect(guest.kind).toBe("guest");
  await expectNotFound(page, guest.nickname);
});

test("a guest's saved test invites them to make an account; an account's doesn't", async ({
  page,
  browser,
  baseURL,
}) => {
  await finishWordsTest(page);
  await expect(page.getByText(GUEST_LINE)).toBeVisible();
  await expect(page.getByRole("link", { name: "Create an account" })).toHaveAttribute(
    "href",
    "/sign-in?next=/",
  );

  const other = await browser.newContext({ baseURL });
  const account = await other.newPage();
  await signedInAccount(account);
  await finishWordsTest(account);
  await expect(account.getByText(GUEST_LINE)).toHaveCount(0);
  await other.close();
});

test("a profile shows its bio and links, and leaves out what it doesn't have", async ({
  page,
}) => {
  const { username } = await signedInAccount(page);
  const saved = await page.request.put(`${API}/v1/me/details`, {
    data: {
      bio: "Types fast.\nRaces faster.",
      github: "octocat",
      x: "jack",
      website: "https://example.com/me/",
    },
  });
  await expect(saved).toBeOK();

  await page.goto(`/user/${username}`);
  await expect(header(page)).toContainText("Types fast.");
  await expect(header(page)).toContainText("Races faster.");
  const links = header(page).getByRole("list", { name: "Links" });
  const expected = [
    ["github.com/octocat", "https://github.com/octocat"],
    ["x.com/jack", "https://x.com/jack"],
    ["example.com/me", "https://example.com/me/"],
  ];
  await expect(links.getByRole("link")).toHaveCount(expected.length);
  for (const [label, href] of expected) {
    const link = links.getByRole("link", { name: label, exact: true });
    await expect(link).toHaveAttribute("href", href);
    await expect(link).toHaveAttribute("rel", "nofollow ugc noopener");
    await expect(link).toHaveAttribute("target", "_blank");
  }

  const { username: plain } = await existingAccount();
  await page.goto(`/user/${plain}`);
  await expect(header(page).getByRole("heading", { name: plain })).toBeVisible();
  await expect(header(page).getByRole("list", { name: "Links" })).toHaveCount(0);
  await expect(header(page).locator("p")).toHaveCount(1);
  await expect(header(page)).not.toContainText("last");
  await expect(header(page)).toContainText("tests completed0");
});

test("a profile counts ten races, then shows the rank and the way to the next one", async ({
  page,
}) => {
  const { username } = await signedInAccount(page);
  const { username: rival } = await existingAccount();
  await page.goto(`/user/${username}`);
  await expect(races(page)).toContainText("no rank yet");
  await expect(races(page)).toContainText("10 more rated races to get a rank");

  await runTestRaces(9, username, rival);
  for (const path of [`/user/${username}`, "/account"]) {
    await page.goto(path);
    await expect(races(page)).toContainText("no rank yet");
    await expect(races(page)).toContainText("1 more rated race to get a rank");
    await expect(races(page).getByRole("term")).toHaveText(["races", "wins"]);
    await expect(races(page).getByRole("definition")).toHaveText(["9", "9"]);
    await expect(races(page)).not.toContainText("rating");
  }

  await runTestRaces(1, username, rival);
  const { race } = await (await page.request.get(`${API}/v1/players/${username}`)).json();
  expect(race.title).toBe("wordsmith");
  for (const path of [`/user/${username}`, "/account"]) {
    await page.goto(path);
    await expect(races(page)).toContainText("Wordsmith");
    await expect(races(page)).toContainText(`${race.rating} rating`);
    await expect(races(page)).toContainText(`${1250 - race.rating} points to Typemaster`);
    await expect(races(page).getByRole("term")).toHaveText(["place", "races", "wins"]);
    await expect(races(page).getByRole("definition")).toHaveText([`#${race.rank}`, "10", "10"]);
  }

  await page.setViewportSize({ width: 320, height: 740 });
  await expectNoSidewaysScroll(page);

  const hidden = await page.request.patch(`${API}/v1/me`, { data: { hiddenFromLeaderboards: true } });
  await expect(hidden).toBeOK();
  await page.goto(`/user/${username}`);
  await expect(races(page)).toContainText("Wordsmith");
  await expect(races(page).getByRole("definition")).toHaveText(["–", "10", "10"]);
});

test("the highest rank has nothing above it", async ({ page }) => {
  await signedInAccount(page);
  await page.route(/\/v1\/players\/[^/]+$/, async (route) => {
    const response = await route.fetch();
    const profile = await response.json();
    profile.race = {
      races: 212,
      wins: 121,
      rating: 1534,
      title: "god_of_typing",
      next: null,
      rank: 1,
    };
    await route.fulfill({ response, json: profile });
  });
  await page.goto("/account");
  await expect(races(page)).toContainText("God of Typing");
  await expect(races(page)).toContainText("the highest rank");
  await expect(races(page)).not.toContainText("points to");
});
