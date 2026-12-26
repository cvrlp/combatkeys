"use client";

import { useSearchParams } from "next/navigation";
import { Button } from "@/shared/components/Button";
import { Alert, Connecting } from "@/shared/components/Notice";
import type { List } from "./fetchLeaderboard";
import { LeaderboardTable } from "./LeaderboardTable";
import { ListHeader } from "./ListHeader";
import { ListLink } from "./ListLink";
import { nextPage, parseQuery, previousPage, type LeaderboardQuery } from "./query";
import { RaceTable } from "./RaceTable";
import { useList } from "./useList";

const PAGE_LINK =
  "inline-flex h-10 min-w-32 items-center justify-center rounded-lg bg-raised px-6 text-sm text-accent transition-colors hover:bg-accent hover:text-surface";

export function Leaderboards() {
  const query = parseQuery(Object.fromEntries(useSearchParams()));
  return (
    <>
      <ListHeader query={query} />
      <AskedList query={query} />
    </>
  );
}

function AskedList({ query }: { query: LeaderboardQuery }) {
  const { answer, loading, tryAgain } = useList(query);
  if (!answer) {
    return (
      <div className="py-10 text-center">
        <Connecting />
      </div>
    );
  }
  if (!answer.list) {
    return (
      <div className="flex flex-col items-center gap-4 py-10">
        <Alert>Couldn&apos;t load this list.</Alert>
        <Button look="primary" icon="refresh" onClick={tryAgain}>
          Try again
        </Button>
      </div>
    );
  }
  return (
    <div
      aria-busy={loading}
      className={`flex flex-col gap-6 transition-opacity ${loading ? "opacity-50 delay-200" : ""}`}
    >
      <Entries list={answer.list} />
      <PageLinks query={answer.query} hasMore={answer.list.hasMore} />
    </div>
  );
}

function Entries({ list }: { list: List }) {
  if (list.entries.length === 0) {
    return <p className="py-10 text-center text-sm text-muted">Nobody is on this list yet.</p>;
  }
  return list.kind === "races" ? (
    <RaceTable entries={list.entries} />
  ) : (
    <LeaderboardTable entries={list.entries} />
  );
}

function PageLinks({ query, hasMore }: { query: LeaderboardQuery; hasMore: boolean }) {
  const previous = previousPage(query);
  const next = nextPage(query, hasMore);
  if (!previous && !next) return null;
  return (
    <nav aria-label="Pages" className="flex justify-center gap-2">
      {previous && (
        <ListLink query={previous} fromTop className={PAGE_LINK}>
          Previous
        </ListLink>
      )}
      {next && (
        <ListLink query={next} fromTop className={PAGE_LINK}>
          Next
        </ListLink>
      )}
    </nav>
  );
}
