import { notFound } from "next/navigation";
import { createApi } from "@/api/client";
import { Page } from "@/components/Page";
import { PlayerGate } from "@/player/PlayerGate";
import { RaceRoom } from "@/race/RaceRoom";
import { KeyboardRequired } from "@/typing/KeyboardRequired";

export const instant = false;

export default async function RacePage({ params }: PageProps<"/r/[code]">) {
  const { code } = await params;
  const room = await fetchRoom(code);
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
  const api = createApi(process.env.API_URL ?? "http://localhost:8080");
  const { data, response } = await api.GET("/v1/rooms/{code}", { params: { path: { code } } });
  if (response.status === 404) notFound();
  if (!data) throw new Error(`GET /v1/rooms/{code} failed with ${response.status}`);
  return data;
}
