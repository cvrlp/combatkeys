import { expect, test, type Page } from "@playwright/test";
import { openTypingTest } from "../support/helpers";

const API = process.env.API_URL ?? "http://localhost:8080";

test.describe.configure({ mode: "parallel" });
test.setTimeout(120_000);

async function finishAndAnswer(page: Page, text: string, answer: "Yes" | "No") {
  await page.keyboard.type(text, { delay: 50 });
  await expect(page.getByTestId("ghost-consent")).toContainText(
    "Let your typing tests and races appear as anonymous ghosts for other players?",
  );
  await page.getByRole("button", { name: answer }).click();
}

test("the first finished test asks for ghost consent, then saves", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await finishAndAnswer(page, text, "No");
  await expect(page.getByTestId("save-status")).toHaveText("Saved");

  const me = await (await page.request.get(`${API}/v1/me`)).json();
  expect(me.ghostConsent).toBe(false);
  const { results } = await (await page.request.get(`${API}/v1/me/results`)).json();
  expect(results).toHaveLength(1);
  expect(results[0]).toMatchObject({
    textId: await area.getAttribute("data-text-id"),
    accuracy: 1,
    rulesVersion: 1,
  });
  await expect(page.getByTestId("result-wpm")).toHaveText(String(Math.round(results[0].wpm)));
});

test("consent is asked only once", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  await finishAndAnswer(page, text, "Yes");
  await expect(page.getByTestId("save-status")).toHaveText("Saved");

  await page.getByTestId("restart").click();
  await expect(area).not.toHaveAttribute("data-text", text);
  await expect(page.getByTestId("save-status")).toHaveCount(0);
  const next = await area.getAttribute("data-text");
  if (!next) throw new Error("typing area has no data-text");
  await page.keyboard.type(next, { delay: 50 });
  await expect(page.getByTestId("save-status")).toHaveText("Saved");
  await expect(page.getByTestId("ghost-consent")).toHaveCount(0);

  const { results } = await (await page.request.get(`${API}/v1/me/results`)).json();
  expect(results).toHaveLength(2);
});

test("a retried save doesn't duplicate the result", async ({ page }) => {
  await page.route(
    `${API}/v1/results`,
    async (route) => {
      await route.fetch();
      await route.abort();
    },
    { times: 1 },
  );
  const { text } = await openTypingTest(page);
  await finishAndAnswer(page, text, "No");
  await expect(page.getByTestId("save-status")).toHaveText("Couldn't save your result.");
  await page.getByRole("button", { name: "Retry" }).click();
  await expect(page.getByTestId("save-status")).toHaveText("Saved");

  const { results } = await (await page.request.get(`${API}/v1/me/results`)).json();
  expect(results).toHaveLength(1);
});

test("a visitor gets one guest as soon as the page loads", async ({ page }) => {
  let sessions = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url() === `${API}/v1/session`) sessions += 1;
  });
  const { text } = await openTypingTest(page);
  await expect.poll(() => sessions).toBe(1);
  await finishAndAnswer(page, text, "No");
  await expect(page.getByTestId("save-status")).toHaveText("Saved");
  expect(sessions).toBe(1);
});

test("coming back from a race room doesn't save the result again", async ({ page }) => {
  const { text } = await openTypingTest(page);
  await finishAndAnswer(page, text, "No");
  await expect(page.getByTestId("save-status")).toHaveText("Saved");

  await page.getByRole("button", { name: "Race a friend" }).click();
  await expect(page.getByTestId("members")).toBeVisible();
  let saves = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url() === `${API}/v1/results`) saves += 1;
  });
  await page.getByRole("banner").getByRole("link", { name: "combatkeys" }).click();
  await expect(page.getByTestId("instruments")).toBeVisible();
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
  expect(saves).toBe(0);
});
