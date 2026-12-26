"use client";

import { useState } from "react";
import { newRoomView } from "@/features/race/connection/raceState";
import { useRaceRoom } from "@/features/race/connection/useRaceRoom";
import { ErrorCode, RacePhase } from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { RaceLobby } from "@/features/race/lobby/RaceLobby";
import { Alert } from "@/shared/components/Notice";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";
import { RaceScreen, SIGNED_OUT, STANDINGS_STAY } from "./RaceScreen";
import { ROOM_GONE, UPDATING } from "./wording";

const CLOSED_BECAUSE: Partial<Record<ErrorCode, string>> = {
  [ErrorCode.ROOM_NOT_FOUND]: ROOM_GONE,
  [ErrorCode.ROOM_FULL]: "This room is full.",
  [ErrorCode.REPLACED]: "You opened this room in another tab.",
  [ErrorCode.UNSUPPORTED_PROTOCOL]: "The site has been updated. Reload the page to race.",
  [ErrorCode.RESTARTING]: UPDATING,
  [ErrorCode.SIGNED_OUT]: SIGNED_OUT,
};

interface RaceRoomProps {
  code: string;
  maxPlayers: number;
  justMade?: boolean;
}

export function RaceRoom({ code, maxPlayers, justMade }: RaceRoomProps) {
  const joined = useRaceRoom(code);
  const player = useKnownPlayer();
  const arriving = justMade && player && joined.view.phase === RacePhase.UNSPECIFIED;
  const room = arriving
    ? { ...joined, me: player.id, view: { ...newRoomView(code, player), error: joined.view.error } }
    : joined;
  const { view, me, connection, start } = room;
  const [withGhosts, setWithGhosts] = useState(false);
  const closed = connection === "closed";
  const keepStandings =
    view.results !== null && !!view.error && STANDINGS_STAY.includes(view.error.code);

  if (closed && !keepStandings) {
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
        closed={closed}
        withGhosts={withGhosts}
        onGhostsChange={setWithGhosts}
        onStart={() => start(withGhosts)}
      />
    </RaceScreen>
  );
}
