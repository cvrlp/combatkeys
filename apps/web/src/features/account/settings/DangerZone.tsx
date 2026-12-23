"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { DANGER, FAILURE, SECONDARY } from "@/features/account/form";
import { deleteAccount, signOutEverywhere, type Ask } from "@/features/account/manage";
import { SETTINGS } from "@/features/account/wording";
import { SettingsSection } from "./SettingsSection";

type Ending = "everywhere" | "delete";

export function DangerZone({ ask }: { ask: Ask }) {
  const router = useRouter();
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState<Ending | null>(null);
  const [failure, setFailure] = useState<{ where: Ending; message: string } | null>(null);

  async function end(where: Ending, action: () => Promise<string | null>) {
    if (busy) return;
    setBusy(where);
    setFailure(null);
    try {
      if (!(await ask())) {
        setBusy(null);
        return;
      }
      const problem = await action();
      if (problem === null) {
        router.replace("/");
        return;
      }
      setFailure({ where, message: problem });
    } catch {
      setFailure({ where, message: SETTINGS.saveFailed });
    }
    setBusy(null);
  }

  function failureIn(where: Ending) {
    return (
      failure?.where === where && (
        <p role="alert" className={FAILURE}>
          {failure.message}
        </p>
      )
    );
  }

  return (
    <>
      <SettingsSection
        title="sign out everywhere"
        description="Ends every session of this account, on every device, this one included."
      >
        <button
          type="button"
          disabled={busy !== null}
          onClick={() => void end("everywhere", signOutEverywhere)}
          className={`${SECONDARY} self-start px-5`}
        >
          Sign out everywhere
        </button>
        {failureIn("everywhere")}
      </SettingsSection>
      <SettingsSection
        title="delete account"
        description="Removes your account, your results and your ghost runs."
      >
        {confirming ? (
          <>
            <p role="alert" className="text-sm leading-normal">
              {SETTINGS.confirmDelete}
            </p>
            <div className="flex gap-2">
              <button
                type="button"
                disabled={busy !== null}
                onClick={() => setConfirming(false)}
                className={`${SECONDARY} px-5`}
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={busy !== null}
                onClick={() => void end("delete", deleteAccount)}
                className={DANGER}
              >
                Delete
              </button>
            </div>
          </>
        ) : (
          <button
            type="button"
            disabled={busy !== null}
            onClick={() => setConfirming(true)}
            className={`${SECONDARY} self-start px-5`}
          >
            Delete account
          </button>
        )}
        {failureIn("delete")}
      </SettingsSection>
    </>
  );
}
