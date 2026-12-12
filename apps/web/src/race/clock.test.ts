import { afterEach, describe, expect, it, vi } from "vitest";
import { estimateClockOffset, localNow } from "./clock";

describe("estimateClockOffset", () => {
  it("uses the sample with the shortest round trip", () => {
    const slow = { sentAt: 1000, serverTime: 5100, receivedAt: 1200 };
    const fast = { sentAt: 2000, serverTime: 6040, receivedAt: 2040 };
    const slower = { sentAt: 3000, serverTime: 7290, receivedAt: 3300 };

    expect(estimateClockOffset([slow, fast, slower])).toBe(4020);
  });

  it("is negative when the player's clock is ahead", () => {
    expect(estimateClockOffset([{ sentAt: 9000, serverTime: 4010, receivedAt: 9020 }])).toBe(-5000);
  });

  it("needs at least one sample", () => {
    expect(() => estimateClockOffset([])).toThrow("no clock samples");
  });
});

describe("localNow", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("is the current time", () => {
    expect(Math.abs(localNow() - Date.now())).toBeLessThan(1000);
  });

  it("keeps counting when the computer's clock is changed", () => {
    const before = localNow();
    vi.useFakeTimers({ toFake: ["Date"], now: 0 });

    const passed = localNow() - before;

    expect(passed).toBeGreaterThanOrEqual(0);
    expect(passed).toBeLessThan(1000);
  });
});
