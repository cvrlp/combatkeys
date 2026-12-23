import createClient, { type Client } from "openapi-fetch";
import type { components, paths } from "./schema";

export type Text = components["schemas"]["Text"];
export type Player = components["schemas"]["Player"];
export type Result = components["schemas"]["Result"];
export type Keystroke = components["schemas"]["Keystroke"];
export type Room = components["schemas"]["Room"];
export type NewResult = components["schemas"]["NewResult"];
export type Profile = components["schemas"]["Profile"];
export type RaceTitle = components["schemas"]["RaceTitle"];
export type NextRaceTitle = components["schemas"]["NextRaceTitle"];
export type Place = components["schemas"]["Place"];
export type Leaderboard = components["schemas"]["Leaderboard"];
export type LeaderboardEntry = components["schemas"]["LeaderboardEntry"];
export type RaceLeaderboard = components["schemas"]["RaceLeaderboard"];
export type RaceLeaderboardEntry = components["schemas"]["RaceLeaderboardEntry"];
export type ApiError = components["schemas"]["Error"];
export type Details = components["schemas"]["Details"];
export type Api = Client<paths>;

export function createApi(baseUrl: string, headers: Record<string, string> = {}): Api {
  return createClient<paths>({ baseUrl, headers, credentials: "include" });
}

export const PUBLIC_API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export const api = createApi(PUBLIC_API_URL);
