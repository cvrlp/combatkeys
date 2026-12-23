"use client";

import { useId, useState } from "react";
import { FAILURE, HINT } from "@/features/account/form";
import { SETTINGS } from "@/features/account/wording";
import { api, type Player } from "@/shared/api/client";
import { SwitchTrack } from "@/shared/components/SwitchTrack";
import { setPlayer } from "@/shared/player/session";
import { SettingsSection } from "./SettingsSection";

export function LeaderboardSetting({ player }: { player: Player }) {
  const id = useId();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const hidden = player.hiddenFromLeaderboards;

  async function toggle() {
    if (busy) return;
    setBusy(true);
    setFailed(false);
    try {
      const { data } = await api.PATCH("/v1/me", { body: { hiddenFromLeaderboards: !hidden } });
      if (data) setPlayer(data);
      else setFailed(true);
    } catch {
      setFailed(true);
    }
    setBusy(false);
  }

  return (
    <SettingsSection title="leaderboards" description={SETTINGS.leaderboardRule}>
      <div>
        <button
          type="button"
          role="switch"
          aria-checked={hidden}
          aria-describedby={`${id}-hint`}
          onClick={() => void toggle()}
          className="group flex min-h-12 w-full cursor-pointer items-center justify-between gap-4 rounded-lg bg-raised px-4 text-left ring-1 ring-transparent outline-none transition-shadow focus-visible:ring-muted"
        >
          Hide me from leaderboards
          <SwitchTrack />
        </button>
        <p id={`${id}-hint`} className={`${HINT} text-muted`}>
          {SETTINGS.hiddenHint}
        </p>
        {failed && (
          <p role="alert" className={FAILURE}>
            {SETTINGS.saveFailed}
          </p>
        )}
      </div>
    </SettingsSection>
  );
}
