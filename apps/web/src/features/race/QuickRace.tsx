"use client";

import { useEffect, useEffectEvent, useRef, useState } from "react";
import { forgetRace, keepRace, keptRace } from "@/features/race/connection/keptRace";
import { useRaceRoom } from "@/features/race/connection/useRaceRoom";
import { ErrorCode, RacePhase } from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { QuickRaceLobby } from "@/features/race/lobby/QuickRaceLobby";
import { api, type Room } from "@/shared/api/client";
import { Alert, Connecting } from "@/shared/components/Notice";
import { onRestartRequest } from "@/shared/lib/restartRequest";
import { PlayerGate } from "@/shared/player/PlayerGate";
import { isTextEntry } from "@/shared/typing/keyboard";
import { NoRace } from "./NoRace";
import { RaceScreen, SIGNED_OUT, STANDINGS_STAY } from "./RaceScreen";
import { RaceStart } from "./RaceStart";
import { refusal } from "./wording";

const MAX_TRIES = 3;
const NOT_FOUND = "Couldn't find a race.";

type Found = { room: Room } | { problem: string };

async function findRace(): Promise<Found> {
  const kept = keptRace();
  if (kept) return { room: kept };
  try {
    const { data, error } = await api.POST("/v1/quick-race");
    return data ? { room: data } : { problem: refusal(error, NOT_FOUND) };
  } catch {
    return { problem: NOT_FOUND };
  }
}

interface SearchState {
  race: number;
  tries: number;
  problem: string | null;
}

function newSearch(race: number): SearchState {
  return { race, tries: 1, problem: null };
}

export function QuickRace() {
  const [search, setSearch] = useState<SearchState | null>(null);

  useEffect(() => () => setSearch(null), []);
  useEffect(() => onRestartRequest(() => setSearch(null)), []);

  if (!search) return <RaceStart onFind={() => setSearch(newSearch(1))} />;
  return (
    <>
      <h1 className="sr-only">Quick race</h1>
      <PlayerGate>
        <Searches search={search} onChange={setSearch} />
      </PlayerGate>
    </>
  );
}

interface SearchesProps {
  search: SearchState;
  onChange: (search: SearchState) => void;
}

function Searches({ search: { race, tries, problem }, onChange: setSearch }: SearchesProps) {
  function raceAgain() {
    setSearch(newSearch(race + 1));
  }

  function missed() {
    if (tries < MAX_TRIES) setSearch({ race, tries: tries + 1, problem: null });
    else setSearch({ race, tries, problem: NOT_FOUND });
  }

  if (problem) {
    return (
      <NoRace action="Try again" onRaceAgain={raceAgain}>
        {problem}
      </NoRace>
    );
  }
  return (
    <Search
      key={`${race}-${tries}`}
      onFailed={(problem) => setSearch({ race, tries, problem })}
      onMissed={missed}
      onRaceAgain={raceAgain}
    />
  );
}

interface SearchProps {
  onFailed: (problem: string) => void;
  onMissed: () => void;
  onRaceAgain: () => void;
}

function Search({ onFailed, onMissed, onRaceAgain }: SearchProps) {
  const [found, setFound] = useState<Room | null>(null);
  const search = useRef<Promise<Found>>(null);

  const show = useEffectEvent((answer: Found) => {
    if ("room" in answer) setFound(answer.room);
    else onFailed(answer.problem);
  });
  useEffect(() => {
    let wanted = true;
    search.current ??= findRace();
    void search.current.then((answer) => {
      if (wanted) show(answer);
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
