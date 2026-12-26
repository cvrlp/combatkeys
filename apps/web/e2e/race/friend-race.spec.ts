import { create, toBinary } from "@bufbuild/protobuf";
import { expect, test, type Page } from "@playwright/test";
import {
  ErrorCode,
  ServerMessageSchema,
} from "../../src/features/race/gen/combatkeys/race/v1/race_pb";
import {
  API,
  attribute,
  breakableConnection,
  createRoom,
  expectNoSidewaysScroll,
  finishRace,
  members,
  openPlaces,
  openRoom,
  openTypingTest,
  passage,
  pretendServer,
  refuse,
  waitForStart,
} from "../support/helpers";

const UPDATING = "The site is being updated. Try again in a minute.";
const ROOM = /\/room\/[2-9A-HJKMNP-Z]{6}$/;

test.describe.configure({ mode: "parallel" });
test.setTimeout(120_000);

async function nickname(page: Page): Promise<string> {
  return (await (await page.request.get(`${API}/v1/me`)).json()).nickname;
}

function nameBox(page: Page) {
  return page.getByRole("textbox", { name: "Your name" });
}

async function openNameBox(page: Page) {
  await page.getByTitle("Change your name").click();
  await expect(nameBox(page)).toBeFocused();
}

async function expectPencilBesideName(page: Page) {
  const button = page.getByTitle("Change your name");
  const widthsWherePencilDrops = await button.evaluate((element) => {
    const space = element.parentElement!;
    const pencil = element.querySelector("svg")!;
    const name = document.createRange();
    name.selectNodeContents(element.firstChild!);
    const dropped: number[] = [];
    for (let width = 60; width <= 200; width++) {
      space.style.width = `${width}px`;
      const lastLine = [...name.getClientRects()].at(-1)!;
      const { top, height } = pencil.getBoundingClientRect();
      const middle = top + height / 2;
      if (middle < lastLine.top || middle > lastLine.bottom) dropped.push(width);
    }
    space.style.width = "";
    return dropped;
  });
  expect(widthsWherePencilDrops).toEqual([]);
}

test("two guests race through a private link, even if one clock is 30 s fast", async ({
  page: host,
  browser,
}) => {
  const guest = await (await browser.newContext()).newPage();
  await guest.addInitScript(() => {
    const fast = performance.timeOrigin + 30_000;
    Object.defineProperty(performance, "timeOrigin", { value: fast });
  });
  const link = await createRoom(host);
  await expect(host.getByRole("link", { name: "Race a friend" })).not.toBeFocused();
  await expect(host.getByRole("heading", { name: "race your friends" })).toBeVisible();
  await expect(openPlaces(host)).toHaveCount(7);
  await openRoom(guest, link);
  await expect(members(host)).toHaveCount(2);
  await expect(members(guest)).toHaveCount(2);
  await expect(guest.getByTestId("start-race")).toHaveCount(0);
  await expect(openPlaces(host)).toHaveCount(6);
  await expectPencilBesideName(host);
  const hostName = await nickname(host);
  const guestName = await nickname(guest);
  await expect(members(host)).toHaveText([
    new RegExp(`^${hostName}.*you · host · guest$`),
    `${guestName}guest`,
  ]);
  await expect(members(guest)).toHaveText([
    `${hostName}host · guest`,
    new RegExp(`^${guestName}.*you · guest$`),
  ]);
  await expect(
    guest.getByRole("heading", { name: `${hostName} invited you to a race` }),
  ).toBeVisible();

  await host.getByTestId("start-race").click();
  await expect(guest.getByTestId("countdown")).toBeVisible();
  await expect(guest.getByRole("banner")).toBeHidden();
  await expect(guest.getByTestId("race-place")).toHaveCount(0);
  const text = await attribute(host, "data-text");
  const textId = await attribute(host, "data-text-id");
  expect(await attribute(guest, "data-text")).toBe(text);
  await expect(passage(host)).toHaveAttribute("data-ready", "false");
  await host.keyboard.type(text[0]);

  await waitForStart(host, guest);
  await expect(passage(host).locator("span").first()).toHaveAttribute("data-status", "current");
  await Promise.all([
    host.keyboard.type(text, { delay: 50 }).then(async () => {
      await expect(host.getByText("Waiting for the other racers")).toBeVisible();
      await expect(guest.getByRole("progressbar", { name: hostName })).toHaveAttribute(
        "aria-valuenow",
        "100",
      );
      await expect(host.getByTestId("race-place")).toHaveText("1 / 2");
      await expect(guest.getByTestId("race-place")).toHaveText("2 / 2");
    }),
    guest.keyboard.type(text, { delay: 100 }),
  ]);

  const nicknames = [];
  for (const page of [host, guest]) {
    await expect(page.getByTestId("race-results")).toBeVisible();
    await expect(page.getByRole("banner")).toBeVisible();
    nicknames.push(await nickname(page));
    const { results } = await (await page.request.get(`${API}/v1/me/results`)).json();
    expect(results).toHaveLength(1);
    expect(results[0]).toMatchObject({ mode: "race", textId, accuracy: 1 });
  }
  for (const page of [host, guest]) {
    const rows = page.getByTestId("race-results").getByRole("row");
    await expect(rows).toHaveCount(3);
    await expect(rows.nth(1)).toContainText(nicknames[0]);
    await expect(rows.nth(1).getByRole("cell").first()).toHaveText("1");
    await expect(rows.nth(2)).toContainText(nicknames[1]);
    await expect(rows.nth(2).getByRole("cell").first()).toHaveText("2");
  }

  for (const [page, name] of [[host, hostName], [guest, guestName]] as const) {
    const mine = page.getByTestId("race-results").getByRole("cell", { name: "(you)" });
    await expect(mine).toHaveText(`${name} (you)`);
  }

  await expect(guest.getByTestId("rematch")).toHaveCount(0);
  await host.getByTestId("rematch").click();
  for (const page of [host, guest]) {
    await expect(page.getByTestId("race-room")).toHaveAttribute("data-phase", "countdown");
    await expect(passage(page)).not.toHaveAttribute("data-text-id", textId);
    await expect(passage(page).locator("span").first()).toHaveAttribute("data-status", "current");
  }
});

