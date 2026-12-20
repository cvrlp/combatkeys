export function SwitchTrack() {
  return (
    <span className="h-4 w-7 shrink-0 rounded-full bg-line p-0.5 transition-colors group-aria-checked:bg-accent">
      <span className="block size-3 rounded-full bg-surface transition-transform group-aria-checked:translate-x-3" />
    </span>
  );
}
