"use client";

import { useCallback, useEffect, useId, useRef, useState, type ReactNode } from "react";
import type { User } from "firebase/auth";
import { FAILURE, HEADING, INPUT, LABEL, PRIMARY, SECONDARY } from "@/features/account/form";
import {
  firebaseUser,
  methodsOf,
  PROVIDER_IDS,
  reauthenticate,
  settingsFailure,
  signInAgain,
  type FreshSignIn,
  type MethodId,
  type Provider,
} from "@/features/account/manage";
import { METHOD_NAMES } from "@/features/account/methods";
import { PasswordInput } from "@/features/account/PasswordInput";
import { SETTINGS } from "@/features/account/wording";

const EVERY_METHOD: readonly MethodId[] = ["google.com", "github.com", "password"];
const PROVIDERS: readonly Provider[] = ["google", "github"];

interface ReauthenticateProps {
  user: User | null;
  playerId: string;
  onDone: (ok: boolean) => void;
}

export function Reauthenticate({ user, playerId, onDone }: ReauthenticateProps) {
  const id = useId();
  const dialog = useRef<HTMLDialogElement>(null);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const methods = user ? methodsOf(user) : EVERY_METHOD;
  const providers = PROVIDERS.filter((provider) => methods.includes(PROVIDER_IDS[provider]));
  const hasPassword = methods.includes("password");

  useEffect(() => {
    dialog.current?.showModal();
  }, []);

  async function attempt(how: FreshSignIn) {
    if (busy) return;
    setBusy(true);
    setFailure(null);
    try {
      if (user) {
        await reauthenticate(user, how);
        onDone(true);
      } else {
        onDone(await signInAgain(how, playerId));
      }
    } catch (error) {
      setBusy(false);
      setFailure(settingsFailure(error));
    }
  }

  const cancel = (
    <button type="button" onClick={() => onDone(false)} className={SECONDARY}>
      Cancel
    </button>
  );

  return (
    <dialog
      ref={dialog}
      aria-labelledby={`${id}-title`}
      onCancel={(event) => {
        event.preventDefault();
        onDone(false);
      }}
      className="m-auto w-[min(100%-3rem,24rem)] rounded-xl bg-panel p-6 text-fg backdrop:bg-black/70"
    >
      <div className="flex flex-col gap-4">
        <h2 id={`${id}-title`} className={HEADING}>
          sign in again
        </h2>
        <p className="text-sm leading-normal">{SETTINGS.signInAgain}</p>
        {providers.length > 0 && (
          <div className="grid grid-cols-2 gap-2">
            {providers.map((provider) => (
              <button
                key={provider}
                type="button"
                disabled={busy}
                onClick={() => void attempt({ provider })}
                className={`${SECONDARY} ${providers.length === 1 ? "col-span-2" : ""}`}
              >
                {METHOD_NAMES[provider]}
              </button>
            ))}
          </div>
        )}
        {providers.length > 0 && hasPassword && (
          <div className="flex items-center gap-3 text-xs text-muted">
            <span className="h-px flex-1 bg-line/60" />
            or
            <span className="h-px flex-1 bg-line/60" />
          </div>
        )}
        {hasPassword ? (
          <form
            className="flex flex-col gap-4"
            onSubmit={(event) => {
              event.preventDefault();
              void attempt({ email: user?.email ?? email.trim(), password });
            }}
          >
            {!user && (
              <div>
                <label htmlFor={`${id}-email`} className={LABEL}>
                  email
                </label>
                <input
                  id={`${id}-email`}
                  type="email"
                  required
                  autoComplete="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  className={INPUT}
                />
              </div>
            )}
            <div>
              <label htmlFor={`${id}-password`} className={LABEL}>
                {user?.email ? `password for ${user.email}` : "password"}
              </label>
              <PasswordInput
                id={`${id}-password`}
                required
                autoFocus={user !== null}
                autoComplete="current-password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
              />
            </div>
            <div className="grid grid-cols-2 gap-2">
              {cancel}
              <button type="submit" disabled={busy} className={PRIMARY}>
                Sign in
              </button>
            </div>
          </form>
        ) : (
          cancel
        )}
        {failure && (
          <p role="alert" className={FAILURE}>
            {failure}
          </p>
        )}
      </div>
    </dialog>
  );
}

export function useFreshSignIn(playerId: string): { ask: () => Promise<boolean>; dialog: ReactNode } {
  const [pending, setPending] = useState<{
    user: User | null;
    answer: (ok: boolean) => void;
  } | null>(null);

  const ask = useCallback(async () => {
    const user = await firebaseUser().catch(() => null);
    return new Promise<boolean>((answer) => setPending({ user, answer }));
  }, []);

  const dialog = pending && (
    <Reauthenticate
      user={pending.user}
      playerId={playerId}
      onDone={(ok) => {
        pending.answer(ok);
        setPending(null);
      }}
    />
  );
  return { ask, dialog };
}
