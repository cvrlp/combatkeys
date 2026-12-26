import type { RoomMember } from "@/features/race/connection/raceState";
import { EditableName } from "@/shared/player/EditableName";
import { GuestKey, OpenKey, RankKey } from "@/shared/ranks/RankKey";
import { TITLES } from "@/shared/ranks/titles";

const PLACE = "flex min-w-0 items-center gap-1.5 sm:flex-col sm:gap-0 sm:text-center";
const KEY = "-mb-1.5 size-16 sm:mb-0 sm:size-32";

interface RoomKeysProps {
  members: readonly RoomMember[];
  me: string | null;
  hostId?: string;
  places: number;
}

export function RoomKeys({ members, me, hostId, places }: RoomKeysProps) {
  const open = places - members.length;
  return (
    <div className="rounded-xl bg-stripe px-3 pt-2.5 pb-4 sm:px-6 sm:pt-6 sm:pb-7">
      <ul
        data-testid="members"
        aria-label="racers"
        className={`grid sm:grid-cols-4 sm:gap-y-5 sm:max-md:text-sm ${places > 4 ? "xl:grid-cols-8 xl:max-[90rem]:text-sm" : ""}`}
      >
        {members.map((member) => (
          <MemberKey
            key={member.playerId}
            member={member}
            isMe={member.playerId === me}
            isHost={member.playerId === hostId}
          />
        ))}
        {Array.from({ length: open }, (_, i) => (
          <li key={i} className={`${PLACE} text-untyped max-sm:hidden`}>
            <OpenKey className={KEY} />
            open
          </li>
        ))}
      </ul>
      {open > 0 && (
        <p className="pt-2.5 pl-3 text-sm text-muted sm:hidden">
          {open} {open === 1 ? "place" : "places"} open
        </p>
      )}
    </div>
  );
}

interface MemberKeyProps {
  member: RoomMember;
  isMe: boolean;
  isHost: boolean;
}

function MemberKey({ member: { nickname, guest, title }, isMe, isHost }: MemberKeyProps) {
  const rank = title === null ? "no rank yet" : title && TITLES[title];
  const notes = [isMe && "you", isHost && "host", guest ? "guest" : rank];
  return (
    <li className={`${PLACE} ${isMe ? "text-accent" : ""}`}>
      {guest ? <GuestKey pressed className={KEY} /> : <RankKey title={title ?? null} pressed className={KEY} />}
      <div className="max-w-full min-w-0 px-1 wrap-anywhere max-sm:flex-1">
        {isMe && guest ? <EditableName nickname={nickname} /> : nickname}
        <p className="mt-0.5 text-xs text-muted lowercase">{notes.filter(Boolean).join(" · ")}</p>
      </div>
    </li>
  );
}
