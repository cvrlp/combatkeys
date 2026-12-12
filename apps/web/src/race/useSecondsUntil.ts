import { useEffect, useState } from "react";
import { localNow } from "./clock";

const TICK_MS = 50;

function secondsUntil(time: number): number {
  return Math.max(0, Math.ceil((time - localNow()) / 1000));
}

export function useSecondsUntil(time: number): number {
  const [seconds, setSeconds] = useState(() => secondsUntil(time));
  const done = seconds === 0;

  useEffect(() => {
    if (done) return;
    const timer = setInterval(() => setSeconds(secondsUntil(time)), TICK_MS);
    return () => clearInterval(timer);
  }, [time, done]);

  return seconds;
}
