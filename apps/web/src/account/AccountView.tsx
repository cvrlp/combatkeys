"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useId, useState } from "react";
import type { User } from "firebase/auth";
import { api, type Profile } from "@/api/client";
import { Icon } from "@/components/Icon";
import { BestResults } from "./BestResults";
import { FAILURE, HEADING } from "./form";
import { History } from "./History";
import { firebaseUser, methodsOf, sendVerification } from "./manage";
import { ProfileHeader } from "./ProfileHeader";
import { signOut } from "./signIn";
import { useAccount } from "./useAccount";
import { SETTINGS } from "./wording";

const ACTION =
  "inline-flex cursor-pointer items-center gap-2 text-muted transition-colors hover:text-fg";

function VerifyEmail() {
  const [user, setUser] = useState<User | null>(null);
  const [sent, setSent] = useState(false);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let live = true;
    async function check() {
      const found = await firebaseUser().catch(() => null);
      if (!found) return;
      await found.reload().catch(() => {});
      const unverified = !found.emailVerified && methodsOf(found).includes("password");
      if (live && unverified) setUser(found);
    }
    void check();
    return () => {
      live = false;
    };
  }, []);

  if (!user) return null;

  async function sendAgain(to: User) {
    setFailed(false);
    try {
      await sendVerification(to);
      setSent(true);
    } catch {
      setFailed(true);
    }
  }

  return (
    <p className="rounded-lg bg-raised px-4 py-3 text-sm">
      {SETTINGS.verifyEmail}{" "}
      {sent ? (
        <span className="text-muted">{SETTINGS.verificationSent}</span>
      ) : (
        <button type="button" onClick={() => void sendAgain(user)} className="cursor-pointer text-accent underline underline-offset-4 transition-colors hover:text-fg">
          Send again
        </button>
      )}
      {failed && <span className="ml-2 text-error">{SETTINGS.saveFailed}</span>}
    </p>
  );
}

export function AccountView() {
  const id = useId();
  const router = useRouter();
  const player = useAccount("/account");
  const name = player?.nickname;
  const [profile, setProfile] = useState<Profile | null>(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [signingOut, setSigningOut] = useState(false);
  const [signOutFailed, setSignOutFailed] = useState(false);

  useEffect(() => {
    if (!name) return;
    let live = true;
    async function load(of: string) {
      try {
        const { data } = await api.GET("/v1/players/{name}", { params: { path: { name: of } } });
        if (!live) return;
        if (!data) throw new Error("GET /v1/players/{name} failed");
        setProfile(data);
      } catch {
        if (live) setLoadFailed(true);
      }
    }
    void load(name);
    return () => {
      live = false;
    };
  }, [name]);

  if (!player) return null;

  async function leave() {
    setSigningOut(true);
    setSignOutFailed(false);
    try {
      await signOut();
      router.replace("/");
    } catch {
      setSigningOut(false);
      setSignOutFailed(true);
    }
  }

  return (
    <div className="flex w-full max-w-300 flex-col gap-10 py-10">
      {profile && <ProfileHeader profile={profile} />}
      {loadFailed && (
        <p role="alert" className={FAILURE}>
          {SETTINGS.loadFailed}
        </p>
      )}
      <div className="flex flex-col gap-4">
        <nav aria-label="Account" className="flex flex-wrap items-center gap-x-6 gap-y-3 text-sm">
          <Link href={`/u/${encodeURIComponent(player.nickname)}`} className={ACTION}>
            <Icon name="person" className="size-4" />
            Public profile
          </Link>
          <Link href="/account/settings" className={ACTION}>
            <Icon name="pencil" className="size-4" />
            Settings
          </Link>
          <button type="button" disabled={signingOut} onClick={() => void leave()} className={ACTION}>
            <Icon name="flag" className="size-4" />
            Sign out
          </button>
        </nav>
        {signOutFailed && (
          <p role="alert" className={FAILURE}>
            {SETTINGS.signOutFailed}
          </p>
        )}
        <VerifyEmail />
      </div>
      {profile && (
        <section aria-labelledby={`${id}-best`} className="flex flex-col gap-4">
          <h2 id={`${id}-best`} className={HEADING}>
            best results
          </h2>
          <BestResults best={profile.best} places={profile.places} />
        </section>
      )}
      <History />
    </div>
  );
}
