import { notFound } from "next/navigation";
import { RaceRoom } from "@/features/race/RaceRoom";
import { serverApi } from "@/shared/api/serverApi";
import { Page } from "@/shared/components/Page";
import { PlayerGate } from "@/shared/player/PlayerGate";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";

export const instant = false;

export default async function RacePage({ params }: PageProps<"/room/[roomCode]">) {
  const { roomCode } = await params;
  const room = await fetchRoom(roomCode);
  return (
    <Page title="Private race">
      <KeyboardRequired>
        <PlayerGate>
          <RaceRoom code={room.code} maxPlayers={room.maxPlayers} />
        </PlayerGate>
      </KeyboardRequired>
    </Page>
  );
}

async function fetchRoom(code: string) {
  const api = await serverApi();
  const { data, response } = await api.GET("/v1/rooms/{code}", { params: { path: { code } } });
  if (response.status === 404) notFound();
  if (!data) throw new Error(`GET /v1/rooms/{code} failed with ${response.status}`);
  return data;
}
