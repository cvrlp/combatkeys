import { describe, expect, it } from "vitest";
import { applyKey, charStatuses, createState, type KeystrokeEvent } from "../src";

function typed(text: string, keys: string) {
  return [...keys]
    .map((key, t): KeystrokeEvent => ({ key, t }))
    .reduce(applyKey, createState(text));
}

describe("charStatuses", () => {
  it("marks the first character as current before any typing", () => {
    expect(charStatuses(createState("cat"))).toEqual(["current", "pending", "pending"]);
  });

  it("shows a mistake as incorrect, with the next character current", () => {
    expect(charStatuses(typed("cat", "cx"))).toEqual(["correct", "incorrect", "current"]);
  });

  it("marks every character correct when finished", () => {
    expect(charStatuses(typed("cat", "cat"))).toEqual(["correct", "correct", "correct"]);
  });

  it("stops marking mistakes at the end of the text", () => {
    expect(charStatuses(typed("cat", "xyzw"))).toEqual(["incorrect", "incorrect", "incorrect"]);
  });
});
