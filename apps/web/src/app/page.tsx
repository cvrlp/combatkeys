import { cookies } from "next/headers";
import { createApi } from "@/api/client";
import { Page } from "@/components/Page";
import { fetchTest } from "@/typing/fetchTest";
import { KeyboardRequired } from "@/typing/KeyboardRequired";
import { MODE_COOKIE, parseMode } from "@/typing/mode";
import { TypingTest } from "@/typing/TypingTest";

export const instant = false;

export default async function Home() {
  const mode = parseMode((await cookies()).get(MODE_COOKIE)?.value);
  const test = await fetchTest(createApi(process.env.API_URL ?? "http://localhost:8080"), mode);
  return (
    <Page title="Typing test">
      <KeyboardRequired>
        <TypingTest initialTest={test} />
      </KeyboardRequired>
    </Page>
  );
}
