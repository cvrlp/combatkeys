import {
  applyKey,
  applyWordsKey,
  createState,
  createWordsState,
  scoredCharacters,
  wordsPerMinute,
} from "@combatkeys/engine";
import type { TestRun } from "./run";

const STEPS = 40;
const SHORTEST_WINDOW_MS = 3000;
const WINDOWS_PER_TEST = 10;

export interface SpeedPoint {
  ms: number;
  wpm: number;
}

interface Moment {
  t: number;
  characters: number;
}

export function speedOverTime(run: TestRun): SpeedPoint[] {
  const { durationMs } = run.state;
  if (durationMs === 0) return [];
  const moments = scoredOverTime(run);
  const reach = Math.max(SHORTEST_WINDOW_MS, durationMs / WINDOWS_PER_TEST) / 2;
  return Array.from({ length: STEPS + 1 }, (_, i) => {
    const ms = (durationMs * i) / STEPS;
    const from = Math.max(0, ms - reach);
    const to = Math.min(durationMs, ms + reach);
    const characters = charactersAt(moments, to) - charactersAt(moments, from);
    return { ms, wpm: Math.max(0, wordsPerMinute(characters, to - from)) };
  });
}

function scoredOverTime(run: TestRun): Moment[] {
  if (run.kind === "passage") {
    let state = createState(run.state.text);
    return run.events.map((event) => {
      state = applyKey(state, event);
      return { t: event.t, characters: state.correctLength };
    });
  }
  let state = createWordsState(run.state.words, run.state.limitMs);
  return run.events.map((event) => {
    state = applyWordsKey(state, event);
    return { t: event.t, characters: scoredCharacters(state) };
  });
}

function charactersAt(moments: readonly Moment[], ms: number): number {
  if (ms === 0) return 0;
  return moments.findLast(({ t }) => t <= ms)?.characters ?? 0;
}
