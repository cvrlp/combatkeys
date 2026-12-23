import { useCallback, useState } from "react";
import type { Racer } from "@/features/race/connection/raceState";
import { initials, labelledRacers } from "./position";

const LABEL_WIDTH_PX = 22;

interface RaceLineProps {
  racers: readonly Racer[];
  me: string | null;
  myLength: number;
  textLength: number;
}

export function RaceLine({ racers, me, myLength, textLength }: RaceLineProps) {
  const [measure, width] = useWidth();
  const others = racers.filter((racer) => racer.playerId !== me);
  const labelled = labelledRacers(others, (LABEL_WIDTH_PX / width) * textLength);

  return (
    <div ref={measure} className="relative h-16">
      <div className="absolute inset-x-0 top-1/2 h-0.5 -translate-y-1/2 rounded-full bg-line" />
      {others.map(({ playerId, nickname, ghostWpm, correctLength }) => (
        <Mark
          key={playerId}
          name={ghostWpm === null ? `${nickname}'s progress` : `${ghostWpm} WPM ghost's progress`}
          label={labelled.has(playerId) ? (ghostWpm ?? initials(nickname)) : ""}
          progress={correctLength / textLength}
          className={`top-1/2 flex-col-reverse pt-1 ${ghostWpm === null ? "text-caret" : "text-muted"}`}
        />
      ))}
      <Mark
        name="Your progress"
        label="you"
        progress={myLength / textLength}
        className="bottom-1/2 flex-col pb-1 text-accent"
      />
    </div>
  );
}

interface MarkProps {
  name: string;
  label: string | number;
  progress: number;
  className: string;
}

function Mark({ name, label, progress, className }: MarkProps) {
  return (
    <div
      role="progressbar"
      aria-label={name}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(progress * 100)}
      className={`absolute flex -translate-x-1/2 items-center gap-0.5 text-xs transition-[left] duration-150 motion-reduce:transition-none ${className}`}
      style={{ left: `${progress * 100}%` }}
    >
      <span aria-hidden="true">{label}</span>
      <span className="h-2.5 w-0.5 rounded-full bg-current" />
    </div>
  );
}

function useWidth() {
  const [width, setWidth] = useState(0);
  const measure = useCallback((element: HTMLElement | null) => {
    if (!element) return;
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  return [measure, width] as const;
}
