"use client";

import { longDate, shortDate } from "@/shared/lib/format";
import { useHydrated } from "@/shared/lib/useHydrated";

const FORMATS = { long: longDate, short: shortDate };

export function LocalDate({ date, format }: { date: string; format: keyof typeof FORMATS }) {
  const hydrated = useHydrated();
  return <time dateTime={date}>{FORMATS[format](date, hydrated ? "local" : "UTC")}</time>;
}
