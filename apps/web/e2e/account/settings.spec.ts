import { expect, test, type Page } from "@playwright/test";
import {
  API,
  PASSWORD,
  emailLinks,
  existingAccount,
  newEmail,
  newUsername,
  saveTest,
  signInAs,
  trySignIn,
} from "../support/helpers";

test.describe.configure({ mode: "parallel" });

const NEW_PASSWORD = "Ghijkl2?";

function header(page: Page) {
  return page.getByRole("banner");
}

function section(page: Page, name: string) {
  return page.getByRole("region", { name, exact: true });
}

async function accountInBrowser(page: Page) {
  const account = await existingAccount();
  await signInAs(page, account.email);
  return account;
}

async function confirmSignIn(page: Page, password = PASSWORD) {
  const dialog = page.getByRole("dialog", { name: "sign in again" });
  await expect(dialog).toContainText("For your safety, sign in again to do this.");
  await dialog.getByLabel(/^password for /).fill(password);
  await dialog.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(dialog).toHaveCount(0);
}

test("a rename works once, then waits 30 days", async ({ page }) => {
  await accountInBrowser(page);
  await page.goto("/account/settings");
  const name = section(page, "name");
  const renamed = newUsername();

  await name.getByLabel("username").fill(renamed);
  await name.getByRole("button", { name: "Save" }).click();

  await expect(header(page).getByRole("link", { name: renamed })).toBeVisible();
  await expect(name).toContainText(/You can change your name again on \d{1,2} [A-Z][a-z]+ \d{4}\./);
  await expect(name.getByLabel("username")).toBeDisabled();
  await expect(name.getByRole("button", { name: "Save" })).toBeDisabled();
  const again = await page.request.patch(`${API}/v1/me`, { data: { nickname: newUsername() } });
  expect(again.status()).toBe(409);
  expect((await again.json()).code).toBe("name_change_too_soon");
});

test("a guest is sent to sign in, and the history shows only the chosen test", async ({ page }) => {
  await page.goto("/account/settings");
  await page.waitForURL(/\/sign-in\?next=%2Faccount%2Fsettings$/);
  await accountInBrowser(page);
  for (let i = 0; i < 20; i++) await saveTest(page.request);
  await saveTest(page.request, { mode: "words", length: 10 });
  await saveTest(page.request, { mode: "words", length: 25 });

  await page.goto("/account");
  await expect(page.getByTestId("profile-header")).toContainText("22");
  const best = section(page, "best results");
  await expect(best.getByRole("row", { name: /^words 10 \d+/ })).toBeVisible();
  await expect(best.getByRole("row", { name: /^words 25 \d+/ })).toBeVisible();
  await expect(best.getByRole("row", { name: "time 15 –" })).toBeVisible();
  await expect(best.getByRole("row", { name: "words 50 –" })).toBeVisible();

  const history = section(page, "history");
  const rows = history.locator("tbody tr");
  const loadMore = history.getByRole("button", { name: "Load more" });
  await expect(rows).toHaveCount(20);
  await expect(history.getByRole("columnheader")).toHaveText([
    "wpm",
    "raw",
    "accuracy",
    "consistency",
    "test",
    "time",
    "date",
  ]);
  await expect(rows.first().getByRole("cell").nth(3)).toHaveText(/^\d+%$/);
  await loadMore.click();
  await expect(rows).toHaveCount(22);
  await expect(loadMore).toHaveCount(0);

  await history.getByRole("button", { name: "10 words" }).click();
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText("words 10");
  await history.getByRole("button", { name: "passages", exact: true }).click();
  await expect(rows).toHaveCount(20);
  await expect(rows.filter({ hasText: "words" })).toHaveCount(0);
  await expect(loadMore).toHaveCount(0);
  await history.getByRole("button", { name: "15 seconds" }).click();
  await expect(rows).toHaveCount(0);
  await expect(history).toContainText("No results yet.");
});

