"use client";

export default function ErrorPage({ retry }: { retry: () => void }) {
  return (
    <main className="mx-auto flex w-full max-w-page flex-1 flex-col items-center justify-center gap-4 px-6">
      <h1 className="sr-only">Typing test</h1>
      <p className="text-lg">Couldn&apos;t reach the CombatKeys server.</p>
      <button
        type="button"
        onClick={() => retry()}
        className="rounded-md border border-panel bg-panel px-4 py-2 text-sm text-fg hover:border-accent/50 hover:text-accent"
      >
        Try again
      </button>
    </main>
  );
}
