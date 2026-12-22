import { cookies } from "next/headers";
import { serverApi } from "@/api/serverApi";
import { Page } from "@/components/Page";
import { fetchTest } from "@/typing/fetchTest";
import { KeyboardRequired } from "@/typing/KeyboardRequired";
import { MODE_COOKIE, parseMode } from "@/typing/mode";
import { TypingTest } from "@/typing/TypingTest";

export const instant = false;

export default async function Home() {
  const mode = parseMode((await cookies()).get(MODE_COOKIE)?.value);
  const test = await fetchTest(await serverApi(), mode);
  return (
    <Page title="Typing test">
      <KeyboardRequired>
        <TypingTest initialTest={test} />
      </KeyboardRequired>
    </Page>
  );
}
