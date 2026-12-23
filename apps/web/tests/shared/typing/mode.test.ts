import { describe, expect, it } from "vitest";
import { DEFAULT_MODE, MODES, modeToString, parseMode } from "@/shared/typing/mode";

describe("parseMode", () => {
  it("reads back every mode it writes", () => {
    expect(MODES.map(modeToString)).toEqual([
      "time-15",
      "time-30",
      "time-60",
      "words-10",
      "words-25",
      "words-50",
      "passage",
    ]);
    expect(MODES.map(modeToString).map(parseMode)).toEqual(MODES);
  });

  it.each([undefined, "", "time-45", "words-", "words-25 ", "zen"])(
    "gives the default for %j",
    (value) => {
      expect(parseMode(value)).toBe(DEFAULT_MODE);
    },
  );
});
