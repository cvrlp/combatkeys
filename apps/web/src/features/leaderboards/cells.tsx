import Link from "next/link";
import { Crown, CROWN_COLORS } from "@/shared/components/Crown";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";

export function useMyUsername(): string | null {
  const player = useKnownPlayer();
  return player?.kind === "user" ? player.nickname : null;
}

export function PlaceCell({ rank }: { rank: number }) {
  const crowned = rank <= CROWN_COLORS.length;
  return (
    <td className="text-center">
      <Crown position={rank} className="-my-0.5 inline size-5" />
      <span className={crowned ? "sr-only" : undefined}>{rank}</span>
    </td>
  );
}

export function AccountLink({ name, mine }: { name: string; mine: boolean }) {
  return (
    <>
      <Link href={`/user/${encodeURIComponent(name)}`} className="underline-offset-4 hover:underline">
        {name}
      </Link>
      {mine && <span className="text-muted"> (you)</span>}
    </>
  );
}
