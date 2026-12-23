import { describe, expect, it } from "vitest";
import { nextNameChange } from "@/features/account/settings/nameChange";

describe("nextNameChange", () => {
  it("allows a change any time before the first one", () => {
    expect(nextNameChange(null)).toBeNull();
  });

  it("allows the next change 30 days after the last", () => {
    expect(nextNameChange("2026-12-16T10:00:00Z")).toEqual(new Date("2027-01-15T10:00:00Z"));
  });
});
