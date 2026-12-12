"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { requestRestart } from "@/typing/restartRequest";

interface HomeLinkProps {
  label?: string;
  className?: string;
  children: ReactNode;
}

export function HomeLink({ label, className, children }: HomeLinkProps) {
  return (
    <Link
      href="/"
      aria-label={label}
      title={label}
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
