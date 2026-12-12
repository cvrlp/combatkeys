import type { KeystrokeEvent } from "@combatkeys/engine";

export interface KeystrokeBatcher {
  push: (keystroke: KeystrokeEvent) => void;
  flush: () => void;
  discard: () => void;
}

const INTERVAL_MS = 100;
const MAX_EVENTS = 200;

export function createKeystrokeBatcher(
  send: (batch: KeystrokeEvent[]) => void,
): KeystrokeBatcher {
  let pending: KeystrokeEvent[] = [];
  let timer: ReturnType<typeof setTimeout> | undefined;

  function discard() {
    clearTimeout(timer);
    timer = undefined;
    pending = [];
  }

  function flush() {
    const batch = pending;
    discard();
    if (batch.length > 0) send(batch);
  }

  function push(keystroke: KeystrokeEvent) {
    pending.push(keystroke);
    if (pending.length === MAX_EVENTS) flush();
    else timer ??= setTimeout(flush, INTERVAL_MS);
  }

  return { push, flush, discard };
}
