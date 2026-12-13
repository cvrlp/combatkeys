import { Readout } from "@/components/Readout";
import type { Placing } from "./gen/combatkeys/race/v1/race_pb";

const ORDINALS = ["1st", "2nd", "3rd"];

export function MyResult({ placing }: { placing: Placing }) {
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
      <Readout label="place" value={ORDINALS[position - 1] ?? `${position}th`} />
      <Readout label="wpm" value={Math.round(wpm)} />
      <Readout label="accuracy" value={`${Math.floor(accuracy * 100)}%`} />
      <Readout label="time" value={`${Math.round(durationMs / 1000)}s`} />
    </>
  );
}
