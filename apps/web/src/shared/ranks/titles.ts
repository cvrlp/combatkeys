import type { NextRaceTitle, RaceTitle } from "@/shared/api/client";

export const START_RATING = 1000;
export const PLACEMENT_RACES = 10;

export const TITLES: Record<RaceTitle, string> = {
  keystarter: "Keystarter",
  typist: "Typist",
  wordsmith: "Wordsmith",
  typemaster: "Typemaster",
  god_of_typing: "God of Typing",
};

export const LADDER: readonly { title: RaceTitle; from: number | null }[] = [
  { title: "keystarter", from: null },
  { title: "typist", from: 900 },
  { title: "wordsmith", from: 1050 },
  { title: "typemaster", from: 1250 },
  { title: "god_of_typing", from: 1500 },
];

function stepOf(title: RaceTitle): number {
  return LADDER.findIndex((rank) => rank.title === title);
}

export function ratingsOf(title: RaceTitle): string {
  const step = stepOf(title);
  const { from } = LADDER[step];
  const next = LADDER[step + 1]?.from;
  if (!next) return `${from} and up`;
  return from === null ? `under ${next}` : `${from}–${next - 1}`;
}

export function isHigherTitle(title: RaceTitle | null, than: RaceTitle | null): boolean {
  if (title === null) return false;
  return than === null || stepOf(title) > stepOf(than);
}

const SMALLEST_PERCENT = 2;

export function progressTo({ from, rating: goal }: NextRaceTitle, rating: number): number {
  const percent = Math.round(((rating - from) / (goal - from)) * 100);
  return Math.max(SMALLEST_PERCENT, percent);
}
