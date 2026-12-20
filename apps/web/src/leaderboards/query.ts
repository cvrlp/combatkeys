import { DEFAULT_MODE, WORD_MODES, modeToString, type WordMode } from "@/typing/mode";

export interface LeaderboardQuery {
  mode: WordMode["kind"];
  length: number;
  period: "all" | "today";
  page: number;
}

const LAST_PAGE = 100;

export function parseQuery(
  params: Record<string, string | string[] | undefined>,
): LeaderboardQuery {
  const asked = `${params.mode}-${params.length}`;
  const test = WORD_MODES.find((mode) => modeToString(mode) === asked) ?? DEFAULT_MODE;
  const page = /^\d+$/.test(`${params.page}`) ? Number(params.page) : 1;
  return {
    mode: test.kind,
    length: test.length,
    period: params.period === "today" ? "today" : "all",
    page: page >= 1 && page <= LAST_PAGE ? page : 1,
  };
}

export function leaderboardHref({ mode, length, period, page }: LeaderboardQuery): string {
  const list = `/leaderboards?mode=${mode}&length=${length}&period=${period}`;
  return page === 1 ? list : `${list}&page=${page}`;
}

export function previousPage(query: LeaderboardQuery): LeaderboardQuery | null {
  return query.page > 1 ? { ...query, page: query.page - 1 } : null;
}

export function nextPage(query: LeaderboardQuery, hasMore: boolean): LeaderboardQuery | null {
  return hasMore && query.page < LAST_PAGE ? { ...query, page: query.page + 1 } : null;
}
