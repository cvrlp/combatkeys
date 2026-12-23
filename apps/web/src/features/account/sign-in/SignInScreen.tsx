"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import type { Method } from "@/features/account/methods";
import { takenAgo } from "@/features/account/offer";
import { signOutOfFirebase, type SignInOutcome } from "@/features/account/signIn";
import type { Result } from "@/shared/api/client";
import { checkPlayer } from "@/shared/player/session";
import { useKnownPlayer } from "@/shared/player/useKnownPlayer";
import { ForgotPassword } from "./ForgotPassword";
import { GuestResultOffer } from "./GuestResultOffer";
import { RegisterForm } from "./RegisterForm";
import { safeNext } from "./safeNext";
import { SignInForm } from "./SignInForm";
import { UsernameStep } from "./UsernameStep";

type Step =
  | { kind: "checking" }
  | { kind: "forms"; forgot: boolean }
  | { kind: "username"; method: Method }
  | { kind: "offer"; result: Result; taken: string };

export function SignInScreen() {
  const router = useRouter();
  const player = useKnownPlayer();
  const [step, setStep] = useState<Step>({ kind: "checking" });

  useEffect(() => {
    let live = true;
    async function check() {
      const found = await checkPlayer().catch(() => null);
      if (!live) return;
      if (found?.kind === "user") {
        router.replace("/account");
        return;
      }
      await signOutOfFirebase().catch(() => {});
      if (live) setStep({ kind: "forms", forgot: false });
    }
    void check();
    return () => {
      live = false;
    };
  }, [router]);

  function leave() {
    router.replace(safeNext(new URLSearchParams(window.location.search).get("next")));
  }

  function settle(outcome: SignInOutcome, method: Method) {
    if (outcome.kind === "needs-username") {
      setStep({ kind: "username", method });
    } else if (outcome.kind === "signed-in" && outcome.guestResult) {
      const result = outcome.guestResult;
      setStep({ kind: "offer", result, taken: takenAgo(result.createdAt, Date.now()) });
    } else if (outcome.kind === "signed-in") {
      leave();
    }
  }

  switch (step.kind) {
    case "checking":
      return null;
    case "username":
      return (
        <UsernameStep
          method={step.method}
          onOutcome={(outcome) => settle(outcome, step.method)}
          onCancel={() => setStep({ kind: "forms", forgot: false })}
        />
      );
    case "offer":
      return (
        <GuestResultOffer
          name={player?.nickname ?? ""}
          result={step.result}
          taken={step.taken}
          onDone={leave}
        />
      );
    case "forms":
      return (
        <div className="flex w-full max-w-215 flex-wrap items-start justify-center gap-x-24 gap-y-16 py-10">
          {step.forgot ? (
            <ForgotPassword onBack={() => setStep({ kind: "forms", forgot: false })} />
          ) : (
            <SignInForm
              onOutcome={settle}
              onForgot={() => setStep({ kind: "forms", forgot: true })}
            />
          )}
          <RegisterForm onOutcome={(outcome) => settle(outcome, "email")} />
        </div>
      );
  }
}
