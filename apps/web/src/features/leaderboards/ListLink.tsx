"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { leaderboardHref, type LeaderboardQuery } from "./query";

interface ListLinkProps {
  query: LeaderboardQuery;
  fromTop?: boolean;
  chosen?: boolean;
  label?: string;
  className: string;
  children: ReactNode;
}

export function ListLink({ query, fromTop, chosen, label, className, children }: ListLinkProps) {
  const href = leaderboardHref(query);

  function show() {
    const { pathname, search } = window.location;
    if (href !== pathname + search) window.history.pushState(null, "", href);
    if (fromTop) window.scrollTo(0, 0);
  }

  return (
    <Link
      href={href}
      prefetch={false}
      aria-label={label}
      aria-current={chosen ? "true" : undefined}
      className={className}
      onNavigate={(e) => {
        e.preventDefault();
        show();
      }}
    >
      {children}
    </Link>
  );
}
