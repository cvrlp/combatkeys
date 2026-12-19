import { BACKSPACE, type KeystrokeEvent } from "./engine";

const SECOND_MS = 1000;

export function consistency(events: readonly KeystrokeEvent[], durationMs: number): number {
  const seconds = Math.floor(durationMs / SECOND_MS);
  if (seconds < 2) return 100;

  const counts = new Array<number>(seconds).fill(0);
  for (const { key, t } of events) {
    const second = Math.floor(t / SECOND_MS);
    if (key !== BACKSPACE && second < seconds) counts[second] = (counts[second] ?? 0) + 1;
  }

  const average = counts.reduce((sum, count) => sum + count, 0) / seconds;
  if (average === 0) return 0;

  const variance = counts.reduce((sum, count) => sum + (count - average) ** 2, 0) / seconds;
  return 100 * Math.max(0, 1 - Math.sqrt(variance) / average);
}
