import { describe, expect, it } from "vitest";
import type { Racer } from "@/features/race/connection/raceState";
import { initials, labelledRacers, livePlace } from "@/features/race/track/position";

function racer(playerId: string, correctLength: number, durationMs?: number): Racer {
  const finish = durationMs === undefined ? null : { durationMs, wpm: 80, accuracy: 1 };
  return { playerId, nickname: playerId, ghostWpm: null, correctLength, finish };
}

describe("livePlace", () => {
  it("is unknown until the first correct character", () => {
    expect(livePlace([racer("me", 0), racer("a", 0)], "me", 0, null)).toBeNull();
  });

  it("counts the racers who have typed more", () => {
    const racers = [racer("me", 0), racer("a", 30), racer("b", 10), racer("c", 21)];
    expect(livePlace(racers, "me", 20, null)).toBe(3);
  });

  it("gives ties the better place", () => {
    expect(livePlace([racer("me", 0), racer("a", 20), racer("b", 30)], "me", 20, null)).toBe(2);
  });

  it("puts everyone who finished ahead of a racer who is still typing", () => {
    expect(livePlace([racer("a", 100, 9_000), racer("me", 0)], "me", 99, null)).toBe(2);
  });

  it("compares finish times once you have finished", () => {
    const racers = [racer("a", 100, 9_000), racer("me", 0), racer("b", 100, 12_000)];
    expect(livePlace(racers, "me", 100, 10_000)).toBe(2);
  });

  it("doesn't let a racer who is still typing ahead of you once you have finished", () => {
    expect(livePlace([racer("me", 0), racer("a", 100)], "me", 100, 10_000)).toBe(1);
  });
});

describe("initials", () => {
  it("takes the two words of a guest name", () => {
    expect(initials("SilentFalcon41")).toBe("SF");
  });

  it("falls back to the first two letters", () => {
    expect(initials("zoe")).toBe("ZO");
  });
});

describe("labelledRacers", () => {
  it("labels everyone who has room", () => {
    const marks = [racer("a", 0), racer("b", 50), racer("c", 100)];
    expect(labelledRacers(marks, 20)).toEqual(new Set(["a", "b", "c"]));
  });

  it("keeps only the front racer's label in a bunch", () => {
    const marks = [racer("a", 40), racer("b", 55), racer("c", 50)];
    expect(labelledRacers(marks, 20)).toEqual(new Set(["b"]));
  });

  it("measures the gap from the last label, not from the last mark", () => {
    const marks = [racer("a", 60), racer("b", 48), racer("c", 36)];
    expect(labelledRacers(marks, 20)).toEqual(new Set(["a", "c"]));
  });

  it("labels one racer when everyone is at the start", () => {
    expect(labelledRacers([racer("a", 0), racer("b", 0)], 20).size).toBe(1);
  });
});
