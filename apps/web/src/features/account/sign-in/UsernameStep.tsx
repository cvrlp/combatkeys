"use client";

import { useId, useState } from "react";
import { FAILURE, PRIMARY, SECONDARY } from "@/features/account/form";
import { METHOD_NAMES, type Method } from "@/features/account/methods";
import { cancelSignUp, finishSignUp, type SignInOutcome } from "@/features/account/signIn";
import { UsernameField, useUsernameProblem } from "@/features/account/UsernameField";
import { MESSAGES } from "@/features/account/wording";
import { useCaptcha } from "./Captcha";

interface UsernameStepProps {
  method: Method;
  onOutcome: (outcome: SignInOutcome) => void;
  onCancel: () => void;
}

export function UsernameStep({ method, onOutcome, onCancel }: UsernameStepProps) {
  const id = useId();
  const captcha = useCaptcha();
  const [username, setUsername] = useState("");
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const problem = useUsernameProblem(username);

  async function send() {
    if (busy || problem) return;
    if (!captcha.token) {
      setFailure(MESSAGES.captchaFailed);
      captcha.reset();
      return;
    }
    setBusy(true);
    setFailure(null);
    const outcome = await finishSignUp(username, captcha.token);
    captcha.reset();
    if (outcome.kind === "signed-in") {
      onOutcome(outcome);
      return;
    }
    setBusy(false);
    if (outcome.kind === "error") setFailure(outcome.message);
  }

  async function cancel() {
    setBusy(true);
    await cancelSignUp();
    onCancel();
  }

  return (
    <section
      aria-labelledby={`${id}-heading`}
      className="mx-auto flex w-full max-w-95 flex-col gap-4"
    >
      <h1 id={`${id}-heading`} className="text-2xl text-fg">
        choose a username
      </h1>
      <p className="text-sm leading-normal text-muted">
        You signed in with {METHOD_NAMES[method]}. Pick the name other players will see.
      </p>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void send();
        }}
      >
        <UsernameField value={username} problem={problem} onChange={setUsername} autoFocus />
        {captcha.box}
        <div>
          <div className="mt-2 grid grid-cols-2 gap-2">
            <button
              type="button"
              disabled={busy}
              onClick={() => void cancel()}
              className={SECONDARY}
            >
              Cancel
            </button>
            <button type="submit" disabled={busy} className={PRIMARY}>
              Create account
            </button>
          </div>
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
