import { applyKey, computeStats, createState, type EngineState, type Stats } from "@combatkeys/engine";
import { useRef, useState } from "react";

export interface TypingTest {
  state: EngineState;
  stats: Stats;
  onKey: (key: string) => void;
  reset: (nextText: string) => void;
}

export function useTypingTest(text: string): TypingTest {
  const [state, setState] = useState<EngineState>(() => createState(text));
  const startRef = useRef<number | null>(null);

  function onKey(key: string) {
    const now = performance.now();
    if (startRef.current === null) startRef.current = now;
    const t = Math.round(now - startRef.current);
    setState((current) => applyKey(current, { key, t }));
  }

  function reset(nextText: string) {
    startRef.current = null;
    setState(createState(nextText));
  }

  const stats = computeStats(state);
  return { state, stats, onKey, reset };
}
