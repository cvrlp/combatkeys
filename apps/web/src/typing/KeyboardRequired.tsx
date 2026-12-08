"use client";

import { useState, useSyncExternalStore, type ReactNode } from "react";

const TOUCH_ONLY = "(pointer: coarse) and (hover: none)";

function subscribe(onChange: () => void) {
  const query = window.matchMedia(TOUCH_ONLY);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}

export function KeyboardRequired({ children }: { children: ReactNode }) {
  const touchOnly = useSyncExternalStore(
    subscribe,
    () => window.matchMedia(TOUCH_ONLY).matches,
    () => false,
  );
  const [dismissed, setDismissed] = useState(false);

  if (touchOnly && !dismissed) {
    return (
      <div data-testid="keyboard-required" className="max-w-sm space-y-4 text-center">
        <p className="text-lg">CombatKeys needs a physical keyboard.</p>
        <p className="text-sm text-muted">
          On-screen keyboards don&apos;t report keys reliably enough for fair results.
        </p>
        <button
          type="button"
          onClick={() => setDismissed(true)}
          className="rounded-md border border-panel bg-panel px-4 py-2 text-sm text-fg hover:border-accent/50 hover:text-accent"
        >
          I have a keyboard
        </button>
      </div>
    );
  }
  return children;
}
