import { expect, test, type Page } from "@playwright/test";
import {
  API,
  PASSWORD,
  createRoom,
  existingAccount,
  expectNoSidewaysScroll,
  firebaseUser,
  guestTest,
  members,
  newEmail,
  newUsername,
  emailLinks,
  firebaseUsersStored,
} from "../support/helpers";

test.describe.configure({ mode: "parallel" });

const PASSWORD_RULE = "8–64 characters, with a capital letter, a number and a symbol.";

function header(page: Page) {
  return page.getByRole("banner");
}

function signInSide(page: Page) {
  return page.getByRole("region", { name: "sign in" });
}

function createSide(page: Page) {
  return page.getByRole("region", { name: "create account" });
}

async function waitForBotCheck(page: Page) {
  await expect(page.getByTestId("captcha")).toHaveAttribute("data-solved", "true", {
    timeout: 15_000,
  });
}

async function fillRegistration(page: Page, username: string, email: string) {
  await page.goto("/sign-in");
  const form = createSide(page);
  await form.getByLabel("username").fill(username);
  await form.getByLabel("email", { exact: true }).fill(email);
  await form.getByLabel("email again").fill(email);
  await form.getByLabel("password", { exact: true }).fill(PASSWORD);
  await form.getByLabel("password again").fill(PASSWORD);
  await waitForBotCheck(page);
  return form.getByRole("button", { name: "Create account" });
}

async function signIn(page: Page, email: string, password = PASSWORD) {
  const form = signInSide(page);
  await form.getByLabel("email").fill(email);
  await form.getByLabel("password", { exact: true }).fill(password);
  await form.getByRole("button", { name: "Sign in", exact: true }).click();
}

async function myResultIds(page: Page): Promise<string[]> {
  const { results } = await (await page.request.get(`${API}/v1/me/results`)).json();
  return results.map((result: { id: string }) => result.id);
}

test("a guest who creates an account keeps their test, and races without the pencil", async ({
  page,
}) => {
  const result = await guestTest(page);
  const username = newUsername();
  const email = newEmail();
  const create = await fillRegistration(page, username, email);
  let disabledWhileSending = false;
  await page.route(`${API}/v1/account`, async (route) => {
    disabledWhileSending = await create.isDisabled();
    await route.continue();
  });

  await create.click();

  await page.waitForURL("/");
  await expect(header(page).getByRole("link", { name: username })).toBeVisible();
  expect(disabledWhileSending).toBe(true);
  expect(await myResultIds(page)).toContain(result.id);
  await expect.poll(async () => (await emailLinks(email, "VERIFY_EMAIL")).length).toBe(1);

  await createRoom(page);
  const me = members(page).filter({ hasText: username });
  await expect(me).toContainText("you · host · no rank yet");
  await expect(me.getByTitle("Change your name")).toHaveCount(0);
});

test("an account's full-length name fits the header at every width", async ({ page }) => {
  const username = newUsername().padEnd(16, "x");
  await (await fillRegistration(page, username, newEmail())).click();
  const link = header(page).getByRole("link", { name: username });
  await expect(link).toBeVisible();

  for (const [width, nameShown] of [
    [640, true],
    [639, false],
    [320, false],
  ] as const) {
    await page.setViewportSize({ width, height: 780 });
    await expect(link).toBeInViewport();
    await expectNoSidewaysScroll(page);
    expect(((await link.boundingBox())?.width ?? 0) > 40).toBe(nameShown);
  }
});

test("signing out and back in, and the sign-in page sends accounts on", async ({ page }) => {
  const username = newUsername();
  const email = newEmail();
  await (await fillRegistration(page, username, email)).click();
  await expect(header(page).getByRole("link", { name: username })).toBeVisible();
  expect(await firebaseUsersStored(page)).toBe(1);

  await expect(await page.request.post(`${API}/v1/sign-out`)).toBeOK();
  await page.reload();
  await header(page).getByRole("link", { name: "Sign in" }).click();
  await page.waitForURL("/sign-in");
  await expect(signInSide(page)).toBeVisible();
  expect(await firebaseUsersStored(page)).toBe(0);
  await page.goto("/sign-in?next=/race");
  await signIn(page, email);

  await page.waitForURL("/race");
  await expect(header(page).getByRole("link", { name: username })).toBeVisible();
  await page.goto("/sign-in");
  await page.waitForURL("/account");
});

for (const [choice, kept] of [
  ["Save", true],
  ["Discard", false],
] as const) {
  test(`signing in offers the guest's last test, and ${choice} ${kept ? "keeps" : "drops"} it`, async ({
    page,
  }) => {
    const { email, username } = await existingAccount();
    const result = await guestTest(page);
    await page.goto("/sign-in");

    await signIn(page, email);

    const offer = page.getByTestId("guest-result-offer");
    await expect(offer).toContainText(`signed in as ${username}`);
    await expect(offer).toContainText("Save your last result from before you signed in?");
    await expect(offer.getByTestId("offer-wpm")).toHaveText(String(Math.round(result.wpm)));
    await offer.getByRole("button", { name: choice }).click();
    await page.waitForURL("/");
    expect((await myResultIds(page)).includes(result.id)).toBe(kept);
  });
}

