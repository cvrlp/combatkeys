import type { KeystrokeEvent } from "@combatkeys/engine";
import { createKeystrokeBatcher } from "./batcher";
import { estimateClockOffset, localNow, type ClockSample } from "./clock";
import { ErrorCode, type ServerMessage } from "./gen/combatkeys/race/v1/race_pb";
import { decodeServerMessage, encodeClientMessage, raceSocketUrl, type ClientBody } from "./protocol";

export interface RaceConnection {
  start: (withGhosts: boolean) => void;
  sendKeystroke: (keystroke: KeystrokeEvent) => void;
  finish: () => void;
  close: () => void;
}

export interface RaceConnectionEvents {
  onJoin: (session: { playerId: string; clockOffset: number }) => void;
  onMessage: (message: ServerMessage) => void;
  onClose: () => void;
}

const CLOCK_SAMPLES = 5;
const NOT_IN_ROOM = [ErrorCode.ROOM_NOT_FOUND, ErrorCode.ROOM_FULL, ErrorCode.REPLACED];

export function connectToRoom(
  apiUrl: string,
  code: string,
  { onJoin, onMessage, onClose }: RaceConnectionEvents,
): RaceConnection {
  const socket = new WebSocket(raceSocketUrl(apiUrl));
  socket.binaryType = "arraybuffer";
  const listening = new AbortController();
  const samples: ClockSample[] = [];
  let playerId = "";
  let raceId = "";
  let joined = false;

  const batcher = createKeystrokeBatcher((keystrokes) =>
    send({ case: "keystrokeBatch", value: { raceId, keystrokes } }),
  );

  function send(body: ClientBody) {
    socket.send(encodeClientMessage(body));
  }

  function ping() {
    send({ case: "ping", value: { clientTime: localNow() } });
  }

  function receive(message: ServerMessage, receivedAt: number) {
    const { body } = message;
    switch (body.case) {
      case "welcome":
        playerId = body.value.playerId;
        ping();
        return;
      case "pong":
        samples.push({
          sentAt: body.value.clientTime,
          serverTime: Number(body.value.serverTime),
          receivedAt,
        });
        if (samples.length < CLOCK_SAMPLES) {
          ping();
          return;
        }
        onJoin({ playerId, clockOffset: estimateClockOffset(samples) });
        send({ case: "joinRoom", value: { code } });
        joined = true;
        return;
      case "countdown":
        batcher.discard();
        raceId = body.value.raceId;
        break;
      case "error":
        if (NOT_IN_ROOM.includes(body.value.code)) socket.close();
        break;
    }
    onMessage(message);
  }

  const { signal } = listening;
  socket.addEventListener("open", () => send({ case: "hello", value: {} }), { signal });
  socket.addEventListener(
    "close",
    () => {
      joined = false;
      onClose();
    },
    { signal },
  );
  socket.addEventListener(
    "message",
    (event) => receive(decodeServerMessage(event.data), localNow()),
    { signal },
  );

  return {
    start: (withGhosts) => send({ case: "ready", value: { withGhosts } }),
    sendKeystroke: batcher.push,
    finish: batcher.flush,
    close: () => {
      listening.abort();
      batcher.discard();
      if (joined) send({ case: "leave", value: {} });
      socket.close();
    },
  };
}
