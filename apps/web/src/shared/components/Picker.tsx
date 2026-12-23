import type { ReactNode } from "react";

const OPTION =
  "-mb-0.5 flex-1 cursor-pointer border-b-2 border-transparent pb-1.5 text-center whitespace-nowrap transition-colors duration-200";
const CHOSEN =
  "text-accent [anchor-name:--chosen] not-supports-[anchor-name:--chosen]:border-accent";

export function pickerOption(chosen: boolean): string {
  return `${OPTION} ${chosen ? CHOSEN : "text-muted hover:text-fg"}`;
}

interface PickerProps {
  label: string;
  className: string;
  children: ReactNode;
}

export function Picker({ label, className, children }: PickerProps) {
  return (
    <div
      role="group"
      aria-label={label}
      className={`relative text-center text-sm [anchor-scope:--chosen] ${className}`}
    >
      {children}
      <span
        data-testid="picker-mark"
        className="pointer-events-none absolute right-[anchor(right)] bottom-[anchor(bottom)] left-[anchor(left)] h-0.5 bg-accent transition-[left,right] duration-250 ease-out [position-anchor:--chosen] motion-reduce:transition-none"
      />
    </div>
  );
}

export function PickerGroup({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <div className="flex border-b-2 border-line">{children}</div>
      <div className="pt-1 text-xs text-untyped">{label}</div>
    </div>
  );
}
