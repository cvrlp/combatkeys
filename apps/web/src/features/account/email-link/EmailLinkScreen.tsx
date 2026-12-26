"use client";

import Link from "next/link";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { FAILURE, PRIMARY } from "@/features/account/form";
import { NewPassword } from "@/features/account/NewPassword";
import { openEmailLink, saveNewPassword, type LinkView } from "./emailLink";

const WIDE = `${PRIMARY} mt-2 flex w-full items-center justify-center`;

function Outcome({ title, text, children }: { title: string; text: ReactNode; children: ReactNode }) {
  return (
    <section className="mx-auto flex w-full max-w-95 flex-col gap-4 py-10">
      <h1 className="text-2xl text-fg">{title}</h1>
      <p className="text-sm leading-normal wrap-anywhere text-muted">{text}</p>
      {children}
    </section>
  );
}

function AccountLink() {
  return (
    <Link href="/account" className={WIDE}>
      Go to your account
    </Link>
  );
}

function Address({ children }: { children: string }) {
  return <span className="text-fg">{children}</span>;
}

export function EmailLinkScreen() {
  const opened = useRef<Promise<LinkView> | null>(null);
  const [view, setView] = useState<LinkView | null>(null);
  const [failure, setFailure] = useState<string | null>(null);

  useEffect(() => {
    let live = true;
    async function open() {
      opened.current ??= openEmailLink(window.location.search);
      const outcome = await opened.current;
      if (live) setView((shown) => shown ?? outcome);
    }
    void open();
    return () => {
      live = false;
    };
  }, []);

  async function savePassword(code: string, password: string) {
    setFailure(null);
    const outcome = await saveNewPassword(code, password);
    if (outcome.kind === "refused") {
      setFailure(outcome.message);
      return false;
    }
    setView(outcome);
    return true;
  }

  switch (view?.kind) {
    case undefined:
      return <p className="animate-appear-late text-muted">Checking your link...</p>;
    case "confirmed":
      return (
        <Outcome title="email confirmed" text={<><Address>{view.email}</Address> is your address.</>}>
          <AccountLink />
        </Outcome>
      );
    case "changed":
      return (
        <Outcome
          title="email changed"
          text={<>Sign in with <Address>{view.email}</Address> from now on.</>}
        >
          <AccountLink />
        </Outcome>
      );
    case "new-password":
      return (
        <Outcome title="choose a new password" text={<>For <Address>{view.email}</Address>.</>}>
          <NewPassword
            submit="Save password"
            onSave={(password) => savePassword(view.code, password)}
          />
          {failure && (
            <p role="alert" className={FAILURE}>
              {failure}
            </p>
          )}
        </Outcome>
      );
    case "password-saved":
      return (
        <Outcome title="password saved" text="Use it the next time you sign in.">
          <Link href="/sign-in" className={WIDE}>
            Sign in
          </Link>
        </Outcome>
      );
    case "dead":
      return view.mode === "resetPassword" ? (
        <Outcome
          title="this link doesn't work"
          text="It was already used, or it's too old. Press “forgot password?” to get a new one."
        >
          <Link href="/sign-in" className={WIDE}>
            Go to sign in
          </Link>
        </Outcome>
      ) : (
        <Outcome
          title="this link doesn't work"
          text="It was already used, or it's too old. You can get a new one from your account."
        >
          <AccountLink />
        </Outcome>
      );
    case "unreachable":
      return (
        <Outcome title="couldn't check this link" text="Check your connection, then try again.">
          <button type="button" onClick={() => window.location.reload()} className={WIDE}>
            Try again
          </button>
        </Outcome>
      );
  }
}