test("a racer whose connection stalled still gets the new passage in a rematch", async ({
  page: host,
  browser,
}) => {
  const guest = await (await browser.newContext()).newPage();
  let stalled = false;
  let catchUp = () => {};
  await guest.routeWebSocket(/\/v1\/ws$/, (socket) => {
    const waiting: (string | Buffer)[] = [];
    socket.connectToServer().onMessage((message) => {
      if (stalled) waiting.push(message);
      else socket.send(message);
    });
    catchUp = () => waiting.splice(0).forEach((message) => socket.send(message));
  });
  await openRoom(guest, await createRoom(host));
  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
  const text = await attribute(host, "data-text");

  await Promise.all([
    host.keyboard.type(text, { delay: 50 }),
    guest.keyboard.type(text.slice(0, -1), { delay: 50 }),
  ]);
  stalled = true;
  await guest.keyboard.type(text.slice(-1));
  await host.getByTestId("rematch").click();
  await expect(host.getByTestId("countdown")).toBeVisible();
  stalled = false;
  catchUp();

  await expect(passage(guest)).toHaveAttribute("data-text", await attribute(host, "data-text"));
  await expect(passage(guest).locator("span").first()).toHaveAttribute("data-status", "current");
});

test("a new name shows for everyone, between races too, and is kept for the next room", async ({
  page: host,
  browser,
}) => {
  const guest = await (await browser.newContext()).newPage();
  const link = await createRoom(host);
  const randomName = await nickname(host);
  await openNameBox(host);
  await expect(nameBox(host)).toHaveValue(randomName);
  await host.keyboard.type("Typist_1");

  await openRoom(guest, link);
  await expect(members(host)).toHaveCount(2);
  await expect(nameBox(host)).toHaveValue("Typist_1");
  await host.keyboard.press("Enter");
  await expect(members(guest).first()).toHaveText("Typist_1host · guest");
  await expect(guest.getByText("Waiting for Typist_1 to start.")).toBeVisible();
  const renamed = host.getByRole("button", { name: "Typist_1", exact: true });
  await expect(renamed).toBeFocused();

  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
  await expect(guest.getByRole("progressbar", { name: "Typist_1" })).toBeVisible();
  const text = await attribute(host, "data-text");
  await Promise.all([
    host.keyboard.type(text, { delay: 50 }),
    guest.keyboard.type(text, { delay: 60 }),
  ]);
  const results = host.getByTestId("race-results");
  await expect(results).toContainText("Typist_1");
  await openNameBox(guest);
  await guest.keyboard.type("Rival-2");
  await guest.keyboard.press("Enter");
  await expect(results).toContainText("Rival-2");
  await expect(guest.getByTestId("race-results")).toContainText("Rival-2 (you)");

  await guest.close();
  await expect(results).not.toContainText("Rival-2");

  await host.goto("/");
  await host.getByRole("link", { name: "Race a friend" }).click();
  await expect(members(host)).toContainText("Typist_1");
});

