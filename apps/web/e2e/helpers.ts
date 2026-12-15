import { create, toBinary, type MessageInitShape } from "@bufbuild/protobuf";
import { expect, request, type Page, type WebSocketRoute } from "@playwright/test";
import { ServerMessageSchema } from "../src/race/gen/combatkeys/race/v1/race_pb";

export const API = process.env.API_URL ?? "http://localhost:8080";

export async function openTypingTest(page: Page, mode = "passage") {
  await page.context().addCookies([{ name: "mode", value: mode, domain: "localhost", path: "/" }]);
  await page.goto("/");
  const area = page.getByTestId("typing-area");
  await expect(area).toHaveAttribute("data-ready", "true");
  const text = await area.getAttribute("data-text");
  if (!text) throw new Error("typing area has no data-text");
  return { area, text };
}

export async function breakableConnection(page: Page) {
  let online = true;
  let open: { sides: WebSocketRoute[]; frozen: boolean }[] = [];

  await page.routeWebSocket(/\/v1\/ws$/, (socket) => {
    if (!online) {
      void socket.close();
      return;
    }
    const server = socket.connectToServer();
    const connection = { sides: [socket, server], frozen: false };
    socket.onMessage((message) => {
      if (!connection.frozen) server.send(message);
    });
    server.onMessage((message) => {
      if (!connection.frozen) socket.send(message);
    });
    open.push(connection);
  });

  return {
    cut: () => {
      online = false;
      for (const { sides } of open) for (const side of sides) void side.close();
      open = [];
    },
    restore: () => {
      online = true;
    },
    freeze: () => {
      for (const connection of open) connection.frozen = true;
    },
  };
}

export type ServerBody = MessageInitShape<typeof ServerMessageSchema>["body"];

export async function pretendServer(page: Page) {
  let send: (data: Buffer) => void = () => {};
  await page.routeWebSocket(/\/v1\/ws$/, (socket) => {
    socket.connectToServer();
    send = (data) => socket.send(data);
  });
  return (body: ServerBody) => {
    const message = create(ServerMessageSchema, { body });
    send(Buffer.from(toBinary(ServerMessageSchema, message)));
  };
}

export async function createRoom(page: Page) {
  await page.goto("/");
  await page.getByRole("button", { name: "Race a friend" }).click();
  await page.waitForURL(/\/r\/[2-9A-HJKMNP-Z]{6}$/);
  await enterRoom(page);
  return page.url();
}

export async function openRoom(page: Page, link: string) {
  await page.goto(link);
  await enterRoom(page);
}

export async function agreeToGhosts(page: Page) {
  await page.getByTestId("ghost-consent").getByRole("button", { name: "Yes" }).click();
}

async function enterRoom(page: Page) {
  await agreeToGhosts(page);
  await expect(page.getByTestId("members")).toBeVisible();
}

export function members(page: Page) {
  return page.getByTestId("members").locator("tbody tr");
}

export function passage(page: Page) {
  return page.getByTestId("race-room").getByTestId("typing-area");
}

export async function waitForStart(...pages: Page[]) {
  for (const page of pages) {
    await expect(page.getByTestId("race-room")).toHaveAttribute("data-phase", "racing", {
      timeout: 15_000,
    });
    await expect(passage(page)).toHaveAttribute("data-ready", "true");
  }
}

export async function finishRace(page: Page) {
  await waitForStart(page);
  await page.keyboard.type(await attribute(page, "data-text"), { delay: 50 });
  await expect(page.getByTestId("race-results")).toBeVisible();
}

export function ghostMarks(page: Page) {
  return page.getByRole("progressbar", { name: /^\d+ WPM ghost's progress$/ });
}

export async function expectNoSidewaysScroll(...pages: Page[]) {
  for (const page of pages) {
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBe(0);
  }
}

export async function attribute(page: Page, name: string) {
  const value = await passage(page).getAttribute(name);
  if (!value) throw new Error(`the passage has no ${name}`);
  return value;
}

export async function seedRecordings(wpms: readonly number[]) {
  const reader = await request.newContext();
  const randomText = `${API}/v1/texts/random`;
  const first = await (await reader.get(randomText)).json();
  const second = await (await reader.get(randomText, { params: { exclude: first.id } })).json();

  for (const wpm of wpms) {
    const guest = await request.newContext();
    await expect(await guest.post(`${API}/v1/session`)).toBeOK();
    await expect(await guest.patch(`${API}/v1/me`, { data: { ghostConsent: true } })).toBeOK();
    for (const { id, body } of [first, second]) {
      const events = [...body].map((key, i) => ({ key, t: Math.round((i * 12_000) / wpm) }));
      const saved = await guest.post(`${API}/v1/results`, {
        headers: { "Idempotency-Key": id },
        data: { textId: id, events },
      });
      await expect(saved).toBeOK();
    }
  }
}
