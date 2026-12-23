import type { Result } from "@/shared/api/client";

export function testName(result: Result): string {
  if (result.mode === "solo") return "passage";
  if (result.mode === "race") return "race";
  return `${result.mode} ${result.length}`;
}

export function takenAgo(createdAt: string, now: number): string {
  const minutes = Math.floor((now - Date.parse(createdAt)) / 60_000);
  return minutes < 1 ? "just now" : `${minutes} min ago`;
}
