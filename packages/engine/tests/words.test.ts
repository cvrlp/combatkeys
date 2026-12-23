import { describe, expect, it } from "vitest";
import { applyWordsKey, BACKSPACE, createWordsState, letterStatuses, timeUp } from "../src";

describe("applyWordsKey", () => {
  it.each(["h", " ", BACKSPACE])("doesn't change the state it was given: %j", (key) => {
    const typed = Object.freeze(["ho", "t"]);
    const before = Object.freeze({ ...createWordsState(["hi", "there"], 0), typed });
    applyWordsKey(before, { key, t: 100 });
    expect(before.typed).toEqual(["ho", "t"]);
  });

  it("ignores keys once the test is finished", () => {
    const finished = timeUp(createWordsState(["hi"], 15_000));
    expect(applyWordsKey(finished, { key: "h", t: 100 })).toBe(finished);
  });
});

describe("timeUp", () => {
  it("changes nothing without a time limit", () => {
    const state = createWordsState(["hi"], 0);
    expect(timeUp(state)).toBe(state);
  });

  it("changes nothing when called twice", () => {
    const finished = timeUp(createWordsState(["hi"], 15_000));
    expect(timeUp(finished)).toBe(finished);
  });
});

describe("letterStatuses", () => {
  it("marks typed letters, the current one and the rest", () => {
    expect(letterStatuses("there", "tx", "current")).toEqual([
      "correct",
      "incorrect",
      "current",
      "pending",
      "pending",
    ]);
  });

  it("has no current letter once the word is fully typed", () => {
    expect(letterStatuses("hi", "hi", "current")).toEqual(["correct", "correct"]);
  });

  it("marks letters past the end of the word as extra", () => {
    expect(letterStatuses("hi", "hixy", "current")).toEqual([
      "correct",
      "correct",
      "extra",
      "extra",
    ]);
  });

  it("marks skipped letters as missed", () => {
    expect(letterStatuses("there", "th", "done")).toEqual([
      "correct",
      "correct",
      "missed",
      "missed",
      "missed",
    ]);
  });

  it("leaves words ahead pending", () => {
    expect(letterStatuses("hi", "", "ahead")).toEqual(["pending", "pending"]);
  });
});
