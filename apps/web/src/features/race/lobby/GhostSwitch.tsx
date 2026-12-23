import { Icon } from "@/shared/components/Icon";
import { SwitchTrack } from "@/shared/components/SwitchTrack";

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
      <SwitchTrack />
    </button>
  );
}
