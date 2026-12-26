import type { KeystrokeEvent } from "@combatkeys/engine";
import {
  ErrorCode,
  type RaceResumed,
  type ServerMessage,
} from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { estimateClockOffset, localNow, type ClockSample } from "./clock";
import { createKeystrokeLog } from "./keystrokeLog";
import {
  decodeServerMessage,
  encodeClientMessage,
  raceSocketUrl,
  type ClientBody,
} from "./protocol";

export interface RaceConnection {
  start: (withGhosts: boolean) => void;
  sendKeystroke: (keystroke: KeystrokeEvent) => void;
  finish: () => void;
  close: () => void;
}

export interface RaceConnectionEvents {
  onJoin: (session: { playerId: string; clockOffset: number }) => void;
  onMessage: (message: ServerMessage) => void;
  onResume: (text: string, keystrokes: KeystrokeEvent[]) => void;
  onLost: () => void;
  onClose: () => void;
}

const CLOCK_SAMPLES = 5;
const PING_MS = 5000;
const ANSWER_MS = 5000;
const RETRY_MS = 1000;
const GIVE_UP_MS = 30_000;
const NO_WAY_BACK = [
  ErrorCode.ROOM_NOT_FOUND,
  ErrorCode.ROOM_FULL,
  ErrorCode.REPLACED,
  ErrorCode.UNSUPPORTED_PROTOCOL,
  ErrorCode.RESTARTING,
  ErrorCode.SIGNED_OUT,
];

export function connectToRoom(
  apiUrl: string,
  code: string,
  { onJoin, onMessage, onResume, onLost, onClose }: RaceConnectionEvents,
): RaceConnection {
  let socket: WebSocket;
  let listening: AbortController;
  let timer: ReturnType<typeof setTimeout>;
  let samples: ClockSample[] = [];
  let clockOffset: number | null = null;
  let playerId = "";
  let joined = false;
  let openedAt = 0;
  let lostAt: number | null = null;
  let startOnJoin: ClientBody | null = null;

  const log = createKeystrokeLog((raceId, keystrokes) =>
    send({ case: "keystrokeBatch", value: { raceId, keystrokes } }),
  );

  function schedule(act: () => void, ms: number) {
    clearTimeout(timer);
    timer = setTimeout(act, ms);
  }

  function send(body: ClientBody) {
    socket.send(encodeClientMessage(body));
  }

  function ask(question: ClientBody) {
    send(question);
    schedule(lose, ANSWER_MS);
  }

  function ping() {
    ask({ case: "ping", value: { clientTime: localNow() } });
  }

  function open() {
    openedAt = performance.now();
    samples = [];
    listening = new AbortController();
    const { signal } = listening;
    socket = new WebSocket(raceSocketUrl(apiUrl));
    socket.binaryType = "arraybuffer";
    socket.addEventListener("open", () => ask({ case: "hello", value: {} }), { signal });
    socket.addEventListener("close", lose, { signal });
    socket.addEventListener(
      "message",
      (event) => receive(decodeServerMessage(event.data), localNow()),
      { signal },
    );
    schedule(lose, ANSWER_MS);
  }

  function hangUp() {
    listening.abort();
    clearTimeout(timer);
    log.pause();
    joined = false;
    socket.close();
  }

  function lose() {
    hangUp();
    const now = performance.now();
    if (lostAt === null) {
      lostAt = now;
      onLost();
    }
    if (now - lostAt >= GIVE_UP_MS) onClose();
    else schedule(open, Math.max(0, openedAt + RETRY_MS - now));
  }

  function join(offset: number) {
    clockOffset = offset;
    joined = true;
    lostAt = null;
    onJoin({ playerId, clockOffset });
    send({ case: "joinRoom", value: { code } });
    if (startOnJoin) send(startOnJoin);
    startOnJoin = null;
    schedule(ping, PING_MS);
  }

  function measureClock(sample: ClockSample) {
    samples.push(sample);
    if (samples.length < CLOCK_SAMPLES) ping();
    else join(estimateClockOffset(samples));
  }

  function resume({ race, keystrokes }: RaceResumed) {
    if (!race || clockOffset === null) return;
    const now = Math.round(localNow() + clockOffset - Number(race.startAt));
    const received = keystrokes.map(({ key, t }) => ({ key, t }));
    onResume(race.text, log.resume({ id: race.raceId, text: race.text }, received, now));
  }

  function receive(message: ServerMessage, receivedAt: number) {
    const { body } = message;
    switch (body.case) {
      case "welcome":
        playerId = body.value.playerId;
        if (clockOffset === null) ping();
        else join(clockOffset);
        return;
      case "pong": {
        const { clientTime, serverTime } = body.value;
        if (joined) schedule(ping, PING_MS);
        else measureClock({ sentAt: clientTime, serverTime: Number(serverTime), receivedAt });
        return;
      }
      case "countdown":
        log.start(body.value.raceId);
        break;
      case "raceResumed":
        resume(body.value);
        break;
      case "error":
        if (!NO_WAY_BACK.includes(body.value.code)) break;
        hangUp();
        onMessage(message);
        onClose();
        return;
    }
    onMessage(message);
  }

  open();

  return {
    start: (withGhosts) => {
      const ready: ClientBody = { case: "ready", value: { withGhosts } };
      if (joined) send(ready);
      else if (clockOffset === null) startOnJoin = ready;
    },
    sendKeystroke: log.push,
    finish: log.flush,
    close: () => {
      if (joined) send({ case: "leave", value: {} });
      hangUp();
    },
  };
}
