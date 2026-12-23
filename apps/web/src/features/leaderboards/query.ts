import { DEFAULT_MODE, WORD_MODES, modeToString, type WordMode } from "@/shared/typing/mode";

export interface TestQuery {
  list: "test";
  mode: WordMode["kind"];
  length: number;
  period: "all" | "today";
  page: number;
}

export interface RaceQuery {
  list: "races";
  page: number;
}

export type LeaderboardQuery = TestQuery | RaceQuery;

const LAST_PAGE = 100;

export function parseQuery(
  params: Record<string, string | string[] | undefined>,
): LeaderboardQuery {
  const page = parsePage(params.page);
  if (params.mode === "races") return { list: "races", page };
  const asked = `${params.mode}-${params.length}`;
  const test = WORD_MODES.find((mode) => modeToString(mode) === asked) ?? DEFAULT_MODE;
  return {
    list: "test",
    mode: test.kind,
    length: test.length,
    period: params.period === "today" ? "today" : "all",
    page,
  };
}

function parsePage(asked: string | string[] | undefined): number {
  const page = /^\d+$/.test(`${asked}`) ? Number(asked) : 1;
  return page >= 1 && page <= LAST_PAGE ? page : 1;
}

export function leaderboardHref(query: LeaderboardQuery): string {
  const choices =
    query.list === "races"
      ? "mode=races"
      : `mode=${query.mode}&length=${query.length}&period=${query.period}`;
  const list = `/leaderboards?${choices}`;
  return query.page === 1 ? list : `${list}&page=${query.page}`;
}

export function previousPage(query: LeaderboardQuery): LeaderboardQuery | null {
  return query.page > 1 ? { ...query, page: query.page - 1 } : null;
}

export function nextPage(query: LeaderboardQuery, hasMore: boolean): LeaderboardQuery | null {
  return hasMore && query.page < LAST_PAGE ? { ...query, page: query.page + 1 } : null;
}
