import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { cache } from "react";
import { BestResults } from "@/account/BestResults";
import { HEADING } from "@/account/form";
import { ProfileHeader } from "@/account/ProfileHeader";
import { createApi } from "@/api/client";
import { Page } from "@/components/Page";

export const instant = false;

const fetchProfile = cache(async (name: string) => {
  const api = createApi(process.env.API_URL ?? "http://localhost:8080");
  const { data, response } = await api.GET("/v1/players/{name}", { params: { path: { name } } });
  if (response.status === 404) notFound();
  if (!data) throw new Error(`GET /v1/players/{name} failed with ${response.status}`);
  return data;
});

export async function generateMetadata({ params }: PageProps<"/u/[name]">): Promise<Metadata> {
  const { name } = await params;
  const profile = await fetchProfile(name);
  return { title: `${profile.name} · CombatKeys` };
}

export default async function ProfilePage({ params }: PageProps<"/u/[name]">) {
  const { name } = await params;
  const profile = await fetchProfile(name);
  return (
    <Page title="Player profile">
      <div className="flex w-full max-w-300 flex-col gap-10 py-10">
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
