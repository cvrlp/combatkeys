import { create, fromBinary, toBinary, type MessageInitShape } from "@bufbuild/protobuf";
import {
  ClientMessageSchema,
  ServerMessageSchema,
  type ServerMessage,
} from "@/features/race/gen/combatkeys/race/v1/race_pb";

export const PROTOCOL_VERSION = 2;

export type ClientBody = NonNullable<MessageInitShape<typeof ClientMessageSchema>["body"]>;

export function encodeClientMessage(body: ClientBody): Uint8Array<ArrayBuffer> {
  const message = create(ClientMessageSchema, { protocolVersion: PROTOCOL_VERSION, body });
  return toBinary(ClientMessageSchema, message);
}

export function decodeServerMessage(data: ArrayBuffer): ServerMessage {
  return fromBinary(ServerMessageSchema, new Uint8Array(data));
}

export function raceSocketUrl(apiUrl: string): string {
  return new URL("/v1/ws", apiUrl.replace(/^http/, "ws")).href;
}
