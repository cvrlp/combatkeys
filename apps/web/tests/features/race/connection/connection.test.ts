import { create, fromBinary, toBinary, type MessageInitShape } from "@bufbuild/protobuf";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  ClientMessageSchema,
  ErrorCode,
  ServerMessageSchema,
} from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { localNow } from "@/features/race/connection/clock";
import { connectToRoom } from "@/features/race/connection/connection";

type ServerBody = MessageInitShape<typeof ServerMessageSchema>["body"];

class FakeSocket extends EventTarget {
  static last: FakeSocket;
  static opened = 0;
  binaryType = "blob";
  closed = false;
  private sent: Uint8Array[] = [];

  constructor(readonly url: string) {
    super();
    FakeSocket.last = this;
    FakeSocket.opened++;
  }

  send(data: Uint8Array) {
    this.sent.push(data);
  }

  close() {
    this.closed = true;
    this.drop();
  }

  drop() {
    this.dispatchEvent(new Event("close"));
  }

  receive(body: ServerBody) {
    const { buffer } = toBinary(ServerMessageSchema, create(ServerMessageSchema, { body }));
    this.dispatchEvent(new MessageEvent("message", { data: buffer }));
  }

  takeSent() {
    return this.sent.splice(0).map((data) => fromBinary(ClientMessageSchema, data).body);
  }
}

function connect() {
  const events = {
    onJoin: vi.fn(),
    onMessage: vi.fn(),
    onResume: vi.fn(),
    onLost: vi.fn(),
    onClose: vi.fn(),
  };
  const connection = connectToRoom("http://api.test", "K7M2QX", events);
  return { connection, events, socket: FakeSocket.last };
}

function answerPing(socket: FakeSocket, serverAheadMs: number) {
  const sent = socket.takeSent();
  expect(sent.map((body) => body.case)).toEqual(["ping"]);
  const ping = sent[0];
  if (ping.case !== "ping") return;
  vi.advanceTimersByTime(10);
  const serverTime = BigInt(Math.round(localNow() + serverAheadMs));
  vi.advanceTimersByTime(10);
  socket.receive({ case: "pong", value: { clientTime: ping.value.clientTime, serverTime } });
}

function join() {
  const joined = connect();
  joined.socket.dispatchEvent(new Event("open"));
  joined.socket.takeSent();
  joined.socket.receive({ case: "welcome", value: { playerId: "me" } });
  for (let i = 0; i < 5; i++) answerPing(joined.socket, 5000);
  joined.socket.takeSent();
  return joined;
}

function welcomeBack() {
  const socket = FakeSocket.last;
  socket.dispatchEvent(new Event("open"));
  socket.receive({ case: "welcome", value: { playerId: "me" } });
  return socket;
}

