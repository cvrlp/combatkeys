export type WordMode = { kind: "time" | "words"; length: number };
export type Mode = WordMode | { kind: "passage" };

export const MODE_COOKIE = "mode";
const ONE_YEAR_S = 60 * 60 * 24 * 365;

export const MODES: readonly Mode[] = [
  { kind: "time", length: 15 },
  { kind: "time", length: 30 },
  { kind: "time", length: 60 },
  { kind: "words", length: 10 },
  { kind: "words", length: 25 },
  { kind: "words", length: 50 },
  { kind: "passage" },
];

export const DEFAULT_MODE: Mode = { kind: "time", length: 60 };

export function modeToString(mode: Mode): string {
  return mode.kind === "passage" ? "passage" : `${mode.kind}-${mode.length}`;
}

export function parseMode(value: string | undefined): Mode {
  return MODES.find((mode) => modeToString(mode) === value) ?? DEFAULT_MODE;
}

export function rememberMode(mode: Mode) {
  document.cookie = `${MODE_COOKIE}=${modeToString(mode)}; path=/; max-age=${ONE_YEAR_S}; samesite=lax`;
}
