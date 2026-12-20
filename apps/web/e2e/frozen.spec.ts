import { fromBinary } from "@bufbuild/protobuf";
import { expect, test, type Page } from "@playwright/test";
import { ClientMessageSchema } from "../src/race/gen/combatkeys/race/v1/race_pb";
import { attribute, createRoom, openRoom, openTypingTest, waitForStart } from "./helpers";

test.describe.configure({ mode: "parallel" });
test.setTimeout(120_000);

const KEY_GAP_MS = 100;

async function typeWhileFrozen(page: Page, keys: string, frozenMs: number) {
  const frozen = page.evaluate((ms) => {
    const end = performance.now() + ms;
    while (performance.now() < end);
  }, frozenMs);
  const presses: Promise<void>[] = [];
  for (const key of keys) {
    await page.waitForTimeout(KEY_GAP_MS);
    presses.push(page.keyboard.press(key));
  }
  await Promise.all([frozen, ...presses]);
}

function expectRealGaps(times: number[]) {
  for (let i = 1; i < times.length; i++) {
    expect(times[i] - times[i - 1]).toBeGreaterThan(KEY_GAP_MS / 2);
  }
}

test("keys typed while the page is frozen keep their real times", async ({ page }) => {
  const { text } = await openTypingTest(page, "words-10");
  await page.keyboard.type(text.slice(0, 5), { delay: 50 });
  await typeWhileFrozen(page, text.slice(5, 11), 1000);
  const saving = page.waitForRequest(
    (request) => request.url().endsWith("/v1/results") && request.method() === "POST",
  );
  await page.keyboard.type(text.slice(11), { delay: 50 });

  const { events } = (await saving).postDataJSON();
  expect(events.map(({ key }: { key: string }) => key).join("")).toBe(text);
  expectRealGaps(events.slice(5, 11).map(({ t }: { t: number }) => t));
  await expect(page.getByTestId("save-status")).toHaveText("Saved");
});

test("a race keeps the real times too, and a long freeze on the last key still counts as a finish", async ({
  page: host,
  browser,
}) => {
  const sent: { key: string; t: number }[] = [];
  host.on("websocket", (socket) => {
    if (!socket.url().endsWith("/v1/ws")) return;
    socket.on("framesent", ({ payload }) => {
      const { body } = fromBinary(ClientMessageSchema, Buffer.from(payload));
      if (body.case === "keystrokeBatch") sent.push(...body.value.keystrokes);
    });
  });
  const guest = await (await browser.newContext()).newPage();
  await openRoom(guest, await createRoom(host));
  await host.getByTestId("start-race").click();
  await waitForStart(host, guest);
  const text = await attribute(host, "data-text");

  await host.keyboard.type(text.slice(0, 5), { delay: 50 });
  await typeWhileFrozen(host, text.slice(5, 11), 900);
  await Promise.all([
    host.keyboard.type(text.slice(11, -1), { delay: 50 }),
    guest.keyboard.type(text, { delay: 50 }),
  ]);
  await typeWhileFrozen(host, text.slice(-1), 3500);

  const results = host.getByTestId("race-results");
  await expect(results).toBeVisible();
  await expect(results.getByRole("row", { name: "(you)" }).getByRole("cell").first()).toHaveText(
    "2",
  );
  expect(sent.map(({ key }) => key).join("")).toBe(text);
  expectRealGaps(sent.slice(5, 11).map(({ t }) => t));
  await guest.context().close();
});
