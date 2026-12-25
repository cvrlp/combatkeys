import type { Metadata, ResolvingMetadata } from "next";
import { notFound } from "next/navigation";
import { cache } from "react";
import { PrivateRoom } from "@/features/race/PrivateRoom";
import { serverApi } from "@/shared/api/serverApi";
import { Page } from "@/shared/components/Page";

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
  return (
    <Page title="Private race">
      <PrivateRoom room={await fetchRoom(roomCode)} />
    </Page>
  );
}
