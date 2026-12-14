export const RULES_VERSION = 1;
export const MAX_WRONG_CHARS = 10;
export const BACKSPACE = "Backspace";

export interface KeystrokeEvent {
  key: string;
  t: number;
}

export interface EngineState {
  readonly text: string;
  readonly correctLength: number;
  readonly wrong: string;
  readonly finished: boolean;
  readonly totalKeystrokes: number;
  readonly correctKeystrokes: number;
  readonly durationMs: number;
}

export interface Stats {
  durationMs: number;
  wpm: number;
  rawWpm: number;
  accuracy: number;
  progress: number;
}

export function createState(text: string): EngineState {
  return {
    text,
    correctLength: 0,
    wrong: "",
    finished: false,
    totalKeystrokes: 0,
    correctKeystrokes: 0,
    durationMs: 0,
  };
}

export function applyKey(state: EngineState, event: KeystrokeEvent): EngineState {
  if (state.finished) return state;

  const timed: EngineState = { ...state, durationMs: event.t };

  if (event.key === BACKSPACE) {
    return { ...timed, wrong: state.wrong.slice(0, -1) };
  }

  const expected = state.text[state.correctLength];
  if (state.wrong === "" && event.key === expected) {
    const correctLength = state.correctLength + 1;
    return {
      ...timed,
      correctLength,
      totalKeystrokes: state.totalKeystrokes + 1,
      correctKeystrokes: state.correctKeystrokes + 1,
      finished: correctLength === state.text.length,
    };
  }

  return {
    ...timed,
    wrong: state.wrong.length < MAX_WRONG_CHARS ? state.wrong + event.key : state.wrong,
    totalKeystrokes: state.totalKeystrokes + 1,
  };
}

export function wordsPerMinute(characters: number, durationMs: number): number {
  if (durationMs === 0) return 0;
  return characters / 5 / (durationMs / 60_000);
}

export function ratio(part: number, whole: number): number {
  return whole === 0 ? 0 : part / whole;
}

export function computeStats(state: EngineState): Stats {
  return {
    durationMs: state.durationMs,
    wpm: wordsPerMinute(state.correctLength, state.durationMs),
    rawWpm: wordsPerMinute(state.totalKeystrokes, state.durationMs),
    accuracy: ratio(state.correctKeystrokes, state.totalKeystrokes),
    progress: ratio(state.correctLength, state.text.length),
  };
}
