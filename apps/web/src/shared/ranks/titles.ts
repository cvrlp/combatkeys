import type { NextRaceTitle, RaceTitle } from "@/shared/api/client";

export const PLACEMENT_RACES = 10;

export const TITLES: Record<RaceTitle, string> = {
  keystarter: "Keystarter",
  typist: "Typist",
  wordsmith: "Wordsmith",
  typemaster: "Typemaster",
  god_of_typing: "God of Typing",
};

const LADDER = Object.keys(TITLES);

export function isHigherTitle(title: RaceTitle | null, than: RaceTitle | null): boolean {
  if (title === null) return false;
  return than === null || LADDER.indexOf(title) > LADDER.indexOf(than);
}

const SMALLEST_PERCENT = 2;

export function progressTo({ from, rating: goal }: NextRaceTitle, rating: number): number {
  const percent = Math.round(((rating - from) / (goal - from)) * 100);
  return Math.max(SMALLEST_PERCENT, percent);
}
