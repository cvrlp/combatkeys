export const PASSWORD_RULE = "8–64 characters, with a capital letter, a number and a symbol.";

export function passwordProblem(password: string): string | null {
  const fits =
    password.length >= 8 &&
    password.length <= 64 &&
    /[A-Z]/.test(password) &&
    /[0-9]/.test(password) &&
    /[^A-Za-z0-9]/.test(password);
  return fits ? null : PASSWORD_RULE;
}
