import { RankInfo } from "@/shared/ranks/RankInfo";
import { LeaderboardPicker } from "./LeaderboardPicker";
import type { LeaderboardQuery } from "./query";

const WHO_APPEARS = {
  test: "Accounts appear after 30 minutes of typing. Today starts at midnight Philippine time.",
  races: "Accounts appear after 10 rated races. Quick races against other accounts are rated.",
};

export function ListHeader({ query }: { query: LeaderboardQuery }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-16 gap-y-6 border-b border-line/60 pb-6">
      <div className="relative max-w-110 flex-[1_1_320px]">
        <div className="flex flex-wrap items-baseline gap-x-4 sm:relative">
          <h1 className="text-4xl text-accent">leaderboards</h1>
          {query.list === "races" && <RankInfo />}
        </div>
        <p className="mt-2 text-sm leading-normal text-muted">{WHO_APPEARS[query.list]}</p>
      </div>
      <LeaderboardPicker query={query} />
    </div>
  );
}
