import { expect, test } from "@playwright/test";
import {
  existingAccount,
  expectNoSidewaysScroll,
  openTypingTest,
  signInAs,
} from "../support/helpers";

test("every page has a home link in the header and key hints in the footer", async ({ page }) => {
  await page.goto("/");
  const home = page.getByRole("banner").getByRole("link", { name: "combatkeys" });
  await expect(home).toHaveAttribute("href", "/");
  await expect(page.getByRole("contentinfo")).toContainText("esc");
  await expect(page.getByRole("contentinfo")).toContainText("new test");
});

test("the wordmark is light and the mark is small and level with the navbar icons", async ({
  page,
}) => {
  await page.goto("/");
  const banner = page.getByRole("banner");
  const home = banner.getByRole("link", { name: "combatkeys" });
  await expect(home).toHaveCSS("font-size", "26px");
  await expect(home).toHaveCSS("font-weight", "400");
  const mark = await home.locator("svg").boundingBox();
  const icon = await banner.locator("nav svg").first().boundingBox();
  if (!mark || !icon) throw new Error("no layout");
  expect(mark.width).toBe(30);
  expect(mark.height).toBe(16);
  expect(mark.y + mark.height / 2).toBe(icon.y + icon.height / 2);
});

test("the logo sits as far from the top as Monkeytype's", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.goto("/");
  const home = page.getByRole("banner").getByRole("link", { name: "combatkeys" });
  const mark = await home.locator("svg").boundingBox();
  if (!mark) throw new Error("no layout");
  expect(mark.y + mark.height / 2).toBe(50);
});

test("the page column is 1536px wide on a big screen", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.goto("/");
  const header = await page.locator("header").boundingBox();
  expect(header?.width).toBe(1536);
});

test("the leaderboards, a profile and the account page are as wide as the header", async ({
  page,
}) => {
  const { email, username } = await existingAccount();
  await signInAs(page, email);
  await page.setViewportSize({ width: 1920, height: 1080 });
  for (const path of ["/leaderboards", `/user/${username}`, "/account"]) {
    await page.goto(path);
    const content = page.getByRole("main").locator("> div");
    await expect(content).toBeVisible();
    expect((await content.boundingBox())?.width, path).toBe(1536 - 2 * 24);
  }
});

test("the passage sits a little above the middle of the screen", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  const { area } = await openTypingTest(page);
  const box = await area.boundingBox();
  if (!box) throw new Error("no layout");
  const middle = (box.y + box.height / 2) / 1080;
  expect(middle).toBeGreaterThan(0.42);
  expect(middle).toBeLessThan(0.48);
});

test("solo has no progress bar", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByTestId("typing-area")).toBeVisible();
  await expect(page.getByRole("progressbar")).toHaveCount(0);
});

test("the navbar icons are equally tall, level and spaced like Monkeytype's", async ({ page }) => {
  await page.goto("/");
  const banner = page.getByRole("banner");
  const icons = await banner.locator("nav svg").evaluateAll((svgs) =>
    svgs.map((icon) => {
      const shapes = [...icon.children].map((shape) => shape.getBoundingClientRect());
      const top = Math.min(...shapes.map((shape) => shape.top));
      const bottom = Math.max(...shapes.map((shape) => shape.bottom));
      const { left } = icon.getBoundingClientRect();
      return { left, height: bottom - top, middle: (top + bottom) / 2 };
    }),
  );
  const home = await banner.getByRole("link", { name: "combatkeys" }).boundingBox();
  if (!home) throw new Error("no layout");
  expect(icons).toHaveLength(4);
  icons.forEach((icon, i) => {
    expect(icon.height).toBeCloseTo(icons[0].height, 1);
    expect(icon.middle).toBeCloseTo(icons[0].middle, 1);
    expect(icon.left - (home.x + home.width)).toBeCloseTo(16 + 44 * i, 1);
  });
});

test("the navbar fits the narrowest window", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 780 });
  await page.goto("/");
  await expect(page.getByTestId("typing-area")).toBeVisible();
  await expectNoSidewaysScroll(page);
});

test("an address without a page says so in our own colors", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  const response = await page.goto("/no/such/page");
  expect(response?.status()).toBe(404);
  await expect(page.getByRole("heading")).toHaveText("There's no page at this address.");
  await expect(page.getByRole("link", { name: "Back to the typing test" })).toBeVisible();
  await expect(page.locator("body")).toHaveCSS("background-color", "rgb(12, 12, 12)");
});

for (const [path, title] of [
  ["/", "CombatKeys"],
  ["/race", "Quick race · CombatKeys"],
  ["/race/friend", "Race your friends · CombatKeys"],
]) {
  test(`the browser tab of ${path} says ${title}`, async ({ page }) => {
    await page.goto(path);
    await expect(page).toHaveTitle(title);
  });
}
