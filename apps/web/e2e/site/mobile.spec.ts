import { expect, test } from "@playwright/test";
import { API, createRoom, expectNoSidewaysScroll } from "../support/helpers";

test("asks for a keyboard on touch devices, and can be dismissed", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByTestId("keyboard-required")).toBeVisible();
  await page.getByRole("button", { name: "I have a keyboard" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
});

test("asks for a keyboard before a quick race too", async ({ page }) => {
  await page.goto("/race");
  await expect(page.getByTestId("keyboard-required")).toBeVisible();
  await page.getByRole("button", { name: "I have a keyboard" }).click();
  await expect(page.getByRole("button", { name: "Find a race" })).toBeVisible();
});

test("an invite opened on a phone says who sent it and what to do", async ({ page, browser }) => {
  const desktop = await browser.newContext({ isMobile: false, hasTouch: false });
  const host = await desktop.newPage();
  const link = await createRoom(host);
  const { nickname } = await (await host.request.get(`${API}/v1/me`)).json();

  await page.setViewportSize({ width: 360, height: 780 });
  await page.goto(link);
  const invite = page.getByTestId("keyboard-required");
  await expect(invite).toContainText(`${nickname} invited you to a race.`);
  await expect(invite).toContainText(link.replace("http://", ""));
  await expect(invite.getByRole("button", { name: "Copy link" })).toBeVisible();
  await expectNoSidewaysScroll(page);

  await invite.getByRole("button", { name: "I have a keyboard" }).click();
  await expect(page.getByTestId("members")).toBeVisible();
  await expect(page.getByText("6 places open")).toBeVisible();
  await expectNoSidewaysScroll(page);
  await desktop.close();
});

test("a room you just made on a phone doesn't say someone invited you", async ({ page }) => {
  await page.goto("/race/friend");
  await page.getByRole("button", { name: "I have a keyboard" }).click();
  await page.waitForURL(/\/room\//);
  const invite = page.getByTestId("keyboard-required");
  await expect(invite).toContainText("Races need a real keyboard.");
  await expect(invite).not.toContainText("invited");
});

test("the page fits a small phone screen without sideways scrolling", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 780 });
  await page.goto("/");
  await page.getByRole("button", { name: "I have a keyboard" }).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBe(0);
});
