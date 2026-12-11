import { describe, expect, it } from "vitest";
import { isPrintableAscii, normalizeText } from "../src";

describe("normalizeText", () => {
  it("replaces typographic punctuation with keyboard characters", () => {
    const raw = "\u201CHello,\u201D she said \u2014 it\u2019s fine\u2026";
    expect(normalizeText(raw)).toBe("\"Hello,\" she said - it's fine...");
  });

  it("collapses whitespace and line breaks into single spaces, and trims", () => {
    expect(normalizeText("  line one\n\nline   two\t ")).toBe("line one line two");
  });

  it("turns non-breaking spaces into normal spaces", () => {
    expect(normalizeText("a\u00A0b")).toBe("a b");
  });

  it("rejects characters a keyboard can't type", () => {
    expect(() => normalizeText("caf\u00E9")).toThrow(/Untypeable character "é" at index 3/);
  });
});


describe("isPrintableAscii", () => {
  it.each([" ", "a", "Z", "!", "~"])("accepts %j", (char) => {
    expect(isPrintableAscii(char)).toBe(true);
  });

  it.each([
    { name: "an empty string", char: "" },
    { name: "two characters", char: "ab" },
    { name: "a newline", char: "\n" },
    { name: "a tab", char: "\t" },
    { name: "the delete character", char: "\x7f" },
    { name: "an accented letter", char: "é" },
    { name: "the euro sign", char: "€" },
    { name: "an emoji", char: "😀" },
  ])("rejects $name", ({ char }) => {
    expect(isPrintableAscii(char)).toBe(false);
  });
});
