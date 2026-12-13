import { Icon } from "@/components/Icon";
import { RacerName, rowClass } from "./RacerRow";
import type { RaceMember } from "./raceState";

interface MembersProps {
  members: readonly RaceMember[];
  me: string | null;
  hostId?: string;
  count?: string;
  openPlaces?: number;
}

export function Members({ members, me, hostId, count, openPlaces = 0 }: MembersProps) {
  return (
    <table data-testid="members" className="w-full border-separate border-spacing-0">
      <thead className="text-xs text-muted">
        <tr className="*:px-2 *:py-2 *:font-normal sm:*:px-4">
          <th className="w-12 sm:w-16">#</th>
          <th className="text-left">racer</th>
          <td className="text-right whitespace-nowrap tabular-nums">{count}</td>
        </tr>
      </thead>
      <tbody>
        {members.map(({ playerId, nickname }, i) => (
          <tr key={playerId} className={rowClass(playerId === me)}>
            <td className="text-center tabular-nums">{i + 1}</td>
            <RacerName nickname={nickname} isMe={playerId === me} />
            <td className="text-right text-sm text-muted">{playerId === hostId && "host"}</td>
          </tr>
        ))}
        {Array.from({ length: openPlaces }, (_, i) => (
          <tr key={i} className={`${rowClass(false)} text-untyped`}>
            <td className="text-center tabular-nums">{members.length + i + 1}</td>
            <td>
              <div className="flex gap-2">
                <Icon name="person" className="mt-1 size-4 opacity-60" />
                open
              </div>
            </td>
            <td />
          </tr>
        ))}
      </tbody>
    </table>
  );
}
