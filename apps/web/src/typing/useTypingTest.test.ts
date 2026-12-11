import { applyKey, BACKSPACE, createState } from "@combatkeys/engine";
import { describe, expect, it } from "vitest";
import { recordKey, startRun } from "./useTypingTest";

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
