import { Icon } from "@/shared/components/Icon";
import { EditableName } from "@/shared/player/EditableName";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";

const ROW = "odd:*:bg-stripe *:px-2 *:py-3 sm:*:px-4 *:first:rounded-l-lg *:last:rounded-r-lg";

export function rowClass(isMe: boolean) {
  return `${ROW} ${isMe ? "text-accent" : ""}`;
}

export function RacerName({ nickname, isMe }: { nickname: string; isMe: boolean }) {
  const me = useKnownPlayer();
  return (
    <td>
      <div className="flex gap-2">
        <Icon name="person" className="mt-1 size-4 opacity-60" />
        {isMe && me?.kind !== "user" ? (
          <EditableName nickname={nickname} suffix="(you)" />
        ) : (
          <span className="min-w-0 wrap-anywhere">
            {nickname}
            {isMe && <span className="whitespace-nowrap text-muted"> (you)</span>}
          </span>
        )}
      </div>
    </td>
  );
}
