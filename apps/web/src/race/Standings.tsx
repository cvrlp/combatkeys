import { Icon } from "@/components/Icon";
import { EditableName } from "@/player/EditableName";
import type { Placing } from "./gen/combatkeys/race/v1/race_pb";
import type { RaceMember } from "./raceState";

interface StandingsProps {
  members: readonly RaceMember[];
  hostId: string;
  me: string | null;
  maxPlayers: number;
  placings: readonly Placing[] | null;
}

const ROW = "odd:*:bg-stripe *:px-2 *:py-3 sm:*:px-4 *:first:rounded-l-lg *:last:rounded-r-lg";

export function Standings({ members, hostId, me, maxPlayers, placings }: StandingsProps) {
  const rowClass = (playerId: string) => `${ROW} ${playerId === me ? "text-accent" : ""}`;

  if (!placings) {
    return (
      <table data-testid="members" className="w-full border-separate border-spacing-0">
        <thead className="text-xs text-muted">
          <tr className="*:px-2 *:py-2 *:font-normal sm:*:px-4">
            <th className="w-12 sm:w-16">#</th>
            <th className="text-left">racer</th>
            <th className="text-right whitespace-nowrap tabular-nums">
              {members.length} of {maxPlayers}
            </th>
          </tr>
        </thead>
        <tbody>
          {members.map(({ playerId, nickname }, i) => (
            <tr key={playerId} className={rowClass(playerId)}>
              <td className="text-center tabular-nums">{i + 1}</td>
              <RacerName nickname={nickname} isMe={playerId === me} />
              <td className="text-right text-sm text-muted">{playerId === hostId && "host"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    );
  }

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
        {placings.map((placing) => (
          <tr key={placing.playerId} className={rowClass(placing.playerId)}>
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
          <tr key={playerId} className={rowClass(playerId)}>
            <td />
            <RacerName nickname={nickname} isMe={playerId === me} />
            <Numbers />
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function RacerName({ nickname, isMe }: { nickname: string; isMe: boolean }) {
  return (
    <td>
      <div className="flex gap-2">
        <Icon name="person" className="mt-1 size-4 opacity-60" />
        {isMe ? (
          <EditableName nickname={nickname} />
        ) : (
          <span className="min-w-0 wrap-anywhere">{nickname}</span>
        )}
      </div>
    </td>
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
