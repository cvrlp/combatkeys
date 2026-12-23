"use client";

import { useEffect, useState, type ReactNode } from "react";
import { Alert, Connecting } from "@/shared/components/Notice";
import { GhostConsent } from "./GhostConsent";
import { getPlayer, setGhostConsent } from "./session";

type Entry = "checking" | "asking-consent" | "ready" | "failed";

export function PlayerGate({ children }: { children: ReactNode }) {
  const [entry, setEntry] = useState<Entry>("checking");

  useEffect(() => {
    getPlayer().then(
      (player) => setEntry(player.ghostConsent === null ? "asking-consent" : "ready"),
      () => setEntry("failed"),
    );
  }, []);

  async function answerConsent(yes: boolean) {
    setEntry("checking");
    try {
      await setGhostConsent(yes);
      setEntry("ready");
    } catch {
      setEntry("failed");
    }
  }

  switch (entry) {
    case "checking":
      return <Connecting />;
    case "asking-consent":
      return (
        <div className="animate-fade-in">
          <GhostConsent onAnswer={answerConsent} />
        </div>
      );
    case "failed":
      return <Alert>Couldn&apos;t connect. Reload the page to try again.</Alert>;
    case "ready":
      return children;
  }
}
