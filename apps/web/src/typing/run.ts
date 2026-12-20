import {
  applyKey,
  applyWordsKey,
  BACKSPACE,
  computeStats,
  computeWordsStats,
  createState,
  createWordsState,
  timeUp,
  type EngineState,
  type KeystrokeEvent,
  type Stats,
  type WordsState,
} from "@combatkeys/engine";
import type { PassageTest, Test, WordTest } from "./fetchTest";

interface Recording {
  events: readonly KeystrokeEvent[];
  startedAt: number | null;
}

export interface PassageRun extends Recording {
  kind: "passage";
  test: PassageTest;
  state: EngineState;
}

export interface WordsRun extends Recording {
  kind: "words";
  test: WordTest;
  state: WordsState;
}

export type TestRun = PassageRun | WordsRun;

export function startTestRun(test: Test): TestRun {
  const recording: Recording = { events: [], startedAt: null };
  if ("text" in test) {
    return { ...recording, kind: "passage", test, state: createState(test.text.body) };
  }
  const limitMs = test.mode.kind === "time" ? test.mode.length * 1000 : 0;
  return { ...recording, kind: "words", test, state: createWordsState(test.words, limitMs) };
}

export function pressKey(run: TestRun, key: string, pressedAt: number): TestRun {
  if (run.state.finished) return run;
  if (run.startedAt === null && cannotStart(run, key)) return run;

  const startedAt = run.startedAt ?? pressedAt;
  const event = { key, t: Math.round(pressedAt - startedAt) };
  if (limitOf(run) > 0 && event.t >= limitOf(run)) return runOutOfTime(run);

  const recording: Recording = { events: [...run.events, event], startedAt };
  return run.kind === "passage"
    ? { ...run, ...recording, state: applyKey(run.state, event) }
    : { ...run, ...recording, state: applyWordsKey(run.state, event) };
}

export function runOutOfTime(run: TestRun): TestRun {
  if (run.kind === "passage" || run.startedAt === null) return run;
  const state = timeUp(run.state);
  return state === run.state ? run : { ...run, state };
}

export function liveStats(run: TestRun, seconds: number): Stats {
  const durationMs = Math.max(run.state.durationMs, seconds * 1000);
  return run.kind === "passage"
    ? computeStats({ ...run.state, durationMs })
    : computeWordsStats({ ...run.state, durationMs });
}

export function limitOf(run: TestRun): number {
  return run.kind === "passage" ? 0 : run.state.limitMs;
}

function cannotStart(run: TestRun, key: string): boolean {
  return key === BACKSPACE || (run.kind === "words" && key === " ");
}
