import { create, toBinary } from "@bufbuild/protobuf";
import { expect, test, type Browser, type Page } from "@playwright/test";
import {
  ErrorCode,
  ServerMessageSchema,
} from "../../src/features/race/gen/combatkeys/race/v1/race_pb";
import {
  agreeToGhosts,
  API,
  attribute,
  breakableConnection,
  createRoom,
  members,
  openRoom,
  passage,
  waitForStart,
} from "../support/helpers";

test.describe.configure({ mode: "parallel" });
test.setTimeout(120_000);

async function nickname(page: Page): Promise<string> {
  return (await (await page.request.get(`${API}/v1/me`)).json()).nickname;
}

function reconnecting(page: Page) {
  return page.getByText("Connection lost. Reconnecting...");
}

async function enterRoomTogether(host: Page, browser: Browser) {
  const guest = await (await browser.newContext()).newPage();
  const line = await breakableConnection(guest);
  await openRoom(guest, await createRoom(host));
  await expect(members(host)).toHaveCount(2);
  return { guest, line };
}

async function startRace(host: Page, browser: Browser) {
  const { guest, line } = await enterRoomTogether(host, browser);
  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
  return { guest, line, text: await attribute(host, "data-text") };
}

async function typeTogether(pages: Page[], text: string) {
  await Promise.all(pages.map((page) => page.keyboard.type(text, { delay: 50 })));
}

async function standings(page: Page) {
  const rows = page.getByTestId("race-results").locator("tbody tr");
  await expect(rows).toHaveCount(2, { timeout: 30_000 });
  return (await rows.allInnerTexts()).map((row) => row.replace("(you)", "").replace(/\s+/g, " "));
}

async function watchTypedLength(page: Page) {
  await page.evaluate(() => {
    const lengths: number[] = [];
    Object.assign(window, { lengths });
    const look = () => {
      const area = document.querySelector("[data-testid=race-room] [data-testid=typing-area]");
      if (area) lengths.push(area.querySelectorAll("[data-status=correct]").length);
      requestAnimationFrame(look);
    };
    look();
  });
  return () => page.evaluate(() => (window as unknown as { lengths: number[] }).lengths);
}

test("a racer who loses the connection types on and gets their place back", async ({
  page: host,
  browser,
}) => {
  const { guest, line, text } = await startRace(host, browser);
  const typedLengths = await watchTypedLength(guest);

  await Promise.all([
    host.keyboard.type(text, { delay: 60 }),
    (async () => {
      await guest.keyboard.type(text.slice(0, 20), { delay: 50 });
      line.cut();
      await guest.keyboard.type(text.slice(20, 50), { delay: 70 });
      await expect(reconnecting(guest)).toBeVisible();
      line.restore();
      await guest.keyboard.type(text.slice(50), { delay: 70 });
    })(),
  ]);

  const shown = await standings(host);
  expect(await standings(guest)).toEqual(shown);
  expect(shown.join()).not.toContain("DNF");
  const lengths = await typedLengths();
  expect(lengths).toEqual(lengths.toSorted((a, b) => a - b));
  expect(lengths.at(-1)).toBe(text.length);
});

test("a finish typed while away counts from the return", async ({ page: host, browser }) => {
  const { guest, line, text } = await startRace(host, browser);
  const start = Date.now();
  await typeTogether([host, guest], text.slice(0, -1));
  line.cut();
  await guest.keyboard.type(text.slice(-1));
  const typedAfter = Date.now() - start;
  await expect(passage(guest).locator("[data-status=correct]")).toHaveCount(text.length);
  await expect(reconnecting(guest)).toBeVisible();
  await expect(guest.getByText("Waiting for the other racers")).toHaveCount(0);
  await guest.waitForTimeout(4000);
  line.restore();
  await expect(guest.getByText("Waiting for the other racers")).toBeVisible();
  await host.keyboard.type(text.slice(-1));

  expect((await standings(guest)).join()).not.toContain("DNF");
  const { results } = await (await guest.request.get(`${API}/v1/me/results`)).json();
  expect(results[0].durationMs).toBeGreaterThan(typedAfter + 4000);
  expect(results[0].durationMs).toBeLessThan(typedAfter + 10_000);
});

test("a connection that dies silently is noticed", async ({ page: host, browser }) => {
  const { guest, line, text } = await startRace(host, browser);
  await typeTogether([host, guest], text.slice(0, -10));
  line.freeze();
  const mark = host.getByRole("progressbar", { name: await nickname(guest) });
  await guest.keyboard.type(text.slice(-10), { delay: 50 });
  await expect(mark).not.toHaveAttribute("aria-valuenow", "100");
  await expect(mark).toHaveAttribute("aria-valuenow", "100", { timeout: 15_000 });
  await host.keyboard.type(text.slice(-10), { delay: 50 });

  expect((await standings(guest)).join()).not.toContain("DNF");
});

