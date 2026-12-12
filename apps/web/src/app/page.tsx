import { createApi } from "@/api/client";
import { Page } from "@/components/Page";
import { KeyboardRequired } from "@/typing/KeyboardRequired";
import { TypingTest } from "@/typing/TypingTest";

export const instant = false;

export default async function Home() {
  const text = await fetchRandomText();
  return (
    <Page title="Typing test">
      <KeyboardRequired>
        <TypingTest initialText={text} />
      </KeyboardRequired>
    </Page>
  );
}

async function fetchRandomText() {
  const api = createApi(process.env.API_URL ?? "http://localhost:8080");
  const { data, response } = await api.GET("/v1/texts/random");
  if (!data) throw new Error(`GET /v1/texts/random failed with ${response.status}`);
  return data;
}
