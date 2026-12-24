import { afterEach, describe, expect, it, vi } from "vitest";
import {
  getRedirectUrl,
  unstable_getResponseFromNextConfig,
} from "next/experimental/testing/server";
import nextConfig from "../next.config";

const ask = (path: string, headers = {}) =>
  unstable_getResponseFromNextConfig({
    url: `https://combatkeys.vercel.app${path}`,
    nextConfig,
    headers,
  });

describe("other sites", () => {
  it.each(["/", "/sign-in", "/account/settings"])("can't show %s inside their pages", async (path) => {
    const { headers } = await ask(path, { "x-visitor": "unsigned" });
    expect(headers.get("content-security-policy")).toBe("frame-ancestors 'none'");
    expect(headers.get("x-frame-options")).toBe("DENY");
  });
});

describe("the site's own address", () => {
  afterEach(() => vi.unstubAllEnvs());

  it.each(["/", "/privacy", "/user/Ann?tab=races"])("sends %s to the real one", async (path) => {
    vi.stubEnv("SITE_ADDRESS", "https://combatkeys.fly.dev");
    const response = await ask(path);
    expect(response.status).toBe(307);
    expect(getRedirectUrl(response)).toBe(`https://combatkeys.fly.dev${path}`);
  });

  it("serves the pages the front door asks for", async () => {
    vi.stubEnv("SITE_ADDRESS", "https://combatkeys.fly.dev");
    expect((await ask("/privacy", { "x-visitor": "unsigned" })).status).toBe(200);
  });

  it("serves every page in development", async () => {
    vi.stubEnv("SITE_ADDRESS", "");
    expect((await ask("/privacy")).status).toBe(200);
  });
});
