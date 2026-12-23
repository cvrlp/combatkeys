import { useEffect, useEffectEvent } from "react";
import { keptRace } from "@/features/race/connection/keptRace";
import { Button } from "@/shared/components/Button";
import { MyRank } from "./MyRank";

export function RaceStart({ onFind }: { onFind: () => void }) {
  const rejoin = useEffectEvent(() => {
    if (keptRace()) onFind();
  });
  useEffect(() => rejoin(), []);

  return (
    <div className="w-full flex-1 space-y-6 pt-[max(1.5rem,44vh-16.5rem)] pb-6">
      <div className="flex flex-wrap items-end justify-between gap-x-16 gap-y-6 border-b border-line/60 pb-6">
        <div className="max-w-110 flex-[1_1_320px]">
          <h1 className="text-4xl text-accent">quick race</h1>
          <p className="mt-2 text-sm leading-normal text-muted">
            Race up to 3 others. If nobody else is around, ghosts take the empty places after 5
            seconds.
          </p>
        </div>
        <div className="max-sm:w-full max-sm:*:w-full">
          <Button look="primary" icon="flag" onClick={onFind}>
            Find a race
          </Button>
        </div>
      </div>
      <MyRank />
    </div>
  );
}
