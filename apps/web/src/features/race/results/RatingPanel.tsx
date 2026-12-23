import { useEffect, useState } from "react";
import type { RatingChange, Standing } from "@/features/race/connection/raceState";
import type { RaceTitle } from "@/shared/api/client";
import { Burst } from "@/shared/components/Burst";
import { CountUp } from "@/shared/components/CountUp";
import { RankKey } from "@/shared/ranks/RankKey";
import { Climb, PlacementSteps } from "@/shared/ranks/RankProgress";
import { isHigherTitle, TITLES } from "@/shared/ranks/titles";

const FILL_AFTER_MS = 500;
const REVEAL_AFTER_MS = 1300;
const LETTER_MS = 55;

type Stage = "before" | "full" | "after";

function useStage(rising: boolean): Stage {
  const [stage, setStage] = useState<Stage>(() => {
    const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    return rising && !still ? "before" : "after";
  });
  useEffect(() => {
    if (!rising) return;
    const fill = setTimeout(
      () => setStage((now) => (now === "before" ? "full" : now)),
      FILL_AFTER_MS,
    );
    const reveal = setTimeout(() => setStage("after"), REVEAL_AFTER_MS);
    return () => {
      clearTimeout(fill);
      clearTimeout(reveal);
    };
  }, [rising]);
  return stage;
}

interface RatingPanelProps {
  change: RatingChange;
  note: string | null;
}

export function RatingPanel({ change: { before, after }, note }: RatingPanelProps) {
  const rising = isHigherTitle(after.title, before.title);
  const dropped = isHigherTitle(before.title, after.title);
  const stage = useStage(rising);
  const revealed = stage === "after";
  const revealing = rising && revealed;
  const { title } = revealed ? after : before;

  return (
    <section
      aria-label="rating"
      data-testid="rating-change"
      data-stage={stage}
      className="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-3 rounded-xl bg-stripe p-5 sm:gap-x-5 sm:pr-8"
    >
      <span className="relative -ml-2 sm:row-span-2 sm:ml-0">
        <RankKey title={title} pressed={revealing} className="block size-20 sm:size-26" />
        {revealing && (
          <>
            <span
              aria-hidden="true"
              className="absolute inset-0 animate-ring rounded-full border-2 border-accent-bright motion-reduce:hidden"
            />
            <Burst delayMs={100} className="top-1/2 left-1/2" />
          </>
        )}
      </span>
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 sm:self-end">
        <p className={`text-2xl ${title === "god_of_typing" ? "text-accent" : ""}`}>
          {title === null && "no rank yet"}
          {title !== null && (revealing ? <TypedName title={title} /> : TITLES[title])}
          {dropped && before.title && (
            <span className="text-sm whitespace-nowrap text-muted max-sm:block sm:ml-3">down from {TITLES[before.title]}</span>
          )}
        </p>
        <Rating before={before.rating} after={after.rating} />
      </div>
      <div className="col-span-2 flex flex-col gap-x-6 gap-y-1 sm:col-span-1 sm:col-start-2 sm:self-start">
        {revealed ? (
          <Progress key="after" standing={after} from={before.title === after.title ? before.rating : null} />
        ) : (
          <Progress key="before" standing={before} full={stage === "full"} />
        )}
        {note && (
          <p className="text-sm text-accent motion-safe:animate-rise sm:-mt-6 sm:text-right">{note}</p>
        )}
      </div>
    </section>
  );
}

interface ProgressProps {
  standing: Standing;
  from?: number | null;
  full?: boolean;
}

function Progress({ standing: { title, rating, next, races }, from, full }: ProgressProps) {
  if (title === null || rating === null) return <PlacementSteps races={races} />;
  return <Climb title={title} rating={rating} next={next} from={from ?? undefined} full={full} />;
}

function Rating({ before, after }: { before: number | null; after: number | null }) {
  if (after === null) return null;
  const gained = before === null ? 0 : after - before;
  return (
    <p className="text-xs text-muted">
      <span className="text-2xl tabular-nums text-accent">
        <CountUp from={before ?? 0} to={after} />
      </span>{" "}
      {gained !== 0 && (
        <span
          data-testid="rating-gained"
          className={`mx-1 text-base tabular-nums ${gained > 0 ? "text-accent-bright" : ""}`}
        >
          {gained > 0 ? `+${gained}` : `−${-gained}`}
        </span>
      )}{" "}
      rating
    </p>
  );
}

function TypedName({ title }: { title: RaceTitle }) {
  const name = TITLES[title];
  return (
    <>
      <span className="sr-only">{name}</span>
      <span aria-hidden="true">
        {[...name].map((letter, i) => (
          <span
            key={i}
            className="motion-safe:animate-type"
            style={{ animationDelay: `${i * LETTER_MS}ms` }}
          >
            {letter}
          </span>
        ))}
      </span>
    </>
  );
}