test("on a small laptop, the pencil doesn't touch the next racer's long name", async ({
  page: host,
  browser,
}) => {
  await host.setViewportSize({ width: 1280, height: 720 });
  const guest = await (await browser.newContext()).newPage();
  await openRoom(guest, await createRoom(host));
  for (const [page, name] of [
    [host, "FearlessPaladin42"],
    [guest, "FearlessPaladin43"],
  ] as const) {
    await openNameBox(page);
    await page.keyboard.type(name);
    await page.keyboard.press("Enter");
    await expect(members(host)).toContainText([name]);
  }

  const pencil = (await host.getByTitle("Change your name").locator("svg").boundingBox())!;
  const nextName = await host.getByText("FearlessPaladin43").evaluate((element) => {
    const name = document.createRange();
    name.selectNodeContents(element.firstChild!);
    return name.getBoundingClientRect().left;
  });
  expect(pencil.x + pencil.width).toBeLessThan(nextName);
});

test("a name that isn't allowed stays in the box, and Esc brings the old one back", async ({
  page,
}) => {
  await createRoom(page);
  const oldName = await nickname(page);
  await openNameBox(page);
  await expect(nameBox(page)).toHaveAccessibleDescription("3–20 letters, numbers, _ or -");
  await expect(nameBox(page)).toHaveAttribute("aria-invalid", "false");

  await page.keyboard.type("no spaces");
  await page.keyboard.press("Enter");
  await expect(nameBox(page)).toHaveAttribute("aria-invalid", "true");
  await expect(nameBox(page)).toHaveAccessibleDescription(
    "Not allowed. Use 3–20 letters, numbers, _ or -",
  );
  await expect(nameBox(page)).toHaveValue("no spaces");
  await page.keyboard.press("Backspace");
  await expect(nameBox(page)).toHaveAttribute("aria-invalid", "false");

  await page.keyboard.press("Escape");
  await expect(nameBox(page)).toHaveCount(0);
  await expect(members(page)).toContainText(oldName);
  expect(await nickname(page)).toBe(oldName);

  await openNameBox(page);
  await expect(nameBox(page)).toHaveValue(oldName);
});

test("a name that can't be saved can be tried again", async ({ page }) => {
  await createRoom(page);
  let requests = 0;
  await page.route(`${API}/v1/me`, (route) => {
    requests++;
    return route.abort();
  });
  await openNameBox(page);
  await page.keyboard.press("Enter");
  await expect(nameBox(page)).toHaveCount(0);
  expect(requests).toBe(0);

  await openNameBox(page);
  await page.keyboard.type("Typist_1 ");
  await page.keyboard.press("Enter");
  await expect(nameBox(page)).toHaveAccessibleDescription("Couldn't save your name. Try again.");
  await expect(nameBox(page)).toHaveAttribute("aria-invalid", "true");
  await page.unroute(`${API}/v1/me`);
  await page.keyboard.press("Enter");
  await expect(members(page)).toContainText("Typist_1");
});

test("the invite link can be copied", async ({ page }) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const link = await createRoom(page);
  await expect(page.getByRole("main")).toContainText(`invite link${link.replace("http://", "")}`);
  await page.getByRole("button", { name: "Copy link" }).click();
  await expect(page.getByRole("button", { name: "Copied" })).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(link);
});

test("if the browser blocks copying, the link can be copied by hand", async ({ page }) => {
  await page.addInitScript(() => {
    navigator.clipboard.writeText = () => Promise.reject(new Error("blocked"));
  });
  const link = await createRoom(page);
  await expect(page.getByTestId("invite-link")).toHaveCount(0);
  await page.getByRole("button", { name: "Copy link" }).click();
  await expect(page.getByTestId("invite-link")).toHaveValue(link);
  expect(await page.evaluate(() => window.getSelection()?.toString())).toBe(link);
});

