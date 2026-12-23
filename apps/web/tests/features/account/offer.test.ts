import { describe, expect, it } from "vitest";
import type { Result } from "@/shared/api/client";
import { takenAgo, testName } from "@/features/account/offer";

const result: Result = {
  id: "0b6c3a8e-5d1f-4c3a-9d2e-1f2a3b4c5d6e",
  textId: null,
  mode: "time",
  length: 15,
  rulesVersion: 1,
  wpm: 87.4,
  rawWpm: 90,
  accuracy: 0.96,
  consistency: 81.5,
  durationMs: 15_000,
  vsGhosts: false,
  createdAt: "2026-12-17T10:00:00Z",
};

describe("testName", () => {
  it.each([
    [{ mode: "time", length: 15 }, "time 15"],
    [{ mode: "words", length: 25 }, "words 25"],
    [{ mode: "solo", length: null }, "passage"],
    [{ mode: "race", length: null }, "race"],
  ] as const)("names %o as %s", (test, name) => {
    expect(testName({ ...result, ...test })).toBe(name);
  });
});

describe("takenAgo", () => {
  const at = Date.parse(result.createdAt);

  it.each([
    [0, "just now"],
    [59_999, "just now"],
    [60_000, "1 min ago"],
    [12 * 60_000 + 30_000, "12 min ago"],
    [59 * 60_000 + 59_999, "59 min ago"],
  ])("says %i ms later is %s", (later, said) => {
    expect(takenAgo(result.createdAt, at + later)).toBe(said);
  });
});
