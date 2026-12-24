import { describe, expect, it } from "vitest";
import { passageSource } from "@/features/typing-test/passageSource";

describe("passageSource", () => {
  it("separates the name from its address", () => {
    expect(
      passageSource("Moby-Dick, Herman Melville (https://www.gutenberg.org/ebooks/2701)"),
    ).toEqual({
      name: "Moby-Dick, Herman Melville",
      address: "https://www.gutenberg.org/ebooks/2701",
    });
  });

  it("keeps other brackets in the name", () => {
    expect(passageSource("Essays (1841), R. W. Emerson (https://example.com/a)")).toEqual({
      name: "Essays (1841), R. W. Emerson",
      address: "https://example.com/a",
    });
  });

  it.each(["The heist, written for CombatKeys", "A book (javascript:alert(1))", "A book (http://a.b) and more"])(
    "shows %s as it is, without a link",
    (source) => {
      expect(passageSource(source)).toEqual({ name: source, address: null });
    },
  );
});