test("the ghost question waits until after a race, and comes back until it's answered", async ({
  page,
}) => {
  const question = page.getByTestId("ghost-consent");
  const answer = async () => (await (await page.request.get(`${API}/v1/me`)).json()).ghostConsent;
  await createRoom(page);
  await expect(question).toHaveCount(0);
  await page.getByTestId("start-race").click();
  await finishRace(page);
  await expect(question).toContainText("Can other people race against your ghost?");

  await page.getByTestId("rematch").click();
  await waitForStart(page);
  await expect(question).toHaveCount(0);
  await finishRace(page);
  expect(await answer()).toBeNull();

  await page.route(`${API}/v1/me`, (route) => route.abort());
  await question.getByRole("button", { name: "No" }).click();
  await expect(page.getByText("Couldn't save your answer. Try again.")).toBeVisible();
  await page.unroute(`${API}/v1/me`);
  await question.getByRole("button", { name: "No" }).click();
  await expect(question).toHaveCount(0);
  expect(await answer()).toBe(false);
});

test("a lowercase link opens the room", async ({ page: host, browser }) => {
  const guest = await (await browser.newContext()).newPage();
  const link = new URL(await createRoom(host));
  await openRoom(guest, link.pathname.toLowerCase());
  await expect(members(guest)).toHaveCount(2);
});

test("an unknown room shows not found", async ({ page }) => {
  await page.goto("/room/ZZZZZZ");
  await expect(page.getByText("This race room doesn't exist or has closed.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Back to the typing test" })).toHaveAttribute(
    "href",
    "/",
  );
});

test("leaving the page leaves the room, and going back rejoins it", async ({
  page: host,
  browser,
}) => {
  const guest = await (await browser.newContext()).newPage();
  await openRoom(guest, await createRoom(host));
  await expect(members(host)).toHaveCount(2);

  await guest.getByRole("banner").getByRole("link", { name: "combatkeys" }).click();
  await expect(members(host)).toHaveCount(1);
  await guest.goBack();
  await expect(members(guest)).toHaveCount(2);
  await expect(members(host)).toHaveCount(2);
});

test("someone who joins during a race waits for the next one", async ({ page: host, browser }) => {
  const guest = await (await browser.newContext()).newPage();
  const link = await createRoom(host);
  await host.getByTestId("start-race").click();
  await expect(host.getByTestId("countdown")).toBeVisible();

  await guest.goto(link);
  await expect(guest.getByText("A race is in progress. You'll join the next one.")).toBeVisible();
  await waitForStart(host);
  await host.keyboard.type(await attribute(host, "data-text"), { delay: 50 });

  const rows = guest.getByTestId("race-results").locator("tbody tr");
  await expect(rows).toHaveCount(2);
  await expect(rows.nth(0)).toContainText(await nickname(host));
  await expect(rows.nth(1).getByRole("cell")).toHaveText([
    "",
    `${await nickname(guest)} (you)`,
    "",
    "",
  ]);
  await expect(guest.getByTestId("room-code")).toHaveText(link.slice(-6));
  await expect(host.getByTestId("room-code")).toHaveCount(0);
  await expect(host.getByTestId("ghost-consent")).toBeVisible();
  await expect(guest.getByTestId("ghost-consent")).toHaveCount(0);
});

test("someone who doesn't finish is listed last, without numbers", async ({ page: host, browser }) => {
  const guest = await (await browser.newContext()).newPage();
  await openRoom(guest, await createRoom(host));
  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
  await guest.mouse.move(100, 400);
  await guest.mouse.move(120, 420);
  await guest.getByRole("banner").getByRole("link", { name: "combatkeys" }).click();
  await host.keyboard.type(await attribute(host, "data-text"), { delay: 50 });

  const rows = host.getByTestId("race-results").locator("tbody tr");
  await expect(rows.nth(1).getByRole("cell")).toHaveText(["DNF", await nickname(guest), "", ""]);
});

test("someone who stops typing doesn't hold up the others", async ({ page: host, browser }) => {
  const guest = await (await browser.newContext()).newPage();
  await openRoom(guest, await createRoom(host));
  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
  await guest.keyboard.type(await attribute(guest, "data-text"), { delay: 50 });
  await expect(guest.getByText("Waiting for the other racers")).toBeVisible();

  const results = guest.getByTestId("race-results").locator("tbody tr");
  await expect(results).toHaveCount(2, { timeout: 35_000 });
  await expect(results.nth(0)).toContainText("(you)");
  await expect(results.nth(1)).toContainText("DNF");
  await expect(host.getByRole("alert").getByText("You didn't type for 30 seconds")).toBeVisible();
});

