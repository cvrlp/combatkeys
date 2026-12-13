import type { ReactNode } from "react";

interface LobbyLayoutProps {
  readouts: ReactNode;
  actions?: ReactNode;
  children: ReactNode;
}

export function LobbyLayout({ readouts, actions, children }: LobbyLayoutProps) {
  return (
    <div className="w-full flex-1 animate-fade-in space-y-3 pt-[max(1.5rem,44vh-16.5rem)] pb-6">
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-line/50 pb-5">
        <dl className="flex flex-wrap gap-x-8 gap-y-2 sm:gap-x-16">{readouts}</dl>
        {actions && (
          <div className="flex flex-wrap items-center gap-2 sm:justify-end">{actions}</div>
        )}
      </div>
      {children}
    </div>
  );
}
