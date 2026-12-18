"use client";

import { useHydrated } from "@/typing/useHydrated";
import { longDate, shortDate } from "./format";

const FORMATS = { long: longDate, short: shortDate };

export function LocalDate({ date, format }: { date: string; format: keyof typeof FORMATS }) {
  const hydrated = useHydrated();
  return <time dateTime={date}>{FORMATS[format](date, hydrated ? "local" : "UTC")}</time>;
}
