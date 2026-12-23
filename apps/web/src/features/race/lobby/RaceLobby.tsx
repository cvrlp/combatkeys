import type { RaceView } from "@/features/race/connection/raceState";
import { celebrate, isWin } from "@/features/race/results/celebration";
import { MyResult } from "@/features/race/results/MyResult";
import { RaceOutcomeView } from "@/features/race/results/RaceOutcomeView";
import { Standings } from "@/features/race/results/Standings";
import { Button } from "@/shared/components/Button";
import { Readout } from "@/shared/components/Readout";
import { CopyLink } from "./CopyLink";
import { GhostSwitch } from "./GhostSwitch";
import { LobbyLayout } from "./LobbyLayout";
import { Members } from "./Members";

interface RaceLobbyProps {
  view: RaceView;
  me: string | null;
  maxPlayers: number;
  closed: boolean;
  withGhosts: boolean;
  onGhostsChange: (withGhosts: boolean) => void;
  onStart: () => void;
}

export function RaceLobby({
  view,
  me,
  maxPlayers,
  closed,
  withGhosts,
  onGhostsChange,
  onStart,
}: RaceLobbyProps) {
  const { code, members, hostId, results, outcome } = view;
  const host = members.find((member) => member.playerId === hostId);
  const myPlacing = results?.find((placing) => placing.playerId === me);
  const racers = results?.length ?? 0;
  const moment = myPlacing ? celebrate(myPlacing, racers, outcome) : null;

  const actions = !closed && (
    <>
      {hostId === me && (
        <div className="mr-3 max-[28rem]:basis-full">
          <GhostSwitch on={withGhosts} onChange={onGhostsChange} />
        </div>
      )}
      <CopyLink link={`${window.location.origin}/room/${code}`} />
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
    </>
  );

  return (
    <LobbyLayout
      won={myPlacing && isWin(myPlacing, racers)}
      readouts={
        myPlacing ? (
          <MyResult placing={myPlacing} racers={racers} moment={moment} />
        ) : (
          <Readout label="room" value={code} testId="room-code" />
        )
      }
      actions={actions}
    >
      {results ? (
        <>
          {myPlacing && outcome && <RaceOutcomeView placing={myPlacing} outcome={outcome} />}
          <Standings members={members} me={me} placings={results} />
        </>
      ) : (
        <Members
          members={members}
          me={me}
          heading={`${members.length} of ${maxPlayers}`}
          detail={({ playerId }) => playerId === hostId && "host"}
        />
      )}
    </LobbyLayout>
  );
}
