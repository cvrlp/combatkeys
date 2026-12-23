import type { ReactNode } from "react";

export function Connecting() {
  return <p className="animate-appear-late text-muted">Connecting...</p>;
}

export function Reconnecting() {
  return (
    <p className="animate-appear-late text-sm text-muted">Connection lost. Reconnecting...</p>
  );
}

export function Alert({ children }: { children: ReactNode }) {
  return (
    <p role="alert" className="text-center text-lg text-error">
      {children}
    </p>
  );
}
