import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { cache } from "react";
import { HEADING } from "@/features/account/form";
import { BestResults } from "@/features/account/profile/BestResults";
import { ProfileHeader } from "@/features/account/profile/ProfileHeader";
import { serverApi } from "@/shared/api/serverApi";
import { Page } from "@/shared/components/Page";

export const instant = false;

const fetchProfile = cache(async (name: string) => {
  const api = await serverApi();
  const { data, response } = await api.GET("/v1/players/{name}", { params: { path: { name } } });
  if (response.status === 404) notFound();
  if (!data) throw new Error(`GET /v1/players/{name} failed with ${response.status}`);
  return data;
});

export async function generateMetadata({ params }: PageProps<"/user/[username]">): Promise<Metadata> {
  const { username } = await params;
  const profile = await fetchProfile(username);
  return { title: `${profile.name} · CombatKeys` };
}

export default async function ProfilePage({ params }: PageProps<"/user/[username]">) {
  const { username } = await params;
  const profile = await fetchProfile(username);
  return (
    <Page title="Player profile">
      <div className="flex w-full flex-col gap-10 py-10">
        <ProfileHeader profile={profile} />
        <section aria-labelledby="best-results" className="flex flex-col gap-4">
          <h2 id="best-results" className={HEADING}>
            best results
          </h2>
          <BestResults best={profile.best} places={profile.places} />
        </section>
      </div>
    </Page>
  );
}
