const NAME_CHANGE_GAP_MS = 30 * 24 * 60 * 60 * 1000;

export type Zone = "local" | "UTC";

function dateFormats(month: "long" | "short"): Record<Zone, Intl.DateTimeFormat> {
  const options = { day: "numeric", month, year: "numeric" } as const;
  return {
    local: new Intl.DateTimeFormat("en-GB", options),
    UTC: new Intl.DateTimeFormat("en-GB", { ...options, timeZone: "UTC" }),
  };
}

const LONG_DATE = dateFormats("long");
const SHORT_DATE = dateFormats("short");

const DATE_AND_TIME = new Intl.DateTimeFormat("en-GB", {
  day: "numeric",
  month: "short",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

export function formatDuration(seconds: number): string {
  if (seconds < 60) return `${seconds} s`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes} min`;
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  return rest === 0 ? `${hours} h` : `${hours} h ${rest} min`;
}

export function nextNameChange(nameChangedAt: string | null): Date | null {
  if (nameChangedAt === null) return null;
  return new Date(Date.parse(nameChangedAt) + NAME_CHANGE_GAP_MS);
}

export function longDate(date: Date | string, zone: Zone = "local"): string {
  return LONG_DATE[zone].format(new Date(date));
}

export function shortDate(date: Date | string, zone: Zone = "local"): string {
  return SHORT_DATE[zone].format(new Date(date));
}

export function dateAndTime(date: Date | string): string {
  return DATE_AND_TIME.format(new Date(date));
}

export function percent(fraction: number): string {
  return `${Math.floor(fraction * 100)}%`;
}

export const NOTHING = "–";

export function consistencyText(value: number | null): string {
  return value === null ? NOTHING : `${Math.round(value)}%`;
}
