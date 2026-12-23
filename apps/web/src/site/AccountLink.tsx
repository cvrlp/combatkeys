"use client";

import Link from "next/link";
import { useEffect } from "react";
import { Icon } from "@/shared/components/Icon";
import { checkPlayer } from "@/shared/player/session";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";

const LINK =
  "ml-auto flex items-center gap-2 rounded-md p-2 text-sm text-muted transition hover:text-fg";

export function AccountLink() {
  const player = useKnownPlayer();

  useEffect(() => {
    void checkPlayer().catch(() => {});
  }, []);

  if (player?.kind === "user") {
    return (
      <Link href="/account" title={player.nickname} className={`${LINK} min-w-0`}>
        <Icon name="person" className="size-5 shrink-0" />
        <span className="truncate max-sm:sr-only">{player.nickname}</span>
      </Link>
    );
  }
  return (
    <Link href="/sign-in" aria-label="Sign in" title="Sign in" className={`${LINK} shrink-0`}>
      <Icon name="person" className="size-5" />
    </Link>
  );
}
