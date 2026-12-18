const NAME_CHANGE_GAP_MS = 30 * 24 * 60 * 60 * 1000;

const LONG_DATE = new Intl.DateTimeFormat("en-GB", {
  day: "numeric",
  month: "long",
  year: "numeric",
});

const SHORT_DATE = new Intl.DateTimeFormat("en-GB", {
  day: "numeric",
  month: "short",
  year: "numeric",
});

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

export function longDate(date: Date | string): string {
  return LONG_DATE.format(new Date(date));
}

export function shortDate(date: Date | string): string {
  return SHORT_DATE.format(new Date(date));
}

export function dateAndTime(date: Date | string): string {
  return DATE_AND_TIME.format(new Date(date));
}

export function percent(fraction: number): string {
  return `${Math.floor(fraction * 100)}%`;
}
