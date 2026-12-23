import { fromBinary } from "@bufbuild/protobuf";
import { expect, test } from "@playwright/test";
import { ClientMessageSchema } from "../../src/features/race/gen/combatkeys/race/v1/race_pb";
import { expectRealGaps, typeWhileFrozen } from "../support/frozen";
import { attribute, createRoom, openRoom, waitForStart } from "../support/helpers";

test.setTimeout(120_000);

test("a race keeps the real times of a frozen page, and a long freeze on the last key still counts as a finish", async ({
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