test("changing the password asks for a fresh sign-in when Firebase wants one, and the new password works", async ({
  page,
}) => {
  const { email, username } = await accountInBrowser(page);
  await page.goto("/account/settings");
  let refused = false;
  await page.route(/accounts:update/, async (route) => {
    if (refused || route.request().method() !== "POST") return route.continue();
    refused = true;
    await route.fulfill({
      status: 400,
      headers: { "access-control-allow-origin": "*" },
      json: { error: { code: 400, message: "CREDENTIAL_TOO_OLD_LOGIN_AGAIN" } },
    });
  });

  const password = section(page, "password");
  await password.getByRole("button", { name: "Change password" }).click();
  await password.getByLabel("new password", { exact: true }).fill(NEW_PASSWORD);
  await password.getByLabel("new password again").fill(NEW_PASSWORD);
  await password.getByRole("button", { name: "Save password" }).click();
  await confirmSignIn(page);
  await expect(password).toContainText("Password saved.");
  expect(refused).toBe(true);

  const newAddress = newEmail();
  const emailSection = section(page, "email");
  await emailSection.getByRole("button", { name: "Change email" }).click();
  await emailSection.getByLabel("new email").fill(newAddress);
  await emailSection.getByRole("button", { name: "Send link" }).click();
  await expect(emailSection).toContainText(`A link is on its way to ${newAddress}.`);
  await expect
    .poll(async () =>
      (await emailLinks(email, "VERIFY_AND_CHANGE_EMAIL")).map(
        (code: { newEmail: string }) => code.newEmail,
      ),
    )
    .toEqual([newAddress]);

  await page.goto("/account");
  await page.getByRole("button", { name: "Sign out" }).click();
  await page.waitForURL("/");
  await expect(header(page).getByRole("link", { name: "Sign in" })).toBeVisible();
  const form = await trySignIn(page, email, PASSWORD);
  await expect(form.getByRole("alert")).toHaveText("Wrong email or password.");
  await signInAs(page, email, NEW_PASSWORD);
  await expect(header(page).getByRole("link", { name: username })).toBeVisible();
});

test("signing out everywhere turns another browser into a guest once it reloads", async ({
  page,
  browser,
}) => {
  const { email, username } = await accountInBrowser(page);
  const other = await (await browser.newContext()).newPage();
  await signInAs(other, email);
  await expect(header(other).getByRole("link", { name: username })).toBeVisible();

  await page.goto("/account/settings");
  await section(page, "sign out everywhere")
    .getByRole("button", { name: "Sign out everywhere" })
    .click();
  await confirmSignIn(page);

  await page.waitForURL("/");
  await expect(header(page).getByRole("link", { name: "Sign in" })).toBeVisible();
  await expect(header(other).getByRole("link", { name: username })).toBeVisible();
  await other.reload();
  await expect(header(other).getByRole("link", { name: "Sign in" })).toBeVisible();
  await other.context().close();
  await signInAs(page, email);
  await expect(header(page).getByRole("link", { name: username })).toBeVisible();
});

test("deleting the account asks first, then for a fresh sign-in, and the email is gone after", async ({
  page,
}) => {
  const { email } = await accountInBrowser(page);
  await page.goto("/account/settings");
  const danger = section(page, "delete account");

  await danger.getByRole("button", { name: "Delete account" }).click();
  await expect(danger).toContainText(
    "Delete your account and everything in it? This can't be undone.",
  );
  await danger.getByRole("button", { name: "Cancel" }).click();
  await danger.getByRole("button", { name: "Delete account" }).click();
  await danger.getByRole("button", { name: "Delete", exact: true }).click();
  await confirmSignIn(page);

  await page.waitForURL("/");
  await expect(header(page).getByRole("link", { name: "Sign in" })).toBeVisible();
  const form = await trySignIn(page, email, PASSWORD);
  await expect(form.getByRole("alert")).toHaveText("Wrong email or password.");
});

test("the profile boxes stay locked until the saved details arrive", async ({ page }) => {
  await accountInBrowser(page);
  let release = () => {};
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route(/\/v1\/players\/[^/]+$/, async (route) => {
    await held;
    await route.continue();
  });
  await page.goto("/account/settings");
  const profile = section(page, "profile");
  for (const label of ["bio", "github username", "x username", "website"]) {
    await expect(profile.getByLabel(label)).toBeDisabled();
  }
  await expect(profile.getByRole("button", { name: "Save profile" })).toBeDisabled();

  release();
  await expect(profile.getByLabel("bio")).toBeEnabled();
  await expect(profile.getByLabel("website")).toBeEnabled();
});

