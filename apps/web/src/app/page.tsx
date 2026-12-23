import { cacheLife } from "next/cache";
import { cookies } from "next/headers";
import { fetchTest } from "@/features/typing-test/fetchTest";
import { TypingTest } from "@/features/typing-test/TypingTest";
import { serverApi } from "@/shared/api/serverApi";
import { Page } from "@/shared/components/Page";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";
import { MODE_COOKIE, parseMode } from "@/shared/typing/mode";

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
