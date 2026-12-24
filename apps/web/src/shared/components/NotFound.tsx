import Link from "next/link";
import type { ReactNode } from "react";

export function NotFound({ children }: { children: ReactNode }) {
  return (
    <main className="mx-auto flex w-full max-w-page flex-1 flex-col items-center justify-center gap-4 px-6">
      <h1 className="text-center text-lg">{children}</h1>
      <Link href="/" className="text-sm text-accent hover:underline">
        Back to the typing test
      </Link>
    </main>
  );
}
