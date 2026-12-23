"use client";

import { useState } from "react";
import { FAILURE, PRIMARY } from "@/features/account/form";
import { useUsernameProblem, UsernameField } from "@/features/account/UsernameField";
import { MESSAGES, nameChangeDate, SETTINGS, USERNAME_RULE } from "@/features/account/wording";
import { api, type Player } from "@/shared/api/client";
import { longDate } from "@/shared/lib/format";
import { setNickname, setPlayer, type NicknameOutcome } from "@/shared/player/session";
import { nextNameChange } from "./nameChange";
import { SettingsSection } from "./SettingsSection";

const REFUSALS: Partial<Record<NicknameOutcome, string>> = {
  "not-allowed": USERNAME_RULE,
  blocked: MESSAGES.nameBlocked,
  taken: MESSAGES.nameTaken,
  failed: SETTINGS.saveFailed,
};

export function NameSetting({ player }: { player: Player }) {
  const [name, setName] = useState(player.nickname);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const [now] = useState(Date.now);
  const next = nextNameChange(player.nameChangedAt);
  const waiting = next !== null && next.getTime() > now;
  const trimmed = name.trim();
  const own = trimmed.toLowerCase() === player.nickname.toLowerCase();
  const problem = useUsernameProblem(own ? "" : trimmed);

  async function save() {
    if (busy || trimmed === player.nickname) return;
    setBusy(true);
    setFailure(null);
    const outcome = await setNickname(trimmed);
    if (outcome !== "saved") setFailure(REFUSALS[outcome] ?? SETTINGS.saveFailed);
    if (outcome === "failed") {
      const { data } = await api.GET("/v1/me").catch(() => ({ data: undefined }));
      if (data) setPlayer(data);
    }
    setBusy(false);
  }

  return (
    <SettingsSection
      title="name"
      description="Shown on races, results and your profile. The first change is free; after that, one every 30 days."
    >
      <form
        className="flex items-start gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          void save();
        }}
      >
        <div className="min-w-0 flex-1">
          <UsernameField
            value={name}
            problem={problem}
            disabled={waiting}
            onChange={(value) => {
              setName(value);
              setFailure(null);
            }}
          />
        </div>
        <button
          type="submit"
          disabled={busy || problem !== null || trimmed === player.nickname}
          className={`${PRIMARY} mt-5.5 px-5`}
        >
          Save
        </button>
      </form>
      {waiting && <p className="text-sm text-muted">{nameChangeDate(longDate(next))}</p>}
      {failure && (
        <p role="alert" className={FAILURE}>
          {failure}
        </p>
      )}
    </SettingsSection>
  );
}
