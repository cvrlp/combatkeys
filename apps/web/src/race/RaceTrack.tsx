import { computeStats, type KeystrokeEvent } from "@combatkeys/engine";
import { useEffect, useEffectEvent, useState } from "react";
import { Readout } from "@/components/Readout";
import { toEngineKey } from "@/typing/keyboard";
import { PassageView } from "@/typing/PassageView";
import { useFocusMode } from "@/typing/useFocusMode";
import { recordKey, startRun } from "@/typing/useTypingTest";
import { localNow } from "./clock";
import { livePlace } from "./position";
import { RaceLine } from "./RaceLine";
import type { Race } from "./raceState";
import { useSecondsUntil } from "./useSecondsUntil";

interface RaceTrackProps {
  race: Race;
  me: string | null;
  startsAt: number;
  onKey: (keystroke: KeystrokeEvent) => void;
  onFinish: () => void;
}

export function RaceTrack({ race, me, startsAt, onKey, onFinish }: RaceTrackProps) {
  const [{ state }, setRun] = useState(() => startRun(race.text));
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
    const t = Math.round(localNow() - startsAt);
    if (t < 0 || state.finished) return;
    setRun((run) => recordKey(run, { key, t }));
    onKey({ key, t });
  });

  const onFinished = useEffectEvent(() => onFinish());

  useEffect(() => {
    const listener = (e: KeyboardEvent) => onKeyDown(e);
    window.addEventListener("keydown", listener);
    return () => window.removeEventListener("keydown", listener);
  }, []);

  useEffect(() => {
    if (state.finished) onFinished();
  }, [state.finished]);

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
      {state.finished && (
        <p className="animate-appear-late text-sm text-muted">Waiting for the other racers...</p>
      )}
    </div>
  );
}