test("the create-account form checks the name and the password", async ({ page }) => {
  const { username } = await existingAccount();
  await page.goto("/sign-in");
  const form = createSide(page);

  await form.getByLabel("username").fill(username.toUpperCase());
  await expect(form.getByText("That name is taken.")).toBeVisible();

  const password = form.getByLabel("password", { exact: true });
  await password.fill("Ab1!");
  await password.blur();
  await expect(form.getByText(PASSWORD_RULE)).toHaveCSS("color", "rgb(157, 123, 125)");

  const eye = password.locator("..").getByRole("button");
  await password.focus();
  await expect(eye).toHaveAccessibleName("Show password");
  await eye.click();
  await expect(password).toHaveAttribute("type", "text");
  await expect(password).toHaveValue("Ab1!");
  await expect(password).toBeFocused();
  await expect(eye).toHaveAccessibleName("Hide password");
  await expect(eye).toHaveAttribute("aria-pressed", "true");
  await expect(form.getByLabel("password again")).toHaveAttribute("type", "password");
  await eye.click();
  await expect(password).toHaveAttribute("type", "password");
  await expect(eye).toHaveAttribute("aria-pressed", "false");

  await form.getByLabel("email", { exact: true }).fill("ann@example.com");
  await form.getByLabel("email again").fill("bob@example.com");
  await form.getByLabel("email again").blur();
  await expect(form.getByText("The emails don't match.")).toBeVisible();
  await form.getByLabel("email again").fill("ann@example.com");
  await expect(form.getByText("The emails don't match.")).toHaveCount(0);
  await form.getByLabel("password again").fill("Ab1?");
  await form.getByLabel("password again").blur();
  await expect(form.getByText("The passwords don't match.")).toBeVisible();
  await form.getByLabel("password again").fill("Ab1!");
  await expect(form.getByText("The passwords don't match.")).toHaveCount(0);
  await eye.click();
  await expect(password).toHaveAttribute("type", "text");
  await password.press("Enter");
  await expect(password).toHaveAttribute("type", "password");
  await expect(eye).toHaveAttribute("aria-pressed", "false");
});

test("a wrong password says so", async ({ page }) => {
  const email = newEmail();
  await firebaseUser(email);
  await page.goto("/sign-in");

  await signIn(page, email, "Wrong-pass1");

  await expect(signInSide(page).getByRole("alert")).toHaveText("Wrong email or password.");
});

test("a sign-in without an account asks for a username, and Cancel deletes it", async ({
  page,
}) => {
  const email = newEmail();
  await firebaseUser(email);
  await page.goto("/sign-in");

  await signIn(page, email);
  const step = page.getByRole("region", { name: "choose a username" });
  await expect(step).toContainText(
    "You signed in with your email. Pick the name other players will see.",
  );
  await step.getByRole("button", { name: "Cancel" }).click();
  await signIn(page, email);

  await expect(signInSide(page).getByRole("alert")).toHaveText("Wrong email or password.");
});

test.describe(() => {
  test.describe.configure({ retries: 2 });

  test("signing in with Google the first time asks for a username, then makes the account", async ({
    page,
  }) => {
    await page.goto("/sign-in");
    const opened = page.waitForEvent("popup");
    await signInSide(page).getByRole("button", { name: "Google" }).click();
    const popup = await opened;
    await expect(popup.getByText("Sign-in with Google.com")).toBeVisible();
    await popup.getByRole("button", { name: "Add new account" }).click();
    await popup.locator("#email-input").fill(newEmail());
    await popup.getByRole("button", { name: "Sign in with Google.com" }).click();

    const step = page.getByRole("region", { name: "choose a username" });
    await expect(step).toContainText("You signed in with Google.");
    const username = newUsername();
    await step.getByLabel("username").fill(username);
    await waitForBotCheck(page);
    await step.getByRole("button", { name: "Create account" }).click();

    await page.waitForURL("/");
    await expect(header(page).getByRole("link", { name: username })).toBeVisible();
  });
});

test("forgot password sends a reset link", async ({ page }) => {
  const email = newEmail();
  await firebaseUser(email);
  await page.goto("/sign-in");

  await signInSide(page).getByRole("button", { name: "forgot password?" }).click();
  const reset = page.getByRole("region", { name: "reset password" });
  await reset.getByLabel("email").fill(email);
  await reset.getByRole("button", { name: "Send reset link" }).click();

  await expect(reset.getByRole("status")).toHaveText(
    "If an account uses that email, a reset link is on its way.",
  );
  await expect.poll(async () => (await emailLinks(email, "PASSWORD_RESET")).length).toBe(1);
  await reset.getByRole("button", { name: "back to sign in" }).click();
  await expect(signInSide(page)).toBeVisible();
});

test("a name refused when creating the account frees the email to try again", async ({ page }) => {
  const { username: taken } = await existingAccount();
  await page.route(`${API}/v1/usernames/*`, (route) =>
    route.fulfill({ json: { available: true, problem: null } }),
  );
  const email = newEmail();
  const create = await fillRegistration(page, taken, email);

  await create.click();
  await expect(createSide(page).getByRole("alert")).toHaveText("That name is taken.");
  const username = newUsername();
  await createSide(page).getByLabel("username").fill(username);
  await waitForBotCheck(page);
  await create.click();

  await page.waitForURL("/");
  await expect(header(page).getByRole("link", { name: username })).toBeVisible();
});

test("an email that already has an account says so", async ({ page }) => {
  const { email } = await existingAccount();
  await (await fillRegistration(page, newUsername(), email)).click();

  await expect(createSide(page).getByRole("alert")).toHaveText(
    "This email already has an account.",
  );
});
