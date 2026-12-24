import type { Metadata, ResolvingMetadata } from "next";
import { notFound } from "next/navigation";
import { cache } from "react";
import { PhoneInvite } from "@/features/race/PhoneInvite";
import { RaceRoom } from "@/features/race/RaceRoom";
import { serverApi } from "@/shared/api/serverApi";
import { Page } from "@/shared/components/Page";
import { PlayerGate } from "@/shared/player/PlayerGate";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";

export const instant = false;

const fetchRoom = cache(async (code: string) => {
  const api = await serverApi();
  const { data, response } = await api.GET("/v1/rooms/{code}", { params: { path: { code } } });
  if (response.status === 404) notFound();
  if (!data) throw new Error(`GET /v1/rooms/{code} failed with ${response.status}`);
  return data;
});

export async function generateMetadata(
  { params }: PageProps<"/room/[roomCode]">,
  site: ResolvingMetadata,
): Promise<Metadata> {
  const { roomCode } = await params;
  const { host } = await fetchRoom(roomCode);
  const { openGraph } = await site;
  return {
    title: "Race your friends · CombatKeys",
    openGraph: {
      siteName: openGraph?.siteName,
      images: openGraph?.images,
      title: host ? `${host} invited you to a race` : "Race your friends",
      description: "Open it on a computer and type. No account needed.",
    },
  };
}

export default async function RacePage({ params }: PageProps<"/room/[roomCode]">) {
  const { roomCode } = await params;
  const { code, host, maxPlayers } = await fetchRoom(roomCode);
  return (
    <Page title="Private race">
      <KeyboardRequired notice={<PhoneInvite host={host} code={code} />}>
        <PlayerGate>
          <RaceRoom code={code} maxPlayers={maxPlayers} />
        </PlayerGate>
      </KeyboardRequired>
    </Page>
  );
}