test("the race fits a narrow window without sideways scrolling", async ({ page: host, browser }) => {
  const narrow = { width: 360, height: 780 };
  const guest = await (await browser.newContext({ viewport: narrow })).newPage();
  await host.setViewportSize(narrow);
  await openRoom(guest, await createRoom(host));
  await expect(members(host)).toHaveCount(2);
  await openNameBox(host);
  await host.keyboard.type("W".repeat(25));
  await expectNoSidewaysScroll(host, guest);
  await host.keyboard.press("Enter");
  await expect(members(guest).first()).toContainText("W".repeat(20));
  await expectNoSidewaysScroll(host, guest);
  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
  await expectNoSidewaysScroll(host, guest);
  const text = await attribute(host, "data-text");
  await Promise.all([
    host.keyboard.type(text, { delay: 50 }),
    guest.keyboard.type(text, { delay: 60 }),
  ]);
  await expect(host.getByTestId("race-results")).toBeVisible();
  await expect(guest.getByTestId("race-results")).toBeVisible();
  await expectNoSidewaysScroll(host, guest);
});

test("a new room is on screen before its live connection is up", async ({ page }) => {
  await page.routeWebSocket(/\/v1\/ws$/, () => {});
  await openTypingTest(page);
  await page.getByRole("link", { name: "Race a friend" }).click();
  await expect(page).toHaveURL(ROOM);

  await expect(page.getByRole("heading", { name: "race your friends" })).toBeVisible();
  await expect(members(page)).toHaveText(
    [new RegExp(`^${await nickname(page)}.*you · host · guest$`)],
    { timeout: 2000 },
  );
  await expect(openPlaces(page)).toHaveCount(7);
  await expect(page.getByText(new URL(page.url()).pathname)).toBeVisible();
  await expect(page.getByRole("button", { name: "Copy link" })).toBeVisible();
});

test("starting a race while the room still connects starts it once it can", async ({ page }) => {
  let connect = () => {};
  const allowed = new Promise<void>((resolve) => (connect = resolve));
  await page.routeWebSocket(/\/v1\/ws$/, async (socket) => {
    await allowed;
    socket.connectToServer();
  });
  await openTypingTest(page);
  await page.getByRole("link", { name: "Race a friend" }).click();
  await page.getByTestId("start-race").click({ timeout: 2000 });
  await expect(page.getByTestId("start-race")).toBeVisible();
  connect();
  await expect(page.getByTestId("countdown")).toBeVisible();
});

test("the second click of a double click on Race a friend doesn't make another room", async ({
  page,
}) => {
  let made = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url().endsWith("/v1/rooms")) made++;
  });
  await openTypingTest(page);
  await page.addStyleTag({ content: ":root { --fade: 3s !important }" });
  const friend = page.getByRole("link", { name: "Race a friend" });
  await friend.click();
  await expect(page).toHaveURL(ROOM);
  const link = page.url();
  made = 0;
  await friend.dispatchEvent("click", { detail: 2 });
  await page.waitForTimeout(8000);

  await expect(page).toHaveURL(link);
  await expect(page.getByText(new URL(link).pathname)).toBeVisible();
  await expect(members(page)).toHaveCount(1);
  expect(made).toBe(0);
});

