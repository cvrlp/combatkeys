import type { RaceView } from "@/features/race/connection/raceState";
import { Button } from "@/shared/components/Button";
import { GhostSwitch } from "./GhostSwitch";
import { InviteLink } from "./InviteLink";
import { RoomKeys } from "./RoomKeys";
import { WaitingLayout } from "./WaitingLayout";

interface WaitingRoomProps {
  view: RaceView;
  me: string | null;
  maxPlayers: number;
  withGhosts: boolean;
  onGhostsChange: (withGhosts: boolean) => void;
  onStart: () => void;
}

export function WaitingRoom({
  view: { code, members, hostId },
  me,
  maxPlayers,
  withGhosts,
  onGhostsChange,
  onStart,
}: WaitingRoomProps) {
  const hosting = hostId === me;
  const alone = members.length === 1;
  const host = members.find((member) => member.playerId === hostId)?.nickname;

  return (
    <WaitingLayout>
      <div className="flex flex-wrap items-end justify-between gap-x-16 gap-y-6">
        <div className="min-w-0">
          <h2 className="text-4xl wrap-anywhere text-accent">
            {hosting ? "race your friends" : `${host} invited you to a race`}
          </h2>
          <p className="mt-2 text-sm leading-normal text-muted">
            You all type the same text, and the first to finish wins.
          </p>
        </div>
        {hosting ? (
          <div className="flex flex-wrap items-center gap-x-5 gap-y-2">
            <GhostSwitch on={withGhosts} onChange={onGhostsChange} />
            <Button
              look={alone ? "secondary" : "primary"}
              icon="play"
              data-testid="start-race"
              onClick={onStart}
            >
              Start race
            </Button>
          </div>
        ) : (
          <p className="text-sm text-muted">Waiting for {host} to start.</p>
        )}
      </div>
      <RoomKeys members={members} me={me} hostId={hostId} places={maxPlayers} />
      <InviteLink code={code} look={hosting && alone ? "primary" : "inset"} />
    </WaitingLayout>
  );
}
