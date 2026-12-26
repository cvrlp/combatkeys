import type { ReactNode } from "react";
import type { RaceRoomState } from "@/features/race/connection/useRaceRoom";
import { ErrorCode, RacePhase } from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { RaceTrack } from "@/features/race/track/RaceTrack";
import { Alert, Connecting, Reconnecting } from "@/shared/components/Notice";
import { UPDATING } from "./wording";

const PHASE_NAME: Record<RacePhase, string> = {
  [RacePhase.UNSPECIFIED]: "connecting",
  [RacePhase.WAITING]: "waiting",
  [RacePhase.COUNTDOWN]: "countdown",
  [RacePhase.RACING]: "racing",
  [RacePhase.FINISHED]: "finished",
};

export const SIGNED_OUT = "You were signed out. Reload the page to race as a guest.";

export const STANDINGS_STAY = [ErrorCode.RESTARTING, ErrorCode.ROOM_NOT_FOUND];

const WARNING: Partial<Record<ErrorCode, string>> = {
  [ErrorCode.REJECTED_KEYSTROKES]:
    "Your keystrokes were rejected, so this race doesn't count for you.",
  [ErrorCode.STOPPED_TYPING]:
    "You didn't type for 30 seconds, so this race doesn't count for you.",
  [ErrorCode.AWAY_TOO_LONG]:
    "You were away for more than 15 seconds, so this race doesn't count for you.",
  [ErrorCode.RESTARTING]: UPDATING,
  [ErrorCode.ROOM_NOT_FOUND]: "This room has closed.",
};

interface RaceScreenProps {
  room: RaceRoomState;
  cannotStart: string;
  children: ReactNode;
}

export function RaceScreen({ room, cannotStart, children }: RaceScreenProps) {
  const { view, typed, me, connection, serverToLocal, pressKey } = room;
  const { phase, race, error } = view;
  if (phase === RacePhase.UNSPECIFIED) return <Connecting />;

  const underWay = phase === RacePhase.COUNTDOWN || phase === RacePhase.RACING;
  const racing = underWay && race !== null && typed !== null;
  const reconnecting = connection === "reconnecting";
  const warning =
    error && (error.code === ErrorCode.INTERNAL ? cannotStart : WARNING[error.code]);

  return (
    <section
      data-testid="race-room"
      data-phase={PHASE_NAME[phase]}
      data-connection={connection}
      className="flex w-full flex-1 flex-col justify-center gap-6"
    >
      {warning && <Alert>{warning}</Alert>}
      {!underWay && children}
      {racing && (
        <RaceTrack
          key={race.id}
          race={race}
          me={me}
          startsAt={serverToLocal(race.startAt)}
          state={typed}
          reconnecting={reconnecting}
          onKey={pressKey}
        />
      )}
      {underWay && !racing && (
        <p className="text-center text-lg">
          A race is in progress. You&apos;ll join the next one.
        </p>
      )}
      {reconnecting && !racing && <Reconnecting />}
    </section>
  );
}
