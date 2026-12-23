import type { NextRaceTitle, RaceTitle } from "@/shared/api/client";
import { PLACEMENT_RACES, TITLES, progressTo } from "./titles";

const HINT = "text-sm text-muted";

const BARS: Record<RaceTitle, string> = {
  keystarter: "bg-muted",
  typist: "bg-bronze",
  wordsmith: "bg-fg",
  typemaster: "bg-accent",
  god_of_typing: "bg-accent",
};

export function PlacementSteps({ races }: { races: number }) {
  const left = PLACEMENT_RACES - races;
  return (
    <div className="flex flex-col gap-2">
      <div aria-hidden="true" className="flex gap-1">
        {Array.from({ length: PLACEMENT_RACES }, (_, i) => (
          <span key={i} className={`h-1 flex-1 rounded-full ${i < races ? "bg-accent" : "bg-line"}`} />
        ))}
      </div>
      <p className={HINT}>
        {left} more rated {left === 1 ? "race" : "races"} to get a rank
      </p>
    </div>
  );
}

interface ClimbProps {
  title: RaceTitle;
  next: NextRaceTitle | null;
  rating: number;
  from?: number;
  full?: boolean;
}

export function Climb({ title, next, rating, from, full }: ClimbProps) {
  if (!next) return <p className={HINT}>the highest rank</p>;
  const left = next.rating - rating;
  return (
    <div className="flex flex-col gap-2">
      <div aria-hidden="true" className="h-1 overflow-hidden rounded-full bg-line">
        <div
          className={`h-full rounded-full transition-[width] duration-700 motion-reduce:transition-none ${BARS[title]} ${from === undefined ? "" : "motion-safe:animate-fill"}`}
          style={{
            width: full ? "100%" : `${progressTo(next, rating)}%`,
            "--from": from === undefined ? undefined : `${progressTo(next, from)}%`,
          }}
        />
      </div>
      <p className={HINT}>
        {left} {left === 1 ? "point" : "points"} to {TITLES[next.title]}
      </p>
    </div>
  );
}
