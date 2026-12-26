"use client";

import { useId, useState } from "react";
import { Refused, sendPasswordReset } from "@/features/account/emails";
import {
  FAILURE,
  HEADING,
  INPUT,
  LABEL,
  PRIMARY,
  SECTION,
  TEXT_BUTTON,
} from "@/features/account/form";
import { MESSAGES } from "@/features/account/wording";
import { useCaptcha } from "./Captcha";

const REFUSALS: Partial<Record<Refused["code"], string>> = {
  captcha_failed: MESSAGES.captchaFailed,
  invalid_email: MESSAGES.notAnEmail,
  too_many_requests: MESSAGES.tooManyEmails,
};

export function ForgotPassword({ onBack }: { onBack: () => void }) {
  const id = useId();
  const [email, setEmail] = useState("");
  const captcha = useCaptcha();
  const [state, setState] = useState<"ready" | "sending" | "sent">("ready");
  const [failure, setFailure] = useState<string | null>(null);

  async function send() {
    if (state === "sending") return;
    setFailure(null);
    if (!captcha.token) {
      setState("ready");
      setFailure(MESSAGES.captchaFailed);
      captcha.reset();
      return;
    }
    setState("sending");
    try {
      await sendPasswordReset(email.trim(), captcha.token);
      setState("sent");
    } catch (error) {
      setState("ready");
      const refusal = error instanceof Refused ? REFUSALS[error.code] : undefined;
      setFailure(refusal ?? MESSAGES.resetFailed);
    } finally {
      captcha.reset();
    }
  }

  return (
    <section aria-labelledby={`${id}-heading`} className={SECTION}>
      <h2 id={`${id}-heading`} className={HEADING}>
        reset password
      </h2>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void send();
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
            autoFocus
            autoComplete="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            className={INPUT}
          />
        </div>
        {captcha.box}
        <div>
          <button type="submit" disabled={state === "sending"} className={`${PRIMARY} w-full`}>
            Send reset link
          </button>
          {failure && (
            <p role="alert" className={FAILURE}>
              {failure}
            </p>
          )}
        </div>
      </form>
      <p role="status" className="text-sm leading-normal text-muted empty:hidden">
        {state === "sent" ? MESSAGES.resetSent : ""}
      </p>
      <button type="button" onClick={onBack} className={`${TEXT_BUTTON} self-start`}>
        back to sign in
      </button>
    </section>
  );
}
