import type { Place, Result } from "@/api/client";
import { NOTHING, consistencyText, percent } from "./format";
import { LocalDate } from "./LocalDate";

const LENGTHS = [
  ["time", 15],
  ["time", 30],
  ["time", 60],
  ["words", 10],
  ["words", 25],
  ["words", 50],
] as const;

export const TABLE = "w-full border-separate border-spacing-0 text-right tabular-nums";
export const HEAD_ROW = "text-xs text-muted *:px-2 *:py-2 *:font-normal sm:*:px-4";
export const ROW =
  "odd:*:bg-stripe *:px-2 *:py-3 *:whitespace-nowrap sm:*:px-4 *:first:rounded-l-lg *:last:rounded-r-lg";

interface BestResultsProps {
  best: Result[];
  places: Place[];
}

export function BestResults({ best, places }: BestResultsProps) {
  return (
    <div className="overflow-x-auto">
      <table className={TABLE}>
        <thead>
          <tr className={HEAD_ROW}>
            <th scope="col" className="text-left">
              test
            </th>
            <th scope="col">wpm</th>
            <th scope="col">accuracy</th>
            <th scope="col">raw</th>
            <th scope="col">consistency</th>
            <th scope="col">place</th>
            <th scope="col">date</th>
          </tr>
        </thead>
        <tbody>
          {LENGTHS.map(([mode, length]) => {
            const result = best.find((r) => r.mode === mode && r.length === length);
            const place = places.find((p) => p.mode === mode && p.length === length);
            return (
              <tr key={`${mode}-${length}`} className={ROW}>
                <th scope="row" className="text-left font-normal">
                  {mode} {length}
                </th>
                {result ? (
                  <>
                    <td className="text-accent">{Math.round(result.wpm)}</td>
                    <td>{percent(result.accuracy)}</td>
                    <td>{Math.round(result.rawWpm)}</td>
                    <td className={result.consistency === null ? "text-muted" : undefined}>
                      {consistencyText(result.consistency)}
                    </td>
                    <td className={place ? undefined : "text-muted"}>
                      {place ? `#${place.rank}` : NOTHING}
                    </td>
                    <td className="text-muted">
                      <LocalDate date={result.createdAt} format="short" />
                    </td>
                  </>
                ) : (
                  <>
                    <td className="text-muted">{NOTHING}</td>
                    <td />
                    <td />
                    <td />
                    <td />
                    <td />
                  </>
                )}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
