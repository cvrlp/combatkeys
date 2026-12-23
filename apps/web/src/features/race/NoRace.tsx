import type { ReactNode } from "react";
import { Button } from "@/shared/components/Button";
import { Alert } from "@/shared/components/Notice";

interface NoRaceProps {
  action: string;
  onRaceAgain: () => void;
  children: ReactNode;
}

export function NoRace({ action, onRaceAgain, children }: NoRaceProps) {
  return (
    <div className="flex animate-fade-in flex-col items-center gap-4">
      <Alert>{children}</Alert>
      <Button look="primary" icon="refresh" onClick={onRaceAgain}>
        {action}
      </Button>
    </div>
  );
}
