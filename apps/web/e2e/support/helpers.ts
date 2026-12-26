import { randomUUID } from "node:crypto";
import { create, toBinary, type MessageInitShape } from "@bufbuild/protobuf";
import {
  expect,
  request,
  type APIRequestContext,
  type Locator,
  type Page,
  type WebSocketRoute,
} from "@playwright/test";
import { ServerMessageSchema } from "../../src/features/race/gen/combatkeys/race/v1/race_pb";

export const API = process.env.API_URL ?? "http://localhost:8080";
export const AUTH_EMULATOR = "http://127.0.0.1:9099";
export const MAILBOX = "http://127.0.0.1:8025";
export const PASSWORD = "Abcdef1!";
const DUMMY_CAPTCHA_TOKEN = "XXXX.DUMMY.TOKEN.XXXX";
const PERSON_GAPS_MS = [45, 80, 60, 120, 55, 95, 70];
const LONGEST_TEST_MS = 600_000;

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

export async function refuse(page: Page, path: string, code: string) {
  await page.route(`${API}${path}`, (route) =>
    route.fulfill({
      status: 503,
      headers: {
        "access-control-allow-origin": "http://localhost:3000",
        "access-control-allow-credentials": "true",
      },
      json: { code, message: "try again later" },
    }),
  );
}

export async function createRoom(page: Page) {
  await page.goto("/");
  await page.getByRole("link", { name: "Race a friend" }).click();
  await page.waitForURL(/\/room\/[2-9A-HJKMNP-Z]{6}$/);
  await enterRoom(page);
  return page.url();
}

export async function openRoom(page: Page, link: string) {
  await page.goto(link);
  await enterRoom(page);
}

async function enterRoom(page: Page) {
  await expect(page.getByTestId("members")).toBeVisible();
  await expect(page.getByTestId("race-room")).toHaveAttribute("data-connection", "open");
}

export function members(page: Page) {
  return page.getByTestId("members").getByRole("listitem").filter({ hasNotText: /^open$/ });
}

