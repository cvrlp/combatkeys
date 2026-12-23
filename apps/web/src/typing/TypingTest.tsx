"use client";

import { consistency } from "@combatkeys/engine";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { consistencyText } from "@/account/format";
import { CountUp } from "@/components/CountUp";
import { Icon } from "@/components/Icon";
import { Readout } from "@/components/Readout";
import { api } from "@/api/client";
import { getPlayer } from "@/player/session";
import { fetchTest, type Test } from "./fetchTest";
import { isTextEntry, toEngineKey } from "./keyboard";
import { rememberMode, type Mode } from "./mode";
import { ModePicker } from "./ModePicker";
import { PassageView } from "./PassageView";
import { onRestartRequest } from "./restartRequest";
import type { TestRun } from "./run";
import { SaveStatus } from "./SaveStatus";
import { SpeedLine } from "./SpeedLine";
import { speedOverTime } from "./speedOverTime";
import { useFocusMode } from "./useFocusMode";
import { useHydrated } from "./useHydrated";
import { useSaveResult } from "./useSaveResult";
import { useTypingTest } from "./useTypingTest";
import { WordsView } from "./WordsView";

const FADE = "transition-[opacity,visibility] duration-200";
const SWAP_MS = 150;

function fetchAnotherTest(mode: Mode, { kind, test }: TestRun): Promise<Test | null> {
  const textId = kind === "passage" ? test.text.id : undefined;
  return fetchTest(api, mode, textId).catch(() => null);
}

function pause(ms: number) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

export function TypingTest({ initialTest }: { initialTest: Test }) {
  const [loading, setLoading] = useState<Mode | null>(null);
  const [failed, setFailed] = useState<Mode | null>(null);
  const changes = useRef(0);
  const changing = loading !== null;
  const { run, stats, seconds, onKey, reset } = useTypingTest(initialTest, changing);
  const { settled, previousBest, ...save } = useSaveResult(run);
  const hydrated = useHydrated();
  const started = run.startedAt !== null;
  const { finished } = run.state;
  const hidePage = useFocusMode(started && !finished);
  const accuracy = Math.floor(stats.accuracy * 100);
  const lineShown = finished && settled;
  const gained = previousBest === null ? 0 : Math.round(stats.wpm) - Math.round(previousBest);
  const newBest = finished && gained > 0;

  async function changeTo(mode: Mode) {
    changes.current += 1;
    const change = changes.current;
    setLoading(mode);
    setFailed(null);
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const [next] = await Promise.all([
      fetchAnotherTest(mode, run),
      pause(reduceMotion ? 0 : SWAP_MS),
    ]);
    if (change !== changes.current) return;
    if (next) rememberMode(mode);
    else setFailed(mode);
    reset(next ?? run.test);
    setLoading(null);
  }

  function restart() {
    if (!changing) changeTo(run.test.mode);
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
    onKey(key, e.timeStamp);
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
    <section className="flex w-full flex-1 flex-col gap-6">
      <div className="flex flex-[4_0_0px] flex-col justify-between gap-4">
        <div className={`${FADE} self-center pt-2 typing:invisible typing:opacity-0`}>
          <ModePicker selected={loading ?? run.test.mode} onPick={changeTo} />
        </div>
        <dl
          data-testid="instruments"
          data-finished={finished}
          className={`${FADE} flex flex-wrap gap-x-4 gap-y-3 sm:gap-x-16 ${started ? "" : "invisible opacity-0"}`}
        >
          <Readout label="time" value={shownSeconds(run, seconds)} testId="result-time" />
          <Readout
            label={newBest ? <NewBest /> : "wpm"}
            value={
              finished ? (
                <span className={newBest ? "inline-block motion-safe:animate-pop" : undefined}>
                  <CountUp to={stats.wpm} />
                </span>
              ) : (
                Math.round(stats.wpm)
              )
            }
            after={newBest && <Gained wpm={gained} />}
            testId="result-wpm"
          />
          <Readout
            label="accuracy"
            value={finished ? <CountUp to={accuracy} suffix="%" /> : `${accuracy}%`}
            testId="result-accuracy"
          />
          {finished ? (
            <>
              <Readout label="raw" value={Math.round(stats.rawWpm)} />
              <Readout
                label="consistency"
                value={consistencyText(consistency(run.events, stats.durationMs))}
                testId="result-consistency"
              />
            </>
          ) : (
            <ProgressReadout run={run} progress={stats.progress} />
          )}
        </dl>
      </div>

      <div className="relative">
        {run.kind === "passage" ? (
          <PassageView
            state={run.state}
            textId={run.test.text.id}
            ready={hydrated}
            hidden={changing || lineShown}
          />
        ) : (
          <WordsView state={run.state} ready={hydrated} hidden={changing || lineShown} />
        )}
        {lineShown && (
          <div
            className={`absolute inset-0 max-h-48 transition-opacity duration-150 motion-reduce:transition-none ${changing ? "opacity-0" : ""}`}
          >
            <SpeedLine
              points={speedOverTime(run)}
              mark={
                previousBest === null
                  ? { label: "average", wpm: stats.wpm }
                  : { label: "best", wpm: previousBest }
              }
            />
          </div>
        )}
      </div>

      <div className="flex flex-[5_0_0px] flex-col gap-6">
        <div
          className={`${FADE} flex items-center justify-between gap-4 typing:invisible typing:opacity-0 ${changing ? "opacity-0" : ""}`}
        >
          <p className="min-w-0 text-sm wrap-break-word text-muted">
            {run.kind === "passage" && run.test.text.source}
          </p>
          {failed && (
            <p role="alert" className="ml-auto shrink-0 text-sm text-error">
              {failed.kind === "passage"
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

function NewBest() {
  return (
    <span data-testid="new-best" className="flex items-center gap-1 whitespace-nowrap text-accent-bright sm:absolute">
      <Icon name="crown" className="size-3.5 motion-safe:animate-drop" />
      new best
    </span>
  );
}

function Gained({ wpm }: { wpm: number }) {
  return (
    <span className="ml-2 inline-block text-base text-accent-bright motion-safe:animate-rise sm:absolute sm:bottom-0.5">
      +{wpm}
    </span>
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
