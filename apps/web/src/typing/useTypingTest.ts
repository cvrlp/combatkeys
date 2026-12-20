import type { Stats } from "@combatkeys/engine";
import { useEffect, useState } from "react";
import type { Test } from "./fetchTest";
import { limitOf, liveStats, pressKey, runOutOfTime, startTestRun, type TestRun } from "./run";
import { useSeconds } from "./useSeconds";

export interface TypingTest {
  run: TestRun;
  stats: Stats;
  seconds: number;
  onKey: (key: string, pressedAt: number) => void;
  reset: (nextTest: Test) => void;
}

export function useTypingTest(test: Test, changing: boolean): TypingTest {
  const [run, setRun] = useState(() => startTestRun(test));
  const runningSince = run.state.finished ? null : run.startedAt;
  const limitMs = limitOf(run);
  const ticking = useSeconds(runningSince);

  useEffect(() => {
    if (changing || runningSince === null || limitMs === 0) return;
    const left = runningSince + limitMs - performance.now();
    const timer = setTimeout(() => setRun(runOutOfTime), left);
    return () => clearTimeout(timer);
  }, [changing, runningSince, limitMs]);

  function onKey(key: string, pressedAt: number) {
    setRun((current) => pressKey(current, key, pressedAt));
  }

  function reset(nextTest: Test) {
    setRun(startTestRun(nextTest));
  }

  const stats = liveStats(run, ticking);
  return { run, stats, seconds: Math.floor(stats.durationMs / 1000), onKey, reset };
}
