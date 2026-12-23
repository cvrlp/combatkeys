import type { PastRaces, RaceOutcome } from "@/features/race/connection/raceState";
import type { Placing } from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { isHigherTitle } from "@/shared/ranks/titles";

type Finish = Pick<Placing, "position" | "didNotFinish" | "wpm" | "accuracy">;

export type Moment = "rank" | "win" | "best";

function isFastest({ wpm }: Finish, past: PastRaces): boolean {
  return Math.round(wpm) > Math.round(past.bestWpm);
}

export function isWin({ position, didNotFinish }: Finish, racers: number): boolean {
  return position === 1 && !didNotFinish && racers > 1;
}

export function raceNote(placing: Finish, past: PastRaces | null): string | null {
  if (placing.didNotFinish) return null;
  if (!past) return "your first race";
  if (isFastest(placing, past)) return "your fastest race yet";

  const wpm = Math.round(placing.wpm);
  const faster = wpm - Math.round(past.lastWpm);
  if (faster > 0) return `${faster} wpm faster than your last race`;

  const { weekAccuracy } = past;
  if (weekAccuracy > 0 && Math.floor(placing.accuracy * 100) > Math.floor(weekAccuracy * 100)) {
    return "your most accurate race this week";
  }
  const behind = Math.round(past.bestWpm) - wpm;
  return behind === 0 ? "matched your fastest race" : `${behind} wpm from your fastest race`;
}

export function celebrate(
  placing: Finish,
  racers: number,
  outcome: RaceOutcome | null,
): Moment | null {
  const change = outcome?.change;
  if (change && isHigherTitle(change.after.title, change.before.title)) return "rank";
  if (placing.didNotFinish) return null;
  if (isWin(placing, racers)) return "win";
  return outcome?.past && isFastest(placing, outcome.past) ? "best" : null;
}
