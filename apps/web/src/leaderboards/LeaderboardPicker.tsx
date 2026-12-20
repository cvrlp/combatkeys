import Link from "next/link";
import type { ReactNode } from "react";
import { Picker, PickerGroup, pickerOption } from "@/components/Picker";
import { WORD_MODES, fullName } from "@/typing/mode";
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
      href={leaderboardHref({ ...query, page: 1 })}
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
  return (
    <div className="flex flex-wrap gap-x-6 gap-y-3">
      <Picker label="Which test" className="flex gap-6">
        {(["time", "words"] as const).map((kind) => (
          <PickerGroup key={kind} label={kind}>
            {WORD_MODES.filter((mode) => mode.kind === kind).map((mode) => (
              <Option
                key={mode.length}
                query={{ ...query, mode: kind, length: mode.length }}
                chosen={query.mode === kind && query.length === mode.length}
                label={fullName(mode)}
              >
                {mode.length}
              </Option>
            ))}
          </PickerGroup>
        ))}
      </Picker>
      <Picker label="Which period" className="flex">
        <PickerGroup label="period">
          {PERIODS.map(({ period, label }) => (
            <Option key={period} query={{ ...query, period }} chosen={query.period === period}>
              {label}
            </Option>
          ))}
        </PickerGroup>
      </Picker>
    </div>
  );
}
