import type { ReactNode } from "react";
import type { RoomMember } from "@/features/race/connection/raceState";
import { RacerName, rowClass } from "@/features/race/RacerRow";
import { Icon } from "@/shared/components/Icon";

interface MembersProps {
  members: readonly RoomMember[];
  me: string | null;
  heading: string;
  detail: (member: RoomMember) => ReactNode;
  openPlaces?: number;
}

export function Members({ members, me, heading, detail, openPlaces = 0 }: MembersProps) {
  return (
    <table data-testid="members" className="w-full border-separate border-spacing-0">
      <thead className="text-xs text-muted">
        <tr className="*:px-2 *:py-2 *:font-normal sm:*:px-4">
          <th className="w-12 sm:w-16">#</th>
          <th className="text-left">racer</th>
          <td className="text-right whitespace-nowrap tabular-nums">{heading}</td>
        </tr>
      </thead>
      <tbody>
        {members.map((member, i) => (
          <tr key={member.playerId} className={rowClass(member.playerId === me)}>
            <td className="text-center tabular-nums">{i + 1}</td>
            <RacerName nickname={member.nickname} isMe={member.playerId === me} />
            <td className="text-right text-sm text-muted">{detail(member)}</td>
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
