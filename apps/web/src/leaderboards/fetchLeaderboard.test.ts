import { afterEach, describe, expect, it, vi } from "vitest";
import { createApi } from "@/api/client";
import { fetchLeaderboard } from "./fetchLeaderboard";

describe("fetchLeaderboard", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("asks for the test, the period and the page", async () => {
    const fetch = vi.fn<(request: Request) => Promise<Response>>(async () =>
      Response.json({ entries: [], hasMore: true }),
    );
    vi.stubGlobal("fetch", fetch);

    const leaderboard = await fetchLeaderboard(createApi("http://api.test"), {
      mode: "words",
      length: 25,
      period: "today",
      page: 3,
    });

    expect(fetch.mock.calls[0][0].url).toBe(
      "http://api.test/v1/leaderboards/words/25?period=today&page=3",
    );
    expect(leaderboard).toEqual({ entries: [], hasMore: true });
  });
});
