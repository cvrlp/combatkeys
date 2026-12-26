import { expect, test, type Page } from "@playwright/test";
import { openTypingTest } from "../support/helpers";

function logo(page: Page) {
  return page.getByRole("banner").getByRole("link", { name: "combatkeys" });
}

async function openLobby(page: Page) {
  await page.getByRole("link", { name: "Race a friend" }).click();
  await expect(page.getByTestId("members").filter({ visible: true })).toBeVisible();
}

async function holdPages(page: Page) {
  await page.waitForLoadState("networkidle");
  await page.route(
    (url) => url.searchParams.has("_rsc"),
    async (route) => {
      if (route.request().headers()["next-router-prefetch"]) await route.continue();
    },
  );
}

async function watchFrames(page: Page) {
  await page.evaluate(() => {
    const frames = { bare: [] as string[], fades: new Set<string>() };
    Object.assign(window, { frames });
    const look = () => {
      const shown = [...document.querySelectorAll<HTMLElement>("main")].find(
        (main) => main.getClientRects().length > 0,
      );
      const content = shown?.querySelector("[data-testid=typing-area], [data-testid=race-room]");
      const waiting = [...(shown?.querySelectorAll("p") ?? [])].find((p) =>
        p.checkVisibility({ opacityProperty: true }),
      );
      if (!content && waiting) frames.bare.push(waiting.innerText);
      if (!shown) frames.bare.push("(no page)");
      for (const animation of document.getAnimations()) {
        const pseudo = (animation.effect as KeyframeEffect).pseudoElement;
        const fade = pseudo?.match(/^::view-transition-(old|new)/)?.[1];
        if (fade) frames.fades.add(fade);
      }
      requestAnimationFrame(look);
    };
    requestAnimationFrame(look);
  });
}

function seenFrames(page: Page) {
  return page.evaluate(() => {
    const { frames } = window as unknown as {
      frames: { bare: string[]; fades: Set<string> };
    };
    return { bare: frames.bare, fades: [...frames.fades].sort() };
  });
}

test("changing pages never flashes a loading message", async ({ page }) => {
  await openTypingTest(page);
  await openLobby(page);
  await watchFrames(page);

  await logo(page).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();
  await openLobby(page);

  expect((await seenFrames(page)).bare).toEqual([]);
});

test("the old page fades out and the new one fades in", async ({ page }) => {
  await openTypingTest(page);
  await openLobby(page);
  await watchFrames(page);

  await logo(page).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();

  await expect.poll(async () => (await seenFrames(page)).fades).toEqual(["new", "old"]);
});

test("changing pages doesn't animate with reduced motion", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await openTypingTest(page);
  await openLobby(page);
  await watchFrames(page);

  await logo(page).click();
  await expect(page.getByTestId("typing-area")).toBeVisible();

  expect((await seenFrames(page)).fades).toEqual([]);
});

test("the navbar is the logo and three quiet icons", async ({ page }) => {
  const { area, text } = await openTypingTest(page);
  const banner = page.getByRole("banner");
  await expect(banner).toHaveText("combatkeys");
  for (const name of ["Typing test", "Quick race", "Race a friend"]) {
    await expect(banner.getByTitle(name)).toHaveAccessibleName(name);
  }
  await banner.getByRole("link", { name: "Typing test" }).click();
  await expect(area).not.toHaveAttribute("data-text", text);
});

test.describe("before the server has answered a click", () => {
  test.skip(!process.env.CI, "only a production build fetches pages ahead of a click");

  test("leaderboards shows its heading and lists", async ({ page }) => {
    await openTypingTest(page);
    await holdPages(page);
    await page.getByRole("banner").getByRole("link", { name: "Leaderboards" }).click();
    await expect(page.getByRole("heading", { name: "leaderboards" })).toBeVisible();
    await expect(page.getByRole("group", { name: "Which list" })).toBeVisible();
    await expect(page.getByTestId("typing-area")).toBeHidden();
  });

  test("race a friend opens the room", async ({ page }) => {
    await openTypingTest(page);
    await holdPages(page);
    await page.getByRole("banner").getByRole("link", { name: "Race a friend" }).click();
    await expect(page.getByTestId("members")).toBeVisible();
    await expect(page).toHaveURL(/\/room\/[2-9A-HJKMNP-Z]{6}$/);
    await expect(page.getByTestId("typing-area")).toBeHidden();
  });

  test("race a friend shows the room while the page still fades in", async ({ page }) => {
    await openTypingTest(page);
    await page.addStyleTag({ content: ":root { --fade: 5s !important }" });
    await page.getByRole("banner").getByRole("link", { name: "Race a friend" }).click();
    await expect(page.getByTestId("members")).toBeVisible({ timeout: 3000 });
  });

  test("another leaderboard shows its list", async ({ page }) => {
    await page.goto("/leaderboards");
    const main = page.getByRole("main");
    const list = main.getByRole("table").or(main.getByText("Nobody is on this list yet."));
    await expect(list).toBeVisible();
    await holdPages(page);
    const answer = page.waitForResponse(/\/v1\/leaderboards\/words\/25/);
    await main.getByRole("link", { name: "25 words" }).click();
    await answer;
    await expect(page).toHaveURL("/leaderboards?mode=words&length=25&period=all");
    await expect(main.getByRole("link", { name: "25 words" })).toHaveAttribute(
      "aria-current",
      "true",
    );
    await expect(list).toBeVisible();
  });

  test("going back to the typing test shows the same text", async ({ page }) => {
    const { area, text } = await openTypingTest(page);
    await page.getByRole("banner").getByRole("link", { name: "Quick race" }).click();
    await expect(area).toBeHidden();
    await holdPages(page);
    await page.getByRole("banner").getByRole("link", { name: "Typing test" }).click();
    await expect(area).toBeVisible();
    await expect(area).toHaveAttribute("data-text", text);
  });
});
