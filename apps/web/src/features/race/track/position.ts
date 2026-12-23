import type { Racer } from "@/features/race/connection/raceState";

export function livePlace(
  racers: readonly Racer[],
  me: string | null,
  myLength: number,
  myDurationMs: number | null,
): number | null {
  if (myLength === 0) return null;
  const ahead = racers.filter(({ playerId, correctLength, finish }) => {
    if (playerId === me) return false;
    if (myDurationMs === null) return correctLength > myLength;
    return finish !== null && finish.durationMs < myDurationMs;
  });
  return ahead.length + 1;
}

export function initials(nickname: string): string {
  const capitals = nickname.match(/[A-Z]/g) ?? [];
  const letters = capitals.length >= 2 ? capitals.join("") : nickname;
  return letters.slice(0, 2).toUpperCase();
}

export function labelledRacers(racers: readonly Racer[], minGap: number): Set<string> {
  const labelled = new Set<string>();
  let lastLabel = Infinity;
  for (const racer of racers.toSorted((a, b) => b.correctLength - a.correctLength)) {
    if (lastLabel - racer.correctLength < minGap) continue;
    labelled.add(racer.playerId);
    lastLabel = racer.correctLength;
  }
  return labelled;
}
