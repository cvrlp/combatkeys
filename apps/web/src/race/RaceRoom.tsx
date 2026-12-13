"use client";

import { useEffect, useState, type ReactNode } from "react";
import { GhostConsent } from "@/player/GhostConsent";
import { getPlayer, setGhostConsent } from "@/player/session";
import { ErrorCode, RacePhase } from "./gen/combatkeys/race/v1/race_pb";
import { RaceLobby } from "./RaceLobby";
import { RaceTrack } from "./RaceTrack";
import { useRaceRoom } from "./useRaceRoom";

const PHASE_NAME: Record<RacePhase, string> = {
  [RacePhase.UNSPECIFIED]: "connecting",
  [RacePhase.WAITING]: "waiting",
  [RacePhase.COUNTDOWN]: "countdown",
  [RacePhase.RACING]: "racing",
  [RacePhase.FINISHED]: "finished",
};

const CLOSED_BECAUSE: Partial<Record<ErrorCode, string>> = {
  [ErrorCode.ROOM_NOT_FOUND]: "This race room doesn't exist or has closed.",
  [ErrorCode.ROOM_FULL]: "This room is full.",
  [ErrorCode.REPLACED]: "You opened this room in another tab.",
};

const WARNING: Partial<Record<ErrorCode, string>> = {
  [ErrorCode.REJECTED_KEYSTROKES]:
    "Your keystrokes were rejected, so this race doesn't count for you.",
  [ErrorCode.STOPPED_TYPING]:
    "You didn't type for 30 seconds, so this race doesn't count for you.",
  [ErrorCode.INTERNAL]: "Couldn't start the race. Try again.",
};

type Entry = "checking" | "asking-consent" | "ready" | "failed";

interface RaceRoomProps {
  code: string;
  maxPlayers: number;
}

export function RaceRoom({ code, maxPlayers }: RaceRoomProps) {
  const [entry, setEntry] = useState<Entry>("checking");

  useEffect(() => {
    getPlayer().then(
      (player) => setEntry(player.ghostConsent === null ? "asking-consent" : "ready"),
      () => setEntry("failed"),
    );
  }, []);

  async function answerConsent(yes: boolean) {
    setEntry("checking");
    try {
      await setGhostConsent(yes);
      setEntry("ready");
    } catch {
      setEntry("failed");
    }
  }

  switch (entry) {
    case "checking":
      return <Connecting />;
    case "asking-consent":
      return (
        <div className="animate-fade-in">
          <GhostConsent onAnswer={answerConsent} />
        </div>
      );
    case "failed":
      return <Alert>Couldn&apos;t connect. Reload the page to try again.</Alert>;
    case "ready":
      return <JoinedRoom code={code} maxPlayers={maxPlayers} />;
  }
}

function JoinedRoom({ code, maxPlayers }: RaceRoomProps) {
  const { view, me, connection, serverToLocal, start, sendKeystroke, finish } = useRaceRoom(code);
  const { phase, race, error } = view;
  const [withGhosts, setWithGhosts] = useState(false);

  if (connection === "closed") {
    return (
      <Alert>
        {(error && CLOSED_BECAUSE[error.code]) ?? "Connection lost. Reload the page to rejoin."}
      </Alert>
    );
  }
  if (phase === RacePhase.UNSPECIFIED) return <Connecting />;

  const underWay = phase === RacePhase.COUNTDOWN || phase === RacePhase.RACING;
  const warning = error && WARNING[error.code];

  return (
    <section
      data-testid="race-room"
      data-phase={PHASE_NAME[phase]}
      className="flex w-full flex-1 flex-col justify-center gap-6"
    >
      {warning && <Alert>{warning}</Alert>}
      {!underWay && (
        <RaceLobby
          view={view}
          me={me}
          maxPlayers={maxPlayers}
          withGhosts={withGhosts}
          onGhostsChange={setWithGhosts}
          onStart={() => start(withGhosts)}
        />
      )}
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

function Connecting() {
  return <p className="animate-appear-late text-muted">Connecting...</p>;
}

function Alert({ children }: { children: ReactNode }) {
  return (
    <p role="alert" className="text-center text-lg text-error">
      {children}
    </p>
  );
}
