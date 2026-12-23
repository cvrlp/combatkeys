import { BACKSPACE } from "@combatkeys/engine";
import { describe, expect, it } from "vitest";
import { toEngineKey, type KeyLike } from "@/shared/typing/keyboard";

const k = (key: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key,
  ctrlKey: false,
  metaKey: false,
  altKey: false,
  isComposing: false,
  ...mods,
});

describe("toEngineKey", () => {
  it.each(["a", "Z", " ", "!", "~"])("passes characters through: %s", (key) => {
    expect(toEngineKey(k(key))).toBe(key);
  });

  it.each(["é", "ñ", "€"])("ignores characters outside printable ASCII: %s", (key) => {
    expect(toEngineKey(k(key))).toBeNull();
  });

  it("passes Backspace", () => {
    expect(toEngineKey(k("Backspace"))).toBe(BACKSPACE);
  });

  it.each(["Shift", "CapsLock", "Tab", "Enter", "ArrowLeft", "F5", "Escape", "Dead", "Unidentified"])(
    "ignores non-character keys: %s",
    (key) => {
      expect(toEngineKey(k(key))).toBeNull();
    },
  );

  it("ignores Ctrl shortcuts", () => {
    expect(toEngineKey(k("r", { ctrlKey: true }))).toBeNull();
  });

  it("ignores Cmd shortcuts", () => {
    expect(toEngineKey(k("l", { metaKey: true }))).toBeNull();
  });

  it("ignores Ctrl+V paste", () => {
    expect(toEngineKey(k("v", { ctrlKey: true }))).toBeNull();
  });

  it("accepts AltGr characters (reported as Ctrl+Alt on Windows)", () => {
    expect(toEngineKey(k("@", { ctrlKey: true, altKey: true }))).toBe("@");
  });

  it("ignores Ctrl+Backspace", () => {
    expect(toEngineKey(k("Backspace", { ctrlKey: true }))).toBeNull();
  });

  it("ignores keys during IME composition", () => {
    expect(toEngineKey(k("a", { isComposing: true }))).toBeNull();
  });
});
