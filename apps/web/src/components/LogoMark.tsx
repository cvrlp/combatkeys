export function LogoMark({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 2 30 16"
      fill="none"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <path d="M8 3 1 10l7 7M15 3v14M29 3l-7 7 7 7" className="stroke-accent" />
    </svg>
  );
}