test("Back and Forward return to the same room, and asking again makes a new one", async ({
  page,
}) => {
  const link = await createRoom(page);
  await page.getByRole("banner").getByRole("link", { name: "Typing test" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
  await page.goBack();
  await expect(page).toHaveURL(link);
  await expect(members(page)).toHaveCount(1);

  await page.goBack();
  await expect(page).toHaveURL("/");
  await page.goForward();
  await expect(page).toHaveURL(link);
  await expect(members(page)).toHaveCount(1);

  await page.getByRole("banner").getByRole("link", { name: "Race a friend" }).click();
  await expect(page).not.toHaveURL(link);
  await expect(page).toHaveURL(ROOM);
  await expect(members(page)).toHaveCount(1);

  await page.goBack();
  await expect(page).toHaveURL(link);
  await expect(members(page)).toHaveCount(1);
});

test("a room that has closed says so when Back returns to it", async ({ page }) => {
  const link = await createRoom(page);
  await page.getByRole("banner").getByRole("link", { name: "Leaderboards" }).click();
  await expect(page.getByRole("heading", { name: "leaderboards" })).toBeVisible();
  const gone = create(ServerMessageSchema, {
    body: { case: "error", value: { code: ErrorCode.ROOM_NOT_FOUND } },
  });
  await page.routeWebSocket(/\/v1\/ws$/, (socket) => {
    socket.onMessage(() => socket.send(Buffer.from(toBinary(ServerMessageSchema, gone))));
  });
  await page.goBack();
  await expect(page).toHaveURL(link);
  await expect(page.getByText("This race room doesn't exist or has closed.")).toBeVisible();
});

test("opening the room in a second tab closes the first", async ({ page }) => {
  const link = await createRoom(page);
  const second = await page.context().newPage();
  await second.goto(link);
  await expect(members(second)).toHaveCount(1);
  await expect(page.getByText("You opened this room in another tab.")).toBeVisible();
  await expect(page.getByTestId("members")).toHaveCount(0);
});

test("a connection that stays lost says how to rejoin", async ({ page }) => {
  const line = await breakableConnection(page);
  await page.clock.install();
  await createRoom(page);
  line.cut();
  await expect(page.getByText("Connection lost. Reconnecting...")).toBeVisible();
  await page.clock.fastForward(30_000);
  await expect(page.getByText("Connection lost. Reload the page to rejoin.")).toBeVisible();
});

for (const { when, code, text } of [
  { when: "without a connection", code: null, text: "Couldn't create a room." },
  { when: "on a full server", code: "server_full", text: "Couldn't create a room." },
  { when: "during an update", code: "server_restarting", text: UPDATING },
]) {
  test(`a room that can't be created ${when} says so, and Try again creates one`, async ({
    page,
  }) => {
    if (code) await refuse(page, "/v1/rooms", code);
    else await page.route(`${API}/v1/rooms`, (route) => route.abort());
    await page.goto("/");
    await page.getByRole("link", { name: "Race a friend" }).click();
    await expect(page.getByRole("main").getByRole("alert")).toHaveText(text);
    await expect(page.getByTestId("typing-area")).toBeHidden();
    await expect(page.getByRole("banner").getByRole("alert")).toHaveCount(0);

    await page.unroute(`${API}/v1/rooms`);
    await page.getByRole("button", { name: "Try again" }).click();
    await page.waitForURL(ROOM);
    await page.goBack();
    await expect(page).toHaveURL("/");
  });
}

test("asking for a room again later doesn't show the old problem", async ({ page }) => {
  await refuse(page, "/v1/rooms", "server_full");
  await page.goto("/");
  const friend = page.getByRole("link", { name: "Race a friend" });
  const alert = page.getByRole("main").getByRole("alert");
  await friend.click();
  await expect(alert).toHaveText("Couldn't create a room.");
  await page.getByRole("banner").getByRole("link", { name: "Typing test" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();

  await page.unroute(`${API}/v1/rooms`);
  await refuse(page, "/v1/rooms", "server_restarting");
  await friend.click();
  await expect(alert).toHaveText(UPDATING);
});

test("the Esc hint is only shown where Esc works", async ({ page }) => {
  await createRoom(page);
  await expect(page.getByRole("contentinfo")).not.toContainText("esc");
});

test("an update closes a room that isn't racing, for good", async ({ page }) => {
  const send = await pretendServer(page);
  let sockets = 0;
  page.on("websocket", () => sockets++);
  await createRoom(page);
  const opened = sockets;
  send({ case: "error", value: { code: ErrorCode.RESTARTING } });
  await expect(page.getByRole("main").getByRole("alert")).toHaveText(UPDATING);
  await page.waitForTimeout(2000);
  expect(sockets).toBe(opened);
});

for (const { when, code, text } of [
  { when: "an update", code: ErrorCode.RESTARTING, text: UPDATING },
  { when: "a room that's gone", code: ErrorCode.ROOM_NOT_FOUND, text: "This room has closed." },
]) {
  test(`${when} after a race keeps the standings on screen`, async ({ page }) => {
    const send = await pretendServer(page);
    await createRoom(page);
    await page.getByTestId("start-race").click();
    await finishRace(page);
    send({ case: "error", value: { code } });
    await expect(page.getByRole("main").getByRole("alert")).toHaveText(text);
    await expect(page.getByTestId("race-results")).toBeVisible();
    for (const name of ["Rematch", "Copy link"]) {
      await expect(page.getByRole("button", { name })).toHaveCount(0);
    }
  });
}
