import type { Room } from "@/shared/api/client";
import { PlayerGate } from "@/shared/player/PlayerGate";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";
import { PhoneInvite } from "./PhoneInvite";
import { RaceRoom } from "./RaceRoom";

export function PrivateRoom({ room: { code, host, maxPlayers } }: { room: Room }) {
  return (
    <KeyboardRequired notice={<PhoneInvite host={host} code={code} />}>
      <PlayerGate>
        <RaceRoom code={code} maxPlayers={maxPlayers} />
      </PlayerGate>
    </KeyboardRequired>
  );
}
