import type { Api, Leaderboard, RaceLeaderboard } from "@/shared/api/client";
import type { TestQuery } from "./query";

export async function fetchLeaderboard(
  api: Api,
  { mode, length, period, page }: TestQuery,
): Promise<Leaderboard> {
  const { data, response } = await api.GET("/v1/leaderboards/{mode}/{length}", {
    params: { path: { mode, length }, query: { period, page } },
  });
  if (!data) throw new Error(`GET /v1/leaderboards failed with ${response.status}`);
  return data;
}

export async function fetchRaceLeaderboard(api: Api, page: number): Promise<RaceLeaderboard> {
  const { data, response } = await api.GET("/v1/leaderboards/races", {
    params: { query: { page } },
  });
  if (!data) throw new Error(`GET /v1/leaderboards/races failed with ${response.status}`);
  return data;
}
