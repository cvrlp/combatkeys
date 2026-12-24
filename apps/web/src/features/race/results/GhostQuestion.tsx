import { useState } from "react";
import { GhostConsent } from "@/shared/player/GhostConsent";
import { setGhostConsent } from "@/shared/player/session";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";

export function GhostQuestion() {
  const player = useKnownPlayer();
  const [failed, setFailed] = useState(false);
  if (player?.ghostConsent !== null) return null;

  async function answer(yes: boolean) {
    setFailed(false);
    try {
      await setGhostConsent(yes);
    } catch {
      setFailed(true);
    }
  }

  return (
    <div className="space-y-3 pt-3">
      <GhostConsent onAnswer={answer} />
      {failed && (
        <p role="alert" className="text-sm text-error">
          Couldn&apos;t save your answer. Try again.
        </p>
      )}
    </div>
  );
}
