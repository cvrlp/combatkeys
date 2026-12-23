import { api } from "@/shared/api/client";
import { getPlayer } from "@/shared/player/session";
import { refusal } from "./wording";

const FAILED = "Couldn't create a room.";

export type NewRoom = { code: string } | { problem: string };

export async function newRoom(): Promise<NewRoom> {
  try {
    await getPlayer();
    const { data, error } = await api.POST("/v1/rooms");
    return data ? { code: data.code } : { problem: refusal(error, FAILED) };
  } catch {
    return { problem: FAILED };
  }
}
