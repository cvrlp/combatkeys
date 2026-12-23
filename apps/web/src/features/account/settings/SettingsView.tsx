"use client";

import Link from "next/link";
import { useAccount } from "@/features/account/useAccount";
import { Icon } from "@/shared/components/Icon";
import { DangerZone } from "./DangerZone";
import { DetailsSetting } from "./DetailsSetting";
import { LeaderboardSetting } from "./LeaderboardSetting";
import { NameSetting } from "./NameSetting";
import { useFreshSignIn } from "./Reauthenticate";
import { SignInMethods } from "./SignInMethods";

export function SettingsView() {
  const player = useAccount("/account/settings");
  const fresh = useFreshSignIn(player?.id ?? "");

  if (!player) return null;

  return (
    <div className="flex w-full max-w-240 flex-col gap-10 py-10">
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-line/60 pb-6">
        <dl>
          <dt className="text-xs text-muted">settings for</dt>
          <dd className="text-3xl break-all text-accent">{player.nickname}</dd>
        </dl>
        <Link
          href="/account"
          className="inline-flex items-center gap-2 text-sm text-muted transition-colors hover:text-fg"
        >
          <Icon name="person" className="size-4" />
          Back to account
        </Link>
      </div>
      <NameSetting key={player.nickname} player={player} />
      <DetailsSetting name={player.nickname} />
      <SignInMethods ask={fresh.ask} />
      <LeaderboardSetting player={player} />
      <DangerZone ask={fresh.ask} />
      {fresh.dialog}
    </div>
  );
}
