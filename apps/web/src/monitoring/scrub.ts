import type { ErrorEvent } from "@sentry/nextjs";

const PRIVATE_HEADERS = new Set(["cookie", "set-cookie", "authorization"]);
const REPEAT_GAP_MS = 60_000;

export function scrub<E extends ErrorEvent>(event: E): E {
  const scrubbed = { ...event };
  if (event.request) {
    const request = { ...event.request };
    delete request.cookies;
    if (request.headers) {
      request.headers = Object.fromEntries(
        Object.entries(request.headers).filter(([name]) => !PRIVATE_HEADERS.has(name.toLowerCase())),
      );
    }
    scrubbed.request = request;
  }
  if (event.user) {
    const user = { ...event.user };
    delete user.ip_address;
    delete user.email;
    scrubbed.user = user;
  }
  return scrubbed;
}

export function dropRepeats(now: () => number = Date.now) {
  const lastSent = new Map<string, number>();
  return <E extends ErrorEvent>(event: E): E | null => {
    const exception = event.exception?.values?.[0];
    const key = exception ? `${exception.type}: ${exception.value}` : (event.message ?? "");
    const last = lastSent.get(key);
    if (last !== undefined && now() - last < REPEAT_GAP_MS) {
      return null;
    }
    lastSent.set(key, now());
    return event;
  };
}
