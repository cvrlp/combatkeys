"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { requestRestart } from "@/shared/lib/restartRequest";

interface NavLinkProps {
  href: "/" | "/race" | "/race/friend";
  label?: string;
  className?: string;
  children: ReactNode;
}

export function NavLink({ href, label, className, children }: NavLinkProps) {
  return (
    <Link
      href={href}
      aria-label={label}
      title={label}
      className={className}
      onClick={(e) => {
        if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
        e.currentTarget.blur();
        const here = window.location.pathname === href;
        if (here || e.detail > 1) e.preventDefault();
        if (here) requestRestart();
      }}
    >
      {children}
    </Link>
  );
}
