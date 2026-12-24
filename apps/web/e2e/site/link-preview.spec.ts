import { expect, test } from "@playwright/test";
import { API, createRoom } from "../support/helpers";

test("a shared link says who invites you, and shows a picture", async ({ page }) => {
  const preview = async (link: string) => {
    const html = await (await page.request.get(link)).text();
    return (name: string) =>
      html.match(new RegExp(`<meta (?:property|name)="${name}" content="([^"]*)"`))?.[1];
  };
  const link = await createRoom(page);
  const { nickname } = await (await page.request.get(`${API}/v1/me`)).json();
  const room = await preview(link);
  expect(room("og:title")).toBe(`${nickname} invited you to a race`);
  expect(room("og:description")).toBe("Open it on a computer and type. No account needed.");
  expect(room("twitter:card")).toBe("summary_large_image");

  const home = await preview("/");
  expect(home("og:title")).toBe("CombatKeys");
  expect(home("og:description")).toBe("Typing tests and live typing races.");

  const picture = room("og:image");
  expect(picture).toBe(home("og:image"));
  const { pathname, search } = new URL(picture!);
  const shown = await page.request.get(pathname + search);
  expect(shown.headers()["content-type"]).toBe("image/png");
});
