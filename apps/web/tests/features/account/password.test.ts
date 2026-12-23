import { describe, expect, it } from "vitest";
import { PASSWORD_RULE, passwordProblem } from "@/features/account/password";

describe("passwordProblem", () => {
  it("accepts a password with a capital letter, a number and a symbol", () => {
    expect(passwordProblem("Abcdef1!")).toBeNull();
    expect(passwordProblem(`A1!${"a".repeat(61)}`)).toBeNull();
  });

  it.each([
    ["7 characters", "Abcde1!"],
    ["65 characters", `A1!${"a".repeat(62)}`],
    ["no capital letter", "abcdef1!"],
    ["no number", "Abcdefg!"],
    ["no symbol", "Abcdefg1"],
    ["nothing", ""],
  ])("answers with the rule for %s", (_, password) => {
    expect(passwordProblem(password)).toBe(PASSWORD_RULE);
  });

  it("states the rule in the approved wording", () => {
    expect(PASSWORD_RULE).toBe("8–64 characters, with a capital letter, a number and a symbol.");
  });
});
