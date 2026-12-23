"use client";

import type { RaceLeaderboardEntry, RaceTitle } from "@/shared/api/client";
import { HEAD_ROW, ROW, TABLE } from "@/shared/components/table";
import { NOTHING } from "@/shared/lib/format";
import { SmallRankKey } from "@/shared/ranks/RankKey";
import { TITLES } from "@/shared/ranks/titles";
import { AccountLink, PlaceCell, useMyUsername } from "./cells";

function titleColor(title: RaceTitle): string {
  return title === "god_of_typing" ? "text-accent" : "";
}

export function RaceTable({ entries }: { entries: RaceLeaderboardEntry[] }) {
  const me = useMyUsername();
  return (
    <div className="overflow-x-auto">
      <table className={TABLE}>
        <thead>
          <tr className={HEAD_ROW}>
            <th scope="col" className="text-center md:w-[7%]">
              #
            </th>
            <th scope="col" className="text-left">
              name
            </th>
            <th scope="col" className="text-left max-md:hidden md:w-[19%]">
              rank
            </th>
            <th scope="col" className="md:w-[11%]">
              rating
            </th>
            <th scope="col" className="md:w-[10%]">
              races
            </th>
            <th scope="col" className="md:w-[10%]">
              wins
            </th>
            <th scope="col" className="whitespace-nowrap md:w-[16%]">
              average wpm
            </th>
          </tr>
        </thead>
        <tbody>
          {entries.map((entry) => {
            const { title, averageWpm } = entry;
            const mine = entry.name === me;
            return (
              <tr key={entry.rank} className={`${ROW} ${mine ? "text-accent" : ""}`}>
                <PlaceCell rank={entry.rank} />
                <th scope="row" className="text-left font-normal">
                  <AccountLink name={entry.name} mine={mine} />
                  <span
                    className={`mt-0.5 flex items-center gap-1 text-xs md:hidden ${titleColor(title) || "text-muted"}`}
                  >
                    <SmallRankKey title={title} className="-ml-0.5 size-4.5" />
                    {TITLES[title]}
                  </span>
                </th>
                <td className="max-md:hidden">
                  <span className={`flex items-center gap-2.5 ${titleColor(title)}`}>
                    <SmallRankKey title={title} className="-my-1 size-6" />
                    {TITLES[title]}
                  </span>
                </td>
                <td className="text-accent">{entry.rating}</td>
                <td>{entry.races}</td>
                <td>{entry.wins}</td>
                <td>{averageWpm === null ? NOTHING : Math.round(averageWpm)}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
