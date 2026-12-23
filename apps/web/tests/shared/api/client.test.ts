import { afterEach, describe, expect, it, vi } from "vitest";
import { createApi } from "@/shared/api/client";

describe("createApi", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("calls the base URL and sends the session cookie", async () => {
    const fetch = vi.fn<(request: Request) => Promise<Response>>(async () =>
      Response.json({ id: "text-a", body: "abc", source: "Test", license: "original" }),
    );
    vi.stubGlobal("fetch", fetch);

    const { data } = await createApi("http://api.test").GET("/v1/texts/random", {
      params: { query: { exclude: "text-b" } },
    });

    const request = fetch.mock.calls[0][0];
    expect(request.url).toBe("http://api.test/v1/texts/random?exclude=text-b");
    expect(request.credentials).toBe("include");
    expect(data?.id).toBe("text-a");
  });
});
