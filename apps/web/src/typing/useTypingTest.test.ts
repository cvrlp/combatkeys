import { applyKey, BACKSPACE, createState } from "@combatkeys/engine";
import { describe, expect, it } from "vitest";
import { pressKey, recordKey, startRun, startSoloRun } from "./useTypingTest";

describe("recordKey", () => {
  it("records every key, so replaying them gives the same state", () => {
    const keys = [
      { key: "a", t: 0 },
      { key: "x", t: 90 },
      { key: BACKSPACE, t: 180 },
      { key: "b", t: 260 },
    ];

    const run = keys.reduce(recordKey, startRun("abc"));

    expect(run.events).toEqual(keys);
    expect(run.state).toEqual(keys.reduce(applyKey, createState("abc")));
  });

  it("stops recording once the text is finished", () => {
    const finished = [
      { key: "a", t: 0 },
      { key: "b", t: 100 },
    ].reduce(recordKey, startRun("ab"));
    expect(finished.state.finished).toBe(true);

    expect(recordKey(finished, { key: "c", t: 200 })).toBe(finished);
  });
});

describe("pressKey", () => {
  it("starts the clock at the first letter", () => {
    const run = pressKey(pressKey(startSoloRun("abc"), "a", 5000), "b", 5090.4);
    expect(run.startedAt).toBe(5000);
    expect(run.events).toEqual([
      { key: "a", t: 0 },
      { key: "b", t: 90 },
    ]);
  });

  it("ignores Backspace before the first letter", () => {
    const untouched = startSoloRun("ab");
    expect(pressKey(untouched, BACKSPACE, 5000)).toBe(untouched);
  });
});
