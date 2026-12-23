import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { Suspense } from "react";
import { fetchLeaderboard, fetchRaceLeaderboard } from "@/features/leaderboards/fetchLeaderboard";
import { LeaderboardPicker } from "@/features/leaderboards/LeaderboardPicker";
import { LeaderboardTable } from "@/features/leaderboards/LeaderboardTable";
import {
  leaderboardHref,
  nextPage,
  parseQuery,
  previousPage,
  type LeaderboardQuery,
} from "@/features/leaderboards/query";
import { RaceTable } from "@/features/leaderboards/RaceTable";
import type { Api } from "@/shared/api/client";
import { serverApi } from "@/shared/api/serverApi";
import { Page } from "@/shared/components/Page";

export const metadata: Metadata = {
  title: "Leaderboards · CombatKeys",
};

const WHO_APPEARS = {
  test: "Accounts appear after 30 minutes of typing. Today starts at midnight Philippine time.",
  races: "Accounts appear after 10 rated races. Quick races against other accounts are rated.",
};

async function loadList(api: Api, query: LeaderboardQuery) {
  if (query.list === "races") {
    const { entries, hasMore } = await fetchRaceLeaderboard(api, query.page);
    return { empty: entries.length === 0, hasMore, table: <RaceTable entries={entries} /> };
  }
  const { entries, hasMore } = await fetchLeaderboard(api, query);
  return { empty: entries.length === 0, hasMore, table: <LeaderboardTable entries={entries} /> };
}

function PageLink({ query, children }: { query: LeaderboardQuery; children: string }) {
  return (
    <Link
      href={leaderboardHref(query)}
      className="inline-flex h-10 min-w-32 items-center justify-center rounded-lg bg-raised px-6 text-sm text-accent transition-colors hover:bg-accent hover:text-surface"
    >
      {children}
    </Link>
  );
}

function ListHeader({ query }: { query: LeaderboardQuery }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-16 gap-y-6 border-b border-line/60 pb-6">
      <div className="max-w-110 flex-[1_1_320px]">
        <h1 className="text-4xl text-accent">leaderboards</h1>
        <p className="mt-2 text-sm leading-normal text-muted">{WHO_APPEARS[query.list]}</p>
      </div>
      <LeaderboardPicker query={query} />
    </div>
  );
}

async function AskedHeader({ asked }: { asked: Promise<LeaderboardQuery> }) {
  return <ListHeader query={await asked} />;
}

async function AskedList({ asked }: { asked: Promise<LeaderboardQuery> }) {
  const query = await asked;
  const { empty, hasMore, table } = await loadList(await serverApi(), query);
  if (empty && query.page > 1) redirect(leaderboardHref({ ...query, page: 1 }));
  const previous = previousPage(query);
  const next = nextPage(query, hasMore);
  return (
    <>
      {empty ? (
        <p className="py-10 text-center text-sm text-muted">Nobody is on this list yet.</p>
      ) : (
        table
      )}
      {(previous || next) && (
        <nav aria-label="Pages" className="flex justify-center gap-2">
          {previous && <PageLink query={previous}>Previous</PageLink>}
          {next && <PageLink query={next}>Next</PageLink>}
        </nav>
      )}
    </>
  );
}

export default function LeaderboardsPage({ searchParams }: PageProps<"/leaderboards">) {
  const asked = searchParams.then(parseQuery);
  return (
    <Page>
      <div className="flex w-full flex-1 flex-col gap-6 py-10">
        <Suspense fallback={<ListHeader query={parseQuery({})} />}>
          <AskedHeader asked={asked} />
        </Suspense>
        <Suspense>
          <AskedList asked={asked} />
        </Suspense>
      </div>
    </Page>
  );
}
