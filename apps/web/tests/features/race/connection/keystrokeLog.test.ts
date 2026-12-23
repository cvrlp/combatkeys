import type { KeystrokeEvent } from "@combatkeys/engine";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createKeystrokeLog } from "@/features/race/connection/keystrokeLog";

const key = (t: number): KeystrokeEvent => ({ key: "a", t });
const keys = (from: number, to: number) =>
  Array.from({ length: to - from }, (_, i) => key(from + i));
const race = { id: "race-1", text: "a".repeat(1000) };

describe("createKeystrokeLog", () => {
  const send = vi.fn<(raceId: string, batch: KeystrokeEvent[]) => void>();

  function startLog() {
    const log = createKeystrokeLog(send);
    log.start("race-1");
    return log;
  }

  beforeEach(() => {
    vi.useFakeTimers();
    send.mockClear();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("sends what was typed every 100 ms, in order", () => {
    const log = startLog();
    log.push(key(1));
    vi.advanceTimersByTime(60);
    log.push(key(61));
    vi.advanceTimersByTime(39);
    expect(send).not.toHaveBeenCalled();

    vi.advanceTimersByTime(1);
    expect(send.mock.calls).toEqual([["race-1", [key(1), key(61)]]]);

    log.push(key(200));
    vi.advanceTimersByTime(100);
    expect(send.mock.calls[1]).toEqual(["race-1", [key(200)]]);
  });

  it("sends nothing while nobody types", () => {
    const log = startLog();
    log.flush();
    vi.advanceTimersByTime(1000);

    expect(send).not.toHaveBeenCalled();
  });

  it("flushes at once, and only once", () => {
    const log = startLog();
    log.push(key(1));
    log.flush();
    expect(send.mock.calls).toEqual([["race-1", [key(1)]]]);

    vi.advanceTimersByTime(1000);
    expect(send).toHaveBeenCalledTimes(1);
  });

  it("waits a full 100 ms again after each batch", () => {
    const log = startLog();
    for (const t of [0, 20, 40]) {
      log.push(key(t));
      vi.advanceTimersByTime(20);
    }
    log.flush();
    log.push(key(60));
    vi.advanceTimersByTime(99);
    expect(send).toHaveBeenCalledTimes(1);

    vi.advanceTimersByTime(1);
    expect(send).toHaveBeenCalledTimes(2);
  });

  it("never sends more than 200 keystrokes in one batch", () => {
    const log = startLog();
    keys(0, 250).forEach(log.push);
    vi.advanceTimersByTime(100);

    expect(send.mock.calls.map(([, batch]) => batch.length)).toEqual([200, 50]);
    expect(send.mock.calls.flatMap(([, batch]) => batch)).toEqual(keys(0, 250));
  });

  it("forgets the last race when a new one starts", () => {
    const log = startLog();
    log.push(key(1));
    log.start("race-2");
    vi.advanceTimersByTime(1000);
    expect(send).not.toHaveBeenCalled();

    log.push(key(2));
    vi.advanceTimersByTime(100);
    expect(send.mock.calls).toEqual([["race-2", [key(2)]]]);
  });

  it("only collects keys while paused, and sends what the server misses on resume", () => {
    const log = startLog();
    keys(0, 5).forEach(log.push);
    log.flush();
    log.push(key(5));
    log.pause();
    log.push(key(6));
    log.flush();
    vi.advanceTimersByTime(1000);
    expect(send).toHaveBeenCalledTimes(1);

    expect(log.resume(race, keys(0, 3), 9000)).toEqual(keys(0, 7));
    expect(send.mock.calls.slice(1)).toEqual([["race-1", keys(3, 7)]]);

    log.push(key(9001));
    vi.advanceTimersByTime(100);
    expect(send.mock.calls.slice(2)).toEqual([["race-1", [key(9001)]]]);
  });

  it("sends nothing on resume when the server has everything", () => {
    const log = startLog();
    keys(0, 5).forEach(log.push);
    log.flush();
    log.pause();

    expect(log.resume(race, keys(0, 5), 9000)).toEqual(keys(0, 5));
    expect(send).toHaveBeenCalledTimes(1);
  });

  it("splits a long absence into several batches", () => {
    const log = startLog();
    log.pause();
    keys(0, 450).forEach(log.push);
    log.resume(race, [], 9000);

    expect(send.mock.calls.map(([, batch]) => batch.length)).toEqual([200, 200, 50]);
  });

  it("starts new races after a pause", () => {
    const log = startLog();
    log.pause();
    log.start("race-2");
    log.push(key(1));
    log.flush();

    expect(send.mock.calls).toEqual([["race-2", [key(1)]]]);
  });

  it("gives a finish the server never saw the time of the return", () => {
    const log = startLog();
    log.push(key(10));
    log.flush();
    log.pause();
    log.push(key(20));
    log.push(key(30));
    log.push(key(31));
    const finished = [key(10), key(20), key(4000)];

    expect(log.resume({ id: "race-1", text: "aaa" }, [key(10)], 4000)).toEqual(finished);
    expect(send.mock.calls.slice(1)).toEqual([["race-1", finished.slice(1)]]);
  });

  it("leaves a finish alone that the server already has", () => {
    const log = startLog();
    [key(10), key(20)].forEach(log.push);
    log.flush();
    log.pause();

    expect(log.resume({ id: "race-1", text: "aa" }, [key(10), key(20)], 4000)).toEqual([
      key(10),
      key(20),
    ]);
    expect(send).toHaveBeenCalledTimes(1);
  });

  it.each([
    ["it knows nothing, like after a reload", []],
    ["another tab typed on", [key(0), key(1)]],
    ["another tab typed something else", [key(0), key(1), key(2), key(3), key(4)]],
    ["another tab typed another letter", [key(0), key(1), { key: "b", t: 50 }]],
  ])("takes over the server's keys when %s", (_, mine) => {
    const log = startLog();
    log.pause();
    mine.forEach(log.push);
    const received = [key(0), key(1), key(50)];

    expect(log.resume(race, received, 9000)).toEqual(received);
    expect(send).not.toHaveBeenCalled();

    log.push(key(60));
    log.flush();
    expect(send.mock.calls).toEqual([["race-1", [key(60)]]]);
  });

  it("doesn't mix up two races", () => {
    const log = startLog();
    log.pause();
    log.push(key(1));

    expect(log.resume({ ...race, id: "race-2" }, [], 9000)).toEqual([]);
    expect(send).not.toHaveBeenCalled();
    log.push(key(2));
    log.flush();
    expect(send.mock.calls).toEqual([["race-2", [key(2)]]]);
  });
});