describe("connectToRoom", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    FakeSocket.opened = 0;
    vi.stubGlobal("WebSocket", FakeSocket);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it("says hello, measures the clock with five pings in turn, then joins the room", () => {
    const { events, socket } = connect();
    expect(socket.url).toBe("ws://api.test/v1/ws");
    expect(socket.binaryType).toBe("arraybuffer");
    expect(socket.takeSent()).toEqual([]);

    socket.dispatchEvent(new Event("open"));
    expect(socket.takeSent().map((body) => body.case)).toEqual(["hello"]);

    socket.receive({ case: "welcome", value: { playerId: "me" } });
    for (let i = 0; i < 5; i++) {
      expect(events.onJoin).not.toHaveBeenCalled();
      answerPing(socket, 5000);
    }

    expect(socket.takeSent()).toMatchObject([{ case: "joinRoom", value: { code: "K7M2QX" } }]);
    expect(events.onJoin).toHaveBeenCalledTimes(1);
    const { playerId, clockOffset } = events.onJoin.mock.calls[0][0];
    expect(playerId).toBe("me");
    expect(clockOffset).toBeGreaterThanOrEqual(4999);
    expect(clockOffset).toBeLessThanOrEqual(5001);
    expect(events.onMessage).not.toHaveBeenCalled();
  });

  it("passes on what happens in the room", () => {
    const { events, socket } = join();
    socket.receive({ case: "roomState", value: { code: "K7M2QX" } });

    expect(events.onMessage).toHaveBeenCalledTimes(1);
    expect(events.onMessage.mock.calls[0][0].body).toMatchObject({
      case: "roomState",
      value: { code: "K7M2QX" },
    });
  });

  it.each([true, false])("asks for the race to start, with ghosts: %s", (withGhosts) => {
    const { connection, socket } = join();
    connection.start(withGhosts);

    expect(socket.takeSent()).toMatchObject([{ case: "ready", value: { withGhosts } }]);
  });

  it("starts the race once it has joined, if you asked while it was connecting", () => {
    const { connection, socket } = connect();
    connection.start(true);
    socket.dispatchEvent(new Event("open"));
    expect(socket.takeSent().map((body) => body.case)).toEqual(["hello"]);

    socket.receive({ case: "welcome", value: { playerId: "me" } });
    for (let i = 0; i < 5; i++) answerPing(socket, 5000);
    expect(socket.takeSent()).toMatchObject([
      { case: "joinRoom", value: { code: "K7M2QX" } },
      { case: "ready", value: { withGhosts: true } },
    ]);

    socket.drop();
    vi.advanceTimersByTime(1000);
    welcomeBack();
    expect(FakeSocket.last.takeSent().map((body) => body.case)).toEqual(["hello", "joinRoom"]);
  });

  it("sends keystrokes in batches, and the last ones as soon as you finish", () => {
    const { connection, socket } = join();
    socket.receive({ case: "countdown", value: { raceId: "race-1" } });
    connection.sendKeystroke({ key: "a", t: 0 });
    connection.sendKeystroke({ key: "b", t: 40 });
    expect(socket.takeSent()).toEqual([]);
    vi.advanceTimersByTime(100);
    connection.sendKeystroke({ key: "c", t: 130 });
    connection.finish();

    expect(socket.takeSent()).toMatchObject([
      {
        case: "keystrokeBatch",
        value: { raceId: "race-1", keystrokes: [{ key: "a", t: 0 }, { key: "b", t: 40 }] },
      },
      { case: "keystrokeBatch", value: { raceId: "race-1", keystrokes: [{ key: "c", t: 130 }] } },
    ]);
  });

  it("drops keys left over from the last race when a new one is announced", () => {
    const { connection, events, socket } = join();
    socket.receive({ case: "countdown", value: { raceId: "race-1" } });
    connection.sendKeystroke({ key: "a", t: 9000 });
    socket.receive({ case: "countdown", value: { raceId: "race-2" } });
    vi.advanceTimersByTime(1000);

    expect(socket.takeSent()).toEqual([]);
    expect(events.onMessage).toHaveBeenCalledTimes(2);

    connection.sendKeystroke({ key: "b", t: 0 });
    connection.finish();
    expect(socket.takeSent()).toMatchObject([
      { case: "keystrokeBatch", value: { raceId: "race-2", keystrokes: [{ key: "b", t: 0 }] } },
    ]);
  });

  it.each([
    ErrorCode.ROOM_NOT_FOUND,
    ErrorCode.ROOM_FULL,
    ErrorCode.REPLACED,
    ErrorCode.UNSUPPORTED_PROTOCOL,
    ErrorCode.RESTARTING,
    ErrorCode.SIGNED_OUT,
  ])("hangs up for good when it can't be in the room: %s", (code) => {
    const { events, socket } = join();
    socket.receive({ case: "error", value: { code } });

    expect(events.onMessage.mock.calls[0][0].body.value.code).toBe(code);
    expect(socket.closed).toBe(true);
    vi.advanceTimersByTime(60_000);
    expect(events.onClose).toHaveBeenCalledTimes(1);
    expect(events.onLost).not.toHaveBeenCalled();
    expect(FakeSocket.opened).toBe(1);
  });

  it("stays connected after any other error", () => {
    const { events, socket } = join();
    socket.receive({ case: "error", value: { code: ErrorCode.REJECTED_KEYSTROKES } });

    expect(events.onMessage).toHaveBeenCalledTimes(1);
    expect(socket.closed).toBe(false);
  });

  it("comes back at once, without measuring the clock again", () => {
    const { events, socket } = join();
    vi.advanceTimersByTime(2000);
    socket.drop();
    expect(events.onLost).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(0);
    expect(FakeSocket.opened).toBe(2);

    const next = welcomeBack();
    expect(next.takeSent()).toMatchObject([
      { case: "hello" },
      { case: "joinRoom", value: { code: "K7M2QX" } },
    ]);
    expect(events.onJoin).toHaveBeenCalledTimes(2);
    expect(events.onJoin.mock.calls[1]).toEqual(events.onJoin.mock.calls[0]);
    expect(events.onClose).not.toHaveBeenCalled();
  });

  it("tries once a second for 30 seconds, then gives up", () => {
    const { events, socket } = join();
    vi.advanceTimersByTime(2000);
    socket.drop();
    vi.advanceTimersByTime(0);
    for (let tries = 1; tries <= 30; tries++) {
      expect(FakeSocket.opened).toBe(1 + tries);
      FakeSocket.last.drop();
      vi.advanceTimersByTime(999);
      expect(FakeSocket.opened).toBe(1 + tries);
      vi.advanceTimersByTime(1);
    }
    expect(events.onClose).not.toHaveBeenCalled();
    FakeSocket.last.drop();
    vi.advanceTimersByTime(60_000);

    expect(FakeSocket.opened).toBe(32);
    expect(events.onLost).toHaveBeenCalledTimes(1);
    expect(events.onClose).toHaveBeenCalledTimes(1);
  });

  it("gets 30 new seconds after each return", () => {
    const { events, socket } = join();
    vi.advanceTimersByTime(2000);
    socket.drop();
    vi.advanceTimersByTime(0);
    for (let blips = 0; blips < 40; blips++) {
      welcomeBack().drop();
      vi.advanceTimersByTime(1000);
    }

    expect(FakeSocket.opened).toBe(42);
    expect(events.onClose).not.toHaveBeenCalled();
  });

  it("also tries again when the first connection fails", () => {
    const { events, socket } = connect();
    socket.drop();
    vi.advanceTimersByTime(1000);
    const next = welcomeBack();
    next.takeSent();
    vi.advanceTimersByTime(20);
    next.receive({ case: "pong", value: { clientTime: localNow() - 20 } });
    for (let i = 0; i < 4; i++) answerPing(next, 5000);

    expect(next.takeSent().map((body) => body.case)).toEqual(["joinRoom"]);
    expect(events.onJoin).toHaveBeenCalledTimes(1);
  });

  it("notices a connection that went quiet, 5 seconds after a ping", () => {
    const { events, socket } = join();
    vi.advanceTimersByTime(5000);
    expect(socket.takeSent().map((body) => body.case)).toEqual(["ping"]);
    socket.receive({ case: "progress", value: {} });
    vi.advanceTimersByTime(4999);
    expect(events.onLost).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);

    expect(events.onLost).toHaveBeenCalledTimes(1);
    expect(socket.closed).toBe(true);
    vi.advanceTimersByTime(1);
    expect(FakeSocket.opened).toBe(2);
  });

  it("gives up an attempt nobody answers", () => {
    const { events } = connect();
    vi.advanceTimersByTime(5000);

    expect(events.onLost).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(1);
    expect(FakeSocket.opened).toBe(2);
  });

  it("stays connected while the pings are answered, however late its own timers run", () => {
    const setOnTime = setTimeout;
    vi.stubGlobal("setTimeout", (act: () => void, ms: number) => setOnTime(act, ms * 12));
    const { events, socket } = join();
    for (let minute = 0; minute < 60; minute++) {
      vi.advanceTimersByTime(60_000);
      answerPing(socket, 5000);
    }

    expect(events.onLost).not.toHaveBeenCalled();
    expect(FakeSocket.opened).toBe(1);
    expect(events.onJoin).toHaveBeenCalledTimes(1);
  });

  it("resumes the race with the keys the server missed", () => {
    const { connection, events, socket } = join();
    const { clockOffset } = events.onJoin.mock.calls[0][0];
    const startAt = Math.round(localNow() + clockOffset) + 1000;
    const race = { raceId: "race-1", text: "abc", startAt: BigInt(startAt) };
    socket.receive({ case: "countdown", value: race });
    vi.advanceTimersByTime(1500);
    connection.sendKeystroke({ key: "a", t: 500 });
    connection.finish();
    socket.takeSent();
    socket.drop();
    connection.sendKeystroke({ key: "b", t: 600 });
    connection.sendKeystroke({ key: "c", t: 700 });
    connection.finish();
    vi.advanceTimersByTime(2500);
    expect(socket.takeSent()).toEqual([]);

    const next = welcomeBack();
    next.takeSent();
    const received = [{ key: "a", t: 500 }];
    next.receive({ case: "raceResumed", value: { race, keystrokes: received } });
    const missed = [{ key: "b", t: 600 }, { key: "c", t: 3000 }];
    expect(next.takeSent()).toMatchObject([
      { case: "keystrokeBatch", value: { raceId: "race-1", keystrokes: missed } },
    ]);
    expect(events.onResume.mock.calls).toEqual([["abc", [...received, ...missed]]]);
    expect(events.onMessage.mock.lastCall?.[0].body.case).toBe("raceResumed");
  });

  it("can't start a race while it's away", () => {
    const { connection, socket } = join();
    socket.drop();
    vi.advanceTimersByTime(1000);
    connection.start(true);
    expect(FakeSocket.last.takeSent()).toEqual([]);

    welcomeBack().takeSent();
    connection.start(true);
    expect(FakeSocket.last.takeSent().map((body) => body.case)).toEqual(["ready"]);
  });

  it("leaves the room when you close it, and goes quiet", () => {
    const { connection, events, socket } = join();
    connection.sendKeystroke({ key: "a", t: 0 });
    connection.close();
    socket.receive({ case: "roomState", value: { code: "K7M2QX" } });
    vi.advanceTimersByTime(1000);

    expect(socket.closed).toBe(true);
    expect(socket.takeSent().map((body) => body.case)).toEqual(["leave"]);
    vi.advanceTimersByTime(60_000);
    expect(events.onClose).not.toHaveBeenCalled();
    expect(events.onLost).not.toHaveBeenCalled();
    expect(events.onMessage).not.toHaveBeenCalled();
    expect(FakeSocket.opened).toBe(1);
  });

  it("stops trying once you close it", () => {
    const { connection, events, socket } = join();
    socket.drop();
    connection.close();
    vi.advanceTimersByTime(60_000);

    expect(FakeSocket.opened).toBe(1);
    expect(events.onClose).not.toHaveBeenCalled();
  });

  it("has no room to leave before it joined one", () => {
    const { connection, socket } = connect();
    socket.dispatchEvent(new Event("open"));
    socket.takeSent();
    connection.close();

    expect(socket.closed).toBe(true);
    expect(socket.takeSent()).toEqual([]);
  });

  it("has no room to leave after the connection is gone", () => {
    const lost = join();
    lost.socket.drop();
    lost.connection.close();
    expect(lost.socket.takeSent()).toEqual([]);

    const refused = join();
    refused.socket.receive({ case: "error", value: { code: ErrorCode.ROOM_FULL } });
    refused.connection.close();
    expect(refused.socket.takeSent()).toEqual([]);
  });
});
