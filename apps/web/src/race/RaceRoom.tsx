"use client";

import { useState } from "react";
import { Alert } from "@/components/Notice";
import { ErrorCode } from "./gen/combatkeys/race/v1/race_pb";
import { RaceLobby } from "./RaceLobby";
import { RaceScreen } from "./RaceScreen";
import { useRaceRoom } from "./useRaceRoom";

const CLOSED_BECAUSE: Partial<Record<ErrorCode, string>> = {
  [ErrorCode.ROOM_NOT_FOUND]: "This race room doesn't exist or has closed.",
  [ErrorCode.ROOM_FULL]: "This room is full.",
  [ErrorCode.REPLACED]: "You opened this room in another tab.",
  [ErrorCode.UNSUPPORTED_PROTOCOL]: "The site has been updated. Reload the page to race.",
};

interface RaceRoomProps {
  code: string;
  maxPlayers: number;
}

export function RaceRoom({ code, maxPlayers }: RaceRoomProps) {
  const room = useRaceRoom(code);
  const { view, me, connection, start } = room;
  const [withGhosts, setWithGhosts] = useState(false);

  if (connection === "closed") {
    return (
      <Alert>
        {(view.error && CLOSED_BECAUSE[view.error.code]) ??
          "Connection lost. Reload the page to rejoin."}
      </Alert>
    );
  }
  return (
    <RaceScreen room={room} cannotStart="Couldn't start the race. Try again.">
      <RaceLobby
        view={view}
        me={me}
        maxPlayers={maxPlayers}
        withGhosts={withGhosts}
        onGhostsChange={setWithGhosts}
        onStart={() => start(withGhosts)}
      />
    </RaceScreen>
  );
}
