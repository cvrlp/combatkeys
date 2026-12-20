import { computeStats, type EngineState } from "@combatkeys/engine";
import { useEffect, useEffectEvent } from "react";
import { Reconnecting } from "@/components/Notice";
import { Readout } from "@/components/Readout";
import { toEngineKey } from "@/typing/keyboard";
import { PassageView } from "@/typing/PassageView";
import { useFocusMode } from "@/typing/useFocusMode";
import { livePlace } from "./position";
import { RaceLine } from "./RaceLine";
import type { Race } from "./raceState";
import { useSecondsUntil } from "./useSecondsUntil";

interface RaceTrackProps {
  race: Race;
  me: string | null;
  startsAt: number;
  state: EngineState;
  reconnecting: boolean;
  onKey: (key: string, pressedAt: number) => void;
}

export function RaceTrack({ race, me, startsAt, state, reconnecting, onKey }: RaceTrackProps) {
  const secondsLeft = useSecondsUntil(startsAt);
  const hidePage = useFocusMode(!state.finished);
  const stats = computeStats(state);
  const place = livePlace(
    race.racers,
    me,
    state.correctLength,
    state.finished ? stats.durationMs : null,
  );

  const onKeyDown = useEffectEvent((e: KeyboardEvent) => {
    const key = toEngineKey(e);
    if (key === null) return;
    e.preventDefault();
    hidePage();
    onKey(key, e.timeStamp);
  });

  useEffect(() => {
    const listener = (e: KeyboardEvent) => onKeyDown(e);
    window.addEventListener("keydown", listener);
    return () => window.removeEventListener("keydown", listener);
  }, []);

  return (
    <div className="grid flex-1 animate-fade-in grid-cols-1 grid-rows-[4fr_auto_5fr] gap-6">
      <div className="space-y-4 self-end">
        <dl className="flex gap-8 sm:gap-16">
          {secondsLeft > 0 ? (
            <Readout label="starts in" value={secondsLeft} testId="countdown" />
          ) : (
            <>
              <Readout
                label="place"
                value={`${place ?? "-"} / ${race.racers.length}`}
                testId="race-place"
              />
              <Readout label="wpm" value={Math.round(stats.wpm)} />
              <Readout label="accuracy" value={`${Math.floor(stats.accuracy * 100)}%`} />
            </>
          )}
        </dl>
        <RaceLine
          racers={race.racers}
          me={me}
          myLength={state.correctLength}
          textLength={race.text.length}
        />
      </div>
      <PassageView state={state} textId={race.textId} ready={secondsLeft === 0} />
      {reconnecting && <Reconnecting />}
      {state.finished && !reconnecting && (
        <p className="animate-appear-late text-sm text-muted">Waiting for the other racers...</p>
      )}
    </div>
  );
}
