import { useId, type ReactNode } from "react";
import type { RaceTitle } from "@/shared/api/client";

interface Look {
  edge: string;
  side?: string;
  top: string;
  mark: string;
  glow?: boolean;
}

const PLAIN: Look = {
  edge: "stroke-untyped",
  top: "fill-none stroke-untyped",
  mark: "stroke-muted",
};

const LOOKS: Record<RaceTitle, Look> = {
  keystarter: PLAIN,
  typist: {
    edge: "stroke-bronze",
    top: "fill-bronze/15 stroke-bronze",
    mark: "stroke-bronze-bright",
  },
  wordsmith: { edge: "stroke-fg", top: "fill-fg/10 stroke-fg", mark: "stroke-fg" },
  typemaster: { edge: "stroke-accent", top: "fill-accent/15 stroke-accent", mark: "stroke-accent" },
  god_of_typing: {
    edge: "stroke-accent",
    side: "fill-accent/70",
    top: "fill-accent-bright stroke-accent-bright",
    mark: "stroke-surface",
    glow: true,
  },
};

const FRAME = "0 -8 80 80";

export function SmallRankKey({ title, className }: { title: RaceTitle; className?: string }) {
  const look = LOOKS[title];
  return (
    <svg
      viewBox="0 0 24 24"
      aria-hidden="true"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={`shrink-0 ${className}`}
    >
      <rect x="3" y="3" width="18" height="18" rx="4.5" strokeWidth="2" className={look.top} />
      <path
        d="M8.8 9l-3 3 3 3M12 8.5v7M18.2 9l-3 3 3 3"
        strokeWidth="1.7"
        className={`fill-none ${look.mark}`}
      />
    </svg>
  );
}

function KeyEdge({ className }: { className: string }) {
  return <rect x="16" y="8" width="48" height="48" rx="11" className={className} />;
}

export function OpenKey({ className }: { className?: string }) {
  return (
    <svg viewBox={FRAME} aria-hidden="true" className={`shrink-0 ${className}`}>
      <g fill="none" strokeWidth="2.5" strokeLinecap="round" strokeDasharray="5 6">
        <KeyEdge className="stroke-line" />
      </g>
    </svg>
  );
}

interface KeyProps {
  className?: string;
  pressed?: boolean;
}

export function GuestKey(props: KeyProps) {
  return (
    <Keycap look={PLAIN} {...props}>
      <g
        transform="translate(29.2 17.2) scale(.9)"
        strokeWidth="2.6"
        className={`fill-none ${PLAIN.mark}`}
      >
        <circle cx="12" cy="8" r="3.5" />
        <path d="M5 20a7 7 0 0 1 14 0" />
      </g>
    </Keycap>
  );
}

export function RankKey({ title, ...props }: KeyProps & { title: RaceTitle | null }) {
  if (title === null) return <Keycap look={PLAIN} {...props} />;
  const look = LOOKS[title];
  return (
    <Keycap look={look} {...props}>
      <path
        d="M34.8 23.3l-5.2 5.2 5.2 5.2M40 23.3v10.4M50.4 23.3l-5.2 5.2 5.2 5.2"
        className={`fill-none ${look.mark}`}
      />
    </Keycap>
  );
}

function Keycap({
  look,
  className,
  pressed,
  children,
}: KeyProps & { look: Look; children?: ReactNode }) {
  const glow = useId();
  return (
    <svg
      viewBox={FRAME}
      aria-hidden="true"
      strokeWidth="2.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={`shrink-0 ${className}`}
    >
      {look.glow && (
        <>
          <radialGradient id={glow}>
            <stop stopOpacity="0.45" className="[stop-color:var(--color-accent)]" />
            <stop offset="1" stopOpacity="0" className="[stop-color:var(--color-accent)]" />
          </radialGradient>
          <circle cx="40" cy="32" r="40" fill={`url(#${glow})`} />
        </>
      )}
      <KeyEdge className={`${look.side ?? "fill-none"} ${look.edge}`} />
      <g className={pressed ? "motion-safe:animate-press" : undefined}>
        <rect x="23" y="11.5" width="34" height="34" rx="7" className={look.top} />
        {children}
      </g>
    </svg>
  );
}
