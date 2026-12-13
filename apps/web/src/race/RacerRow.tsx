import { Icon } from "@/components/Icon";
import { EditableName } from "@/player/EditableName";

const ROW = "odd:*:bg-stripe *:px-2 *:py-3 sm:*:px-4 *:first:rounded-l-lg *:last:rounded-r-lg";

export function rowClass(isMe: boolean) {
  return `${ROW} ${isMe ? "text-accent" : ""}`;
}

export function RacerName({ nickname, isMe }: { nickname: string; isMe: boolean }) {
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
