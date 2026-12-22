import { useEffect, useEffectEvent, type ReactNode } from "react";
import { Button } from "@/components/Button";
import { Alert } from "@/components/Notice";
import { onRestartRequest } from "@/typing/restartRequest";

interface NoRaceProps {
  action: string;
  onRaceAgain: () => void;
  children: ReactNode;
}

export function NoRace({ action, onRaceAgain, children }: NoRaceProps) {
  useRestartRequest(onRaceAgain);
  return (
    <div className="flex animate-fade-in flex-col items-center gap-4">
      <Alert>{children}</Alert>
      <Button look="primary" icon="refresh" onClick={onRaceAgain}>
        {action}
      </Button>
    </div>
  );
}

export function useRestartRequest(onRequest: () => void) {
  const listener = useEffectEvent(() => onRequest());
  useEffect(() => onRestartRequest(() => listener()), []);
}
