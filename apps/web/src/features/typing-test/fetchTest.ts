import type { Api, Text } from "@/shared/api/client";
import type { Mode, WordMode } from "@/shared/typing/mode";

export interface PassageTest {
  mode: { kind: "passage" };
  text: Text;
}

export interface WordTest {
  mode: WordMode;
  seed: number;
  words: readonly string[];
}

export type Test = PassageTest | WordTest;

export async function fetchTest(api: Api, mode: Mode, currentTextId?: string): Promise<Test> {
  if (mode.kind === "passage") {
    const { data, response } = await api.GET("/v1/texts/random", {
      params: { query: { exclude: currentTextId } },
    });
    if (!data) throw new Error(`GET /v1/texts/random failed with ${response.status}`);
    return { mode, text: data };
  }

  const { data, response } = await api.GET("/v1/words", {
    params: { query: { mode: mode.kind, length: mode.length } },
  });
  if (!data) throw new Error(`GET /v1/words failed with ${response.status}`);
  return { mode, seed: data.seed, words: data.words };
}
