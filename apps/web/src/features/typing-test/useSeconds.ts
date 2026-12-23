import { useCallback, useSyncExternalStore } from "react";

const TICK_MS = 50;

export function useSeconds(startedAt: number | null): number {
  const subscribe = useCallback(
    (onTick: () => void) => {
      if (startedAt === null) return () => {};
      const timer = setInterval(onTick, TICK_MS);
      return () => clearInterval(timer);
    },
    [startedAt],
  );

  return useSyncExternalStore(
    subscribe,
    () => (startedAt === null ? 0 : Math.floor((performance.now() - startedAt) / 1000)),
    () => 0,
  );
}
