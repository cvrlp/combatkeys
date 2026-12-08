import { io } from "next/cache";
import { Suspense } from "react";
import { PASSAGES } from "@/content/passages";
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
  const passage = await pickPassage();
  return (
    <KeyboardRequired>
      <TypingTest initialPassage={passage} />
    </KeyboardRequired>
  );
}

async function pickPassage() {
  await io();
  return PASSAGES[Math.floor(Math.random() * PASSAGES.length)];
}
