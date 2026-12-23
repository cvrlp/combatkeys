import { describe, expect, it } from "vitest";
import { safeNext } from "@/features/account/sign-in/safeNext";

describe("safeNext", () => {
  it.each(["/account", "/room/K7M2QX", "/user/ann?tab=races#best"])("keeps %s", (next) => {
    expect(safeNext(next)).toBe(next);
  });

  it.each([
    ["another site without a scheme", "//evil.example/account"],
    ["another site", "https://evil.example/account"],
    ["a backslash that browsers read as a slash", "/\\evil.example/account"],
    ["a tab that browsers drop", "/\t/evil.example/account"],
    ["a script", "javascript:alert(1)"],
    ["a relative path", "account"],
    ["a broken address", "//["],
    ["an empty string", ""],
    ["nothing", null],
  ])("sends %s to the typing test", (_, next) => {
    expect(safeNext(next)).toBe("/");
  });
});
