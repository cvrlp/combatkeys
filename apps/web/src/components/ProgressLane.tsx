interface ProgressLaneProps {
  label: string;
  progress: number;
}

export function ProgressLane({ label, progress }: ProgressLaneProps) {
  const percent = Math.round(progress * 100);
  return (
    <div className="flex items-center gap-3 text-sm">
      <span className="w-12 text-muted">{label}</span>
      <div
        role="progressbar"
        aria-label={`${label} progress`}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={percent}
        className="h-2 flex-1 overflow-hidden rounded-full bg-panel"
      >
        <div
          className="h-full rounded-full bg-accent transition-[width] duration-150"
          style={{ width: `${percent}%` }}
        />
      </div>
    </div>
  );
}
