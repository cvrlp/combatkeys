import type { ApiError } from "@/shared/api/client";

export const UPDATING = "The site is being updated. Try again in a minute.";

export const ROOM_GONE = "This race room doesn't exist or has closed.";

export function refusal(error: ApiError | undefined, otherwise: string): string {
  return error?.code === "server_restarting" ? UPDATING : otherwise;
}
