import { createState } from "@combatkeys/engine";
import { describe, expect, it } from "vitest";
import type { PassageTest, WordTest } from "@/features/typing-test/fetchTest";
import { pressKey, runOutOfTime, startTestRun, type TestRun } from "@/features/typing-test/run";
import { speedOverTime } from "@/features/typing-test/speedOverTime";

const WORD_GAP_MS = 200;

function passage(body: string): PassageTest {
  return {
    mode: { kind: "passage" },
    text: { id: "text-a", body, source: "Test", license: "original" },
  };
}

function typeEvenly(run: TestRun, keys: string, gap: (index: number) => number): TestRun {
  let now = 5000;
  return [...keys].reduce((current, key, i) => {
    now += i === 0 ? 0 : gap(i);
    return pressKey(current, key, now);
  }, run);
}

describe("speedOverTime", () => {
  it("is flat for even typing", () => {
    const text = "a".repeat(101);
    const line = speedOverTime(typeEvenly(startTestRun(passage(text)), text, () => WORD_GAP_MS));
    expect(line[0]!.ms).toBe(0);
    expect(line.at(-1)!.ms).toBe(20_000);
    for (const { wpm } of line) expect(Math.abs(wpm - 60)).toBeLessThan(9);
  });

  it("rises when the typing gets faster", () => {
    const text = "a".repeat(200);
    const line = speedOverTime(typeEvenly(startTestRun(passage(text)), text, (i) => (i < 100 ? 200 : 100)));
    expect(line[5]!.wpm).toBeLessThan(75);
    expect(line.at(-5)!.wpm).toBeGreaterThan(110);
  });

  it("only counts what the wpm counts", () => {
    const words = Array.from({ length: 60 }, () => "ab");
    const test: WordTest = { mode: { kind: "time", length: 15 }, seed: 7, words };
    const wrong = typeEvenly(startTestRun(test), "ax ".repeat(24), () => 200);
    const line = speedOverTime(runOutOfTime(wrong));
    expect(line.at(-1)!.ms).toBe(15_000);
    for (const { wpm } of line) {
      expect(wpm).toBeGreaterThanOrEqual(0);
      expect(wpm).toBeLessThan(10);
    }
  });

  it("is empty when no time has passed", () => {
    const run = startTestRun(passage("a"));
    expect(speedOverTime({ ...run, state: createState("a") } as TestRun)).toEqual([]);
  });
});
