"use client";

import Link from "next/link";
import { HEAD_ROW, ROW, TABLE } from "@/account/BestResults";
import { consistencyText, percent } from "@/account/format";
import { LocalDate } from "@/account/LocalDate";
import type { LeaderboardEntry } from "@/api/client";
import { Icon } from "@/components/Icon";
import { useKnownPlayer } from "@/player/useKnownPlayer";

const CROWNS = ["text-accent", "text-silver", "text-bronze"];

function Rank({ rank }: { rank: number }) {
  const metal = CROWNS[rank - 1];
  if (!metal) return rank;
  return (
    <>
      <Icon name="crown" className={`-my-0.5 inline size-5 ${metal}`} />
      <span className="sr-only">{rank}</span>
    </>
  );
}

export function LeaderboardTable({ entries }: { entries: LeaderboardEntry[] }) {
  const player = useKnownPlayer();
  const me = player?.kind === "user" ? player.nickname : null;
  return (
    <div className="overflow-x-auto">
      <table className={TABLE}>
        <thead>
          <tr className={HEAD_ROW}>
            <th scope="col" className="text-center sm:w-[7%]">
              #
            </th>
            <th scope="col" className="text-left">
              name
            </th>
            <th scope="col" className="sm:w-[10%]">
              wpm
            </th>
            <th scope="col" className="sm:w-[13%]">
              accuracy
            </th>
            <th scope="col" className="sm:w-[10%]">
              raw
            </th>
            <th scope="col" className="sm:w-[14%]">
              consistency
            </th>
            <th scope="col" className="sm:w-[17%]">
              date
            </th>
          </tr>
        </thead>
        <tbody>
          {entries.map((entry) => {
            const mine = entry.name === me;
            return (
              <tr key={entry.rank} className={`${ROW} ${mine ? "text-accent" : ""}`}>
                <td className="text-center">
                  <Rank rank={entry.rank} />
                </td>
                <th scope="row" className="text-left font-normal">
                  <Link
                    href={`/u/${encodeURIComponent(entry.name)}`}
                    className="underline-offset-4 hover:underline"
                  >
                    {entry.name}
                  </Link>
                  {mine && <span className="text-muted"> (you)</span>}
                </th>
                <td className="text-accent">{Math.round(entry.wpm)}</td>
                <td>{percent(entry.accuracy)}</td>
                <td>{Math.round(entry.rawWpm)}</td>
                <td>{consistencyText(entry.consistency)}</td>
                <td className="text-muted">
                  <LocalDate date={entry.createdAt} format="short" />
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