export function openPlaces(page: Page) {
  return page.getByTestId("members").getByRole("listitem").filter({ hasText: /^open$/ });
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

export function newEmail() {
  return `${randomUUID()}@example.com`;
}

export function newUsername() {
  return `u${randomUUID().replaceAll("-", "").slice(0, 12)}`;
}

export async function firebaseUser(email: string, password = PASSWORD): Promise<string> {
  const firebase = await request.newContext();
  const response = await firebase.post(
    `${AUTH_EMULATOR}/identitytoolkit.googleapis.com/v1/accounts:signUp?key=demo-key`,
    { data: { email, password, returnSecureToken: true } },
  );
  await expect(response).toBeOK();
  return (await response.json()).idToken;
}

export async function existingAccount() {
  const email = newEmail();
  const username = newUsername();
  const idToken = await firebaseUser(email);
  const browser = await request.newContext();
  await expect(await browser.post(`${API}/v1/session`)).toBeOK();
  const created = await browser.post(`${API}/v1/account`, {
    headers: { Authorization: `Bearer ${idToken}` },
    data: { username, captchaToken: DUMMY_CAPTCHA_TOKEN },
  });
  await expect(created).toBeOK();
  return { email, username, request: browser };
}

export async function guestTest(page: Page) {
  await expect(await page.request.post(`${API}/v1/session`)).toBeOK();
  const text = await (await page.request.get(`${API}/v1/texts/random`)).json();
  const events = [...text.body].map((key, i) => ({ key, t: i * 150 }));
  const saved = await page.request.post(`${API}/v1/results`, {
    headers: { "Idempotency-Key": randomUUID() },
    data: { textId: text.id, events },
  });
  await expect(saved).toBeOK();
  return saved.json();
}

export async function trySignIn(page: Page, email: string, password = PASSWORD) {
  await page.goto("/sign-in?next=/account");
  const form = page.getByRole("region", { name: "sign in" });
  await form.getByLabel("email").fill(email);
  await form.getByLabel("password", { exact: true }).fill(password);
  await form.getByRole("button", { name: "Sign in", exact: true }).click();
  return form;
}

export async function signInAs(page: Page, email: string, password = PASSWORD) {
  await trySignIn(page, email, password);
  await page.waitForURL("/account");
}

export async function expectNoProfile(page: Page, name: string) {
  await page.goto(`/user/${encodeURIComponent(name)}`);
  await expect(page.getByText("There's no profile with this name.")).toBeVisible();
}

function typedByAPerson(text: string, gaps: readonly number[]) {
  let t = 0;
  return [...text].map((key, i) => {
    if (i > 0) t += gaps[(i - 1) % gaps.length];
    return { key, t };
  });
}

async function saveEvents(browser: APIRequestContext, test: object, events: object[]) {
  const saved = await browser.post(`${API}/v1/results`, {
    headers: { "Idempotency-Key": randomUUID() },
    data: { ...test, events },
  });
  await expect(saved).toBeOK();
}

async function randomPassage(browser: APIRequestContext) {
  const text = await (await browser.get(`${API}/v1/texts/random`)).json();
  return { typed: text.body as string, test: { textId: text.id } };
}

export async function saveTest(
  browser: APIRequestContext,
  wordTest?: { mode: "time" | "words"; length: number },
  gaps: readonly number[] = PERSON_GAPS_MS,
) {
  if (!wordTest) {
    const { typed, test } = await randomPassage(browser);
    await saveEvents(browser, test, typedByAPerson(typed, gaps));
    return;
  }
  const words = await browser.get(`${API}/v1/words`, { params: wordTest });
  const { mode, length, seed, words: list } = await words.json();
  const limit = mode === "time" ? length * 1000 : Infinity;
  const events = typedByAPerson(list.join(" "), gaps).filter(({ t }) => t < limit);
  await saveEvents(browser, { wordTest: { mode, length, seed } }, events);
}

export async function typeForHalfAnHour(browser: APIRequestContext) {
  for (let typedMs = 0; typedMs < 30 * 60_000; typedMs += LONGEST_TEST_MS) {
    const { typed, test } = await randomPassage(browser);
    const last = typed.length - 1;
    const events = [...typed].map((key, i) => ({
      key,
      t: Math.round((i * LONGEST_TEST_MS) / last),
    }));
    await saveEvents(browser, test, events);
  }
}

export async function emailLinks(
  email: string,
  requestType: "PASSWORD_RESET" | "VERIFY_EMAIL" | "VERIFY_AND_CHANGE_EMAIL",
) {
  const emulator = await request.newContext();
  const response = await emulator.get(
    `${AUTH_EMULATOR}/emulator/v1/projects/demo-combatkeys/oobCodes`,
  );
  await expect(response).toBeOK();
  const { oobCodes } = await response.json();
  return oobCodes.filter(
    (code: { email: string; requestType: string }) =>
      code.email === email && code.requestType === requestType,
  );
}

interface Email {
  to: string;
  subject: string;
  text: string;
}

export async function emailsTo(address: string): Promise<Email[]> {
  const mailbox = await request.newContext();
  const emails: Email[] = await (await mailbox.get(`${MAILBOX}/messages`)).json();
  return emails.filter(({ to }) => to === address);
}

export async function onlyEmailTo(address: string) {
  await expect.poll(async () => (await emailsTo(address)).length).toBe(1);
  const [{ subject, text }] = await emailsTo(address);
  const link = /^http\S+$/m.exec(text)?.[0];
  if (!link) throw new Error("the email has no link");
  return { subject, link };
}

export async function waitForBotCheck(where: Page | Locator) {
  await expect(where.getByTestId("captcha")).toHaveAttribute("data-solved", "true", {
    timeout: 15_000,
  });
}

export function firebaseUsersStored(page: Page) {
  return page.evaluate(
    () =>
      new Promise<number>((resolve, reject) => {
        const opened = indexedDB.open("firebaseLocalStorageDb");
        opened.onerror = () => reject(opened.error);
        opened.onsuccess = () => {
          const db = opened.result;
          const keys = db
            .transaction("firebaseLocalStorage")
            .objectStore("firebaseLocalStorage")
            .getAllKeys();
          keys.onerror = () => reject(keys.error);
          keys.onsuccess = () => {
            db.close();
            const users = keys.result.filter((key) => String(key).startsWith("firebase:authUser"));
            resolve(users.length);
          };
        };
      }),
  );
}
