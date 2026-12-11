import { afterEach, describe, expect, it, vi } from "vitest";
import { createApi, type Player } from "@/api/client";
import { createSession } from "./session";

const guest: Player = {
  id: "0b6f3a52-3c1e-4d2a-9d55-6f0e8f1a2b3c",
  nickname: "Quick Otter",
  ghostConsent: null,
  createdAt: "2026-12-11T00:00:00Z",
};

function stubFetch(handler: (request: Request) => Promise<Response>) {
  const fetch = vi.fn<(request: Request) => Promise<Response>>(handler);
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

describe("createSession", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("starts the session once, however often the player is asked for", async () => {
    const fetch = stubFetch(async () => Response.json(guest, { status: 201 }));
    const { getPlayer } = createSession(createApi("http://api.test"));

    const [first, second] = await Promise.all([getPlayer(), getPlayer()]);
    const third = await getPlayer();

    expect(fetch).toHaveBeenCalledTimes(1);
    const request = fetch.mock.calls[0][0];
    expect(request.method).toBe("POST");
    expect(request.url).toBe("http://api.test/v1/session");
    expect([first, second, third]).toEqual([guest, guest, guest]);
  });

  it("asks the server again after a failure", async () => {
    const fetch = stubFetch(async () =>
      Response.json({ code: "internal", message: "down" }, { status: 500 }),
    );
    const { getPlayer } = createSession(createApi("http://api.test"));

    await expect(getPlayer()).rejects.toThrow("500");
    fetch.mockImplementation(async () => Response.json(guest, { status: 201 }));

    await expect(getPlayer()).resolves.toEqual(guest);
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it("saves the ghost consent and remembers the updated player", async () => {
    const fetch = stubFetch(async (request) =>
      request.method === "PATCH"
        ? Response.json({ ...guest, ghostConsent: true })
        : Response.json(guest, { status: 201 }),
    );
    const { getPlayer, setGhostConsent } = createSession(createApi("http://api.test"));
    await getPlayer();

    await expect(setGhostConsent(true)).resolves.toMatchObject({ ghostConsent: true });

    const request = fetch.mock.calls[1][0];
    expect(request.method).toBe("PATCH");
    expect(request.url).toBe("http://api.test/v1/me");
    expect(await request.json()).toEqual({ ghostConsent: true });
    await expect(getPlayer()).resolves.toMatchObject({ ghostConsent: true });
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it("keeps the old player when the consent can't be saved", async () => {
    stubFetch(async (request) =>
      request.method === "PATCH"
        ? Response.json({ code: "internal", message: "down" }, { status: 500 })
        : Response.json(guest, { status: 201 }),
    );
    const { getPlayer, setGhostConsent } = createSession(createApi("http://api.test"));
    await getPlayer();

    await expect(setGhostConsent(true)).rejects.toThrow("500");

    await expect(getPlayer()).resolves.toMatchObject({ ghostConsent: null });
  });
});