test("only a longer break shows a message, and nothing moves", async ({ page: host, browser }) => {
  const { guest, line, text } = await startRace(host, browser);
  await guest.keyboard.type(text.slice(0, 10), { delay: 50 });
  const before = await passage(guest).boundingBox();
  await guest.evaluate(() => {
    const look = () => {
      const message = [...document.querySelectorAll("[data-testid=race-room] p")].find((p) =>
        p.textContent?.startsWith("Connection lost"),
      );
      const seen = message ? Number(getComputedStyle(message).opacity) : 0;
      const { mostSeen = 0 } = window as { mostSeen?: number };
      Object.assign(window, { mostSeen: Math.max(mostSeen, seen) });
      requestAnimationFrame(look);
    };
    look();
  });
  const mostSeen = () => guest.evaluate(() => (window as unknown as { mostSeen: number }).mostSeen);

  line.cut();
  line.restore();
  await guest.keyboard.type(text.slice(10, 40), { delay: 50 });
  await expect(reconnecting(guest)).toHaveCount(0);
  expect(await mostSeen()).toBe(0);
  await expect(guest.getByRole("progressbar").first()).toBeVisible();

  line.cut();
  await expect.poll(mostSeen).toBe(1);
  expect(await passage(guest).boundingBox()).toEqual(before);
  line.restore();
  await expect(reconnecting(guest)).toHaveCount(0);
  expect(await passage(guest).boundingBox()).toEqual(before);
});

test("someone who was away too long sees why they're last", async ({ page: host, browser }) => {
  const { guest, line, text } = await startRace(host, browser);
  line.cut();
  await host.keyboard.type(text, { delay: 50 });
  const shown = await standings(host);
  expect(shown[1]).toContain("DNF");
  line.restore();

  await expect(
    guest.getByText("You were away for more than 15 seconds, so this race doesn't count for you."),
  ).toBeVisible();
  expect(await standings(guest)).toEqual(shown);
});

test("someone who comes back during the rematch waits for the next race", async ({
  page: host,
  browser,
}) => {
  const { guest, line, text } = await startRace(host, browser);
  line.cut();
  await host.keyboard.type(text, { delay: 50 });
  await standings(host);
  await host.getByTestId("rematch").click();
  line.restore();

  await expect(guest.getByText("A race is in progress. You'll join the next one.")).toBeVisible();
  await expect(passage(guest)).toHaveCount(0);
  await waitForStart(host);
  await host.keyboard.type(await attribute(host, "data-text"), { delay: 50 });
  const rows = guest.getByTestId("race-results").locator("tbody tr");
  await expect(rows).toHaveCount(2);
  await expect(rows.nth(1)).toContainText("(you)");
  await expect(rows.nth(1).getByRole("cell").first()).toHaveText("");
});

test("the host stays the host after a break in the lobby", async ({ page: guest, browser }) => {
  const host = await (await browser.newContext()).newPage();
  const line = await breakableConnection(host);
  await openRoom(guest, await createRoom(host));
  await expect(members(host)).toHaveCount(2);
  const name = await nickname(host);

  line.cut();
  await expect(members(guest)).toHaveCount(1);
  await expect(reconnecting(host)).toBeVisible();
  line.restore();
  for (const page of [host, guest]) {
    await expect(members(page)).toHaveCount(2);
    await expect(members(page).filter({ hasText: "host" })).toContainText(name);
  }
  await expect(reconnecting(host)).toHaveCount(0);
  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
});

test("reloading the page keeps your place and your letters", async ({ page: host, browser }) => {
  const { guest, text } = await startRace(host, browser);
  const typed = passage(guest).locator("[data-status=correct]");
  await typeTogether([host, guest], text.slice(0, 30));
  await expect(typed).toHaveCount(30);
  await guest.waitForTimeout(300);
  await guest.reload();
  await waitForStart(guest);
  await expect(passage(guest)).toHaveAttribute("data-text", text);
  await expect(typed).toHaveCount(30);

  await guest.keyboard.type(text.slice(30), { delay: 50 });
  await expect(guest.getByText("Waiting for the other racers")).toBeVisible();
  await guest.reload();
  await expect(guest.getByText("Waiting for the other racers")).toBeVisible();
  await expect(typed).toHaveCount(text.length);
  await host.keyboard.type(text.slice(30), { delay: 50 });

  const shown = await standings(guest);
  expect(await standings(host)).toEqual(shown);
  expect(shown.join()).not.toContain("DNF");
  expect(shown[0]).toContain(await nickname(guest));
});

test("a clock that steps back doesn't cost you the race", async ({ page: host, browser }) => {
  const { guest, text } = await startRace(host, browser);
  await guest.keyboard.type(text.slice(0, 30), { delay: 50 });
  await guest.evaluate(() => {
    const now = performance.now.bind(performance);
    performance.now = () => now() - 1000;
  });
  await guest.keyboard.type(text.slice(30, 60), { delay: 50 });

  const mark = host.getByRole("progressbar", { name: await nickname(guest) });
  const progress = String(Math.round((60 / text.length) * 100));
  await expect(mark).toHaveAttribute("aria-valuenow", progress);
  await expect(guest.getByRole("main").getByRole("alert")).toHaveCount(0);
});

test("a page from before an update asks for a reload", async ({ page }) => {
  const outdated = create(ServerMessageSchema, {
    body: { case: "error", value: { code: ErrorCode.UNSUPPORTED_PROTOCOL } },
  });
  await page.routeWebSocket(/\/v1\/ws$/, (socket) => {
    socket.onMessage(() => socket.send(Buffer.from(toBinary(ServerMessageSchema, outdated))));
  });
  const message = page.getByText("The site has been updated. Reload the page to race.");
  await page.goto("/race");
  await page.getByRole("button", { name: "Find a race" }).click();
  await agreeToGhosts(page);
  await expect(message).toBeVisible();

  await page.goto("/");
  await page.getByRole("button", { name: "Race a friend" }).click();
  await page.waitForURL(/\/room\//);
  await expect(message).toBeVisible();
});
