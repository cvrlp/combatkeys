import { afterEach, describe, expect, it, vi } from "vitest";
import { createApi } from "@/shared/api/client";
import { fetchLeaderboard, fetchRaceLeaderboard } from "@/features/leaderboards/fetchLeaderboard";

const testApi = () => createApi("http://api.test");

function answerWith(response: () => Response) {
  const fetch = vi.fn<(request: Request) => Promise<Response>>(async () => response());
  vi.stubGlobal("fetch", fetch);
  return () => fetch.mock.calls[0][0].url;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("fetchLeaderboard", () => {
  it("asks for the test, the period and the page", async () => {
    const asked = answerWith(() => Response.json({ entries: [], hasMore: true }));
    const leaderboard = await fetchLeaderboard(testApi(), {
      list: "test",
      mode: "words",
      length: 25,
      period: "today",
      page: 3,
    });
    expect(asked()).toBe("http://api.test/v1/leaderboards/words/25?period=today&page=3");
    expect(leaderboard).toEqual({ entries: [], hasMore: true });
  });
});

describe("fetchRaceLeaderboard", () => {
  it("asks for the page", async () => {
    const asked = answerWith(() => Response.json({ entries: [], hasMore: false }));
    expect(await fetchRaceLeaderboard(testApi(), 2)).toEqual({ entries: [], hasMore: false });
    expect(asked()).toBe("http://api.test/v1/leaderboards/races?page=2");
  });

  it("fails when the server does", async () => {
    answerWith(() => Response.json({ code: "internal", message: "no" }, { status: 500 }));
    await expect(fetchRaceLeaderboard(testApi(), 1)).rejects.toThrow("500");
  });
});
