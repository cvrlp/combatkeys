import { readFileSync } from "node:fs";
import { describe, expect, test } from "vitest";
import {
  LADDER,
  PLACEMENT_RACES,
  START_RATING,
  progressTo,
  ratingsOf,
} from "@/shared/ranks/titles";

const CUTOFFS = new URL("../../../../../spec/conformance/ranks/cutoffs.json", import.meta.url);

const TYPEMASTER = { title: "typemaster", from: 1050, rating: 1250 } as const;

describe("progressTo", () => {
  test.each([
    [1150, 50],
    [1187, 69],
    [1249, 100],
  ])("a rating of %i fills %i%% of the bar", (rating, percent) => {
    expect(progressTo(TYPEMASTER, rating)).toBe(percent);
  });

  test("the bar always shows a sliver, even under its start", () => {
    expect(progressTo(TYPEMASTER, 1050)).toBe(2);
    expect(progressTo({ title: "typist", from: 750, rating: 900 }, 600)).toBe(2);
  });
});

test("the ranks match the server's", () => {
  expect({ start: START_RATING, placementRaces: PLACEMENT_RACES, ranks: LADDER }).toEqual(
    JSON.parse(readFileSync(CUTOFFS, "utf8")),
  );
});

test.each([
  ["keystarter", "under 900"],
  ["typist", "900–1049"],
  ["wordsmith", "1050–1249"],
  ["typemaster", "1250–1499"],
  ["god_of_typing", "1500 and up"],
] as const)("%s covers the ratings %s", (title, ratings) => {
  expect(ratingsOf(title)).toBe(ratings);
});
