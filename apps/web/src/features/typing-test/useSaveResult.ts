import { useEffect, useEffectEvent, useRef, useState } from "react";
import { api, type NewResult } from "@/shared/api/client";
import { getPlayer, setGhostConsent } from "@/shared/player/session";
import type { TestRun } from "./run";

export type SaveStatus = "idle" | "asking-consent" | "saving" | "saved" | "abandoned" | "error";

export interface SaveResult {
  status: SaveStatus;
  settled: boolean;
  previousBest: number | null;
  answerConsent: (yes: boolean) => void;
  retry: () => void;
}

interface Attempt {
  run: TestRun;
  key: string;
}

interface Shown {
  attempt: Attempt;
  status: SaveStatus;
  settled: boolean;
  previousBest: number | null;
}

export function useSaveResult(run: TestRun): SaveResult {
  const [shown, setShown] = useState<Shown | null>(null);
  const latest = useRef<Attempt | null>(null);

  function show(attempt: Attempt, status: SaveStatus, previousBest: number | null = null) {
    if (latest.current !== attempt) return;
    setShown((before) => ({
      attempt,
      status,
      settled: status !== "saving" || (before?.attempt === attempt && before.settled),
      previousBest,
    }));
  }

  async function submit(attempt: Attempt) {
    show(attempt, "saving");
    try {
      const { data } = await api.POST("/v1/results", {
        params: { header: { "Idempotency-Key": attempt.key } },
        body: newResult(attempt.run),
      });
      if (data) show(attempt, "saved", data.previousBest);
      else show(attempt, "error");
    } catch {
      show(attempt, "error");
    }
  }

  async function save(attempt: Attempt) {
    try {
      const player = await getPlayer();
      const asks = attempt.run.kind === "passage" && player.ghostConsent === null;
      if (asks) show(attempt, "asking-consent");
      else await submit(attempt);
    } catch {
      show(attempt, "error");
    }
  }

  const onFinish = useEffectEvent((attempt: Attempt) => {
    if (latest.current?.run === attempt.run) return;
    latest.current = attempt;
    save(attempt);
  });

  useEffect(() => {
    if (run.state.finished && !isAbandoned(run)) onFinish({ run, key: crypto.randomUUID() });
  }, [run]);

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

  const current = shown?.attempt.run === run ? shown : null;
  const abandoned = isAbandoned(run);
  return {
    status: abandoned ? "abandoned" : (current?.status ?? "idle"),
    settled: abandoned || (current?.settled ?? false),
    previousBest: current?.previousBest ?? null,
    answerConsent,
    retry,
  };
}

function isAbandoned(run: TestRun): boolean {
  return run.kind === "words" && run.state.abandoned;
}

function newResult(run: TestRun): NewResult {
  const events = [...run.events];
  if (run.kind === "passage") return { textId: run.test.text.id, events };
  const { mode, seed } = run.test;
  return { wordTest: { mode: mode.kind, length: mode.length, seed }, events };
}
