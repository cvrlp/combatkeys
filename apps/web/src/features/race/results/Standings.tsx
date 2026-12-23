import type { RaceMember } from "@/features/race/connection/raceState";
import type { Placing } from "@/features/race/gen/combatkeys/race/v1/race_pb";
import { RacerName, rowClass } from "@/features/race/RacerRow";
import { Icon } from "@/shared/components/Icon";

interface StandingsProps {
  members: readonly RaceMember[];
  me: string | null;
  placings: readonly Placing[];
}

export function Standings({ members, me, placings }: StandingsProps) {
  const raced = new Set(placings.map((placing) => placing.playerId));
  const watched = members.filter((member) => !raced.has(member.playerId));
  const currentNames = new Map(members.map((member) => [member.playerId, member.nickname]));
  return (
    <table data-testid="race-results" className="w-full border-separate border-spacing-0 tabular-nums">
      <thead className="text-xs text-muted">
        <tr className="*:px-2 *:py-2 *:font-normal sm:*:px-4">
          <th className="w-12 sm:w-16">#</th>
          <th className="text-left">racer</th>
          <th className="text-right">
            wpm
            <span className="block sm:hidden">accuracy</span>
          </th>
          <th className="w-32 text-right max-sm:hidden">accuracy</th>
        </tr>
      </thead>
      <tbody>
        {placings.map((placing, i) => (
          <tr
            key={placing.playerId}
            className={`motion-safe:animate-rise ${rowClass(placing.playerId === me)}`}
            style={{ animationDelay: `${250 + i * 80}ms` }}
          >
            <td className="text-center">
              <Place placing={placing} />
            </td>
            {placing.ghost ? (
              <GhostName />
            ) : (
              <RacerName
                nickname={currentNames.get(placing.playerId) ?? placing.nickname}
                isMe={placing.playerId === me}
              />
            )}
            <Numbers placing={placing} />
          </tr>
        ))}
        {watched.map(({ playerId, nickname }) => (
          <tr key={playerId} className={rowClass(playerId === me)}>
            <td />
            <RacerName nickname={nickname} isMe={playerId === me} />
            <Numbers />
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function GhostName() {
  return (
    <td>
      <div className="flex gap-2 text-muted">
        <Icon name="ghost" className="mt-1 size-4" />
        ghost
      </div>
    </td>
  );
}

function Place({ placing }: { placing: Placing }) {
  if (placing.didNotFinish) return "DNF";
  if (placing.position !== 1) return placing.position;
  return (
    <>
      <Icon name="crown" className="inline size-5" />
      <span className="sr-only">1</span>
    </>
  );
}

function Numbers({ placing }: { placing?: Placing }) {
  const finished = placing && !placing.didNotFinish;
  const accuracy = finished && `${Math.floor(placing.accuracy * 100)}%`;
  return (
    <>
      <td className="text-right max-sm:rounded-r-lg">
        {finished && Math.round(placing.wpm)}
        {finished && <span className="block text-xs text-muted sm:hidden">{accuracy}</span>}
      </td>
      <td className="text-right max-sm:hidden">{accuracy}</td>
    </>
  );
}
