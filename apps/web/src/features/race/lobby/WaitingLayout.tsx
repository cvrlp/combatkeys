import type { ReactNode } from "react";

export function WaitingLayout({ children }: { children: ReactNode }) {
  return (
    <div className="w-full flex-1 animate-fade-in space-y-6 pt-[max(1.5rem,44vh-16.5rem)] pb-6">
      {children}
    </div>
  );
}
