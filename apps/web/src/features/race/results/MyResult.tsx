import type { Placing } from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { Burst } from "@/shared/components/Burst";
import { CountUp } from "@/shared/components/CountUp";
import { Crown } from "@/shared/components/Crown";
import { Readout } from "@/shared/components/Readout";
import type { Moment } from "./celebration";

const ORDINALS = ["1st", "2nd", "3rd"];

interface MyResultProps {
  placing: Placing;
  racers: number;
  moment: Moment | null;
}

export function MyResult({ placing, racers, moment }: MyResultProps) {
  const { didNotFinish, position, wpm, accuracy, durationMs } = placing;
  if (didNotFinish) {
    return (
      <>
        <Readout label="place" value="DNF" />
        <Readout label="wpm" value="-" />
        <Readout label="accuracy" value="-" />
        <Readout label="time" value="-" />
      </>
    );
  }
  return (
    <>
      <Readout
        label="place"
        value={ORDINALS[position - 1] ?? `${position}th`}
        before={
          racers > 1 && (
            <span className="relative mr-2 inline-block motion-safe:animate-drop">
              <Crown position={position} className="-mt-1 inline size-7" />
              {moment === "win" && <Burst delayMs={550} className="top-1/2 left-1/2" />}
            </span>
          )
        }
      />
      <Readout
        label="wpm"
        value={<CountUp to={wpm} />}
        before={moment === "best" && <Burst delayMs={700} className="top-1/2 left-1/2" />}
      />
      <Readout label="accuracy" value={<CountUp to={Math.floor(accuracy * 100)} suffix="%" />} />
      <Readout label="time" value={`${Math.round(durationMs / 1000)}s`} />
    </>
  );
}
