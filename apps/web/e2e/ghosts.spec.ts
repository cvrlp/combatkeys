import { expect, test, type Page } from "@playwright/test";
import {
  API,
  attribute,
  createRoom,
  expectNoSidewaysScroll,
  members,
  openRoom,
  seedRecordings,
  waitForStart,
} from "./helpers";

test.describe.configure({ mode: "parallel" });
test.setTimeout(120_000);

function ghostSwitch(page: Page) {
  return page.getByRole("switch", { name: "ghosts" });
}

function ghostMarks(page: Page) {
  return page.getByRole("progressbar", { name: /^\d+ WPM ghost's progress$/ });
}

async function finishRace(page: Page) {
  await waitForStart(page);
  await page.keyboard.type(await attribute(page, "data-text"), { delay: 50 });
  await expect(page.getByTestId("race-results")).toBeVisible();
}

test("ghosts race a lone host until they are switched off again", async ({ page }) => {
  await seedRecordings([45, 50, 55]);
  await createRoom(page);
  await expect(ghostSwitch(page)).not.toBeChecked();
  await ghostSwitch(page).click();
  await expect(ghostSwitch(page)).toBeChecked();
  await page.getByTestId("start-race").click();
  await waitForStart(page);
  await expect(page.getByTestId("race-place")).toHaveText("- / 4");
  await expect(ghostMarks(page)).toHaveCount(3);
  await expect(ghostMarks(page).filter({ hasText: /^\d+$/ })).not.toHaveCount(0);
  await expect(ghostMarks(page).first()).not.toHaveAttribute("aria-valuenow", "0");
  await finishRace(page);

  const rows = page.getByTestId("race-results").locator("tbody tr");
  await expect(rows).toHaveCount(4);
  await expect(rows.first()).toContainText("(you)");
  for (const i of [1, 2, 3]) {
    await expect(rows.nth(i).getByRole("cell").nth(1)).toHaveText("ghost");
    await expect(rows.nth(i).getByRole("cell").nth(2)).toContainText(/^\d+/);
  }
  const { results } = await (await page.request.get(`${API}/v1/me/results`)).json();
  expect(results).toMatchObject([{ mode: "race", vsGhosts: true }]);

  await expect(ghostSwitch(page)).toBeChecked();
  await page.getByTestId("rematch").click();
  await expect(ghostMarks(page)).toHaveCount(3);
  await finishRace(page);

  await ghostSwitch(page).click();
  await expect(ghostSwitch(page)).not.toBeChecked();
  await page.getByTestId("rematch").click();
  await waitForStart(page);
  await expect(page.getByTestId("race-place")).toHaveText("- / 1");
  await expect(ghostMarks(page)).toHaveCount(0);
});

test("only the host can switch ghosts on, and they fill the empty places", async ({
  page: host,
  browser,
}) => {
  await seedRecordings([45, 50, 55]);
  const guest = await (await browser.newContext()).newPage();
  await openRoom(guest, await createRoom(host));
  await expect(members(host)).toHaveCount(2);
  await expect(ghostSwitch(guest)).toHaveCount(0);
  await ghostSwitch(host).click();
  await host.getByTestId("start-race").click();

  await waitForStart(host, guest);
  for (const page of [host, guest]) {
    await expect(page.getByTestId("race-place")).toHaveText("- / 4");
    await expect(ghostMarks(page)).toHaveCount(2);
  }
});

test("ghosts fit a narrow window without sideways scrolling", async ({ page }) => {
  await seedRecordings([45, 50, 55]);
  await page.setViewportSize({ width: 360, height: 780 });
  await createRoom(page);
  await ghostSwitch(page).click();
  await expectNoSidewaysScroll(page);
  await page.getByTestId("start-race").click();
  await expect(ghostMarks(page)).toHaveCount(3);
  await expectNoSidewaysScroll(page);
  await finishRace(page);
  await expectNoSidewaysScroll(page);
});
