import { TITLES } from "@/account/titles";
import type { RaceTitle } from "@/api/client";
import { SmallRankKey } from "@/components/RankKey";
import type { Rank } from "./raceState";

const COLORS: Record<RaceTitle, string> = {
  keystarter: "text-muted",
  typist: "text-bronze-bright",
  wordsmith: "text-fg",
  typemaster: "text-accent",
  god_of_typing: "text-accent",
};

export function MemberRank({ rank: { title, rating } }: { rank: Rank }) {
  return (
    <span className={`flex items-center justify-end gap-2 ${COLORS[title]}`}>
      <SmallRankKey title={title} className="-my-1 size-5" />
      <span className="max-sm:sr-only">{TITLES[title]}</span>
      <span className="tabular-nums text-muted">{rating}</span>
    </span>
  );
}
