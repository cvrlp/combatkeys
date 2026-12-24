import type { RaceView } from "@/features/race/connection/raceState";
import { celebrate, isWin } from "@/features/race/results/celebration";
import { GhostQuestion } from "@/features/race/results/GhostQuestion";
import { MyResult } from "@/features/race/results/MyResult";
import { RaceOutcomeView } from "@/features/race/results/RaceOutcomeView";
import { ResultsLayout } from "@/features/race/results/ResultsLayout";
import { Standings } from "@/features/race/results/Standings";
import { Button } from "@/shared/components/Button";
import { Readout } from "@/shared/components/Readout";
import { CopyLink } from "./CopyLink";
import { GhostSwitch } from "./GhostSwitch";
import { WaitingRoom } from "./WaitingRoom";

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

  if (!results) {
    return (
      <WaitingRoom
        view={view}
        me={me}
        maxPlayers={maxPlayers}
        withGhosts={withGhosts}
        onGhostsChange={onGhostsChange}
        onStart={onStart}
      />
    );
  }

  const myPlacing = results.find((placing) => placing.playerId === me);
  const racers = results.length;
  const moment = myPlacing ? celebrate(myPlacing, racers, outcome) : null;

  const actions = !closed && (
    <>
      {hostId === me && (
        <div className="mr-3 max-[28rem]:basis-full">
          <GhostSwitch on={withGhosts} onChange={onGhostsChange} />
        </div>
      )}
      <CopyLink look="secondary" link={`${window.location.origin}/room/${code}`} />
      {hostId === me ? (
        <Button look="primary" icon="refresh" data-testid="rematch" onClick={onStart}>
          Rematch
        </Button>
      ) : (
        <p className="text-sm text-muted">Waiting for the host to start a rematch.</p>
      )}
    </>
  );

  return (
    <ResultsLayout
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
      {myPlacing && outcome && <RaceOutcomeView placing={myPlacing} outcome={outcome} />}
      <Standings members={members} me={me} placings={results} />
      {myPlacing && <GhostQuestion />}
    </ResultsLayout>
  );
}
