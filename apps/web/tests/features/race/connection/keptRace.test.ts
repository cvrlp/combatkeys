import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { forgetRace, keepRace, keptRace } from "@/features/race/connection/keptRace";

const room = { code: "K7M2QX", players: 1, maxPlayers: 4, host: null };

describe("keptRace", () => {
  let stored: Map<string, string>;

  beforeEach(() => {
    stored = new Map();
    vi.stubGlobal("sessionStorage", {
      getItem: (key: string) => stored.get(key) ?? null,
      setItem: (key: string, value: string) => stored.set(key, value),
      removeItem: (key: string) => stored.delete(key),
    });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("remembers a race until it's forgotten, however often you ask", () => {
    expect(keptRace()).toBeNull();
    keepRace(room);
    expect(keptRace()).toEqual(room);
    expect(keptRace()).toEqual(room);

    forgetRace();
    expect(keptRace()).toBeNull();
  });

  it.each(["", "{", "null", "5", "[]", '{"code":5,"maxPlayers":4}', '{"code":"K7M2QX"}'])(
    "treats something unreadable as nothing: %s",
    (text) => {
      keepRace(room);
      for (const key of stored.keys()) stored.set(key, text);
      expect(keptRace()).toBeNull();
    },
  );

  it("works without storage, it just remembers nothing", () => {
    const refuse = () => {
      throw new DOMException("denied", "SecurityError");
    };
    vi.stubGlobal("sessionStorage", { getItem: refuse, setItem: refuse, removeItem: refuse });

    expect(() => keepRace(room)).not.toThrow();
    expect(keptRace()).toBeNull();
    expect(() => forgetRace()).not.toThrow();
  });
});
