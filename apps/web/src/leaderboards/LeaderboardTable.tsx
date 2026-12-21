"use client";

import { HEAD_ROW, ROW, TABLE } from "@/account/BestResults";
import { consistencyText, percent } from "@/account/format";
import { LocalDate } from "@/account/LocalDate";
import type { LeaderboardEntry } from "@/api/client";
import { AccountLink, PlaceCell, useMyUsername } from "./cells";

export function LeaderboardTable({ entries }: { entries: LeaderboardEntry[] }) {
  const me = useMyUsername();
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
                <PlaceCell rank={entry.rank} />
                <th scope="row" className="text-left font-normal">
                  <AccountLink name={entry.name} mine={mine} />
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
