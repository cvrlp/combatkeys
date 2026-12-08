"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { requestRestart } from "@/typing/restartRequest";

export function HomeLink({ className, children }: { className?: string; children: ReactNode }) {
  return (
    <Link
      href="/"
      className={className}
      onClick={(e) => {
        if (window.location.pathname !== "/") return;
        if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
        e.preventDefault();
        e.currentTarget.blur();
        requestRestart();
      }}
    >
      {children}
    </Link>
  );
}
