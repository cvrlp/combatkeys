import { BACKSPACE, ratio, wordsPerMinute, type KeystrokeEvent, type Stats } from "./engine";

export const WORDS_RULES_VERSION = 2;
export const MAX_EXTRA_CHARS = 10;
export const MAX_IDLE_MS = 5000;

export interface WordsState {
  readonly words: readonly string[];
  readonly limitMs: number;
  readonly typed: readonly string[];
  readonly finished: boolean;
  readonly abandoned: boolean;
  readonly totalKeystrokes: number;
  readonly correctKeystrokes: number;
  readonly durationMs: number;
}

export function createWordsState(words: readonly string[], limitMs: number): WordsState {
  return {
    words,
    limitMs,
    typed: [""],
    finished: false,
    abandoned: false,
    totalKeystrokes: 0,
    correctKeystrokes: 0,
    durationMs: 0,
  };
}

export function applyWordsKey(state: WordsState, event: KeystrokeEvent): WordsState {
  if (state.finished) return state;
  if (state.limitMs > 0 && event.t >= state.limitMs) return timeUp(state);

  const next: WordsState = { ...state, durationMs: event.t };
  if (event.key === BACKSPACE) return eraseLetter(next);
  if (event.key === " ") return endWord(next);
  return addLetter(next, event.key);
}

export function timeUp(state: WordsState): WordsState {
  if (state.finished || state.limitMs === 0) return state;
  return {
    ...state,
    finished: true,
    abandoned: state.limitMs - state.durationMs > MAX_IDLE_MS,
    durationMs: state.limitMs,
  };
}

function eraseLetter(state: WordsState): WordsState {
  const { typed, index } = current(state);
  if (typed !== "") return { ...state, typed: replaceLast(state.typed, typed.slice(0, -1)) };

  const previousIsWrong = index > 0 && state.typed[index - 1] !== state.words[index - 1];
  return previousIsWrong ? { ...state, typed: state.typed.slice(0, -1) } : state;
}

function endWord(state: WordsState): WordsState {
  const { word, typed, isLast } = current(state);
  if (typed === "" || (isLast && state.limitMs > 0)) return state;

  const counted = countKey(state, typed.length === word.length);
  return isLast ? { ...counted, finished: true } : { ...counted, typed: [...state.typed, ""] };
}

function addLetter(state: WordsState, letter: string): WordsState {
  const { word, typed, isLast } = current(state);
  const longer = typed.length < word.length + MAX_EXTRA_CHARS ? typed + letter : typed;
  return {
    ...countKey(state, letter === word[typed.length]),
    typed: replaceLast(state.typed, longer),
    finished: isLast && state.limitMs === 0 && longer === word,
  };
}

function current(state: WordsState) {
  const index = state.typed.length - 1;
  return {
    index,
    word: state.words[index] ?? "",
    typed: state.typed[index] ?? "",
    isLast: index === state.words.length - 1,
  };
}

function replaceLast(typed: readonly string[], word: string): string[] {
  return [...typed.slice(0, -1), word];
}

function countKey(state: WordsState, correct: boolean): WordsState {
  return {
    ...state,
    totalKeystrokes: state.totalKeystrokes + 1,
    correctKeystrokes: state.correctKeystrokes + (correct ? 1 : 0),
  };
}

export function computeWordsStats(state: WordsState): Stats {
  return {
    durationMs: state.durationMs,
    wpm: wordsPerMinute(scoredCharacters(state), state.durationMs),
    rawWpm: wordsPerMinute(state.totalKeystrokes, state.durationMs),
    accuracy: ratio(state.correctKeystrokes, state.totalKeystrokes),
    progress: state.finished ? 1 : ratio(state.typed.length - 1, state.words.length),
  };
}

export function scoredCharacters(state: WordsState): number {
  const { index, word, typed } = current(state);
  let characters = word.startsWith(typed) ? typed.length : 0;
  for (let i = 0; i < index; i++) {
    const done = state.typed[i] ?? "";
    if (done === state.words[i]) characters += done.length + 1;
  }
  return characters;
}

export type LetterStatus = "correct" | "incorrect" | "extra" | "missed" | "current" | "pending";
export type WordPlace = "done" | "current" | "ahead";

export function letterStatuses(word: string, typed: string, place: WordPlace): LetterStatus[] {
  return Array.from({ length: Math.max(word.length, typed.length) }, (_, i) => {
    if (i >= word.length) return "extra";
    if (i < typed.length) return typed[i] === word[i] ? "correct" : "incorrect";
    if (place === "done") return "missed";
    return place === "current" && i === typed.length ? "current" : "pending";
  });
}
