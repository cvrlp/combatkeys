"use client";

import { charStatuses, type CharStatus } from "@combatkeys/engine";
import { useEffect, useEffectEvent, useState } from "react";
import { Readout } from "@/components/Readout";
import { api, type Text } from "@/api/client";
import { getPlayer } from "@/player/session";
import { toEngineKey } from "./keyboard";
import { onRestartRequest } from "./restartRequest";
import { SaveStatus } from "./SaveStatus";
import { useHydrated } from "./useHydrated";
import { useSaveResult } from "./useSaveResult";
import { useTypingTest } from "./useTypingTest";

const FADE = "transition-[opacity,visibility] duration-200";
const SWAP_MS = 150;

const STATUS_CLASS: Record<CharStatus, string> = {
  correct: "text-fg",
  incorrect: "bg-error/20 text-error",
  current: "text-muted underline decoration-caret decoration-2 underline-offset-8",
  pending: "text-muted",
};

async function fetchAnotherText(currentId: string): Promise<Text | null> {
  try {
    const { data } = await api.GET("/v1/texts/random", {
      params: { query: { exclude: currentId } },
    });
    return data ?? null;
  } catch {
    return null;
  }
}

function pause(ms: number) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

function isTextEntry(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLElement &&
    (target.isContentEditable || target.matches("input, textarea, select"))
  );
}

export function TypingTest({ initialText }: { initialText: Text }) {
  const [text, setText] = useState(initialText);
  const { state, stats, events, onKey, reset } = useTypingTest(initialText.body);
  const save = useSaveResult({ textId: text.id, events, finished: state.finished });
  const hydrated = useHydrated();
  const [revealed, setRevealed] = useState(false);
  const started = state.totalKeystrokes > 0;
  const typing = started && !state.finished && !revealed;
  const [changing, setChanging] = useState(false);
  const [loadFailed, setLoadFailed] = useState(false);

  async function restart() {
    if (changing) return;
    setChanging(true);
    setLoadFailed(false);
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const [next] = await Promise.all([
      fetchAnotherText(text.id),
      pause(reduceMotion ? 0 : SWAP_MS),
    ]);
    if (next) setText(next);
    else setLoadFailed(true);
    reset((next ?? text).body);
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
    setRevealed(false);
  });

  const onRestartRequested = useEffectEvent(() => restart());

  useEffect(() => {
    getPlayer().catch(() => {});
  }, []);

  useEffect(() => onRestartRequest(() => onRestartRequested()), []);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => onWindowKeyDown(e);
    const onMouseMove = (e: MouseEvent) => {
      if (e.movementX === 0 && e.movementY === 0) return;
      setRevealed(true);
    };
    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("mousemove", onMouseMove);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("mousemove", onMouseMove);
    };
  }, []);

  useEffect(() => {
    if (!typing) return;
    const root = document.documentElement;
    root.dataset.typing = "";
    return () => {
      delete root.dataset.typing;
    };
  }, [typing]);

  const statuses = charStatuses(state);

  return (
    <section className="grid w-full flex-1 grid-cols-1 grid-rows-[4fr_auto_5fr] gap-6">
      <dl
        data-testid="instruments"
        data-finished={state.finished}
        className={`${FADE} flex gap-8 self-end sm:gap-16 ${started ? "" : "invisible opacity-0"}`}
      >
        <Readout label="wpm" value={Math.round(stats.wpm)} testId="result-wpm" />
        <Readout
          label="accuracy"
          value={`${Math.floor(stats.accuracy * 100)}%`}
          testId="result-accuracy"
        />
        {state.finished ? (
          <Readout label="raw" value={Math.round(stats.rawWpm)} />
        ) : (
          <Readout label="progress" value={`${Math.floor(stats.progress * 100)}%`} />
        )}
      </dl>

      <div
        data-testid="typing-area"
        data-text={state.text}
        data-text-id={text.id}
        data-ready={hydrated}
        className={`whitespace-pre-wrap text-xl leading-relaxed transition-opacity duration-150 motion-reduce:transition-none sm:text-3xl ${changing ? "opacity-0" : ""}`}
      >
        {[...state.text].map((char, i) => (
          <span key={i} data-status={statuses[i]} className={STATUS_CLASS[statuses[i]]}>
            {char}
          </span>
        ))}
      </div>

      <div className="flex flex-col gap-6 self-start">
        <div
          className={`${FADE} flex items-center justify-between gap-4 typing:invisible typing:opacity-0 ${changing ? "opacity-0" : ""}`}
        >
          <p className="min-w-0 text-sm wrap-break-word text-muted">{text.source}</p>
          {loadFailed && (
            <p role="alert" className="ml-auto shrink-0 text-sm text-error">
              Couldn&apos;t load a new passage.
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
