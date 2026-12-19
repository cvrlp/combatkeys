import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { expect, it } from "vitest";
import { consistency, type KeystrokeEvent } from "../src";

interface ConsistencyCase {
  name: string;
  events: KeystrokeEvent[];
  durationMs: number;
  expected: { consistency: number };
}

const TOLERANCE = 0.01;
const dir = fileURLToPath(new URL("../../../spec/conformance/consistency", import.meta.url));
const cases: ConsistencyCase[] = readdirSync(dir)
  .filter((file) => file.endsWith(".json"))
  .sort()
  .map((file) => JSON.parse(readFileSync(join(dir, file), "utf8")) as ConsistencyCase);

it("finds the consistency cases", () => {
  expect(cases.length).toBeGreaterThanOrEqual(8);
});

it.each(cases)("$name", ({ events, durationMs, expected }) => {
  const difference = Math.abs(consistency(events, durationMs) - expected.consistency);
  expect(difference).toBeLessThanOrEqual(TOLERANCE);
});
