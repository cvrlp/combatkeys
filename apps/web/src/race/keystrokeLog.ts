import { applyKey, createState, type KeystrokeEvent } from "@combatkeys/engine";

export interface KeystrokeLog {
  start: (raceId: string) => void;
  push: (keystroke: KeystrokeEvent) => void;
  flush: () => void;
  pause: () => void;
  resume: (
    race: { id: string; text: string },
    received: readonly KeystrokeEvent[],
    now: number,
  ) => KeystrokeEvent[];
}

const INTERVAL_MS = 100;
const MAX_EVENTS = 200;

export function createKeystrokeLog(
  send: (raceId: string, batch: KeystrokeEvent[]) => void,
): KeystrokeLog {
  let raceId = "";
  let keys: KeystrokeEvent[] = [];
  let sent = 0;
  let paused = false;
  let timer: ReturnType<typeof setTimeout> | undefined;

  function stopTimer() {
    clearTimeout(timer);
    timer = undefined;
  }

  function start(id: string) {
    stopTimer();
    raceId = id;
    keys = [];
    sent = 0;
    paused = false;
  }

  function push(keystroke: KeystrokeEvent) {
    keys.push(keystroke);
    if (paused) return;
    if (keys.length - sent === MAX_EVENTS) flush();
    else timer ??= setTimeout(flush, INTERVAL_MS);
  }

  function flush() {
    stopTimer();
    if (paused) return;
    while (sent < keys.length) {
      const batch = keys.slice(sent, sent + MAX_EVENTS);
      sent += batch.length;
      send(raceId, batch);
    }
  }

  function pause() {
    stopTimer();
    paused = true;
  }

  const resume: KeystrokeLog["resume"] = (race, received, now) => {
    const typed = race.id === raceId && beginsWith(keys, received) ? keys : received;
    const finish = finishIndex(race.text, typed);
    start(race.id);
    keys = finish < 0 ? [...typed] : typed.slice(0, finish + 1);
    if (finish >= received.length) keys[finish] = { ...keys[finish], t: now };
    sent = received.length;
    flush();
    return [...keys];
  };

  return { start, push, flush, pause, resume };
}

function beginsWith(keys: readonly KeystrokeEvent[], start: readonly KeystrokeEvent[]): boolean {
  return start.every(({ key, t }, i) => keys[i]?.key === key && keys[i].t === t);
}

function finishIndex(text: string, keys: readonly KeystrokeEvent[]): number {
  let state = createState(text);
  return keys.findIndex((keystroke) => {
    state = applyKey(state, keystroke);
    return state.finished;
  });
}
