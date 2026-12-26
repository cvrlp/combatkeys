import { expect, test, type Page } from "@playwright/test";
import { runTestRaces } from "../support/backend";
import { existingAccount, expectNoSidewaysScroll, signInAs } from "../support/helpers";

const RANKS = [
  "God of Typing1500 and up",
  "Typemaster1250–1499",
  "Wordsmith1050–1249",
  "Typist900–1049",
  "Keystarterunder 900",
];

function label(page: Page) {
  return page.getByRole("button", { name: "all ranks" });
}

function box(page: Page) {
  return page.getByTestId("rank-info");
}

function rank(page: Page, name: string) {
  return box(page).getByRole("listitem").filter({ hasText: name });
}

test("a guest sees every rank and how to get one by hovering", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.goto("/race");
  await expect(page.getByRole("region", { name: "races" })).toContainText("no rank yet");
  await expect(box(page)).toBeHidden();

  await label(page).hover();
  await expect(box(page)).toBeInViewport({ ratio: 1 });
  await expect(box(page).getByRole("list").first().getByRole("listitem")).toHaveText(RANKS);
  await expect(box(page).getByRole("list").last().getByRole("listitem")).toHaveText([
    "Create an account.",
    "Do 10 quick races against other accounts.",
    "Your rank shows. Beat others to climb.",
  ]);
  await expect(box(page)).toContainText("Everyone starts at 1000.");
  await expect(box(page)).toContainText("Ghosts, guests and friend races don't count.");
  await expect(box(page).locator("[aria-current]")).toHaveCount(0);
  await expectNoSidewaysScroll(page);

  const from = await label(page).boundingBox();
  const to = await rank(page, "Typemaster").boundingBox();
  if (!from || !to) throw new Error("the label or the rank has no place on the page");
  await page.mouse.move(from.x + 10, to.y, { steps: 40 });
  await expect(box(page)).toBeVisible();
  await page.getByRole("heading", { name: "quick race" }).hover();
  await expect(box(page)).toBeHidden();
});

test("the ranks fit beside the page's edge at every width", async ({ page }) => {
  for (const width of [320, 640, 768, 1024]) {
    await page.setViewportSize({ width, height: 900 });
    for (const path of ["/race", "/leaderboards?mode=races"]) {
      await page.goto(path);
      await label(page).click();
      await expect(box(page)).toBeInViewport({ ratio: 1 });
      await expectNoSidewaysScroll(page);
    }
  }
});

test("a click keeps the ranks open until the next click elsewhere", async ({ page }) => {
  await page.goto("/race");
  await label(page).click();
  await page.getByRole("heading", { name: "quick race" }).hover();
  await expect(box(page)).toBeVisible();
  await box(page).getByText("Everyone starts at 1000.").click();
  await expect(box(page)).toBeVisible();
  await page.getByRole("heading", { name: "quick race" }).click();
  await expect(box(page)).toBeHidden();
});

test("the ranks open and close with the keyboard", async ({ page }) => {
  await page.goto("/race");
  await label(page).focus();
  await expect(label(page)).toHaveAttribute("aria-expanded", "false");
  await page.keyboard.press("Enter");
  await expect(label(page)).toHaveAttribute("aria-expanded", "true");
  await expect(box(page)).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(box(page)).toBeHidden();
  await expect(label(page)).toBeFocused();

  await page.keyboard.press("Enter");
  await expect(box(page)).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(box(page)).toBeHidden();
});

test("on a phone, a tap opens the ranks in view and another closes them", async ({
  browser,
  baseURL,
}) => {
  const phone = await browser.newContext({
    baseURL,
    viewport: { width: 360, height: 740 },
    hasTouch: true,
    isMobile: true,
  });
  const page = await phone.newPage();
  for (const path of ["/race", "/leaderboards?mode=races"]) {
    await page.goto(path);
    if (path === "/race") await page.getByRole("button", { name: "I have a keyboard" }).tap();
    await label(page).tap();
    await expect(box(page)).toBeInViewport({ ratio: 1 });
    await expectNoSidewaysScroll(page);
    await label(page).tap();
    await expect(box(page)).toBeHidden();
  }
  await phone.close();
});

test("a ranked account sees its own rank marked", async ({ page }) => {
  const [winner, loser] = [await existingAccount(), await existingAccount()];
  await runTestRaces(10, winner.username, loser.username);
  await signInAs(page, winner.email);

  for (const path of ["/race", "/account"]) {
    await page.goto(path);
    await expect(page.getByRole("region", { name: "races" })).toContainText("Wordsmith");
    await label(page).hover();
    await expect(box(page).locator("[aria-current]")).toHaveText("Wordsmith(you)1050–1249");
  }

  await page.goto(`/user/${loser.username}`);
  await label(page).hover();
  await expect(box(page).locator("[aria-current]")).toHaveCount(1);
  await expect(box(page)).not.toContainText("(you)");
});

test("the race leaderboard explains the ranks; the test leaderboards don't", async ({ page }) => {
  await page.goto("/leaderboards?mode=races");
  await label(page).hover();
  await expect(box(page).getByRole("list").first().getByRole("listitem")).toHaveText(RANKS);

  for (const width of [360, 768, 1280]) {
    await page.setViewportSize({ width, height: 740 });
    await page.goto("/leaderboards?mode=races");
    await expect(label(page)).toBeVisible();
    const picker = page.getByRole("link", { name: "rating" });
    const before = await picker.boundingBox();
    await page.getByRole("link", { name: "15 seconds" }).click();
    await expect(label(page)).toHaveCount(0);
    expect((await picker.boundingBox())?.y).toBe(before?.y);
  }
});
