import { normalizeText } from "@combatkeys/engine";
import { describe, expect, it } from "vitest";
import { PASSAGES } from "./passages";

describe("PASSAGES", () => {
  it("has at least 10 passages", () => {
    expect(PASSAGES.length).toBeGreaterThanOrEqual(10);
  });

  it("has unique ids", () => {
    expect(new Set(PASSAGES.map((p) => p.id)).size).toBe(PASSAGES.length);
  });

  it.each(PASSAGES)("$id is already normalized", (p) => {
    expect(normalizeText(p.body)).toBe(p.body);
  });

  it.each(PASSAGES)("$id is 100-500 characters", (p) => {
    expect(p.body.length).toBeGreaterThanOrEqual(100);
    expect(p.body.length).toBeLessThanOrEqual(500);
  });

  it.each(PASSAGES)("$id records its source", (p) => {
    expect(p.source.length).toBeGreaterThan(0);
  });
});