test("a bio and links show on the account page, a blocked word is refused, and an empty box clears its link", async ({
  page,
}) => {
  await accountInBrowser(page);
  await page.goto("/account/settings");
  const profile = section(page, "profile");
  const bio = profile.getByLabel("bio");
  const save = profile.getByRole("button", { name: "Save profile" });

  await bio.fill("Fast as arse.");
  await save.click();
  await expect(bio).toHaveAccessibleDescription(/^Your bio has a word that isn't allowed\./);

  await bio.fill("Typing since the lab.\nAlways up for a race.");
  await expect(profile).toContainText("43 / 250");
  await profile.getByLabel("github username").fill("@mightystriker");
  await profile.getByLabel("website").fill("https://mightystriker.dev/about");
  await save.click();
  await expect(profile.getByRole("status")).toHaveText("Profile saved.");
  await expect(bio).toHaveAccessibleDescription(/^43 \/ 250$/);
  await expect(profile.getByLabel("github username")).toHaveValue("mightystriker");

  await page.goto("/account");
  const about = page.getByTestId("profile-header");
  await expect(about).toContainText("Typing since the lab.");
  await expect(about.getByRole("link", { name: "github.com/mightystriker" })).toHaveAttribute(
    "href",
    "https://github.com/mightystriker",
  );
  const website = about.getByRole("link", { name: "mightystriker.dev/about" });
  await expect(website).toHaveAttribute("href", "https://mightystriker.dev/about");
  await expect(website).toHaveAttribute("rel", "nofollow ugc noopener");

  await page.goto("/account/settings");
  await expect(profile.getByLabel("website")).toHaveValue("https://mightystriker.dev/about");
  await profile.getByLabel("website").fill("");
  await save.click();
  await expect(profile.getByRole("status")).toHaveText("Profile saved.");
  await page.goto("/account");
  await expect(about.getByRole("link", { name: "github.com/mightystriker" })).toBeVisible();
  await expect(about.getByRole("link", { name: "mightystriker.dev/about" })).toHaveCount(0);
});

test("hiding from the leaderboards is remembered, and says so when it can't be saved", async ({
  page,
}) => {
  await accountInBrowser(page);
  await page.goto("/account/settings");
  const leaderboards = section(page, "leaderboards");
  const hide = leaderboards.getByRole("switch", { name: "Hide me from leaderboards" });
  await expect(hide).toHaveAccessibleDescription("Your profile and results stay visible.");
  await expect(hide).not.toBeChecked();

  await hide.click();
  await expect(hide).toBeChecked();
  await page.reload();
  await expect(hide).toBeChecked();

  await page.route(/\/v1\/me$/, (route) =>
    route.request().method() === "PATCH" ? route.abort() : route.continue(),
  );
  await hide.click();
  await expect(leaderboards.getByRole("alert")).toHaveText("Couldn't save. Try again.");
  await expect(hide).toBeChecked();
  await page.unroute(/\/v1\/me$/);

  await hide.click();
  await expect(hide).not.toBeChecked();
  await expect(leaderboards.getByRole("alert")).toHaveCount(0);
  await page.reload();
  await expect(hide).not.toBeChecked();
});

test("the leaderboards switch ignores clicks while it's saving", async ({ page }) => {
  await accountInBrowser(page);
  await page.goto("/account/settings");
  let release = () => {};
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  let saves = 0;
  await page.route(/\/v1\/me$/, async (route) => {
    if (route.request().method() === "PATCH") {
      saves += 1;
      await held;
    }
    await route.continue();
  });
  const hide = page.getByRole("switch", { name: "Hide me from leaderboards" });

  await hide.click();
  await hide.click({ force: true });
  release();

  await expect(hide).toBeChecked();
  expect(saves).toBe(1);
});

test.describe(() => {
  test.describe.configure({ retries: 2 });

  test("the account page asks to verify the email, and the last sign-in method can't be removed", async ({
    page,
  }) => {
    const { email } = await accountInBrowser(page);
    await expect(page.getByText("Check your inbox to verify your email.")).toBeVisible();
    await page.getByRole("button", { name: "Send again" }).click();
    await expect.poll(async () => (await emailLinks(email, "VERIFY_EMAIL")).length).toBe(1);

    await page.goto("/account/settings");
    const methods = section(page, "sign-in methods");
    const method = (name: string) => methods.getByRole("group", { name, exact: true });
    await expect(method("Password")).toContainText("set");
    await expect(method("Password").getByRole("button", { name: "Remove" })).toBeDisabled();

    const opened = page.waitForEvent("popup");
    await method("Google").getByRole("button", { name: "Add" }).click();
    const popup = await opened;
    await expect(popup.getByText("Sign-in with Google.com")).toBeVisible();
    await popup.getByRole("button", { name: "Add new account" }).click();
    await popup.locator("#email-input").fill(newEmail());
    await popup.getByRole("button", { name: "Sign in with Google.com" }).click();
    await expect(method("Google").getByRole("button", { name: "Remove" })).toBeEnabled();

    await method("Password").getByRole("button", { name: "Remove" }).click();
    await expect(method("Password").getByRole("button", { name: "Add" })).toBeVisible();
    await expect(method("Google").getByRole("button", { name: "Remove" })).toBeDisabled();
    await expect(section(page, "email").getByRole("button", { name: "Change email" })).toHaveCount(0);
    await expect(section(page, "password")).toHaveCount(0);
  });
});
