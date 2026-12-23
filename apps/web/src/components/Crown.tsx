import { Icon } from "./Icon";

export const CROWN_COLORS = ["text-accent", "text-silver", "text-bronze"];

export function Crown({ position, className }: { position: number; className: string }) {
  const color = CROWN_COLORS[position - 1];
  return color ? <Icon name="crown" className={`${className} ${color}`} /> : null;
}
