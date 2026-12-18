"use client";

import { useEffect, useEffectEvent, useRef, useState, type ReactNode } from "react";
import { api, type Room } from "@/api/client";
import { Button } from "@/components/Button";
import { Alert, Connecting } from "@/components/Notice";
import { isTextEntry } from "@/typing/keyboard";
import { onRestartRequest } from "@/typing/restartRequest";
import { ErrorCode, RacePhase } from "./gen/combatkeys/race/v1/race_pb";
import { forgetRace, keepRace, keptRace } from "./keptRace";
import { QuickRaceLobby } from "./QuickRaceLobby";
import { RaceScreen, SIGNED_OUT, STANDINGS_STAY } from "./RaceScreen";
import { useRaceRoom } from "./useRaceRoom";

const MAX_TRIES = 3;

async function findRace(): Promise<Room | null> {
  const kept = keptRace();
  if (kept) return kept;
  try {
    const { data } = await api.POST("/v1/quick-race");
    return data ?? null;
  } catch {
    return null;
  }
}

export function QuickRace() {
  const [{ race, tries }, setSearch] = useState({ race: 1, tries: 1 });

  function raceAgain() {
    setSearch({ race: race + 1, tries: 1 });
  }

  useEffect(() => () => setSearch((last) => ({ race: last.race + 1, tries: 1 })), []);

  if (tries > MAX_TRIES) {
    return (
      <NoRace action="Try again" onRaceAgain={raceAgain}>
        Couldn&apos;t find a race.
      </NoRace>
    );
  }
  return (
    <Search
      key={`${race}-${tries}`}
      onFailed={() => setSearch({ race, tries: MAX_TRIES + 1 })}
      onMissed={() => setSearch({ race, tries: tries + 1 })}
      onRaceAgain={raceAgain}
    />
  );
}

interface SearchProps {
  onFailed: () => void;
  onMissed: () => void;
  onRaceAgain: () => void;
}

function Search({ onFailed, onMissed, onRaceAgain }: SearchProps) {
  const [found, setFound] = useState<Room | null>(null);
  const search = useRef<Promise<Room | null>>(null);

  const show = useEffectEvent((room: Room | null) => {
    if (room) setFound(room);
    else onFailed();
  });
  useEffect(() => {
    let wanted = true;
    search.current ??= findRace();
    void search.current.then((room) => {
      if (wanted) show(room);
    });
    return () => {
      wanted = false;
    };
  }, []);

  if (!found) return <Connecting />;
  return (
    <QuickRaceRoom
      found={found}
      onMissed={onMissed}
      onRaceAgain={onRaceAgain}
    />
  );
}

interface QuickRaceRoomProps {
  found: Room;
  onMissed: () => void;
  onRaceAgain: () => void;
}

function QuickRaceRoom({ found, onMissed, onRaceAgain }: QuickRaceRoomProps) {
  const room = useRaceRoom(found.code);
  const { phase, results, error } = room.view;
  const closed = room.connection === "closed";
  const waiting = phase === RacePhase.UNSPECIFIED || phase === RacePhase.WAITING;
  const missed =
    closed &&
    waiting &&
    (error?.code === ErrorCode.ROOM_FULL ||
      error?.code === ErrorCode.ROOM_NOT_FOUND ||
      error?.code === ErrorCode.RESTARTING);
  const keepStandings = results !== null && !!error && STANDINGS_STAY.includes(error.code);

  useEffect(() => {
    if (phase === RacePhase.COUNTDOWN || phase === RacePhase.RACING) keepRace(found);
    return forgetRace;
  }, [found, phase]);

  const reportMissed = useEffectEvent(() => onMissed());
  useEffect(() => {
    if (missed) reportMissed();
  }, [missed]);

  const onKeyDown = useEffectEvent((e: KeyboardEvent) => {
    if (e.key === "Escape" && results && !isTextEntry(e.target)) onRaceAgain();
  });
  useEffect(() => {
    const listener = (e: KeyboardEvent) => onKeyDown(e);
    window.addEventListener("keydown", listener);
    return () => window.removeEventListener("keydown", listener);
  }, []);

  useRestartRequest(() => {
    if (!waiting) onRaceAgain();
  });

  if (missed) return <Connecting />;
  if (closed && error?.code === ErrorCode.UNSUPPORTED_PROTOCOL) {
    return <Alert>The site has been updated. Reload the page to race.</Alert>;
  }
  if (closed && error?.code === ErrorCode.SIGNED_OUT) {
    return <Alert>{SIGNED_OUT}</Alert>;
  }
  if (closed && !keepStandings) {
    return (
      <NoRace action="Race again" onRaceAgain={onRaceAgain}>
        {error?.code === ErrorCode.REPLACED
          ? "You opened this race in another tab."
          : "Connection lost."}
      </NoRace>
    );
  }
  return (
    <RaceScreen room={room} cannotStart="Couldn't start the race. Trying again...">
      <QuickRaceLobby room={room} places={found.maxPlayers} onRaceAgain={onRaceAgain} />
    </RaceScreen>
  );
}

interface NoRaceProps {
  action: string;
  onRaceAgain: () => void;
  children: ReactNode;
}

function NoRace({ action, onRaceAgain, children }: NoRaceProps) {
  useRestartRequest(onRaceAgain);
  return (
    <div className="flex animate-fade-in flex-col items-center gap-4">
      <Alert>{children}</Alert>
      <Button look="primary" icon="refresh" onClick={onRaceAgain}>
        {action}
      </Button>
    </div>
  );
}

function useRestartRequest(onRequest: () => void) {
  const listener = useEffectEvent(() => onRequest());
  useEffect(() => onRestartRequest(() => listener()), []);
}
