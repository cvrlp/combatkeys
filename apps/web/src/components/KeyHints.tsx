"use client";

import { usePathname } from "next/navigation";

export function KeyHints() {
  if (usePathname() !== "/") return null;
  return (
    <p className="animate-fade-in">
      <kbd className="rounded bg-panel px-1.5 py-0.5 font-sans text-fg">esc</kbd> new passage
    </p>
  );
}
