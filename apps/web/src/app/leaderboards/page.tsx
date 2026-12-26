import type { Metadata } from "next";
import { Suspense } from "react";
import { Leaderboards } from "@/features/leaderboards/Leaderboards";
import { ListHeader } from "@/features/leaderboards/ListHeader";
import { parseQuery } from "@/features/leaderboards/query";
import { Page } from "@/shared/components/Page";

export const metadata: Metadata = {
  title: "Leaderboards · CombatKeys",
};

export default function LeaderboardsPage() {
  return (
    <Page>
      <div className="flex w-full flex-1 flex-col gap-6 py-10">
        <Suspense fallback={<ListHeader query={parseQuery({})} />}>
          <Leaderboards />
        </Suspense>
      </div>
    </Page>
  );
}
