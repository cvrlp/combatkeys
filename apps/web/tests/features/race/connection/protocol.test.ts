import { create, fromBinary, toBinary } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import {
  ClientMessageSchema,
  ServerMessageSchema,
} from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { decodeServerMessage, encodeClientMessage, raceSocketUrl } from "@/features/race/connection/protocol";

describe("encodeClientMessage", () => {
  it("wraps the message in an envelope with the protocol version", () => {
    const data = encodeClientMessage({
      case: "keystrokeBatch",
      value: { raceId: "race-1", keystrokes: [{ key: "a", t: 120 }, { key: "Backspace", t: 250 }] },
    });

    expect(fromBinary(ClientMessageSchema, data)).toEqual(
      create(ClientMessageSchema, {
        protocolVersion: 2,
        body: {
          case: "keystrokeBatch",
          value: { raceId: "race-1", keystrokes: [{ key: "a", t: 120 }, { key: "Backspace", t: 250 }] },
        },
      }),
    );
  });
});

describe("decodeServerMessage", () => {
  it("reads what the server sent", () => {
    const pong = create(ServerMessageSchema, {
      protocolVersion: 2,
      body: { case: "pong", value: { clientTime: 12.5, serverTime: BigInt(1_800_000_000_000) } },
    });

    const data = new Uint8Array(toBinary(ServerMessageSchema, pong)).buffer;

    expect(decodeServerMessage(data)).toEqual(pong);
  });
});

describe("raceSocketUrl", () => {
  it.each([
    ["http://localhost:8080", "ws://localhost:8080/v1/ws"],
    ["https://api.combatkeys.com", "wss://api.combatkeys.com/v1/ws"],
    ["https://api.combatkeys.com/", "wss://api.combatkeys.com/v1/ws"],
  ])("turns %s into %s", (apiUrl, socketUrl) => {
    expect(raceSocketUrl(apiUrl)).toBe(socketUrl);
  });
});
