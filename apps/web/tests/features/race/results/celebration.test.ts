import { describe, expect, it } from "vitest";
import type { PastRaces, RaceOutcome, Standing } from "@/features/race/connection/raceState";
import { celebrate, raceNote } from "@/features/race/results/celebration";

const past: PastRaces = { bestWpm: 90.2, lastWpm: 80.4, weekAccuracy: 0.965 };
const race = { position: 2, didNotFinish: false, wpm: 78, accuracy: 0.95 };

describe("raceNote", () => {
  it.each([
    ["your first race", race, null],
    ["your fastest race yet", { ...race, wpm: 91 }, past],
    ["5 wpm faster than your last race", { ...race, wpm: 85 }, past],
    ["your most accurate race this week", { ...race, accuracy: 0.97 }, past],
    ["12 wpm from your fastest race", race, past],
    ["12 wpm from your fastest race", { ...race, accuracy: 0.969 }, past],
    ["12 wpm from your fastest race", race, { ...past, weekAccuracy: 0 }],
    ["matched your fastest race", { ...race, wpm: 90.4 }, { ...past, lastWpm: 90.2 }],
  ])("says %s", (text, placing, earlier) => {
    expect(raceNote(placing, earlier)).toBe(text);
  });

  it("says nothing about a race that wasn't finished", () => {
    expect(raceNote({ ...race, didNotFinish: true }, past)).toBeNull();
  });
});

function standing(title: Standing["title"], rating: number | null = 1000): Standing {
  return { races: 12, title, rating, next: null };
}

function outcome(before: Standing["title"], after: Standing["title"]): RaceOutcome {
  return { change: { before: standing(before), after: standing(after) }, past };
}

const won = { ...race, position: 1 };

describe("celebrate", () => {
  it.each([
    ["a rank up over a win", won, 2, outcome("typist", "wordsmith"), "rank"],
    ["a first rank, even after losing", race, 2, outcome(null, "keystarter"), "rank"],
    ["a win", won, 2, outcome("typist", "typist"), "win"],
    ["a win after dropping a rank", won, 2, outcome("wordsmith", "typist"), "win"],
    ["a win when nothing was saved", won, 2, null, "win"],
    ["a new fastest race", { ...race, wpm: 95 }, 2, outcome("typist", "typist"), "best"],
    ["nothing for second place", race, 2, outcome("typist", "typist"), null],
    ["nothing for racing alone", won, 1, null, null],
    ["nothing for a first race", race, 2, { change: null, past: null }, null],
    ["nothing for not finishing", { ...won, didNotFinish: true, wpm: 99 }, 2, { change: null, past }, null],
  ] as const)("celebrates %s", (_, placing, racers, mine, moment) => {
    expect(celebrate(placing, racers, mine)).toBe(moment);
  });
});
