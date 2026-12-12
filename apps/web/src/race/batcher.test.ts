import type { KeystrokeEvent } from "@combatkeys/engine";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createKeystrokeBatcher } from "./batcher";

const key = (t: number): KeystrokeEvent => ({ key: "a", t });

describe("createKeystrokeBatcher", () => {
  const send = vi.fn<(batch: KeystrokeEvent[]) => void>();

  beforeEach(() => {
    vi.useFakeTimers();
    send.mockClear();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("sends what was typed every 100 ms, in order", () => {
    const batcher = createKeystrokeBatcher(send);
    batcher.push(key(1));
    vi.advanceTimersByTime(60);
    batcher.push(key(61));
    vi.advanceTimersByTime(39);
    expect(send).not.toHaveBeenCalled();

    vi.advanceTimersByTime(1);
    expect(send.mock.calls).toEqual([[[key(1), key(61)]]]);

    batcher.push(key(200));
    vi.advanceTimersByTime(100);
    expect(send.mock.calls[1]).toEqual([[key(200)]]);
  });

  it("sends nothing while nobody types", () => {
    const batcher = createKeystrokeBatcher(send);
    batcher.flush();
    vi.advanceTimersByTime(1000);

    expect(send).not.toHaveBeenCalled();
  });

  it("flushes at once, and only once", () => {
    const batcher = createKeystrokeBatcher(send);
    batcher.push(key(1));
    batcher.flush();
    expect(send.mock.calls).toEqual([[[key(1)]]]);

    vi.advanceTimersByTime(1000);
    expect(send).toHaveBeenCalledTimes(1);
  });

  it("waits a full 100 ms again after each batch", () => {
    const batcher = createKeystrokeBatcher(send);
    for (const t of [0, 20, 40]) {
      batcher.push(key(t));
      vi.advanceTimersByTime(20);
    }
    batcher.flush();
    batcher.push(key(60));
    vi.advanceTimersByTime(99);
    expect(send).toHaveBeenCalledTimes(1);

    vi.advanceTimersByTime(1);
    expect(send).toHaveBeenCalledTimes(2);
  });

  it("never sends more than 200 keystrokes in one batch", () => {
    const batcher = createKeystrokeBatcher(send);
    for (let i = 0; i < 250; i++) batcher.push(key(i));
    vi.advanceTimersByTime(100);

    expect(send.mock.calls.map(([batch]) => batch.length)).toEqual([200, 50]);
    expect(send.mock.calls.flatMap(([batch]) => batch.map((k) => k.t))).toEqual(
      Array.from({ length: 250 }, (_, i) => i),
    );
  });

  it("discards what hasn't been sent, then keeps working", () => {
    const batcher = createKeystrokeBatcher(send);
    batcher.push(key(1));
    batcher.discard();
    vi.advanceTimersByTime(1000);
    expect(send).not.toHaveBeenCalled();

    batcher.push(key(2));
    vi.advanceTimersByTime(100);
    expect(send.mock.calls).toEqual([[[key(2)]]]);
  });
});
