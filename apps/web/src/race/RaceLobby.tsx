import { Button } from "@/components/Button";
import { Readout } from "@/components/Readout";
import { CopyLink } from "./CopyLink";
import type { Placing } from "./gen/combatkeys/race/v1/race_pb";
import { GhostSwitch } from "./GhostSwitch";
import type { RaceView } from "./raceState";
import { Standings } from "./Standings";

const ORDINALS = ["1st", "2nd", "3rd"];

interface RaceLobbyProps {
  view: RaceView;
  me: string | null;
  maxPlayers: number;
  withGhosts: boolean;
  onGhostsChange: (withGhosts: boolean) => void;
  onStart: () => void;
}

export function RaceLobby({
  view,
  me,
  maxPlayers,
  withGhosts,
  onGhostsChange,
  onStart,
}: RaceLobbyProps) {
  const { code, members, hostId, results } = view;
  const host = members.find((member) => member.playerId === hostId);
  const myPlacing = results?.find((placing) => placing.playerId === me);

  return (
    <div className="w-full flex-1 animate-fade-in space-y-3 pt-[max(1.5rem,44vh-16.5rem)] pb-6">
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-line/50 pb-5">
        <dl className="flex flex-wrap gap-x-8 gap-y-2 sm:gap-x-16">
          {myPlacing ? (
            <MyResult placing={myPlacing} />
          ) : (
            <Readout label="room" value={code} testId="room-code" />
          )}
        </dl>
        <div className="flex flex-wrap items-center gap-2 sm:justify-end">
          {hostId === me && (
            <div className="mr-3 max-[28rem]:basis-full">
              <GhostSwitch on={withGhosts} onChange={onGhostsChange} />
            </div>
          )}
          <CopyLink link={`${window.location.origin}/r/${code}`} />
          {hostId === me ? (
            <Button
              look="primary"
              icon={results ? "refresh" : "play"}
              data-testid={results ? "rematch" : "start-race"}
              onClick={onStart}
            >
              {results ? "Rematch" : "Start race"}
            </Button>
          ) : (
            <p className="text-sm text-muted">
              {results
                ? "Waiting for the host to start a rematch."
                : `Waiting for ${host?.nickname ?? "the host"} to start.`}
            </p>
          )}
        </div>
      </div>
      <Standings
        members={members}
        hostId={hostId}
        me={me}
        maxPlayers={maxPlayers}
        placings={results}
      />
    </div>
  );
}

function MyResult({ placing }: { placing: Placing }) {
  const { didNotFinish, position, wpm, accuracy, durationMs } = placing;
  if (didNotFinish) {
    return (
      <>
        <Readout label="place" value="DNF" />
        <Readout label="wpm" value="-" />
        <Readout label="accuracy" value="-" />
        <Readout label="time" value="-" />
      </>
    );
  }
  return (
    <>
      <Readout label="place" value={ORDINALS[position - 1] ?? `${position}th`} />
      <Readout label="wpm" value={Math.round(wpm)} />
      <Readout label="accuracy" value={`${Math.floor(accuracy * 100)}%`} />
      <Readout label="time" value={`${Math.round(durationMs / 1000)}s`} />
    </>
  );
}
