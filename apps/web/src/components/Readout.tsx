interface ReadoutProps {
  label: string;
  value: string | number;
  testId?: string;
}

export function Readout({ label, value, testId }: ReadoutProps) {
  return (
    <div>
      <dt className="text-xs text-muted">{label}</dt>
      <dd data-testid={testId} className="text-3xl tabular-nums text-accent">
        {value}
      </dd>
    </div>
  );
}
