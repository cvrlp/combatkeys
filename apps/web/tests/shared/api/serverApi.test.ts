import { afterEach, describe, expect, it, vi } from "vitest";
import { serverApi } from "@/shared/api/serverApi";

const incoming = vi.hoisted(() => ({ headers: new Headers() }));
vi.mock("next/headers", () => ({ headers: async () => incoming.headers }));

async function requestFor(headers: HeadersInit) {
  incoming.headers = new Headers(headers);
  const fetch = vi.fn<(request: Request) => Promise<Response>>(async () => Response.json({}));
  vi.stubGlobal("fetch", fetch);
  await (await serverApi()).GET("/v1/texts/random");
  return fetch.mock.calls[0][0];
}

describe("serverApi", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
  });

  it("tells the API who the page is for, and nothing else", async () => {
    vi.stubEnv("API_URL", "https://api.test");
    const request = await requestFor({
      "x-visitor": "203.0.113.7.signature",
      cookie: "ck_session=secret",
      "user-agent": "a browser",
    });
    expect(request.url).toBe("https://api.test/v1/texts/random");
    expect(Object.fromEntries(request.headers)).toEqual({ "x-visitor": "203.0.113.7.signature" });
  });

  it("works without the front door", async () => {
    const request = await requestFor({});
    expect(request.url).toBe("http://localhost:8080/v1/texts/random");
    expect(request.headers.has("x-visitor")).toBe(false);
  });
});
