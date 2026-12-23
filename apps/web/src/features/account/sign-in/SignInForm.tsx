"use client";

import { useId, useState } from "react";
import {
  FAILURE,
  HEADING,
  INPUT,
  LABEL,
  PRIMARY,
  SECONDARY,
  SECTION,
  TEXT_BUTTON,
} from "@/features/account/form";
import type { Method } from "@/features/account/methods";
import { PasswordInput } from "@/features/account/PasswordInput";
import { signInWithEmail, signInWithProvider, type SignInOutcome } from "@/features/account/signIn";

interface SignInFormProps {
  onOutcome: (outcome: SignInOutcome, method: Method) => void;
  onForgot: () => void;
}

export function SignInForm({ onOutcome, onForgot }: SignInFormProps) {
  const id = useId();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);

  async function attempt(method: Method, signIn: () => Promise<SignInOutcome>) {
    if (busy) return;
    setBusy(true);
    setFailure(null);
    const outcome = await signIn();
    if (outcome.kind === "signed-in") {
      onOutcome(outcome, method);
      return;
    }
    setBusy(false);
    if (outcome.kind === "error") setFailure(outcome.message);
    else onOutcome(outcome, method);
  }

  return (
    <section aria-labelledby={`${id}-heading`} className={SECTION}>
      <h2 id={`${id}-heading`} className={HEADING}>
        sign in
      </h2>
      <div className="grid grid-cols-2 gap-2">
        <button
          type="button"
          disabled={busy}
          onClick={() => void attempt("google", () => signInWithProvider("google"))}
          className={SECONDARY}
        >
          Google
        </button>
        <button
          type="button"
          disabled={busy}
          onClick={() => void attempt("github", () => signInWithProvider("github"))}
          className={SECONDARY}
        >
          GitHub
        </button>
      </div>
      <div className="flex items-center gap-3 text-xs text-muted">
        <span className="h-px flex-1 bg-line/60" />
        or
        <span className="h-px flex-1 bg-line/60" />
      </div>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void attempt("email", () => signInWithEmail(email.trim(), password));
        }}
      >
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
        <div>
          <div className="mb-1.5 flex items-baseline justify-between">
            <label htmlFor={`${id}-password`} className="text-xs text-muted">
              password
            </label>
            <button type="button" onClick={onForgot} className={TEXT_BUTTON}>
              forgot password?
            </button>
          </div>
          <PasswordInput
            id={`${id}-password`}
            required
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
          />
        </div>
        <div>
          <button type="submit" disabled={busy} className={`${PRIMARY} mt-2 w-full`}>
            Sign in
          </button>
          {failure && (
            <p role="alert" className={FAILURE}>
              {failure}
            </p>
          )}
        </div>
      </form>
    </section>
  );
}
