import { Icon } from "@/components/Icon";

interface GhostSwitchProps {
  on: boolean;
  onChange: (on: boolean) => void;
}

export function GhostSwitch({ on, onChange }: GhostSwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      onClick={() => onChange(!on)}
      className="group inline-flex h-10 shrink-0 items-center gap-2 rounded-lg text-sm text-muted transition-colors hover:text-fg aria-checked:text-accent"
    >
      <Icon name="ghost" />
      ghosts
      <span className="h-4 w-7 rounded-full bg-line p-0.5 transition-colors group-aria-checked:bg-accent">
        <span className="block size-3 rounded-full bg-surface transition-transform group-aria-checked:translate-x-3" />
      </span>
    </button>
  );
}
