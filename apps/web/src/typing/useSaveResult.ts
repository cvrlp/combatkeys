import type { KeystrokeEvent } from "@combatkeys/engine";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { api } from "@/api/client";
import { getPlayer, setGhostConsent } from "@/player/session";

export type SaveStatus = "idle" | "asking-consent" | "saving" | "saved" | "error";

export interface SaveResult {
  status: SaveStatus;
  answerConsent: (yes: boolean) => void;
  retry: () => void;
}

interface Attempt {
  textId: string;
  events: readonly KeystrokeEvent[];
  key: string;
}

export function useSaveResult(run: {
  textId: string;
  events: readonly KeystrokeEvent[];
  finished: boolean;
}): SaveResult {
  const [shown, setShown] = useState<{ attempt: Attempt; status: SaveStatus } | null>(null);
  const latest = useRef<Attempt | null>(null);

  function show(attempt: Attempt, status: SaveStatus) {
    if (latest.current === attempt) setShown({ attempt, status });
  }

  async function submit(attempt: Attempt) {
    show(attempt, "saving");
    try {
      const { data } = await api.POST("/v1/results", {
        params: { header: { "Idempotency-Key": attempt.key } },
        body: { textId: attempt.textId, events: [...attempt.events] },
      });
      show(attempt, data ? "saved" : "error");
    } catch {
      show(attempt, "error");
    }
  }

  async function save(attempt: Attempt) {
    try {
      const player = await getPlayer();
      if (player.ghostConsent === null) show(attempt, "asking-consent");
      else await submit(attempt);
    } catch {
      show(attempt, "error");
    }
  }

  const onFinish = useEffectEvent((attempt: Attempt) => {
    if (latest.current?.events === attempt.events) return;
    latest.current = attempt;
    save(attempt);
  });

  useEffect(() => {
    if (!run.finished) return;
    onFinish({ textId: run.textId, events: run.events, key: crypto.randomUUID() });
  }, [run.finished, run.textId, run.events]);

  async function answerConsent(yes: boolean) {
    if (!shown) return;
    show(shown.attempt, "saving");
    try {
      await setGhostConsent(yes);
    } catch {
      show(shown.attempt, "error");
      return;
    }
    await submit(shown.attempt);
  }

  function retry() {
    if (shown) save(shown.attempt);
  }

  const status = run.finished && shown?.attempt.events === run.events ? shown.status : "idle";
  return { status, answerConsent, retry };
}
