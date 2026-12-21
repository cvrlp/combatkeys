import Link from "next/link";
import { Icon } from "@/components/Icon";
import { useKnownPlayer } from "@/player/useKnownPlayer";

const CROWNS = ["text-accent", "text-silver", "text-bronze"];

export function useMyUsername(): string | null {
  const player = useKnownPlayer();
  return player?.kind === "user" ? player.nickname : null;
}

export function PlaceCell({ rank }: { rank: number }) {
  const metal = CROWNS[rank - 1];
  return (
    <td className="text-center">
      {metal && <Icon name="crown" className={`-my-0.5 inline size-5 ${metal}`} />}
      <span className={metal ? "sr-only" : undefined}>{rank}</span>
    </td>
  );
}

export function AccountLink({ name, mine }: { name: string; mine: boolean }) {
  return (
    <>
      <Link href={`/u/${encodeURIComponent(name)}`} className="underline-offset-4 hover:underline">
        {name}
      </Link>
      {mine && <span className="text-muted"> (you)</span>}
    </>
  );
}
