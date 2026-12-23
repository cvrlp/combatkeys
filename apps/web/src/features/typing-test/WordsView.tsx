import {
  letterStatuses,
  type LetterStatus,
  type WordPlace,
  type WordsState,
} from "@combatkeys/engine";
import { memo, useEffect, useEffectEvent, useLayoutEffect, useRef, type Ref } from "react";

const STATUS_CLASS: Record<LetterStatus, string> = {
  correct: "text-fg",
  incorrect: "bg-error/20 text-error",
  extra: "bg-error/20 text-error-dim",
  missed: "bg-error/20 text-error",
  current: "text-untyped underline decoration-caret decoration-2 underline-offset-8",
  pending: "text-untyped",
};

interface WordsViewProps {
  state: WordsState;
  ready: boolean;
  hidden?: boolean;
}

export function WordsView({ state, ready, hidden }: WordsViewProps) {
  const lines = useRef<HTMLDivElement>(null);
  const currentWord = useRef<HTMLSpanElement>(null);
  const current = state.typed.length - 1;
  const started = state.totalKeystrokes > 0;

  function showCurrentLine() {
    if (!lines.current || !currentWord.current) return;
    const word = currentWord.current.getBoundingClientRect();
    const top = word.top - lines.current.getBoundingClientRect().top;
    lines.current.style.translate = `0 ${-Math.max(0, top - word.height)}px`;
  }

  useLayoutEffect(showCurrentLine, [state.words, state.typed]);

  const onResize = useEffectEvent(showCurrentLine);

  useEffect(() => {
    if (!lines.current) return;
    const observer = new ResizeObserver(() => onResize());
    observer.observe(lines.current);
    return () => observer.disconnect();
  }, []);

  return (
    <div
      data-testid="typing-area"
      data-text={state.words.join(" ")}
      data-ready={ready}
      className={`h-[3lh] overflow-hidden text-xl leading-relaxed transition-opacity duration-150 motion-reduce:transition-none sm:text-3xl ${hidden ? "opacity-0" : ""}`}
    >
      <div
        ref={lines}
        className={started ? "transition-[translate] duration-150 motion-reduce:transition-none" : ""}
      >
        {state.words.map((word, i) => (
          <Word
            key={i}
            ref={i === current ? currentWord : undefined}
            word={word}
            typed={state.typed[i] ?? ""}
            place={placeOf(i, state)}
          />
        ))}
      </div>
    </div>
  );
}

interface WordProps {
  ref?: Ref<HTMLSpanElement>;
  word: string;
  typed: string;
  place: WordPlace;
}

const Word = memo(function Word({ ref, word, typed, place }: WordProps) {
  const caretAfterWord = place === "current" && typed.length >= word.length;
  return (
    <span ref={ref} data-place={place} className="inline-block whitespace-pre">
      {letterStatuses(word, typed, place).map((status, i) => (
        <span key={i} data-status={status} className={STATUS_CLASS[status]}>
          {word[i] ?? typed[i]}
        </span>
      ))}
      <span
        data-status={caretAfterWord ? "current" : undefined}
        className={caretAfterWord ? STATUS_CLASS.current : undefined}
      >
        {" "}
      </span>
    </span>
  );
});

function placeOf(index: number, { typed, finished, limitMs }: WordsState): WordPlace {
  const current = typed.length - 1;
  if (index !== current) return index < current ? "done" : "ahead";
  if (!finished) return "current";
  return limitMs > 0 ? "ahead" : "done";
}
