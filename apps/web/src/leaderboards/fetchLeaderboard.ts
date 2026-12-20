import type { Api, Leaderboard } from "@/api/client";
import type { LeaderboardQuery } from "./query";

export async function fetchLeaderboard(
  api: Api,
  { mode, length, period, page }: LeaderboardQuery,
): Promise<Leaderboard> {
  const { data, response } = await api.GET("/v1/leaderboards/{mode}/{length}", {
    params: { path: { mode, length }, query: { period, page } },
  });
  if (!data) throw new Error(`GET /v1/leaderboards failed with ${response.status}`);
  return data;
}
