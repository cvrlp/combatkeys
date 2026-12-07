import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { applyKey, computeStats, createState, RULES_VERSION, type KeystrokeEvent } from "../src";

interface ConformanceCase {
  name: string;
  rulesVersion: number;
  text: string;
  events: KeystrokeEvent[];
  expected: {
    correctLength: number;
    wrong: string;
    finished: boolean;
    totalKeystrokes: number;
    correctKeystrokes: number;
    durationMs: number;
    wpm: number;
    rawWpm: number;
    accuracy: number;
    progress: number;
  };
}

const TOLERANCE = 0.01;
const dir = fileURLToPath(new URL("../../../spec/conformance", import.meta.url));
const cases: ConformanceCase[] = readdirSync(dir)
  .filter((file) => file.endsWith(".json"))
  .sort()
  .map((file) => JSON.parse(readFileSync(join(dir, file), "utf8")) as ConformanceCase);

it("finds the conformance cases", () => {
  expect(cases.length).toBeGreaterThanOrEqual(8);
});

describe.each(cases)("$name", (c) => {
  it("uses the current rules version", () => {
    expect(c.rulesVersion).toBe(RULES_VERSION);
  });

  it("matches the expected state and stats", () => {
    const state = c.events.reduce(applyKey, createState(c.text));
    const stats = computeStats(state);

    expect(state.correctLength).toBe(c.expected.correctLength);
    expect(state.wrong).toBe(c.expected.wrong);
    expect(state.finished).toBe(c.expected.finished);
    expect(state.totalKeystrokes).toBe(c.expected.totalKeystrokes);
    expect(state.correctKeystrokes).toBe(c.expected.correctKeystrokes);
    expect(stats.durationMs).toBe(c.expected.durationMs);

    for (const key of ["wpm", "rawWpm", "accuracy", "progress"] as const) {
      expect(Math.abs(stats[key] - c.expected[key])).toBeLessThanOrEqual(TOLERANCE);
    }
  });
});
