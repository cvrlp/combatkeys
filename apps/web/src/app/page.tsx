import { cacheLife } from "next/cache";
import { cookies } from "next/headers";
import { serverApi } from "@/api/serverApi";
import { Page } from "@/components/Page";
import { fetchTest } from "@/typing/fetchTest";
import { KeyboardRequired } from "@/typing/KeyboardRequired";
import { MODE_COOKIE, parseMode } from "@/typing/mode";
import { TypingTest } from "@/typing/TypingTest";

export const instant = false;

async function firstTest() {
  "use cache: private";
  cacheLife({ stale: 300 });
  const mode = parseMode((await cookies()).get(MODE_COOKIE)?.value);
  return fetchTest(await serverApi(), mode);
}

export default async function Home() {
  return (
    <Page title="Typing test">
      <KeyboardRequired>
        <TypingTest initialTest={await firstTest()} />
      </KeyboardRequired>
    </Page>
  );
}
