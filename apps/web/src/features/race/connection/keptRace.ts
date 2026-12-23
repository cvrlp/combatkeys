import type { Room } from "@/shared/api/client";

const KEY = "race";

export function keepRace(room: Room) {
  try {
    sessionStorage.setItem(KEY, JSON.stringify(room));
  } catch {
    return;
  }
}

export function forgetRace() {
  try {
    sessionStorage.removeItem(KEY);
  } catch {
    return;
  }
}

export function keptRace(): Room | null {
  try {
    const room = JSON.parse(sessionStorage.getItem(KEY) ?? "null");
    return typeof room?.code === "string" && typeof room.maxPlayers === "number" ? room : null;
  } catch {
    return null;
  }
}
