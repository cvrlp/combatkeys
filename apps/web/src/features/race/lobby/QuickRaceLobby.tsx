import type { RaceRoomState } from "@/features/race/connection/useRaceRoom";
import { useSecondsUntil } from "@/features/race/connection/useSecondsUntil";
import { celebrate, isWin } from "@/features/race/results/celebration";
import { GhostQuestion } from "@/features/race/results/GhostQuestion";
import { MyResult } from "@/features/race/results/MyResult";
import { RaceOutcomeView } from "@/features/race/results/RaceOutcomeView";
import { ResultsLayout } from "@/features/race/results/ResultsLayout";
import { Standings } from "@/features/race/results/Standings";
import { Button } from "@/shared/components/Button";
import { Readout } from "@/shared/components/Readout";
import { RoomKeys } from "./RoomKeys";
import { WaitingLayout } from "./WaitingLayout";

interface QuickRaceLobbyProps {
  room: RaceRoomState;
  places: number;
  onRaceAgain: () => void;
}

export function QuickRaceLobby({ room, places, onRaceAgain }: QuickRaceLobbyProps) {
  const { me, serverToLocal } = room;
  const { members, results, outcome, startsAt } = room.view;

  if (results) {
    const myPlacing = results.find((placing) => placing.playerId === me);
    const moment = myPlacing ? celebrate(myPlacing, results.length, outcome) : null;
    return (
      <ResultsLayout
        won={myPlacing && isWin(myPlacing, results.length)}
        readouts={
          myPlacing && <MyResult placing={myPlacing} racers={results.length} moment={moment} />
        }
        actions={
          <>
            <kbd className="mr-2 rounded bg-panel px-1.5 py-0.5 font-sans text-sm">esc</kbd>
            <Button look="primary" icon="refresh" onClick={onRaceAgain}>
              Race again
            </Button>
          </>
        }
      >
        {myPlacing && outcome && <RaceOutcomeView placing={myPlacing} outcome={outcome} />}
        <Standings members={members} me={me} placings={results} />
        {myPlacing && <GhostQuestion />}
      </ResultsLayout>
    );
  }

  return (
    <WaitingLayout>
      <dl className="flex flex-wrap gap-x-8 gap-y-2 sm:gap-x-16">
        <Readout label="racers" value={`${members.length} / ${places}`} testId="racers" />
        {startsAt !== null && members.length < places && (
          <GhostsJoinIn key={startsAt} time={serverToLocal(startsAt)} />
        )}
      </dl>
      <RoomKeys members={members} me={me} places={places} />
    </WaitingLayout>
  );
}

function GhostsJoinIn({ time }: { time: number }) {
  const seconds = useSecondsUntil(time);
  return <Readout label="ghosts join in" value={`${seconds}s`} testId="ghosts-join-in" />;
}
