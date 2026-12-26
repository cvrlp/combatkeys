import Link from "next/link";
import type { ReactNode } from "react";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";
import { useProfile } from "@/shared/player/useProfile";
import { RacePanel } from "@/shared/ranks/RacePanel";
import { RankInfo } from "@/shared/ranks/RankInfo";
import { RankKey } from "@/shared/ranks/RankKey";

const NOTE = "text-sm text-muted";

export function MyRank() {
  const player = useKnownPlayer();
  if (player === undefined) return <Panel />;
  if (player?.kind !== "user") return <GuestRank />;
  return <AccountRank key={player.nickname} name={player.nickname} />;
}

function Panel({ children }: { children?: ReactNode }) {
  return (
    <section
      aria-label="races"
      className="relative flex min-h-36 items-center gap-3 rounded-xl bg-stripe p-5 sm:gap-5"
    >
      {children}
    </section>
  );
}

function GuestRank() {
  return (
    <Panel>
      <RankKey title={null} className="-ml-2 size-20 sm:ml-0 sm:size-26" />
      <div className="space-y-1">
        <div className="flex flex-wrap items-baseline gap-x-4 sm:relative">
          <p className="text-2xl">no rank yet</p>
          <RankInfo />
        </div>
        <p className={NOTE}>
          <Link href="/sign-in?next=/race" className="text-accent transition-colors hover:text-fg">
            Create an account
          </Link>{" "}
          to earn a rank in quick races.
        </p>
      </div>
    </Panel>
  );
}

function AccountRank({ name }: { name: string }) {
  const { profile, failed } = useProfile(name);
  if (failed) {
    return (
      <Panel>
        <p className={NOTE}>Couldn&apos;t load your rank.</p>
      </Panel>
    );
  }
  return profile ? <RacePanel race={profile.race} mine /> : <Panel />;
}
