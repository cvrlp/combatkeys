import type { KeystrokeEvent } from "@combatkeys/engine";
import { useEffect, useRef, useState } from "react";
import { PUBLIC_API_URL } from "@/api/client";
import { connectToRoom, type RaceConnection } from "./connection";
import { initialRaceView, reduceRace, type RaceView } from "./raceState";

interface Session {
  connection: "connecting" | "open" | "closed";
  me: string | null;
  clockOffset: number;
}

export interface RaceRoomState {
  view: RaceView;
  me: string | null;
  connection: Session["connection"];
  serverToLocal: (serverTime: number) => number;
  start: (withGhosts: boolean) => void;
  sendKeystroke: (keystroke: KeystrokeEvent) => void;
  finish: () => void;
}

const initialSession: Session = { connection: "connecting", me: null, clockOffset: 0 };

export function useRaceRoom(code: string): RaceRoomState {
  const [session, setSession] = useState(initialSession);
  const [view, setView] = useState(initialRaceView);
  const connection = useRef<RaceConnection | null>(null);

  useEffect(() => {
    const opened = connectToRoom(PUBLIC_API_URL, code, {
      onJoin: ({ playerId, clockOffset }) =>
        setSession({ connection: "open", me: playerId, clockOffset }),
      onMessage: (message) => setView((shown) => reduceRace(shown, message)),
      onClose: () => setSession((shown) => ({ ...shown, connection: "closed" })),
    });
    connection.current = opened;
    return () => {
      opened.close();
      setSession(initialSession);
      setView(initialRaceView);
    };
  }, [code]);

  return {
    view,
    me: session.me,
    connection: session.connection,
    serverToLocal: (serverTime) => serverTime - session.clockOffset,
    start: (withGhosts) => connection.current?.start(withGhosts),
    sendKeystroke: (keystroke) => connection.current?.sendKeystroke(keystroke),
    finish: () => connection.current?.finish(),
  };
}
