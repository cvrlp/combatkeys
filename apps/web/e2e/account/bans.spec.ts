import { expect, test, type Page } from "@playwright/test";
import { runAdmin } from "../support/backend";
import {
  PASSWORD,
  createRoom,
  existingAccount,
  expectNoProfile,
  finishRace,
  firebaseUser,
  members,
  newEmail,
  newUsername,
  openRoom,
  signInAs,
  trySignIn,
  waitForStart,
} from "../support/helpers";

test.describe.configure({ mode: "parallel" });
test.setTimeout(120_000);

const BANNED = "This account has been banned.";

async function serverSaysBanned(page: Page, path: RegExp) {
  await page.route(path, (route) =>
    route.request().method() === "POST"
      ? route.fulfill({
          status: 403,
          headers: {
            "access-control-allow-origin": "http://localhost:3000",
            "access-control-allow-credentials": "true",
          },
          json: { code: "account_banned", message: "this account has been banned" },
        })
      : route.continue(),
  );
}

test("a ban ends the account's race, hides its profile and blocks its sign-in until it's lifted", async ({
  page: host,
  browser,
}) => {
  const { email, username } = await existingAccount();
  const account = await (await browser.newContext()).newPage();
  await signInAs(account, email);
  await openRoom(account, await createRoom(host));
  await expect(members(host)).toHaveCount(2);
  await host.getByTestId("start-race").click();
  await waitForStart(host, account);

  await runAdmin("ban", username);

  await expect(account.getByRole("alert").filter({ hasText: "You were signed out." })).toBeVisible();
  await finishRace(host);
  await expect(host.getByTestId("race-results").getByRole("row").nth(1)).toContainText("(you)");
  await expectNoProfile(account, username);
  const form = await trySignIn(account, email);
  await expect(form.getByRole("alert")).toHaveText(BANNED);

  await runAdmin("unban", username);

  await signInAs(account, email);
  await expect(account.getByTestId("profile-header")).toContainText(username);
  await account.context().close();
});

test("a ban our own server reports says so when signing in and when picking a username", async ({
  page,
}) => {
  await serverSaysBanned(page, /\/v1\/account$/);
  const email = newEmail();
  await firebaseUser(email);
  await trySignIn(page, email);
  const step = page.getByRole("region", { name: "choose a username" });
  await step.getByLabel("username").fill(newUsername());
  await expect(page.getByTestId("captcha")).toHaveAttribute("data-solved", "true", {
    timeout: 15_000,
  });
  await step.getByRole("button", { name: "Create account" }).click();
  await expect(step.getByRole("alert")).toHaveText(BANNED);

  await serverSaysBanned(page, /\/v1\/sign-in$/);
  const form = await trySignIn(page, email);
  await expect(form.getByRole("alert")).toHaveText(BANNED);
});

test("a ban says so in the settings too", async ({ page }) => {
  const { email, username } = await existingAccount();
  await signInAs(page, email);
  await page.goto("/account/settings");
  const everywhere = page.getByRole("region", { name: "sign out everywhere" });
  const button = everywhere.getByRole("button", { name: "Sign out everywhere" });
  const dialog = page.getByRole("dialog", { name: "sign in again" });
  const confirm = async () => {
    await dialog.getByLabel(/^password for /).fill(PASSWORD);
    await dialog.getByRole("button", { name: "Sign in", exact: true }).click();
  };
  await serverSaysBanned(page, /\/v1\/me\/sign-out-everywhere$/);
  await button.click();
  await confirm();
  await expect(everywhere.getByRole("alert")).toHaveText(BANNED);

  await runAdmin("ban", username);

  await button.click();
  await confirm();
  await expect(dialog.getByRole("alert")).toHaveText(BANNED);
});
