import { Suspense } from "react";
import { createApi } from "@/api/client";
import { KeyboardRequired } from "@/typing/KeyboardRequired";
import { TypingTest } from "@/typing/TypingTest";

export default function Home() {
  return (
    <main className="mx-auto flex w-full max-w-page flex-1 flex-col items-center justify-center px-6">
      <h1 className="sr-only">Typing test</h1>
      <Suspense fallback={<p className="text-muted">Loading a passage...</p>}>
        <RandomTypingTest />
      </Suspense>
    </main>
  );
}

async function RandomTypingTest() {
  const text = await fetchRandomText();
  return (
    <KeyboardRequired>
      <TypingTest initialText={text} />
    </KeyboardRequired>
  );
}

async function fetchRandomText() {
  const api = createApi(process.env.API_URL ?? "http://localhost:8080");
  const { data, response } = await api.GET("/v1/texts/random");
  if (!data) throw new Error(`GET /v1/texts/random failed with ${response.status}`);
  return data;
}
