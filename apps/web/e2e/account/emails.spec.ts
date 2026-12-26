import { expect, test, type Page } from "@playwright/test";
import {
  API,
  AUTH_EMULATOR,
  PASSWORD,
  emailLinks,
  emailsTo,
  existingAccount,
  newEmail,
  newUsername,
  onlyEmailTo,
  refuse,
  signInAs,
  trySignIn,
  waitForBotCheck,
} from "../support/helpers";

test.describe.configure({ mode: "parallel" });

const NEW_PASSWORD = "Zyxwvu9?";
const DEAD_LINK = "this link doesn't work";

function heading(page: Page) {
  return page.getByRole("main").getByRole("heading", { level: 1 });
}

async function isVerified(page: Page, email: string) {
  const found = await page.request.post(
    `${AUTH_EMULATOR}/identitytoolkit.googleapis.com/v1/projects/demo-combatkeys/accounts:lookup`,
    { headers: { Authorization: "Bearer owner" }, data: { email: [email] } },
  );
  await expect(found).toBeOK();
  return (await found.json()).users[0].emailVerified === true;
}

async function askForReset(page: Page, email: string) {
  await page.goto("/sign-in");
  await page.getByRole("button", { name: "forgot password?" }).click();
  const reset = page.getByRole("region", { name: "reset password" });
  await reset.getByLabel("email").fill(email);
  await waitForBotCheck(reset);
  await reset.getByRole("button", { name: "Send reset link" }).click();
  return reset;
}

async function askForEmailChange(page: Page, email: string) {
  await page.goto("/account/settings");
  const settings = page.getByRole("region", { name: "email", exact: true });
  await settings.getByRole("button", { name: "Change email" }).click();
  await settings.getByLabel("new email").fill(email);
  await settings.getByRole("button", { name: "Send link" }).click();
  return settings;
}

test("signing up sends an email whose button confirms the address", async ({ page }) => {
  const email = newEmail();
  await page.goto("/sign-in");
  const form = page.getByRole("region", { name: "create account" });
  await form.getByLabel("username").fill(newUsername());
  await form.getByLabel("email", { exact: true }).fill(email);
  await form.getByLabel("email again").fill(email);
  await form.getByLabel("password", { exact: true }).fill(PASSWORD);
  await form.getByLabel("password again").fill(PASSWORD);
  await waitForBotCheck(form);
  await form.getByRole("button", { name: "Create account" }).click();
  await page.waitForURL("/");

  const { subject, link } = await onlyEmailTo(email);
  expect(subject).toBe("Confirm your email for CombatKeys");
  expect(await isVerified(page, email)).toBe(false);
  await page.goto(link);

  await expect(heading(page)).toHaveText("email confirmed");
  await expect(page.getByRole("main")).toContainText(email);
  expect(await isVerified(page, email)).toBe(true);
  await page.getByRole("link", { name: "Go to your account" }).click();
  await page.waitForURL("/account");
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  await expect(page.getByText("Check your inbox to verify your email.")).toHaveCount(0);

  await page.goto(link);
  await expect(heading(page)).toHaveText(DEAD_LINK);
});

test("a forgotten password can be replaced through the email", async ({ page }) => {
  const { email } = await existingAccount();
  const reset = await askForReset(page, email);
  await expect(reset.getByRole("status")).toHaveText(
    "If an account uses that email, a reset link is on its way.",
  );
  const { subject, link } = await onlyEmailTo(email);
  expect(subject).toBe("Reset your CombatKeys password");

  await page.goto(link);
  await expect(heading(page)).toHaveText("choose a new password");
  await expect(page.getByRole("main")).toContainText(email);
  const password = page.getByLabel("new password", { exact: true });
  const again = page.getByLabel("new password again");
  const save = page.getByRole("button", { name: "Save password" });
  await password.fill("weak");
  await again.fill("weak");
  await save.click();
  await expect(password).toHaveAttribute("aria-invalid", "true");
  await password.fill(NEW_PASSWORD);
  await again.fill(NEW_PASSWORD);
  await save.click();
  await expect(heading(page)).toHaveText("password saved");
  await page.getByRole("link", { name: "Sign in" }).last().click();
  await page.waitForURL("/sign-in");

  const form = await trySignIn(page, email, PASSWORD);
  await expect(form.getByRole("alert")).toHaveText("Wrong email or password.");
  await signInAs(page, email, NEW_PASSWORD);

  await page.goto(link);
  await expect(heading(page)).toHaveText(DEAD_LINK);
});

