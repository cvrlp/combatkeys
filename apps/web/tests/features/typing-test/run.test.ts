import { applyWordsKey, BACKSPACE, createWordsState, timeUp } from "@combatkeys/engine";
import { describe, expect, it } from "vitest";
import type { PassageTest, WordTest } from "@/features/typing-test/fetchTest";
import { liveStats, pressKey, runOutOfTime, startTestRun, type TestRun } from "@/features/typing-test/run";

function passage(body: string): PassageTest {
  return {
    mode: { kind: "passage" },
    text: { id: "text-a", body, source: "Test", license: "original" },
  };
}

const twoWords: WordTest = { mode: { kind: "words", length: 10 }, seed: 7, words: ["no", "on"] };
const timed: WordTest = { ...twoWords, mode: { kind: "time", length: 15 } };

function type(run: TestRun, keys: readonly (readonly [string, number])[]): TestRun {
  return keys.reduce((current, [key, now]) => pressKey(current, key, now), run);
}

describe("pressKey", () => {
  it("starts the clock at the first letter", () => {
    const run = type(startTestRun(passage("abc")), [
      ["a", 5000],
      ["b", 5090.4],
    ]);
    expect(run.startedAt).toBe(5000);
    expect(run.events).toEqual([
      { key: "a", t: 0 },
      { key: "b", t: 90 },
    ]);
  });

  it("ignores Backspace before the first letter", () => {
    for (const test of [passage("ab"), twoWords]) {
      const untouched = startTestRun(test);
      expect(pressKey(untouched, BACKSPACE, 5000)).toBe(untouched);
    }
  });

  it("ignores Space before the first letter of a words test", () => {
    const untouched = startTestRun(twoWords);
    expect(pressKey(untouched, " ", 5000)).toBe(untouched);
  });

  it("counts Space before the first letter of a passage as a mistake", () => {
    expect(pressKey(startTestRun(passage("ab")), " ", 5000).state.totalKeystrokes).toBe(1);
  });

  it("records the keys that give the same state when they're replayed", () => {
    const run = type(startTestRun(twoWords), [
      ["n", 0],
      ["x", 100],
      [" ", 200],
      [BACKSPACE, 300],
      [BACKSPACE, 400],
      ["o", 500],
      [" ", 600],
      ["o", 700],
      ["n", 800],
    ]);
    expect(run.state.finished).toBe(true);
    expect(run.events).toHaveLength(9);
    expect(run.events.reduce(applyWordsKey, createWordsState(twoWords.words, 0))).toEqual(run.state);
    expect(pressKey(run, "x", 900)).toBe(run);
  });

  it("ends a time test at the limit, without recording the late key", () => {
    const run = type(startTestRun(timed), [
      ["n", 1000],
      ["o", 15_900],
      [" ", 3_600_000],
    ]);
    expect(run.state).toMatchObject({ finished: true, abandoned: false, durationMs: 15_000 });
    expect(run.events).toEqual([
      { key: "n", t: 0 },
      { key: "o", t: 14_900 },
    ]);
  });
});

describe("runOutOfTime", () => {
  it("finishes a time test with the full time", () => {
    const typing = type(startTestRun(timed), [
      ["n", 1000],
      ["o", 12_000],
    ]);
    const run = runOutOfTime(typing);
    expect(run.state).toMatchObject({ finished: true, abandoned: false, durationMs: 15_000 });
    expect(run.events).toBe(typing.events);
    const replayed = run.events.reduce(applyWordsKey, createWordsState(timed.words, 15_000));
    expect(timeUp(replayed)).toEqual(run.state);
  });

  it("does nothing before the first letter, or without a time limit", () => {
    for (const run of [
      startTestRun(timed),
      pressKey(startTestRun(twoWords), "n", 0),
      pressKey(startTestRun(passage("ab")), "a", 0),
    ]) {
      expect(runOutOfTime(run)).toBe(run);
    }
  });
});

describe("liveStats", () => {
  it("lowers the WPM while nobody types, in every kind of test", () => {
    for (const test of [passage("no on"), twoWords]) {
      const run = type(startTestRun(test), [
        ["n", 0],
        ["o", 1000],
      ]);
      expect(liveStats(run, 0).wpm).toBeCloseTo(24);
      expect(liveStats(run, 4)).toMatchObject({ durationMs: 4000, wpm: 6 });
    }
  });
});
