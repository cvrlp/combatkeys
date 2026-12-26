import type { Profile } from "@/shared/api/client";
import { Readout } from "@/shared/components/Readout";
import { NOTHING } from "@/shared/lib/format";
import { RankInfo } from "./RankInfo";
import { RankKey } from "./RankKey";
import { Climb, PlacementSteps } from "./RankProgress";
import { TITLES } from "./titles";

type RaceRecord = Profile["race"];

export function RacePanel({ race, mine }: { race: RaceRecord; mine?: boolean }) {
  const { title, rating, next, rank, races, wins } = race;
  const ranked = title !== null && rating !== null;
  return (
    <section
      aria-label="races"
      className="relative grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-5 rounded-xl bg-stripe p-5 sm:gap-x-5 sm:gap-y-3 lg:grid-cols-[auto_minmax(0,30rem)_1fr] lg:pr-8"
    >
      <RankKey title={title} className="-ml-2 size-20 sm:row-span-2 sm:ml-0 sm:size-26" />
      <div className="flex flex-col gap-x-4 gap-y-1 sm:flex-row sm:items-baseline sm:justify-between sm:self-end">
        <div className="flex flex-wrap items-baseline gap-x-4 sm:relative">
          <p className={`text-2xl ${title === "god_of_typing" ? "text-accent" : ""}`}>
            {ranked ? TITLES[title] : "no rank yet"}
          </p>
          <RankInfo title={title} mine={mine} />
        </div>
        {ranked && (
          <p className="text-xs text-muted">
            <span className="text-2xl tabular-nums text-accent">{rating}</span> rating
          </p>
        )}
      </div>
      <div className="col-span-2 sm:col-span-1 sm:col-start-2 sm:self-start">
        {ranked ? <Climb title={title} next={next} rating={rating} /> : <PlacementSteps races={races} />}
      </div>
      <dl className="col-span-2 flex justify-between gap-6 sm:col-span-1 sm:col-start-2 sm:justify-start sm:gap-16 lg:col-start-3 lg:row-span-2 lg:row-start-1 lg:justify-self-end">
        {ranked && <Readout label="place" value={rank === null ? NOTHING : `#${rank}`} />}
        <Readout label="races" value={races} />
        <Readout label="wins" value={wins} />
      </dl>
    </section>
  );
}
