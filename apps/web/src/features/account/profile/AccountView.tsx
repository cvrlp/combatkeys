"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useId, useState } from "react";
import type { User } from "firebase/auth";
import { sendVerification } from "@/features/account/emails";
import { FAILURE, HEADING } from "@/features/account/form";
import { firebaseUser, methodsOf, settingsFailure } from "@/features/account/manage";
import { signOut } from "@/features/account/signIn";
import { useAccount } from "@/features/account/useAccount";
import { SETTINGS } from "@/features/account/wording";
import { Icon } from "@/shared/components/Icon";
import { useProfile } from "@/shared/player/useProfile";
import { BestResults } from "./BestResults";
import { History } from "./History";
import { ProfileHeader } from "./ProfileHeader";

const ACTION =
  "inline-flex cursor-pointer items-center gap-2 text-muted transition-colors hover:text-fg";

function VerifyEmail() {
  const [user, setUser] = useState<User | null>(null);
  const [sent, setSent] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);

  useEffect(() => {
    let live = true;
    async function check() {
      const found = await firebaseUser().catch(() => null);
      if (!found) return;
      try {
        await found.reload();
      } catch {
        return;
      }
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
    setFailure(null);
    try {
      await sendVerification(to);
      setSent(true);
    } catch (error) {
      setFailure(settingsFailure(error));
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
      {failure && <span className="ml-2 text-error">{failure}</span>}
    </p>
  );
}

export function AccountView() {
  const id = useId();
  const router = useRouter();
  const player = useAccount("/account");
  const { profile, failed: loadFailed } = useProfile(player?.nickname);
  const [signingOut, setSigningOut] = useState(false);
  const [signOutFailed, setSignOutFailed] = useState(false);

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
    <div className="flex w-full flex-col gap-10 py-10">
      {profile && <ProfileHeader profile={profile} mine />}
      {loadFailed && (
        <p role="alert" className={FAILURE}>
          {SETTINGS.loadFailed}
        </p>
      )}
      <div className="flex flex-col gap-4">
        <nav aria-label="Account" className="flex flex-wrap items-center gap-x-6 gap-y-3 text-sm">
          <Link href={`/user/${encodeURIComponent(player.nickname)}`} className={ACTION}>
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
