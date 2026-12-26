"use client";

import { usePathname } from "next/navigation";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import type { Room } from "@/shared/api/client";
import { Connecting } from "@/shared/components/Notice";
import { onRestartRequest } from "@/shared/lib/restartRequest";
import { newRoom, type NewRoom } from "./newRoom";
import { NoRace } from "./NoRace";
import { PrivateRoom } from "./PrivateRoom";

const ROOMS = "/room/";

export function FriendRace() {
  const path = usePathname();
  const [lastPath, setLastPath] = useState(path);
  const [rooms, setRooms] = useState<Room[]>([]);
  const [justMade, setJustMade] = useState<Room | null>(null);
  const [attempt, setAttempt] = useState(1);
  const asking = !path.startsWith(ROOMS);

  if (path !== lastPath) {
    setLastPath(path);
    if (asking) setJustMade(null);
  }

  useEffect(
    () => () => {
      setJustMade(null);
      setAttempt((last) => last + 1);
    },
    [],
  );

  const room = asking ? justMade : rooms.find(({ code }) => path === ROOMS + code);
  if (room) return <PrivateRoom key={room.code} room={room} justMade={room === justMade} />;
  if (!asking) return <RoomFromServer />;
  return (
    <Creating
      key={attempt}
      onCreated={(room) => {
        setRooms([...rooms, room]);
        setJustMade(room);
        window.history.replaceState(null, "", ROOMS + room.code);
      }}
      onTryAgain={() => setAttempt(attempt + 1)}
    />
  );
}

interface CreatingProps {
  onCreated: (room: Room) => void;
  onTryAgain: () => void;
}

function Creating({ onCreated, onTryAgain }: CreatingProps) {
  const [problem, setProblem] = useState<string | null>(null);
  const request = useRef<Promise<NewRoom>>(null);

  const show = useEffectEvent((answer: NewRoom) => {
    if ("room" in answer) onCreated(answer.room);
    else setProblem(answer.problem);
  });
  useEffect(() => {
    let wanted = true;
    request.current ??= newRoom();
    void request.current.then((answer) => {
      if (wanted) show(answer);
    });
    return () => {
      wanted = false;
    };
  }, []);

  const onRestart = useEffectEvent(() => {
    if (problem) onTryAgain();
  });
  useEffect(() => onRestartRequest(() => onRestart()), []);

  if (!problem) return <Connecting />;
  return (
    <NoRace action="Try again" onRaceAgain={onTryAgain}>
      {problem}
    </NoRace>
  );
}

function RoomFromServer() {
  useEffect(() => window.location.reload(), []);
  return <Connecting />;
}
