"use client";

import { useEffect, useEffectEvent, useState } from "react";
import { Readout } from "@/components/Readout";
import { api } from "@/api/client";
import { getPlayer } from "@/player/session";
import { fetchTest, type Test } from "./fetchTest";
import { isTextEntry, toEngineKey } from "./keyboard";
import { PassageView } from "./PassageView";
import { onRestartRequest } from "./restartRequest";
import type { TestRun } from "./run";
import { SaveStatus } from "./SaveStatus";
import { useFocusMode } from "./useFocusMode";
import { useHydrated } from "./useHydrated";
import { useSaveResult } from "./useSaveResult";
import { useTypingTest } from "./useTypingTest";
import { WordsView } from "./WordsView";

const FADE = "transition-[opacity,visibility] duration-200";
const SWAP_MS = 150;

function fetchAnotherTest({ kind, test }: TestRun): Promise<Test | null> {
  const textId = kind === "passage" ? test.text.id : undefined;
  return fetchTest(api, test.mode, textId).catch(() => null);
}

function pause(ms: number) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

export function TypingTest({ initialTest }: { initialTest: Test }) {
  const [changing, setChanging] = useState(false);
  const [loadFailed, setLoadFailed] = useState(false);
  const { run, stats, seconds, onKey, reset } = useTypingTest(initialTest, changing);
  const save = useSaveResult(run);
  const hydrated = useHydrated();
  const started = run.startedAt !== null;
  const { finished } = run.state;
  const hidePage = useFocusMode(started && !finished);

  async function restart() {
    if (changing) return;
    setChanging(true);
    setLoadFailed(false);
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const [next] = await Promise.all([
      fetchAnotherTest(run),
      pause(reduceMotion ? 0 : SWAP_MS),
    ]);
    if (!next) setLoadFailed(true);
    reset(next ?? run.test);
    setChanging(false);
  }

  const onWindowKeyDown = useEffectEvent((e: KeyboardEvent) => {
    if (isTextEntry(e.target)) return;
    if (e.key === "Escape") {
      e.preventDefault();
      restart();
      return;
    }
    const key = toEngineKey(e);
    if (key === null) return;
    e.preventDefault();
    if (changing) return;
    onKey(key);
    hidePage();
  });

  const onRestartRequested = useEffectEvent(() => restart());

  useEffect(() => {
    getPlayer().catch(() => {});
  }, []);

  useEffect(() => onRestartRequest(() => onRestartRequested()), []);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => onWindowKeyDown(e);
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  return (
    <section className="grid w-full flex-1 grid-cols-1 grid-rows-[4fr_auto_5fr] gap-6">
      <dl
        data-testid="instruments"
        data-finished={finished}
        className={`${FADE} flex gap-4 self-end sm:gap-16 ${started ? "" : "invisible opacity-0"}`}
      >
        <Readout label="time" value={shownSeconds(run, seconds)} testId="result-time" />
        <Readout label="wpm" value={Math.round(stats.wpm)} testId="result-wpm" />
        <Readout
          label="accuracy"
          value={`${Math.floor(stats.accuracy * 100)}%`}
          testId="result-accuracy"
        />
        {finished ? (
          <Readout label="raw" value={Math.round(stats.rawWpm)} />
        ) : (
          <ProgressReadout run={run} progress={stats.progress} />
        )}
      </dl>

      {run.kind === "passage" ? (
        <PassageView
          state={run.state}
          textId={run.test.text.id}
          ready={hydrated}
          hidden={changing}
        />
      ) : (
        <WordsView state={run.state} ready={hydrated} hidden={changing} />
      )}

      <div className="flex flex-col gap-6 self-start">
        <div
          className={`${FADE} flex items-center justify-between gap-4 typing:invisible typing:opacity-0 ${changing ? "opacity-0" : ""}`}
        >
          <p className="min-w-0 text-sm wrap-break-word text-muted">
            {run.kind === "passage" && run.test.text.source}
          </p>
          {loadFailed && (
            <p role="alert" className="ml-auto shrink-0 text-sm text-error">
              {run.kind === "passage"
                ? "Couldn't load a new passage."
                : "Couldn't load new words."}
            </p>
          )}
          <button
            type="button"
            data-testid="restart"
            onClick={(e) => {
              e.currentTarget.blur();
              restart();
            }}
            className="shrink-0 rounded-md border border-panel bg-panel px-4 py-2 text-sm text-fg hover:border-accent/50 hover:text-accent"
          >
            Restart
          </button>
        </div>
        <SaveStatus {...save} />
      </div>
    </section>
  );
}

function ProgressReadout({ run, progress }: { run: TestRun; progress: number }) {
  if (run.kind === "passage") {
    return <Readout label="progress" value={`${Math.floor(progress * 100)}%`} />;
  }
  if (run.test.mode.kind === "time") return null;
  const { typed, words } = run.state;
  return <Readout label="words" value={`${typed.length - 1} / ${words.length}`} />;
}

function shownSeconds(run: TestRun, seconds: number): number {
  const { mode } = run.test;
  if (mode.kind !== "time" || run.state.finished) return seconds;
  return Math.max(0, mode.length - seconds);
}
