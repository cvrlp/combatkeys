import type { ErrorEvent } from "@sentry/nextjs";
import { describe, expect, it } from "vitest";
import { dropRepeats, scrub } from "@/shared/monitoring/scrub";

function event(overrides: Partial<ErrorEvent> = {}): ErrorEvent {
  return {
    type: undefined,
    message: "it broke",
    request: {
      url: "https://combatkeys.fly.dev/race",
      cookies: { ck_session: "secret-token" },
      headers: { Cookie: "ck_session=secret-token", authorization: "Bearer id-token", "user-agent": "Firefox" },
    },
    user: { id: "abc", ip_address: "203.0.113.7", email: "ann@example.com" },
    tags: { page: "race" },
    ...overrides,
  };
}

describe("scrub", () => {
  it("removes cookies, sign-in tokens, the address and the email", () => {
    expect(scrub(event())).toEqual({
      type: undefined,
      message: "it broke",
      request: { url: "https://combatkeys.fly.dev/race", headers: { "user-agent": "Firefox" } },
      user: { id: "abc" },
      tags: { page: "race" },
    });
  });

  it("removes a cookie header in any case", () => {
    const scrubbed = scrub(event({ request: { headers: { cookie: "a=1", COOKIE: "b=2", "Set-Cookie": "c=3" } } }));
    expect(scrubbed.request?.headers).toEqual({});
  });

  it("leaves an event without a request or a user alone", () => {
    expect(scrub({ type: undefined, message: "plain" })).toEqual({ type: undefined, message: "plain" });
  });
});

describe("dropRepeats", () => {
  const error = (value: string): ErrorEvent => ({ type: undefined, exception: { values: [{ type: "Error", value }] } });

  it("lets the same error through once a minute", () => {
    let now = 0;
    const keep = dropRepeats(() => now);
    const sent = () => keep(error("Failed to fetch")) !== null;

    expect(sent()).toBe(true);
    now = 30_000;
    expect(sent()).toBe(false);
    expect(keep(error("Something else"))).not.toBeNull();
    now = 60_000;
    expect(sent()).toBe(true);
  });

  it("tells messages apart from each other", () => {
    const keep = dropRepeats(() => 0);
    expect(keep({ type: undefined, message: "one" })).not.toBeNull();
    expect(keep({ type: undefined, message: "two" })).not.toBeNull();
    expect(keep({ type: undefined, message: "one" })).toBeNull();
  });
});
