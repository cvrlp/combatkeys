import { describe, expect, test } from "vitest";
import { progressTo } from "@/shared/ranks/titles";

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
