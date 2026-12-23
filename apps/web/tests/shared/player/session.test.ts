import { afterEach, describe, expect, it, vi } from "vitest";
import { createApi, type Player } from "@/shared/api/client";
import { createSession } from "@/shared/player/session";

const guest: Player = {
  id: "0b6f3a52-3c1e-4d2a-9d55-6f0e8f1a2b3c",
  nickname: "Quick Otter",
  ghostConsent: null,
  createdAt: "2026-12-11T00:00:00Z",
  kind: "guest",
  nameChangedAt: null,
  hiddenFromLeaderboards: false,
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

  it("saves the nickname and remembers the updated player", async () => {
    const fetch = stubFetch(async (request) =>
      request.method === "PATCH"
        ? Response.json({ ...guest, nickname: "Typist_1" })
        : Response.json(guest, { status: 201 }),
    );
    const { getPlayer, setNickname } = createSession(createApi("http://api.test"));
    await getPlayer();

    await expect(setNickname("Typist_1")).resolves.toBe("saved");

    expect(await fetch.mock.calls[1][0].json()).toEqual({ nickname: "Typist_1" });
    await expect(getPlayer()).resolves.toMatchObject({ nickname: "Typist_1" });
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it.each([
    ["not-allowed", 400, "invalid_nickname"],
    ["blocked", 400, "name_not_allowed"],
    ["taken", 409, "name_taken"],
    ["failed", 500, "internal"],
    ["failed", 401, "no_session"],
  ])("answers %s when the nickname is refused with %i %s", async (outcome, status, code) => {
    stubFetch(async (request) =>
      request.method === "PATCH"
        ? Response.json({ code, message: "refused" }, { status })
        : Response.json(guest, { status: 201 }),
    );
    const { getPlayer, setNickname } = createSession(createApi("http://api.test"));
    await getPlayer();

    await expect(setNickname("ab")).resolves.toBe(outcome);

    await expect(getPlayer()).resolves.toMatchObject({ nickname: "Quick Otter" });
  });

  it("answers failed when the server can't be reached", async () => {
    stubFetch(() => Promise.reject(new TypeError("Failed to fetch")));
    const { setNickname } = createSession(createApi("http://api.test"));

    await expect(setNickname("Typist_1")).resolves.toBe("failed");
  });
});

const account: Player = { ...guest, nickname: "MightyStriker09", kind: "user", ghostConsent: true };

function later() {
  let answer: (response: Response) => void = () => {};
  const response = new Promise<Response>((resolve) => {
    answer = resolve;
  });
  return { response, answer };
}

describe("the known player", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("checks for a session without starting one", async () => {
    const fetch = stubFetch(async () =>
      Response.json({ code: "no_session", message: "none" }, { status: 401 }),
    );
    const { checkPlayer, knownPlayer } = createSession(createApi("http://api.test"));
    expect(knownPlayer()).toBeUndefined();

    await expect(checkPlayer()).resolves.toBeNull();

    expect(fetch).toHaveBeenCalledTimes(1);
    expect(fetch.mock.calls[0][0].method).toBe("GET");
    expect(fetch.mock.calls[0][0].url).toBe("http://api.test/v1/me");
    expect(knownPlayer()).toBeNull();
  });

  it("keeps the player a check finds", async () => {
    const fetch = stubFetch(async () => Response.json(account));
    const { checkPlayer, getPlayer, knownPlayer } = createSession(createApi("http://api.test"));

    await expect(checkPlayer()).resolves.toEqual(account);

    await expect(getPlayer()).resolves.toEqual(account);
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(knownPlayer()).toEqual(account);
  });

  it("answers a check from the session already started", async () => {
    const fetch = stubFetch(async () => Response.json(guest, { status: 201 }));
    const { checkPlayer, getPlayer } = createSession(createApi("http://api.test"));
    await getPlayer();

    await expect(checkPlayer()).resolves.toEqual(guest);

    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it("tells subscribers when a sign-in sets the player, and stops when asked", async () => {
    const fetch = stubFetch(async () => Response.json(guest, { status: 201 }));
    const { getPlayer, knownPlayer, setPlayer, subscribe } = createSession(
      createApi("http://api.test"),
    );
    const listener = vi.fn();
    const stop = subscribe(listener);

    setPlayer(account);

    expect(listener).toHaveBeenCalledTimes(1);
    expect(knownPlayer()).toEqual(account);
    await expect(getPlayer()).resolves.toEqual(account);
    expect(fetch).not.toHaveBeenCalled();

    stop();
    setPlayer(guest);
    expect(listener).toHaveBeenCalledTimes(1);
  });

  it("tells subscribers about the guest a new session brings", async () => {
    stubFetch(async () => Response.json(guest, { status: 201 }));
    const { getPlayer, subscribe } = createSession(createApi("http://api.test"));
    const listener = vi.fn();
    subscribe(listener);

    await getPlayer();

    expect(listener).toHaveBeenCalledTimes(1);
  });

  it("keeps the account when a guest session started before the sign-in answers after it", async () => {
    const pending = later();
    stubFetch(() => pending.response);
    const { getPlayer, knownPlayer, setPlayer } = createSession(createApi("http://api.test"));
    const first = getPlayer();

    setPlayer(account);
    pending.answer(Response.json(guest, { status: 201 }));
    await first;

    expect(knownPlayer()).toEqual(account);
    await expect(getPlayer()).resolves.toEqual(account);
  });

  it("keeps the session's guest when a check started before it answers after it", async () => {
    const pending = later();
    stubFetch((request) =>
      request.method === "GET" ? pending.response : Promise.resolve(Response.json(guest, { status: 201 })),
    );
    const { checkPlayer, getPlayer, knownPlayer } = createSession(createApi("http://api.test"));
    const check = checkPlayer();
    await getPlayer();

    pending.answer(Response.json({ code: "no_session", message: "none" }, { status: 401 }));

    await expect(check).resolves.toEqual(guest);
    expect(knownPlayer()).toEqual(guest);
  });

  it("forgets the player, tells subscribers, and starts a new guest when asked again", async () => {
    const fetch = stubFetch(async () => Response.json(guest, { status: 201 }));
    const { forgetPlayer, getPlayer, knownPlayer, setPlayer, subscribe } = createSession(
      createApi("http://api.test"),
    );
    setPlayer(account);
    const listener = vi.fn();
    subscribe(listener);

    forgetPlayer();

    expect(listener).toHaveBeenCalledTimes(1);
    expect(knownPlayer()).toBeNull();
    await expect(getPlayer()).resolves.toEqual(guest);
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(fetch.mock.calls[0][0].url).toBe("http://api.test/v1/session");
  });

  it("drops a check that answers with the account after the player was forgotten", async () => {
    const pending = later();
    stubFetch(() => pending.response);
    const { checkPlayer, forgetPlayer, knownPlayer } = createSession(createApi("http://api.test"));
    const check = checkPlayer();

    forgetPlayer();
    pending.answer(Response.json(account));

    await expect(check).resolves.toBeNull();
    expect(knownPlayer()).toBeNull();
  });
});
