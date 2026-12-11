import {
  applyKey,
  computeStats,
  createState,
  type EngineState,
  type KeystrokeEvent,
  type Stats,
} from "@combatkeys/engine";
import { useRef, useState } from "react";

export interface Run {
  state: EngineState;
  events: readonly KeystrokeEvent[];
}

export interface TypingTest {
  state: EngineState;
  stats: Stats;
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

export function useTypingTest(text: string): TypingTest {
  const [run, setRun] = useState(() => startRun(text));
  const startRef = useRef<number | null>(null);

  function onKey(key: string) {
    const now = performance.now();
    if (startRef.current === null) startRef.current = now;
    const t = Math.round(now - startRef.current);
    setRun((current) => recordKey(current, { key, t }));
  }

  function reset(nextText: string) {
    startRef.current = null;
    setRun(startRun(nextText));
  }

  const stats = computeStats(run.state);
  return { state: run.state, stats, events: run.events, onKey, reset };
}
