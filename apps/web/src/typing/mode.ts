export type WordMode = { kind: "time" | "words"; length: number };
export type Mode = WordMode | { kind: "passage" };

export const MODE_COOKIE = "mode";
const ONE_YEAR_S = 60 * 60 * 24 * 365;

export const WORD_MODES: readonly WordMode[] = [
  { kind: "time", length: 15 },
  { kind: "time", length: 30 },
  { kind: "time", length: 60 },
  { kind: "words", length: 10 },
  { kind: "words", length: 25 },
  { kind: "words", length: 50 },
];

export const MODES: readonly Mode[] = [...WORD_MODES, { kind: "passage" }];

export const DEFAULT_MODE: WordMode = { kind: "time", length: 60 };

export function modeToString(mode: Mode): string {
  return mode.kind === "passage" ? "passage" : `${mode.kind}-${mode.length}`;
}

export function parseMode(value: string | undefined): Mode {
  return MODES.find((mode) => modeToString(mode) === value) ?? DEFAULT_MODE;
}

export function rememberMode(mode: Mode) {
  document.cookie = `${MODE_COOKIE}=${modeToString(mode)}; path=/; max-age=${ONE_YEAR_S}; samesite=lax`;
}

export function fullName(mode: Mode): string {
  if (mode.kind === "passage") return "Book passage";
  return `${mode.length} ${mode.kind === "time" ? "seconds" : "words"}`;
}
