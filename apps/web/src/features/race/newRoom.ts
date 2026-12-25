import { api, type Room } from "@/shared/api/client";
import { getPlayer } from "@/shared/player/session";
import { refusal } from "./wording";

const FAILED = "Couldn't create a room.";

export type NewRoom = { room: Room } | { problem: string };

export async function newRoom(): Promise<NewRoom> {
  try {
    await getPlayer();
    const { data, error } = await api.POST("/v1/rooms");
    return data ? { room: data } : { problem: refusal(error, FAILED) };
  } catch {
    return { problem: FAILED };
  }
}
