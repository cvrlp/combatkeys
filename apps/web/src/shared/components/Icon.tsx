import type { ReactNode } from "react";

const SHAPES = {
  crown: <path d="M3 8l4.5 4.5 4.5-8 4.5 8L21 8l-1.7 11.5H4.7z" />,
  eye: (
    <>
      <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
      <circle cx="12" cy="12" r="3" />
    </>
  ),
  "eye-off": (
    <>
      <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
      <circle cx="12" cy="12" r="3" />
      <path d="M4 4l16 16" />
    </>
  ),
  flag: <path d="M4.5 19.5v-15h15L16 9l3.5 4.5h-15" />,
  ghost: <path d="M5 20v-9a7 7 0 0 1 14 0v9l-3.5-2.5L12 20l-3.5-2.5zM9.5 11h.01M14.5 11h.01" />,
  info: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 11v5.5M12 7.5h.01" />
    </>
  ),
  keyboard: (
    <>
      <rect x="1" y="4.5" width="22" height="15" rx="2.5" />
      <path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M8 14.5h8" />
    </>
  ),
  link: (
    <path d="M10 14a4 4 0 0 0 5.7 0l3-3A4 4 0 0 0 13 5.3l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />
  ),
  pencil: <path d="M4.5 19.5v-4L15.5 4.5l4 4-11 11zM13 7l4 4" />,
  people: (
    <>
      <circle cx="9" cy="8" r="3.5" />
      <path d="M2 19.5a7 7 0 0 1 14 0M15.5 4.7a3.5 3.5 0 0 1 0 6.6M18.6 13.7a7 7 0 0 1 3.4 5.8" />
    </>
  ),
  person: (
    <>
      <circle cx="12" cy="8" r="3.5" />
      <path d="M5 20a7 7 0 0 1 14 0" />
    </>
  ),
  play: <path d="M7 5l12 7-12 7z" />,
  refresh: <path d="M19 12a7 7 0 1 1-2.05-4.95L19 9M19 4v5h-5" />,
} satisfies Record<string, ReactNode>;

export type IconName = keyof typeof SHAPES;

export function Icon({ name, className = "size-4" }: { name: IconName; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      aria-hidden="true"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={`shrink-0 ${className}`}
    >
      {SHAPES[name]}
    </svg>
  );
}
