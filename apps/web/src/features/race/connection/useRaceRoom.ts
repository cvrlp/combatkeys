import { applyKey, createState, type EngineState } from "@combatkeys/engine";
import { useEffect, useRef, useState } from "react";
import { PUBLIC_API_URL } from "@/shared/api/client";
import { localKeyTime } from "./clock";
import { connectToRoom, type RaceConnection } from "./connection";
import { initialRaceView, reduceRace, type RaceView } from "./raceState";

interface Session {
  connection: "connecting" | "open" | "reconnecting" | "closed";
  me: string | null;
  clockOffset: number;
}

export interface RaceRoomState {
  view: RaceView;
  typed: EngineState | null;
  me: string | null;
  connection: Session["connection"];
  serverToLocal: (serverTime: number) => number;
  start: (withGhosts: boolean) => void;
  pressKey: (key: string, pressedAt: number) => void;
}

const initialSession: Session = { connection: "connecting", me: null, clockOffset: 0 };

export function useRaceRoom(code: string): RaceRoomState {
  const [session, setSession] = useState(initialSession);
  const [view, setView] = useState(initialRaceView);
  const [typed, setTyped] = useState<EngineState | null>(null);
  const connection = useRef<RaceConnection | null>(null);
  const finished = typed?.finished ?? false;

  useEffect(() => {
    const opened = connectToRoom(PUBLIC_API_URL, code, {
      onJoin: ({ playerId, clockOffset }) =>
        setSession({ connection: "open", me: playerId, clockOffset }),
      onMessage: (message) => {
        const { body } = message;
        if (body.case === "countdown") setTyped(createState(body.value.text));
        setView((shown) => reduceRace(shown, message));
      },
      onResume: (text, keystrokes) => setTyped(keystrokes.reduce(applyKey, createState(text))),
      onLost: () => setSession((shown) => ({ ...shown, connection: "reconnecting" })),
      onClose: () => setSession((shown) => ({ ...shown, connection: "closed" })),
    });
    connection.current = opened;
    return () => {
      opened.close();
      setSession(initialSession);
      setView(initialRaceView);
      setTyped(null);
    };
  }, [code]);

  useEffect(() => {
    if (finished) connection.current?.finish();
  }, [finished]);

  function serverToLocal(serverTime: number) {
    return serverTime - session.clockOffset;
  }

  function pressKey(key: string, pressedAt: number) {
    if (!view.race || !typed || typed.finished) return;
    const t = Math.round(localKeyTime(pressedAt) - serverToLocal(view.race.startAt));
    if (t < 0) return;
    const keystroke = { key, t: Math.max(t, typed.durationMs) };
    setTyped((state) => state && applyKey(state, keystroke));
    connection.current?.sendKeystroke(keystroke);
  }

  return {
    view,
    typed,
    me: session.me,
    connection: session.connection,
    serverToLocal,
    start: (withGhosts) => connection.current?.start(withGhosts),
    pressKey,
  };
}
