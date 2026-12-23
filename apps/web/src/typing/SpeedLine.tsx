import { useState, type PointerEvent } from "react";
import type { SpeedPoint } from "./speedOverTime";

const SMALLEST_RANGE = 20;
const MARGIN = 0.1;

export interface Mark {
  label: "best" | "average";
  wpm: number;
}

interface SpeedLineProps {
  points: readonly SpeedPoint[];
  mark: Mark;
}

export function SpeedLine({ points, mark }: SpeedLineProps) {
  const [pointed, setPointed] = useState<number | null>(null);
  const speeds = points.map(({ wpm }) => wpm);
  const { bottom, top } = scale([...speeds, mark.wpm]);
  const x = (i: number) => (100 * i) / (points.length - 1);
  const y = (wpm: number) => (100 * (top - wpm)) / (top - bottom);
  const point = pointed === null ? undefined : points[pointed];

  function pointAt(e: PointerEvent<HTMLDivElement>) {
    const { left, width } = e.currentTarget.getBoundingClientRect();
    const share = Math.min(1, Math.max(0, (e.clientX - left) / width));
    setPointed(Math.round(share * (points.length - 1)));
  }

  return (
    <div className="flex size-full gap-3 text-xs text-muted">
      <div
        role="img"
        aria-label={`Your speed went from ${lowest(speeds)} to ${highest(speeds)} wpm. Your ${mark.label} is ${Math.round(mark.wpm)} wpm.`}
        data-testid="speed-line"
        onPointerMove={pointAt}
        onPointerLeave={() => setPointed(null)}
        className="relative min-w-0 flex-1"
      >
        <span
          className="absolute inset-x-0 border-t border-dashed border-muted/60"
          style={{ top: `${y(mark.wpm)}%` }}
        />
        <svg
          viewBox="0 0 100 100"
          preserveAspectRatio="none"
          className="absolute inset-0 size-full overflow-visible fill-none stroke-accent motion-safe:animate-reveal"
        >
          <polyline
            points={points.map(({ wpm }, i) => `${x(i)},${y(wpm)}`).join(" ")}
            strokeWidth="2.5"
            strokeLinecap="round"
            strokeLinejoin="round"
            vectorEffect="non-scaling-stroke"
          />
        </svg>
        {point && pointed !== null && (
          <>
            <span
              className="absolute size-2.5 -translate-1/2 rounded-full bg-accent-bright ring-2 ring-surface"
              style={{ left: `${x(pointed)}%`, top: `${y(point.wpm)}%` }}
            />
            <span
              data-testid="speed-at"
              className="absolute -translate-x-1/2 -translate-y-8 rounded bg-raised px-1.5 py-0.5 whitespace-nowrap text-fg"
              style={{ left: `clamp(3rem, ${x(pointed)}%, 100% - 3rem)`, top: `${y(point.wpm)}%` }}
            >
              {Math.round(point.wpm)} wpm at {Math.round(point.ms / 1000)}s
            </span>
          </>
        )}
      </div>
      <div className="relative w-18 shrink-0">
        <span
          data-testid="speed-mark"
          className="absolute -translate-y-1/2 whitespace-nowrap"
          style={{ top: `${y(mark.wpm)}%` }}
        >
          {mark.label} {Math.round(mark.wpm)}
        </span>
      </div>
    </div>
  );
}

function scale(speeds: number[]) {
  const low = Math.min(...speeds);
  const high = Math.max(...speeds);
  const range = Math.max(SMALLEST_RANGE, high - low);
  const middle = (low + high) / 2;
  const reach = range * (0.5 + MARGIN);
  return { bottom: middle - reach, top: middle + reach };
}

function lowest(speeds: number[]) {
  return Math.round(Math.min(...speeds));
}

function highest(speeds: number[]) {
  return Math.round(Math.max(...speeds));
}
