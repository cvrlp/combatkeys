import type { EngineState } from "./engine";

export type CharStatus = "correct" | "incorrect" | "current" | "pending";

export function charStatuses(state: EngineState): CharStatus[] {
  const { text, correctLength, wrong } = state;
  const wrongEnd = Math.min(correctLength + wrong.length, text.length);

  const statuses: CharStatus[] = [];
  for (let i = 0; i < text.length; i++) {
    if (i < correctLength) statuses.push("correct");
    else if (i < wrongEnd) statuses.push("incorrect");
    else if (i === wrongEnd) statuses.push("current");
    else statuses.push("pending");
  }
  return statuses;
}
