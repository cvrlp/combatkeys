import type { Result } from "@/api/client";

export function testName(result: Result): string {
  return result.mode === "solo" ? "passage" : `${result.mode} ${result.length}`;
}

export function takenAgo(createdAt: string, now: number): string {
  const minutes = Math.floor((now - Date.parse(createdAt)) / 60_000);
  return minutes < 1 ? "just now" : `${minutes} min ago`;
}
