const MAX_KEY_AGE_MS = 1000;

export interface ClockSample {
  sentAt: number;
  serverTime: number;
  receivedAt: number;
}

export function estimateClockOffset(samples: readonly ClockSample[]): number {
  if (samples.length === 0) throw new Error("no clock samples");
  const best = samples.reduce((a, b) => (roundTrip(b) < roundTrip(a) ? b : a));
  return best.serverTime + roundTrip(best) / 2 - best.receivedAt;
}

export function localNow(): number {
  return performance.timeOrigin + performance.now();
}

export function localKeyTime(pressedAt: number): number {
  return performance.timeOrigin + Math.max(pressedAt, performance.now() - MAX_KEY_AGE_MS);
}

function roundTrip(sample: ClockSample): number {
  return sample.receivedAt - sample.sentAt;
}
