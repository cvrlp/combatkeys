import type { ReactNode } from "react";
import { Alert, Connecting } from "@/components/Notice";
import { ErrorCode, RacePhase } from "./gen/combatkeys/race/v1/race_pb";
import { RaceTrack } from "./RaceTrack";
import type { RaceRoomState } from "./useRaceRoom";

const PHASE_NAME: Record<RacePhase, string> = {
  [RacePhase.UNSPECIFIED]: "connecting",
  [RacePhase.WAITING]: "waiting",
  [RacePhase.COUNTDOWN]: "countdown",
  [RacePhase.RACING]: "racing",
  [RacePhase.FINISHED]: "finished",
};

const WARNING: Partial<Record<ErrorCode, string>> = {
  [ErrorCode.REJECTED_KEYSTROKES]:
    "Your keystrokes were rejected, so this race doesn't count for you.",
  [ErrorCode.STOPPED_TYPING]:
    "You didn't type for 30 seconds, so this race doesn't count for you.",
};

interface RaceScreenProps {
  room: RaceRoomState;
  cannotStart: string;
  children: ReactNode;
}

export function RaceScreen({ room, cannotStart, children }: RaceScreenProps) {
  const { view, me, serverToLocal, sendKeystroke, finish } = room;
  const { phase, race, error } = view;
  if (phase === RacePhase.UNSPECIFIED) return <Connecting />;

  const underWay = phase === RacePhase.COUNTDOWN || phase === RacePhase.RACING;
  const warning =
    error && (error.code === ErrorCode.INTERNAL ? cannotStart : WARNING[error.code]);

  return (
    <section
      data-testid="race-room"
      data-phase={PHASE_NAME[phase]}
      className="flex w-full flex-1 flex-col justify-center gap-6"
    >
      {warning && <Alert>{warning}</Alert>}
      {!underWay && children}
      {underWay && race && (
        <RaceTrack
          key={race.id}
          race={race}
          me={me}
          startsAt={serverToLocal(race.startAt)}
          onKey={sendKeystroke}
          onFinish={finish}
        />
      )}
      {underWay && !race && (
        <p className="text-center text-lg">
          A race is in progress. You&apos;ll join the next one.
        </p>
      )}
    </section>
  );
}
