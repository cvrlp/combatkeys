import {
  applyKey,
  BACKSPACE,
  computeStats,
  createState,
  type EngineState,
  type KeystrokeEvent,
  type Stats,
} from "@combatkeys/engine";
import { useState } from "react";
import { useSeconds } from "./useSeconds";

export interface Run {
  state: EngineState;
  events: readonly KeystrokeEvent[];
}

export interface SoloRun extends Run {
  startedAt: number | null;
}

export interface TypingTest {
  state: EngineState;
  stats: Stats;
  seconds: number;
  events: readonly KeystrokeEvent[];
  onKey: (key: string) => void;
  reset: (nextText: string) => void;
}

export function startRun(text: string): Run {
  return { state: createState(text), events: [] };
}

export function recordKey(run: Run, event: KeystrokeEvent): Run {
  if (run.state.finished) return run;
  return { state: applyKey(run.state, event), events: [...run.events, event] };
}

export function startSoloRun(text: string): SoloRun {
  return { ...startRun(text), startedAt: null };
}

export function pressKey(run: SoloRun, key: string, now: number): SoloRun {
  if (run.state.finished) return run;
  if (run.startedAt === null && key === BACKSPACE) return run;
  const startedAt = run.startedAt ?? now;
  return { ...recordKey(run, { key, t: Math.round(now - startedAt) }), startedAt };
}

export function useTypingTest(text: string): TypingTest {
  const [run, setRun] = useState(() => startSoloRun(text));
  const { state, events, startedAt } = run;
  const ticking = useSeconds(state.finished ? null : startedAt);

  function onKey(key: string) {
    const now = performance.now();
    setRun((current) => pressKey(current, key, now));
  }

  function reset(nextText: string) {
    setRun(startSoloRun(nextText));
  }

  const durationMs = Math.max(state.durationMs, ticking * 1000);
  const stats = computeStats({ ...state, durationMs });
  const seconds = Math.floor(durationMs / 1000);
  return { state, stats, seconds, events, onKey, reset };
}
