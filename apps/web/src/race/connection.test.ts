import { create, fromBinary, toBinary, type MessageInitShape } from "@bufbuild/protobuf";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { localNow } from "./clock";
import { connectToRoom } from "./connection";
import { ClientMessageSchema, ErrorCode, ServerMessageSchema } from "./gen/combatkeys/race/v1/race_pb";

type ServerBody = MessageInitShape<typeof ServerMessageSchema>["body"];

class FakeSocket extends EventTarget {
  static last: FakeSocket;
  binaryType = "blob";
  closed = false;
  private sent: Uint8Array[] = [];

  constructor(readonly url: string) {
    super();
    FakeSocket.last = this;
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
  const events = { onJoin: vi.fn(), onMessage: vi.fn(), onClose: vi.fn() };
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

describe("connectToRoom", () => {
  beforeEach(() => {
    vi.useFakeTimers();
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

  it.each([ErrorCode.ROOM_NOT_FOUND, ErrorCode.ROOM_FULL, ErrorCode.REPLACED])(
    "hangs up when it can't be in the room: %s",
    (code) => {
      const { events, socket } = join();
      socket.receive({ case: "error", value: { code } });

      expect(events.onMessage.mock.calls[0][0].body.value.code).toBe(code);
      expect(socket.closed).toBe(true);
      expect(events.onClose).toHaveBeenCalledTimes(1);
    },
  );

  it("stays connected after any other error", () => {
    const { events, socket } = join();
    socket.receive({ case: "error", value: { code: ErrorCode.REJECTED_KEYSTROKES } });

    expect(events.onMessage).toHaveBeenCalledTimes(1);
    expect(socket.closed).toBe(false);
  });

  it("reports a lost connection", () => {
    const { events, socket } = join();
    socket.drop();

    expect(events.onClose).toHaveBeenCalledTimes(1);
  });

  it("leaves the room when you close it, and goes quiet", () => {
    const { connection, events, socket } = join();
    connection.sendKeystroke({ key: "a", t: 0 });
    connection.close();
    socket.receive({ case: "roomState", value: { code: "K7M2QX" } });
    vi.advanceTimersByTime(1000);

    expect(socket.closed).toBe(true);
    expect(socket.takeSent().map((body) => body.case)).toEqual(["leave"]);
    expect(events.onClose).not.toHaveBeenCalled();
    expect(events.onMessage).not.toHaveBeenCalled();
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
