import type { NextRaceTitle, Profile, RaceTitle } from "@/api/client";
import { RankKey } from "@/components/RankKey";
import { Readout } from "@/components/Readout";
import { NOTHING } from "./format";
import { PLACEMENT_RACES, TITLES, progressTo } from "./titles";

type RaceRecord = Profile["race"];

const HINT = "text-sm text-muted";

const BARS: Record<RaceTitle, string> = {
  keystarter: "bg-muted",
  typist: "bg-bronze",
  wordsmith: "bg-fg",
  typemaster: "bg-accent",
  god_of_typing: "bg-accent",
};

interface ClimbProps {
  title: RaceTitle;
  next: NextRaceTitle | null;
  rating: number;
}

function Placing({ races }: { races: number }) {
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

function Climb({ title, next, rating }: ClimbProps) {
  if (!next) return <p className={HINT}>the highest rank</p>;
  const left = next.rating - rating;
  return (
    <div className="flex flex-col gap-2">
      <div aria-hidden="true" className="h-1 rounded-full bg-line">
        <div
          className={`h-full rounded-full ${BARS[title]}`}
          style={{ width: `${progressTo(next, rating)}%` }}
        />
      </div>
      <p className={HINT}>
        {left} {left === 1 ? "point" : "points"} to {TITLES[next.title]}
      </p>
    </div>
  );
}

export function RacePanel({ race }: { race: RaceRecord }) {
  const { title, rating, next, rank, races, wins } = race;
  const ranked = title !== null && rating !== null;
  return (
    <section
      aria-label="races"
      className="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-5 rounded-xl bg-stripe p-5 sm:gap-x-5 sm:gap-y-3 lg:grid-cols-[auto_minmax(0,30rem)_1fr] lg:pr-8"
    >
      <RankKey title={title} className="-ml-2 size-20 sm:row-span-2 sm:ml-0 sm:size-26" />
      <div className="flex flex-col gap-x-4 gap-y-1 sm:flex-row sm:items-baseline sm:justify-between sm:self-end">
        <p className={`text-2xl ${title === "god_of_typing" ? "text-accent" : ""}`}>
          {ranked ? TITLES[title] : "no rank yet"}
        </p>
        {ranked && (
          <p className="text-xs text-muted">
            <span className="text-2xl tabular-nums text-accent">{rating}</span> rating
          </p>
        )}
      </div>
      <div className="col-span-2 sm:col-span-1 sm:col-start-2 sm:self-start">
        {ranked ? <Climb title={title} next={next} rating={rating} /> : <Placing races={races} />}
      </div>
      <dl className="col-span-2 flex justify-between gap-6 sm:col-span-1 sm:col-start-2 sm:justify-start sm:gap-16 lg:col-start-3 lg:row-span-2 lg:row-start-1 lg:justify-self-end">
        {ranked && <Readout label="place" value={rank === null ? NOTHING : `#${rank}`} />}
        <Readout label="races" value={races} />
        <Readout label="wins" value={wins} />
      </dl>
    </section>
  );
}