test("an address without an account gets no reset email, and the page says the same", async ({
  page,
}) => {
  const email = newEmail();
  const reset = await askForReset(page, email);
  await expect(reset.getByRole("status")).toHaveText(
    "If an account uses that email, a reset link is on its way.",
  );
  expect(await emailsTo(email)).toEqual([]);
});

test("the email changes once the link in the new inbox is opened", async ({ page }) => {
  const { email } = await existingAccount();
  await signInAs(page, email);
  const newAddress = newEmail();
  const settings = await askForEmailChange(page, newAddress);
  await expect(settings).toContainText(`A link is on its way to ${newAddress}.`);
  const { subject, link } = await onlyEmailTo(newAddress);
  expect(subject).toBe("Confirm your new email for CombatKeys");
  expect(await emailsTo(email)).toEqual([]);

  await page.goto(link);
  await expect(heading(page)).toHaveText("email changed");
  await expect(page.getByRole("main")).toContainText(`Sign in with ${newAddress} from now on.`);
  await page.getByRole("link", { name: "Go to your account" }).click();
  await page.waitForURL("/account");
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  await expect(page.getByText("Check your inbox to verify your email.")).toHaveCount(0);

  await page.getByRole("button", { name: "Sign out" }).click();
  await page.waitForURL("/");
  await signInAs(page, newAddress);
});

test("an email that belongs to someone else is refused", async ({ page }) => {
  const { email } = await existingAccount();
  const { email: taken } = await existingAccount();
  await signInAs(page, email);
  const settings = await askForEmailChange(page, taken);
  await expect(settings.getByRole("alert")).toHaveText("This email already has an account.");
});

test("Firebase sends its own email when our server can't", async ({ page }) => {
  const { email } = await existingAccount();
  await refuse(page, "/v1/password-reset", "email_unavailable");
  await refuse(page, "/v1/me/verification-email", "email_unavailable");
  await refuse(page, "/v1/me/email-change", "email_unavailable");

  const reset = await askForReset(page, email);
  await expect(reset.getByRole("status")).toHaveText(
    "If an account uses that email, a reset link is on its way.",
  );
  await expect.poll(async () => (await emailLinks(email, "PASSWORD_RESET")).length).toBe(1);

  await signInAs(page, email);
  await page.getByRole("button", { name: "Send again" }).click();
  await expect(page.getByText("Sent. Check your inbox.")).toBeVisible();
  await expect.poll(async () => (await emailLinks(email, "VERIFY_EMAIL")).length).toBe(1);

  const settings = await askForEmailChange(page, newEmail());
  await expect(settings).toContainText("A link is on its way to");
  await expect
    .poll(async () => (await emailLinks(email, "VERIFY_AND_CHANGE_EMAIL")).length)
    .toBe(1);
  expect(await emailsTo(email)).toEqual([]);
});

test("asking too often says when to try again, without Firebase's email", async ({ page }) => {
  const { email } = await existingAccount();
  await page.route(`${API}/v1/password-reset`, (route) =>
    route.fulfill({
      status: 429,
      headers: {
        "access-control-allow-origin": "http://localhost:3000",
        "access-control-allow-credentials": "true",
      },
      json: { code: "too_many_requests", message: "wait" },
    }),
  );
  const reset = await askForReset(page, email);
  await expect(reset.getByRole("alert")).toHaveText("Too many emails. Try again in 10 minutes.");
  expect(await emailLinks(email, "PASSWORD_RESET")).toEqual([]);
});

test("a broken link says so", async ({ page }) => {
  for (const [query, way, target] of [
    ["", "Go to your account", "/account"],
    ["?mode=verifyEmail&oobCode=made-up", "Go to your account", "/account"],
    ["?mode=verifyAndChangeEmail&oobCode=made-up", "Go to your account", "/account"],
    ["?mode=resetPassword&oobCode=made-up", "Go to sign in", "/sign-in"],
    ["?mode=something&oobCode=made-up", "Go to your account", "/account"],
  ]) {
    await page.goto(`/account/email${query}`);
    await expect(heading(page)).toHaveText(DEAD_LINK);
    await expect(page.getByRole("link", { name: way })).toHaveAttribute("href", target);
  }
});

test("a link that can't be checked right now can be tried again", async ({ page }) => {
  const { email } = await existingAccount();
  await askForReset(page, email);
  const { link } = await onlyEmailTo(email);
  await page.route(/accounts:resetPassword/, (route) => route.abort());
  await page.goto(link);
  await expect(heading(page)).toHaveText("couldn't check this link");

  await page.unroute(/accounts:resetPassword/);
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(heading(page)).toHaveText("choose a new password");
});
