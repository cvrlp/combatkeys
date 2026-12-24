"use client";

import { useEffect, useId, useRef, useState } from "react";
import { FAILURE, SECONDARY } from "@/features/account/form";
import { testName } from "@/features/account/offer";
import { SETTINGS } from "@/features/account/wording";
import { api, type Result } from "@/shared/api/client";
import type { components } from "@/shared/api/schema";
import { HEAD_ROW, ROW, TABLE } from "@/shared/components/table";
import { consistencyText, dateAndTime, percent } from "@/shared/lib/format";

const PAGE_SIZE = 20;

interface Filter {
  shown: string;
  name: string;
  mode?: components["schemas"]["ResultMode"];
  length?: number;
}

const GROUPS: readonly { label: string; filters: readonly Filter[] }[] = [
  { label: "", filters: [{ shown: "all", name: "all tests" }] },
  {
    label: "time",
    filters: [15, 30, 60].map((length) => ({
      shown: String(length),
      name: `${length} seconds`,
      mode: "time",
      length,
    })),
  },
  {
    label: "words",
    filters: [10, 25, 50].map((length) => ({
      shown: String(length),
      name: `${length} words`,
      mode: "words",
      length,
    })),
  },
  { label: "text", filters: [{ shown: "passage", name: "passages", mode: "solo" }] },
  { label: "", filters: [{ shown: "races", name: "races", mode: "race" }] },
];

const FILTERS = GROUPS.flatMap((group) => group.filters);

const CHOSEN =
  "text-accent [anchor-name:--chosen-filter] not-supports-[anchor-name:--chosen-filter]:border-accent";

interface Shown {
  filter: number;
  results: Result[];
  next: string | null;
}

async function fetchPage(index: number, before?: string) {
  const { mode, length } = FILTERS[index];
  const { data } = await api.GET("/v1/me/results", {
    params: { query: { limit: PAGE_SIZE, mode, length, before } },
  });
  if (!data) throw new Error("GET /v1/me/results failed");
  return data;
}

export function History() {
  const id = useId();
  const [filter, setFilter] = useState(0);
  const [shown, setShown] = useState<Shown | null>(null);
  const [failedFor, setFailedFor] = useState<number | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const latest = useRef(0);

  useEffect(() => {
    const ticket = ++latest.current;
    fetchPage(filter).then(
      (page) => {
        if (ticket !== latest.current) return;
        setShown({ filter, results: page.results, next: page.next });
        setFailedFor(null);
      },
      () => {
        if (ticket === latest.current) setFailedFor(filter);
      },
    );
  }, [filter]);

  async function loadMore(from: Shown) {
    if (!from.next) return;
    const ticket = ++latest.current;
    setLoadingMore(true);
    try {
      const page = await fetchPage(from.filter, from.next);
      if (ticket !== latest.current) return;
      setShown({ filter: from.filter, results: [...from.results, ...page.results], next: page.next });
      setFailedFor(null);
    } catch {
      if (ticket === latest.current) setFailedFor(from.filter);
    } finally {
      setLoadingMore(false);
    }
  }

  const current = shown?.filter === filter ? shown : null;

  return (
    <section aria-labelledby={`${id}-heading`} className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-4">
        <h2 id={`${id}-heading`} className="pb-6 text-sm text-muted">
          history
        </h2>
        <div
          role="group"
          aria-label="Show"
          className="relative flex flex-wrap gap-x-6 gap-y-3 text-center text-sm"
        >
          {GROUPS.map((group) => (
            <div key={group.filters[0].name}>
              <div className="flex border-b-2 border-line">
                {group.filters.map((option) => {
                  const index = FILTERS.indexOf(option);
                  const chosen = index === filter;
                  return (
                    <button
                      key={option.name}
                      type="button"
                      aria-label={option.shown === option.name ? undefined : option.name}
                      aria-pressed={chosen}
                      onClick={() => setFilter(index)}
                      className={`-mb-0.5 flex-1 cursor-pointer border-b-2 border-transparent px-2 pb-1.5 transition-colors duration-200 sm:px-3 ${chosen ? CHOSEN : "text-muted hover:text-fg"}`}
                    >
                      {option.shown}
                    </button>
                  );
                })}
              </div>
              <div className="pt-1 text-xs text-untyped">{group.label || "\u00a0"}</div>
            </div>
          ))}
          <span
            aria-hidden="true"
            className="pointer-events-none absolute right-[anchor(right)] bottom-[anchor(bottom)] left-[anchor(left)] h-0.5 bg-accent transition-[left,right] duration-250 ease-out [position-anchor:--chosen-filter] motion-reduce:transition-none"
          />
        </div>
      </div>
      {current && current.results.length === 0 && (
        <p className="py-6 text-center text-sm text-muted">{SETTINGS.noResults}</p>
      )}
      {current && current.results.length > 0 && (
        <div className="overflow-x-auto">
          <table className={TABLE}>
            <thead>
              <tr className={HEAD_ROW}>
                <th scope="col">wpm</th>
                <th scope="col">raw</th>
                <th scope="col">accuracy</th>
                <th scope="col">consistency</th>
                <th scope="col">test</th>
                <th scope="col">time</th>
                <th scope="col">date</th>
              </tr>
            </thead>
            <tbody>
              {current.results.map((result) => (
                <tr key={result.id} className={ROW}>
                  <td className="text-accent">{Math.round(result.wpm)}</td>
                  <td>{Math.round(result.rawWpm)}</td>
                  <td>{percent(result.accuracy)}</td>
                  <td>{consistencyText(result.consistency)}</td>
                  <td>{testName(result)}</td>
                  <td>{Math.round(result.durationMs / 1000)} s</td>
                  <td className="text-muted">{dateAndTime(result.createdAt)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {failedFor === filter && (
        <p role="alert" className={FAILURE}>
          {SETTINGS.loadFailed}
        </p>
      )}
      {current?.next && (
        <button
          type="button"
          disabled={loadingMore}
          onClick={() => void loadMore(current)}
          className={`${SECONDARY} self-center px-6`}
        >
          Load more
        </button>
      )}
    </section>
  );
}
