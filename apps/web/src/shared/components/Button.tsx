import type { ComponentProps } from "react";
import { Icon, type IconName } from "./Icon";

const LOOK = {
  primary: "bg-accent font-medium text-surface hover:bg-fg",
  secondary: "bg-raised text-accent hover:bg-accent hover:text-surface",
  inset: "bg-surface text-accent hover:bg-accent hover:text-surface",
};

export type ButtonLook = keyof typeof LOOK;

interface ButtonProps extends Omit<ComponentProps<"button">, "type" | "className"> {
  look: ButtonLook;
  icon: IconName;
}

export function Button({ look, icon, children, ...props }: ButtonProps) {
  return (
    <button
      type="button"
      className={`inline-flex h-10 min-w-32 shrink-0 items-center justify-center gap-2 rounded-lg px-4 text-sm transition-colors ${LOOK[look]}`}
      {...props}
    >
      <Icon name={icon} />
      {children}
    </button>
  );
}
