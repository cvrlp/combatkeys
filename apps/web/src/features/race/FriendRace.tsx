"use client";

import { useRouter } from "next/navigation";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { Connecting } from "@/shared/components/Notice";
import { newRoom, type NewRoom } from "./newRoom";
import { NoRace } from "./NoRace";

export function FriendRace() {
  const [{ attempt, problem }, setState] = useState<{ attempt: number; problem: string | null }>({
    attempt: 1,
    problem: null,
  });

  function tryAgain() {
    setState({ attempt: attempt + 1, problem: null });
  }

  useEffect(() => () => setState((last) => ({ attempt: last.attempt + 1, problem: null })), []);

  if (problem) {
    return (
      <NoRace action="Try again" onRaceAgain={tryAgain}>
        {problem}
      </NoRace>
    );
  }
  return <Creating key={attempt} onFailed={(problem) => setState({ attempt, problem })} />;
}

function Creating({ onFailed }: { onFailed: (problem: string) => void }) {
  const router = useRouter();
  const request = useRef<Promise<NewRoom>>(null);

  const show = useEffectEvent((room: NewRoom) => {
    if ("code" in room) router.replace(`/room/${room.code}`);
    else onFailed(room.problem);
  });
  useEffect(() => {
    let wanted = true;
    request.current ??= newRoom();
    void request.current.then((room) => {
      if (wanted) show(room);
    });
    return () => {
      wanted = false;
    };
  }, []);

  return <Connecting />;
}
