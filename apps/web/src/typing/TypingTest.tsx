"use client";

import { charStatuses, type CharStatus } from "@combatkeys/engine";
import { useEffect, useEffectEvent, useState } from "react";
import { Readout } from "@/components/Readout";
import { PASSAGES, type Passage } from "@/content/passages";
import { toEngineKey } from "./keyboard";
import { onRestartRequest } from "./restartRequest";
import { useHydrated } from "./useHydrated";
import { useTypingTest } from "./useTypingTest";

const FADE = "transition-[opacity,visibility] duration-200";
const SWAP_MS = 150;

const STATUS_CLASS: Record<CharStatus, string> = {
  correct: "text-fg",
  incorrect: "bg-error/20 text-error",
  current: "text-muted underline decoration-caret decoration-2 underline-offset-8",
  pending: "text-muted",
};

function pickAnotherPassage(currentId: string): Passage {
  const others = PASSAGES.filter((p) => p.id !== currentId);
  return others[Math.floor(Math.random() * others.length)];
}

function isTextEntry(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLElement &&
    (target.isContentEditable || target.matches("input, textarea, select"))
  );
}

export function TypingTest({ initialPassage }: { initialPassage: Passage }) {
  const [passage, setPassage] = useState(initialPassage);
  const { state, stats, onKey, reset } = useTypingTest(initialPassage.body);
  const hydrated = useHydrated();
  const [revealed, setRevealed] = useState(false);
  const started = state.totalKeystrokes > 0;
  const typing = started && !state.finished && !revealed;
  const [incoming, setIncoming] = useState<Passage | null>(null);

  function restart() {
    if (incoming) return;
    setIncoming(pickAnotherPassage(passage.id));
  }

  const showIncoming = useEffectEvent((next: Passage) => {
    setPassage(next);
    reset(next.body);
    setIncoming(null);
  });

  useEffect(() => {
    if (!incoming) return;
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const timer = window.setTimeout(() => showIncoming(incoming), reduceMotion ? 0 : SWAP_MS);
    return () => window.clearTimeout(timer);
  }, [incoming]);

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
    if (incoming) return;
    onKey(key);
    setRevealed(false);
  });

  const onRestartRequested = useEffectEvent(() => restart());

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
        data-ready={hydrated}
        className={`whitespace-pre-wrap text-xl leading-relaxed transition-opacity duration-150 motion-reduce:transition-none sm:text-3xl ${incoming ? "opacity-0" : ""}`}
      >
        {[...state.text].map((char, i) => (
          <span key={i} data-status={statuses[i]} className={STATUS_CLASS[statuses[i]]}>
            {char}
          </span>
        ))}
      </div>

      <div
        className={`${FADE} flex items-center justify-between gap-4 self-start typing:invisible typing:opacity-0 ${incoming ? "opacity-0" : ""}`}
      >
        <p className="min-w-0 text-sm wrap-break-word text-muted">{passage.source}</p>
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
    </section>
  );
}
