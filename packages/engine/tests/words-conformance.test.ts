import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import {
  applyWordsKey,
  computeWordsStats,
  createWordsState,
  timeUp,
  WORDS_RULES_VERSION,
  type KeystrokeEvent,
} from "../src";

interface WordsCase {
  name: string;
  rulesVersion: number;
  words: string[];
  limitMs: number;
  events: KeystrokeEvent[];
  expected: {
    typed: string[];
    finished: boolean;
    abandoned: boolean;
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
const dir = fileURLToPath(new URL("../../../spec/conformance/words", import.meta.url));
const cases: WordsCase[] = readdirSync(dir)
  .filter((file) => file.endsWith(".json"))
  .sort()
  .map((file) => JSON.parse(readFileSync(join(dir, file), "utf8")) as WordsCase);

it("finds the word cases", () => {
  expect(cases.length).toBeGreaterThanOrEqual(16);
});

describe.each(cases)("$name", (c) => {
  it("uses the current rules version", () => {
    expect(c.rulesVersion).toBe(WORDS_RULES_VERSION);
  });

  it("matches the expected state and stats", () => {
    const state = timeUp(c.events.reduce(applyWordsKey, createWordsState(c.words, c.limitMs)));
    const stats = computeWordsStats(state);

    expect(state.typed).toEqual(c.expected.typed);
    expect(state.finished).toBe(c.expected.finished);
    expect(state.abandoned).toBe(c.expected.abandoned);
    expect(state.totalKeystrokes).toBe(c.expected.totalKeystrokes);
    expect(state.correctKeystrokes).toBe(c.expected.correctKeystrokes);
    expect(stats.durationMs).toBe(c.expected.durationMs);

    for (const key of ["wpm", "rawWpm", "accuracy", "progress"] as const) {
      expect(Math.abs(stats[key] - c.expected[key])).toBeLessThanOrEqual(TOLERANCE);
    }
  });
});
