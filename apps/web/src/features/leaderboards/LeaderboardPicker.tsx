import Link from "next/link";
import type { ReactNode } from "react";
import { Picker, PickerGroup, pickerOption } from "@/shared/components/Picker";
import { WORD_MODES, fullName } from "@/shared/typing/mode";
import { leaderboardHref, type LeaderboardQuery } from "./query";

const PERIODS = [
  { period: "all", label: "all time" },
  { period: "today", label: "today" },
] as const;

interface OptionProps {
  query: LeaderboardQuery;
  chosen: boolean;
  label?: string;
  children: ReactNode;
}

function Option({ query, chosen, label, children }: OptionProps) {
  return (
    <Link
      href={leaderboardHref(query)}
      scroll={false}
      aria-label={label}
      aria-current={chosen ? "true" : undefined}
      className={`px-3 sm:px-4 ${pickerOption(chosen)}`}
    >
      {children}
    </Link>
  );
}

export function LeaderboardPicker({ query }: { query: LeaderboardQuery }) {
  const test = query.list === "test" ? query : null;
  return (
    <div className="relative flex flex-wrap gap-x-6 gap-y-3">
      <Picker label="Which list" className="contents">
        {(["time", "words"] as const).map((kind) => (
          <PickerGroup key={kind} label={kind}>
            {WORD_MODES.filter((mode) => mode.kind === kind).map((mode) => (
              <Option
                key={mode.length}
                query={{
                  list: "test",
                  mode: kind,
                  length: mode.length,
                  period: test?.period ?? "all",
                  page: 1,
                }}
                chosen={test?.mode === kind && test.length === mode.length}
                label={fullName(mode)}
              >
                {mode.length}
              </Option>
            ))}
          </PickerGroup>
        ))}
        <PickerGroup label="races">
          <Option query={{ list: "races", page: 1 }} chosen={query.list === "races"}>
            rating
          </Option>
        </PickerGroup>
      </Picker>
      {test && (
        <Picker label="Which period" className="flex">
          <PickerGroup label="period">
            {PERIODS.map(({ period, label }) => (
              <Option
                key={period}
                query={{ ...test, period, page: 1 }}
                chosen={test.period === period}
              >
                {label}
              </Option>
            ))}
          </PickerGroup>
        </Picker>
      )}
    </div>
  );
}
