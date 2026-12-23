import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import type { Player } from "@/shared/api/client";
import { checkPlayer } from "@/shared/player/session";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";

export function useAccount(path: string): Player | null {
  const router = useRouter();
  const known = useKnownPlayer();
  const [checked, setChecked] = useState(false);

  useEffect(() => {
    let live = true;
    async function check() {
      const found = await checkPlayer().catch(() => null);
      if (!live) return;
      if (found?.kind === "user") setChecked(true);
      else router.replace(`/sign-in?next=${encodeURIComponent(path)}`);
    }
    void check();
    return () => {
      live = false;
    };
  }, [router, path]);

  return checked && known?.kind === "user" ? known : null;
}
