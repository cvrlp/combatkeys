import type { ReactNode } from "react";

interface ReadoutProps {
  label: ReactNode;
  value: ReactNode;
  before?: ReactNode;
  after?: ReactNode;
  testId?: string;
}

export function Readout({ label, value, before, after, testId }: ReadoutProps) {
  return (
    <div>
      <dt className="relative min-h-4 text-xs text-muted">{label}</dt>
      <dd className="relative text-3xl whitespace-nowrap tabular-nums text-accent">
        {before}
        <span data-testid={testId}>{value}</span>
        {after}
      </dd>
    </div>
  );
}
