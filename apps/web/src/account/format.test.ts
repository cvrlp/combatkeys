import { describe, expect, it } from "vitest";
import { consistencyText, formatDuration, longDate, nextNameChange, shortDate } from "./format";

describe("formatDuration", () => {
  it.each([
    [0, "0 s"],
    [45, "45 s"],
    [59, "59 s"],
    [60, "1 min"],
    [720, "12 min"],
    [3_599, "59 min"],
    [3_600, "1 h"],
    [11_520, "3 h 12 min"],
  ])("writes %i seconds as %s", (seconds, written) => {
    expect(formatDuration(seconds)).toBe(written);
  });
});

describe("consistencyText", () => {
  it.each([
    [86.6, "87%"],
    [86.4, "86%"],
    [100, "100%"],
    [0, "0%"],
    [null, "–"],
  ])("writes %s as %s", (value, written) => {
    expect(consistencyText(value)).toBe(written);
  });
});

describe("nextNameChange", () => {
  it("allows a change any time before the first one", () => {
    expect(nextNameChange(null)).toBeNull();
  });

  it("allows the next change 30 days after the last", () => {
    expect(nextNameChange("2026-12-16T10:00:00Z")).toEqual(new Date("2027-01-15T10:00:00Z"));
  });
});

describe("longDate", () => {
  it("writes the month out", () => {
    expect(longDate(new Date(2027, 0, 15, 12))).toBe("15 January 2027");
  });

  it("can give the date in UTC", () => {
    expect(longDate("2026-12-17T23:30:00Z", "UTC")).toBe("17 December 2026");
    expect(longDate("2026-12-18T00:30:00Z", "UTC")).toBe("18 December 2026");
  });
});

describe("shortDate", () => {
  it("can give the date in UTC", () => {
    expect(shortDate("2026-12-17T23:30:00Z", "UTC")).toBe("17 Dec 2026");
    expect(shortDate("2026-12-18T00:30:00Z", "UTC")).toBe("18 Dec 2026");
  });
});
